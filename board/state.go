package board

import (
	"fmt"
	"slices"

	mygo "github.com/egoist/mygo/ui"
)

const (
	selectTool Kind = ""
	handTool   Kind = "hand"
	eraserTool Kind = "eraser"
)

// State shares a board's committed scene, history and selection across its
// views. Its zero value is an empty document block. A host may set Expanded
// to open or close Block, or render Canvas in a separate document pane.
type State struct {
	Expanded     bool
	scene        Scene
	past, future []Scene
	nextID       uint64
	selected     string
	active       *viewState
	lastZoom     float32
	generation   uint64
}

// Each mounted surface has its own controls, camera and unfinished gesture.
// Only the active view can write a draft back to the shared scene.
type viewState struct {
	*State
	generation               uint64
	onChange                 func(Scene)
	drawing                  drawing
	canvas, preview          mygo.Handle
	space                    bool
	tool                     Kind
	locked                   bool
	popup                    string
	stroke, fill, stickyFill mygo.Color
	asset                    string
	assetSize                mygo.Point
	view                     camera
	drag                     *gesture
	edit                     *labelEdit
}

// NewState takes an independent copy of scene.
func NewState(scene Scene) *State { s := &State{}; s.SetScene(scene); return s }

// SetScene replaces the document content. Pending gestures, selection and
// history belong to the previous content and are discarded. Expanded is kept.
func (s *State) SetScene(scene Scene) {
	if s == nil {
		return
	}
	if s.active != nil {
		s.active.release()
	}
	*s = State{Expanded: s.Expanded, scene: scene.clone(), generation: s.generation + 1}
	seen := make(map[string]bool, len(scene))
	for i := range s.scene {
		e := &s.scene[i]
		if e.ID == "" || seen[e.ID] {
			e.ID = s.newID()
		}
		seen[e.ID] = true
	}
}

func (s *State) newID() string {
	for {
		s.nextID++
		id := fmt.Sprintf("board-%d", s.nextID)
		if s.scene.index(id) < 0 {
			return id
		}
	}
}

// Snapshot returns independent, committed document content, suitable for storage.
func (s *State) Snapshot() Scene {
	if s == nil {
		return nil
	}
	return s.scene.clone()
}

func (s *State) commit(next Scene) {
	s.past = append(s.past, s.scene)
	s.scene, s.future = next, nil
}

// Undo reverses one completed gesture or text edit.
func (s *State) Undo() bool {
	if s == nil || len(s.past) == 0 {
		return false
	}
	s.future = append(s.future, s.scene)
	i := len(s.past) - 1
	s.scene, s.past[i] = s.past[i], nil
	s.past = s.past[:i]
	s.afterHistory()
	return true
}

// Redo reapplies the most recently undone edit.
func (s *State) Redo() bool {
	if s == nil || len(s.future) == 0 {
		return false
	}
	s.past = append(s.past, s.scene)
	i := len(s.future) - 1
	s.scene, s.future[i] = s.future[i], nil
	s.future = s.future[:i]
	s.afterHistory()
	return true
}

func (s *State) afterHistory() {
	if s.active != nil {
		s.active.cancelGesture()
		s.active.edit = nil
	}
	if s.scene.index(s.selected) < 0 {
		s.selected = ""
	}
}

func (v *viewState) bind(s *State, onChange func(Scene)) {
	if v.State != s || v.generation != s.generation {
		v.release()
		v.preview.CancelFocus()
		*v = viewState{State: s, generation: s.generation, canvas: v.canvas, preview: v.preview}
	}
	v.onChange = onChange
}

func (v *viewState) take() {
	if v.active == v {
		return
	}
	if previous := v.active; previous != nil {
		previous.notify(previous.finishLabel())
		previous.release()
	}
	v.active = v
}

// Removing the canvas cancels unfinished work. A replacement canvas may
// already have taken ownership during the frame that removed this one.
func (v *viewState) release() {
	if v.State == nil {
		return
	}
	v.canvas.CancelFocus()
	v.cancelGesture()
	v.edit, v.popup, v.space = nil, "", false
	if v.active == v {
		v.lastZoom = v.view.zoom()
		v.active = nil
		if v.scene.index(v.selected) < 0 {
			v.selected = ""
		}
	}
}

func (v *viewState) cancelGesture() {
	if v.drag != nil {
		v.end(v.drag.pointer, true)
	}
}

func (v *viewState) notify(changed bool) {
	if changed && v.onChange != nil {
		v.onChange(v.Snapshot())
	}
}

