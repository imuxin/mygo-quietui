package database

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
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

// sheetRow is a comparable row identity for mygo.Table so value mutations
// update cells in place without tearing down mounted rows or active editors.
type sheetRow struct {
	key      string
	recordID string
	group    string
	addRow   bool
}

type computedRows struct {
	items      []sheetRow
	rows       []viewRow
	byKey      map[string]viewRow
	indexByKey map[string]int
	count      int
}

func (g *gridView) sheet() {
	host := mygo.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.MinHeight(0), mygostyle.MinWidth(0))
	host.Children(func() {
		mygo.DynamicOn(g.theme, func(th *token.Theme) {
			tokens := *th
			tokens.Geo.Spacing = tokens.Geo.TableHeader / 8 // Table's header is eight native spacing units.
			theme.Scoped(&tokens).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.MinHeight(0), mygostyle.MinWidth(0)).Children(func() {
				g.sheetTable()
			})
		})
	})
}

func (g *gridView) colSchemaKey() string {
	g.t.dataVersion()
	g.t.viewVersion()
	idx := g.activeIndex(true)
	v := &g.t.Views[idx]
	fields := v.ordered(g.t, true)
	var b strings.Builder
	b.WriteString(strconv.Itoa(idx))
	b.WriteByte('|')
	b.WriteString(strconv.Itoa(v.Frozen))
	for _, f := range fields {
		b.WriteByte('|')
		b.WriteString(f.key())
		b.WriteByte(':')
		b.WriteString(f.label())
		b.WriteByte(':')
		b.WriteString(string(f.Kind))
	}
	return b.String()
}

