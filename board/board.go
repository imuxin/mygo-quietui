package board

import (
	"math"
	"runtime"
	"slices"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Props configures a document slot or a standalone canvas. Height overrides
// the current surface's default height. OnChange receives one independent
// snapshot per committed gesture, including undo and redo. Image resolves a
// stored asset key. ChooseImage supplies a key to place and returns "" on cancel.
type Props struct {
	// ReadOnly opens a fitted view of the scene without mounting the drawing tools.
	ReadOnly ui.ReadOnly
	// Fullscreen opens a block in its document pane instead of expanding the thumbnail in place.
	Fullscreen      *ui.FullscreenHost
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
func Block(state *State, props ...Props) mygo.Element {
	return surface(state, false, props)
}

// Canvas draws the expanded editor directly. A nil State belongs to the element.
func Canvas(state *State, props ...Props) mygo.Element {
	return surface(state, true, props)
}

func surface(st *State, standalone bool, props []Props) mygo.Element {
	root := mygo.Box().Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true)).Group()
	if !root.Valid() {
		return root
	}
	var p Props
	if len(props) > 0 {
		p = props[0]
	}
	if st == nil {
		st = &State{}
	}
	c := mygo.Current()
	st.ensureSignals()

	curTheme := theme.Bound()

	v := newViewState(st, c, p, curTheme, standalone)
	mygo.OnCleanup(v.detach)

	isExpanded := func() bool {
		if standalone {
			return true
		}
		return st.expanded()
	}

	root.ObserveInput(v.observeInput)

	root.Style(
		s.Overflow(s.Clip),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color { return theme.Color(curTheme().Colors.Border) }),
		s.Height(func() s.Length {
			if p.Height > 0 {
				return s.Px(p.Height)
			}
			if isExpanded() {
				return s.Px(510)
			}
			return s.Px(360)
		}),
	)
	theme.SurfaceFunc(root,
		func() s.Color { return sceneColor(s.RGB(255, 255, 255), curTheme().BoardFilter) },
		func() float32 { return 8 },
	)

	rootSize := root.Size()
	winSize := c.Size()
	chromeWidth := mygo.NewMemo(func() float32 {
		if w := rootSize.Get().Width; w > 0 {
			return w
		}
		return winSize.Get().Width
	})

	root.Children(func() {
		if !standalone && p.Fullscreen != nil {
			v.paneEditor()
			return
		}
		mygo.Show(isExpanded, func() {
			v.mountEditor(chromeWidth)
		}, func() {
			v.mountThumbnail(v.open)
		})
	})
	return root
}

func (v *viewState) observeInput(ev mygo.InputEvent) {
	if !v.standalone && !v.state.Expanded {
		return
	}
	switch ev.Kind {
	case mygo.InputPointerDown, mygo.InputKeyDown, mygo.InputCommand:
		v.take()
	}
	// On macOS, MyGo's commandKey already forwards Edit menu undo/redo to
	// KeyEvent (Cmd+Z / Cmd+Shift+Z) on the focused element.
	if runtime.GOOS != "darwin" && ev.Kind == mygo.InputCommand && v.canvas.Focused() {
		switch ev.Text {
		case "undo":
			v.notify(v.undo())
		case "redo":
			v.notify(v.redo())
		}
	}
}

func (v *viewState) title(fallback string) string {
	if v.p.Label != "" {
		return v.p.Label
	}
	return fallback
}

func (v *viewState) open() {
	v.pendingCanvasFocus = true
	v.pendingPreviewFocus = false
	v.state.claimIfIdle(v)
	v.syncInspected()
	v.state.setExpandedNow(true)
	if v.p.OnOpen != nil {
		v.p.OnOpen()
	}
}

func (v *viewState) close() {
	v.notify(v.finishLabel())
	v.release()
	if !v.standalone {
		v.pendingPreviewFocus = true
	}
	v.state.setExpandedNow(false)
	if v.p.OnClose != nil {
		v.p.OnClose()
	}
}

