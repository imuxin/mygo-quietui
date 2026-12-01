package document

import (
	"slices"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
)

type blockDrag struct {
	handle                    *Block
	local, press, grab, card  mygo.Point
	inclusiveMidpoint         bool // Blocks.View has historically put a center hit before its row.
	extend, started, canceled bool
	ids                       Blocks
	layout                    dragLayout
	cardTop                   map[*Block]float32
	spacerAt                  mygo.Rect
	origin                    mygo.Rect
	from                      blockPlace
	end                       int
	oneFlow                   bool
	pitch                     float32
	drop                      blockDrop
	zone                      mygo.Rect // Slot, or the vertical image insertion line.
}

type rowSpring struct {
	x, y  dragAxis
	glide bool
}

type slotSpring struct {
	axes   [4]dragAxis
	target [4]float32
	fade   dragFade
}

func (s *slotSpring) bounds() mygo.Rect {
	return mygo.Rect{X: s.axes[0].position, Y: s.axes[1].position, W: s.axes[2].position, H: s.axes[3].position}
}

type blockMotion struct {
	drag    *blockDrag
	moves   map[*Block]*rowSpring
	slot    *slotSpring
	spacer  *dragFade
	last    time.Time
	flashed Blocks
	flashAt time.Time

	anchor, head, extendFrom, swallow *Block
	extendBy                          int
	selected                          Blocks
	bodyPress                         bool
}

func (m *blockMotion) held() bool { return m.drag != nil && m.drag.started }
func (m *blockMotion) live() bool {
	return m.drag != nil || len(m.moves) != 0 || m.slot != nil || len(m.flashed) != 0 || m.extendFrom != nil || len(m.selected) != 0
}

func (m *blockMotion) observePage(e mygo.InputEvent) {
	switch {
	case e.Kind == mygo.InputPointerDown && e.Button == 0:
		m.bodyPress = true // A grip further down the capture chain claims its press.
	case e.Kind == mygo.InputKeyDown && e.Key == mygo.KeyEscape && e.Mods == 0:
		if m.drag != nil {
			m.drag.canceled = true
		} else {
			m.anchor, m.head, m.selected = nil, nil, nil
		}
	}
}

func (m *blockMotion) observeGrip(b *Block, e mygo.InputEvent) {
	switch {
	case e.Kind == mygo.InputPointerDown && e.Button == 0:
		m.bodyPress, m.swallow = false, nil
		m.drag = &blockDrag{handle: b, local: mygo.Point{X: e.X, Y: e.Y}, extend: e.Mods&mygo.Shift != 0}
		if m.drag.extend {
			m.swallow = b
		}
	case e.Kind == mygo.InputKeyDown && e.Mods == mygo.Shift && (e.Key == mygo.KeyUp || e.Key == mygo.KeyDown):
		m.extendFrom, m.extendBy, m.swallow = b, -1, b
		if e.Key == mygo.KeyDown {
			m.extendBy = 1
		}
	case e.Kind == mygo.InputKeyDown && (e.Key == mygo.KeySpace || e.Key == mygo.KeyEnter):
		m.swallow = nil
	}
}

// A frame owns these short-lived MyGo elements. Only block pointers, measured
// geometry and springs persist to the next build.
type dragFrame struct {
	motion    *blockMotion
	tree      dragTree
	rows      map[*Block]motionRow
	flows     map[*Block]mygo.Element
	order     Blocks
	keySource *Block
	keyDrop   blockDrop
}

func (f *dragFrame) addRow(row motionRow) {
	if f.rows == nil {
		f.rows = make(map[*Block]motionRow)
	}
	f.rows[row.block] = row
}

func (f *dragFrame) addFlow(b *Block, list mygo.Element) {
	if f.flows == nil {
		f.flows = make(map[*Block]mygo.Element)
	}
	f.flows[b] = list
}

