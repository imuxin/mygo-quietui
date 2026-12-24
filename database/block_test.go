package database

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

func week() *Table {
	return &Table{Name: "本周阅读", Fields: []Field{{Name: "书名", Kind: Text}, {Name: "日期", Kind: Date}, {Name: "分钟", Kind: Number}, {Name: "状态", Kind: SingleSelect, Options: []Option{{"专注", 0}, {"平静", 1}, {"疲惫", 2}}}}, Records: []Record{
		{ID: "a", Values: map[string]any{"书名": "人月神话", "日期": "2026-11-23", "分钟": 40, "状态": "专注"}},
		{ID: "b", Values: map[string]any{"书名": "深度工作", "日期": "2026-11-24", "分钟": 25, "状态": "疲惫"}},
		{ID: "c", Values: map[string]any{"书名": "沉思录", "日期": "2026-11-25", "分钟": 15, "状态": "平静"}},
	}}
}
func guardTester(t *testing.T, tt *mygo.Tester) {
	t.Helper()
	t.Cleanup(func() {
		if u := tt.Untracked(); len(u) != 0 {
			t.Errorf("untracked reads: %v", u)
		}
		if w := tt.OwnedWrites(); len(w) != 0 {
			t.Errorf("owned writes: %v", w)
		}
		if se := tt.StaticEffects(); len(se) != 0 {
			t.Errorf("static effects: %v", se)
		}
		if sw := tt.StoreWrites(); len(sw) != 0 {
			t.Errorf("store writes: %v", sw)
		}
		if dm := tt.DisposedMemos(); len(dm) != 0 {
			t.Errorf("disposed memos: %v", dm)
		}
		tt.Close()
	})
}

