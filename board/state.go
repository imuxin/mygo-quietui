package board

import (
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/token"
)

const (
	selectTool Kind = ""
	handTool   Kind = "hand"
	eraserTool Kind = "eraser"
)

// State shares a board's committed scene, history and selection across its
// views. Its zero value is an empty document block. A host may call
// SetExpanded to open or close Block, or render Canvas in a separate pane.
type State struct {
	Expanded     bool
	scene        Scene
	past, future []Scene
	nextID       uint64
	selected     string
	active       *viewState
	lastZoom     float32
	generation   uint64

	version     uint64
	rev         *mygo.Signal[uint64]
	expandedSig *mygo.Signal[bool]
	views       []*viewState
}

// Each mounted surface has its own controls, camera, theme binding and
// unfinished gesture. Only the active view can write a draft back to State.
type viewState struct {
	state                    *State
	c                        *mygo.Context
	p                        Props
	theme                    func() *token.Theme
	standalone               bool
	generation               uint64
	drawing                  drawing
	canvas, preview          mygo.Element
	pendingCanvasFocus       bool
	pendingPreviewFocus      bool
	space                    bool
	tool                     Kind
	locked                   bool
	popup                    string
	stroke, fill, stickyFill s.Color
	asset                    string
	assetSize                mygo.Point
	view                     camera
	drag                     *gesture
	edit                     *labelEdit

	version  uint64
	rev      *mygo.Signal[uint64]
	editSig  *mygo.Signal[*labelEdit]
	popupSig *mygo.Signal[string]
}

// NewState takes an independent copy of scene.
func NewState(scene Scene) *State { st := &State{}; st.SetScene(scene); return st }

func (st *State) ensureSignals() {
	if st.rev == nil {
		st.rev = mygo.NewSignal(st.version)
	}
	if st.expandedSig == nil {
		st.expandedSig = mygo.NewSignal(st.Expanded)
	}
}

func (st *State) track() uint64 {
	return st.rev.Get()
}

func (st *State) expanded() bool {
	return st.expandedSig.Get()
}

func (st *State) touch() {
	st.version++
	if st.rev != nil {
		st.rev.Set(st.version)
	}
}

func (st *State) flushSignals() {
	if st.expandedSig != nil {
		st.expandedSig.Set(st.Expanded)
	}
	for _, v := range st.views {
		v.syncSignals()
	}
	st.touch()
}

// postSync schedules signal updates on each mounted window's UI thread so
// external callers can invoke SetScene, SetExpanded, Undo, and Redo safely
// outside a window handler without triggering ui.Current panics.
func (st *State) postSync() {
	var posted []*mygo.Context
	for _, v := range st.views {
		if v.c != nil && !slices.Contains(posted, v.c) {
			posted = append(posted, v.c)
			v.c.Post(st.flushSignals)
		}
	}
	if len(posted) == 0 {
		st.version++
	}
}

// SetExpanded opens or closes Block views attached to this state.
func (st *State) SetExpanded(expanded bool) {
	if st == nil || st.Expanded == expanded {
		return
	}
	st.Expanded = expanded
	st.postSync()
}

func (st *State) setExpandedNow(expanded bool) {
	st.Expanded = expanded
	if st.expandedSig != nil {
		st.expandedSig.Set(expanded)
	}
	st.touch()
}

// SetScene replaces the document content. Pending gestures, selection and
// history belong to the previous content and are discarded. Expanded is kept.
func (st *State) SetScene(scene Scene) {
	if st == nil {
		return
	}
	if st.active != nil {
		st.active.releaseState()
	}
	rev, expandedSig, views, version := st.rev, st.expandedSig, st.views, st.version
	*st = State{
		Expanded:    st.Expanded,
		scene:       scene.clone(),
		generation:  st.generation + 1,
		version:     version,
		rev:         rev,
		expandedSig: expandedSig,
		views:       views,
	}
	seen := make(map[string]bool, len(scene))
	for i := range st.scene {
		e := &st.scene[i]
		if e.ID == "" || seen[e.ID] {
			e.ID = st.newID()
		}
		seen[e.ID] = true
	}
	for _, v := range st.views {
		v.resetStateForGeneration(st.generation)
	}
	st.postSync()
}

