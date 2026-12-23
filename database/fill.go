package database

import (
	"fmt"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Keep the displayed row order fixed for the duration of a drag: writing
// a sort key must not move the remaining targets under the pointer.
type fillDrag struct {
	rows        []Record
	fields      []*Field
	top, bottom int
	startY      float32
	offsets     []float32
}

func (g *gridView) beginFill(table *mygo.TableElement[sheetRow, string], cell mygo.Element) *fillDrag {
	selected, fields := g.selectedRecordsAndFields(table)
	if len(selected) == 0 || len(fields) == 0 {
		return nil
	}
	displayed, _ := g.currentRows()
	geo := g.geometry.Peek()
	drag := &fillDrag{fields: fields, top: -1, bottom: -1}
	for i, item := range displayed {
		if item.record.ID == "" {
			continue
		}
		if item.record.ID == selected[0].ID {
			drag.top = len(drag.rows)
		}
		if item.record.ID == selected[len(selected)-1].ID {
			drag.bottom = len(drag.rows)
		}
		drag.rows = append(drag.rows, item.record)
		drag.offsets = append(drag.offsets, geo.top(i))
	}
	if drag.top < 0 || drag.bottom-drag.top+1 != len(selected) {
		return nil
	}
	drag.startY = cell.Bounds().Y - drag.offsets[drag.bottom]
	return drag
}
func (d *fillDrag) end(y float32) int {
	return max(0, sort.Search(len(d.offsets), func(i int) bool { return d.startY+d.offsets[i] > y })-1)
}
func (d *fillDrag) value(f *Field, i int, series bool) any {
	size := d.bottom - d.top + 1
	id := f.key()
	value := d.rows[d.top+((i-d.top)%size+size)%size].Values[id]
	if !series || size < 2 {
		return value
	}
	first, last := d.rows[d.top].Values[id], d.rows[d.top+1].Values[id]
	switch f.Kind {
	case Number, Currency:
		a, oka := number(first)
		b, okb := number(last)
		if oka && okb {
			return a + (b-a)*float64(i-d.top)
		}
	case Date:
		a, e1 := time.Parse(time.DateOnly, rawText(first))
		b, e2 := time.Parse(time.DateOnly, rawText(last))
		if e1 == nil && e2 == nil {
			return a.AddDate(0, 0, (i-d.top)*int(b.Sub(a).Hours()/24)).Format(time.DateOnly)
		}
	}
	return value
}
func (g *gridView) commitFill(d *fillDrag, end int, series bool) {
	op := sheetChange{}
	var keys []string
	now := time.Now().Format(time.DateTime)
	for i := min(end, d.top); i <= max(end, d.bottom); i++ {
		r := d.rows[i]
		keys = append(keys, "row:"+r.ID)
		if i >= d.top && i <= d.bottom {
			continue
		}
		for _, f := range d.fields {
			if f.readOnly() {
				continue
			}
			key := f.key()
			op.cells = append(op.cells, cellChange{r.ID, key, r.Values[key], d.value(f, i, series)})
		}
		for _, system := range g.t.Fields {
			if system.Kind == ModifiedTime {
				key := system.key()
				op.cells = append(op.cells, cellChange{r.ID, key, r.Values[key], now})
			}
		}
	}
	g.t.commitChange(op)
	g.s.selection.Replace(keys...)
	g.s.cursor.Set("row:" + d.rows[end].ID)
	g.focusGrid()
}

// The grip is a child of just the bottom-right selected cell. Pointer
// movements update only the preview, never the record data.
func (g *gridView) fillHandle(table *mygo.TableElement[sheetRow, string], item sheetRow, col int, key string, cell mygo.Element, menu *mygo.Signal[bool]) {
	mygo.Show(func() bool {
		if !table.CellSelected(item.key, col) || g.s.cells.Get().All || g.s.edit.Get() != nil || menu.Get() {
			return false
		}
		columns := table.SelectedColumns()
		if len(columns) == 0 || columns[len(columns)-1] != key {
			return false
		}
		rows := g.rowsSig.Get()
		i, ok := rows.indexByKey[item.key]
		if !ok {
			return false
		}
		return i+1 >= len(rows.items) || !g.s.selection.Has(rows.items[i+1].key)
	}, func() {
		var drag *fillDrag
		count := mygo.NewSignal(0)
		grip := mygo.Box().Label(locale.DragToFillRecords()).Style(s.Position(s.Absolute), s.Right(0), s.Bottom(0), s.Width(8), s.Height(8), s.Radius(2), s.Cursor(s.CursorCrosshair), s.ZIndex(5), s.BorderWidth(1), s.BorderColor(s.Palette.Background), s.Background(func() s.Color { return theme.TableAccent(g.theme()) }))
		grip.OnPointer(func(ev mygo.PointerEvent) {
			switch ev.Kind {
			case mygo.PointerPress:
				if ev.Button == 0 {
					drag = g.beginFill(table, cell)
				}
			case mygo.PointerMove:
				if drag != nil {
					end := drag.end(ev.Window.Y)
					count.Set(max(0, drag.top-end, end-drag.bottom))
				}
			case mygo.PointerCancel, mygo.PointerRelease:
				if drag == nil {
					return
				}
				done := drag
				drag = nil
				count.Set(0)
				if ev.Kind == mygo.PointerRelease {
					end := done.end(ev.Window.Y)
					if end < done.top || end > done.bottom {
						g.commitFill(done, end, ev.Mods&mygo.Alt == 0)
					}
				}
			}
		})
		mygo.Show(func() bool { return count.Get() > 0 }, func() {
			mygo.AttachTo(grip, mygo.Placement{Side: mygo.SideRight, Offset: 8}, func(panel mygo.Element) {
				panel.Style(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Radius(6), s.Padding(4, 8)).IgnoreInput(true)
				mygo.Text(func() string { return locale.RowFill(count.Get()) }).Style(s.FontSize(12))
			})
		})
	})
}

func (g *gridView) selectionSummary() string {
	if g.s.selection.Len() == 0 || g.s.table == nil {
		return ""
	}
	g.t.dataVersion()
	g.s.cells.Get()
	g.s.cursor.Get()
	fields := g.s.table.SelectedColumns()
	if len(fields) == 0 {
		return ""
	}
	var selected []*Field
	for _, key := range fields {
		if f := g.t.field(key); f != nil && f.numeric() {
			selected = append(selected, f)
		}
	}
	if len(selected) == 0 {
		return ""
	}
	total := float64(0)
	count := 0
	for _, row := range g.rowsMemo.Get().rows {
		if row.record.ID == "" || !g.s.selection.Has(row.key()) {
			continue
		}
		for _, field := range selected {
			if n, ok := number(row.record.Values[field.key()]); ok {
				total += n
				count++
			}
		}
	}
	if count < 2 {
		return ""
	}
	return locale.Summary(fmt.Sprintf("%g", total), fmt.Sprintf("%.6g", total/float64(count)), count)
}
