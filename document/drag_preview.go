package document

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
)

type rowRoom struct{ want, laid float32 }

// Make room by shifting sheets. Only crossing into a child flow puts space in
// the layout itself, so its border, its grid and the page grow around the slot.
func (f *dragFrame) room(d *blockDrag) (map[*Block]rowRoom, bool) {
	if d.drop.target == nil || d.drop.side() {
		return nil, false
	}
	f.tree.index()
	to := f.tree.destination(d.drop)
	rooms := make(map[*Block]rowRoom)
	shift := func(parent *Block, start, end int, want, laid float32) {
		bs := *f.tree.children(parent)
		for _, b := range bs[min(start, len(bs)):min(end, len(bs))] {
			r := rooms[b]
			r.want += want
			r.laid += laid
			rooms[b] = r
		}
	}
	if d.oneFlow && d.from.parent == to.parent {
		if to.index >= d.end {
			shift(to.parent, d.end, to.index, -d.pitch, 0)
		}
		if to.index <= d.from.index {
			shift(to.parent, to.index, d.from.index, d.pitch, 0)
		}
		return rooms, false
	}
	if d.oneFlow && d.from.parent == nil {
		shift(nil, d.end, len(*f.tree.root), -d.pitch, 0)
	}
	bs := *f.tree.children(to.parent)
	if to.parent == nil {
		shift(nil, to.index, len(bs), d.pitch, 0)
		return rooms, false
	}
	shift(to.parent, to.index, len(bs), d.pitch, d.pitch)
	flow := f.flows[to.parent]
	allocated := false
	for _, b := range bs[to.index:] {
		if row, ok := f.rows[b]; ok {
			row.row.Margin(row.gap+d.pitch, 0, 0, 0)
			allocated = true
			break
		}
	}
	if !allocated {
		if flow.Valid() {
			flow.Padding(0, 0, d.pitch, 0)
			if len(bs) == 0 {
				flow.MinHeight(d.layout.flows[to.parent].H + d.pitch)
			}
		} else if row, ok := f.rows[to.parent]; ok {
			row.row.Height(d.layout.boxes[to.parent].span.H + d.pitch)
		}
	}
	growth := d.pitch
	for b := to.parent; b != nil; {
		p := f.tree.places[b]
		if kindForDrag(p.parent) == dragGrid {
			// Only the part of the growing column passing the tallest column
			// increases the height of a side-by-side grid.
			cols := p.parent.Children
			horizontal := len(cols) > 1 && d.layout.boxes[cols[0]].span.X != d.layout.boxes[cols[1]].span.X
			if horizontal {
				var tallest float32
				for _, col := range cols {
					r := d.layout.flows[col]
					tallest = max(tallest, r.Y+r.H)
				}
				r := d.layout.flows[b]
				growth = max(0, r.Y+r.H+growth-tallest)
			} else {
				shift(p.parent, p.index+1, len(cols), growth, growth)
			}
		} else {
			shift(p.parent, p.index+1, len(*f.tree.children(p.parent)), growth, growth)
		}
		b = p.parent
	}
	return rooms, true
}

func (f *dragFrame) preview(r renderer, list mygo.Element, tick dragTick) bool {
	m, d := f.motion, f.motion.drag
	rooms, spacer := f.room(d)
	moving := f.drawShifts(r, rooms, tick)
	zone := d.zone
	if d.drop.target == nil {
		zone = d.origin
		zone.X -= chipPad
		zone.W += 2 * chipPad
	}
	if f.drawSlot(r, list, zone, !spacer && !d.drop.side(), tick) {
		moving = true
	}
	if spacer {
		if m.spacer == nil {
			m.spacer = &dragFade{}
		}
		if m.spacer.step(1, tick) {
			moving = true
		}
		parent := f.tree.destination(d.drop).parent
		// The overlay follows the container's springs while its own children make room.
		zone.Y += f.ancestorShift(parent)
		d.spacerAt = zone
		drawDragSlot(r, list, zone, m.spacer.position)
	} else {
		m.spacer = nil
	}
	if d.drop.side() {
		list.Children(func() {
			mygo.Box(r.c).Key("image insertion").Absolute().Left(d.zone.X).Top(d.zone.Y).Size(d.zone.W, d.zone.H).
				Radius(1).Background(theme.Color(r.t.Colors.Link)).IgnoreInput(true).AccessHidden(true)
		})
	} else if d.drop.target != nil {
		parent := f.tree.destination(d.drop).parent
		if parent != nil && kindForDrag(parent) != dragColumn && kindForDrag(parent) != dragCallout {
			if row, ok := f.rows[parent]; ok {
				row.wash(r, "drop container", theme.Color(r.t.Colors.Link).Alpha(25.0/255))
			}
		}
	}
	f.carry(r, d, rooms, zone.W)
	f.rows[d.handle].cardHandle(r, list, d)
	list.Cursor(mygo.CursorGrabbing)
	return moving
}

