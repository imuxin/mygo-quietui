package document

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
)

// Cell owns its document blocks and its rectangular area. Every covered slot resolves to this cell.
type Cell struct {
	Blocks               Blocks
	Background           s.Color
	Vertical             s.Alignment
	row, col, rows, cols int
	selSig               *mygo.Signal[bool]
}

// Bounds returns the inclusive rectangle occupied by this cell.
func (c *Cell) Bounds() CellRange {
	return CellRange{c.row, c.col, c.row + c.rows - 1, c.col + c.cols - 1}
}

type CellRange struct{ Top, Left, Bottom, Right int }

func (r CellRange) contains(row, col int) bool {
	return row >= r.Top && row <= r.Bottom && col >= r.Left && col <= r.Right
}

type cellPoint struct{ row, col int }

type tableSelMeta struct {
	hasSel, editing    bool
	canMerge, canSplit bool
	fullRows           bool
	rowTop, rowBottom  int
	fullCols           bool
	colLeft, colRight  int
}

// Table owns a rectangular grid. Headers and column widths are independent of cell contents.
type Table struct {
	ReadOnly    ui.ReadOnly
	Comments    *CommentLayer
	Tools       *TableTools
	Caption     string
	captionOpen *mygo.Signal[bool]
	// FitWidth shares unused width between default columns in a standalone
	// block. Page readers do this automatically. A manual resize pins widths.
	FitWidth bool
	// Motion links edge scrolling to the containing editable page.
	Motion      *EditMotion
	fixedWidths bool
	history     tableHistory
	region      *mygo.Signal[CellRange]
	// OnChange reports content and layout edits, never selection changes.
	OnChange func()
	// SelectParent expands a full table selection to the enclosing document.
	SelectParent                   func()
	HeaderRows                     int
	HeaderColumn                   bool
	grid                           [][]*Cell
	widths, heights                []float32
	anchor, cursor                 cellPoint
	selected, editing, focusEditor bool
	rev                            *mygo.Signal[uint64]
	selMetaSig                     *mygo.Signal[tableSelMeta]
	editCellSig                    *mygo.Signal[*Cell]
	cursorCellSig                  *mygo.Signal[*Cell]
	prevSelected                   []*Cell
	focus                          *editFocus
}

func (t *Table) revision() *mygo.Signal[uint64] {
	if t.rev == nil {
		t.rev = mygo.NewSignal[uint64](0)
	}
	return t.rev
}

func (t *Table) computeSelMeta() tableSelMeta {
	m := tableSelMeta{editing: t.editing}
	sel, ok := t.Selection()
	if !ok {
		return m
	}
	m.hasSel = true

	if first := t.At(sel.Top, sel.Left); first != nil {
		m.canMerge = first.Bounds() != sel
		m.canSplit = first.rows*first.cols > 1
	}
	if sel.Left == 0 && sel.Right == t.Columns()-1 {
		m.fullRows = true
		m.rowTop, m.rowBottom = sel.Top, sel.Bottom
	}
	if sel.Top == 0 && sel.Bottom == t.Rows()-1 {
		m.fullCols = true
		m.colLeft, m.colRight = sel.Left, sel.Right
	}
	return m
}

func (t *Table) selMeta() *mygo.Signal[tableSelMeta] {
	if t.selMetaSig == nil {
		t.selMetaSig = mygo.NewSignal(t.computeSelMeta())
	}
	return t.selMetaSig
}

func (t *Table) editCellSignal() *mygo.Signal[*Cell] {
	if t.editCellSig == nil {
		var cur *Cell
		if t.editing {
			cur = t.At(t.cursor.row, t.cursor.col)
		}
		t.editCellSig = mygo.NewSignal(cur)
	}
	return t.editCellSig
}

func (t *Table) cursorCellSignal() *mygo.Signal[*Cell] {
	if t.cursorCellSig == nil {
		var cur *Cell
		if t.selected && !t.editing {
			cur = t.At(t.cursor.row, t.cursor.col)
		}
		t.cursorCellSig = mygo.NewSignal(cur)
	}
	return t.cursorCellSig
}

func (t *Table) cellSelectedSignal(c *Cell) *mygo.Signal[bool] {
	if c.selSig == nil {
		sel, ok := t.Selection()
		c.selSig = mygo.NewSignal(ok && sel.contains(c.row, c.col))
	}
	return c.selSig
}

