package document

import (
	"errors"
	"strconv"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// PasteTSV pastes a rectangular region, extending the grid as needed.
// A single value fills the current selection. Never split a merged region
// or overwrite the same cell twice during a paste.
func (t *Table) PasteTSV(text string) error {
	sel, ok := t.Selection()
	if !ok {
		return errors.New(locale.SelectACellFirst())
	}
	lines, err := ui.ParseGridText(text)
	if err != nil || len(lines) == 0 {
		return err
	}
	rows, cols := len(lines), 1
	for _, line := range lines {
		cols = max(cols, len(line))
	}
	if rows == 1 && cols == 1 {
		t.transform(func(c *Cell) { c.Blocks = Blocks{P(lines[0][0])} })
		return nil
	}
	bottom, right := sel.Top+rows, sel.Left+cols
	if bottom > 32760 || right > 32760 || max(t.Rows(), bottom)*max(right, t.Columns()) > 1_000_000 {
		return errors.New(locale.PastedRangeIsTooLarge())
	}
	for y := sel.Top; y < min(bottom, t.Rows()); y++ {
		for x := sel.Left; x < min(right, t.Columns()); x++ {
			c := t.At(y, x)
			if c.rows > 1 || c.cols > 1 {
				return errors.New(locale.SplitMergedCellsFirst())
			}
		}
	}
	t.checkpoint()
	if bottom > t.Rows() || right > t.Columns() {
		cells := t.origins()
		for len(t.widths) < right {
			t.widths = append(t.widths, 120)
		}
		t.buildGrid(max(t.Rows(), bottom), cells)
	}
	for i, line := range lines {
		for j, text := range line {
			t.At(sel.Top+i, sel.Left+j).Blocks = Blocks{P(text)}
		}
	}
	t.bump()
	t.Select(sel.Top, sel.Left, bottom-1, right-1)
	return nil
}
func (t *Table) transform(apply func(*Cell)) {
	area, ok := t.Selection()
	if !ok {
		return
	}
	t.checkpoint()
	for _, cell := range t.origins() {
		if area.contains(cell.row, cell.col) {
			apply(cell)
		}
	}
	t.bump()
}
func (t *Table) cellMenu(cell *Cell, grid mygo.Element) []ui.MenuItem {
	c := mygo.Current()
	selectCell := func() CellRange {
		r, ok := t.Selection()
		if !ok || !r.contains(cell.row, cell.col) {
			t.Select(cell.row, cell.col, cell.row, cell.col)
			r = cell.Bounds()
		}
		grid.Focus()
		return r
	}
	action := func(g icon.Name, label string, fn func(CellRange)) ui.MenuItem {
		return ui.MenuItem{Icon: g, Label: label, Destructive: g == "bin", OnSelect: func() { fn(selectCell()) }}
	}
	wrap := func(items []ui.MenuItem) []ui.MenuItem {
		for i, item := range items {
			if item.OnSelect != nil {
				items[i].OnSelect = func() { selectCell(); item.OnSelect() }
			}
		}
		return items
	}
	var colors []ui.MenuItem
	for i, hex := range cellFills {
		colors = append(colors, action("palette", locale.Text(colorNames[i]), func(CellRange) { t.fillCells(hex) }))
	}
	align := wrap(t.alignmentMenu())
	items := []ui.MenuItem{
		action("copy", locale.Copy(), func(CellRange) { c.WriteClipboard(t.selectionTSV()) }),
		action("scissors", locale.Cut(), func(CellRange) { c.WriteClipboard(t.selectionTSV()); t.clearSelectionCells() }),
		action("clipboard", locale.Paste(), func(CellRange) {
			if err := t.PasteTSV(c.Clipboard().Text()); err != nil {
				c.Toast(err.Error())
			}
		}),
		{Kind: ui.MenuSeparator},
		action("row-add", locale.InsertRowAbove(), func(r CellRange) { t.InsertRow(r.Top) }),
		action("row-add", locale.InsertRowBelow(), func(r CellRange) { t.InsertRow(r.Bottom + 1) }),
		action("column-add", locale.InsertColumnLeft(), func(r CellRange) { t.InsertColumn(r.Left) }),
		action("column-add", locale.InsertColumnRight(), func(r CellRange) { t.InsertColumn(r.Right + 1) }),
		{Kind: ui.MenuSeparator},
		{Label: locale.CellFill(), Icon: "palette", Children: colors}, {Label: locale.Alignment(), Icon: "align-left", Children: align},
	}
	if cell.rows > 1 || cell.cols > 1 {
		items = append(items, action("split-cells", locale.SplitCells(), func(r CellRange) { t.Split(r.Top, r.Left) }))
	} else if r, ok := t.Selection(); ok && r.contains(cell.row, cell.col) && (r.Left != r.Right || r.Top != r.Bottom) {
		items = append(items, action("merge-cells", locale.MergeCells(), func(r CellRange) { t.Merge(r.Top, r.Left, r.Bottom, r.Right) }))
	}
	return append(items, ui.MenuItem{Kind: ui.MenuSeparator}, action("eraser", locale.ClearContents(), func(CellRange) { t.clearSelectionCells() }), action("bin", locale.DeleteRow(), func(r CellRange) { t.deleteRange(r, false) }), action("bin", locale.DeleteColumn(), func(r CellRange) { t.deleteRange(r, true) }))
}

// Drag the selection corner along the dominant axis. Repeat the source,
// or continue an arithmetic sequence if two numeric cells establish one.
func (t *Table) fillGrip(v blockView, ctl *tableSelection) {
	var source, target CellRange
	var held bool
	knob := mygo.Box().Label(locale.DragToFill()).Style(s.Position(s.Absolute), s.Right(-4), s.Bottom(-4), s.Width(8), s.Height(8), s.Radius(2), s.ZIndex(5), s.Cursor(s.CursorCrosshair), s.Background(func() s.Color { return theme.Color(v.theme().Colors.Link) }), s.BorderWidth(1), s.BorderColor(s.Palette.Background))
	knob.OnPointer(func(ev mygo.PointerEvent) {
		switch ev.Kind {
		case mygo.PointerPress:
			source, held = t.Selection()
			target = source
		case mygo.PointerMove:
			if !held {
				return
			}
			p, ok := ctl.slotAt(ev.Window, true)
			if !ok {
				return
			}
			target = source
			if max(p.row-source.Bottom, source.Top-p.row) >= max(p.col-source.Right, source.Left-p.col) {
				target.Top = min(source.Top, p.row)
				target.Bottom = max(source.Bottom, p.row)
			} else {
				target.Left = min(source.Left, p.col)
				target.Right = max(source.Right, p.col)
			}
			ctl.setPreview(cellPreview{active: true, bounds: target})
		case mygo.PointerCancel, mygo.PointerRelease:
			if !held {
				return
			}
			held = false
			ctl.setPreview(cellPreview{})
			if ev.Kind == mygo.PointerRelease && source != target {
				t.fill(source, target, ev.Mods&mygo.Alt == 0)
			}
		}
	})
}
func (t *Table) fill(from, to CellRange, series bool) {
	height, width := from.Bottom-from.Top+1, from.Right-from.Left+1
	for r := to.Top; r <= to.Bottom; r++ {
		for col := to.Left; col <= to.Right; col++ {
			c := t.At(r, col)
			if c == nil || c.rows != 1 || c.cols != 1 {
				return
			}
		}
	}
	t.checkpoint()
	for r := to.Top; r <= to.Bottom; r++ {
		for col := to.Left; col <= to.Right; col++ {
			if from.contains(r, col) {
				continue
			}
			src := t.At(from.Top+((r-from.Top)%height+height)%height, from.Left+((col-from.Left)%width+width)%width)
			dest := t.At(r, col)
			dest.Blocks = copyCellBlocks(src.Blocks)
			dest.Vertical = src.Vertical
			dest.Background = src.Background
			if !series {
				continue
			}
			first, second, offset := t.At(from.Top, col), t.At(from.Top+1, col), r-from.Top
			if r >= from.Top && r <= from.Bottom {
				if width < 2 {
					continue
				}
				first, second, offset = t.At(r, from.Left), t.At(r, from.Left+1), col-from.Left
			} else if height < 2 {
				continue
			}
			if len(first.Blocks) != 1 || len(second.Blocks) != 1 {
				continue
			}
			a, e1 := strconv.ParseFloat(first.Blocks[0].Text.String(), 64)
			b, e2 := strconv.ParseFloat(second.Blocks[0].Text.String(), 64)
			if e1 == nil && e2 == nil {
				dest.Blocks = Blocks{P(strconv.FormatFloat(a+(b-a)*float64(offset), 'f', -1, 64))}
			}
		}
	}
	t.bump()
	t.Select(to.Top, to.Left, to.Bottom, to.Right)
}