func (st *State) newID() string {
	for {
		st.nextID++
		id := fmt.Sprintf("board-%d", st.nextID)
		if st.scene.index(id) < 0 {
			return id
		}
	}
}

// Snapshot returns independent, committed document content, suitable for storage.
func (st *State) Snapshot() Scene {
	if st == nil {
		return nil
	}
	return st.scene.clone()
}

func (st *State) commit(next Scene) {
	st.past = append(st.past, st.scene)
	st.scene, st.future = next, nil
	st.touch()
}

// Undo reverses one completed gesture or text edit.
func (st *State) Undo() bool {
	if !st.undoState() {
		return false
	}
	st.postSync()
	return true
}

// Redo reapplies the most recently undone edit.
func (st *State) Redo() bool {
	if !st.redoState() {
		return false
	}
	st.postSync()
	return true
}

func (st *State) undoState() bool {
	if st == nil || len(st.past) == 0 {
		return false
	}
	st.future = append(st.future, st.scene)
	i := len(st.past) - 1
	st.scene, st.past[i] = st.past[i], nil
	st.past = st.past[:i]
	st.afterHistoryState()
	return true
}

func (st *State) redoState() bool {
	if st == nil || len(st.future) == 0 {
		return false
	}
	st.past = append(st.past, st.scene)
	i := len(st.future) - 1
	st.scene, st.future[i] = st.future[i], nil
	st.future = st.future[:i]
	st.afterHistoryState()
	return true
}

func (st *State) afterHistoryState() {
	if st.active != nil {
		st.active.cancelGesture()
		st.active.edit = nil
	}
	if st.scene.index(st.selected) < 0 {
		st.selected = ""
	}
}

func (st *State) registerView(v *viewState) {
	st.views = append(st.views, v)
}

func (st *State) unregisterView(v *viewState) {
	st.views = slices.DeleteFunc(st.views, func(other *viewState) bool { return other == v })
}

func (st *State) isActive(v *viewState) bool { return st.active == v }

func (st *State) claimIfIdle(v *viewState) {
	if st.active == nil {
		st.active = v
	}
}

func (st *State) activateView(v *viewState) {
	if st.active == v {
		return
	}
	if previous := st.active; previous != nil {
		previous.notify(previous.finishLabel())
		previous.release()
	}
	st.active = v
	st.touch()
}

func (st *State) deactivateView(v *viewState, lastZoom float32) bool {
	if st.active != v {
		return false
	}
	st.lastZoom = lastZoom
	st.active = nil
	if st.scene.index(st.selected) < 0 {
		st.selected = ""
	}
	return true
}

func (st *State) canUndo() bool {
	st.track()
	return len(st.past) > 0
}

func (st *State) canRedo() bool {
	st.track()
	return len(st.future) > 0
}

func (st *State) isEmpty() bool {
	st.track()
	return len(st.scene) == 0
}

func (st *State) currentScene() Scene { return st.scene }

func (st *State) selectedID() string { return st.selected }

func (st *State) selectedShape() (Shape, int, bool) {
	if i := st.scene.index(st.selected); i >= 0 {
		return st.scene[i], i, true
	}
	return Shape{}, -1, false
}

func (st *State) selectID(id string) bool {
	if st.selected == id {
		return false
	}
	st.selected = id
	st.touch()
	return true
}

func (st *State) setSelectedRaw(id string) { st.selected = id }

func (st *State) previewDescription() string {
	st.track()
	var labels []string
	for _, shape := range st.scene {
		if shape.Text != "" {
			labels = append(labels, strings.ReplaceAll(shape.Text, "\n", " "))
		}
	}
	return strings.Join(labels, "，")
}

func (st *State) canvasDescription() string {
	st.track()
	description := "按 [ 或 ] 选择图形，方向键移动，回车编辑文字。"
	if shape, _, ok := st.selectedShape(); ok {
		description += " 当前选中" + toolLabel(shape.Kind) + " " + shape.Text
	}
	return description
}