func (g *gridView) sheetTable() {
	s := g.s
	rowsMemo := mygo.NewMemoFunc(func() computedRows {
		g.t.dataVersion()
		g.t.viewVersion()
		v := g.viewTracked()
		s.foldedRev.Get()
		search := s.search.Get()
		rows, count := g.t.rows(v, s.folded, search)
		items := make([]sheetRow, len(rows)+1)
		byKey := make(map[string]viewRow, len(rows))
		indexByKey := make(map[string]int, len(rows))
		for i, row := range rows {
			k := row.key()
			items[i] = sheetRow{key: k, recordID: row.record.ID, group: row.group}
			byKey[k] = row
			indexByKey[k] = i
		}
		items[len(rows)] = sheetRow{key: "add:", addRow: true}
		return computedRows{items: items, rows: rows, byKey: byKey, indexByKey: indexByKey, count: count}
	}, func(_, _ computedRows) bool { return false })

	mygo.DynamicOn(g.colSchemaKey, func(string) {
		v := g.view()
		fields := v.ordered(g.t, true)
		cols := make([]mygo.TableColumn, 0, len(fields)+2)
		cols = append(cols, mygo.TableColumn{ID: gutterID, Width: 56, Fixed: true, Frozen: true, RowHeader: true})
		for i, f := range fields {
			w := float32(180)
			if i == 0 {
				w = 240
			}
			cols = append(cols, mygo.TableColumn{
				ID: f.key(), Title: f.label(), Width: w, MinWidth: 60, Sortable: true, Frozen: i < v.Frozen,
			})
		}
		cols = append(cols, mygo.TableColumn{ID: addFieldID, Width: 145, Fixed: true, RowHeader: true})

		var table *mygo.TableElement[sheetRow, string]
		table = mygo.Table(
			func() []sheetRow { return rowsMemo.Get().items },
			func(item sheetRow) string { return item.key },
			cols,
			func(item sheetRow, col int) {
				g.drawCell(table, rowsMemo, fields, item, col)
			},
		).
			Select(s.cursor).
			SelectMany(s.selection).
			CellSelect(s.cells).
			SortBy(s.sorts).
			Columns(s.layout).
			VirtualColumns().
			Header(func(item sheetRow) bool { return item.addRow || item.recordID == "" }).
			RowLabel(func(item sheetRow) string {
				if item.addRow {
					return "添加一条记录"
				}
				if item.recordID == "" {
					return item.group
				}
				return g.t.title(g.t.record(item.recordID))
			}).
			HeaderCell(func(head mygo.Element, col int) {
				g.headerCell(head, col, fields)
			}).
			HeaderMenu(func(m *mygo.Menu, col int) {
				if col > 0 && col <= len(fields) {
					g.fieldMenu(m, fields[col-1], col)
				}
			}).
			CellMenu(func(m *mygo.Menu, item sheetRow, col int) {
				if !item.addRow && item.recordID != "" && col > 0 && col <= len(fields) {
					if r := g.t.record(item.recordID); r != nil {
						g.cellMenu(table, m, *r, fields[col-1])
					}
				}
			}).
			Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))

		th0 := mygo.Untrack(g.theme)
		table.CellsStyle(mygo.CellsStyle{
			Cell:     theme.Color(th0.Colors.Background),
			CellText: theme.Color(th0.Colors.Foreground),
			Row:      theme.Color(th0.Colors.Background),
		})
		table.Role(mygo.RoleGrid).Label(g.title() + "表格").FocusRing(false)

		s.table = table
		mygo.OnCleanup(func() {
			if s.table == table {
				s.table = nil
			}
			// Typing into the grid or replacing tables can unmount while an edit is open.
			if ed := s.edit.Peek(); ed != nil && ed.draft != nil {
				g.leaveText(ed, true)
			}
		})

		mygo.Effect(func() {
			g.t.viewVersion()
			curH := g.viewTracked().RowHeight
			if curH <= 0 {
				curH = g.theme().Geo.TableRow
			}
			table.RowHeight(curH)
		})

		mygo.WatchFunc(s.layout.Get, func(lay, _ mygo.TableLayout) {
			cur := g.view()
			if !slices.Equal(cur.Order, lay.Order) || !maps.Equal(cur.Widths, lay.Widths) {
				cur.Order = slices.Clone(lay.Order)
				cur.Widths = maps.Clone(lay.Widths)
				g.t.viewChanged()
			}
		}, mygo.TableLayout.Equal)

		mygo.WatchFunc(s.sorts.Get, func(orders, _ []mygo.SortOrder) {
			cur := g.view()
			if !slices.Equal(cur.Sorts, orders) {
				cur.Sorts = slices.Clone(orders)
				g.t.viewChanged()
			}
		}, slices.Equal[[]mygo.SortOrder])

		s.watchRecordSelection(rowsMemo)

		if s.focusGridNext {
			table.Rows.Focus()
			s.focusGridNext = false
		}

		// Capture pre-press single-cell state before pointer-down updates
		// selection so first click selects and second click enters edit.
		// Also capture direct typing into a selected cell while the grid is focused.
		table.Rows.ObserveInput(func(ev mygo.InputEvent) {
			switch ev.Kind {
			case mygo.InputPointerDown:
				if ev.Button == 0 {
					focused := table.Rows.FocusWithin()
					s.prevSingle = s.edit.Peek() == nil && focused && !s.cells.Peek().All &&
						s.selection.PeekLen() == 1 && len(table.SelectedColumns()) == 1 &&
						s.cursor.Peek() != "" && ev.Mods == 0
					s.prevRowKey, s.prevCol = s.cursor.Peek(), s.cells.Peek().Cursor
				}
			case mygo.InputText:
				if s.edit.Peek() != nil || !table.Rows.Focused() {
					return
				}
				g.gridTextInput(table, ev.Text)
			case mygo.InputCommand:
				if ev.Text == "selectAll" && table.Rows.Focused() {
					s.selectAllRecords(rowsMemo)
				}
			}
		})

		table.Rows.OnKey(func(k mygo.KeyEvent) bool {
			if s.edit.Peek() != nil || (!table.Rows.Focused() && g.c.FocusTakesText()) {
				// Work around upstream mygo List/Table key handlers processing keys
				// bubbling from a focused child text input: attach before CellSelect's
				// handler on table.Rows so navigation/selection keys are absorbed while
				// window shortcuts continue to bubble.
				return tableNavKey(k)
			}
			return g.gridKey(table, rowsMemo, k, table.Rows.Focused())
		})
	})
}

func tableNavKey(k mygo.KeyEvent) bool {
	if k.Key == mygo.KeyA && k.Mods == mygo.Cmd {
		return true
	}
	if k.Mods&^(mygo.Shift|mygo.Ctrl) != 0 {
		return false
	}
	switch k.Key {
	case mygo.KeyUp, mygo.KeyDown, mygo.KeyLeft, mygo.KeyRight,
		mygo.KeyHome, mygo.KeyEnd, mygo.KeyPageUp, mygo.KeyPageDown,
		mygo.KeyEnter, mygo.KeySpace, mygo.KeyF2:
		return true
	}
	return k.Mods&^mygo.Shift == 0 && k.Key != mygo.KeyEscape && k.Key != mygo.KeyTab
}

// watchRecordSelection works around upstream mygo choice.extend / choice.all
// including Header rows by stripping non-record keys before paint.
func (s *blockState) watchRecordSelection(rowsMemo *mygo.Memo[computedRows]) {
	mygo.WatchFunc(func() []string {
		rows := rowsMemo.Get()
		var bad []string
		for _, it := range rows.items {
			if (it.addRow || it.recordID == "") && s.selection.Has(it.key) {
				bad = append(bad, it.key)
			}
		}
		return bad
	}, func(bad, _ []string) {
		for _, k := range bad {
			s.selection.Set(k, false)
		}
	}, slices.Equal[[]string])
}

