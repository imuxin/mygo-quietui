package database

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

const gutterID = "\x00gutter"
const addFieldID = "\x00add-field"

// sheetRow is a comparable row identity for mygo.Table so value mutations
// update cells in place without tearing down mounted rows or active editors.
type sheetRow struct {
	key      string
	recordID string
	group    string
	title    string
}

type computedRows struct {
	items      []sheetRow
	rows       []viewRow
	byKey      map[string]viewRow
	indexByKey map[string]int
	count      int
}

func sameComputedRows(a, b computedRows) bool {
	if a.count != b.count || len(a.items) != len(b.items) || len(a.rows) != len(b.rows) {
		return false
	}
	if !slices.Equal(a.items, b.items) {
		return false
	}
	for i := range a.rows {
		if a.rows[i].number != b.rows[i].number || a.rows[i].count != b.rows[i].count || a.rows[i].group != b.rows[i].group || a.rows[i].sample != b.rows[i].sample || a.rows[i].depth != b.rows[i].depth {
			return false
		}
	}
	return true
}

func (g *gridView) newRowsMemo() *mygo.Memo[computedRows] {
	s := g.s
	return mygo.NewMemoFunc(func() computedRows {
		g.t.structVersion()
		g.t.viewVersion()
		v := g.viewTracked()

		search := s.search.Get()
		if search != "" {
			g.t.dataVersion()
		}
		rows, count := g.t.rows(v, search)
		items := make([]sheetRow, len(rows))
		byKey := make(map[string]viewRow, len(rows))
		indexByKey := make(map[string]int, len(rows))
		for i, row := range rows {
			k := row.key()
			var title string
			if row.record.ID != "" {
				title = g.t.title(g.t.record(row.record.ID))
			} else {
				title = row.group
			}
			items[i] = sheetRow{key: k, recordID: row.record.ID, group: row.group, title: title}
			byKey[k] = row
			indexByKey[k] = i
		}
		return computedRows{items: items, rows: rows, byKey: byKey, indexByKey: indexByKey, count: count}
	}, sameComputedRows)
}

func (g *gridView) sheet() {
	host := mygo.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill), mygostyle.MinHeight(0), mygostyle.MinWidth(0))
	var lastBase, lastDerived *token.Theme
	derivedTheme := func() *token.Theme {
		th := g.theme()
		if th == lastBase && lastDerived != nil {
			return lastDerived
		}
		tokens := *th
		// MyGo already inserts a one-point rule under the header.
		tokens.Geo.Spacing = (tokens.Geo.TableHeader - 1) / 8

		lastBase, lastDerived = th, &tokens
		return lastDerived
	}
	host.Children(func() {
		theme.ScopedFunc(derivedTheme, func() {
			g.sheetTable(host)
		}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.Basis(0), mygostyle.MinHeight(0), mygostyle.MinWidth(0))
		g.batchActions()
	})
}