func (st *State) deleteSelected() bool {
	_, i, ok := st.selectedShape()
	if !ok {
		return false
	}
	st.selected = ""
	st.commit(st.scene.without(i))
	return true
}

func (st *State) cycleSelection(step int) bool {
	if len(st.scene) == 0 {
		return false
	}
	_, selected, _ := st.selectedShape()
	if step < 0 && selected < 0 {
		selected = 0
	}
	st.selected = st.scene[(selected+len(st.scene)+step)%len(st.scene)].ID
	st.touch()
	return true
}

func (st *State) nudgeSelected(delta mygo.Point) bool {
	_, selected, ok := st.selectedShape()
	if !ok {
		return false
	}
	next := st.scene.moved(selected, delta)
	next.assignFrame(selected)
	st.commit(next)
	return true
}

func (st *State) recolorSelected(fill bool, value s.Color) bool {
	_, i, ok := st.selectedShape()
	if !ok {
		return false
	}
	next := slices.Clone(st.scene)
	color := &next[i].Stroke
	if fill {
		color = &next[i].Fill
	}
	if sameColor(*color, value) {
		return false
	}
	*color = value
	st.commit(next)
	return true
}

func newViewState(st *State, c *mygo.Context, p Props, themeFn func() *token.Theme, standalone bool) *viewState {
	v := &viewState{
		state:      st,
		c:          c,
		p:          p,
		theme:      themeFn,
		standalone: standalone,
		generation: st.generation,
		rev:        mygo.NewSignal(uint64(0)),
		editSig:    mygo.NewSignal[*labelEdit](nil),
		popupSig:   mygo.NewSignal(""),
	}
	st.registerView(v)
	return v
}

func (v *viewState) detach() {
	v.releaseState()
	if v.state != nil {
		v.state.unregisterView(v)
	}
}

func (v *viewState) resetStateForGeneration(gen uint64) {
	v.releaseState()
	v.generation = gen
	v.tool, v.locked = selectTool, false
	v.stroke, v.fill, v.stickyFill = s.Color{}, s.Color{}, s.Color{}
	v.asset, v.assetSize = "", mygo.Point{}
	v.view.scale = 0
	if v.view.size.X > 0 && v.view.size.Y > 0 {
		v.fit()
	}
}

func (v *viewState) undo() bool {
	if !v.state.undoState() {
		return false
	}
	v.state.flushSignals()
	return true
}

func (v *viewState) redo() bool {
	if !v.state.redoState() {
		return false
	}
	v.state.flushSignals()
	return true
}

func (v *viewState) bump() {
	v.version++
	if v.rev != nil {
		v.rev.Set(v.version)
	}
}

func (v *viewState) syncSignals() {
	if v.editSig != nil {
		v.editSig.Set(v.edit)
	}
	if v.popupSig != nil {
		v.popupSig.Set(v.popup)
	}
	v.bump()
}

func (v *viewState) setPopup(popup string) {
	v.popup = popup
	if v.popupSig != nil {
		v.popupSig.Set(popup)
	}
	v.bump()
}

func (v *viewState) take() {
	if v.state.isActive(v) {
		return
	}
	v.state.activateView(v)
	v.bump()
}

// Removing the canvas cancels unfinished work. A replacement canvas may
// already have taken ownership during the frame that removed this one.
// releaseState writes no signals so it is safe to call inside OnCleanup.
func (v *viewState) releaseState() {
	if v.state == nil {
		return
	}
	v.cancelGesture()
	v.edit, v.popup, v.space = nil, "", false
	v.pendingCanvasFocus = false
	v.state.deactivateView(v, v.view.zoom())
}

func (v *viewState) release() {
	if v.state == nil {
		return
	}
	wasActive := v.state.isActive(v)
	v.releaseState()
	v.syncSignals()
	if wasActive {
		v.state.touch()
	}
}

func (v *viewState) cancelGesture() {
	if v.drag != nil {
		v.end(v.drag.pointer, true)
	}
}

func (v *viewState) notify(changed bool) {
	if changed && v.p.OnChange != nil {
		v.p.OnChange(v.state.Snapshot())
	}
}