func (s *blockState) selectAllRecords(rowsMemo *mygo.Memo[computedRows]) {
	if s.edit.Peek() != nil {
		return
	}
	rows := rowsMemo.Peek()
	keys := make([]string, 0, len(rows.items))
	for _, it := range rows.items {
		if !it.addRow && it.recordID != "" {
			keys = append(keys, it.key)
		}
	}
	s.selection.Replace(keys...)
	if len(keys) > 0 && !s.selection.PeekHas(s.cursor.Peek()) {
		s.cursor.Set(keys[0])
	}
	c := s.cells.Peek()
	c.All = true
	s.cells.Set(c)
}

func (s *blockState) collapseMultiRowOnPress(rowKey string) {
	if s.edit.Peek() == nil && s.selection.PeekLen() > 1 && s.selection.PeekHas(rowKey) {
		s.selection.Replace(rowKey)
		s.cursor.Set(rowKey)
	}
}

func (g *gridView) selectionFill(th *token.Theme, focused bool) mygostyle.Color {
	bg := theme.Color(th.Colors.Background)
	if focused {
		return theme.Color(th.Colors.Selection).Over(bg)
	}
	return theme.Color(th.Colors.Muted)
}

func (g *gridView) selectedRecordsAndFields(table *mygo.TableElement[sheetRow, string]) ([]*Record, []*Field) {
	if table == nil {
		return nil, nil
	}
	rows, _ := g.currentRows()
	var recs []*Record
	for _, row := range rows {
		if row.record.ID == "" || !g.s.selection.PeekHas(row.key()) {
			continue
		}
		if rec := g.t.record(row.record.ID); rec != nil {
			recs = append(recs, rec)
		}
	}
	var fields []*Field
	for _, id := range table.SelectedColumns() {
		if f := g.t.field(id); f != nil {
			fields = append(fields, f)
		}
	}
	return recs, fields
}

func (g *gridView) selectionTSV(table *mygo.TableElement[sheetRow, string]) string {
	recs, fields := g.selectedRecordsAndFields(table)
	if len(recs) == 0 || len(fields) == 0 {
		return ""
	}
	lines := make([]string, len(recs))
	for i, rec := range recs {
		cols := make([]string, len(fields))
		for j, f := range fields {
			cols[j] = f.display(g.t.value(rec, f, nil))
		}
		lines[i] = strings.Join(cols, "\t")
	}
	return strings.Join(lines, "\n")
}

func (g *gridView) clearSelectedCells(table *mygo.TableElement[sheetRow, string]) {
	recs, fields := g.selectedRecordsAndFields(table)
	for _, rec := range recs {
		for _, f := range fields {
			if !f.readOnly() {
				_ = g.t.SetCell(rec.ID, f.key(), nil)
			}
		}
	}
}

func (g *gridView) headerCell(head mygo.Element, col int, fields []*Field) {
	head.Style(
		mygostyle.Gap(6),
		mygostyle.BorderWidth(0, 1, 1, 0),
		mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			bg := theme.Color(th.Colors.Background).Mix(theme.Color(th.Colors.Foreground), .03)
			line := theme.Color(th.Colors.Border)
			return mygostyle.Of(
				mygostyle.PaddingX(th.Geo.CellPadding),
				mygostyle.Background(bg),
				mygostyle.BorderColor(line),
			)
		}),
	)
	switch {
	case col == 0:
		head.Label("选择所有记录")
		icon.Glyph("ft-check", 14, mygostyle.Transparent).Style(
			mygostyle.TextColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.MutedForeground) }),
		).AccessHidden(true)
	case col > len(fields):
		mygo.Row().Style(
			mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Top(0), mygostyle.Bottom(0),
			mygostyle.Align(mygostyle.Center),
			mygostyle.PaddingX(func() float32 { return g.theme().Geo.CellPadding }),
		).OnPointer(func(mygo.PointerEvent) {}).Children(func() {
			b := g.toolButton("新增字段", "plus", "", false)
			b.OnClick(func() {
				g.newField()
			})
		})
	default:
		f := fields[col-1]
		mygo.Text(f.Kind.label()).Style(
			mygostyle.SingleLine(true), mygostyle.Shrink(1),
			mygostyle.Dynamic(func() mygostyle.Attr {
				th := g.theme()
				return mygostyle.Of(mygostyle.FontSize(th.Geo.Caption), mygostyle.TextColor(theme.Color(th.Colors.MutedForeground)))
			}),
		)
		mygo.Box().Style(mygostyle.Grow(1))
		hovered := mygo.NewSignal(false)
		head.OnHover(func(on bool) { hovered.Set(on) })
		btn := g.toolButton(f.label()+"列菜单", "chevron-down", "", false).Style(
			mygostyle.Width(18), mygostyle.Height(20), mygostyle.MarginEnd(3),
			mygostyle.Opacity(func() float32 {
				if hovered.Get() || head.FocusWithin() {
					return 1
				}
				return 0
			}),
		)
		btn.PopoverMenuButton(func(m *mygo.Menu) {
			g.styleMenu(m)
			g.fieldMenu(m, f, col)
		})
	}
}