func (s *viewState) display() Scene {
	if s.edit != nil {
		return s.edit.work
	}
	if s.drag != nil && s.drag.work != nil {
		return s.drag.work
	}
	return s.scene
}

type camera struct {
	center, size mygo.Point
	scale        float32
}

func fitted(scene Scene, size mygo.Point, padx, pady float32) camera {
	r := scene.extent()
	scale := min(float32(1), max(1, size.X-2*padx)/max(1, r.W), max(1, size.Y-2*pady)/max(1, r.H))
	return camera{center: center(r), size: size, scale: scale}
}

func (v camera) world(local mygo.Point) mygo.Point {
	return add(v.center, mul(sub(local, mul(v.size, .5)), 1/v.scale))
}
func (v camera) local(p mygo.Point) mygo.Point {
	return add(mul(v.size, .5), mul(sub(p, v.center), v.scale))
}
func (v *camera) zoomAt(scale float32, anchor mygo.Point) {
	if v.scale <= 0 {
		return
	}
	fixed := v.world(anchor)
	v.scale = max(.1, min(8, scale))
	v.center = add(v.center, sub(fixed, v.world(anchor)))
}

// Zoom reports the last active canvas's scale, with 1 representing 100%.
func (s *State) Zoom() float32 {
	if s != nil {
		if s.active != nil {
			return s.active.view.zoom()
		}
		if s.lastZoom != 0 {
			return s.lastZoom
		}
	}
	return 1
}

func (v camera) zoom() float32 {
	if v.scale == 0 {
		return 1
	}
	return v.scale
}

func (s *viewState) fit() { s.view = fitted(s.scene, s.view.size, 28, 55) }

func (s *viewState) choose(tool Kind) {
	s.tool, s.selected, s.popup, s.drag = tool, "", "", nil
}

type gesture struct {
	tool                        Kind
	start, pointer, startCenter mygo.Point
	index                       int
	work                        Scene
	moved                       bool
}

type labelEdit struct {
	work           Scene
	index          int
	text           *mygo.TextBuffer
	created, focus bool
}

func (s *viewState) beginLabel(work Scene, index int, created bool) {
	s.edit = &labelEdit{work: work, index: index, text: mygo.NewTextBuffer(work[index].Text), created: created, focus: true}
	s.selected = work[index].ID
}

func (s *viewState) finishLabel() bool {
	e := s.edit
	if e == nil {
		return false
	}
	s.edit = nil
	shape := &e.work[e.index]
	// Native input updates the buffer before a click can finish this edit,
	// even when both events arrive before the next frame.
	text := e.text.String()
	if !e.created && shape.Text == text {
		return false
	}
	if shape.Kind == Text && text == "" {
		s.selected = ""
		if e.created {
			return false
		}
		s.commit(e.work.without(e.index))
		return true
	}
	shape.Text = text
	if shape.Kind == Text || shape.Kind == Sticky {
		// A long label grows the paper or the text box as the native editor wraps.
		layout := shapeLabel(*shape)
		_, h := layout.Size()
		shape.Box.H = max(shape.Box.H, h+12)
	}
	s.commit(e.work)
	return true
}

func (s *viewState) newShape(tool Kind, at mygo.Point) Shape {
	w, h := float32(136), float32(76)
	switch tool {
	case Sticky:
		w, h = 150, 150
	case Text:
		w, h = 172, 38
	case Frame:
		w, h = 210, 138
	case Image:
		w, h = s.assetSize.X, s.assetSize.Y
	}
	e := Shape{ID: s.newID(), Kind: tool, Box: mygo.Rect{X: at.X, Y: at.Y, W: w, H: h}, Stroke: s.stroke, Fill: s.fill}
	if tool.linear() {
		e.Box.W, e.Box.H = 0, 0
		e.Points = []mygo.Point{{}, {X: 1}}
	} else if tool != Text {
		e.Box.X -= w / 2
		e.Box.Y -= h / 2
	}
	switch tool {
	case Frame:
		e.Text = "画框"
	case Image:
		e.ImageKey = s.asset
	case Sticky:
		e.Fill = s.stickyFill
	}
	return e
}

