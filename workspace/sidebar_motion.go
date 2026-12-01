package workspace

import (
	"time"

	mygo "github.com/egoist/mygo/ui"
)

const (
	sidebarRowHeight = 30
	sidebarPitch     = 31
	sidebarIndent    = 14
	sidebarInset     = 14
	sidebarGroupGap  = 12
	sidebarRadius    = 9
	sidebarDwell     = 450 * time.Millisecond
)

// sidebar_drag.rs integrates layout relative to the target. Keeping the low
// bits lost when adding the target back lets even a deeply scrolled row settle.
type sidebarSpring struct {
	position, velocity, remainder [4]float32
	originY                       float32 // pin_drag.rs springs the displacement from the pin's laid-out top
}

func springAt(r mygo.Rect) sidebarSpring {
	return sidebarSpring{position: [4]float32{r.X, r.Y, r.W, r.H}}
}

func (s *sidebarSpring) rect() mygo.Rect {
	return mygo.Rect{X: s.position[0], Y: s.originY + s.position[1], W: s.position[2], H: s.position[3]}
}

func (s *sidebarSpring) relativeTo(y float32) {
	if y != s.originY {
		s.position[1] = (s.originY + s.position[1]) - y
		s.originY = y
	}
}

type sidebarFrame struct {
	dt     float32
	still  bool // the user requests reduced motion
	moving bool
}

func (f *sidebarFrame) place(s *sidebarSpring, to mygo.Rect) mygo.Rect {
	if f.still {
		*s = springAt(to)
		return to
	}
	for i, goal := range [4]float32{to.X, to.Y - s.originY, to.W, to.H} {
		if s.position[i] == goal && s.velocity[i] == 0 {
			s.remainder[i] = 0
			continue
		}
		distance := s.position[i] - goal + s.remainder[i]
		for range 4 {
			// Rust rounds each f32 product. Explicit conversions keep Go's
			// fused multiply-add from carrying extra bits into the next tick.
			force := float32(-420*distance) - float32(31*s.velocity[i])
			s.velocity[i] += float32(force * f.dt / 4)
			distance += float32(s.velocity[i] * f.dt / 4)
		}
		s.position[i] = goal + distance
		s.remainder[i] = distance - (s.position[i] - goal)
		if absSidebar(distance) < .05 && absSidebar(s.velocity[i]) < .1 {
			s.position[i], s.velocity[i], s.remainder[i] = goal, 0, 0
		} else {
			f.moving = true
		}
	}
	return s.rect()
}

type sidebarFade struct{ p, v float32 }

func (f *sidebarFrame) fade(s *sidebarFade, to, stiffness, damping float32) {
	if f.still {
		s.p, s.v = to, 0
		return
	}
	if s.p == to && s.v == 0 {
		return
	}
	for range 4 {
		force := float32(stiffness*(to-s.p)) - float32(damping*s.v)
		s.v += float32(force * f.dt / 4)
		s.p += float32(s.v * f.dt / 4)
	}
	if absSidebar(s.p-to) < .002 && absSidebar(s.v) < .02 {
		s.p, s.v = to, 0
	} else {
		f.moving = true
	}
}

func absSidebar(x float32) float32  { return max(x, -x) }
func sidebarUnit(x float32) float32 { return min(1, max(0, x)) }

type sidebarFX struct {
	pos                    sidebarSpring
	hover, lift, glow, pop sidebarFade
}

func (fx *sidebarFX) step(f *sidebarFrame, id, hot string) {
	switch {
	case id == hot:
		f.fade(&fx.hover, 1, 1100, 66)
	case hot != "":
		f.fade(&fx.hover, 0, 2500, 100)
	default:
		f.fade(&fx.hover, 0, 300, 35)
	}
	f.fade(&fx.lift, 0, 170, 26)
	f.fade(&fx.glow, 0, 22, 9.4)
	f.fade(&fx.pop, 1, 600, 15)
}

type sidebarPill struct {
	id     string
	pos    sidebarSpring
	travel bool
}

func (p *sidebarPill) selectRow(f *sidebarFrame, id string, box mygo.Rect) {
	if p.id != id {
		p.travel = p.id != "" && id != ""
		p.id = id
	}
	if !p.travel {
		p.pos = springAt(box)
		return
	}
	// Other springs can still be moving after the pill has reached its row.
	step := sidebarFrame{dt: f.dt, still: f.still}
	step.place(&p.pos, box)
	p.travel = step.moving
	f.moving = f.moving || p.travel
}