func (v *viewState) paneEditor() {
	open := mygo.NewSignal(false)
	v.mountThumbnail(func() {
		open.Set(true)
		if v.p.OnOpen != nil {
			v.p.OnOpen()
		}
	})
	v.p.Fullscreen.Bind(open, func(_, panel mygo.Element) {
		panel.Label(v.title(locale.Board())).Style(s.Background(s.Palette.Background))
		closeBoard := func() { open.Set(false) }
		mygo.Row().Style(s.Width(s.Fill), s.Padding(6, 12), s.Align(s.Center)).Children(func() {
			ui.Button(locale.BackToText(), ui.ButtonProps{Variant: ui.ButtonGhost, Icon: "arrow-left"}).OnClick(closeBoard)
		})
		props := v.p
		props.Fullscreen, props.OnOpen, props.OnClose = nil, nil, closeBoard
		props.Height = 0
		mygo.Show(props.ReadOnly.Active, func() {
			v.fitPreview(mygo.Box().Label(v.title(locale.Board())).Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0)))
		}, func() { Canvas(v.state, props).Style(s.Grow(1), s.Basis(0), s.MinHeight(0)) })
		if v.p.OnClose != nil {
			mygo.OnCleanup(v.p.OnClose)
		}
	})
}

func (v *viewState) fitPreview(preview mygo.Element) {
	var paintedTheme *token.Theme
	mygo.Effect(func() {
		v.state.track()
		paintedTheme = v.theme()
		preview.Repaint()
	})
	preview.Draw(func(p *mygo.Painter, r mygo.Rect) {
		v.drawing.fit(p, r, v.state.currentScene(), 16, paintedTheme.BoardFilter, v.p.Image)
	})
}

func (v *viewState) mountThumbnail(open func()) {
	var preview mygo.Element
	preview = mygo.ButtonBase().Key("preview").Ref(&v.preview).
		Label(v.title(locale.DocumentBoard())).Tooltip(locale.DoubleClickToOpenTheBoard()).KeyShortcuts(0, mygo.KeyEnter).FocusRing(false)
	if v.pendingPreviewFocus {
		v.pendingPreviewFocus = false
		preview.AutoFocus(mygo.FocusOptions{PreventScroll: true})
	}
	preview.Description(v.state.previewDescription)
	preview.Style(
		s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
		s.Dynamic(func() s.Attr {
			return s.FocusVisible(theme.FocusRingAttr(v.theme(), false))
		}),
	)
	v.fitPreview(preview)
	preview.OnPointer(func(ev mygo.PointerEvent) {
		if ev.Kind == mygo.PointerPress && ev.Button == 0 && ev.Clicks == 2 {
			open()
		}
	})
	preview.OnShortcut(0, mygo.KeyEnter, open)
	preview.OnShortcut(0, mygo.KeySpace, open)
	preview.Children(func() {
		mygo.Show(v.state.isEmpty, func() {
			mygo.Text(locale.EmptyBoard()).Style(
				s.FontSize(13),
				s.TextColor(func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }),
			)
		})
	})

	edit := ui.Button(locale.Edit(), ui.ButtonProps{
		Variant: ui.ButtonOutline,
		Size:    ui.SizeTool,
		Icon:    "whiteboard",
	}).Key("edit").Style(
		s.Position(s.Absolute), s.Top(10), s.Right(10),
		s.Opacity(0),
		s.GroupHover(s.Opacity(1)),
		s.GroupFocusWithin(s.Opacity(1)),
	).OnClick(open)
	v.p.ReadOnly.Hide(edit)
}

