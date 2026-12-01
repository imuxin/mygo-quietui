package database

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

const gutterID = "\x00gutter"
const addFieldID = "\x00add-field"

type rowDrag struct {
	table *Table
	id    string
}

func (g *gridView) sheet() {
	c, s := g.c, g.s
	host := mygo.Column(c).Fill()
	tokens := mygo.Local(host, g.style, func() token.Theme { t := *g.style; t.Geo.Spacing = t.Geo.TableHeader / 8; return t }) // Table's header is eight native spacing units.
	host.Children(func() {
		theme.Scoped(c, tokens).Fill().Children(func() {
			cols := []mygo.TableColumn{{ID: gutterID, Width: 56, Fixed: true, Frozen: true, RowHeader: true}}
			for i, f := range g.fields {
				w := float32(180)
				if i == 0 {
					w = 240
				}
				cols = append(cols, mygo.TableColumn{ID: f.key(), Title: f.label(), Width: w, MinWidth: 60, Sortable: true, Frozen: i < g.v.Frozen})
			}
			cols = append(cols, mygo.TableColumn{ID: addFieldID, Width: 145, Fixed: true, RowHeader: true})
			ls := &s.grid
			ls.Selected = &s.cursor
			ls.Selection = &s.selection
			ls.CellSelect = true
			ls.KeepOffset = true
			ls.VirtualColumns = true
			ls.SortBy = &g.v.Sorts
			ls.Columns = mygo.TableLayout{Order: g.v.Order, Widths: g.v.Widths}
			ls.RowHeight = g.v.RowHeight
			if ls.RowHeight <= 0 {
				ls.RowHeight = g.style.Geo.TableRow
			}
			ls.CellsStyle = mygo.CellsStyle{Cell: theme.Color(g.style.Colors.Muted), CellText: theme.Color(g.style.Colors.Foreground), Row: theme.Color(g.style.Colors.Background)}
			ls.Header = func(i int) bool { return i >= len(g.rows) || g.rows[i].record.ID == "" }
			ls.Key = func(i int) any {
				if i >= len(g.rows) {
					return "add:"
				}
				return g.rows[i].key()
			}
			ls.Label = func(i int) string {
				if i >= len(g.rows) {
					return "添加一条记录"
				}
				r := g.rows[i]
				if r.record.ID == "" {
					return r.group
				}
				return g.t.title(&r.record)
			}
			ls.HeaderCell = g.headerCell
			ls.HeaderMenu = func(m *mygo.Menu, col int) {
				if col > 0 && col <= len(g.fields) {
					g.fieldMenu(m, g.fields[col-1], col)
				}
			}
			ls.CellMenu = func(m *mygo.Menu, row, col int) {
				if row < len(g.rows) && col > 0 && col <= len(g.fields) {
					r := g.rows[row].record
					f := g.fields[col-1]
					if r.ID != "" {
						g.cellMenu(m, r, f)
					}
				}
			}
			table := mygo.Table(c.Key(g.t), ls, cols, len(g.rows)+1, g.drawCell).Fill().Role(mygo.RoleGrid).Label(g.title() + "表格").FocusRing(false)
			table.OnUnmount(func() {
				// Typing into the grid can start an edit between frames. Until the
				// input is built and takes focus, the grid owns its removal.
				if ed := s.edit; ed != nil && ed.focus && ed.draft != nil {
					g.leaveText(ed, true)
				}
			})
			g.v.Widths = ls.Columns.Widths
			g.v.Order = ls.Columns.Order
			if s.focusGrid {
				table.Focus()
				s.focusGrid = false
			}
			if table.Submitted() && s.edit == nil {
				if r, f := g.current(); r != nil && f != nil {
					g.startEdit(r, f, false)
				}
			}
			table.HandleInput(g.gridInput)
		})
	})
}
func (g *gridView) headerCell(head mygo.Element, col int) {
	bg := theme.Color(g.style.Colors.Background).Mix(theme.Color(g.style.Colors.Foreground), .03)
	line := theme.Color(g.style.Colors.Border)
	head.PaddingX(g.style.Geo.CellPadding).Gap(6).Background(bg).BorderColor(line).BorderWidth(0, 1, 1, 0)
	switch {
	case col == 0:
		head.Label("选择所有记录")
		icon.Glyph(g.c, "ft-check", 14, theme.Color(g.style.Colors.MutedForeground)).AccessHidden(true)
	case col > len(g.fields):
		b := g.toolButton("新增字段", "plus", "", false)
		if b.Clicked() {
			g.newField()
		}
	default:
		f := g.fields[col-1]
		mygo.Text(g.c, f.Kind.label()).FontSize(g.style.Geo.Caption).TextColor(theme.Color(g.style.Colors.MutedForeground)).SingleLine().Shrink(1)
		mygo.Box(g.c).Grow(1)
		btn := g.toolButton(f.label()+"列菜单", "chevron-down", "", false).Size(18, 20).MarginEnd(3)
		if !head.Hovered() && !head.FocusWithin() {
			btn.Opacity(0)
		}
		btn.PopoverMenuButton(func(m *mygo.Menu) { g.fieldMenu(m, f, col) }, g.menuOptions())
	}
}
func (g *gridView) fieldMenu(m *mygo.Menu, f *Field, col int) {
	id := f.key()
	if m.Item("修改字段/列").Chosen() {
		g.s.fieldForm = &fieldForm{open: true, id: id, name: f.Name, kind: f.Kind}
	}
	m.Separator()
	if m.Item("按此字段筛选").Chosen() {
		g.v.Filters = append(g.v.Filters, Filter{Field: id, Op: Contains})
		g.s.tool = "筛选"
		g.s.toolOpen = true
	}
	if m.Item("按 A 到 Z 排序").Chosen() {
		g.v.Sorts = []mygo.SortOrder{{Column: id}}
	}
	if m.Item("按 Z 到 A 排序").Chosen() {
		g.v.Sorts = []mygo.SortOrder{{Column: id, Descending: true}}
	}
	if m.Item("按此字段分组").Chosen() {
		g.v.Group = id
		g.s.folded = map[string]bool{}
	}
	m.Separator()
	name := "冻结至此字段/列"
	if col == g.v.Frozen {
		name = "取消冻结"
	}
	if m.Item(name).Chosen() {
		if col == g.v.Frozen {
			g.v.Frozen = 0
		} else {
			g.v.Frozen = col
		}
	}
	if m.Item("隐藏字段/列").Disabled(col == 1).Chosen() {
		g.v.showField(id, false)
	}
}
func (g *gridView) cellMenu(m *mygo.Menu, r Record, f *Field) {
	if m.Item("查看详情").Chosen() {
		g.s.detail = r.ID
		g.s.edit = nil
	}
	if m.Item("编辑单元格").Disabled(f.readOnly()).Chosen() {
		g.startEdit(&r, f, false)
	}
	if m.Item("复制单元格").Chosen() {
		g.c.WriteClipboard(f.display(g.t.value(&r, f, nil)))
	}
	if m.Item("清空单元格").Disabled(f.readOnly()).Chosen() {
		_ = g.t.SetCell(r.ID, f.key(), nil)
	}
}
func (g *gridView) drawCell(row, col int) {
	if row >= len(g.rows) {
		if col == 0 {
			b := g.toolButton("添加一条记录", "plus", "", false)
			if b.Clicked() {
				g.addRecord()
			}
			if g.count == 0 {
				msg := "暂无记录"
				if len(g.t.Records) > 0 {
					msg = "没有符合筛选条件的记录"
				}
				mygo.Text(g.c, msg).FontSize(g.style.Geo.Caption).TextColor(theme.Color(g.style.Colors.MutedForeground))
			}
			g.dropRow(b, "")
		}
		return
	}
	item := g.rows[row]
	r := &item.record
	if r.ID == "" {
		label := item.group
		if label == "" {
			label = "（空）"
		}
		glyph := icon.Name("chevron-down")
		if g.s.folded[item.group] {
			glyph = "chevron-right"
		}
		if g.toolButton("展开或折叠 "+label, glyph, fmt.Sprintf("%s   %d", label, item.count), g.s.folded[item.group]).Clicked() {
			g.s.folded[item.group] = !g.s.folded[item.group]
		}
		return
	}
	if col > len(g.fields) {
		return
	}
	box := mygo.Row(g.c).Absolute().Left(0).Right(0).Top(0).Bottom(0).MinWidth(0).AlignItems(mygo.Center).Clip().BorderColor(theme.Color(g.style.Colors.Border)).BorderWidth(0, 1, 1, 0)
	if col == 0 {
		box.Children(func() { g.gutter(box, row, item) })
		g.dropRow(box, r.ID)
		return
	}
	f := g.fields[col-1]
	key := f.key()
	box.PaddingX(g.style.Geo.CellPadding).Gap(4)
	if selected := g.s.grid.CellSelected(row, col); !selected {
		if tint := g.t.field(g.v.ColorField); tint != nil {
			opts := names(r.Values[tint.key()])
			if len(opts) > 0 {
				bg, _ := g.chipColors(tint, opts[0])
				box.Background(bg.Alpha(.55))
			}
		}
	} else if row == g.s.cursor && key == g.s.grid.Cells.Cursor && !g.s.grid.Cells.All {
		box.Border(2, theme.Color(g.style.Colors.Link))
	}
	box.Children(func() {
		ed := g.s.edit
		if ed != nil && !ed.inDetail && ed.record == r.ID && ed.field == key {
			g.editCell(box, r, f, ed)
			return
		}
		g.valueView(r, f, true)
	})
	g.dropRow(box, r.ID)
}
func (g *gridView) gutter(box mygo.Element, row int, item viewRow) {
	c := g.c
	id := item.record.ID
	title := g.t.title(&item.record)
	hover := box.Hovered() || box.FocusWithin()
	manual := len(g.v.Sorts) == 0 && g.v.Group == ""
	grip := icon.Glyph(c, "grip-vertical", 14, theme.Color(g.style.Colors.MutedForeground)).Label("拖动记录 " + title)
	if manual {
		grip.Drag(rowDrag{g.t, id})
	}
	if !hover || !manual {
		grip.Opacity(0)
	}
	boxName := "选择记录 " + title
	on := g.s.selection.Has(item.key()) && g.s.grid.Cells.All
	cb := mygo.CheckboxBase(c, &on).Size(23, 22).Center().Label(boxName)
	cb.Children(func() {
		if hover || on {
			g.checkMark(on)
		} else {
			mygo.Text(c, strconv.Itoa(item.number)).SingleLine().FontSize(g.style.Geo.Caption).TextColor(theme.Color(g.style.Colors.MutedForeground))
		}
	})
	if cb.Changed() {
		if !g.s.grid.Cells.All {
			g.s.selection.Clear()
		}
		g.s.grid.Cells.All = true
		if on {
			g.s.selection.Add(item.key())
			g.s.grid.Choose(row)
		} else {
			g.s.selection.Remove(item.key())
		}
	}
	b := g.toolButton("查看记录 "+title, "maximize", "", false).Size(16, 20)
	if !hover && !b.FocusVisible() {
		b.Opacity(0)
	}
	if b.Clicked() {
		g.s.detail = id
		g.s.edit = nil
	}
}
func (g *gridView) dropRow(e mygo.Element, before string) {
	if len(g.v.Sorts) > 0 || g.v.Group != "" {
		return
	}
	if payload, ok := mygo.DragOver[rowDrag](e); ok && payload.table == g.t && payload.id != before {
		e.BorderColor(theme.Color(g.style.Colors.Link)).BorderWidth(2, 0, 0, 0)
	}
	if payload, ok := mygo.Drop[rowDrag](e); ok && payload.table == g.t {
		g.t.MoveBefore(payload.id, before)
	}
}
func (g *gridView) current() (*Record, *Field) {
	i := g.s.cursor
	if i < 0 || i >= len(g.rows) || g.rows[i].record.ID == "" {
		return nil, nil
	}
	return &g.rows[i].record, g.t.field(g.s.grid.Cells.Cursor)
}
func (g *gridView) choose(row int, field string) {
	if row < 0 || row >= len(g.rows) {
		return
	}
	s := g.s
	s.grid.Choose(row)
	s.grid.Cells = mygo.ColumnRange{Cursor: field, Anchor: field}
	s.selection.Clear()
	s.selection.Add(g.rows[row].key())
	s.grid.ScrollIntoView(row)
}
func (g *gridView) step(delta int) bool {
	_, f := g.current()
	if f == nil {
		return false
	}
	i := slices.Index(g.fields, f) + delta
	row := g.s.cursor
	if i < 0 {
		i = len(g.fields) - 1
		row--
	} else if i >= len(g.fields) {
		i = 0
		row++
	}
	for row >= 0 && row < len(g.rows) && g.rows[row].record.ID == "" {
		row += delta
	}
	if row < 0 || row >= len(g.rows) {
		return false
	}
	g.choose(row, g.fields[i].key())
	return true
}
func (g *gridView) gridInput(e mygo.InputEvent) bool {
	r, f := g.current()
	if r == nil || f == nil || g.s.edit != nil {
		return false
	}
	if e.Kind == mygo.InputText && e.Text != "" && strings.TrimSpace(e.Text) != "" {
		if !f.readOnly() {
			g.startEdit(r, f, false)
			if ed := g.s.edit; ed != nil {
				if ed.draft != nil {
					ed.draft.Set(e.Text)
				} else {
					ed.text = e.Text
				}
				ed.typed = true
			}
			return true
		}
	}
	if e.Kind != mygo.InputKeyDown {
		return false
	}
	switch e.Key {
	case mygo.KeyEnter, mygo.KeyF2:
		g.startEdit(r, f, false)
		return true
	case mygo.KeySpace:
		if f.Kind == Checkbox {
			_ = g.t.SetCell(r.ID, f.key(), !checked(r.Values[f.key()]))
		} else {
			g.s.detail = r.ID
		}
		return true
	case mygo.KeyTab:
		if e.Mods&mygo.Shift != 0 {
			return g.step(-1)
		}
		return g.step(1)
	case mygo.KeyDelete, mygo.KeyBackspace:
		for _, row := range g.rows {
			if !g.s.selection.Has(row.key()) {
				continue
			}
			for _, id := range g.s.grid.SelectedColumns() {
				if f := g.t.field(id); f != nil && !f.readOnly() {
					_ = g.t.SetCell(row.record.ID, id, nil)
				}
			}
		}
		return true
	case mygo.KeyEscape:
		g.s.selection.Clear()
		g.s.grid.Choose(-1)
		g.s.detail = ""
		return true
	}
	return false
}
