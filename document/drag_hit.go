package document

import (
	"slices"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

const dragIndent = 25

type dragBox struct {
	span, image mygo.Rect
	gap         float32
}

// Bounds in the root list's axes, before preview transforms and spacer growth.
// The pointer is converted back into these axes each frame as a host scrolls.
type dragLayout struct {
	boxes  map[*Block]dragBox
	flows  map[*Block]mygo.Rect
	images Blocks // Reading order breaks ties between two neighboring image edges.
}

func rectInList(rect, list mygo.Rect) mygo.Rect {
	rect.X -= list.X
	rect.Y -= list.Y
	return rect
}

func (m *blockMotion) measureLayout(order Blocks) dragLayout {
	base := m.list.LayoutBounds()
	l := dragLayout{boxes: make(map[*Block]dragBox, len(m.rows)), flows: make(map[*Block]mygo.Rect, len(m.flows))}
	for b, row := range m.rows {
		span := rectInList(row.sheet.LayoutBounds(), base)
		box := dragBox{span: span, gap: row.meta().gap}
		if pic, ok := b.Content.(*Picture); ok {
			box.image = pictureDropBounds(b, pic, span)
		}
		l.boxes[b] = box
	}
	for _, b := range order {
		if l.boxes[b].image.W > 0 {
			l.images = append(l.images, b)
		}
	}
	for parent, flow := range m.flows {
		l.flows[parent] = rectInList(flow.LayoutBounds(), base)
	}
	return l
}

// The picture may take only part of the sheet. Honor its crop, size cap and
// alignment; the caption below the bitmap is outside the horizontal drop zone.
func pictureDropBounds(b *Block, pic *Picture, span mygo.Rect) mygo.Rect {
	if b.Background.A > 0 {
		span.X += 6
		span.Y += 3
		span.W -= 12
		span.H -= 6
	}
	if pic.Bitmap == nil {
		return span
	}
	bw, bh := pic.Bitmap.Size()
	w, h := float32(bw), float32(bh)
	if c := pic.Crop; c[0] >= 0 && c[1] >= 0 && c[2] <= 1 && c[3] <= 1 && c[2] > c[0] && c[3] > c[1] {
		w *= c[2] - c[0]
		h *= c[3] - c[1]
	}
	if w <= 0 || h <= 0 {
		return mygo.Rect{}
	}
	ratio := w / h
	if pic.Width > 0 {
		w = pic.Width
	}
	if pic.Height > 0 {
		ratio = w / pic.Height
	}
	if pic.Share > 0 {
		w = span.W * pic.Share
	}
	w = min(span.W, w)
	switch b.Align {
	case s.Center:
		span.X += (span.W - w) / 2
	case s.End:
		span.X += span.W - w
	}
	span.W, span.H = w, w/ratio
	return span
}

func (l dragLayout) own(b *Block) mygo.Rect {
	span := l.boxes[b].span
	if nestsOnDrag(b) {
		if flow, ok := l.flows[b]; ok {
			span.H = max(0, flow.Y-span.Y-6)
		}
	}
	return span
}

func (d *blockDrag) findDrop(t *dragTree, probe mygo.Point) (blockDrop, mygo.Rect) {
	if len(d.ids) == 1 && kindForDrag(d.ids[0]) == dragImage {
		var nearest blockDrop
		var line mygo.Rect
		var distance float32
		for _, b := range d.layout.images {
			r := d.layout.boxes[b].image
			if r.W <= 0 || probe.Y <= r.Y+r.H*.2 || probe.Y >= r.Y+r.H*.8 {
				continue
			}
			place, x := dropLeft, r.X-4
			switch {
			case probe.X >= r.X-24 && probe.X <= r.X+r.W*.25:
			case probe.X >= r.X+r.W*.75 && probe.X <= r.X+r.W+24:
				place, x = dropRight, r.X+r.W+2
			default:
				continue
			}
			hit := blockDrop{b, place}
			dx := absDrag(probe.X - x)
			if (nearest.target == nil || dx < distance) && t.accepts(d.ids, hit) {
				nearest, distance = hit, dx
				line = mygo.Rect{X: x, Y: r.Y, W: 2, H: r.H}
			}
		}
		if nearest.target != nil {
			return nearest, line
		}
	}
	hit := d.walk(*t.root, probe)
	if !t.accepts(d.ids, hit) {
		return blockDrop{}, mygo.Rect{}
	}
	return hit, d.slotRect(t, hit)
}

// editor/drag.rs Walk::level uses the card's left at half its clipped
// height. The area above a row also belongs to the preceding row's tail.
func (d *blockDrag) walk(bs Blocks, p mygo.Point) blockDrop {
	var b, prev *Block
	for _, next := range bs {
		box, ok := d.layout.boxes[next]
		if !ok {
			continue
		}
		prev, b = b, next
		if box.span.Y+box.span.H >= p.Y {
			break
		}
	}
	if b == nil {
		return blockDrop{}
	}
	span := d.layout.boxes[b].span
	if p.Y >= span.Y && slices.Contains(d.ids, b) {
		return blockDrop{}
	}
	own := d.layout.own(b)
	inside := p.Y >= own.Y && p.Y <= own.Y+own.H
	k := kindForDrag(b)
	if inside && !b.Folded {
		switch k {
		case dragGrid:
			var col *Block
			var nearestX, nearestY float32
			for _, child := range b.Children {
				cb, ok := d.layout.boxes[child]
				if !ok {
					continue
				}
				dx := max(cb.span.X-p.X, p.X-cb.span.X-cb.span.W, 0)
				dy := max(cb.span.Y-p.Y, p.Y-cb.span.Y-cb.span.H, 0)
				if col == nil || dx < nearestX || dx == nearestX && dy < nearestY {
					col, nearestX, nearestY = child, dx, dy
				}
			}
			if col == nil {
				return blockDrop{}
			}
			if len(col.Children) == 0 {
				return blockDrop{col, dropFirstChild}
			}
			return d.walk(col.Children, p)
		case dragQuote, dragCallout, dragColumn:
			if len(b.Children) == 0 {
				return blockDrop{b, dropFirstChild}
			}
			flow := d.layout.flows[b]
			if p.Y >= flow.Y && p.Y <= flow.Y+flow.H {
				return d.walk(b.Children, p)
			}
		}
	}
	if nestsOnDrag(b) && len(b.Children) > 0 && p.Y > own.Y+own.H {
		hit := d.walk(b.Children, p)
		if hit.place == dropAfter && p.X < d.layout.boxes[hit.target].span.X-5 {
			last := slices.Index(b.Children, hit.target)
			if last >= 0 && !slices.ContainsFunc(b.Children[last+1:], func(c *Block) bool { _, ok := d.layout.boxes[c]; return ok }) {
				return blockDrop{b, dropAfter}
			}
		}
		return hit
	}
	mid := own.Y + own.H/2
	if p.Y < mid || (d.inclusiveMidpoint && p.Y == mid) {
		if prev != nil && !slices.Contains(d.ids, prev) && !(nestsOnDrag(prev) && len(prev.Children) > 0) {
			if nestsOnDrag(prev) && p.X-d.layout.own(prev).X > 36 {
				return blockDrop{prev, dropFirstChild}
			}
			return blockDrop{prev, dropAfter}
		}
		if !slices.Contains(d.ids, b) {
			return blockDrop{b, dropBefore}
		}
		return blockDrop{}
	}
	if slices.Contains(d.ids, b) {
		return blockDrop{}
	}
	if nestsOnDrag(b) && (len(b.Children) > 0 || p.X-own.X > 36) {
		return blockDrop{b, dropFirstChild}
	}
	return blockDrop{b, dropAfter}
}

func (d *blockDrag) slotRect(t *dragTree, hit blockDrop) mygo.Rect {
	span := d.layout.boxes[hit.target].span
	x, y, right := span.X, span.Y, span.X+span.W
	gap := d.pitch - d.origin.H
	switch hit.place {
	case dropBefore:
		y -= gap
	case dropAfter:
		y += span.H
	case dropFirstChild:
		x += dragIndent
		y += d.layout.own(hit.target).H
		if flow, ok := d.layout.flows[hit.target]; ok {
			x, y, right = flow.X, flow.Y-gap, flow.X+flow.W
			if nestsOnDrag(hit.target) && len(hit.target.Children) > 0 {
				x = span.X + dragIndent
			}
		}
	}
	to := t.destination(hit)
	if d.oneFlow && to.parent == d.from.parent && to.index >= d.end {
		y -= d.origin.H
	} else {
		y += gap
	}
	return mygo.Rect{X: x - chipPad, Y: y, W: max(2*dragIndent, right-x) + 2*chipPad, H: d.origin.H}
}

// Right-edge column creation follows the pointer, independently of the
// clipped card midpoint used for vertical moves.
func (d *blockDrag) sideDrop(t *dragTree, p mygo.Point) (blockDrop, mygo.Rect) {
	if t.fixedRoot {
		return blockDrop{}, mygo.Rect{}
	}
	check := func(b *Block) (blockDrop, mygo.Rect) {
		r := d.layout.own(b)
		right := r.X + r.W
		inset := float32(0)
		if r.H > 48 {
			inset = r.H * .2
		}
		if r.W > 0 && p.X >= right-min(96, max(24, r.W*.12)) && p.X <= right+32 && p.Y >= r.Y+inset && p.Y <= r.Y+r.H-inset {
			hit := blockDrop{b, dropRight}
			if t.accepts(d.ids, hit) {
				return hit, mygo.Rect{X: right + 2, Y: r.Y, W: 2, H: r.H}
			}
		}
		return blockDrop{}, mygo.Rect{}
	}
	for _, b := range *t.root {
		if kindForDrag(b) == dragGrid {
			for _, col := range b.Children {
				for _, child := range col.Children {
					if hit, r := check(child); hit.target != nil {
						return hit, r
					}
				}
			}
		} else if hit, r := check(b); hit.target != nil {
			return hit, r
		}
	}
	return blockDrop{}, mygo.Rect{}
}
