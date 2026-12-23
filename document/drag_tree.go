package document

import "slices"

type dragKind uint8

const (
	dragLeaf dragKind = iota
	dragText
	dragList
	dragQuote
	dragCallout
	dragGrid
	dragColumn
	dragTable
	dragImage
)

func kindForDrag(b *Block) dragKind {
	if b != nil {
		switch b.Content.(type) {
		case nil, Text, *Text, Heading, *Heading:
			return dragText
		case Bullet, *Bullet, Ordered, *Ordered, *Todo:
			return dragList
		case Quote, *Quote:
			return dragQuote
		case Callout, *Callout:
			return dragCallout
		case Grid, *Grid:
			return dragGrid
		case Column, *Column:
			return dragColumn
		case *Table:
			return dragTable
		case *Picture:
			return dragImage
		}
	}
	return dragLeaf
}

func nestsOnDrag(b *Block) bool {
	k := kindForDrag(b)
	return !b.Folded && (k == dragList || k == dragText && len(b.Children) > 0)
}

type dropPlace uint8

const (
	dropBefore dropPlace = iota
	dropAfter
	dropFirstChild
	dropLeft
	dropRight
)

type blockDrop struct {
	target *Block
	place  dropPlace
}

func (d blockDrop) side() bool { return d.place == dropLeft || d.place == dropRight }

type blockPlace struct {
	parent *Block
	index  int
}

// The root of a Page is writable. Blocks.View receives a slice by value and
// can publish permutations of its root, and changes inside its blocks.
type dragTree struct {
	root      *Blocks
	fixedRoot bool
	places    map[*Block]blockPlace
}

func (t *dragTree) index() {
	if t.places != nil {
		return
	}
	t.places = make(map[*Block]blockPlace)
	var walk func(*Block, Blocks)
	walk = func(parent *Block, bs Blocks) {
		for i, b := range bs {
			if b != nil {
				t.places[b] = blockPlace{parent, i}
				walk(b, b.Children)
			}
		}
	}
	walk(nil, *t.root)
}

func (t *dragTree) children(parent *Block) *Blocks {
	if parent == nil {
		return t.root
	}
	return &parent.Children
}

// Visible is in reading order. Folded headings take the siblings they hide,
// and a selected parent carries its subtree just once.
func (t *dragTree) selection(visible Blocks, anchor, head *Block) Blocks {
	a, z := slices.Index(visible, anchor), slices.Index(visible, head)
	if a < 0 || z < 0 {
		return nil
	}
	t.index()
	var ids Blocks
	included := make(map[*Block]bool)
	for _, b := range visible[min(a, z) : max(a, z)+1] {
		p := t.places[b]
		covered := false
		for parent := p.parent; parent != nil; parent = t.places[parent].parent {
			if included[parent] {
				covered = true
				break
			}
		}
		if !covered && !included[b] {
			bs := *t.children(p.parent)
			for _, member := range bs[p.index:bs.sectionEnd(p.index)] {
				if member != nil {
					ids = append(ids, member)
					included[member] = true
				}
			}
		}
	}
	return ids
}

func (t *dragTree) destination(d blockDrop) blockPlace {
	if d.place == dropFirstChild {
		return blockPlace{parent: d.target}
	}
	p := t.places[d.target]
	if d.place == dropAfter {
		p.index = (*t.children(p.parent)).sectionEnd(p.index)
	}
	return p
}

func (t *dragTree) accepts(ids Blocks, d blockDrop) bool {
	t.index()
	at, found := t.places[d.target]
	if !found || len(ids) == 0 {
		return false
	}
	for b := d.target; b != nil; b = t.places[b].parent {
		if slices.Contains(ids, b) {
			return false
		}
	}
	if d.side() {
		if d.place == dropLeft && (len(ids) != 1 || kindForDrag(ids[0]) != dragImage || kindForDrag(d.target) != dragImage) {
			return false
		}
		if kindForDrag(d.target) == dragGrid || kindForDrag(d.target) == dragColumn {
			return false
		}
		for _, b := range ids {
			source, ok := t.places[b]
			if !ok || t.fixedRoot && source.parent == nil || kindForDrag(b) == dragGrid || kindForDrag(b) == dragColumn {
				return false
			}
		}
		grid := t.places[at.parent].parent
		return at.parent == nil || kindForDrag(at.parent) == dragColumn && kindForDrag(grid) == dragGrid && len(grid.Children) < maxColumns
	}
	k := kindForDrag(d.target)
	if d.place == dropFirstChild && (d.target.Folded || !(nestsOnDrag(d.target) || k == dragQuote || k == dragCallout || k == dragColumn)) {
		return false
	}
	parent := t.destination(d).parent
	depth, inQuote, inCallout := 1, false, false
	for b := parent; b != nil; b = t.places[b].parent {
		depth++
		inQuote = inQuote || kindForDrag(b) == dragQuote
		inCallout = inCallout || kindForDrag(b) == dragCallout
	}
	if depth > 16 || kindForDrag(parent) == dragGrid {
		return false
	}
	rootDelta := 0
	for _, b := range ids {
		p, ok := t.places[b]
		if !ok {
			return false
		}
		if p.parent == nil {
			rootDelta--
		}
		if parent == nil {
			rootDelta++
		}
		switch kindForDrag(b) {
		case dragColumn:
			return false
		case dragGrid:
			if parent != nil {
				return false
			}
		case dragQuote:
			if inQuote {
				return false
			}
		case dragCallout, dragTable:
			if inQuote || inCallout {
				return false
			}
		}
	}
	return !t.fixedRoot || rootDelta == 0
}