func (g *gridView) fieldMenu(m *mygo.Menu, f *Field, col int) {
	id := f.key()
	v := g.view()
	m.Item("修改字段/列").OnClick(func() {
		g.openFieldForm(id, f.Name, f.Kind)
	})
	m.Separator()
	m.Item("按此字段筛选").OnClick(func() {
		v.Filters = append(v.Filters, Filter{Field: id, Op: Contains})
		g.s.filterStruct.Set(g.s.filterStruct.Peek() + 1)
		g.t.viewChanged()
		g.s.openTool("筛选")
	})
	m.Item("按 A 到 Z 排序").OnClick(func() {
		v.Sorts = []mygo.SortOrder{{Column: id}}
		g.s.sorts.Set(slices.Clone(v.Sorts))
		g.s.sortStruct.Set(g.s.sortStruct.Peek() + 1)
		g.t.viewChanged()
	})
	m.Item("按 Z 到 A 排序").OnClick(func() {
		v.Sorts = []mygo.SortOrder{{Column: id, Descending: true}}
		g.s.sorts.Set(slices.Clone(v.Sorts))
		g.s.sortStruct.Set(g.s.sortStruct.Peek() + 1)
		g.t.viewChanged()
	})
	m.Item("按此字段分组").OnClick(func() {
		v.Group = id
		g.s.folded = map[string]bool{}
		g.s.foldedRev.Set(g.s.foldedRev.Peek() + 1)
		g.t.viewChanged()
	})
	m.Separator()
	name := "冻结至此字段/列"
	if col == v.Frozen {
		name = "取消冻结"
	}
	m.Item(name).OnClick(func() {
		if col == v.Frozen {
			v.Frozen = 0
		} else {
			v.Frozen = col
		}
		g.t.viewChanged()
	})
	m.Item("隐藏字段/列").Disabled(col == 1).OnClick(func() {
		v.showField(id, false)
		g.t.viewChanged()
	})
}

func (g *gridView) cellMenu(table *mygo.TableElement[sheetRow, string], m *mygo.Menu, r Record, f *Field) {
	recs, fields := g.selectedRecordsAndFields(table)
	inRec := slices.ContainsFunc(recs, func(rec *Record) bool { return rec.ID == r.ID })
	inCol := slices.ContainsFunc(fields, func(fld *Field) bool { return fld.key() == f.key() })
	multi := inRec && inCol && len(recs)*len(fields) > 1
	hasWritable := !f.readOnly()
	if multi {
		hasWritable = slices.ContainsFunc(fields, func(fld *Field) bool { return !fld.readOnly() })
	}

	m.Item("查看详情").OnClick(func() {
		g.s.detail.Set(r.ID)
		g.s.edit.Set(nil)
	})
	m.Item("编辑单元格").Disabled(f.readOnly()).OnClick(func() {
		if cur := g.t.record(r.ID); cur != nil {
			g.startEdit(cur, f, false)
		}
	})
	m.Item("复制单元格").OnClick(func() {
		if multi {
			g.c.WriteClipboard(g.selectionTSV(table))
			return
		}
		if cur := g.t.record(r.ID); cur != nil {
			g.c.WriteClipboard(f.display(g.t.value(cur, f, nil)))
		}
	})
	m.Item("清空单元格").Disabled(!hasWritable).OnClick(func() {
		if multi {
			g.clearSelectedCells(table)
			return
		}
		_ = g.t.SetCell(r.ID, f.key(), nil)
	})
}