func (v *viewState) mountEditor(chromeWidth *mygo.Memo[float32]) {
	v.state.claimIfIdle(v)
	mygo.OnCleanup(v.releaseState)

	var canvas mygo.Element
	canvas = mygo.Box().Key("canvas").Ref(&v.canvas).Focusable().
		Role(mygo.RoleGroup).RoleDescription(locale.EditableBoard()).Label(v.title(locale.BoardCanvas())).FocusRing(false)
	if v.pendingCanvasFocus {
		v.pendingCanvasFocus = false
		canvas.AutoFocus(mygo.FocusOptions{PreventScroll: true})
	}
	canvas.Description(v.state.canvasDescription)
	canvas.Style(
		s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
		s.Cursor(v.cursorSig),
		s.Dynamic(func() s.Attr {
			return s.FocusVisible(theme.FocusRingAttr(v.theme(), false))
		}),
	)
	canvas.OnFocusLeave(func() {
		if v.space {
			v.space = false
			v.syncCursor()
		}
	})
	canvas.OnPointer(v.pointer)
	canvas.OnPinch(v.pinch)
	canvas.OnScroll(v.scroll)
	canvas.OnKey(v.key)
	canvas.OnKeyUp(func(ev mygo.KeyEvent) bool {
		if ev.Key != mygo.KeySpace {
			return false
		}
		v.space = false
		v.syncCursor()
		return true
	})

	// Layout and paint share the same camera. Pointer coordinates are always
	// relative to this element, even when its parent is a scrolled document.
	canvasSize := canvas.Size()
	mygo.Watch(canvasSize.Get, func(sz, _ mygo.Size) {
		if sz.Width <= 0 || sz.Height <= 0 {
			return
		}
		v.sizeCamera(sz.Width, sz.Height)
		v.syncZoom()
		v.syncCameraForEdit()
		v.repaintCanvas()
	})

	var paintedTheme *token.Theme
	mygo.Effect(func() {
		v.state.track()
		paintedTheme = v.theme()
		canvas.Repaint()
	})
	canvas.Draw(func(p *mygo.Painter, r mygo.Rect) {
		if r.W > 0 && r.H > 0 {
			v.sizeCamera(r.W, r.H)
		}
		t := paintedTheme
		var selected, editing string
		if v.state.isActive(v) {
			selected = v.state.selectedID()
		}
		if v.edit != nil {
			editing = v.state.selectedID()
		}
		v.drawing.paint(p, r, v.display(), v.view, t.BoardFilter, v.p.Image, selected, editing, theme.Color(t.Colors.Ring))
	})

	mygo.DynamicOn(v.editSig.Get, func(edit *labelEdit) {
		if edit != nil {
			v.mountTextEditor(edit)
		}
	})
	v.mountChrome(chromeWidth)
}

func (v *viewState) cursor() s.CursorShape {
	if v.space || v.tool == handTool {
		if v.drag != nil {
			return s.CursorGrabbing
		}
		return s.CursorGrab
	}
	switch v.tool {
	case selectTool:
		return s.CursorDefault
	case Text:
		return s.CursorText
	default:
		return s.CursorCrosshair
	}
}

func (v *viewState) focusCanvas() {
	v.take()
	if v.canvas.Valid() {
		v.canvas.Focus(mygo.FocusOptions{PreventScroll: true})
	} else {
		v.pendingCanvasFocus = true
	}
}

