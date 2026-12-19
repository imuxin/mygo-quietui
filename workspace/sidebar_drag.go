package workspace

import (
	"math"
	"time"

	mygo "github.com/egoist/mygo/ui"
)

type sidebarDrag struct {
	id                string
	start, at, grab   mygo.Point // start and at are in the viewport; grab is in the row
	original          sidebarRow
	from, slot, depth int
	parent, next      string
	initialDepth      int
	initialX          float32
	hover             string
	hoverSince        time.Time
	flat, started     bool
	width             float32
	lift              sidebarFade
}

type sidebarWash struct {
	pos   sidebarSpring
	alpha sidebarFade
}

func (s *sidebarState) lifted() *sidebarDrag {
	if s.drag != nil && s.drag.started {
		return s.drag
	}
	return nil
}

func (s *sidebarState) inside(p mygo.Point) bool {
	return (mygo.Rect{W: s.viewport.W, H: s.viewport.H}).Contains(p)
}

func (s *sidebarState) local(p mygo.Point) mygo.Point {
	return mygo.Point{X: p.X + s.viewport.X - s.bounds.X, Y: p.Y + s.viewport.Y - s.bounds.Y}
}

func (s *sidebarState) arm(id string, at mygo.Point) {
	i, ok := s.index[id]
	if !ok || id == s.renameID {
		return
	}
	r, p := s.rows[i], s.local(at)
	if !r.contains(p) {
		return
	}
	s.drag = &sidebarDrag{id: r.entry.ID, start: at, at: at, flat: s.flat,
		grab: mygo.Point{X: p.X - r.box.X, Y: p.Y - r.box.Y}, original: r, from: i, slot: i,
		depth: r.depth, initialDepth: r.depth, initialX: at.X, parent: r.parent, width: r.box.W}
	end := subtreeEnd(s.rows, i)
	if end < len(s.rows) && s.rows[end].parent == r.parent {
		s.drag.next = s.rows[end].entry.ID
	}
}

func (s *sidebarState) remainingRows() []sidebarRow {
	d := s.lifted()
	if d == nil {
		return s.rows
	}
	if at, ok := s.index[d.id]; ok {
		end := subtreeEnd(s.rows, at)
		rows := make([]sidebarRow, 0, len(s.rows)-(end-at))
		rows = append(rows, s.rows[:at]...)
		return append(rows, s.rows[end:]...)
	}
	return s.rows
}

func (s *sidebarState) ghost() mygo.Rect {
	d := s.drag
	p := s.local(d.at)
	x := p.X - d.grab.X
	if d.flat {
		x = d.original.box.X
	}
	l := max(0, d.lift.p)
	return mygo.Rect{X: x - 3*l, Y: p.Y - d.grab.Y - l, W: d.width + 6*l, H: s.rowHeight}
}

func (s *sidebarState) pointer(id string, ev mygo.PointerEvent, now time.Time, props SidebarProps) bool {
	if ev.Button != 0 {
		return false
	}
	if s.rootEl.Valid() {
		if b := s.rootEl.Bounds(); b.W > 0 || b.H > 0 {
			s.viewport = b
		}
	}
	if s.listEl.Valid() {
		if b := s.listEl.Bounds(); b.W > 0 || b.H > 0 {
			s.bounds = b
		}
	}
	at := mygo.Point{X: ev.Window.X - s.viewport.X, Y: ev.Window.Y - s.viewport.Y}
	switch ev.Kind {
	case mygo.PointerPress:
		if props.OnMove != nil {
			s.arm(id, at)
		}
		// Arming captures the pointer but does not move any row.
		return false
	case mygo.PointerMove, mygo.PointerRelease, mygo.PointerCancel:
		d := s.drag
		if d == nil {
			return false
		}
		d.at = at
		if ev.Kind == mygo.PointerCancel || props.OnMove == nil {
			s.release(props, true)
			return true
		}
		if !d.started && !(d.flat && len(s.rows) < 2) && math.Hypot(float64(at.X-d.start.X), float64(at.Y-d.start.Y)) >= 4 {
			d.started = true
		}
		if d.started {
			s.project(s.remainingRows(), props, now)
		}
		if ev.Kind == mygo.PointerRelease {
			if !d.started {
				s.drag = nil
				if i, ok := s.index[d.id]; ok && s.renameID != d.id && s.inside(at) && s.rows[i].contains(s.local(at)) {
					s.activate(props, s.rows[i].entry)
				}
				return false
			}
			s.release(props, !s.inside(at))
		}
		return d.started
	}
	return false
}