func (f *dragFrame) finish(r renderer, list mygo.Element) {
	m := f.motion
	if f.keySource != nil {
		f.tree.index()
		p := f.tree.places[f.keySource]
		bs := *f.tree.children(p.parent)
		if f.tree.move(bs[p.index:bs.sectionEnd(p.index)], f.keyDrop) {
			r.c.Invalidate()
		}
	}
	if m.bodyPress {
		m.bodyPress, m.anchor, m.head, m.selected = false, nil, nil, nil
	}
	if !m.live() {
		return
	}
	if b := m.extendFrom; b != nil {
		if m.anchor == nil {
			m.anchor, m.head = b, b
		}
		if i := slices.Index(f.order, m.head); i >= 0 {
			m.head = f.order[max(0, min(len(f.order)-1, i+m.extendBy))]
			m.selected = f.tree.selection(f.order, m.anchor, m.head)
		}
		m.extendFrom = nil
	}
	moving := false
	tick := dragTick{seconds: dragFrameSeconds(m.last, r.c.Now()), reduced: r.c.Preferences().ReduceMotion}
	if d := m.drag; d != nil {
		f.pointer(r, list, d)
	}
	if m.held() {
		m.last = r.c.Now()
		moving = f.preview(r, list, tick)
	} else {
		m.spacer = nil
		moving = f.drawShifts(r, nil, tick)
		if m.slot != nil {
			if m.slot.fade.step(0, tick) {
				moving = true
			} else {
				m.slot = nil
			}
		}
		if moving {
			m.last = r.c.Now()
		} else {
			m.last = time.Time{}
		}
	}
	if moving {
		r.c.AnimationFrame()
	}
	if !m.held() {
		for _, b := range m.selected {
			if row, ok := f.rows[b]; ok {
				row.wash(r, "block selection", theme.Color(r.t.Colors.Link).Alpha(.14))
				if row.grip.Valid() {
					row.grip.Selected(true)
				}
			}
		}
	}
	f.flash(r)
}

func (f *dragFrame) prepare(d *blockDrag, list mygo.Element, grip mygo.Element) {
	m := f.motion
	if d.extend {
		if m.anchor == nil {
			m.anchor = d.handle
		}
		m.head = d.handle
		m.selected = f.tree.selection(f.order, m.anchor, m.head)
	} else if !slices.Contains(m.selected, d.handle) {
		m.anchor, m.head, m.selected = d.handle, d.handle, nil
	}
	d.ids = m.selected
	if len(d.ids) == 0 {
		d.ids = f.tree.selection(f.order, d.handle, d.handle)
	}
	d.inclusiveMidpoint = f.tree.fixedRoot
	d.layout = f.layout(list)
	var found bool
	var cardBottom, below float32
	d.cardTop = make(map[*Block]float32, len(d.ids))
	for _, b := range d.ids {
		r, ok := d.layout.boxes[b]
		if !ok {
			continue
		} // A folded section carries its hidden blocks in the model.
		row := f.rows[b]
		if found {
			cardBottom += max(below, row.above)
		}
		d.cardTop[b] = cardBottom
		cardBottom += r.span.H
		below = row.below
		if !found {
			d.origin, found = r.span, true
			continue
		}
		left, top := min(d.origin.X, r.span.X), min(d.origin.Y, r.span.Y)
		d.origin = mygo.Rect{X: left, Y: top, W: max(d.origin.X+d.origin.W, r.span.X+r.span.W) - left, H: max(d.origin.Y+d.origin.H, r.span.Y+r.span.H) - top}
	}
	wx, wy := grip.LocalToWindow(d.local.X, d.local.Y)
	d.press = mygo.Point{X: wx, Y: wy}
	x, y, _ := list.WindowToLocal(wx, wy)
	d.grab = mygo.Point{X: x - d.origin.X + chipPad, Y: y - d.origin.Y}
	d.pitch = d.origin.H
	if len(d.ids) == 0 {
		return
	}
	d.from = f.tree.places[d.ids[0]]
	d.oneFlow = true
	for _, b := range d.ids {
		p := f.tree.places[b]
		d.oneFlow = d.oneFlow && p.parent == d.from.parent
		d.end = max(d.end, p.index+1)
	}
	if d.oneFlow {
		gap := d.layout.boxes[d.ids[0]].gap
		for _, b := range (*f.tree.children(d.from.parent))[d.end:] {
			if box, ok := d.layout.boxes[b]; ok {
				gap = box.gap
				break
			}
		}
		d.pitch += gap
	}
}

