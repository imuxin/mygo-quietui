package document

import (
	"slices"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/motion"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type tableTrack struct {
	mygo.Element
	slide *mygo.Animated
}

// The gap index is in the list with the selected span removed. Its positions
// are measured once from layout, never from the moving cells' painted bounds.
type tableLift struct {
	columns         bool
	first, last, to int
	offsets, edges  []float32
	revision        uint64
	blocked         []bool
	slides          []*mygo.Animated
	source          mygo.Rect
	landing         bool
	order           []int // new slot -> old slot, only after a committed drop
}

func (l *tableLift) axis(p mygo.Point) float32 {
	if l.columns {
		return p.X
	}
	return p.Y
}

func (l *tableLift) transform(delta float32) s.Transform {
	if l.columns {
		return s.Transform{X: delta}
	}
	return s.Transform{Y: delta}
}

func (l *tableLift) original(index int) int {
	if l.order != nil {
		return l.order[index]
	}
	return index
}

func (l *tableLift) held(i int) bool { return i >= l.first && i <= l.last }

func (l *tableLift) pose(index int) s.Transform {
	i := l.original(index)
	if l.held(i) {
		i = l.first
	}
	slide := l.slides[i]
	delta := slide.Get()
	// The committed layout already includes each spring's destination.
	// Subtract it in the same frame so neither the strip nor its neighbours
	// jump when the underlying grid changes order.
	if l.landing {
		delta -= slide.Target()
	}
	return l.transform(delta)
}

func (l *tableLift) track(c *Cell) int {
	if l.columns {
		return c.col
	}
	return c.row
}

func (ts *tableSelection) moving() bool {
	l := ts.lift.Get()
	return l != nil && !l.landing
}

func (ts *tableSelection) cellPose(c *Cell) s.Transform {
	if l := ts.lift.Get(); l != nil {
		return l.pose(l.track(c))
	}
	return s.Transform{}
}