func (v *viewState) mountTextEditor(edit *labelEdit) {
	shape := edit.work[edit.index]
	baseRect := edit.work.bounds(shape)
	if shape.Kind == Frame {
		baseRect.Y -= 30
		baseRect.H = 28
	}
	if shape.Kind == Arrow {
		m := center(baseRect)
		baseRect = mygo.Rect{X: m.X - 70, Y: m.Y - 32, W: 140, H: 32}
	}
	textAlign := s.Center
	if shape.Kind == Text || shape.Kind == Frame {
		textAlign = s.Start
	}

	field := mygo.TextAreaBufferBase(edit.text)
	field.Key("label-editor").Label(locale.BoardText()).FocusRing(false).AutoFocus(mygo.FocusOptions{PreventScroll: true})
	if end := edit.text.Len(); end > 0 {
		field.SetTextSelection(end, end)
	}
	field.Style(
		s.Position(s.Absolute),
		s.Font(boardFont),
		s.LineHeight(1.25),
		s.Padding(4, 6),
		s.TextAlign(textAlign),
		s.Dynamic(func() s.Attr {
			v.cameraRev.Get()
			t := v.theme()
			cam := v.view
			scale := cam.zoom()
			left := cam.local(point(baseRect.X, baseRect.Y))
			maxW := max(72, cam.size.X-8)
			maxH := max(38, cam.size.Y-8)
			w := min(max(72, baseRect.W*scale), maxW)
			h := min(max(38, baseRect.H*scale), maxH)
			x := left.X
			y := left.Y
			if cam.size.X > 0 {
				x = max(3, min(x, cam.size.X-w-3))
			}
			if cam.size.Y > 0 {
				y = max(3, min(y, cam.size.Y-h-3))
			}
			ink := sceneColor(inkColor(shape.Stroke), t.BoardFilter)
			return s.Of(
				s.Left(s.Offset(x)),
				s.Top(s.Offset(y)),
				s.Width(w),
				s.Height(h),
				s.FontSize(max(8, labelSize(shape)*scale)),
				s.TextColor(ink),
				s.CaretColor(ink),
				s.SelectionColor(theme.Color(t.Colors.Selection)),
				theme.FocusRingAttr(t, false),
			)
		}),
	)
	theme.SurfaceFunc(field.Element,
		func() s.Color { return theme.Color(v.theme().Colors.Popover) },
		func() float32 { return 4 },
	)

	commitAndFocus := func() {
		v.notify(v.finishLabel())
		v.focusCanvas()
	}
	field.OnSubmit(commitAndFocus)
	field.OnShortcut(0, mygo.KeyEscape, commitAndFocus)
	field.OnFocusLeave(func() {
		if v.edit == edit {
			v.notify(v.finishLabel())
		}
	})
}

func (v *viewState) pointer(ev mygo.PointerEvent) {
	if ev.Kind == mygo.PointerPress {
		v.pressure = 0
	}
	if ev.Pointer == mygo.PointerPen && ev.Pressure > 0 {
		v.pressure = ev.Pressure
	}
	at := point(ev.X, ev.Y)
	switch ev.Kind {
	case mygo.PointerPress:
		if v.view.scale == 0 {
			if b := v.canvas.Bounds(); b.W > 0 && b.H > 0 {
				v.sizeCamera(b.W, b.H)
				v.syncZoom()
			}
		}
		if (ev.Button != 0 && ev.Button != 2) || v.view.scale == 0 {
			return
		}
		v.notify(v.finishLabel())
		v.focusCanvas()
		v.begin(at, ev.Clicks, v.space || ev.Button == 2)
		v.syncCursor()
		v.repaintCanvas()
	case mygo.PointerMove:
		if v.drag == nil {
			return
		}
		v.move(at)
		if v.drag.tool == handTool {
			v.syncCameraForEdit()
		}
		v.repaintCanvas()
	case mygo.PointerRelease:
		if v.drag == nil {
			return
		}
		v.notify(v.end(at, false))
		v.syncCursor()
		v.repaintCanvas()
	case mygo.PointerCancel:
		if v.drag == nil {
			return
		}
		wasHand := v.drag.tool == handTool
		v.notify(v.end(at, true))
		if wasHand {
			v.syncCameraForEdit()
		}
		v.syncCursor()
		v.repaintCanvas()
	}
}

func (v *viewState) pinch(ev mygo.Pinch) {
	v.view.zoomAt(v.view.zoom()*ev.Scale, point(ev.X, ev.Y))
	v.syncZoom()
	v.syncCameraForEdit()
	v.repaintCanvas()
}

func (v *viewState) scroll(ev mygo.ScrollEvent) bool {
	at := point(ev.X, ev.Y)
	if ev.Mods&(mygo.Ctrl|mygo.Super) != 0 {
		v.view.zoomAt(v.view.zoom()*float32(math.Exp(float64(-ev.DY)*.012)), at)
		v.syncZoom()
	} else {
		v.view.center = add(v.view.center, mul(point(ev.DX, ev.DY), 1/v.view.zoom()))
	}
	v.syncCameraForEdit()
	v.repaintCanvas()
	return true
}

