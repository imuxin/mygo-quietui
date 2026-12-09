package document

import (
	"slices"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

type rowRoom struct{ want, laid float32 }

// Make room by shifting sheets. Only crossing into a child flow puts space in
// the layout itself, so its border, its grid and the page grow around the slot.
func (m *blockMotion) room(tree *dragTree, d *blockDrag) (map[*Block]rowRoom, bool) {
	if d.drop.target == nil || d.drop.side() {
		return nil, false
	}
	tree.index()
	to := tree.destination(d.drop)
	rooms := make(map[*Block]rowRoom)
	shift := func(parent *Block, start, end int, want, laid float32) {
		bs := *tree.children(parent)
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
		shift(nil, d.end, len(*tree.root), -d.pitch, 0)
	}
	bs := *tree.children(to.parent)
	if to.parent == nil {
		shift(nil, to.index, len(bs), d.pitch, 0)
		return rooms, false
	}
	shift(to.parent, to.index, len(bs), d.pitch, d.pitch)
	allocated := false
	for _, b := range bs[to.index:] {
		if _, ok := m.rows[b]; ok {
			m.rowExtra[b] = d.pitch
			allocated = true
			break
		}
	}
	if !allocated {
		if flow, ok := m.flows[to.parent]; ok && flow.Valid() {
			m.flowPadBottom[to.parent] = d.pitch
			if len(bs) == 0 {
				m.flowMinH[to.parent] = d.layout.flows[to.parent].H + d.pitch
			}
		} else if _, ok := m.rows[to.parent]; ok {
			m.rowH[to.parent] = d.layout.boxes[to.parent].span.H + d.pitch
		}
	}
	growth := d.pitch
	for b := to.parent; b != nil; {
		p := tree.places[b]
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
			shift(p.parent, p.index+1, len(*tree.children(p.parent)), growth, growth)
		}
		b = p.parent
	}
	return rooms, true
}

func (m *blockMotion) preview(tick dragTick) bool {
	d := m.drag
	tree := m.newTree()
	rooms, spacer := m.room(&tree, d)
	moving := m.stepShifts(rooms, tick)
	zone := d.zone
	if d.drop.target == nil {
		zone = d.origin
		zone.X -= chipPad
		zone.W += 2 * chipPad
	}
	if m.stepSlot(zone, !spacer && !d.drop.side(), tick) {
		moving = true
	}
	if spacer {
		if m.spacer == nil {
			m.spacer = &dragFade{}
		}
		if m.spacer.step(1, tick) {
			moving = true
		}
		parent := tree.destination(d.drop).parent
		// The overlay follows the container's springs while its own children make room.
		zone.Y += m.ancestorShift(&tree, parent)
		d.spacerAt = zone
		m.spacerVis = true
		m.spacerRect = zone
		m.spacerAlpha = m.spacer.position
	} else {
		m.spacer = nil
	}
	if d.drop.side() {
		m.imgLineVis = true
		m.imgLineRect = d.zone
	} else if d.drop.target != nil {
		parent := tree.destination(d.drop).parent
		if parent != nil && kindForDrag(parent) != dragColumn && kindForDrag(parent) != dragCallout {
			m.dropContainer = parent
		}
	}
	m.carry(&tree, d, rooms, zone.W)
	m.carriedVis = true
	m.carriedBlock = d.handle
	m.carriedPos = mygo.Point{X: d.card.X + d.grab.X - d.local.X, Y: d.card.Y + d.grab.Y - d.local.Y}
	return moving
}

func (m *blockMotion) stepSlot(zone mygo.Rect, visible bool, tick dragTick) bool {
	if m.slot == nil {
		if !visible {
			return false
		}
		m.slot = &slotSpring{}
	}
	sp := m.slot
	alpha := float32(0)
	if visible {
		alpha = 1
		values := [4]float32{zone.X, zone.Y, zone.W, zone.H}
		reset := sp.fade.position < .02
		retarget := reset
		for i, v := range values {
			if absDrag(v-sp.target[i]) >= 1 {
				retarget = true
			}
			if reset {
				sp.axes[i] = dragAxis{position: v}
			}
		}
		if retarget {
			sp.target = values
		}
	}
	moving := sp.fade.step(alpha, tick)
	for i := range sp.axes {
		if sp.axes[i].step(sp.target[i], tick) {
			moving = true
		}
	}
	if !visible && !moving {
		m.slot = nil
		return false
	}
	m.slotVis = true
	m.slotRect = sp.bounds()
	m.slotAlpha = sp.fade.position
	return moving
}