func (ts *tableSelection) trackBar(v blockView, bar, button mygo.Element, cols bool, index int, selected func() bool) {
	axis, label := 0, locale.Row()
	if cols {
		axis, label = 1, locale.Column()
	}
	bars := ts.bars[axis]
	bars[index] = tableTrack{bar, motion.NewTrack(0)}
	bar.Style(s.Dynamic(func() s.Attr {
		if l := ts.lift.Get(); l != nil && l.columns == cols && l.held(l.original(index)) {
			return s.ZIndex(8)
		}
		return s.Attr{}
	}), mygo.LivePose(func() s.Transform {
		if l := ts.lift.Get(); l != nil && l.columns == cols {
			return l.pose(index)
		}
		return s.Transform{}
	}))
	clearPreview := func() {
		if ts.columnPreview == bar {
			ts.columnPreview = mygo.Element{}
			ts.grid.Repaint()
		}
	}
	mygo.OnCleanup(func() {
		clearPreview()
		delete(bars, index)
	})
	w, h := float32(12), float32(20)
	if cols {
		w, h = h, w
	}
	// An already visible grip owns its press. Entering a bare segment
	// with the button down still sweeps a range across the bar.
	var armed, inside bool
	button.Group().Style(s.Align(s.Center), s.Justify(s.Center), s.When(selected, s.Cursor(s.CursorGrab))).OnHover(func(in bool) {
		inside = in
		if !in {
			armed = false
			if cols {
				// Let the adjacent insertion target take over the visible plus.
				mygo.Current().Post(func() {
					if !inside {
						clearPreview()
					}
				})
			}
			return
		}
		if cols {
			ts.columnPreview = bar
			ts.grid.Repaint()
		}
		mygo.Current().Post(func() { armed = inside })
	})
	button.Children(func() {
		grip := mygo.Box().Label(locale.DragAxis(label, index+1)).Style(s.Width(w), s.Height(h), s.NoShrink(true), s.Radius(3), s.Cursor(s.CursorGrab), s.When(ts.moving, s.Cursor(s.CursorGrabbing)),
			s.Background(func() s.Color { return theme.Color(v.theme().Colors.Background) }), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Opacity(0), s.GroupHover(s.Opacity(1)), s.When(selected, s.Opacity(1)), s.When(func() bool { return ts.lift.Get() != nil }, s.Opacity(0)))
		all := func() bool { m := ts.t.selMeta().Get(); return m.fullRows && m.fullCols }
		grip.IgnoreInput(all)
		grip.Draw(func(p *mygo.Painter, r mygo.Rect) {
			for i := range 3 {
				for j := range 2 {
					dx, dy := float32(i*4-4), float32(j*4-2)
					if !cols {
						dx, dy = dy, dx
					}
					p.Fill(mygo.Rect{X: r.X + r.W/2 + dx - 1, Y: r.Y + r.H/2 + dy - 1, W: 2, H: 2}, s.Palette.TextMuted, 1)
				}
			}
		})
		var held, sweep, pointer bool
		anchor := index
		selectTo := func(i int) {
			if cols {
				ts.t.Select(0, anchor, ts.t.Rows()-1, i)
			} else {
				ts.t.Select(anchor, 0, i, ts.t.Columns()-1)
			}
		}
		handle := func(e mygo.PointerEvent, fromGrip bool) {
			switch e.Kind {
			case mygo.PointerPress:
				if e.Button != 0 {
					return
				}
				ts.cancel()
				ts.grid.Focus(mygo.FocusOptions{PreventScroll: true})
				pointer = true
				anchor = index
				extend := e.Mods&mygo.Shift != 0
				if extend && ts.t.selected {
					if cols {
						anchor = ts.t.anchor.col
					} else {
						anchor = ts.t.anchor.row
					}
				}
				already := mygo.Untrack(selected) && !mygo.Untrack(all)
				sweep = extend || (!already && (!fromGrip || !armed))
				if !already || sweep {
					selectTo(index)
				}
				if sweep {
					return
				}
				r, ok := ts.t.Selection()
				if !ok {
					return
				}
				first, last := r.Top, r.Bottom
				if cols {
					first, last = r.Left, r.Right
				}
				held = true
				start := e.Window
				grid := ts.grid.Bounds()
				ts.stopGesture = func() {
					held = false
					ts.updateLift = nil
					ts.stopGesture = nil
					ts.releaseLift(false)
				}
				ts.updateLift = func(p mygo.Point) {
					ts.pointer = p
					l := ts.lift.Peek()
					if l == nil {
						delta := p.Y - start.Y
						if cols {
							delta = p.X - start.X
						}
						if absDrag(delta) <= motion.ReorderThreshold {
							return
						}
						l = ts.startLift(cols, first, last, bars)
					}
					now := ts.grid.Bounds()
					delta := l.axis(mygo.Point{X: p.X - start.X + grid.X - now.X, Y: p.Y - start.Y + grid.Y - now.Y})
					if card := l.slides[first]; card.Peek() != delta {
						card.Jump(delta)
					}
					l.retarget(ts.gap, ts.destination(l, p, delta))
				}
			case mygo.PointerMove:
				if sweep {
					if cols {
						if target, ok := ts.colAt(e.Window.X); ok {
							selectTo(target)
						}
					} else if target, ok := ts.rowAt(e.Window.Y); ok {
						selectTo(target)
					}
					return
				}
				if held {
					ts.updateLift(e.Window)
					if ts.lift.Peek() != nil {
						ts.edgeLoop.Start()
					}
				}
			case mygo.PointerCancel:
				sweep = false
				pointer = false
				if held {
					ts.stopGesture()
				}
			case mygo.PointerRelease:
				sweep = false
				if !held || e.Button != 0 {
					return
				}
				ts.updateLift(e.Window)
				held = false
				ts.updateLift = nil
				ts.stopGesture = nil
				if ts.lift.Peek() != nil {
					ts.releaseLift(true)
				} else if cols {
					ts.t.Select(0, index, ts.t.Rows()-1, index)
				} else {
					ts.t.Select(index, 0, index, ts.t.Columns()-1)
				}
			}
		}
		grip.OnPointer(func(e mygo.PointerEvent) { handle(e, true) })
		button.OnPointer(func(e mygo.PointerEvent) { handle(e, false) })
		button.ObserveInput(func(e mygo.InputEvent) {
			if e.Kind == mygo.InputKeyDown {
				pointer = false
			}
		})
		button.OnClick(func() {
			if !pointer {
				anchor = index
				selectTo(index)
				ts.grid.Focus()
			}
			pointer = false
		})
	})
}

