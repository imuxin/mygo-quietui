package database

import (
	"slices"
	"strings"
	"testing"

	mygo "github.com/egoist/mygo/ui"
)

func week() *Table {
	return &Table{Name: "本周阅读", Fields: []Field{{Name: "书名", Kind: Text}, {Name: "日期", Kind: Date}, {Name: "分钟", Kind: Number}, {Name: "状态", Kind: SingleSelect, Options: []Option{{"专注", 0}, {"平静", 1}, {"疲惫", 2}}}}, Records: []Record{
		{ID: "a", Values: map[string]any{"书名": "人月神话", "日期": "2026-11-23", "分钟": 40, "状态": "专注"}},
		{ID: "b", Values: map[string]any{"书名": "深度工作", "日期": "2026-11-24", "分钟": 25, "状态": "疲惫"}},
		{ID: "c", Values: map[string]any{"书名": "沉思录", "日期": "2026-11-25", "分钟": 15, "状态": "平静"}},
	}}
}
func openTable(table *Table, props Props) *mygo.Tester {
	tt := mygo.NewTester(func(c *mygo.Context) { mygo.Column(c).Fill().Children(func() { Block(c, table, props) }) }, 1140, 620)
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
	tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
	tt.Frame()
}
func TestGridEditSelectionAndDetails(t *testing.T) {
	table := week()
	tt := openTable(table, Props{Standalone: true})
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
func TestViewSettingsFilterSortFreezeAndAdd(t *testing.T) {
	table := week()
	table.Views = []View{{Name: "全部"}, {Name: "专注阅读", Group: "状态", Filters: []Filter{{Field: "状态", Op: Equals, Value: "专注"}}}}
	tt := openTable(table, Props{Standalone: true})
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
	click(t, tt, "切换视图")
	click(t, tt, "专注阅读")
	if !tt.HasText("1 / 3 条记录") {
		t.Fatalf("switch: %q", tt.Texts())
	}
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
	tt := openTable(nil, Props{})
	if !tt.HasText("暂无记录") {
		t.Fatal(tt.Texts())
	}
	click(t, tt, "全屏")
	click(t, tt, "新增字段")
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
	tt := openTable(table, Props{Standalone: true})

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
	tt.ClickAt(star.Bounds.X+star.Bounds.W+40, star.Bounds.Y+star.Bounds.H/2)
	tt.Frame()
	press(tt, mygo.KeyF2)
	if _, ok := tt.AccessByRole(mygo.RoleTextField, "编辑评分"); ok {
		t.Fatal("Rating cell should not open text input on F2")
	}
}