func (v *viewState) display() Scene {
	if v.edit != nil {
		return v.edit.work
	}
	if v.drag != nil && v.drag.work != nil {
		return v.drag.work
	}
	return v.state.currentScene()
}

func (v *viewState) inspectedShape() Shape {
	v.state.track()
	v.rev.Get()
	shape := Shape{Kind: v.tool, Stroke: v.stroke, Fill: v.fill}
	if v.tool == Sticky {
		shape.Fill = v.stickyFill
	}
	if sel, _, ok := v.state.selectedShape(); ok {
		shape = sel
	}
	return shape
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

func (c camera) world(local mygo.Point) mygo.Point {
	return add(c.center, mul(sub(local, mul(c.size, .5)), 1/c.scale))
}

func (c camera) local(p mygo.Point) mygo.Point {
	return add(mul(c.size, .5), mul(sub(p, c.center), c.scale))
}

func (c *camera) zoomAt(scale float32, anchor mygo.Point) {
	if c.scale <= 0 {
		return
	}
	fixed := c.world(anchor)
	c.scale = max(.1, min(8, scale))
	c.center = add(c.center, sub(fixed, c.world(anchor)))
}

// Zoom reports the last active canvas's scale, with 1 representing 100%.
func (st *State) Zoom() float32 {
	if st != nil {
		if st.active != nil {
			return st.active.view.zoom()
		}
		if st.lastZoom != 0 {
			return st.lastZoom
		}
	}
	return 1
}

func (c camera) zoom() float32 {
	if c.scale == 0 {
		return 1
	}
	return c.scale
}

func (v *viewState) fit() { v.view = fitted(v.state.currentScene(), v.view.size, 28, 55) }

func (v *viewState) sizeCamera(w, h float32) {
	v.view.size = point(w, h)
	if v.view.scale == 0 {
		v.fit()
	}
}

func (v *viewState) choose(tool Kind) {
	v.tool, v.popup, v.drag = tool, "", nil
	v.state.selectID("")
	v.syncSignals()
}

type gesture struct {
	tool                        Kind
	start, pointer, startCenter mygo.Point
	index                       int
	work                        Scene
	moved                       bool
}

type labelEdit struct {
	work    Scene
	index   int
	text    *mygo.TextBuffer
	created bool
}

func (v *viewState) beginLabel(work Scene, index int, created bool) {
	v.edit = &labelEdit{work: work, index: index, text: mygo.NewTextBuffer(work[index].Text), created: created}
	v.state.setSelectedRaw(work[index].ID)
	v.syncSignals()
	v.state.touch()
}

func (v *viewState) finishLabel() bool {
	e := v.edit
	if e == nil {
		return false
	}
	v.edit = nil
	if v.editSig != nil {
		v.editSig.Set(nil)
	}
	v.bump()
	shape := &e.work[e.index]
	// Native input updates the buffer before a click can finish this edit,
	// even when both events arrive before the next frame.
	text := e.text.String()
	if !e.created && shape.Text == text {
		return false
	}
	if shape.Kind == Text && text == "" {
		if e.created {
			v.state.selectID("")
			return false
		}
		v.state.setSelectedRaw("")
		v.state.commit(e.work.without(e.index))
		return true
	}
	shape.Text = text
	if shape.Kind == Text || shape.Kind == Sticky {
		// A long label grows the paper or the text box as the native editor wraps.
		h := shapeLabelHeight(*shape)
		shape.Box.H = max(shape.Box.H, h+12)
	}
	v.state.commit(e.work)
	return true
}

func (v *viewState) newShape(tool Kind, at mygo.Point) Shape {
	w, h := float32(136), float32(76)
	switch tool {
	case Sticky:
		w, h = 150, 150
	case Text:
		w, h = 172, 38
	case Frame:
		w, h = 210, 138
	case Image:
		w, h = v.assetSize.X, v.assetSize.Y
	}
	e := Shape{ID: v.state.newID(), Kind: tool, Box: mygo.Rect{X: at.X, Y: at.Y, W: w, H: h}, Stroke: v.stroke, Fill: v.fill}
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
		e.ImageKey = v.asset
	case Sticky:
		e.Fill = v.stickyFill
	}
	return e
}

