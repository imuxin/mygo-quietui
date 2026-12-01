package board

import (
	"fmt"
	"math"
	"slices"
	"strings"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui"
)

// Props configures a document slot or a standalone canvas. Height overrides
// the current surface's default height. OnChange receives one independent
// snapshot per committed gesture, including undo and redo. Image resolves a
// stored asset key. ChooseImage supplies a key to place and returns "" on cancel.
type Props struct {
	Label           string
	Height          float32
	OnChange        func(Scene)
	OnOpen, OnClose func()
	Image           func(key string) *mygo.Bitmap
	ChooseImage     func() string
}

// Block draws a fitted document thumbnail. Double-click, keyboard activation,
// or the hover edit button expands it in place. The host may observe OnOpen
// and show Canvas elsewhere, using the same State. Passing nil keeps local state.
func Block(c *mygo.Context, state *State, props ...Props) mygo.Element {
	return surface(c, state, false, props)
}

// Canvas draws the expanded editor directly. A nil State belongs to the element.
func Canvas(c *mygo.Context, state *State, props ...Props) mygo.Element {
	return surface(c, state, true, props)
}

type editor struct {
	*viewState
	c          *mygo.Context
	p          Props
	t          *token.Theme
	standalone bool
}

func surface(c *mygo.Context, s *State, standalone bool, props []Props) mygo.Element {
	root := mygo.Box(c).FillWidth().MinWidth(0).Shrink(0)
	if !root.Valid() {
		return root
	}
	var p Props
	if len(props) > 0 {
		p = props[0]
	}
	if s == nil {
		s = mygo.Local(root, "state", func() State { return State{} })
	}
	v := mygo.Local(root, "view", func() viewState { return viewState{} })
	v.bind(s, p.OnChange)
	e := editor{viewState: v, c: c, p: p, t: theme.Current(c), standalone: standalone}
	expanded := standalone || s.Expanded
	height := p.Height
	if height <= 0 {
		if expanded {
			height = 510
		} else {
			height = 360
		}
	}
	root.Height(height).Clip().Radius(8).Border(1, theme.Color(e.t.Colors.Border))
	theme.Surface(root, sceneColor(mygo.RGB(255, 255, 255), e.t.BoardFilter), 8)
	root.Children(func() {
		if expanded {
			e.editor(root)
		} else {
			e.thumbnail(root)
		}
	})
	return root
}

func (e editor) title(fallback string) string {
	if e.p.Label != "" {
		return e.p.Label
	}
	return fallback
}

func (e editor) open() {
	e.Expanded = true
	e.focusCanvas()
	if e.p.OnOpen != nil {
		e.p.OnOpen()
	}
	e.c.Invalidate()
}

func (e editor) close() {
	e.notify(e.finishLabel())
	e.release()
	e.Expanded = false
	if !e.standalone {
		e.preview.FocusWith(mygo.FocusOptions{PreventScroll: true}, e.c)
	}
	if e.p.OnClose != nil {
		e.p.OnClose()
	}
	e.c.Invalidate()
}

func (e editor) thumbnail(root mygo.Element) {
	c, s := e.c, e.viewState
	preview := mygo.ButtonBase(c.Key("preview")).Absolute().Left(0).Top(0).Right(0).Bottom(0).Bind(&e.preview).
		Label(e.title("文档画板")).Tooltip("双击打开画板").KeyShortcuts(0, mygo.KeyEnter).FocusRing(false)
	var labels []string
	for _, shape := range s.scene {
		if shape.Text != "" {
			labels = append(labels, strings.ReplaceAll(shape.Text, "\n", " "))
		}
	}
	preview.Description(strings.Join(labels, "，"))
	if preview.FocusVisible() {
		theme.ApplyFocusRing(preview, e.t, false)
	}
	preview.Draw(func(p *mygo.Painter, r mygo.Rect) {
		e.drawing.fit(p, r, s.scene, 16, e.t.BoardFilter, e.p.Image)
	})
	if len(s.scene) == 0 {
		preview.Children(func() { mygo.Text(c, "空画板").FontSize(13).TextColor(theme.Color(e.t.Colors.MutedForeground)) })
	}
	if preview.DoubleClicked() || preview.Shortcut(0, mygo.KeyEnter) || preview.Shortcut(0, mygo.KeySpace) {
		e.open()
		return
	}
	edit := ui.Button(c.Key("edit"), "编辑", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeTool, Icon: "whiteboard"}).Absolute().Top(10).Right(10)
	if !root.Hovered() && !root.FocusWithin() {
		edit.Opacity(0)
	}
	if edit.Clicked() {
		e.open()
	}
}