func (ts *tableSelection) startLift(cols bool, first, last int, bars map[int]tableTrack) *tableLift {
	l := &tableLift{columns: cols, first: first, last: last, to: first, revision: ts.t.revision().Peek()}
	grid := ts.grid.Bounds()
	l.source = mygo.Rect{X: tablePadLeft + tableBar, Y: tablePadTop + tableBar, W: grid.W - tablePadLeft - tableBar - tablePadRight, H: grid.H - tablePadTop - tableBar - tablePadBottom}
	n := len(bars)
	l.slides = make([]*mygo.Animated, n)
	edges := make([]float32, n+1)
	for i := range n {
		track := bars[i]
		l.slides[i] = track.slide
		r := track.LayoutBounds()
		size := r.H
		if cols {
			size = r.W
		}
		edges[i+1] = edges[i] + size
	}
	span := edges[last+1] - edges[first]
	if cols {
		l.edges = edges
		l.source.X += edges[first]
		l.source.W = span
	} else {
		l.source.Y += edges[first]
		l.source.H = span
	}

	// A complete track selection already encloses every intersecting merge.
	// Mark forbidden cuts on the orthogonal tracks once per lift.
	cuts := make([]bool, n+1)
	for cell := range ts.cells {
		size := cell.rows
		if cols {
			size = cell.cols
		}
		for k := 1; k < size; k++ {
			cuts[l.track(cell)+k] = true
		}
	}
	for i, edge := range edges {
		if i > first && i <= last+1 {
			continue
		}
		if i > last {
			edge -= span
		}
		l.offsets = append(l.offsets, edge-edges[first])
		l.blocked = append(l.blocked, cuts[i])
	}
	ts.lift.Set(l)
	ts.elevation.Set(1)
	return l
}

func (ts *tableSelection) destination(l *tableLift, p mygo.Point, delta float32) int {
	view := ts.viewport.Bounds()
	if !view.Contains(p) {
		return l.first
	}
	if m := ts.t.Motion; m != nil && m.viewport.Valid() && !m.viewport.Bounds().Contains(p) {
		return l.first
	}
	var i int
	if l.columns {
		x := p.X - ts.grid.Bounds().X - tablePadLeft - tableBar
		i = motion.ColumnSlot(x, l.edges, l.first, l.last)
	} else {
		// Like records, rows change places when the leading edge of the
		// lifted strip crosses a remaining row's midpoint.
		i = sort.Search(len(l.offsets)-1, func(i int) bool {
			return delta < (l.offsets[i]+l.offsets[i+1])/2
		})
	}
	if l.blocked[i] {
		return l.first
	}
	return i
}

func (l *tableLift) retarget(gap *mygo.Animated, to int) {
	if to == l.to {
		return
	}
	gap.Set(l.offsets[to])
	span := l.source.H
	if l.columns {
		span = l.source.W
	}
	// Only tracks swept by this change get a new spring target. Reversing
	// direction while they are moving retains their current velocities.
	for i := min(to, l.to); i < max(to, l.to); i++ {
		j := i
		var shift float32
		if i >= l.first {
			j += l.last - l.first + 1
			if i < to {
				shift = -span
			}
		} else if i >= to {
			shift = span
		}
		l.slides[j].Set(shift)
	}
	l.to = to
}

func (ts *tableSelection) releaseLift(commit bool) {
	l := ts.lift.Peek()
	if l == nil || l.landing {
		return
	}
	if !commit {
		l.retarget(ts.gap, l.first)
	}
	landed := *l
	landed.landing = true
	if l.to != l.first {
		landed.order = ts.t.moveTracks(l)
		landed.revision = ts.t.revision().Peek()
	}
	// Do not fling the card past its slot on a fast release. Preserve
	// ordinary forward motion, discard velocity pointing away or covering
	// the remaining distance in less than one spring response.
	card, target := l.slides[l.first], l.offsets[l.to]
	speed, distance := card.Velocity(), target-card.Peek()
	if speed*distance <= 0 || absDrag(speed) > 12*absDrag(distance) {
		card.Stop()
	}
	card.Set(target)
	// Hold the elevation during the initial glide, then let the strip make
	// contact before exposing the selection controls again.
	ts.elevation.Animate(0, mygo.Animation{Delay: 70 * time.Millisecond, Duration: 190 * time.Millisecond})
	ts.lift.Set(&landed)
	if mygo.Current().Preferences().ReduceMotion {
		ts.clearLift()
	} else {
		ts.edgeLoop.Start()
	}
}

func (ts *tableSelection) clearLift() {
	ts.edgeLoop.Stop()
	if l := ts.lift.Peek(); l != nil {
		for _, slide := range l.slides {
			if slide.Peek() != 0 || slide.Target() != 0 {
				slide.Jump(0)
				slide.Stop()
			}
		}
		ts.gap.Jump(0)
		ts.gap.Stop()
		ts.elevation.Jump(0)
		ts.lift.Set(nil)
	}
}