func (m *blockMotion) stepShifts(rooms map[*Block]rowRoom, tick dragTick) bool {
	for b, room := range rooms {
		if room.want != 0 || room.laid != 0 {
			m.spring(b)
		}
	}
	moving := false
	for b, sp := range m.moves {
		if _, ok := m.rows[b]; !ok {
			delete(m.moves, b)
			continue
		}
		room := rooms[b]
		if sp.x.step(0, tick) {
			moving = true
		}
		if sp.y.step(room.want, tick) {
			moving = true
		}
		x, y := sp.x.position, sp.y.position-room.laid
		if x != 0 || y != 0 {
			m.rowShift[b] = mygo.Point{X: x, Y: y}
		}
		if sp.glide {
			m.rowZ[b] = 1
			if x != 0 || y != 0 {
				m.gripShift[b] = mygo.Point{X: x, Y: y}
			}
		}
		if sp.x == (dragAxis{}) && sp.y == (dragAxis{}) && room.laid == 0 {
			delete(m.moves, b)
		}
	}
	return moving
}

func (m *blockMotion) ancestorShift(tree *dragTree, parent *Block) float32 {
	var y float32
	for b := parent; b != nil; b = tree.places[b].parent {
		if sp := m.moves[b]; sp != nil {
			y += sp.y.position
		}
	}
	return y
}

func (m *blockMotion) carry(tree *dragTree, d *blockDrag, rooms map[*Block]rowRoom, width float32) {
	tree.index()
	if d.drop.side() || width <= 2*chipPad {
		width = d.origin.W + 2*chipPad
	}
	h := min(d.origin.H, chipMaxH)
	first := true
	for _, b := range d.ids {
		if _, ok := m.rows[b]; !ok {
			continue
		}
		base := d.layout.boxes[b].span
		parent := tree.places[b].parent
		dy := d.card.Y + d.cardTop[b] - base.Y - m.ancestorShift(tree, parent) - rooms[b].laid
		m.rowShift[b] = mygo.Point{X: d.card.X + chipPad - base.X, Y: dy}
		m.sheetIgnore[b] = true
		m.rowZ[b] = 2
		for p := parent; p != nil; p = tree.places[p].parent {
			if _, ok := m.rows[p]; ok {
				m.rowZ[p] = 2
			}
		}
		if width != d.origin.W+2*chipPad {
			m.rowH[b] = base.H
			m.sheetW[b] = width - 2*chipPad
		}
		if clip := max(0, d.cardTop[b]+base.H-h); clip > 0 {
			m.contentClipBottom[b] = clip
		}
		if first {
			m.paperBlock = b
			m.paperW, m.paperH = width, h
			first = false
		}
	}
}

// Reactive binding accessors read by view.go and motion.go.

func (m *blockMotion) flowAttr(parent *Block, empty bool) style.Attr {
	m.frameRev.Get()
	var attrs []style.Attr
	if empty {
		attrs = append(attrs, style.MinHeight(22))
	}
	if pad := m.flowPadBottom[parent]; pad > 0 {
		attrs = append(attrs, style.Padding(0, 0, pad, 0))
	}
	if mh := m.flowMinH[parent]; mh > 0 {
		attrs = append(attrs, style.MinHeight(mh))
	}
	if len(attrs) == 0 {
		return style.Attr{}
	}
	return style.Of(attrs...)
}

func (m *blockMotion) rowExtraGap(b *Block) float32 {
	m.frameRev.Get()
	return m.rowExtra[b]
}

func (m *blockMotion) rowAttr(b *Block) style.Attr {
	m.frameRev.Get()
	var attrs []style.Attr
	if z := m.rowZ[b]; z != 0 {
		attrs = append(attrs, style.ZIndex(z))
	}
	if h := m.rowH[b]; h > 0 {
		attrs = append(attrs, style.Height(h))
	}
	if len(attrs) == 0 {
		return style.Attr{}
	}
	return style.Of(attrs...)
}

func (m *blockMotion) sheetAttr(b *Block) style.Attr {
	m.frameRev.Get()
	if w := m.sheetW[b]; w > 0 {
		return style.Width(w)
	}
	return style.Attr{}
}

func (m *blockMotion) sheetPose(b *Block) func() style.Transform {
	return func() style.Transform {
		m.frameRev.Get()
		p := m.rowShift[b]
		return style.Transform{X: p.X, Y: p.Y}
	}
}

func (m *blockMotion) gripPose(b *Block) func() style.Transform {
	return func() style.Transform {
		m.frameRev.Get()
		p := m.gripShift[b]
		return style.Transform{X: p.X, Y: p.Y}
	}
}

func (m *blockMotion) sheetIgnoresInput(b *Block) bool {
	m.frameRev.Get()
	return m.sheetIgnore[b]
}

func (m *blockMotion) contentClip(b *Block) func() style.Inset {
	return func() style.Inset {
		m.frameRev.Get()
		if clip := m.contentClipBottom[b]; clip > 0 {
			return style.Inset{Bottom: clip}
		}
		return style.Inset{}
	}
}