func (g *gridView) drawCell(table *mygo.TableElement[sheetRow, string], rowsMemo *mygo.Memo[computedRows], fields []*Field, item sheetRow, col int) {
	if item.addRow {
		if col == 0 {
			b := g.toolButton("添加一条记录", "plus", "", false)
			b.OnClick(func() {
				g.addRecord()
			})
			mygo.Show(func() bool { return rowsMemo.Get().count == 0 }, func() {
				mygo.Text(func() string {
					g.t.dataVersion()
					if len(g.t.Records) > 0 {
						return "没有符合筛选条件的记录"
					}
					return "暂无记录"
				}).Style(mygostyle.Dynamic(func() mygostyle.Attr {
					th := g.theme()
					return mygostyle.Of(mygostyle.FontSize(th.Geo.Caption), mygostyle.TextColor(theme.Color(th.Colors.MutedForeground)))
				}))
			})
			g.dropRow(b, "")
		}
		return
	}
	if item.recordID == "" {
		label := item.group
		if label == "" {
			label = "（空）"
		}
		mygo.Dynamic(func() {
			g.s.foldedRev.Get()
			vr := rowsMemo.Get().byKey[item.key]
			folded := g.s.folded[item.group]
			glyph := icon.Name("chevron-down")
			if folded {
				glyph = "chevron-right"
			}
			g.toolButton("展开或折叠 "+label, glyph, fmt.Sprintf("%s   %d", label, vr.count), folded).OnClick(func() {
				g.s.folded[item.group] = !g.s.folded[item.group]
				g.s.foldedRev.Set(g.s.foldedRev.Peek() + 1)
			})
		})
		return
	}
	if col > len(fields) {
		mygo.Box().Style(
			mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Top(0), mygostyle.Bottom(0),
			mygostyle.Background(func() mygostyle.Color { return theme.Color(g.theme().Colors.Background) }),
		).OnPointer(func(mygo.PointerEvent) {})
		return
	}
	dragOver := mygo.NewSignal(false)
	box := mygo.Row().Style(
		mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Top(0), mygostyle.Bottom(0),
		mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Overflow(mygostyle.Clip),
	)
	if col == 0 {
		box.Style(mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			bg := theme.Color(th.Colors.Background)
			if g.s.cells.Get().All && g.s.selection.Has(item.key) {
				bg = g.selectionFill(th, table.Rows.FocusWithin())
			}
			if dragOver.Get() {
				return mygostyle.Of(mygostyle.Background(bg), mygostyle.BorderColor(theme.Color(th.Colors.Link)), mygostyle.BorderWidth(2, 0, 0, 0))
			}
			return mygostyle.Of(mygostyle.Background(bg), mygostyle.BorderColor(theme.Color(th.Colors.Border)), mygostyle.BorderWidth(0, 1, 1, 0))
		}))
		box.Children(func() { g.gutter(table, rowsMemo, box, item) })
		g.dropRowSignal(box, item.recordID, dragOver)
		return
	}

	f := fields[col-1]
	key := f.key()
	recordID := item.recordID

	isEditing := func() *cellEdit {
		ed := g.s.edit.Get()
		if ed != nil && !ed.inDetail && ed.record == recordID && ed.field == key {
			return ed
		}
		return nil
	}

	box.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		th := g.theme()
		ed := isEditing()
		editing := ed != nil
		selected := table.CellSelected(item.key, col)
		cells := g.s.cells.Get()
		focused := table.Rows.FocusWithin()
		singleCursor := selected && item.key == g.s.cursor.Get() && key == cells.Cursor &&
			!cells.All && g.s.selection.Len() == 1 && len(table.SelectedColumns()) == 1
		framed := editing || (singleCursor && focused)
		pad := th.Geo.CellPadding

		bg := theme.Color(th.Colors.Background)
		if selected && !editing && !singleCursor {
			bg = g.selectionFill(th, focused)
		} else if !selected || (singleCursor && !editing) {
			g.t.dataVersion()
			g.t.viewVersion()
			if tint := g.t.field(g.viewTracked().ColorField); tint != nil {
				if r := g.t.record(recordID); r != nil {
					opts := names(r.Values[tint.key()])
					if len(opts) > 0 {
						chipBG, _ := g.chipColors(tint, opts[0])
						bg = chipBG.Alpha(.55).Over(bg)
					}
				}
			}
		}

		var attrs []mygostyle.Attr
		if framed {
			// Keep text at the exact same x as resting cells while framed by the 2pt ring.
			ring := theme.Color(th.Colors.Link)
			if editing && ed.err.Get() != "" {
				ring = theme.Color(th.Colors.Destructive)
			}
			attrs = append(attrs,
				mygostyle.Padding(0, max(0, pad-1), 0, max(0, pad-2)), mygostyle.Gap(4),
				mygostyle.Background(bg),
				mygostyle.BorderWidth(2), mygostyle.BorderColor(ring),
			)
		} else {
			attrs = append(attrs,
				mygostyle.PaddingX(pad), mygostyle.Gap(4),
				mygostyle.Background(bg),
				mygostyle.BorderWidth(0, 1, 1, 0), mygostyle.BorderColor(theme.Color(th.Colors.Border)),
			)
		}
		if dragOver.Get() {
			attrs = append(attrs, mygostyle.BorderColor(theme.Color(th.Colors.Link)), mygostyle.BorderWidth(2, 0, 0, 0))
		}
		return mygostyle.Of(attrs...)
	}))

	type selEdges struct {
		top, right, bottom, left bool
		ring                     mygostyle.Color
	}
	var edges selEdges
	mygo.Effect(func() {
		th := g.theme()
		editing := isEditing() != nil
		selected := table.CellSelected(item.key, col)
		if !selected || editing {
			if edges != (selEdges{}) {
				edges = selEdges{}
				box.Repaint()
			}
			return
		}
		cells := g.s.cells.Get()
		selCols := table.SelectedColumns()
		singleCursor := item.key == g.s.cursor.Get() && key == cells.Cursor &&
			!cells.All && g.s.selection.Len() == 1 && len(selCols) == 1
		if singleCursor {
			if edges != (selEdges{}) {
				edges = selEdges{}
				box.Repaint()
			}
			return
		}
		cr := rowsMemo.Get()
		idx, ok := cr.indexByKey[item.key]
		rowSel := func(i int) bool {
			if i < 0 || i >= len(cr.items) {
				return false
			}
			it := cr.items[i]
			if it.addRow || it.recordID == "" {
				return false
			}
			return g.s.selection.Has(it.key)
		}
		ring := theme.Color(th.Colors.Ring)
		if table.Rows.FocusWithin() {
			ring = theme.Color(th.Colors.Link)
		}
		next := selEdges{
			top:    !ok || !rowSel(idx-1),
			bottom: !ok || !rowSel(idx+1),
			left:   len(selCols) > 0 && key == selCols[0],
			right:  len(selCols) > 0 && key == selCols[len(selCols)-1],
			ring:   ring,
		}
		if next != edges {
			edges = next
			box.Repaint()
		}
	})
	box.DrawOver(func(p *mygo.Painter, r mygo.Rect) {
		if !edges.top && !edges.right && !edges.bottom && !edges.left {
			return
		}
		const w float32 = 2
		if edges.top {
			p.Fill(mygo.Rect{X: r.X, Y: r.Y, W: r.W, H: w}, edges.ring, 0)
		}
		if edges.bottom {
			p.Fill(mygo.Rect{X: r.X, Y: r.Y + r.H - w, W: r.W, H: w}, edges.ring, 0)
		}
		if edges.left {
			p.Fill(mygo.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, edges.ring, 0)
		}
		if edges.right {
			p.Fill(mygo.Rect{X: r.X + r.W - w, Y: r.Y, W: w, H: r.H}, edges.ring, 0)
		}
	})

	// Observe pointer input on the cell in capture phase (before mountRow.onPointer,
	// after table.Rows.ObserveInput recorded prevSingle) without making box clickable:
	// 1) Collapse multi-row selection on press inside a selected block so upstream
	//    mygo List does not defer row collapse to release (l.held) while CellSelect
	//    collapses columns immediately on press.
	// 2) Detect double click or second click on the already-active single cell.
	var pressX, pressY float32
	var editOnUp bool
	box.ObserveInput(func(ev mygo.InputEvent) {
		if ev.Kind == mygo.InputPointerDown && ev.Button == 0 && ev.Mods == 0 && ev.Clicks < 2 {
			g.s.collapseMultiRowOnPress(item.key)
		}
		if f.Kind == Checkbox || f.Kind == Rating || f.readOnly() {
			return
		}
		switch ev.Kind {
		case mygo.InputPointerDown:
			editOnUp = false
			if ev.Button != 0 || g.s.edit.Peek() != nil {
				return
			}
			wasActive := g.s.prevSingle && g.s.prevRowKey == item.key && g.s.prevCol == key
			if ev.Clicks >= 2 || (ev.Clicks == 1 && wasActive && ev.Mods == 0) {
				pressX, pressY = ev.X, ev.Y
				editOnUp = true
			}
		case mygo.InputPointerUp:
			if !editOnUp || ev.Button != 0 {
				return
			}
			editOnUp = false
			if ev.Canceled || g.s.edit.Peek() != nil {
				return
			}
			dx, dy := ev.X-pressX, ev.Y-pressY
			if dx < -4 || dx > 4 || dy < -4 || dy > 4 {
				return
			}
			if g.s.cursor.Peek() == item.key && g.s.cells.Peek().Cursor == key && !g.s.cells.Peek().All {
				if r := g.t.record(recordID); r != nil {
					g.startEdit(r, f, false)
				}
			}
		}
	})

	box.Children(func() {
		mygo.DynamicOn(isEditing, func(ed *cellEdit) {
			if ed != nil {
				g.editCell(box, recordID, f, ed)
				return
			}
			mygo.Dynamic(func() {
				g.t.dataVersion()
				if r := g.t.record(recordID); r != nil {
					g.valueView(r, f, true)
				}
			})
		})
	})
	g.dropRowSignal(box, recordID, dragOver)
}