func (v *viewState) key(ev mygo.KeyEvent) bool {
	if ev.Mods&mygo.Cmd != 0 {
		switch ev.Key {
		case mygo.KeyF:
			v.findOpen.Set(!v.findOpen.Peek())
		case mygo.KeyZ:
			if ev.Mods&mygo.Shift != 0 {
				v.notify(v.redo())
			} else {
				v.notify(v.undo())
			}
		case mygo.KeyY:
			v.notify(v.redo())
		case mygo.KeyEqual:
			v.zoom(1.2)
		case mygo.KeyMinus:
			v.zoom(1 / 1.2)
		case mygo.Key0:
			v.view.zoomAt(1, mul(v.view.size, .5))
			v.syncZoom()
			v.syncCameraForEdit()
			v.repaintCanvas()
		default:
			return false
		}
		return true
	}
	if ev.Mods == mygo.Shift && ev.Key == mygo.Key1 {
		v.fit()
		v.syncZoom()
		v.syncCameraForEdit()
		v.repaintCanvas()
		return true
	}
	if ev.Mods & ^mygo.Shift != 0 {
		return false
	}
	shape, selected, hasSelection := v.state.selectedShape()
	switch ev.Key {
	case mygo.KeyEscape:
		switch {
		case v.drag != nil:
			wasHand := v.drag.tool == handTool
			v.end(v.drag.pointer, true)
			if wasHand {
				v.syncCameraForEdit()
			}
			v.syncCursor()
			v.repaintCanvas()
		case v.closePopups():
		case hasSelection || v.tool != selectTool:
			v.choose(selectTool)
		case !v.standalone || v.p.OnClose != nil:
			v.close()
		default:
			return false
		}
	case mygo.KeyEnter:
		if !hasSelection || !shape.Kind.labelable() {
			return false
		}
		v.beginLabel(slices.Clone(v.state.currentScene()), selected, false)
	case mygo.KeyDelete, mygo.KeyBackspace:
		if !v.state.deleteSelected() {
			return false
		}
		v.notify(true)
	case mygo.KeyBracketLeft:
		return v.state.cycleSelection(-1)
	case mygo.KeyBracketRight:
		return v.state.cycleSelection(1)
	case mygo.KeyUp, mygo.KeyDown, mygo.KeyLeft, mygo.KeyRight:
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
		if !v.state.nudgeSelected(delta) {
			return false
		}
		v.notify(true)
	case mygo.KeySpace:
		v.space = true
		v.syncCursor()
	case mygo.KeyQ:
		if !ev.Repeat {
			v.setLocked(!v.locked)
		}
	default:
		if ev.Mods != 0 {
			return false
		}
		for _, tool := range boardTools() {
			if tool.letter == ev.Key || tool.digit == ev.Key && tool.digit != 0 {
				v.activate(tool.kind)
				return true
			}
		}
		return false
	}
	return true
}

func (v *viewState) zoom(factor float32) {
	v.view.zoomAt(v.view.zoom()*factor, mul(v.view.size, .5))
	v.syncZoom()
	v.syncCameraForEdit()
	v.repaintCanvas()
}

func (v *viewState) activate(tool Kind) {
	v.take()
	v.notify(v.finishLabel())
	if tool == Image {
		if v.p.ChooseImage == nil || v.p.Image == nil {
			return
		}
		key := v.p.ChooseImage()
		if key == "" {
			return
		}
		bitmap := v.p.Image(key)
		if bitmap == nil {
			return
		}
		w, h := bitmap.Size()
		scale := min(float32(1), 260/float32(max(1, w, h)))
		v.asset, v.assetSize = key, point(float32(w)*scale, float32(h)*scale)
	}
	v.choose(tool)
	v.focusCanvas()
}