// Project the ghost's middle into the open slot. Folder centers accept a drop
// immediately; the dwell deadline only controls whether their children unfold.
func (s *sidebarState) project(rows []sidebarRow, props SidebarProps, now time.Time) bool {
	d := s.lifted()
	if d == nil {
		return false
	}
	p := s.local(d.at)
	y := p.Y - d.grab.Y + s.rowHeight/2
	d.slot = min(d.slot, len(rows))
	if !s.inside(d.at) {
		d.hover = ""
		return false
	}
	if d.flat {
		// pin_drag.rs compares the ghost's center with the original laid-out
		// middles. Horizontal mouse movement never changes a pin's x.
		d.slot = 0
		for i := range rows {
			laid := i
			if i >= d.from {
				laid++
			}
			if float32(laid)*s.pitch()+s.rowHeight/2 < y {
				d.slot++
			}
		}
		return false
	}
	gaps := groupGaps(rows)
	if d.original.heading() {
		d.slot = len(rows)
		nearest := absSidebar(float32(len(rows))*s.pitch() + gaps[len(rows)] + s.rowHeight/2 - y)
		for i, r := range rows {
			if r.depth != 0 {
				continue
			}
			distance := absSidebar(float32(i)*s.pitch() + gaps[i+1] + s.rowHeight/2 - y)
			if distance < nearest {
				nearest, d.slot = distance, i
			}
		}
		d.depth, d.parent, d.hover = 0, "", ""
		return false
	}
	for i, r := range rows {
		if r.entry.Children == nil || p.X < r.indent() {
			continue
		}
		top := float32(i)*s.pitch() + gaps[i+1]
		if i >= d.slot {
			top += s.pitch()
		}
		if old, ok := s.index[r.entry.ID]; ok {
			visible := s.rows[old]
			if visible.clipped && (p.Y < visible.lo || p.Y >= visible.hi) {
				continue
			}
			top = visible.box.Y
		}
		if p.Y <= top+5 || p.Y >= top+s.rowHeight-4 {
			continue
		}
		id := r.entry.ID
		if d.hover != id {
			d.hover, d.hoverSince = id, now
			d.initialDepth, d.initialX = r.depth+1, d.at.X
			s.kick(id, 3.2)
		}
		d.slot, d.depth, d.parent = i+1, r.depth+1, id
		if !s.isOpen(props, id) && now.Sub(d.hoverSince) >= sidebarDwell {
			s.expand(props, id, true)
			s.kick(id, 4)
			return true
		}
		return false
	}
	d.hover = ""
	slotY := float32(d.slot)*s.pitch() + gaps[d.slot]
	if y < slotY || y > slotY+s.pitch() {
		index := 0
		for i := range rows {
			mid := float32(i)*s.pitch() + gaps[i+1] + s.rowHeight/2
			if i >= d.slot {
				mid += s.pitch()
			}
			if y > mid {
				index++
			}
		}
		d.slot = index
	}
	maxDepth, minDepth := 0, 0
	if d.slot > 0 {
		prev := rows[d.slot-1]
		maxDepth = prev.depth
		if prev.entry.Children != nil {
			maxDepth++
		}
	}
	if d.slot < len(rows) {
		minDepth = rows[d.slot].depth
	}
	desired := d.initialDepth + int(math.Round(float64((d.at.X-d.initialX)/sidebarIndent)))
	d.depth = min(maxDepth, max(min(minDepth, maxDepth), desired))
	d.parent = ""
	for i := d.slot - 1; d.depth > 0 && i >= 0; i-- {
		if rows[i].depth == d.depth-1 && rows[i].entry.Children != nil {
			d.parent = rows[i].entry.ID
			break
		}
	}
	return false
}

