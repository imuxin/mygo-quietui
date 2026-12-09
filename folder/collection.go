package folder

import (
	"math"
	"slices"

	mygo "github.com/egoist/mygo/ui"
)

// Quiet's responsive page has 5:6 tiles. A mixed level gets more room for
// the tabs, flared front and shadows between tiles (folder_page.rs).
type layout struct {
	box       mygo.Rect
	cols      int
	gap, w, h float32
	list      bool
}

func layoutIn(box mygo.Rect, mixed bool) layout {
	gap := float32(16)
	if mixed {
		gap = 24
	}
	avail := max(1, box.W)
	n := int((avail + gap) / (200 + gap))
	if n >= 4 {
		n = max(4, int((avail+gap)/(240+gap)))
	} else {
		n = min(3, max(1, int((avail+gap)/(160+gap))))
	}
	w := (avail - float32(n-1)*gap) / float32(n)
	return layout{box: box, cols: n, gap: gap, w: w, h: w * 6 / 5}
}

func (l layout) slot(i int) mygo.Rect {
	return mygo.Rect{X: l.box.X + float32(i%l.cols)*(l.w+l.gap), Y: l.box.Y + float32(i/l.cols)*(l.h+l.gap), W: l.w, H: l.h}
}

func (l layout) height(count int) float32 {
	rows := (count + l.cols - 1) / l.cols
	return l.box.Y + max(0, float32(rows)*(l.h+l.gap)-l.gap)
}

type target struct {
	id  string
	box mygo.Rect
}

type slot struct {
	item Item
	box  mygo.Rect
}

type drag struct {
	Item
	origin                    mygo.Rect
	start, at, grab           mygo.Point
	rect                      spring
	over                      target
	started, returning, first bool
	slots                     []slot // sibling order and layout rectangles at pickup
	source, gap               int
	field                     SortField
	list                      bool
}

// occupant reads the frozen pickup slots in their provisional display order.
// Only the dragged item changes place. All other siblings keep their order.
func (d *drag) occupant(i int) Item {
	switch {
	case i == d.gap:
		return d.Item
	case i >= d.source && i < d.gap:
		i++
	case i > d.gap && i <= d.source:
		i--
	}
	return d.slots[i].item
}

// aimSlot uses the frozen geometry even as the actual cards slide around it.
// The empty gap holds still. Between tiles, the nearest slot supplies a gap.
func (d *drag) aimSlot(p mygo.Point, takes func(Item) bool) target {
	best, nearest := -1, float32(math.Inf(1))
	hit := false
	for i, s := range d.slots {
		b := s.box
		if b.Contains(p) {
			best, hit = i, true
			break
		}
		dx, dy := p.X-(b.X+b.W/2), p.Y-(b.Y+b.H/2)
		distance := dx*dx + dy*dy
		if d.list {
			distance = abs(dy)
		}
		if distance < nearest {
			best, nearest = i, distance
		}
	}
	if best < 0 || best == d.gap {
		return target{}
	}
	item, box := d.occupant(best), d.slots[best].box
	axis := (p.X - box.X) / box.W
	if d.list {
		axis = (p.Y - box.Y) / box.H
	}
	if hit && item.IsFolder && axis >= .25 && axis < .75 && takes(item) {
		return target{id: item.ID, box: box}
	}
	if best > d.gap {
		best--
	}
	if axis >= .5 {
		best++
	}
	d.gap = best
	return target{}
}

func (d *drag) slotTargets() map[Item]mygo.Rect {
	if d == nil || !d.started || d.returning || d.source < 0 {
		return nil
	}
	targets := make(map[Item]mygo.Rect, len(d.slots))
	for i, s := range d.slots {
		targets[d.occupant(i)] = s.box
	}
	return targets
}

func (d *drag) shiftGap(step int) mygo.Point {
	d.gap = max(0, min(len(d.slots)-1, d.gap+step))
	return pointOn(d.slots[d.gap].box, .5, .5)
}