func (e editor) editor(root mygo.Element) {
	c, s := e.c, e.viewState
	if s.active == nil {
		s.take()
	}
	root.ObserveInput(func(ev mygo.InputEvent) {
		switch ev.Kind {
		case mygo.InputPointerDown, mygo.InputKeyDown, mygo.InputCommand:
			s.take()
		}
	})
	ink := theme.Color(e.t.Colors.Ring)
	canvas := mygo.Box(c.Key("canvas")).Absolute().Left(0).Top(0).Right(0).Bottom(0).Focusable().Bind(&e.canvas).OnUnmount(s.release).
		Role(mygo.RoleGroup).RoleDescription("可编辑画板").Label(e.title("画板画布")).FocusRing(false)
	description := "按 [ 或 ] 选择图形，方向键移动，回车编辑文字。"
	if i := s.scene.index(s.selected); i >= 0 {
		description += " 当前选中" + toolLabel(s.scene[i].Kind) + " " + s.scene[i].Text
	}
	canvas.Description(description).Cursor(e.cursor()).HandleInput(e.input)
	if canvas.FocusVisible() {
		theme.ApplyFocusRing(canvas, e.t, false)
	}
	if canvas.FocusLeft() {
		e.space = false
	}
	// Layout and paint share the same camera. InputEvent.X/Y are always
	// relative to this element, even when its parent is a scrolled document.
	size := canvas.Bounds()
	if size.W > 0 && size.H > 0 {
		e.sizeCamera(size)
	}
	canvas.Draw(func(p *mygo.Painter, r mygo.Rect) {
		e.sizeCamera(r)
		var selected, editing string
		if s.active == s {
			selected = s.selected
		}
		if s.edit != nil {
			editing = s.selected
		}
		e.drawing.paint(p, r, s.display(), s.view, e.t.BoardFilter, e.p.Image, selected, editing, ink)
	})
	if s.edit != nil {
		e.textEditor()
	}
	w := root.Bounds().W
	if w <= 0 {
		w, _ = c.Size()
	}
	e.chrome(w)
}

func (e editor) sizeCamera(r mygo.Rect) {
	v := &e.view
	v.size = point(r.W, r.H)
	if v.scale == 0 {
		e.fit()
		e.c.Invalidate()
	}
}

func (e editor) cursor() mygo.Cursor {
	if e.space || e.tool == handTool {
		if e.drag != nil {
			return mygo.CursorGrabbing
		}
		return mygo.CursorGrab
	}
	switch e.tool {
	case selectTool:
		return mygo.CursorDefault
	case Text:
		return mygo.CursorText
	default:
		return mygo.CursorCrosshair
	}
}

func (e editor) focusCanvas() {
	e.take()
	e.canvas.FocusWith(mygo.FocusOptions{PreventScroll: true}, e.c)
}

func (e editor) textEditor() {
	c, s := e.c, e.viewState
	edit := s.edit
	shape := edit.work[edit.index]
	r := edit.work.bounds(shape)
	v := s.view
	if v.scale == 0 {
		return
	}
	if shape.Kind == Frame {
		r.Y -= 30
		r.H = 28
	}
	if shape.Kind == Arrow {
		m := center(r)
		r = mygo.Rect{X: m.X - 70, Y: m.Y - 32, W: 140, H: 32}
	}
	left := v.local(point(r.X, r.Y))
	w := min(max(72, r.W*v.scale), max(72, v.size.X-8))
	h := min(max(38, r.H*v.scale), max(38, v.size.Y-8))
	ink := sceneColor(inkColor(shape.Stroke), e.t.BoardFilter)
	field := mygo.TextAreaBufferBase(c.Key("label-editor"), edit.text).Label("画板文字").Absolute().
		Left(max(3, min(left.X, v.size.X-w-3))).Top(max(3, min(left.Y, v.size.Y-h-3))).Size(w, h).
		Font(boardFont).FontSize(max(8, labelSize(shape)*v.scale)).LineHeight(1.25).Padding(4, 6).
		TextColor(ink).CaretColor(ink).
		SelectionColor(theme.Color(e.t.Colors.Selection)).FocusRing(false)
	if shape.Kind != Text && shape.Kind != Frame {
		field.TextAlign(mygo.Center)
	}
	theme.Surface(field, theme.Color(e.t.Colors.Popover), 4)
	theme.ApplyFocusRing(field, e.t, false)
	if edit.focus {
		// A press and release can arrive together, before the pending canvas
		// focus has run. The new text field owns the keyboard from this frame.
		e.canvas.CancelFocus(c)
		field.Focus(mygo.FocusOptions{PreventScroll: true})
		edit.focus = false
	}
	if field.Shortcut(0, mygo.KeyEscape) || field.Shortcut(mygo.Cmd, mygo.KeyEnter) {
		e.notify(s.finishLabel())
		e.focusCanvas()
		c.Invalidate()
	} else if field.FocusLeft() {
		e.notify(s.finishLabel())
		c.Invalidate()
	}
}