// A drawer clips a stack already in reading order. Its edge alone moves and
// carries all the rows below it. A closing drawer keeps the old faces to paint.
type sidebarDrawer struct {
	opening                    bool
	anchor                     int // -1 under its folder, otherwise the index a lifted folder left
	rows                       []sidebarRow
	h, from, elapsed, duration float32
}

func (d *sidebarDrawer) step(dt, span, full float32) bool {
	span = min(full, max(min(sidebarPitch, full), span))
	var goal float32
	if d.opening {
		goal = span
	}
	if d.duration == 0 {
		d.from = min(d.h, span)
		d.duration = min(.25, max(.15, .13+float32(.012*absSidebar(goal-d.from)/sidebarPitch)))
		if !d.opening {
			d.duration *= .8
		}
	}
	d.elapsed += dt
	x := 1 - min(1, d.elapsed/d.duration)
	d.h = d.from + float32((goal-d.from)*(1-float32(x*x*x)))
	if x == 0 && d.opening {
		d.h = full
	}
	return x != 0
}

type sidebarRow struct {
	entry           Entry
	parent          string
	depth           int
	open            bool
	box             mygo.Rect
	layoutY, reveal float32
	clipped         bool
	lo, hi          float32
}

func (r sidebarRow) indent() float32 { return float32(max(0, r.depth-1)) * sidebarIndent }
func (r sidebarRow) heading() bool   { return r.depth == 0 && r.entry.Children != nil }

func (r *sidebarRow) revealIn(top, h float32, index int) {
	lo, hi := top, top+h
	if r.clipped {
		lo, hi = max(lo, r.lo), min(hi, r.hi)
	}
	r.clipped, r.lo, r.hi = true, lo, hi
	x := sidebarUnit((h - float32(index)*sidebarPitch) / (sidebarPitch * float32(.7)))
	r.reveal = min(r.reveal, x*x*(3-2*x))
}

func (r sidebarRow) faceBox() mygo.Rect {
	b := r.box
	b.Y -= 4 * (1 - r.reveal)
	return b
}

func (r sidebarRow) contains(p mygo.Point) bool {
	return r.faceBox().Contains(p.X, p.Y) && (!r.clipped || p.Y >= r.lo && p.Y < r.hi)
}

func subtreeEnd(rows []sidebarRow, i int) int {
	end := i + 1
	for end < len(rows) && rows[end].depth > rows[i].depth {
		end++
	}
	return end
}

func groupGaps(rows []sidebarRow) []float32 {
	gaps := make([]float32, len(rows)+1)
	for i, r := range rows {
		gaps[i+1] = gaps[i]
		if i > 0 && r.heading() {
			gaps[i+1] += sidebarGroupGap
		}
	}
	return gaps
}

func (s *sidebarState) syncDrawers(rows []sidebarRow, held string) bool {
	started := false
	start := func(id string, opening bool, children []sidebarRow, anchor int) {
		if len(children) == 0 {
			delete(s.drawers, id)
			return
		}
		var h float32
		if old := s.drawers[id]; old != nil {
			h = old.h
		} else if !opening {
			h = float32(len(children)) * sidebarPitch
		}
		d := &sidebarDrawer{opening: opening, anchor: anchor, h: h}
		if !opening {
			d.rows = children // s.rows is a finished frame and will not be mutated again
			for _, child := range children {
				delete(s.drawers, child.entry.ID)
			}
		}
		s.drawers[id], started = d, true
	}
	if i, ok := s.index[held]; ok {
		start(held, false, s.rows[i+1:subtreeEnd(s.rows, i)], i)
	}
	for i, r := range rows {
		if r.entry.Children == nil {
			continue
		}
		id := r.entry.ID
		prev, exists := s.index[id]
		if id == s.reopen && r.open {
			delete(s.drawers, id)
			start(id, true, rows[i+1:subtreeEnd(rows, i)], -1)
		} else if exists && r.open != s.rows[prev].open {
			if r.open {
				start(id, true, rows[i+1:subtreeEnd(rows, i)], -1)
			} else {
				start(id, false, s.rows[prev+1:subtreeEnd(s.rows, prev)], -1)
			}
		}
	}
	s.reopen = ""
	return started
}