func (t *Table) focusState() *editFocus {
	if t.focus == nil {
		t.focus = newEditFocus(t.focusEditor)
	}
	return t.focus
}

func (t *Table) notifyChange() {
	if t.OnChange != nil {
		t.OnChange()
	}
}
func (t *Table) bump() {
	t.notifyChange()
	if t.rev != nil {
		t.rev.Set(t.rev.Peek() + 1)
	}
}

func (t *Table) selectionRegion() *mygo.Signal[CellRange] {
	if t.region == nil {
		area, _ := t.Selection()
		t.region = mygo.NewSignal(area)
	}
	return t.region
}

func (t *Table) syncSelection() {
	if !t.editing {
		t.history.typing = nil
	}
	if t.region != nil {
		area, _ := t.Selection()
		t.region.Set(area)
	}
	var next []*Cell
	if sel, ok := t.Selection(); ok {
		for r := sel.Top; r <= sel.Bottom; r++ {
			for col := sel.Left; col <= sel.Right; col++ {
				if c := t.At(r, col); c != nil && c.row == r && c.col == col {
					next = append(next, c)
				}
			}
		}
	}
	var picked map[*Cell]bool
	if len(next) > 32 {
		picked = make(map[*Cell]bool, len(next))
		for _, cell := range next {
			picked[cell] = true
		}
	}
	for _, old := range t.prevSelected {
		if old.selSig != nil && !picked[old] && (picked != nil || !slices.Contains(next, old)) {
			old.selSig.Set(false)
		}
	}
	for _, c := range next {
		if c.selSig != nil {
			c.selSig.Set(true)
		}
	}
	t.prevSelected = next

	if t.editCellSig != nil {
		var cur *Cell
		if t.editing {
			cur = t.At(t.cursor.row, t.cursor.col)
		}
		t.editCellSig.Set(cur)
	}
	if t.cursorCellSig != nil {
		var cur *Cell
		if t.selected && !t.editing {
			cur = t.At(t.cursor.row, t.cursor.col)
		}
		t.cursorCellSig.Set(cur)
	}
	if t.selMetaSig != nil {
		t.selMetaSig.Set(t.computeSelMeta())
	}
}

// NewTable creates a rectangular table, with at least one row and column. At returns its writable cells.
func NewTable(rows, cols int) *Table {
	cols = max(1, cols)
	t := &Table{widths: make([]float32, cols)}
	for i := range t.widths {
		t.widths[i] = 100
	}
	t.buildGrid(max(1, rows), nil)
	return t
}

func (t *Table) Rows() int    { return len(t.grid) }
func (t *Table) Columns() int { return len(t.widths) }

// At returns the visible cell covering a slot, or nil for an out-of-range coordinate.
func (t *Table) At(row, col int) *Cell {
	if row < 0 || col < 0 || row >= len(t.grid) || col >= len(t.widths) {
		return nil
	}
	return t.grid[row][col]
}

func (t *Table) SetColumnWidth(col int, width float32) {
	if col >= 0 && col < len(t.widths) && width > 0 {
		t.fixedWidths = true
		t.widths[col] = max(50, width)
		t.bump()
	}
}

const minRowHeight = 40

// RowHeight returns the requested minimum height in points. Zero means
// automatic sizing. Text and merged cells may require additional space.
func (t *Table) RowHeight(row int) float32 {
	if row < 0 || row >= len(t.heights) {
		return 0
	}
	return t.heights[row]
}

// SetRowHeight changes the whole row. Pass zero to restore automatic sizing.
func (t *Table) SetRowHeight(row int, height float32) {
	if row < 0 || row >= t.Rows() || height < 0 || math.IsNaN(float64(height)) || math.IsInf(float64(height), 0) {
		return
	}
	if height > 0 {
		height = max(minRowHeight, height)
	}
	if t.RowHeight(row) == height {
		return
	}
	t.checkpoint()
	if len(t.heights) == 0 {
		t.heights = make([]float32, t.Rows())
	}
	t.heights[row] = height
	t.bump()
}

