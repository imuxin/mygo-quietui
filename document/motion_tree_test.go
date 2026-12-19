package document

import (
	"image"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

// Move the original grab point so that the card's left edge and clipped
// vertical center reach the requested point (editor/drag.rs update_block_drop).
func dragCardTo(t *testing.T, w *mygo.Tester, handle string, source mygo.Rect, probe mygo.Point) {
	t.Helper()
	x, y := center(bounds(t, w, "移动「"+handle+"」"))
	tx, ty := x+probe.X-source.X, y+probe.Y-source.Y-min(source.H, chipMaxH)/2
	w.Press(pt(x, y), 0)
	w.MoveTo(pt(x+2.5, y))
	w.Advance(dragRefresh)
	w.MoveTo(pt(tx, ty))
	w.Advance(3 * dragRefresh)
	w.Release(pt(tx, ty))
	w.Advance(40 * dragRefresh)
}

func inRow(r mygo.Rect, x, y float32) mygo.Point { return mygo.Point{X: r.X + x, Y: r.Y + r.H*y} }

func TestPageDragListQuoteAndColumn(t *testing.T) {
	var activations int
	button := Button{Label: "Ping", Activate: func() { activations++ }}
	source := Rich(Run{Text: "Cargo", Marks: Marks{Bold: true}}, Run{Object: button})
	list := Line(Bullet{}, "Nest")
	quoteTarget := P("Quote line")
	quote := New(Quote{}, quoteTarget)
	leftLine, rightLine := P("Left line"), P("Right line")
	left, right := New(Column{Ratio: .3}, leftLine), New(Column{Ratio: .7}, rightLine)
	grid := New(Grid{}, left, right)
	tail := P("Tail")
	page := &Page{Title: Plain("Flows"), Blocks: Blocks{source, list, quote, grid, tail}}
	w := pageDragTester(t, page)
	// The grip preserves the content's full accessible name, including its button.
	handle := source.Text.String()
	src := bounds(t, w, "Cargo")
	nest := bounds(t, w, "Nest")
	dragCardTo(t, w, handle, src, inRow(nest, 55, .8))
	if !slices.Equal(list.Children, Blocks{source}) || !slices.Equal(page.Blocks, Blocks{list, quote, grid, tail}) {
		t.Fatalf("empty list did not accept the block: %v", w.Texts())
	}
	q := bounds(t, w, "Quote line")
	dragCardTo(t, w, handle, bounds(t, w, "Cargo"), inRow(q, 48, .25))
	if len(list.Children) != 0 || !slices.Equal(quote.Children, Blocks{source, quoteTarget}) {
		t.Fatalf("list to quote failed: %v", w.Texts())
	}
	r := bounds(t, w, "Right line")
	dragCardTo(t, w, handle, bounds(t, w, "Cargo"), inRow(r, 48, .8))
	if !slices.Equal(quote.Children, Blocks{quoteTarget}) || !slices.Equal(right.Children, Blocks{rightLine, source}) {
		t.Fatalf("quote to right column failed: %v", w.Texts())
	}
	l := bounds(t, w, "Left line")
	dragCardTo(t, w, handle, bounds(t, w, "Cargo"), inRow(l, 50, .2))
	if !slices.Equal(right.Children, Blocks{rightLine}) || !slices.Equal(left.Children, Blocks{source, leftLine}) {
		t.Fatalf("column transfer failed: %v", w.Texts())
	}
	dragCardTo(t, w, handle, bounds(t, w, "Cargo"), inRow(bounds(t, w, "Tail"), 85, .85))
	if page.Blocks[len(page.Blocks)-1] != source || len(left.Children) != 1 || columnRatio(left) != .3 || columnRatio(right) != .7 {
		t.Fatalf("outdent from the grid changed a column or failed to reach the root: %v", w.Texts())
	}
	click(t, w, "Ping")
	if activations != 1 || !source.Text[0].Marks.Bold {
		t.Fatal("moving the block lost its inline binding or marks")
	}
}

func TestPageRangeDragAndFoldedSection(t *testing.T) {
	task := &Todo{}
	a, b, c := P("A"), Line(task, "B"), P("C")
	header := H(2, "Folded")
	header.Folded = true
	hidden, sub := P("Hidden"), H(3, "Hidden subheading")
	end := H(2, "Next")
	reference, tail := P("Reference"), P("Last")
	q := New(Quote{}, reference)
	page := &Page{Title: Plain("Sections"), Blocks: Blocks{a, b, c, header, hidden, sub, end, q, tail}}
	w := pageDragTester(t, page)
	x, y := center(bounds(t, w, "移动「A」"))
	w.Press(pt(x, y), mygo.Shift)
	w.Release(pt(x, y))
	x, y = center(bounds(t, w, "移动「C」"))
	w.Press(pt(x, y), mygo.Shift)
	w.Release(pt(x, y))
	if w.HasText("上移一块") {
		t.Fatal("range selection opened a handle menu")
	}
	first, last := bounds(t, w, "A"), bounds(t, w, "C")
	union := first
	union.H = last.Y + last.H - first.Y
	dragCardTo(t, w, "B", union, inRow(bounds(t, w, "Reference"), 60, .8))
	if !slices.Equal(q.Children, Blocks{reference, a, b, c}) || len(page.Blocks) != 6 {
		t.Fatalf("shift-selected range did not enter the quote in order: %v", w.Texts())
	}
	click(t, w, "任务「B」")
	if !task.Done {
		t.Fatal("selected task lost its native checkbox binding")
	}
	dragCardTo(t, w, "Folded", bounds(t, w, "Folded"), inRow(bounds(t, w, "Last"), 65, .8))
	if !slices.Equal(page.Blocks, Blocks{end, q, tail, header, hidden, sub}) {
		t.Fatalf("moving a folded heading split its section: %v", w.Texts())
	}
	click(t, w, "展开「Folded」")
	if !w.HasText("Hidden") || !w.HasText("Hidden subheading") {
		t.Fatal("folded content did not survive the move")
	}
}

func TestPageKeyboardRangeAcrossParents(t *testing.T) {
	child, outer, other, target := P("Inner"), P("Outer"), P("Keep"), P("Target")
	parent := Line(Bullet{}, "Parent", other, child)
	callout := New(Callout{}, target)
	p := &Page{Blocks: Blocks{parent, outer, callout, P("Tail")}}
	w := pageDragTester(t, p)
	x, y := center(bounds(t, w, "移动「Inner」"))
	w.Press(pt(x, y), mygo.Shift)
	w.Release(pt(x, y))
	w.Key(mygo.Shift, mygo.KeyDown)
	from, last := bounds(t, w, "Inner"), bounds(t, w, "Outer")
	from.X = min(from.X, last.X)
	from.H = last.Y + last.H - from.Y
	dragCardTo(t, w, "Outer", from, inRow(bounds(t, w, "Target"), 75, .8))
	if !slices.Equal(parent.Children, Blocks{other}) || !slices.Equal(callout.Children, Blocks{target, child, outer}) || len(p.Blocks) != 3 {
		t.Fatalf("cross-parent range moved incorrectly: %v", w.Texts())
	}
}

func TestPageDragExcludesDescendantsAndIneligibleContainers(t *testing.T) {
	child := P("Inside")
	q := New(Quote{}, child)
	q2 := New(Quote{}, P("Other quote"))
	q.Text, q2.Text = Plain("Q"), Plain("Q2")
	tail := P("Tail")
	page := &Page{Blocks: Blocks{q, q2, tail}}
	w := pageDragTester(t, page)
	from := bounds(t, w, "Inside")
	from.X -= 16
	dragCardTo(t, w, "Q", from, inRow(bounds(t, w, "Inside"), 90, .8))
	dragCardTo(t, w, "Q", from, inRow(bounds(t, w, "Other quote"), 60, .8))
	if !slices.Equal(page.Blocks, Blocks{q, q2, tail}) || !slices.Equal(q.Children, Blocks{child}) || len(q2.Children) != 1 {
		t.Fatal("a quote was moved into itself or another quote")
	}
}

func TestPageTenPointReleaseGate(t *testing.T) {
	bmp := mygo.NewBitmap(image.NewRGBA(image.Rect(0, 0, 500, 100)))
	a, b := New(&Picture{Alt: "Near", Bitmap: bmp}), New(&Picture{Alt: "Edge", Bitmap: bmp})
	note := P("Keep this column")
	left, right := New(Column{Ratio: .5}, b), New(Column{Ratio: .5}, a, note)
	grid := New(Grid{}, left, right)
	page := &Page{Blocks: Blocks{grid}}
	w := guardTester(t, mygo.NewTester(func() { page.View() }, 860, 480))
	x, y := center(bounds(t, w, "移动「Near」"))
	for _, distance := range []float32{10, 10.25} {
		w.Press(pt(x, y), 0)
		w.MoveTo(pt(x-distance, y))
		w.Advance(dragRefresh)
		w.Release(pt(x-distance, y))
		if distance == 10 && !slices.Equal(grid.Children, Blocks{left, right}) {
			t.Fatal("the exactly 10pt release committed a valid image-side drop")
		}
		w.Advance(40 * dragRefresh)
	}
	if len(grid.Children) != 3 || !slices.Equal(grid.Children[1].Children, Blocks{a}) || !slices.Equal(right.Children, Blocks{note}) {
		t.Fatal("a 10.25pt release over the same image edge failed to commit")
	}
}

func TestPageDropPicturesBesideEachOther(t *testing.T) {
	bmp := mygo.NewBitmap(image.NewRGBA(image.Rect(0, 0, 140, 100)))
	makePic := func(name string, width float32) *Block {
		return New(&Picture{Alt: name, Source: name + ".png", Caption: name + " caption", Width: width, Bitmap: bmp})
	}
	a, b, c := makePic("A", 116), makePic("B", 122), makePic("C", 94)
	b.Align = s.Center
	b.Content.(*Picture).Crop = [4]float32{.1, .1, .9, .9}
	tail := P("Tail")
	page := &Page{Title: Plain("Images"), Blocks: Blocks{a, b, c, tail}}
	w := guardTester(t, mygo.NewTester(func() { page.View() }, 860, 680))
	photo := func(name string) mygo.Rect { return bounds(t, w, "选择图片「"+name+"」") }
	card := func(name string) mygo.Rect {
		r := photo(name)
		caption := bounds(t, w, name+" caption")
		r.X = caption.X
		r.H = caption.Y + caption.H - r.Y
		return r
	}
	target := photo("B")
	dragCardTo(t, w, "A", card("A"), inRow(target, target.W-2, .5))
	if len(page.Blocks) != 3 || kindForDrag(page.Blocks[0]) != dragGrid {
		t.Fatalf("right image edge did not make a grid: %v", w.Texts())
	}
	grid := page.Blocks[0]
	cols := grid.Children
	if len(cols) != 2 || !slices.Equal(cols[0].Children, Blocks{b}) || !slices.Equal(cols[1].Children, Blocks{a}) {
		t.Fatal("image order or identity changed")
	}
	if photo("A").X <= photo("B").X+photo("B").W {
		t.Fatal("pictures did not render side by side at desktop width")
	}
	setColumnRatio(cols[0], .6)
	setColumnRatio(cols[1], .4)
	w.Frame()
	target = photo("B")
	dragCardTo(t, w, "C", card("C"), inRow(target, 2, .5))
	if len(page.Blocks) != 2 || page.Blocks[0] != grid || len(grid.Children) != 3 || grid.Children[0].Children[0] != c || grid.Children[1] != cols[0] || grid.Children[2] != cols[1] {
		t.Fatalf("left grid edge did not insert the neighboring column: %v", w.Texts())
	}
	for i, want := range []float32{1.0 / 3, .4, .4 * 2.0 / 3} {
		checkDragCoord(t, "column ratio", i, columnRatio(grid.Children[i]), want, .00001)
	}
	if a.Content.(*Picture).Bitmap != bmp || b.Content.(*Picture).Crop[0] != .1 || b.Content.(*Picture).Width != 122 || !w.HasText("A caption") || !w.HasText("C caption") {
		t.Fatal("grouping replaced or resized a picture")
	}
}