func (f *dragFrame) drawSlot(r renderer, list mygo.Element, zone mygo.Rect, visible bool, tick dragTick) bool {
	m := f.motion
	if m.slot == nil {
		if !visible {
			return false
		}
		m.slot = &slotSpring{}
	}
	s := m.slot
	alpha := float32(0)
	if visible {
		alpha = 1
		values := [4]float32{zone.X, zone.Y, zone.W, zone.H}
		reset := s.fade.position < .02
		retarget := reset
		for i, v := range values {
			if absDrag(v-s.target[i]) >= 1 {
				retarget = true
			}
			if reset {
				s.axes[i] = dragAxis{position: v}
			}
		}
		if retarget {
			s.target = values
		}
	}
	moving := s.fade.step(alpha, tick)
	for i := range s.axes {
		if s.axes[i].step(s.target[i], tick) {
			moving = true
		}
	}
	if !visible && !moving {
		m.slot = nil
		return false
	}
	drawDragSlot(r, list, s.bounds(), s.fade.position)
	return moving
}

func drawDragSlot(r renderer, list mygo.Element, rect mygo.Rect, alpha float32) {
	list.Children(func() {
		mygo.Box(r.c).Absolute().Left(rect.X).Top(rect.Y).Size(rect.W, rect.H).Radius(9).
			Background(r.ink.Alpha(.08 * max(0, min(1, alpha)))).IgnoreInput(true).AccessHidden(true).ZIndex(-1)
	})
}

func (f *dragFrame) drawShifts(r renderer, rooms map[*Block]rowRoom, tick dragTick) bool {
	m := f.motion
	for b, room := range rooms {
		if room.want != 0 || room.laid != 0 {
			m.spring(b)
		}
	}
	moving := false
	for b, s := range m.moves {
		row, ok := f.rows[b]
		if !ok {
			delete(m.moves, b)
			continue
		}
		room := rooms[b]
		if s.x.step(0, tick) {
			moving = true
		}
		if s.y.step(room.want, tick) {
			moving = true
		}
		x, y := s.x.position, s.y.position-room.laid
		row.sheet.Translate(x, y)
		if s.glide {
			row.row.ZIndex(1)
			if row.grip.Valid() {
				row.grip.Translate(x, y)
			}
		}
		if s.x == (dragAxis{}) && s.y == (dragAxis{}) && room.laid == 0 {
			delete(m.moves, b)
		}
	}
	return moving
}

func (f *dragFrame) ancestorShift(parent *Block) float32 {
	var y float32
	for b := parent; b != nil; b = f.tree.places[b].parent {
		if s := f.motion.moves[b]; s != nil {
			y += s.y.position
		}
	}
	return y
}

func (f *dragFrame) carry(r renderer, d *blockDrag, rooms map[*Block]rowRoom, width float32) {
	f.tree.index()
	if d.drop.side() || width <= 2*chipPad {
		width = d.origin.W + 2*chipPad
	}
	h := min(d.origin.H, chipMaxH)
	first := true
	for _, b := range d.ids {
		row, ok := f.rows[b]
		if !ok {
			continue
		}
		base := d.layout.boxes[b].span
		parent := f.tree.places[b].parent
		dy := d.card.Y + d.cardTop[b] - base.Y - f.ancestorShift(parent) - rooms[b].laid
		row.sheet.Translate(d.card.X+chipPad-base.X, dy).IgnoreInput(true)
		row.row.ZIndex(2)
		for p := parent; p != nil; p = f.tree.places[p].parent {
			if ancestor, ok := f.rows[p]; ok {
				ancestor.row.ZIndex(2)
			}
		}
		if width != d.origin.W+2*chipPad {
			row.row.Height(base.H)
			row.sheet.Width(width - 2*chipPad)
		}
		row.content.ClipInset(0, 0, max(0, d.cardTop[b]+base.H-h), 0, 0)
		if first {
			row.paper(r, width, h)
			first = false
		}
	}
}