func (t *Table) buildGrid(rows int, cells []*Cell) {
	// PasteTSV may grow the grid in one operation.
	if len(t.heights) > 0 && len(t.heights) < rows {
		t.heights = append(t.heights, make([]float32, rows-len(t.heights))...)
	}

	t.grid = make([][]*Cell, rows)
	for r := range t.grid {
		t.grid[r] = make([]*Cell, len(t.widths))
	}
	for _, c := range cells {
		for r := c.row; r < c.row+c.rows; r++ {
			for col := c.col; col < c.col+c.cols; col++ {
				t.grid[r][col] = c
			}
		}
	}
	for r, row := range t.grid {
		for col, c := range row {
			if c == nil {
				row[col] = &Cell{row: r, col: col, rows: 1, cols: 1, Blocks: Blocks{P("")}}
			}
		}
	}
}

func (t *Table) origins() []*Cell {
	var cells []*Cell
	for r, row := range t.grid {
		for col, c := range row {
			if c.row == r && c.col == col {
				cells = append(cells, c)
			}
		}
	}
	return cells
}

func (t *Table) rectangle(a, b cellPoint) CellRange {
	bounds := CellRange{min(a.row, b.row), min(a.col, b.col), max(a.row, b.row), max(a.col, b.col)}
	for {
		grown := bounds
		for r := bounds.Top; r <= bounds.Bottom; r++ {
			for col := bounds.Left; col <= bounds.Right; col++ {
				cell := t.grid[r][col].Bounds()
				grown.Top = min(grown.Top, cell.Top)
				grown.Left = min(grown.Left, cell.Left)
				grown.Bottom = max(grown.Bottom, cell.Bottom)
				grown.Right = max(grown.Right, cell.Right)
			}
		}
		if grown == bounds {
			return bounds
		}
		bounds = grown
	}
}

// Select includes all merged cells intersected by the two corners, in either order.
func (t *Table) Select(top, left, bottom, right int) bool {
	if t.At(top, left) == nil || t.At(bottom, right) == nil {
		return false
	}
	t.anchor, t.cursor = cellPoint{top, left}, cellPoint{bottom, right}
	t.selected, t.editing, t.focusEditor = true, false, false
	t.focus.clear()
	t.syncSelection()
	return true
}

// ClearSelection leaves the table in reading mode.
func (t *Table) ClearSelection() {
	t.selected, t.editing, t.focusEditor = false, false, false
	t.focus.clear()
	t.syncSelection()
}

func (t *Table) editAt(row, col int) {
	cell := t.At(row, col)
	if cell == nil {
		return
	}
	t.anchor, t.cursor = cellPoint{cell.row, cell.col}, cellPoint{cell.row, cell.col}
	t.selected, t.editing, t.focusEditor = false, true, true
	t.focusState().request()
	t.syncSelection()
}

func (t *Table) exitEdit() {
	t.editing, t.focusEditor = false, false
	t.selected = true
	t.focus.clear()
	t.syncSelection()
}

// stepCell moves the text caret to the next or previous cell in reading order.
// Advancing past the last cell inserts a new row, matching Quiet's cell_step.
func (t *Table) stepCell(forward bool) {
	origins := t.origins()
	cur := t.At(t.cursor.row, t.cursor.col)
	idx := slices.Index(origins, cur)
	if idx < 0 {
		return
	}
	if forward {
		if idx+1 < len(origins) {
			next := origins[idx+1]
			t.editAt(next.row, next.col)
			return
		}
		n := t.Rows()
		t.InsertRow(n)
		t.editAt(n, 0)
		return
	}
	if idx > 0 {
		prev := origins[idx-1]
		t.editAt(prev.row, prev.col)
	}
}

func (t *Table) clearSelectionCells() {
	sel, ok := t.Selection()
	if !ok {
		return
	}
	t.checkpoint()
	for _, cell := range t.origins() {
		if sel.contains(cell.row, cell.col) {
			cell.Blocks = Blocks{P("")}
		}
	}
	t.bump()
}

func (t *Table) Selection() (CellRange, bool) {
	if !t.selected {
		return CellRange{}, false
	}
	return t.rectangle(t.anchor, t.cursor), true
}