func (e editor) input(ev mygo.InputEvent) bool {
	s := e.viewState
	at := point(ev.X, ev.Y)
	switch ev.Kind {
	case mygo.InputPointerDown:
		if ev.Button != 0 && ev.Button != 2 || s.view.scale == 0 {
			return false
		}
		e.notify(s.finishLabel())
		e.focusCanvas()
		s.begin(at, ev.Clicks, e.space || ev.Button == 2)
	case mygo.InputPointerMove:
		if s.drag == nil {
			return false
		}
		s.move(at)
	case mygo.InputPointerUp:
		if s.drag == nil {
			return false
		}
		e.notify(s.end(at, ev.Canceled))
	case mygo.InputZoom:
		s.view.zoomAt(s.view.zoom()*ev.Scale, at)
	case mygo.InputScroll:
		if ev.Mods&(mygo.Ctrl|mygo.Super) != 0 {
			s.view.zoomAt(s.view.zoom()*float32(math.Exp(float64(-ev.DY)*.012)), at)
		} else {
			s.view.center = add(s.view.center, mul(point(ev.DX, ev.DY), 1/s.view.zoom()))
		}
	case mygo.InputKeyDown:
		return e.key(ev)
	case mygo.InputKeyUp:
		if ev.Key != mygo.KeySpace {
			return false
		}
		e.space = false
	case mygo.InputCommand:
		switch ev.Text {
		case "undo":
			e.notify(s.Undo())
		case "redo":
			e.notify(s.Redo())
		default:
			return false
		}
	default:
		return false
	}
	return true
}

func (e editor) key(ev mygo.InputEvent) bool {
	s := e.viewState
	if ev.Mods&mygo.Cmd != 0 {
		switch ev.Key {
		case mygo.KeyZ:
			if ev.Mods&mygo.Shift != 0 {
				e.notify(s.Redo())
			} else {
				e.notify(s.Undo())
			}
		case mygo.KeyY:
			e.notify(s.Redo())
		case mygo.KeyEqual:
			e.zoom(1.2)
		case mygo.KeyMinus:
			e.zoom(1 / 1.2)
		case mygo.Key0:
			s.view.zoomAt(1, mul(s.view.size, .5))
		default:
			return false
		}
		return true
	}
	if ev.Mods == mygo.Shift && ev.Key == mygo.Key1 {
		s.fit()
		return true
	}
	if ev.Mods & ^mygo.Shift != 0 {
		return false
	}
	selected := s.scene.index(s.selected)
	switch ev.Key {
	case mygo.KeyEscape:
		switch {
		case s.drag != nil:
			s.end(s.drag.pointer, true)
		case s.popup != "":
			s.popup = ""
		case selected >= 0 || s.tool != selectTool:
			s.choose(selectTool)
		case !e.standalone || e.p.OnClose != nil:
			e.close()
		default:
			return false
		}
	case mygo.KeyEnter:
		if selected < 0 || !s.scene[selected].Kind.labelable() {
			return false
		}
		s.beginLabel(slices.Clone(s.scene), selected, false)
	case mygo.KeyDelete, mygo.KeyBackspace:
		if selected < 0 {
			return false
		}
		s.commit(s.scene.without(selected))
		s.selected = ""
		e.notify(true)
	case mygo.KeyBracketLeft, mygo.KeyBracketRight:
		if len(s.scene) == 0 {
			return false
		}
		step := 1
		if ev.Key == mygo.KeyBracketLeft {
			step = -1
			if selected < 0 {
				selected = 0
			}
		}
		s.selected = s.scene[(selected+len(s.scene)+step)%len(s.scene)].ID
	case mygo.KeyUp, mygo.KeyDown, mygo.KeyLeft, mygo.KeyRight:
		if selected < 0 {
			return false
		}
		step := float32(1)
		if ev.Mods&mygo.Shift != 0 {
			step = 5
		}
		delta := mygo.Point{}
		switch ev.Key {
		case mygo.KeyUp:
			delta.Y = -step
		case mygo.KeyDown:
			delta.Y = step
		case mygo.KeyLeft:
			delta.X = -step
		case mygo.KeyRight:
			delta.X = step
		}
		next := s.scene.moved(selected, delta)
		next.assignFrame(selected)
		s.commit(next)
		e.notify(true)
	case mygo.KeySpace:
		e.space = true
	case mygo.KeyQ:
		if !ev.Repeat {
			s.locked = !s.locked
		}
	default:
		if ev.Mods != 0 {
			return false
		}
		for _, tool := range boardTools() {
			if tool.letter == ev.Key || tool.digit == ev.Key && tool.digit != 0 {
				e.activate(tool.kind)
				return true
			}
		}
		return false
	}
	return true
}

func (e editor) zoom(factor float32) { e.view.zoomAt(e.view.zoom()*factor, mul(e.view.size, .5)) }

func (e editor) activate(tool Kind) {
	s := e.viewState
	s.take()
	e.notify(s.finishLabel())
	if tool == Image {
		if e.p.ChooseImage == nil || e.p.Image == nil {
			return
		}
		key := e.p.ChooseImage()
		if key == "" {
			return
		}
		bitmap := e.p.Image(key)
		if bitmap == nil {
			return
		}
		w, h := bitmap.Size()
		scale := min(float32(1), 260/float32(max(1, w, h)))
		s.asset, s.assetSize = key, point(float32(w)*scale, float32(h)*scale)
	}
	s.choose(tool)
	e.focusCanvas()
	e.c.Invalidate()
}

func (e editor) zoomLabel() string { return fmt.Sprintf("%.0f%%", e.view.zoom()*100) }