// Publish the edited sibling lists together after validation. A root whose
// length stays the same keeps its backing slice for existing callers.
func (t *dragTree) move(ids Blocks, d blockDrop) bool {
	if !t.accepts(ids, d) {
		return false
	}
	lists := make(map[*Block]Blocks)
	edit := func(parent *Block) Blocks {
		if bs, ok := lists[parent]; ok {
			return bs
		}
		bs := slices.Clone(*t.children(parent))
		lists[parent] = bs
		return bs
	}
	var oldContainers Blocks
	for _, b := range ids {
		p, ok := t.places[b]
		if !ok {
			return false
		}
		bs := edit(p.parent)
		i := slices.Index(bs, b)
		if i < 0 {
			return false
		}
		lists[p.parent] = slices.Delete(bs, i, i+1)
		if p.parent != nil && !slices.Contains(oldContainers, p.parent) {
			oldContainers = append(oldContainers, p.parent)
		}
	}
	ratios := make(map[*Block]float32)
	parent := t.places[d.target].parent
	switch {
	case d.side():
		col := New(Column{Ratio: .5}, ids...)
		if parent == nil {
			old := New(Column{Ratio: .5}, d.target)
			pair := Blocks{old, col}
			if d.place == dropLeft {
				pair[0], pair[1] = pair[1], pair[0]
			}
			bs := edit(nil)
			bs[slices.Index(bs, d.target)] = New(Grid{}, pair...)
		} else {
			grid := t.places[parent].parent
			cols := edit(grid)
			at := slices.Index(cols, parent)
			if d.place == dropRight {
				at++
			}
			share := 1 / float32(len(cols)+1)
			for i, oldShare := range columnShares(cols) {
				ratios[cols[i]] = oldShare * (1 - share)
			}
			ratios[col] = share
			lists[grid] = slices.Insert(cols, at, col)
		}
	case d.place == dropFirstChild:
		lists[d.target] = slices.Insert(edit(d.target), 0, ids...)
	default:
		bs := edit(parent)
		at := slices.Index(bs, d.target)
		if d.place == dropAfter {
			at = bs.sectionEnd(at)
		}
		lists[parent] = slices.Insert(bs, at, ids...)
	}
	// Normalize only containers emptied by this move. Hosts may have other
	// empty columns or quotes ready for editing elsewhere on the page.
	for i := 0; i < len(oldContainers); i++ {
		b := oldContainers[i]
		k := kindForDrag(b)
		if len(edit(b)) != 0 || (k != dragColumn && k != dragQuote && k != dragCallout) {
			continue
		}
		up := t.places[b].parent
		bs := edit(up)
		at := slices.Index(bs, b)
		if at < 0 {
			continue
		}
		lists[up] = slices.Delete(bs, at, at+1)
		if up != nil && !slices.Contains(oldContainers, up) {
			oldContainers = append(oldContainers, up)
		}
	}
	for _, grid := range oldContainers {
		if kindForDrag(grid) != dragGrid {
			continue
		}
		cols := edit(grid)
		if len(cols) < 2 {
			parent := t.places[grid].parent
			bs := edit(parent)
			at := slices.Index(bs, grid)
			var contents Blocks
			if len(cols) == 1 {
				contents = edit(cols[0])
			}
			if at >= 0 {
				lists[parent] = slices.Replace(bs, at, at+1, contents...)
			}
			continue
		}
		var total float32
		for _, c := range cols {
			if _, changed := ratios[c]; !changed {
				ratios[c] = columnRatio(c)
			}
			total += ratios[c]
		}
		for _, c := range cols {
			ratios[c] /= total
		}
	}
	if bs, ok := lists[nil]; ok && t.fixedRoot && len(bs) != len(*t.root) {
		return false
	}
	changed := false
	for parent, bs := range lists {
		dst := t.children(parent)
		if slices.Equal(*dst, bs) {
			continue
		}
		changed = true
		if len(*dst) == len(bs) {
			copy(*dst, bs)
		} else {
			*dst = bs
		}
	}
	for col, ratio := range ratios {
		setColumnRatio(col, ratio)
	}
	return changed
}