func (m *blockMotion) drawSheetOverlays(b *Block) {
	mygo.Show(func() bool {
		m.frameRev.Get()
		return m.paperBlock == b
	}, func() {
		paper := mygo.Box().Key("lifted paper").Style(
			style.Position(style.Absolute), style.Top(0), style.Left(-chipPad),
			style.Width(func() float32 { m.frameRev.Get(); return m.paperW }),
			style.Height(func() float32 { m.frameRev.Get(); return m.paperH }),
			style.ZIndex(-1),
			style.Dynamic(func() style.Attr { return theme.ShadowAttr(m.getTheme().Shadows.Toast) }),
		).IgnoreInput(true).AccessHidden(true)
		theme.SurfaceFunc(paper,
			func() style.Color { return theme.Color(m.getTheme().Colors.Paper) },
			func() float32 { return 9 },
		)
	})

	mygo.Show(func() bool {
		return m.isSelected(b)
	}, func() {
		mygo.Box().Key("block selection").Style(
			style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.Left(0), style.Right(0),
			style.Radius(3),
			style.Background(func() style.Color { return theme.Color(m.getTheme().Colors.Link).Alpha(.14) }),
		).IgnoreInput(true).AccessHidden(true)
	})

	mygo.Show(func() bool {
		m.frameRev.Get()
		return m.dropContainer == b
	}, func() {
		mygo.Box().Key("drop container").Style(
			style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.Left(0), style.Right(0),
			style.Radius(3),
			style.Background(func() style.Color { return theme.Color(m.getTheme().Colors.Link).Alpha(25.0 / 255) }),
		).IgnoreInput(true).AccessHidden(true)
	})

	mygo.Show(func() bool {
		m.frameRev.Get()
		return m.flashAlpha > 0 && slices.Contains(m.flashed, b)
	}, func() {
		mygo.Box().Key("drop highlight").Style(
			style.Position(style.Absolute), style.Top(0), style.Bottom(0), style.Left(0), style.Right(0),
			style.Radius(3),
			style.Background(func() style.Color {
				m.frameRev.Get()
				return theme.Color(m.getTheme().Colors.Link).Alpha(.14 * m.flashAlpha)
			}),
		).IgnoreInput(true).AccessHidden(true)
	})
}

func (m *blockMotion) drawOverlays() {
	mygo.Show(func() bool { m.frameRev.Get(); return m.slotVis }, func() {
		mygo.Box().Key("drag slot").Style(
			style.Position(style.Absolute),
			style.Left(func() float32 { m.frameRev.Get(); return m.slotRect.X }),
			style.Top(func() float32 { m.frameRev.Get(); return m.slotRect.Y }),
			style.Width(func() float32 { m.frameRev.Get(); return m.slotRect.W }),
			style.Height(func() float32 { m.frameRev.Get(); return m.slotRect.H }),
			style.Radius(9), style.ZIndex(-1),
			style.Background(func() style.Color {
				m.frameRev.Get()
				return m.inkColor().Alpha(.08 * max(0, min(1, m.slotAlpha)))
			}),
		).IgnoreInput(true).AccessHidden(true)
	})

	mygo.Show(func() bool { m.frameRev.Get(); return m.spacerVis }, func() {
		mygo.Box().Key("drag spacer slot").Style(
			style.Position(style.Absolute),
			style.Left(func() float32 { m.frameRev.Get(); return m.spacerRect.X }),
			style.Top(func() float32 { m.frameRev.Get(); return m.spacerRect.Y }),
			style.Width(func() float32 { m.frameRev.Get(); return m.spacerRect.W }),
			style.Height(func() float32 { m.frameRev.Get(); return m.spacerRect.H }),
			style.Radius(9), style.ZIndex(-1),
			style.Background(func() style.Color {
				m.frameRev.Get()
				return m.inkColor().Alpha(.08 * max(0, min(1, m.spacerAlpha)))
			}),
		).IgnoreInput(true).AccessHidden(true)
	})

	mygo.Show(func() bool { m.frameRev.Get(); return m.imgLineVis }, func() {
		mygo.Box().Key("image insertion").Style(
			style.Position(style.Absolute),
			style.Left(func() float32 { m.frameRev.Get(); return m.imgLineRect.X }),
			style.Top(func() float32 { m.frameRev.Get(); return m.imgLineRect.Y }),
			style.Width(func() float32 { m.frameRev.Get(); return m.imgLineRect.W }),
			style.Height(func() float32 { m.frameRev.Get(); return m.imgLineRect.H }),
			style.Radius(1),
			style.Background(func() style.Color { return theme.Color(m.getTheme().Colors.Link) }),
		).IgnoreInput(true).AccessHidden(true)
	})

	mygo.DynamicOn(func() *Block {
		m.frameRev.Get()
		if !m.carriedVis {
			return nil
		}
		return m.carriedBlock
	}, func(b *Block) {
		if b == nil {
			return
		}
		glyph, family := (blockView{b: b}).gripGlyph()
		ui.BlockHandle(glyph, "", ui.BlockHandleProps{
			GlyphColorWhen: func() style.Color { return theme.Color(m.getTheme().Colors.Chips[family].Ink) },
		}).Key("carried handle").Style(
			style.Position(style.Absolute),
			style.Left(func() float32 { m.frameRev.Get(); return m.carriedPos.X }),
			style.Top(func() float32 { m.frameRev.Get(); return m.carriedPos.Y }),
			style.ZIndex(3),
		).TabStop(false).IgnoreInput(true).AccessHidden(true)
	})
}