func (g *gridView) colSchemaKey() string {
	g.t.structVersion()
	g.t.viewVersion()
	idx := g.activeIndex(true)
	v := &g.t.Views[idx]
	fields := v.ordered(g.t, true)
	var b strings.Builder
	b.WriteString(strconv.Itoa(g.t.schemaVersion))
	b.WriteByte('|')
	b.WriteString(strconv.Itoa(idx))
	b.WriteByte('|')
	b.WriteString(strconv.Itoa(v.Frozen))
	if v.FitRows {
		b.WriteString("fit")
	}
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

type cellCoord struct {
	row, col string
}

type tableSelectors struct {
	menuOpen    *mygo.Signal[bool]
	customMenus bool
	edit        *mygo.Selector[cellCoord]
	single      *mygo.Selector[cellCoord]
}

func (g *gridView) sheetTable(host mygo.Element) {
	s := g.s
	rowsMemo := g.rowsMemo
	rowsSig := g.rowsSig
	var columns *columnMotion
	if g.props.EditColumns || !g.props.Standalone {
		columns = newColumnMotion(g)
	}

	mygo.DynamicOn(g.colSchemaKey, func(string) {
		v := g.view()
		fields := v.ordered(g.t, true)
		cols := make([]mygo.TableColumn, 0, len(fields)+2)
		cols = append(cols, mygo.TableColumn{ID: gutterID, Width: numberWidth, Fixed: true, Frozen: true, RowHeader: true})
		for i, f := range fields {
			w := defaultFieldWidth(i)
			title := ""
			if columns == nil {
				title = f.label()
			}
			cols = append(cols, mygo.TableColumn{
				ID: f.key(), Title: title, Width: w, MinWidth: 60, Sortable: columns == nil, Frozen: i < v.Frozen,
			})
		}
		cols = append(cols, mygo.TableColumn{ID: addFieldID, Width: addFieldWidth - thumbTrack, Fixed: true})

		var table *mygo.TableElement[sheetRow, string]
		motion := newRecordMotion(g, fields)
		editCoord := mygo.NewMemo(func() cellCoord {
			ed := s.edit.Get()
			if ed == nil || ed.inDetail {
				return cellCoord{}
			}
			return cellCoord{row: ed.record, col: ed.field}
		})
		singleCoord := mygo.NewMemo(func() cellCoord {
			cells := s.cells.Get()
			if cells.All || cells.Cursor == "" {
				return cellCoord{}
			}
			cur := s.cursor.Get()
			if cur == "" || s.selection.Len() != 1 || table == nil || len(table.SelectedColumns()) != 1 {
				return cellCoord{}
			}
			return cellCoord{row: cur, col: cells.Cursor}
		})
		sel := tableSelectors{
			customMenus: columns != nil,
			menuOpen:    mygo.NewSignal(false).OwnedWrite(),
			edit:        mygo.NewSelector(editCoord),
			single:      mygo.NewSelector(singleCoord),
		}

		table = mygo.Table(
			func() []sheetRow { return rowsMemo.Get().items },
			func(item sheetRow) string { return item.key },
			cols,
			func(item sheetRow, col int) {
				g.drawCell(table, rowsSig, sel, fields, item, col, motion)
			},
		).
			Select(s.cursor).
			SelectMany(s.selection).
			CellSelect(s.cells).
			SortBy(s.sorts).
			Columns(s.layout).
			VirtualColumns().
			Header(func(item sheetRow) bool { return item.recordID == "" }).
			RowLabel(func(item sheetRow) string { return item.title }).
			HeaderCell(func(head mygo.Element, col int) {
				g.headerCell(head, col, fields, columns, motion)
			}).
			HeaderMenu(func(m *mygo.Menu, col int) {
				if col > 0 && col <= len(fields) && !g.props.ReadOnly.Active() {
					populateNativeMenu(m, g.fieldMenuItems(fields[col-1], col))
				}
			}).
			Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))

		table.CellsStyle(mygo.CellsStyle{
			Cell:     mygostyle.Palette.Background,
			CellText: mygostyle.Palette.Text,
			Row:      mygostyle.Palette.Background,
		})
		table.TypeToEdit()
		table.Role(mygo.RoleGrid).Label(locale.TableNameLabel(g.title())).FocusRing(false)

		s.table = table
		motion.mount(table)
		g.sheetViewport(table, host)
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
			table.RowHeight(g.rowHeight())
			if g.viewTracked().FitRows {
				table.Rows.RowHeight(0)
			}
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
				s.picked.Clear()
				if ev.Button == 0 {
					focused := table.Rows.FocusWithin()
					s.prevSingle = s.edit.Peek() == nil && focused && !s.cells.Peek().All &&
						s.selection.PeekLen() == 1 && len(table.SelectedColumns()) == 1 &&
						s.cursor.Peek() != "" && ev.Mods == 0
					s.prevRowKey, s.prevCol = s.cursor.Peek(), s.cells.Peek().Cursor
				}
			case mygo.InputText, mygo.InputCompose:
				if g.props.ReadOnly.Active() || s.edit.Peek() != nil || !table.Rows.Focused() || s.picked.PeekLen() > 0 || s.cells.Peek().All {
					return
				}
				g.gridTextInput(table, ev)
			}
		})

		table.OnKey(func(k mygo.KeyEvent) bool {
			if s.edit.Peek() != nil || !table.Rows.FocusWithin() {
				return false
			}
			return g.gridKey(table, k, table.Rows.Focused())
		})
	})
}