func (s *deskView) folder(id string) *folderMotion {
	if s.folders == nil {
		s.folders = make(map[string]*folderMotion)
	}
	if s.folders[id] == nil {
		motion := newMotion()
		s.folders[id] = &motion
	}
	return s.folders[id]
}

func (s *deskView) arm(item Item, origin mygo.Rect, at mygo.Point, slots []slot, p CollectionProps) {
	if item.ID == "" || origin.W <= 0 || origin.H <= 0 {
		return
	}
	if !p.canReorder() {
		slots = nil
	}
	grab := mygo.Point{X: unit((at.X - origin.X) / origin.W), Y: unit((at.Y - origin.Y) / origin.H)}
	from := slices.IndexFunc(slots, func(s slot) bool { return s.item == item })
	next := &drag{Item: item, origin: origin, at: at, start: at, grab: grab, rect: springAt(origin), first: true,
		slots: slots, source: from, gap: from, field: p.Order.Field, list: p.List, started: s.keyboard}
	if previous := s.held; previous != nil && previous.Item == item && previous.returning {
		next.rect, next.started, next.first = previous.rect, true, false
	}
	s.held = next
}

func (s *deskView) aim(at mygo.Point, to target) {
	d := s.held
	if d == nil || d.returning {
		return
	}
	d.at = at
	if !d.started {
		d.started = math.Hypot(float64(at.X-d.start.X), float64(at.Y-d.start.Y)) >= 5
		if !d.started {
			return
		}
	}
	if to.id != "" && d.over.id != to.id {
		s.folder(to.id).enter()
	}
	d.over = to
}

func (d *drag) trackFolder(item Item, actual mygo.Rect) bool {
	if d == nil || !d.started || !item.IsFolder || d.over.id != item.ID {
		return false
	}
	d.over.box = actual
	return true
}

func (d *drag) chip() bool { return d.IsFolder || d.list }

func (d *drag) ghost(origin mygo.Rect, e entry) ghostState {
	return ghostState{
		active: true,
		rect:   d.rect.rect(),
		origin: origin,
		chip:   d.chip(),
		entry:  e,
	}
}

func (d *drag) home() mygo.Rect {
	r := d.origin
	if d.chip() {
		w := min(260, r.W)
		if !d.list {
			r.X += (r.W - w) / 2
		}
		r.Y += (r.H - 40) / 2
		r.W, r.H = w, 40
	}
	return r
}

func (s *deskView) cancel() {
	d := s.held
	if d == nil {
		return
	}
	if !d.started {
		s.held = nil
		return
	}
	d.over, d.returning = target{}, true
	d.rect.aim(d.home())
}

func (d *drag) arrive(f *folderMotion) {
	local := d.rect.rect()
	local.X -= d.over.box.X
	local.Y -= d.over.box.Y
	f.receive(d.Item, local)
}

func (s *deskView) frame(dt float32, hover string, w, h float32) bool {
	var over string
	if d := s.held; d != nil {
		hover = ""
		over = d.over.id
	}
	moving := false
	for id, f := range s.folders {
		moving = f.step(dt, id == hover, id == over, w, h) || moving
	}
	d := s.held
	if d == nil || !d.started {
		return moving
	}
	if d.first {
		dt, d.first = firstFrame, false
	}
	if !d.returning {
		w, h := miniW, miniH
		x, y := d.at.X-d.grab.X*w, d.at.Y-d.grab.Y*h
		if d.chip() {
			w, h = min(260, d.origin.W), 40
			x, y = d.at.X-max(24, min(w-24, d.grab.X*d.origin.W)), d.at.Y-h/2
		}
		if b := d.over.box; d.over.id != "" {
			tx, ty := b.X+b.W/2-w/2, b.Y+.56*b.H-h
			if d.list {
				tx, ty = x, b.Y+b.H/2-h/2
			}
			x += (tx - x) * .45
			y += (ty - y) * .45
		}
		d.rect.aim(mygo.Rect{X: x, Y: y, W: w, H: h})
	}
	movingSheet := d.rect.step(dt)
	if !movingSheet && d.returning {
		s.held = nil
	}
	return movingSheet || moving
}