func (ts *tableSelection) stepLift(frame mygo.Frame) bool {
	l := ts.lift.Peek()
	if l == nil {
		return false
	}
	if l.landing {
		if !mygo.Untrack(ts.elevation.Settled) {
			return true
		}
		for _, a := range l.slides {
			if absDrag(a.Peek()-a.Target()) > .2 {
				return true
			}
		}
		ts.clearLift()
		return false
	}
	ts.updateLift(ts.pointer)
	dt := min(.05, float32(frame.Delta.Seconds()))
	if !l.columns {
		return ts.t.Motion.scrollEdge(ts.pointer, dt)
	}
	v := ts.viewport.Bounds()
	speed := float32(0)
	switch {
	case ts.pointer.X < v.X+20:
		speed = -600
	case ts.pointer.X > v.X+v.W-20:
		speed = 600
	default:
		return false
	}
	x := mygo.Untrack(ts.horizontal.X)
	next := min(mygo.Untrack(ts.horizontal.MaxX), max(0, x+speed*dt))
	if next == x {
		return false
	}
	ts.horizontal.ScrollTo(next, 0)
	return true
}

// Paint a single gap behind the sliding tracks and a continuous shadow
// beneath the lifted span. Both remain mounted through return and landing.
func (ts *tableSelection) liftLayer(v blockView) {
	ts.gap = motion.NewTrack(0)
	ts.elevation = mygo.NewAnimated(0, mygo.Animation{Duration: 95 * time.Millisecond})
	ts.edgeLoop = mygo.OnFrame(ts.stepLift)
	ts.edgeLoop.Stop()
	mygo.Watch(mygo.Current().WindowActive().Get, func(active, _ bool) {
		if !active {
			ts.cancel()
		}
	})
	// An undo or an external structural edit invalidates the measured tracks.
	mygo.Watch(ts.t.revision().Get, func(rev, _ uint64) {
		if l := ts.lift.Peek(); l != nil && l.revision != rev {
			ts.cancel()
			ts.clearLift()
		}
	})
	ts.grid.ObserveInput(func(e mygo.InputEvent) {
		if l := ts.lift.Peek(); l != nil && l.landing && (e.Kind == mygo.InputPointerDown || e.Kind == mygo.InputKeyDown || e.Kind == mygo.InputCommand) {
			ts.clearLift()
		}
	})
	mygo.Show(func() bool { return ts.lift.Get() != nil }, func() {
		l := ts.lift.Peek()
		r := l.source
		layer := func(offset *mygo.Animated) mygo.Element {
			pose := mygo.AnimatedPose{Y: offset}
			if l.columns {
				pose = mygo.AnimatedPose{X: offset}
			}
			return mygo.Box().Style(s.Position(s.Absolute), s.Left(r.X), s.Top(r.Y), s.Width(r.W), s.Height(r.H), mygo.LivePose(pose), mygo.LiveOpacity(ts.elevation)).AccessHidden(true).IgnoreInput(true)
		}
		layer(ts.gap).Style(s.ZIndex(-1), s.Dynamic(func() s.Attr {
			colors := v.theme().Colors
			return s.Of(s.Background(theme.Color(colors.Muted)), s.BorderWidth(1), s.BorderColor(theme.Color(colors.Border)),
				s.Shadow(s.BoxShadow{Inset: true, Y: 1, Blur: 5, Color: theme.Color(colors.Foreground).Alpha(.08)}))
		}))
		layer(l.slides[l.first]).Style(s.ZIndex(6), s.Dynamic(func() s.Attr { return theme.ShadowAttr(v.theme().Shadows.Toast) }), s.Background(func() s.Color { return theme.Color(v.theme().Colors.Background) }))
	})
}

func (t *Table) moveTracks(l *tableLift) []int {
	// The selection was the drag affordance. Undo the move without
	// reviving its floating toolbar on the previously selected track.
	t.checkpointSelection(false)
	count := len(l.slides)
	order := make([]int, count)
	for i := range order {
		order[i] = i
	}
	moved := slices.Clone(order[l.first : l.last+1])
	order = slices.Delete(order, l.first, l.last+1)
	dest := l.to
	order = slices.Insert(order, dest, moved...)
	next := make([]int, count)
	for i, old := range order {
		next[old] = i
	}
	sizes := t.heights
	if l.columns {
		sizes = t.widths
	}
	if len(sizes) > 0 {
		prior := slices.Clone(sizes)
		for i, old := range order {
			sizes[i] = prior[old]
		}
	}
	cells := t.origins()
	for _, cell := range cells {
		if l.columns {
			cell.col = next[cell.col]
		} else {
			cell.row = next[cell.row]
		}
	}
	t.buildGrid(t.Rows(), cells)
	if l.columns {
		t.Select(0, dest, t.Rows()-1, dest+len(moved)-1)
	} else {
		t.Select(dest, 0, dest+len(moved)-1, t.Columns()-1)
	}
	t.bump()
	return order
}