// Merge transfers every nonempty cell's block sequence in reading order to the top-left cell.
func (t *Table) Merge(top, left, bottom, right int) bool {
	if t.At(top, left) == nil || t.At(bottom, right) == nil {
		return false
	}
	bounds := t.rectangle(cellPoint{top, left}, cellPoint{bottom, right})
	first := t.grid[bounds.Top][bounds.Left]
	if first.Bounds() == bounds {
		return false
	}
	t.checkpoint()
	var blocks Blocks
	for r := bounds.Top; r <= bounds.Bottom; r++ {
		for col := bounds.Left; col <= bounds.Right; col++ {
			cell := t.grid[r][col]
			if cell.row == r && cell.col == col && !emptyCell(cell.Blocks) {
				blocks = append(blocks, cell.Blocks...)
			}
			t.grid[r][col] = first
		}
	}
	if len(blocks) == 0 {
		blocks = Blocks{P("")}
	}
	first.Blocks = blocks
	first.rows, first.cols = bounds.Bottom-bounds.Top+1, bounds.Right-bounds.Left+1
	t.bump()
	t.Select(first.row, first.col, first.row, first.col)
	return true
}

func emptyCell(bs Blocks) bool {
	for _, b := range bs {
		if b == nil {
			continue
		}
		if _, ok := b.Content.(Text); !ok || b.Text.String() != "" || len(b.Children) > 0 {
			return false
		}
	}
	return true
}

// Split restores individual cells. The content of the merge stays at its origin.
func (t *Table) Split(row, col int) bool {
	first := t.At(row, col)
	if first == nil || (first.rows == 1 && first.cols == 1) {
		return false
	}
	t.checkpoint()
	bounds := first.Bounds()
	first.rows, first.cols = 1, 1
	for r := bounds.Top; r <= bounds.Bottom; r++ {
		for c := bounds.Left; c <= bounds.Right; c++ {
			if r != first.row || c != first.col {
				t.grid[r][c] = &Cell{row: r, col: c, rows: 1, cols: 1, Blocks: Blocks{P("")}}
			}
		}
	}
	t.bump()
	t.Select(first.row, first.col, first.row, first.col)
	return true
}

// InsertRow and InsertColumn insert before at, extending any cells spanning that boundary.
func (t *Table) InsertRow(at int) bool    { return t.resize(true, at, 1) }
func (t *Table) InsertColumn(at int) bool { return t.resize(false, at, 1) }
func (t *Table) DeleteRow(at int) bool    { return t.resize(true, at, -1) }
func (t *Table) DeleteColumn(at int) bool { return t.resize(false, at, -1) }

func (t *Table) resize(row bool, at, delta int) bool {
	count := t.Columns()
	if row {
		count = t.Rows()
	}
	if at < 0 || at > count || (delta < 0 && (at == count || count <= 1)) {
		return false
	}
	t.checkpoint()
	rows := t.Rows()
	cells := t.origins()
	if row {
		rows += delta
		if len(t.heights) != 0 {
			if delta > 0 {
				t.heights = slices.Insert(t.heights, at, 0)
			} else {
				t.heights = slices.Delete(t.heights, at, at+1)
			}
		}
	} else if delta > 0 {
		t.widths = slices.Insert(t.widths, at, float32(100))
	} else {
		t.widths = slices.Delete(t.widths, at, at+1)
	}
	keep := cells[:0]
	for _, cell := range cells {
		start, span := &cell.col, &cell.cols
		if row {
			start, span = &cell.row, &cell.rows
		}
		lo, hi := *start, *start+*span
		if delta > 0 {
			if lo >= at {
				lo++
			}
			if hi > at {
				hi++
			}
		} else {
			if lo > at {
				lo--
			}
			if hi > at {
				hi--
			}
		}
		if hi == lo {
			continue
		}
		*start, *span = lo, hi-lo
		keep = append(keep, cell)
	}
	t.HeaderRows = min(t.HeaderRows, rows)
	t.buildGrid(rows, keep)
	if t.selected {
		adjust := func(point cellPoint) cellPoint {
			value := &point.col
			if row {
				value = &point.row
			}
			if *value > at || (delta > 0 && *value == at) {
				*value += delta
			}
			*value = min(*value, count+delta-1)
			return point
		}
		t.anchor, t.cursor = adjust(t.anchor), adjust(t.cursor)
		t.editing = false
	}
	t.bump()
	t.syncSelection()
	return true
}
