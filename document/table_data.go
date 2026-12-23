package document

import (
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
)

// TableData contains the editable data of a table, without transient selection,
// signals, drag state or focus. Merged cells appear only at their origin.
type TableData struct {
	Caption          string `json:",omitempty"`
	FixedWidths      bool   `json:",omitempty"`
	Rows, HeaderRows int
	HeaderColumn     bool
	Widths           []float32
	Heights          []float32 `json:",omitempty"`
	Cells            []CellData
}
type CellData struct {
	Bounds     CellRange
	Background string
	Vertical   s.Alignment
	Lines      []CellLine
}
type CellLine struct {
	Kind, Language, Caption, Emoji  string     `json:",omitempty"`
	Level, Start                    int        `json:",omitempty"`
	AutoNumber, Done, Wrap          bool       `json:",omitempty"`
	Runs                            []CellRun  `json:",omitempty"`
	Children                        []CellLine `json:",omitempty"`
	Text                            string
	Align                           s.Alignment
	Bold, Italic, Strike, Underline bool
}

func (t *Table) Data() TableData {
	out := TableData{Caption: t.Caption, FixedWidths: t.fixedWidths, Rows: t.Rows(), HeaderRows: t.HeaderRows, HeaderColumn: t.HeaderColumn, Widths: slices.Clone(t.widths)}
	if slices.ContainsFunc(t.heights, func(h float32) bool { return h > 0 }) {
		out.Heights = slices.Clone(t.heights)
	}
	for _, c := range t.origins() {
		data := CellData{Bounds: c.Bounds(), Vertical: c.Vertical}
		data.Background = storedColor(c.Background)
		for _, b := range c.Blocks {
			if b != nil {
				data.Lines = append(data.Lines, savedLine(b))
			}
		}
		out.Cells = append(out.Cells, data)
	}
	return out
}
func TableFromData(data TableData) (*Table, error) {
	cols := len(data.Widths)
	if cols == 0 || data.Rows < 1 || data.Rows > 32760 || cols > 32760 || data.Rows*cols > 1_000_000 {
		return nil, fmt.Errorf("invalid table size %d × %d", data.Rows, cols)
	}
	t := NewTable(data.Rows, cols)
	t.Caption = data.Caption
	t.HeaderRows = min(t.Rows(), max(0, data.HeaderRows))
	t.HeaderColumn = data.HeaderColumn
	for i, w := range data.Widths {
		t.SetColumnWidth(i, w)
	}
	for i, h := range data.Heights {
		t.SetRowHeight(i, h)
	}
	t.fixedWidths = data.FixedWidths
	seen := make([]bool, data.Rows*cols)
	for _, cell := range data.Cells {
		r := cell.Bounds
		if r.Top < 0 || r.Left < 0 || r.Bottom < r.Top || r.Right < r.Left || r.Bottom >= data.Rows || r.Right >= cols {
			return nil, fmt.Errorf("invalid table cell %+v", r)
		}
		c := t.At(r.Top, r.Left)
		c.rows, c.cols = r.Bottom-r.Top+1, r.Right-r.Left+1
		for y := r.Top; y <= r.Bottom; y++ {
			for x := r.Left; x <= r.Right; x++ {
				if seen[y*cols+x] {
					return nil, fmt.Errorf("overlapping cell at %d,%d", y, x)
				}
				seen[y*cols+x] = true
				t.grid[y][x] = c
			}
		}
		c.Vertical = cell.Vertical
		c.Background, _ = s.ParseHex(cell.Background)
		if len(cell.Lines) > 0 {
			c.Blocks = nil
		}
		for _, line := range cell.Lines {
			b := line.block()
			c.Blocks = append(c.Blocks, b)
		}
	}
	return t, nil
}