func (f *dragFrame) pointer(r renderer, list mygo.Element, d *blockDrag) {
	m := f.motion
	source, ok := f.rows[d.handle]
	if !ok || !source.grip.Valid() {
		m.drag = nil
		return
	}
	if d.layout.boxes == nil {
		f.prepare(d, list, source.grip)
	}
	from, dropped := mygo.Drop[*Block](list)
	dropped = dropped && from == d.handle
	from, nativeOver := mygo.DragOver[*Block](list)
	x, y, inside := list.PointerPosition()
	wx, wy := list.LocalToWindow(x, y)
	dx, dy := wx-d.press.X, wy-d.press.Y
	distance2 := dx*dx + dy*dy
	button, captured := source.grip.PressedButton()
	pressed := captured && button == 0
	const liftDistance, commitDistance = 2, 10
	if !d.started && !d.canceled && (pressed || dropped) && distance2 > liftDistance*liftDistance {
		d.started, m.swallow = true, d.handle
		m.moves, m.slot, m.spacer = nil, nil, nil
	}
	if d.started && !d.canceled && (pressed || dropped) {
		d.card = mygo.Point{X: x - d.grab.X, Y: y - d.grab.Y}
		probe := mygo.Point{X: d.card.X + chipPad, Y: d.card.Y + min(d.origin.H, chipMaxH)/2}
		over := inside
		if source.grip.Dragging() {
			over = nativeOver && from == d.handle
		}
		sticky := d.zone
		if m.spacer != nil && d.spacerAt.W > 0 {
			sticky = d.spacerAt
		}
		if !over && !dropped {
			d.drop, d.zone = blockDrop{}, mygo.Rect{}
		} else if d.drop.target == nil || d.drop.side() || !sticky.Contains(probe.X, probe.Y) || !f.tree.accepts(d.ids, d.drop) {
			d.drop, d.zone = d.findDrop(&f.tree, probe)
		}
	}
	if pressed && !dropped && !d.canceled && !source.grip.PressCanceled() {
		return
	}
	if d.started {
		committed := dropped && !d.canceled && distance2 > commitDistance*commitDistance && f.tree.move(d.ids, d.drop)
		var by mygo.Point
		if committed {
			m.moves = nil
			slot := d.zone
			if m.spacer != nil && d.spacerAt.W > 0 {
				slot = d.spacerAt
			} else if m.slot != nil {
				slot = m.slot.bounds()
			}
			by = mygo.Point{X: d.card.X - slot.X, Y: d.card.Y - slot.Y}
			m.slot, m.flashed, m.flashAt = nil, d.ids, r.c.Now()
			m.selected, m.anchor, m.head = nil, nil, nil
		}
		if !committed || !d.drop.side() {
			for _, b := range d.ids {
				if box, visible := d.layout.boxes[b]; visible {
					if !committed {
						by = mygo.Point{X: d.card.X + chipPad - box.span.X, Y: d.card.Y + d.cardTop[b] - box.span.Y}
					}
					s := m.spring(b)
					*s = rowSpring{x: dragAxis{position: by.X}, y: dragAxis{position: by.Y}, glide: true}
				}
			}
		}
		r.c.Invalidate()
	} else if !d.extend && !d.canceled {
		m.anchor, m.head, m.selected = d.handle, d.handle, nil
	}
	m.drag = nil
}

func (m *blockMotion) spring(b *Block) *rowSpring {
	if m.moves == nil {
		m.moves = make(map[*Block]*rowSpring)
	}
	s := m.moves[b]
	if s == nil {
		s = &rowSpring{}
		m.moves[b] = s
	}
	return s
}

func (f *dragFrame) flash(r renderer) {
	m := f.motion
	if len(m.flashed) == 0 {
		return
	}
	elapsed := r.c.Now().Sub(m.flashAt)
	const duration = 2 * time.Second
	if elapsed >= duration {
		m.flashed = nil
		return
	}
	a := min(1, float32(elapsed)/float32(duration/5), float32(duration-elapsed)/float32(duration/5))
	for _, b := range m.flashed {
		if row, ok := f.rows[b]; ok {
			row.wash(r, "drop highlight", theme.Color(r.t.Colors.Link).Alpha(.14*a))
		}
	}
	if elapsed >= duration/5 && elapsed < 4*duration/5 {
		r.c.After(4*duration/5 - elapsed)
	} else {
		r.c.AnimationFrame()
	}
}