func (g *gridView) gutter(table *mygo.TableElement[sheetRow, string], rowsMemo *mygo.Memo[computedRows], box mygo.Element, item sheetRow) {
	id := item.recordID
	hovered := mygo.NewSignal(false)
	box.OnHover(func(on bool) { hovered.Set(on) })

	isHover := func() bool { return hovered.Get() || box.FocusWithin() }
	isManual := func() bool {
		g.t.viewVersion()
		v := g.viewTracked()
		return len(v.Sorts) == 0 && v.Group == ""
	}
	titleFn := func() string {
		g.t.dataVersion()
		return g.t.title(g.t.record(id))
	}

	grip := icon.Glyph("grip-vertical", 14, mygostyle.Transparent).
		Label(func() string { return "拖动记录 " + titleFn() }).
		Style(
			mygostyle.TextColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.MutedForeground) }),
			mygostyle.Opacity(func() float32 {
				if isHover() && isManual() {
					return 1
				}
				return 0
			}),
		).
		DragFrom(func() any {
			v := g.view()
			if len(v.Sorts) > 0 || v.Group != "" {
				return nil
			}
			return rowDrag{g.t, id}
		})
	_ = grip

	isChecked := func() bool {
		return g.s.selection.Has(item.key) && g.s.cells.Get().All
	}
	cbSig := mygo.NewSignal(g.s.selection.PeekHas(item.key) && g.s.cells.Peek().All).OwnedWrite()
	mygo.Watch(isChecked, func(on, _ bool) {
		if cbSig.Peek() != on {
			cbSig.Set(on)
		}
	})

	cb := mygo.CheckboxBase(cbSig).Style(
		mygostyle.Width(23), mygostyle.Height(22),
		mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
	).Label(func() string { return "选择记录 " + titleFn() })
	cb.Children(func() {
		mygo.Dynamic(func() {
			on := isChecked()
			if isHover() || on {
				g.checkMark(on)
				return
			}
			vr := rowsMemo.Get().byKey[item.key]
			mygo.Text(strconv.Itoa(vr.number)).Style(
				mygostyle.SingleLine(true),
				mygostyle.Dynamic(func() mygostyle.Attr {
					th := g.theme()
					return mygostyle.Of(mygostyle.FontSize(th.Geo.Caption), mygostyle.TextColor(theme.Color(th.Colors.MutedForeground)))
				}),
			)
		})
	})
	cb.OnChange(func() {
		on := cbSig.Peek()
		c := g.s.cells.Peek()
		if !c.All {
			g.s.selection.Clear()
		}
		c.All = true
		g.s.cells.Set(c)
		if on {
			g.s.selection.Add(item.key)
			g.s.cursor.Set(item.key)
		} else {
			g.s.selection.Delete(item.key)
		}
	})

	var detailBtn mygo.Element
	detailBtn = g.toolButton("查看记录 "+g.t.title(g.t.record(id)), "maximize", "", false).
		Label(func() string { return "查看记录 " + titleFn() }).
		Tooltip(func() string { return "查看记录 " + titleFn() }).
		Style(
			mygostyle.Width(16), mygostyle.Height(20),
			mygostyle.Opacity(func() float32 {
				if isHover() || detailBtn.FocusVisible() {
					return 1
				}
				return 0
			}),
		)
	detailBtn.OnClick(func() {
		g.s.detail.Set(id)
		g.s.edit.Set(nil)
	})
	_ = table
}

