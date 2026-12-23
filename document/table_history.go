package document

import "slices"

// Editing a cell leaves the native text input in charge of IME and typing
// undo. Once the caret leaves it, the edit is one entry in the grid history.
// Imported tables build before mounting, so importing a span or a width
// cannot create a user undo step.
type tableHistory struct {
	past, future []gridEdit
	grouped      bool
	typing       *Cell
}
type gridEdit struct {
	caption         string
	fixedWidths     bool
	rows            int
	widths, heights []float32
	headers         int
	headerCol       bool
	cells           []Cell
	anchor, cursor  cellPoint
	selected        bool
}

func (t *Table) captureGrid() gridEdit {
	state := gridEdit{caption: t.Caption, fixedWidths: t.fixedWidths, rows: t.Rows(), widths: slices.Clone(t.widths), heights: slices.Clone(t.heights), headers: t.HeaderRows, headerCol: t.HeaderColumn, anchor: t.anchor, cursor: t.cursor, selected: t.selected}
	// Keep the rich objects (including host callbacks). The block tree is
	// copied, while immutable text and image backing storage are shared.
	for _, cell := range t.origins() {
		c := *cell
		c.selSig = nil
		c.Blocks = copyCellBlocks(cell.Blocks)
		state.cells = append(state.cells, c)
	}
	return state
}
func copyCellBlocks(bs Blocks) Blocks {
	out := make(Blocks, 0, len(bs))
	for _, b := range bs {
		if b == nil {
			continue
		}
		next := *b
		next.rev = nil
		next.Text = slices.Clone(b.Text)
		next.Children = copyCellBlocks(b.Children)
		switch v := b.Content.(type) {
		case *Todo:
			todo := *v
			next.Content = &todo
		case *Code:
			code := *v
			code.history = nil
			next.Content = &code
		}
		out = append(out, &next)
	}
	return out
}
func (t *Table) checkpoint() { t.checkpointSelection(t.selected) }
func (t *Table) checkpointSelection(selected bool) {
	if t.rev == nil || t.history.grouped {
		return
	}
	h := &t.history
	h.future = nil
	h.typing = nil
	state := t.captureGrid()
	state.selected = selected
	h.past = append(h.past, state)
	// Bound retained cell count as well as action count for very wide tables.
	total := 0
	for i := len(h.past) - 1; i >= 0; i-- {
		total += len(h.past[i].cells)
		if i < len(h.past)-1 && (total > 65536 || len(h.past)-i > 60) {
			h.past = slices.Delete(h.past, 0, i+1)
			break
		}
	}
}
func (t *Table) beforeTyping() {
	cell := t.At(t.cursor.row, t.cursor.col)
	if cell == nil || t.history.typing == cell {
		return
	}
	t.checkpoint()
	t.history.typing = cell
}
func (t *Table) deleteRange(area CellRange, column bool) {
	t.checkpoint()
	t.history.grouped = true
	defer func() { t.history.grouped = false }()
	if column {
		for i := area.Right; i >= area.Left && t.Columns() > 1; i-- {
			t.DeleteColumn(i)
		}
	} else {
		for i := area.Bottom; i >= area.Top && t.Rows() > 1; i-- {
			t.DeleteRow(i)
		}
	}
}

// Undo restores the previous grid structure, contents and selected range.
func (t *Table) Undo() bool { return t.restoreGrid(false) }

// Redo reapplies an undone grid edit.
func (t *Table) Redo() bool { return t.restoreGrid(true) }
func (t *Table) restoreGrid(redo bool) bool {
	h := &t.history
	src, dst := &h.past, &h.future
	if redo {
		src, dst = dst, src
	}
	if len(*src) == 0 {
		return false
	}
	prior := t.captureGrid()
	i := len(*src) - 1
	state := (*src)[i]
	*src = slices.Delete(*src, i, i+1)
	*dst = append(*dst, prior)
	cells := make([]*Cell, len(state.cells))
	for i := range state.cells {
		cells[i] = &state.cells[i]
	}
	t.Caption = state.caption
	t.fixedWidths = state.fixedWidths
	t.widths, t.heights = state.widths, state.heights
	t.HeaderRows = state.headers
	t.HeaderColumn = state.headerCol
	t.buildGrid(state.rows, cells)
	t.anchor, t.cursor, t.selected = state.anchor, state.cursor, state.selected
	t.editing, t.focusEditor = false, false
	h.typing = nil
	t.focus.clear()
	t.syncSelection()
	t.bump()
	return true
}