func (s *sidebarState) kick(id string, velocity float32) {
	if fx := s.fx[id]; fx != nil {
		fx.pop.v += velocity
	}
}

func (s *sidebarState) release(props SidebarProps, cancel bool) {
	d := s.drag
	if d == nil {
		return
	}
	if !d.started {
		s.drag = nil
		return
	}
	rows := s.remainingRows()
	before := ""
	if d.slot < len(rows) && rows[d.slot].parent == d.parent {
		before = rows[d.slot].entry.ID
	}
	accepted := !cancel && (d.parent != d.original.parent || before != d.next) && props.OnMove != nil && props.OnMove(d.id, d.parent, before)
	if fx := s.fx[d.id]; fx != nil {
		if d.flat {
			// Pins settle only in y, from the unlifted row under the pointer.
			// The other pins have already made room in their new order.
			b := d.original.box
			b.Y = s.local(d.at).Y - d.grab.Y
			fx.pos = springAt(b)
			to := d.from
			if accepted {
				to = d.slot
			}
			for i, r := range rows {
				row := r.box
				row.Y = float32(i) * s.pitch()
				if i >= to {
					row.Y += s.pitch()
				}
				s.fx[r.entry.ID].pos = springAt(row)
			}
		} else {
			fx.pos = springAt(s.ghost())
			fx.lift = sidebarFade{p: sidebarUnit(d.lift.p)}
			if accepted {
				fx.glow = sidebarFade{p: 1}
			}
		}
	}
	if accepted && d.parent != "" {
		s.expand(props, d.parent, true)
		s.kick(d.parent, 4.5)
	}
	if d.original.open {
		s.reopen = d.id
	}
	s.focus = d.id
	s.drag, s.slot = nil, nil
}

func animateWash(f *sidebarFrame, wash **sidebarWash, box mygo.Rect, on bool) {
	w := *wash
	if on && (w == nil || w.alpha.p < .02) {
		if w == nil {
			w = &sidebarWash{}
			*wash = w
		}
		w.pos = springAt(box)
	}
	if w == nil {
		return
	}
	if on {
		f.place(&w.pos, box)
		f.fade(&w.alpha, 1, 520, 46)
	} else {
		f.fade(&w.alpha, 0, 520, 46)
		if w.alpha.p == 0 {
			*wash = nil
		}
	}
}

func (s *sidebarState) dropMotion(f *sidebarFrame, gaps []float32, width float32, receiver, end int) {
	d := s.lifted()
	var slot, zone mygo.Rect
	if d != nil {
		x := float32(max(0, d.depth-1)) * sidebarIndent
		y := float32(d.slot)*s.pitch() + gaps[d.slot]
		d.width = max(0, width-x)
		if receiver >= 0 {
			d.width = max(0, d.width-8)
			r := s.rows[receiver]
			bottom := r.box.Y + s.rowHeight
			for _, child := range s.rows[receiver:end] {
				bottom = max(bottom, child.box.Y+s.rowHeight)
			}
			if d.slot > receiver && d.slot <= end {
				bottom = max(bottom, y+s.rowHeight)
			}
			zone = mygo.Rect{X: r.indent() - 3, Y: r.box.Y - 3, W: width - r.indent() + 3, H: bottom - r.box.Y + 6}
		}
		slot = mygo.Rect{X: x, Y: y, W: d.width, H: s.rowHeight}
		f.fade(&d.lift, 1, 520, 24)
		if !d.flat && s.inside(d.at) {
			delta := float32(0)
			if d.at.Y < 24 {
				delta = -1
			} else if d.at.Y > s.viewport.H-24 {
				delta = 1
			}
			curY := s.scroll.Y()
			y := min(s.scroll.MaxY(), max(0, curY+delta*f.dt*420))
			if y != curY {
				s.scroll.ScrollTo(s.scroll.X(), y)
				f.moving = true
			}
		}
	}
	animateWash(f, &s.zone, zone, receiver >= 0)
	animateWash(f, &s.slot, slot, d != nil && !d.flat)
}