func openTable(t *testing.T, table *Table, props Props) *mygo.Tester {
	t.Helper()
	tt := mygo.NewTester(func() {
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { Block(table, props) })
	}, 1140, 620)
	guardTester(t, tt)
	tt.Frame()
	return tt
}
func click(t *testing.T, tt *mygo.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q: %v; visible: %s", label, err, strings.Join(tt.Texts(), " / "))
	}
	tt.Frame()
}
func press(t *mygo.Tester, key mygo.Key) { t.Key(0, key); t.Frame() }
func containingCell(t *testing.T, tt *mygo.Tester, label string) mygo.AccessInfo {
	t.Helper()
	value, ok := tt.AccessByRole(mygo.RoleText, label)
	if ok {
		x, y := value.Bounds.X+value.Bounds.W/2, value.Bounds.Y+value.Bounds.H/2
		for _, node := range tt.AccessAll() {
			b := node.Bounds
			if node.Role == mygo.RoleCell && x >= b.X && x < b.X+b.W && y >= b.Y && y < b.Y+b.H {
				return node
			}
		}
	}
	t.Fatalf("missing native cell containing %q (%+v)", label, value)
	return mygo.AccessInfo{}
}
func clickCell(t *testing.T, tt *mygo.Tester, label string) {
	t.Helper()
	b := containingCell(t, tt, label).Bounds
	tt.ClickAt(mygo.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	tt.Frame()
}
func TestGridEditSelectionAndDetails(t *testing.T) {
	table := week()
	tt := openTable(t, table, Props{Standalone: true})
	node, ok := tt.AccessByRole(mygo.RoleGrid, "本周阅读表格")
	if !ok || !node.Focusable || node.ColumnCount != 6 {
		t.Fatalf("grid %+v", node)
	}
	clickCell(t, tt, "人月神话")
	press(tt, mygo.KeyF2)
	field, ok := tt.AccessByRole(mygo.RoleTextField, "编辑书名")
	if !ok || !field.Focused {
		t.Fatalf("editor %+v", field)
	}
	tt.Key(mygo.Cmd, mygo.KeyA)
	tt.Type("人月神话（重读）")
	press(tt, mygo.KeyEnter)
	if got := table.Cell("a", "书名"); got != "人月神话（重读）" {
		t.Fatalf("edited title = %v", got)
	}
	clickCell(t, tt, "40")
	tt.Type("50")
	press(tt, mygo.KeyEnter)
	if table.Records[0].Number("分钟") != 50 {
		t.Fatalf("numeric edit: %+v", table.Records[0])
	}
	clickCell(t, tt, "50")
	tt.Key(mygo.Shift, mygo.KeyDown)
	tt.Frame()
	if cell := containingCell(t, tt, "25"); !cell.Selected {
		t.Fatalf("range selection: %+v", cell)
	}
	clickCell(t, tt, "深度工作")
	press(tt, mygo.KeySpace)
	if _, ok := tt.AccessByRole(mygo.RoleRegion, "记录详情"); !ok {
		t.Fatal("missing drawer")
	}
	click(t, tt, "编辑详情 书名")
	tt.Key(mygo.Cmd, mygo.KeyA)
	tt.Type("再读深度工作")
	press(tt, mygo.KeyEnter)
	if table.Cell("b", "书名") != "再读深度工作" {
		t.Fatal(table.Cell("b", "书名"))
	}
	click(t, tt, "关闭记录详情")
}
func TestConditionPanelKeepsRows(t *testing.T) {
	table := week()
	tt := openTable(t, table, Props{Standalone: true})
	click(t, tt, "填色")
	v := &table.Views[0]
	for range 7 {
		click(t, tt, "添加填色条件")
	}
	tt.Type("last")
	tt.Frame()
	if len(v.Colors) != 8 || v.Colors[7].Value != "last" {
		t.Fatalf("new rule did not receive input: %+v", v.Colors)
	}
	click(t, tt, "选择填色 5")
	for _, field := range []string{"分钟", "日期", "状态"} {
		click(t, tt, "填色字段")
		item, ok := tt.AccessByRole(mygo.RoleMenuItemRadio, field)
		if !ok {
			t.Fatalf("missing field option %q", field)
		}
		tt.ClickAt(item.Bounds.Center())
		tt.Frame()
		if v.Colors[0].Field != field || !tt.Focused("填色字段") {
			t.Errorf("field change to %q lost picker focus or updated the wrong rule: %+v", field, v.Colors)
		}
	}
	for range 3 {
		click(t, tt, "移除填色条件 1")
	}
	for _, r := range tt.Remakes() {
		if r.Remade() && strings.Contains(r.At, "conditions.go:") && r.Made >= 100 {
			t.Errorf("condition panel rebuilt %d nodes at %s", r.Made, r.At)
		}
	}
	click(t, tt, "蓝色")
	if len(v.Colors) != 5 || v.Colors[1].Color != 0 || v.Colors[4].Value != "last" {
		t.Fatalf("palette no longer targets its original rule: %+v", v.Colors)
	}
	press(tt, mygo.KeyEscape)

	// Shared-table panels stay in sync when another window mutates or clears rules.
	peer := openTable(t, table, Props{Standalone: true})
	click(t, tt, "筛选")
	click(t, tt, "添加筛选条件")
	tt.Type("first")
	tt.Frame()
	click(t, tt, "添加筛选条件")
	tt.Type("second")
	tt.Frame()
	click(t, peer, "筛选")
	click(t, tt, "移除筛选条件 1")
	peer.Frame()
	if val, ok := peer.AccessNamed("筛选值"); !ok || val.Value != "second" {
		t.Fatalf("peer did not sync surviving filter: %+v", val)
	}
	click(t, tt, "清除筛选")
	peer.Frame()
	if _, ok := peer.AccessNamed("筛选值"); ok {
		t.Fatal("peer kept stale filter row after external clear")
	}
	click(t, peer, "添加筛选条件")
	peer.Type("ok")
	peer.Frame()
	if len(v.Filters) != 1 || v.Filters[0].Value != "ok" {
		t.Fatalf("peer add after external clear failed: %+v", v.Filters)
	}
}

func TestViewSettingsFilterSortFreezeAndAdd(t *testing.T) {
	table := week()
	table.Views = []View{{Name: "全部"}, {Name: "专注阅读", Group: "状态", Filters: []Filter{{Field: "状态", Op: Equals, Value: "专注"}}}}
	tt := openTable(t, table, Props{Standalone: true})
	click(t, tt, "筛选")
	click(t, tt, "添加筛选条件")
	click(t, tt, "筛选值")
	tt.Type("深度")
	tt.Frame()
	if !tt.HasText("1 / 3 条记录") {
		t.Fatalf("filter %v, %q", table.Views[0].Filters, tt.Texts())
	}
	click(t, tt, "清除筛选")
	press(tt, mygo.KeyEscape)
	click(t, tt, "分钟")
	if !slices.Equal(table.Views[0].Sorts, []mygo.SortOrder{{Column: "分钟"}}) {
		t.Fatalf("sort %+v", table.Views[0].Sorts)
	}
	first := tt.AccessAll()
	var order []string
	for _, n := range first {
		if n.Role == mygo.RoleRow && !n.Offscreen {
			order = append(order, n.Name)
		}
	}
	if slices.Index(order, "沉思录") >= slices.Index(order, "人月神话") {
		t.Fatalf("sorted order %+v", order)
	}
	click(t, tt, "字段配置")
	if _, ok := tt.AccessByRole(mygo.RoleDialog, "字段配置"); !ok {
		t.Fatal("fields popover missing RoleDialog")
	}
	click(t, tt, "显示日期")
	if !slices.Contains(table.Views[0].Hidden, "日期") {
		t.Fatal("field still visible")
	}
	click(t, tt, "不冻结")
	click(t, tt, "1 列")
	if table.Views[0].Frozen != 1 {
		t.Fatalf("frozen %d", table.Views[0].Frozen)
	}
	press(tt, mygo.KeyEscape)
	rhBtn, ok := tt.AccessByRole(mygo.RoleMenuButton, "行高")
	if !ok || rhBtn.HasPopup != mygo.PopupMenu {
		t.Fatalf("rowHeight button %+v", rhBtn)
	}
	click(t, tt, "行高")
	if _, ok := tt.AccessByRole(mygo.RoleMenu, "行高"); !ok {
		t.Fatal("rowHeight menu missing")
	}
	if !tt.HasText("设置行高") {
		t.Fatalf("rowHeight label missing: %v", tt.Texts())
	}
	if low, ok := tt.AccessByRole(mygo.RoleMenuItemRadio, "低"); !ok || !low.Checked {
		t.Fatalf("default rowHeight radio %+v", low)
	}
	click(t, tt, "行高")
	if _, ok := tt.AccessByRole(mygo.RoleMenu, "行高"); ok {
		t.Fatal("rowHeight menu stayed open after second click")
	}
	click(t, tt, "行高")
	press(tt, mygo.KeyDown)
	press(tt, mygo.KeyDown)
	press(tt, mygo.KeyEnter)
	if table.Views[0].RowHeight != 44 || table.Views[0].FitRows {
		t.Fatalf("rowHeight after KeyDown+Enter: height=%v fit=%v", table.Views[0].RowHeight, table.Views[0].FitRows)
	}
	if _, ok := tt.AccessByRole(mygo.RoleMenu, "行高"); ok {
		t.Fatal("rowHeight menu stayed open after Enter")
	}
	click(t, tt, "行高")
	if med, ok := tt.AccessByRole(mygo.RoleMenuItemRadio, "中等"); !ok || !med.Checked {
		t.Fatalf("updated rowHeight radio %+v", med)
	}
	table.Views[0].RowHeight = 88
	table.viewChanged()
	tt.Frame()
	if med, ok := tt.AccessByRole(mygo.RoleMenuItemRadio, "中等"); !ok || med.Checked {
		t.Fatalf("stale rowHeight radio after external update %+v", med)
	}
	if tall, ok := tt.AccessByRole(mygo.RoleMenuItemRadio, "高"); !ok || !tall.Checked {
		t.Fatalf("external rowHeight update did not check 高: %+v", tall)
	}
	click(t, tt, "适应内容")
	if table.Views[0].RowHeight != 0 || !table.Views[0].FitRows {
		t.Fatalf("rowHeight after FitToContent: height=%v fit=%v", table.Views[0].RowHeight, table.Views[0].FitRows)
	}
	click(t, tt, "切换视图")
	click(t, tt, "专注阅读")
	if !tt.HasText("1 / 3 条记录") {
		t.Fatalf("switch: %q", tt.Texts())
	}
	clickCell(t, tt, "专注")
	press(tt, mygo.KeyF2)
	if list, ok := tt.AccessByRole(mygo.RoleList, "状态"); !ok || !list.Selectable || list.Multiselectable {
		t.Fatalf("single-select listbox semantics %+v", list)
	}
	if opt, ok := tt.AccessByRole(mygo.RoleListItem, "专注"); !ok || !opt.Selectable || !opt.Selected {
		t.Fatalf("optionEditor selected option semantics %+v", opt)
	}
	press(tt, mygo.KeyEscape)
	table.Fields[3].Kind = MultiSelect
	table.Records[0].Values["状态"] = []string{"专注", "平静"}
	clickCell(t, tt, "专注")
	press(tt, mygo.KeyF2)
	if list, ok := tt.AccessByRole(mygo.RoleList, "状态"); !ok || !list.Selectable || !list.Multiselectable {
		t.Fatalf("multi-select listbox semantics %+v", list)
	}
	press(tt, mygo.KeyEscape)
	table.Fields[3].Kind = SingleSelect
	table.Records[0].Values["状态"] = "专注"
	click(t, tt, "添加记录")
	if len(table.Records) != 4 || table.Records[3].Values["状态"] != "专注" {
		t.Fatalf("add: %+v", table.Records)
	}
	tt.Type("新书")
	press(tt, mygo.KeyEnter)
	if table.Records[3].Values["书名"] != "新书" {
		t.Fatalf("new row edit: %+v", table.Records[3])
	}
}
func TestComputedLinksAndImmutableFailedEdit(t *testing.T) {
	books := week()
	table := &Table{Fields: []Field{{Name: "书籍", Kind: Link, Relation: books}, {Name: "分钟", Kind: Lookup, Via: "书籍", Target: "分钟"}, {Name: "页数", Kind: Number}, {Name: "双倍", Kind: Formula, Compute: func(r Record) any { return r.Number("页数") * 2 }}}, Records: []Record{{ID: "one", Values: map[string]any{"书籍": []string{"c", "b"}, "页数": 20}}}}
	if v, ok := table.Cell("one", "分钟").([]string); !ok || !slices.Equal(v, []string{"15", "25"}) {
		t.Fatalf("lookup %v", v)
	}
	if err := table.SetCell("one", "书籍", []string{"missing"}); err == nil {
		t.Fatal("invalid relation committed")
	}
	if err := table.SetCell("one", "双倍", 6); err == nil {
		t.Fatal("formula editable")
	}
	if err := table.SetCell("one", "页数", "bad"); err == nil || table.Cell("one", "双倍") != float64(40) {
		t.Fatal("invalid number changed formula")
	}
	if err := books.SetCell("b", "分钟", 35); err != nil {
		t.Fatal(err)
	}
	if got := table.Cell("one", "分钟").([]string); got[1] != "35" {
		t.Fatalf("stale lookup %v", got)
	}
}
func TestEmbeddedEmptyAndFullscreen(t *testing.T) {
	tt := openTable(t, nil, Props{})
	if !tt.HasText("暂无记录") {
		t.Fatal(tt.Texts())
	}
	click(t, tt, "全屏")
	click(t, tt, "新增字段")
	click(t, tt, "字段名称")
	click(t, tt, "字段类型")
	if list, ok := tt.AccessByRole(mygo.RoleList, "字段类型选项"); !ok || !list.Selectable || list.Multiselectable {
		t.Fatalf("field type listbox semantics %+v", list)
	}
	if textOpt, ok := tt.AccessByRole(mygo.RoleListItem, Text.label()); !ok || !textOpt.Selectable || !textOpt.Selected {
		t.Fatalf("field type option semantics %+v", textOpt)
	}
	click(t, tt, "字段类型")
	click(t, tt, "字段名称")
	tt.Type("书名")
	click(t, tt, "确定")
	click(t, tt, "添加记录")
	tt.Type("沉思录")
	press(tt, mygo.KeyEnter)
	if !tt.HasText("沉思录") {
		t.Fatal(tt.Texts())
	}
	click(t, tt, "退出全屏")
	if !tt.HasText("沉思录") {
		t.Fatal("fullscreen lost the block's edits")
	}
}

func TestQuietCellEditingInteractionAndFrame(t *testing.T) {
	table := week()
	table.Fields = append(table.Fields, Field{Name: "评分", Kind: Rating})
	table.Records[0].Values["评分"] = 4
	tt := openTable(t, table, Props{Standalone: true})

	// First click selects the cell without opening the editor.
	cell := containingCell(t, tt, "人月神话")
	clickCell(t, tt, "人月神话")
	if _, ok := tt.AccessByRole(mygo.RoleTextField, "编辑书名"); ok {
		t.Fatal("first click unexpectedly entered edit mode")
	}

	// Second click on the active cell opens inline editing with caret at end.
	clickCell(t, tt, "人月神话")
	if field, ok := tt.AccessByRole(mygo.RoleTextField, "编辑书名"); !ok || !field.Focused {
		t.Fatalf("second click did not open focused editor: %+v", field)
	}
	// Verify single 2pt blue frame with no inner blue focus halo inside cell padding.
	img := tt.Image()
	innerX := int(cell.Bounds.X + cell.Bounds.W - 5)
	innerY := int(cell.Bounds.Y + cell.Bounds.H/2)
	bg := img.RGBAAt(innerX, innerY)
	if int(bg.B)-int(bg.R) > 20 {
		t.Fatalf("unexpected blue inner focus halo inside editing cell at (%d,%d): %v", innerX, innerY, bg)
	}

	// Caret at end appends; Enter commits and steps down one row to "深度工作".
	tt.Type("·增补")
	press(tt, mygo.KeyEnter)
	if got := table.Cell("a", "书名"); got != "人月神话·增补" {
		t.Fatalf("second-click append = %v, want 人月神话·增补", got)
	}
	if _, ok := tt.AccessByRole(mygo.RoleTextField, "编辑书名"); ok {
		t.Fatal("editor stayed open after Enter")
	}

	// Enter on a selected cell steps down to "沉思录"; Shift+Enter steps back up to "深度工作".
	press(tt, mygo.KeyEnter)
	tt.Type("瓦尔登湖")
	press(tt, mygo.KeyEnter)
	if got := table.Cell("c", "书名"); got != "瓦尔登湖" {
		grid, _ := tt.AccessByRole(mygo.RoleGrid, "本周阅读表格")
		t.Fatalf("Enter step-down + direct type = %v, want 瓦尔登湖 (rows: a=%v b=%v c=%v, gridFocused=%v)", got, table.Cell("a", "书名"), table.Cell("b", "书名"), table.Cell("c", "书名"), grid.Focused)
	}
	tt.Key(mygo.Shift, mygo.KeyEnter)
	tt.Frame()
	press(tt, mygo.KeyF2)
	tt.Type("（二版）")
	press(tt, mygo.KeyEnter)
	if got := table.Cell("b", "书名"); got != "深度工作（二版）" {
		t.Fatalf("Shift+Enter + F2 append = %v, want 深度工作（二版）", got)
	}

	// Rating cells do not open a text input on F2.
	star, ok := tt.AccessByRole(mygo.RoleButton, "人月神话·增补 · 评分 · 1 星")
	if !ok {
		t.Fatal("missing rating star")
	}
	tt.ClickAt(mygo.Point{X: star.Bounds.X + star.Bounds.W + 40, Y: star.Bounds.Y + star.Bounds.H/2})
	tt.Frame()
	press(tt, mygo.KeyF2)
	if _, ok := tt.AccessByRole(mygo.RoleTextField, "编辑评分"); ok {
		t.Fatal("Rating cell should not open text input on F2")
	}
}

func TestMultiCellSelectionVisualsCopyClearAndAll(t *testing.T) {
	table := week()
	tt := openTable(t, table, Props{Standalone: true})

	// 2x2 selection paints tinted fill and continuous 2pt outer blue border without an inner blue divider.
	clickCell(t, tt, "人月神话")
	tt.Key(mygo.Shift, mygo.KeyRight)
	tt.Key(mygo.Shift, mygo.KeyDown)
	tt.Frame()
	r0c1 := containingCell(t, tt, "人月神话").Bounds
	r1c2 := containingCell(t, tt, "2026-11-24").Bounds
	img := tt.Image()
	fillPx := img.RGBAAt(int(r0c1.X+r0c1.W-8), int(r0c1.Y+r0c1.H/2))
	if int(fillPx.B)-int(fillPx.R) <= 10 {
		t.Fatalf("expected blue tint inside multi-selected cell, got %v", fillPx)
	}
	topBorder := img.RGBAAt(int(r0c1.X+r0c1.W/2), int(r0c1.Y+1))
	rightBorder := img.RGBAAt(int(r1c2.X+r1c2.W-1), int(r1c2.Y+r1c2.H/2))
	if int(topBorder.B)-int(topBorder.R) <= 60 || int(rightBorder.B)-int(rightBorder.R) <= 60 {
		t.Fatalf("expected 2pt blue perimeter border, got top=%v right=%v", topBorder, rightBorder)
	}
	innerEdge := img.RGBAAt(int(r0c1.X+r0c1.W-1), int(r0c1.Y+r0c1.H/2))
	if int(innerEdge.B)-int(innerEdge.R) > 60 {
		t.Fatalf("unexpected strong blue border on shared interior edge: %v", innerEdge)
	}

	// Pressing inside a multi-cell selection holds rows and columns together (no tear),
	// and releasing collapses both atomically to the clicked cell.
	r1c1 := containingCell(t, tt, "深度工作").Bounds
	p := mygo.Point{X: r1c1.X + r1c1.W/2, Y: r1c1.Y + r1c1.H/2}
	tt.Press(p, 0)
	tt.Frame()
	if !containingCell(t, tt, "人月神话").Selected || !containingCell(t, tt, "2026-11-24").Selected || !containingCell(t, tt, "深度工作").Selected {
		t.Fatalf("pressing inside multi-cell selection tore or collapsed the block before release")
	}
	tt.Release(p)
	tt.Frame()
	if containingCell(t, tt, "人月神话").Selected || containingCell(t, tt, "2026-11-24").Selected || !containingCell(t, tt, "深度工作").Selected {
		t.Fatalf("releasing inside multi-cell selection did not collapse rows and columns")
	}

	// Cmd+C copies multi-cell selection as TSV; right-click "清空单元格" clears all selected cells.
	clickCell(t, tt, "人月神话")
	tt.Key(mygo.Shift, mygo.KeyRight)
	tt.Key(mygo.Shift, mygo.KeyDown)
	tt.Frame()
	tt.Key(mygo.Cmd, mygo.KeyC)
	tt.Frame()
	wantTSV := "人月神话\t2026-11-23\n深度工作\t2026-11-24"
	if got := tt.Clipboard(); got != wantTSV {
		t.Fatalf("Cmd+C TSV = %q, want %q", got, wantTSV)
	}
	tt.RightClickAt(mygo.Point{X: r0c1.X + r0c1.W/2, Y: r0c1.Y + r0c1.H/2})
	tt.Frame()
	if err := tt.ChooseMenuItem("清空单元格"); err != nil {
		t.Fatalf("choose 清空单元格: %v", err)
	}
	tt.Frame()
	if table.Cell("a", "书名") != nil || table.Cell("a", "日期") != nil || table.Cell("b", "书名") != nil || table.Cell("b", "日期") != nil {
		t.Fatalf("multi-cell clear missed cells: a=%+v b=%+v", table.Records[0].Values, table.Records[1].Values)
	}
	if table.Cell("a", "分钟") != 40 || table.Cell("c", "书名") != "沉思录" {
		t.Fatalf("multi-cell clear touched unselected cells: a=%+v c=%+v", table.Records[0].Values, table.Records[2].Values)
	}

	// Cmd+A excludes add-row and trailing "+" column, and Escape clears gutter checkbox selection.
	fresh := week()
	ftt := openTable(t, fresh, Props{Standalone: true})
	clickCell(t, ftt, "人月神话")
	ftt.Key(mygo.Cmd, mygo.KeyA)
	ftt.Frame()
	if !ftt.HasText("已选 3 条记录") {
		t.Fatalf("Cmd+A footer = %v, want 已选 3 条记录", ftt.Texts())
	}
	statusCell := containingCell(t, ftt, "专注").Bounds
	addColPx := ftt.Image().RGBAAt(int(statusCell.X+statusCell.W+12), int(statusCell.Y+statusCell.H/2))
	if int(addColPx.B)-int(addColPx.R) > 10 {
		t.Fatalf("trailing add-field column should not be highlighted on Cmd+A, got %v", addColPx)
	}
	press(ftt, mygo.KeyEscape)
	click(t, ftt, "选择记录 人月神话")
	if !ftt.HasText("已选 1 条记录") {
		t.Fatalf("gutter checkbox did not select row: %v", ftt.Texts())
	}
	press(ftt, mygo.KeyEscape)
	if ftt.HasText("已选 1 条记录") {
		t.Fatalf("Escape while gutter checkbox focused did not clear selection: %v", ftt.Texts())
	}

	// Grouped view Shift+Down and Cmd+A exclude group headers and add-row.
	grouped := week()
	grouped.Views = []View{{Name: "分组", Group: "状态"}}
	gtt := openTable(t, grouped, Props{Standalone: true})
	clickCell(t, gtt, "人月神话")
	gtt.Key(mygo.Shift, mygo.KeyDown)
	gtt.Frame()
	if !containingCell(t, gtt, "人月神话").Selected || !containingCell(t, gtt, "沉思录").Selected {
		t.Fatalf("grouped Shift+Down did not select across group header")
	}
	for _, n := range gtt.AccessAll() {
		if n.Role == mygo.RoleRow && n.Name == "平静" && n.Selected {
			t.Fatalf("grouped Shift+Down selected group header row: %+v", n)
		}
	}
	gtt.Key(mygo.Cmd, mygo.KeyC)
	gtt.Frame()
	if got := gtt.Clipboard(); got != "人月神话\n沉思录" {
		t.Fatalf("grouped Shift+Down Cmd+C = %q, want %q", got, "人月神话\n沉思录")
	}
	gtt.Key(mygo.Cmd, mygo.KeyA)
	gtt.Frame()
	if !gtt.HasText("已选 3 条记录") {
		t.Fatalf("grouped Cmd+A footer = %v, want 已选 3 条记录", gtt.Texts())
	}

	// Keys bubbling from an active cell text editor do not mutate table selection.
	clickCell(t, ftt, "人月神话")
	press(ftt, mygo.KeyF2)
	ftt.Key(mygo.Shift, mygo.KeyDown)
	ftt.Key(0, mygo.KeyDown)
	ftt.Frame()
	if containingCell(t, ftt, "深度工作").Selected {
		t.Fatalf("bubbled editor keys mutated table selection while editing")
	}
	press(ftt, mygo.KeyEscape)
	if containingCell(t, ftt, "深度工作").Selected || !containingCell(t, ftt, "人月神话").Selected {
		t.Fatalf("bubbled editor keys shifted selection away from edited cell")
	}
}

func TestDatabaseToolbarHoverZeroBindings(t *testing.T) {
	tt := openTable(t, week(), Props{Standalone: true})
	var pts []mygo.Point
	for _, name := range []string{"筛选", "排序", "分组", "搜索记录"} {
		if n, ok := tt.AccessNamed(name); ok {
			pts = append(pts, mygo.Point{X: n.Bounds.X + n.Bounds.W/2, Y: n.Bounds.Y + n.Bounds.H/2})
		}
	}
	if len(pts) < 3 {
		t.Fatalf("expected database toolbar toggle buttons, found %d", len(pts))
	}
	pts = append(pts, mygo.Point{X: 2, Y: 2})
	before := tt.Stats()
	for _, pt := range pts {
		tt.MoveTo(pt)
	}
	after := tt.Stats()
	if dBind, dMade, dArr := after.Bindings-before.Bindings, after.Made-before.Made, after.Arranged-before.Arranged; dBind != 0 || dMade != 0 || dArr != 0 {
		t.Fatalf("hovering database toolbar toggles ran bindings=%d made=%d arranged=%d, want 0", dBind, dMade, dArr)
	}
}