// Record checkboxes and rectangular cell selection use different washes.
func (g *gridView) recordFill(th *token.Theme) mygostyle.Color {
	return theme.Color(th.Colors.Background).MixOklab(theme.Color(th.Colors.Foreground), .03)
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
	var index map[string]*Record
	if g.s.selection.PeekLen() > 4 {
		index = make(map[string]*Record, len(g.t.Records))
		for i := range g.t.Records {
			index[g.t.Records[i].ID] = &g.t.Records[i]
		}
	}
	for _, row := range rows {
		if row.record.ID == "" || !g.s.selection.PeekHas(row.key()) {
			continue
		}
		rec := index[row.record.ID]
		if index == nil {
			rec = g.t.record(row.record.ID)
		}
		if rec != nil {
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
	lines := make([][]string, 0, len(recs))
	for _, rec := range recs {
		cols := make([]string, len(fields))
		for j, f := range fields {
			cols[j] = f.display(g.t.value(rec, f, nil))
		}
		lines = append(lines, cols)
	}
	return ui.GridText(lines)
}

func (g *gridView) clearSelectedCells(table *mygo.TableElement[sheetRow, string]) {
	recs, fields := g.selectedRecordsAndFields(table)
	if err := g.t.fillValue(recs, fields, ""); err != nil {
		g.c.Toast(err.Error())
	}
}

func (g *gridView) headerCell(head mygo.Element, col int, fields []*Field, columns *columnMotion, rows *recordMotion) {
	g.props.ReadOnly.Lock(head)
	head.Group().Style(
		mygostyle.Align(mygostyle.Center), mygostyle.Gap(6),

		mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			bg := g.headerColor()
			return mygostyle.Of(
				mygostyle.PaddingX(th.Geo.CellPadding),
				mygostyle.Background(bg),
			)
		}),
	)
	// Paint the rule inside the cell. A layout border would displace
	// MyGo's native resize grip by one point and leave a second short line.
	if col <= len(fields) {
		mygo.Box().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Right(0), mygostyle.Top(0), mygostyle.Bottom(0), mygostyle.Width(1),
			mygostyle.Background(func() mygostyle.Color { return theme.Color(g.theme().Colors.Border) })).IgnoreInput(true)
	}
	switch {
	case col == 0:
		all := func() bool {
			n := g.rowsSig.Get().count
			return n > 0 && g.s.cells.Get().All && g.s.selection.Len() == n
		}
		head.Label(locale.SelectAllRecords()).Style(mygostyle.Cursor(mygostyle.CursorPointer))
		mygo.Box().Style(mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Top(0), mygostyle.Bottom(0), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).IgnoreInput(true).Children(func() {
			g.checkMarkFunc(all)
		})
		head.OnClick(func() {
			if mygo.Untrack(all) {
				g.s.selection.Clear()
				g.s.cursor.Set("")
				g.s.cells.Set(mygo.ColumnRange{})
			} else {
				var keys []string
				for _, row := range g.rowsSig.Peek().items {
					if row.recordID != "" {
						keys = append(keys, row.key)
					}
				}
				g.s.cells.Set(mygo.ColumnRange{All: true})
				g.s.selection.Replace(keys...)
				if len(keys) > 0 {
					g.s.cursor.Set(keys[0])
				}
			}
			g.focusGrid()
		})
	case col > len(fields):
		// The trailing surface is shared with the space mygo.Table reserves
		// for its scroll bar. sheetViewport mounts one button over both.
		head.Style(mygostyle.BorderWidth(0), mygostyle.Padding(0)).AccessHidden(true)

	default:
		f := fields[col-1]
		if columns != nil {
			head.Label(f.label())
			columns.header(head, f, col, rows)
			return
		}
		label := mygo.Text(f.Kind.label()).Style(mygostyle.AlignSelf(mygostyle.Center),
			mygostyle.SingleLine(true), mygostyle.Shrink(1),
			mygostyle.Dynamic(func() mygostyle.Attr {
				th := g.theme()
				return mygostyle.Of(mygostyle.FontSize(th.Geo.Caption), mygostyle.TextColor(theme.Color(th.Colors.MutedForeground)))
			}),
		)
		size := head.Size()
		label.Hidden(func() bool { return size.Get().Width < 134 })
		mygo.Box().Style(mygostyle.Grow(1))
		ui.MenuFunc(nil, locale.ColumnNameMenu(f.label()), func() []ui.MenuItem {
			return g.fieldMenuItems(f, col)
		}, ui.MenuProps{Icon: "chevron-down", IconOnly: true, AriaLabel: locale.ColumnNameMenu(f.label())}).Style(
			mygostyle.AlignSelf(mygostyle.Center),
			mygostyle.Width(18), mygostyle.Height(20), mygostyle.MarginEnd(3),
			mygostyle.Opacity(0),
			mygostyle.GroupHover(mygostyle.Opacity(1)),
			mygostyle.GroupFocusWithin(mygostyle.Opacity(1)),
		)
	}
}