func (g *gridView) dropRow(e mygo.Element, before string) {
	dragOver := mygo.NewSignal(false)
	e.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		if dragOver.Get() {
			return mygostyle.Of(mygostyle.BorderColor(theme.Color(g.theme().Colors.Link)), mygostyle.BorderWidth(2, 0, 0, 0))
		}
		return mygostyle.Attr{}
	}))
	g.dropRowSignal(e, before, dragOver)
}

func (g *gridView) dropRowSignal(e mygo.Element, before string, dragOver *mygo.Signal[bool]) {
	e.OnDragOver(func(payload rowDrag, over bool) {
		v := g.view()
		ok := over && len(v.Sorts) == 0 && v.Group == "" && payload.table == g.t && payload.id != before
		dragOver.Set(ok)
	})
	e.OnDrop(func(payload rowDrag, _ mygo.Point) {
		dragOver.Set(false)
		v := g.view()
		if len(v.Sorts) == 0 && v.Group == "" && payload.table == g.t {
			g.t.MoveBefore(payload.id, before)
		}
	})
}

func (g *gridView) currentRowIndex() (int, []viewRow) {
	rows, _ := g.currentRows()
	curKey := g.s.cursor.Peek()
	if curKey == "" {
		return -1, rows
	}
	idx := slices.IndexFunc(rows, func(row viewRow) bool { return row.key() == curKey })
	return idx, rows
}

func (g *gridView) current() (*Record, *Field) {
	i, rows := g.currentRowIndex()
	if i < 0 || i >= len(rows) || rows[i].record.ID == "" {
		return nil, nil
	}
	return g.t.record(rows[i].record.ID), g.t.field(g.s.cells.Peek().Cursor)
}

func (g *gridView) choose(row int, field string) {
	rows, _ := g.currentRows()
	if row < 0 || row >= len(rows) {
		return
	}
	k := rows[row].key()
	g.s.cursor.Set(k)
	g.s.selection.Replace(k)
	g.s.cells.Set(mygo.ColumnRange{Cursor: field, Anchor: field})
	if tb := g.s.table; tb != nil {
		tb.Rows.ScrollTo(row, 0)
	}
}