func (s *sidebarState) drawDrawer(f *sidebarFrame, rows []sidebarRow, id string, top, width float32, first, end int) float32 {
	d := s.drawers[id]
	if d == nil {
		return 0
	}
	count := len(d.rows)
	if d.opening {
		count = end - first
	}
	full := float32(count) * sidebarPitch
	// Quiet pads the viewport band by one screen for a scroll during a fold.
	span := s.viewport.Y + s.viewport.H - s.bounds.Y + max(s.viewport.H, 200) - top
	if d.step(f.dt, span, full) && !f.still {
		f.moving = true
	} else {
		delete(s.drawers, id)
		if f.still {
			return 0
		}
	}
	shift := d.h
	if d.opening {
		for i := first; i < end; i++ {
			rows[i].revealIn(top, d.h, i-first)
		}
		shift -= full
	} else {
		for i, r := range d.rows {
			y := top + float32(i)*sidebarPitch
			if y >= top+d.h {
				break
			}
			r.box = mygo.Rect{X: r.indent(), Y: y, W: width - r.indent(), H: sidebarRowHeight}
			r.clipped, r.reveal = false, 1
			r.revealIn(top, d.h, i)
			s.closing = append(s.closing, r)
		}
	}
	for i := end; i < len(rows); i++ {
		rows[i].box.Y += shift
		rows[i].layoutY += shift
	}
	return shift
}

// layout steps the visible rows, then offsets and clips the whole stacks at
// their drawer edges. Both hit tests and the selection use the drawn positions.
func (s *sidebarState) layout(f *sidebarFrame, rows []sidebarRow, width float32, selected, hot string) float32 {
	d := s.lifted()
	held := ""
	if d != nil {
		held, hot = d.id, ""
		if d.flat && d.lift == (sidebarFade{}) {
			// The pin clock is idle until the grab. Quiet's first moving
			// paint has a 1/120 s step even for input at the same timestamp.
			f.dt = 1.0 / 120
		}
	}
	started := s.syncDrawers(rows, held)
	gaps := groupGaps(rows)
	index := make(map[string]int, len(rows))
	for i, r := range rows {
		index[r.entry.ID] = i
	}
	receiver, afterReceiver := -1, -1
	if d != nil && s.inside(d.at) {
		if i, ok := index[d.parent]; ok {
			receiver, afterReceiver = i, subtreeEnd(rows, i)
		}
	}
	height := float32(len(rows))*sidebarPitch + gaps[len(rows)]
	if d != nil {
		height += sidebarPitch
	}
	for i := range rows {
		r := &rows[i]
		x, y := r.indent(), float32(i)*sidebarPitch+gaps[i+1]
		w := max(0, width-x)
		if d != nil && i >= d.slot {
			y += sidebarPitch
		}
		if i >= receiver && i < afterReceiver {
			w = max(0, w-8)
		}
		to := mygo.Rect{X: x, Y: y, W: w, H: sidebarRowHeight}
		fx := s.fx[r.entry.ID]
		if fx == nil {
			fx = &sidebarFX{pos: springAt(to), pop: sidebarFade{p: 1}}
			s.fx[r.entry.ID] = fx
		} else if fx.pos.position[2] == 0 && fx.pos.velocity[2] == 0 {
			// The first build precedes layout. There is no visible width to
			// animate from when the viewport publishes its first measurement.
			fx.pos.position[2] = w
		}
		var originY float32
		if s.flat {
			laid := i
			if d != nil && i >= d.from {
				laid++
			}
			originY = float32(laid) * sidebarPitch
		}
		fx.pos.relativeTo(originY)
		if started && fx.lift.p < .005 {
			fx.pos.position[1], fx.pos.velocity[1], fx.pos.remainder[1] = y-originY, 0, 0
		}
		r.layoutY, r.reveal = y, 1
		r.box = f.place(&fx.pos, to)
		fx.step(f, r.entry.ID, hot)
	}
	s.closing = s.closing[:0]
	if folded := s.drawers[held]; folded != nil && folded.anchor >= 0 {
		at := min(folded.anchor, len(rows))
		top := float32(at+1)*sidebarPitch + gaps[min(at+1, len(rows))]
		height += s.drawDrawer(f, rows, held, top, width, at, at)
	}
	for i := range rows {
		r := &rows[i]
		if drawer := s.drawers[r.entry.ID]; drawer != nil {
			end := i + 1
			if drawer.opening {
				end = subtreeEnd(rows, i)
			}
			height += s.drawDrawer(f, rows, r.entry.ID, r.layoutY+sidebarPitch, width, i+1, end)
		}
	}
	for id := range s.fx {
		if _, ok := index[id]; !ok && id != held {
			delete(s.fx, id)
			delete(s.drawers, id)
		}
	}
	if i, ok := index[selected]; ok {
		s.pill.selectRow(f, selected, rows[i].box)
	} else {
		s.pill = sidebarPill{}
	}
	s.rows, s.index = rows, index
	s.dropMotion(f, gaps, width, receiver, afterReceiver)
	return max(0, height)
}