func populateNativeMenu(m *mygo.Menu, items []ui.MenuItem) {
	for _, it := range items {
		switch it.Kind {
		case ui.MenuSeparator:
			m.Separator()
		default:
			entry := m.Item(it.Label).Disabled(it.Disabled)
			if it.Checked {
				entry.Checked(true)
			}
			if it.OnSelect != nil {
				entry.OnClick(it.OnSelect)
			}
		}
	}
}

func (g *gridView) drawCell(table *mygo.TableElement[sheetRow, string], rowsSig *mygo.Signal[computedRows], sel tableSelectors, fields []*Field, item sheetRow, col int, motion *recordMotion) {
	if item.recordID == "" {
		g.groupRow(item)
		return
	}
	if col > len(fields) {
		mygo.Box().Style(
			mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Top(0), mygostyle.Bottom(0),
			mygostyle.Background(func() mygostyle.Color { return theme.Color(g.theme().Colors.Background) }),
		).OnPointer(func(mygo.PointerEvent) {})
		return
	}

	if col == 0 && g.view().FitRows {
		// A measured child of the pinned gutter remains mounted as columns
		// scroll sideways. Other cells keep their normal zero-inset overlays.
		mygo.Box().Style(mygostyle.Width(1), mygostyle.Height(func() float32 { return g.geometry.Get().height(rowsSig.Get().indexByKey[item.key]) })).IgnoreInput(true).AccessHidden(true)
	}
	box := mygo.Row().Style(
		mygostyle.Position(mygostyle.Absolute), mygostyle.Left(0), mygostyle.Right(0), mygostyle.Top(0), mygostyle.Bottom(0),
		mygostyle.MinWidth(0), mygostyle.Align(mygostyle.Center), mygostyle.Overflow(mygostyle.Clip),
	)
	// Lock the interactive content, leaving native scrolling and selection on the table.
	g.props.ReadOnly.Lock(box)
	motion.register(item.key, col, box)
	if col == 0 {
		box.Group().Style(mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			bg := theme.Color(th.Colors.Background)
			if g.s.selection.Has(item.key) && g.s.cells.Get().All {
				bg = g.recordFill(th)
			}

			return mygostyle.Of(mygostyle.Background(bg), mygostyle.BorderColor(theme.Color(th.Colors.Border)), mygostyle.BorderWidth(0, 1, 1, 0))
		}))
		box.Children(func() { g.gutter(table, rowsSig, box, item, motion) })

		return
	}

	f := fields[col-1]
	key := f.key()
	recordID := item.recordID
	editKey := cellCoord{row: recordID, col: key}
	cursorKey := cellCoord{row: item.key, col: key}
	g.attachCellMenu(box, table, sel, item, col, f)

	isEditing := func() *cellEdit {
		if !sel.edit.Is(editKey) {
			return nil
		}
		return g.s.edit.Get()
	}

	box.Style(mygostyle.Dynamic(func() mygostyle.Attr {
		th := g.theme()
		ed := isEditing()
		editing := ed != nil
		selected := table.CellSelected(item.key, col) && !g.s.cells.Get().All
		singleCursor := selected && sel.single.Is(cursorKey)
		focused := false
		if selected || editing {
			focused = table.Rows.FocusWithin() || sel.menuOpen.Get()
		}
		framed := editing || (singleCursor && focused)
		pad := th.Geo.CellPadding

		bg := theme.Color(th.Colors.Background)
		if g.s.picked.Has(key) || g.s.cells.Get().All && g.s.selection.Has(item.key) {
			bg = g.recordFill(th)
		} else if selected && !editing && !singleCursor {
			bg = g.selectionFill(th, focused)
		} else if !selected || (singleCursor && !editing) {
			bg = g.recordBackground(recordID, bg)
		}

		var attrs []mygostyle.Attr
		if framed {
			// Keep text at the exact same x as resting cells while framed by the 2pt ring.
			ring := theme.TableAccent(th)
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
		return mygostyle.Of(attrs...)
	}))

	type selEdges struct {
		top, right, bottom, left bool
		ring                     mygostyle.Color
	}
	var edges selEdges
	mygo.Effect(func() {
		selected := table.CellSelected(item.key, col) && !g.s.cells.Get().All
		editing := sel.edit.Is(editKey)
		if !selected || editing || sel.single.Is(cursorKey) {
			if edges != (selEdges{}) {
				edges = selEdges{}
				box.Repaint()
			}
			return
		}
		th := g.theme()
		selCols := table.SelectedColumns()
		cr := rowsSig.Get()
		idx, ok := cr.indexByKey[item.key]
		rowSel := func(i int) bool {
			if i < 0 || i >= len(cr.items) {
				return false
			}
			it := cr.items[i]
			if it.recordID == "" {
				return false
			}
			return g.s.selection.Has(it.key)
		}
		ring := theme.Color(th.Colors.Ring)
		if table.Rows.FocusWithin() || sel.menuOpen.Get() {
			ring = theme.TableAccent(th)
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

	// Detect double click or second click on the already-active single cell without
	// making box clickable (so Table's row selection & drag-select keep working).
	var pressX, pressY float32
	var editOnUp bool
	box.ObserveInput(func(ev mygo.InputEvent) {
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
		g.fillHandle(table, item, col, key, box, sel.menuOpen)
		mygo.DynamicOn(isEditing, func(ed *cellEdit) {
			if ed != nil {
				g.editCell(box, recordID, f, ed)
				return
			}
			g.cellContent(recordID, f, true)
		})
	})

}

func (g *gridView) gutter(table *mygo.TableElement[sheetRow, string], rowsSig *mygo.Signal[computedRows], box mygo.Element, item sheetRow, motion *recordMotion) {
	id := item.recordID
	isManual := func() bool {
		g.t.viewVersion()
		v := g.viewTracked()
		return len(v.Sorts) == 0 && len(v.groups()) == 0
	}
	titleFn := func() string {
		if len(g.t.Fields) > 0 {
			g.t.cellValueVersion(id, &g.t.Fields[0])
		}
		return g.t.title(g.t.record(id))
	}

	grip := icon.Glyph("grip-vertical", 14, mygostyle.Color{}).
		Label(func() string { return locale.DragRecord() + titleFn() }).
		Style(
			mygostyle.TextColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.MutedForeground) }),
			mygostyle.Dynamic(func() mygostyle.Attr {
				if !isManual() {
					return mygostyle.Opacity(0)
				}
				return mygostyle.Of(
					mygostyle.Opacity(0),
					mygostyle.GroupHover(mygostyle.Opacity(1)),
					mygostyle.GroupFocusWithin(mygostyle.Opacity(1)),
				)
			}),
		).Style(mygostyle.Cursor(mygostyle.CursorGrab)).IgnoreInput(func() bool { return !isManual() })
	motion.bind(grip, item)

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
		mygostyle.Width(23), mygostyle.Height(22), mygostyle.AlignSelf(mygostyle.Center),
		mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
	).Label(func() string { return locale.SelectRecord() + titleFn() })
	cb.Children(func() {
		// Keep both the row number and checkmark mounted and swap visibility
		// via zero-binding GroupHover/GroupFocusWithin (Made == 0 on hover).
		mygo.Text(func() string {
			return strconv.Itoa(rowsSig.Get().byKey[item.key].number)
		}).Style(
			mygostyle.SingleLine(true),
			mygostyle.Dynamic(func() mygostyle.Attr {
				th := g.theme()
				base := mygostyle.Of(mygostyle.FontSize(th.Geo.Caption), mygostyle.TextColor(theme.Color(th.Colors.MutedForeground)))
				if isChecked() {
					return mygostyle.Of(base, mygostyle.Opacity(0))
				}
				return mygostyle.Of(base,
					mygostyle.Opacity(1),
					mygostyle.GroupHover(mygostyle.Opacity(0)),
					mygostyle.GroupFocusWithin(mygostyle.Opacity(0)),
				)
			}),
		)
		g.checkMarkFunc(isChecked).Style(
			mygostyle.Position(mygostyle.Absolute), mygostyle.Left(3.5), mygostyle.Top(3),
			mygostyle.Dynamic(func() mygostyle.Attr {
				if isChecked() {
					return mygostyle.Opacity(1)
				}
				return mygostyle.Of(
					mygostyle.Opacity(0),
					mygostyle.GroupHover(mygostyle.Opacity(1)),
					mygostyle.GroupFocusWithin(mygostyle.Opacity(1)),
				)
			}),
		)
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

	detailBtn := g.toolButton(locale.ViewRecord()+g.t.title(g.t.record(id)), "maximize", "", false).
		Label(func() string { return locale.ViewRecord() + titleFn() }).
		Tooltip(func() string { return locale.ViewRecord() + titleFn() }).
		Style(
			mygostyle.Width(16), mygostyle.Height(20),
			mygostyle.Opacity(0),
			mygostyle.GroupHover(mygostyle.Opacity(1)),
			mygostyle.GroupFocusWithin(mygostyle.Opacity(1)),
		)
	detailBtn.OnClick(func() {
		g.s.detail.Set(id)
		g.s.edit.Set(nil)
	})
	_ = table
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

func (g *gridView) gridTextInput(table *mygo.TableElement[sheetRow, string], ev mygo.InputEvent) {
	text := ev.Text
	if text == "" {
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
	// The input that takes focus during this event receives the original
	// text (including composition) from MyGo. Only seed committed text if
	// virtualization left the editor unmounted through the entire event.
	ed := g.s.edit.Peek()
	if ed == nil || !ed.focus || ev.Kind != mygo.InputText {
		return
	}
	g.c.Post(func() {
		if g.s.edit.Peek() != ed || !ed.focus {
			return
		}
		switch {
		case ed.draft != nil:
			ed.draft.Set(text)
		case f.Kind == Date:
			ed.text.Set(text)
		default:
			ed.search.Set(text)
		}
		if idx, _ := g.currentRowIndex(); idx >= 0 && table != nil {
			table.Rows.ScrollTo(idx, 0)
		}
	})
}

func (g *gridView) gridKey(table *mygo.TableElement[sheetRow, string], k mygo.KeyEvent, rowsFocused bool) bool {
	if g.props.ReadOnly.Active() && k.Key != mygo.KeyEscape && !(k.Mods == mygo.Cmd && (k.Key == mygo.KeyA || k.Key == mygo.KeyC || k.Key == mygo.KeyF)) {
		return false
	}
	hasSel := g.s.selection.PeekLen() > 0 || g.s.cursor.Peek() != ""
	if k.Mods == mygo.Cmd {
		switch k.Key {
		case mygo.KeyA:
			g.selectAll()
			return true
		case mygo.KeyX:
			if text := g.selectionTSV(table); text != "" {
				g.c.WriteClipboard(text)
				g.clearSelectedCells(table)
			}
			return true
		case mygo.KeyV:
			g.paste(table)
			return true
		case mygo.KeyZ:
			return g.t.Undo()
		case mygo.KeyY:
			return g.t.Redo()
		case mygo.KeyF:
			g.s.openTool("searchRecords")
			return true
		}
	}
	if k.Mods == mygo.Cmd|mygo.Shift && k.Key == mygo.KeyZ {
		return g.t.Redo()
	}
	switch k.Key {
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