func (g *gridView) step(delta int) bool {
	i, rows := g.currentRowIndex()
	if i < 0 || i >= len(rows) || rows[i].record.ID == "" {
		return false
	}
	f := g.t.field(g.s.cells.Peek().Cursor)
	if f == nil {
		return false
	}
	fields := g.visibleFields()
	colIdx := slices.Index(fields, f) + delta
	row := i
	if colIdx < 0 {
		colIdx = len(fields) - 1
		row--
	} else if colIdx >= len(fields) {
		colIdx = 0
		row++
	}
	for row >= 0 && row < len(rows) && rows[row].record.ID == "" {
		row += delta
	}
	if row < 0 || row >= len(rows) || colIdx < 0 || colIdx >= len(fields) {
		return false
	}
	g.choose(row, fields[colIdx].key())
	return true
}

func (g *gridView) stepRow(delta int) bool {
	i, rows := g.currentRowIndex()
	if i < 0 || i >= len(rows) || rows[i].record.ID == "" {
		return false
	}
	f := g.t.field(g.s.cells.Peek().Cursor)
	if f == nil {
		return false
	}
	row := i + delta
	for row >= 0 && row < len(rows) && rows[row].record.ID == "" {
		row += delta
	}
	if row < 0 || row >= len(rows) {
		return false
	}
	g.choose(row, f.key())
	return true
}

func (g *gridView) gridTextInput(table *mygo.TableElement[sheetRow, string], text string) {
	if text == "" || strings.TrimSpace(text) == "" {
		return
	}
	r, f := g.current()
	if r == nil || f == nil {
		return
	}
	if f.Kind == Rating {
		if n, err := strconv.ParseFloat(strings.TrimSpace(text), 64); err == nil {
			_ = g.t.SetCell(r.ID, f.key(), n)
		}
		return
	}
	if f.readOnly() || f.Kind == Note || f.Kind == Checkbox {
		return
	}
	g.startEditMode(r, f, false, true)
	if ed := g.s.edit.Peek(); ed != nil {
		if ed.draft != nil {
			// When the cell is visible, the reactive flush after ObserveInput
			// mounts and focuses the editor before engine.textEvent runs, so
			// textEvent inserts text once. Only seed the buffer on the next
			// frame when the row was offscreen and has not mounted yet.
			g.c.Post(func() {
				if g.s.edit.Peek() == ed && ed.focus {
					ed.draft.Set(text)
					if idx, _ := g.currentRowIndex(); idx >= 0 && table != nil {
						table.Rows.ScrollTo(idx, 0)
					}
				}
			})
		} else if f.Kind == Date {
			ed.text.Set(text)
		} else {
			ed.search.Set(text)
		}
	}
}

func (g *gridView) gridKey(table *mygo.TableElement[sheetRow, string], rowsMemo *mygo.Memo[computedRows], k mygo.KeyEvent, rowsFocused bool) bool {
	hasSel := g.s.selection.PeekLen() > 0 || g.s.cursor.Peek() != ""
	switch k.Key {
	case mygo.KeyA:
		if k.Mods == mygo.Cmd && rowsFocused {
			g.s.selectAllRecords(rowsMemo)
			return true
		}
		return false
	case mygo.KeyEscape:
		if hasSel || g.s.detail.Peek() != "" {
			g.s.selection.Clear()
			g.s.cursor.Set("")
			g.s.cells.Set(mygo.ColumnRange{})
			g.s.detail.Set("")
			return true
		}
		return false
	case mygo.KeyC:
		if k.Mods == mygo.Cmd && hasSel {
			if text := g.selectionTSV(table); text != "" {
				g.c.WriteClipboard(text)
				return true
			}
		}
		return false
	case mygo.KeyDelete, mygo.KeyBackspace:
		if k.Mods == 0 && hasSel {
			g.clearSelectedCells(table)
			return true
		}
		return false
	}

	if !rowsFocused {
		return false
	}
	r, f := g.current()
	if r == nil || f == nil {
		return false
	}
	switch k.Key {
	case mygo.KeyEnter:
		if k.Mods == 0 || k.Mods == mygo.Shift {
			delta := 1
			if k.Mods&mygo.Shift != 0 {
				delta = -1
			}
			g.stepRow(delta)
			return true
		}
	case mygo.KeyF2:
		if k.Mods == 0 {
			g.startEdit(r, f, false)
			return true
		}
	case mygo.KeySpace:
		if k.Mods == 0 {
			if f.Kind == Checkbox {
				_ = g.t.SetCell(r.ID, f.key(), !checked(r.Values[f.key()]))
			} else {
				g.s.detail.Set(r.ID)
			}
			return true
		}
	case mygo.KeyTab:
		if k.Mods&mygo.Shift != 0 {
			return g.step(-1)
		}
		return g.step(1)
	}
	return false
}