func (s *viewState) begin(at mygo.Point, clicks int, pan bool) {
	s.popup = ""
	tool := s.tool
	if pan {
		tool = handTool
	}
	world := s.view.world(at)
	g := &gesture{tool: tool, start: world, pointer: at, startCenter: s.view.center, index: -1}
	s.drag = g
	switch tool {
	case handTool:
		return
	case selectTool, eraserTool:
		g.index = s.scene.hit(world, 6/s.view.scale, false)
		s.selected = ""
		if g.index >= 0 {
			s.selected = s.scene[g.index].ID
		}
		if tool == selectTool && clicks == 2 {
			s.drag = nil
			if g.index < 0 {
				work := append(slices.Clone(s.scene), s.newShape(Text, world))
				s.beginLabel(work, len(work)-1, true)
			} else if s.scene[g.index].Kind.labelable() {
				s.beginLabel(slices.Clone(s.scene), g.index, false)
			}
		}
	default:
		g.work = append(slices.Clone(s.scene), s.newShape(tool, world))
		g.index = len(g.work) - 1
		if tool == Arrow {
			if bind := s.scene.hit(world, 9/s.view.scale, true); bind >= 0 {
				g.work[g.index].Start = s.scene[bind].ID
			}
		}
	}
}

func (s *viewState) move(at mygo.Point) {
	g := s.drag
	if g == nil {
		return
	}
	delta := mul(sub(at, g.pointer), 1/s.view.scale)
	g.moved = g.moved || length(sub(at, g.pointer)) >= 2
	if !g.moved {
		return
	}
	switch g.tool {
	case handTool:
		s.view.center = sub(g.startCenter, delta)
	case selectTool:
		if g.index >= 0 {
			g.work = s.scene.moved(g.index, delta)
		}
	case eraserTool: // The target is committed on release.
	default:
		e := &g.work[g.index]
		if g.tool.linear() {
			if g.tool == Freehand {
				last := e.Points[len(e.Points)-1]
				if length(sub(last, delta))*s.view.scale >= 1 {
					e.Points = append(e.Points, delta)
				}
			} else {
				e.Points[1] = delta
			}
		} else {
			if g.tool == Image && s.assetSize.X > 0 {
				ratio := s.assetSize.Y / s.assetSize.X
				width := max(abs(delta.X), abs(delta.Y)/ratio)
				delta.X, delta.Y = width, width*ratio
				if at.X < g.pointer.X {
					delta.X = -delta.X
				}
				if at.Y < g.pointer.Y {
					delta.Y = -delta.Y
				}
			}
			e.Box = rect(g.start, add(g.start, delta))
			e.Box.W, e.Box.H = max(4, e.Box.W), max(4, e.Box.H)
		}
		if g.tool == Arrow {
			e.End = ""
			if bind := s.scene.hit(add(g.start, delta), 9/s.view.scale, true); bind >= 0 && s.scene[bind].ID != e.Start {
				e.End = s.scene[bind].ID
			}
		}
	}
}

func abs(v float32) float32 { return max(v, -v) }

func (s *viewState) end(at mygo.Point, cancel bool) bool {
	g := s.drag
	if g == nil {
		return false
	}
	if !cancel {
		s.move(at)
	}
	s.drag = nil
	if cancel {
		if g.tool == handTool {
			s.view.center = g.startCenter
		}
		return false
	}
	switch g.tool {
	case handTool:
		return false
	case eraserTool:
		if g.index < 0 {
			return false
		}
		s.commit(s.scene.without(g.index))
		s.selected = ""
		return true
	case selectTool:
		if g.work == nil || at == g.pointer {
			return false
		}
	default:
		e := &g.work[g.index]
		if g.tool.linear() && !g.moved && g.tool != Freehand {
			e.Points[1] = point(80, 0)
		}
		if !s.locked {
			s.tool = selectTool
		}
		s.selected = e.ID
	}
	g.work.assignFrame(g.index)
	if g.tool == Text || g.tool == Sticky {
		s.beginLabel(g.work, g.index, true)
		return false
	}
	s.commit(g.work)
	return true
}

func (s *viewState) applyColor(fill bool, value mygo.Color) bool {
	i := s.scene.index(s.selected)
	kind := s.tool
	if i >= 0 {
		kind = s.scene[i].Kind
	}
	switch {
	case !fill:
		s.stroke = value
	case kind == Sticky:
		s.stickyFill = value
	default:
		s.fill = value
	}
	if i < 0 {
		return false
	}
	next := slices.Clone(s.scene)
	color := &next[i].Stroke
	if fill {
		color = &next[i].Fill
	}
	if *color == value {
		return false
	}
	*color = value
	s.commit(next)
	return true
}