func (v *viewState) begin(at mygo.Point, clicks int, pan bool) {
	if v.popup != "" {
		v.setPopup("")
	}
	tool := v.tool
	if pan {
		tool = handTool
	}
	scene := v.state.currentScene()
	world := v.view.world(at)
	g := &gesture{tool: tool, start: world, pointer: at, startCenter: v.view.center, index: -1}
	v.drag = g
	switch tool {
	case handTool:
		return
	case selectTool, eraserTool:
		g.index = scene.hit(world, 6/v.view.scale, false)
		nextSel := ""
		if g.index >= 0 {
			nextSel = scene[g.index].ID
		}
		v.state.selectID(nextSel)
		if tool == selectTool && clicks == 2 {
			v.drag = nil
			if g.index < 0 {
				work := append(slices.Clone(scene), v.newShape(Text, world))
				v.beginLabel(work, len(work)-1, true)
			} else if scene[g.index].Kind.labelable() {
				v.beginLabel(slices.Clone(scene), g.index, false)
			}
		}
	default:
		g.work = append(slices.Clone(scene), v.newShape(tool, world))
		g.index = len(g.work) - 1
		if tool == Arrow {
			if bind := scene.hit(world, 9/v.view.scale, true); bind >= 0 {
				g.work[g.index].Start = scene[bind].ID
			}
		}
	}
}

func (v *viewState) move(at mygo.Point) {
	g := v.drag
	if g == nil {
		return
	}
	delta := mul(sub(at, g.pointer), 1/v.view.scale)
	g.moved = g.moved || length(sub(at, g.pointer)) >= 2
	if !g.moved {
		return
	}
	scene := v.state.currentScene()
	switch g.tool {
	case handTool:
		v.view.center = sub(g.startCenter, delta)
	case selectTool:
		if g.index >= 0 {
			g.work = scene.moved(g.index, delta)
		}
	case eraserTool: // The target is committed on release.
	default:
		e := &g.work[g.index]
		if g.tool.linear() {
			if g.tool == Freehand {
				last := e.Points[len(e.Points)-1]
				if length(sub(last, delta))*v.view.scale >= 1 {
					e.Points = append(e.Points, delta)
				}
			} else {
				e.Points[1] = delta
			}
		} else {
			if g.tool == Image && v.assetSize.X > 0 {
				ratio := v.assetSize.Y / v.assetSize.X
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
			if bind := scene.hit(add(g.start, delta), 9/v.view.scale, true); bind >= 0 && scene[bind].ID != e.Start {
				e.End = scene[bind].ID
			}
		}
	}
}

func abs(v float32) float32 { return max(v, -v) }

func (v *viewState) end(at mygo.Point, cancel bool) bool {
	g := v.drag
	if g == nil {
		return false
	}
	if !cancel {
		v.move(at)
	}
	v.drag = nil
	if cancel {
		if g.tool == handTool {
			v.view.center = g.startCenter
		}
		return false
	}
	scene := v.state.currentScene()
	switch g.tool {
	case handTool:
		return false
	case eraserTool:
		if g.index < 0 {
			return false
		}
		v.state.setSelectedRaw("")
		v.state.commit(scene.without(g.index))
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
		if !v.locked {
			v.tool = selectTool
		}
		v.state.setSelectedRaw(e.ID)
	}
	g.work.assignFrame(g.index)
	if g.tool == Text || g.tool == Sticky {
		v.beginLabel(g.work, g.index, true)
		return false
	}
	v.state.commit(g.work)
	return true
}

func (v *viewState) applyColor(fill bool, value s.Color) bool {
	kind := v.tool
	if sel, _, ok := v.state.selectedShape(); ok {
		kind = sel.Kind
	}
	switch {
	case !fill:
		v.stroke = value
	case kind == Sticky:
		v.stickyFill = value
	default:
		v.fill = value
	}
	v.bump()
	return v.state.recolorSelected(fill, value)
}
