package document

import (
	"bytes"
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func guardTester(t *testing.T, tt *mygo.Tester) *mygo.Tester {
	t.Helper()
	t.Cleanup(func() {
		defer tt.Close()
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
	})
	return tt
}

func viewTester(t *testing.T, draw func()) *mygo.Tester {
	t.Helper()
	return guardTester(t, mygo.NewTester(func() {
		mygo.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			mygo.Column().Style(style.Width(style.Fill), style.Padding(12)).Children(func() { draw() })
		})
	}, 760, 660))
}
func bounds(t *testing.T, tt *mygo.Tester, label string) mygo.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok || r.W <= 0 || r.H <= 0 {
		t.Fatalf("missing bounds for %q in %v", label, tt.Texts())
	}
	return r
}
func click(t *testing.T, tt *mygo.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}
func pt(x, y float32) mygo.Point            { return mygo.Point{X: x, Y: y} }
func center(r mygo.Rect) (float32, float32) { return r.X + r.W/2, r.Y + r.H/2 }
func centerPt(r mygo.Rect) mygo.Point       { return mygo.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }
func drag(tt *mygo.Tester, from, to mygo.Rect, below bool) {
	x, y := center(from)
	tx, ty := center(to)
	if below {
		ty = to.Y + to.H*.8
	}
	tt.Press(pt(x, y), 0)
	tt.MoveTo(pt(x+5, y))
	tt.MoveTo(pt(tx, ty))
	tt.Release(pt(tx, ty))
}
func region(img *image.RGBA, r mygo.Rect) []byte {
	var out []byte
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			p := img.RGBAAt(x, y)
			out = append(out, p.R, p.G, p.B, p.A)
		}
	}
	return out
}

func TestBlockHandlesFoldAndReorder(t *testing.T) {
	todo := &Todo{}
	parent := Line(Bullet{}, "父项", Line(Bullet{}, "子项"))
	heading := H(2, "评审")
	blocks := Blocks{heading, parent, Line(todo, "完成校对"), H(2, "后记"), P("最后一段")}
	tt := viewTester(t, func() { blocks.View() })
	grip := bounds(t, tt, "移动「父项」")
	before := region(tt.Image(), grip)
	tt.MoveTo(centerPt(grip))
	after := region(tt.Image(), grip)
	if bytes.Equal(before, after) {
		t.Error("hover did not paint the gutter handle")
	}
	click(t, tt, "折叠「父项」")
	if !parent.Folded || tt.HasText("子项") {
		t.Fatal("child still shown after folding its parent")
	}
	click(t, tt, "展开「父项」")
	click(t, tt, "折叠「评审」")
	if tt.HasText("父项") || !tt.HasText("后记") {
		t.Fatal("heading fold crossed its peer or left section visible")
	}
	click(t, tt, "展开「评审」")
	click(t, tt, "任务「完成校对」")
	if !todo.Done {
		t.Fatal("native checkbox did not update task")
	}
	last := blocks[4]
	drag(tt, bounds(t, tt, "移动「最后一段」"), bounds(t, tt, "评审"), false)
	if slices.Index(blocks, last) != 0 {
		t.Fatalf("handle drop failed: %v", tt.Texts())
	}
}

func TestMergedTableOperations(t *testing.T) {
	table := NewTable(3, 3)
	task := Line(&Todo{Done: true}, "验收")
	table.At(0, 0).Blocks = Blocks{P("标题")}
	table.At(0, 1).Blocks = Blocks{task}
	table.At(1, 0).Blocks = Blocks{New(Quote{}, P("原文"))}
	if !table.Merge(1, 1, 0, 0) {
		t.Fatal("merge failed")
	}
	owner := table.At(1, 1)
	if len(owner.Blocks) != 3 || owner.Blocks[1] != task || table.At(0, 0) != owner {
		t.Fatalf("merge lost ordered block structure: %+v", owner)
	}
	table.Select(1, 1, 2, 2)
	sel, _ := table.Selection()
	if sel != (CellRange{0, 0, 2, 2}) {
		t.Fatalf("range through merge: %+v", sel)
	}
	table.InsertRow(1)
	table.InsertColumn(1)
	if owner.Bounds() != (CellRange{0, 0, 2, 2}) || table.At(2, 2) != owner {
		t.Fatal("merge did not grow across inserted tracks")
	}
	table.DeleteRow(0)
	table.DeleteColumn(0)
	if owner.Bounds() != (CellRange{0, 0, 1, 1}) || owner.Blocks[1] != task {
		t.Fatal("deleting merge origin lost its data")
	}
	if !table.Split(1, 1) || table.At(0, 0) != owner || table.At(1, 1) == owner || table.At(1, 1).Blocks[0].Text.String() != "" {
		t.Fatal("split failed to recreate independent empty cells")
	}
	if table.Merge(-1, 0, 0, 1) || table.InsertColumn(99) || NewTable(1, 1).DeleteRow(0) {
		t.Fatal("out-of-bounds operation mutated table")
	}
}

func TestTableNativeSelectionEditingAndGeometry(t *testing.T) {
	table := NewTable(3, 3)
	table.HeaderRows = 1
	for i, s := range []string{"项目", "状态", "说明"} {
		table.At(0, i).Blocks = Blocks{P(s)}
	}
	table.At(1, 0).Blocks = Blocks{P("样例")}
	table.At(2, 1).Blocks = Blocks{P("报告")}
	block := New(table)
	backdrop := style.RGB(221, 234, 241)
	tt := viewTester(t, func() {
		mygo.Column().Style(style.Width(style.Fill), style.Background(backdrop)).Children(func() { block.View() })
	})
	a, b := "第 2 行，第 1 列", "第 3 行，第 2 列"
	ra, rb := bounds(t, tt, a), bounds(t, tt, b)
	if got := tt.Image().RGBAAt(int(ra.X+4), int(ra.Y+4)); got.R != backdrop.R || got.G != backdrop.G || got.B != backdrop.B {
		t.Fatalf("plain table cell covers its host background: got %v, want %v", got, backdrop)
	}
	drag(tt, ra, rb, false)
	sel, ok := table.Selection()
	if !ok || sel != (CellRange{1, 0, 2, 1}) {
		t.Fatalf("pointer selection = %+v, %v; starting cells %+v %+v, current cells %+v %+v", sel, ok, ra, rb, bounds(t, tt, a), bounds(t, tt, b))
	}
	click(t, tt, "合并")
	merged := bounds(t, tt, a)
	if _, covered := tt.Find(b); covered || merged.W < ra.W*1.8 || merged.H < ra.H*1.6 {
		t.Fatalf("merged cells still independent: before %+v, after %+v, covered %t", ra, merged, covered)
	}
	click(t, tt, "拆分")
	click(t, tt, a)
	tt.Key(0, mygo.KeyEnter)
	if active, _ := tt.TextInputActive(); !active {
		t.Fatalf("Enter did not focus the editor %v", tt.Texts())
	}
	tt.Command("selectAll")
	tt.Type("已验收")
	tt.Key(0, mygo.KeyEscape)
	if got := table.At(1, 0).Blocks[0].Text.String(); got != "已验收" {
		t.Fatalf("edited cell = %q", got)
	}
	if got := table.At(1, 0).Blocks[1].Text.String(); got != "报告" {
		t.Fatalf("editing first paragraph overwrote the next: %q", got)
	}
	tt.Key(mygo.Shift, mygo.KeyRight)
	sel, _ = table.Selection()
	if sel.Right != 1 {
		t.Errorf("keyboard range = %+v", sel)
	}
	click(t, tt, "加行")
	click(t, tt, "加列")
	if table.Rows() != 4 || table.Columns() != 4 {
		t.Errorf("table dimensions %d × %d", table.Rows(), table.Columns())
	}
}

func TestQuietTableInlineEditingAndCellSelection(t *testing.T) {
	table := NewTable(2, 2)
	table.HeaderRows = 1
	table.At(0, 0).Blocks = Blocks{P("阶段")}
	table.At(0, 1).Blocks = Blocks{P("状态")}
	table.At(1, 0).Blocks = Blocks{P("设计")}
	table.At(1, 1).Blocks = Blocks{P("进行中")}
	block := New(table)
	backdrop := style.RGB(248, 249, 250)
	tt := viewTester(t, func() {
		mygo.Column().Style(style.Width(style.Fill), style.Background(backdrop), style.Gap(12)).Children(func() {
			mygo.Button("外部按钮")
			block.View()
		})
	})

	cell := bounds(t, tt, "第 2 行，第 1 列")
	// Clicking cell interior enters seamless inline editing immediately:
	// caret at end, no selection wash, no duplicate text node, no selection toolbar.
	tt.ClickAt(pt(cell.X+cell.W/2, cell.Y+cell.H/2))
	tt.Frame()
	if active, _ := tt.TextInputActive(); !active {
		t.Fatal("clicking cell interior did not activate inline text input")
	}
	if _, selected := table.Selection(); selected {
		t.Fatal("cell should not be in range selection while editing")
	}
	if got := tt.Image().RGBAAt(int(cell.X+cell.W-4), int(cell.Y+4)); got.R != backdrop.R || got.G != backdrop.G || got.B != backdrop.B {
		t.Fatalf("editing cell painted selection tint or box over backdrop: got %v, want %v", got, backdrop)
	}
	tt.Type("稿")
	if got := table.At(1, 0).Blocks[0].Text.String(); got != "设计稿" {
		t.Fatalf("inline caret-at-end edit = %q, want 设计稿", got)
	}

	// Tab steps forward to next cell, and past the last cell appends a new row.
	tt.Key(0, mygo.KeyTab)
	tt.Frame()
	tt.Type("！")
	if got := table.At(1, 1).Blocks[0].Text.String(); got != "进行中！" {
		t.Fatalf("Tab step to (1,1) = %q, want 进行中！", got)
	}
	tt.Key(0, mygo.KeyTab)
	tt.Frame()
	if table.Rows() != 3 {
		t.Fatalf("Tab at last cell did not append row: rows = %d", table.Rows())
	}
	tt.Type("开发")
	if got := table.At(2, 0).Blocks[0].Text.String(); got != "开发" {
		t.Fatalf("new row first cell = %q, want 开发", got)
	}
	tt.Key(mygo.Shift, mygo.KeyTab)
	tt.Frame()
	tt.Type("2")
	if got := table.At(1, 1).Blocks[0].Text.String(); got != "进行中！2" {
		t.Fatalf("Shift+Tab step back = %q, want 进行中！2", got)
	}

	// Escape exits editing into single-cell selection and focuses the grid;
	// Backspace clears the cell; typing replaces and re-enters edit mode.
	tt.Key(0, mygo.KeyEscape)
	tt.Frame()
	if active, _ := tt.TextInputActive(); active {
		t.Fatal("Escape did not exit inline edit")
	}
	if sel, ok := table.Selection(); !ok || sel != (CellRange{1, 1, 1, 1}) {
		t.Fatalf("selection after Escape = %+v, %v", sel, ok)
	}
	tt.Key(0, mygo.KeyBackspace)
	tt.Frame()
	if got := table.At(1, 1).Blocks[0].Text.String(); got != "" {
		t.Fatalf("Backspace did not clear selected cell: %q", got)
	}
	tt.Type("已完成")
	tt.Frame()
	if got := table.At(1, 1).Blocks[0].Text.String(); got != "已完成" {
		t.Fatalf("typing on selected cell = %q, want 已完成", got)
	}

	// Clicking within the 8pt left edge selects that single cell without editing.
	tt.ClickAt(pt(cell.X+3, cell.Y+cell.H/2))
	tt.Frame()
	if active, _ := tt.TextInputActive(); active {
		t.Fatal("clicking 8pt left edge should select cell, not open text input")
	}
	if sel, ok := table.Selection(); !ok || sel != (CellRange{1, 0, 1, 0}) {
		t.Fatalf("8pt left-edge selection = %+v, %v", sel, ok)
	}

	// Clicking outside the table exits editing.
	tt.ClickAt(pt(cell.X+cell.W/2, cell.Y+cell.H/2))
	tt.Frame()
	click(t, tt, "外部按钮")
	if active, _ := tt.TextInputActive(); active {
		t.Fatal("clicking outside table did not exit cell editing")
	}

	// Viewport (reading mode) also supports caret-at-end and Tab stepping in table cells.
	vt := NewTable(1, 2)
	vt.At(0, 0).Blocks = Blocks{P("甲")}
	vt.At(0, 1).Blocks = Blocks{P("乙")}
	page := Page{Title: Plain("视口表格"), Blocks: Blocks{New(vt)}}
	prefs := ReadingPreferences{}
	vtt := viewTester(t, func() { page.Viewport(&prefs).Style(style.Width(style.Fill), style.Height(style.Fill)) })
	vc := bounds(t, vtt, "第 1 行，第 1 列")
	vtt.ClickAt(pt(vc.X+vc.W/2, vc.Y+vc.H/2))
	vtt.Frame()
	vtt.Type("1")
	vtt.Key(0, mygo.KeyTab)
	vtt.Frame()
	vtt.Type("2")
	vtt.Key(0, mygo.KeyTab)
	vtt.Frame()
	vtt.Type("丙")
	if vt.Rows() != 2 || vt.At(0, 0).Blocks[0].Text.String() != "甲1" || vt.At(0, 1).Blocks[0].Text.String() != "乙2" || vt.At(1, 0).Blocks[0].Text.String() != "丙" {
		t.Fatalf("viewport table edits = (%d rows) %q / %q / %q", vt.Rows(), vt.At(0, 0).Blocks[0].Text.String(), vt.At(0, 1).Blocks[0].Text.String(), vt.At(1, 0).Blocks[0].Text.String())
	}
}

func TestTableMultiCellDragEditEdgeBarsAndDelete(t *testing.T) {
	table := NewTable(3, 3)
	table.HeaderRows = 1
	for i, name := range []string{"项目", "状态", "说明"} {
		table.At(0, i).Blocks = Blocks{P(name)}
	}
	table.At(1, 0).Blocks = Blocks{P("样例")}
	table.At(1, 1).Blocks = Blocks{P("进行中")}
	table.At(2, 1).Blocks = Blocks{P("报告")}
	block := New(table)
	backdrop := style.RGB(248, 249, 250)
	tt := viewTester(t, func() {
		mygo.Column().Style(style.Width(style.Fill), style.Background(backdrop)).Children(func() { block.View() })
	})

	// 1. Dragging past the table boundary clamps to the nearest cell instead of dropping selection.
	r10 := bounds(t, tt, "第 2 行，第 1 列")
	r22 := bounds(t, tt, "第 3 行，第 3 列")
	start := centerPt(r10)
	outside := pt(r22.X+r22.W+120, r22.Y+r22.H+120)
	tt.Press(start, 0)
	tt.MoveTo(pt(start.X+8, start.Y))
	tt.MoveTo(outside)
	tt.Release(outside)
	tt.Frame()
	if sel, ok := table.Selection(); !ok || sel != (CellRange{1, 0, 2, 2}) {
		t.Fatalf("clamped out-of-bounds drag = %+v, %v; want {1 0 2 2}", sel, ok)
	}
	tt.Key(mygo.Cmd, mygo.KeyC)
	tt.Frame()
	if got, want := tt.Clipboard(), "样例\t进行中\t\n\t报告\t"; got != want {
		t.Fatalf("table Cmd+C TSV = %q, want %q", got, want)
	}

	// 2. Dragging directly out of an actively editing cell switches into multi-cell selection.
	r11 := bounds(t, tt, "第 2 行，第 2 列")
	tt.ClickAt(centerPt(r10))
	tt.Frame()
	if active, _ := tt.TextInputActive(); !active {
		t.Fatal("clicking cell interior did not enter edit mode")
	}
	tt.Press(centerPt(r10), 0)
	tt.MoveTo(centerPt(r11))
	tt.Release(centerPt(r11))
	tt.Frame()
	if active, _ := tt.TextInputActive(); active {
		t.Fatal("dragging out of editing cell left text input active")
	}
	if sel, ok := table.Selection(); !ok || sel != (CellRange{1, 0, 1, 1}) {
		t.Fatalf("drag from editing cell = %+v, %v; want {1 0 1 1}", sel, ok)
	}

	// 3. Shift+Click on the 8pt left edge extends the range.
	r00 := bounds(t, tt, "第 1 行，第 1 列")
	tt.ClickAt(pt(r00.X+3, r00.Y+r00.H/2))
	tt.Frame()
	pEdge := pt(r11.X+3, r11.Y+r11.H/2)
	tt.Press(pEdge, mygo.Shift)
	tt.Release(pEdge)
	tt.Frame()
	if sel, ok := table.Selection(); !ok || sel != (CellRange{0, 0, 1, 1}) {
		t.Fatalf("8pt left-edge Shift+Click = %+v, %v; want {0 0 1 1}", sel, ok)
	}

	// 4. Column bar drag sweep and row bar Shift+Click select full tracks, and outer corner fill respects table radius.
	col1 := bounds(t, tt, "选择第 1 列")
	col2 := bounds(t, tt, "选择第 2 列")
	tt.Press(centerPt(col1), 0)
	tt.MoveTo(centerPt(col2))
	tt.Release(centerPt(col2))
	tt.Frame()
	if sel, ok := table.Selection(); !ok || sel != (CellRange{0, 0, 2, 1}) {
		t.Fatalf("column bar drag = %+v, %v; want {0 0 2 1}", sel, ok)
	}
	row1 := bounds(t, tt, "选择第 1 行")
	row3 := bounds(t, tt, "选择第 3 行")
	tt.ClickAt(centerPt(row1))
	tt.Frame()
	tt.Press(centerPt(row3), mygo.Shift)
	tt.Release(centerPt(row3))
	tt.Frame()
	if sel, ok := table.Selection(); !ok || sel != (CellRange{0, 0, 2, 2}) {
		t.Fatalf("row bar Shift+Click = %+v, %v; want {0 0 2 2}", sel, ok)
	}
	img := tt.Image()
	cornerPx := img.RGBAAt(int(r00.X), int(r00.Y))
	innerPx := img.RGBAAt(int(r00.X+6), int(r00.Y+6))
	if int(cornerPx.B)-int(cornerPx.R) > 15 || int(innerPx.B)-int(innerPx.R) <= 15 {
		t.Fatalf("expected rounded selection corner: corner=%v inner=%v", cornerPx, innerPx)
	}

	// 5. Toolbar 删行 / 删列 deletes all selected tracks (preserving at least 1).
	row2 := bounds(t, tt, "选择第 2 行")
	tt.Press(centerPt(row2), 0)
	tt.MoveTo(centerPt(row3))
	tt.Release(centerPt(row3))
	tt.Frame()
	click(t, tt, "删行")
	tt.Frame()
	if table.Rows() != 1 {
		t.Fatalf("multi-row delete left %d rows, want 1", table.Rows())
	}
	col3 := bounds(t, tt, "选择第 3 列")
	tt.Press(centerPt(col1), 0)
	tt.MoveTo(centerPt(col3))
	tt.Release(centerPt(col3))
	tt.Frame()
	click(t, tt, "删列")
	tt.Frame()
	if table.Columns() != 1 {
		t.Fatalf("all-column delete left %d columns, want 1", table.Columns())
	}

	// 6. Viewport (reading mode) also supports dragging out of an editing cell into multi-cell selection.
	vt := NewTable(2, 2)
	vt.At(0, 0).Blocks = Blocks{P("甲")}
	vt.At(0, 1).Blocks = Blocks{P("乙")}
	page := Page{Title: Plain("视口拖拽"), Blocks: Blocks{New(vt)}}
	prefs := ReadingPreferences{}
	vtt := viewTester(t, func() { page.Viewport(&prefs).Style(style.Width(style.Fill), style.Height(style.Fill)) })
	vc0 := bounds(t, vtt, "第 1 行，第 1 列")
	vc1 := bounds(t, vtt, "第 1 行，第 2 列")
	vtt.ClickAt(centerPt(vc0))
	vtt.Frame()
	vtt.Press(centerPt(vc0), 0)
	vtt.MoveTo(centerPt(vc1))
	vtt.Release(centerPt(vc1))
	vtt.Frame()
	if sel, ok := vt.Selection(); !ok || sel != (CellRange{0, 0, 0, 1}) {
		t.Fatalf("viewport drag from editing cell = %+v, %v; want {0 0 0 1}", sel, ok)
	}
}

func TestInlineActionsRichEditAndMath(t *testing.T) {
	var mentioned string
	var clicks int
	runs := RichText{{Text: "原文", Marks: Marks{Bold: true, Italic: true, Underline: true, Strike: true}}, {Text: " 查看 "}, {Object: DocLink{ID: "notes", Title: "记录"}}, {Text: " "}, {Object: Button{Label: "收藏", Action: FollowPage, Activate: func() { clicks++ }}}, {Text: " "}, {Text: "站点", Marks: Marks{Link: "https://quiet.md"}}, {Text: " "}, {Object: Equation(`\frac{x_1}{\sqrt{2}}`)}, {Text: " "}, {Object: Equation(`\unknown{x}`)}}
	page := Page{Title: Plain("记录页"), OpenDocument: func(id string) { mentioned = id }, Blocks: Blocks{Rich(runs...)}}
	tt := viewTester(t, func() { page.View() })
	click(t, tt, "@记录")
	click(t, tt, "收藏")
	click(t, tt, "站点")
	if mentioned != "notes" || clicks != 1 || !slices.Equal(tt.OpenedURLs(), []string{"https://quiet.md"}) {
		t.Fatalf("inline activation = %q %d %v", mentioned, clicks, tt.OpenedURLs())
	}
	if !tt.HasText("\uFFFC") || !tt.HasText(`\unknown{x}`) {
		t.Fatal("expected native math object and legible unsupported source")
	}
	x, y := center(bounds(t, tt, "原文"))
	tt.ClickAt(pt(x, y))
	tt.ClickAt(pt(x, y))
	tt.Command("selectAll")
	tt.Type("改稿")
	tt.Key(0, mygo.KeyEscape)
	if runs[0].Text != "改稿" || !runs[0].Marks.Bold || runs[2].Object.(DocLink).ID != "notes" {
		t.Fatalf("run edit affected neighbor or marks: %+v", runs)
	}
}

func TestCodeCopyAndWrap(t *testing.T) {
	source := "def 示例():\n    # 注释\n    return \"完成\"\n"
	code := &Code{Caption: "例.py", Language: "python", Source: source}
	block := New(code)
	var tokens [][]codeSpan
	look := preset.Light().Clone()
	look.ID, look.Mode = "typesetter", token.Dark
	look.Colors.Syntax.Keyword, look.Colors.Syntax.Comment = token.OKLCH(.7, .22, 150), token.RGB(115, 83, 64)
	tt := viewTester(t, func() {
		theme.Scoped(look).Children(func() {
			block.View()
			tokens = highlightCodeSpans(mygo.Untrack(theme.Current), code.Language, strings.Split(source, "\n"), style.RGB(20, 20, 20))
		})
	})
	tt.MoveTo(centerPt(bounds(t, tt, "代码块名称")))
	click(t, tt, "复制")
	if tt.Clipboard() != source {
		t.Fatalf("clipboard = %q", tt.Clipboard())
	}
	click(t, tt, "自动换行")
	if !code.Wrap {
		t.Fatal("wrap flag not applied")
	}
	comment := tokens[1][len(tokens[1])-1]
	if len(tokens[0]) < 2 || tokens[0][0].color != theme.Color(look.Colors.Syntax.Keyword) || comment.color != theme.Color(look.Colors.Syntax.Comment) || !comment.italic {
		t.Fatalf("code spans did not use the scoped keyword and comment styles: %+v", tokens)
	}
	click(t, tt, "代码内容")
	tt.Command("selectAll")
	tt.Type("flowchart LR\nA --> B")
	tt.Key(0, mygo.KeyEscape)
	if !strings.HasPrefix(code.Source, "flowchart") {
		t.Fatalf("source = %s", code.Source)
	}
}

func TestCountdownAndReferenceBuilders(t *testing.T) {
	now := time.Unix(1700000000, 0)
	timer := &Countdown{Duration: 3 * time.Second, End: now.Add(3 * time.Second)}
	var board, db Embed
	var ctx *mygo.Context
	page := Page{Title: Plain("嵌入"), Embeds: &EmbedViews{Board: func(e Embed) { board = e; mygo.Text(e.Source) }, Database: func(e Embed) { db = e; mygo.Text(e.View) }}, Blocks: Blocks{New(timer), New(Board{Source: "a.excalidraw", Height: 40}), New(DataTable{Source: "reading.sqlite", Name: "书", View: "已读", Height: 40})}}
	tt := guardTester(t, mygo.NewTesterWith(func() { ctx = mygo.Current(); page.View() }, 640, 480, mygo.TesterOptions{Now: now}))
	if !tt.HasText("03") || board.Source != "a.excalidraw" || db.View != "已读" {
		t.Fatal("timer or embed binding failed")
	}
	tt.Advance(3 * time.Second)
	if tt.HasText("03") || !tt.HasText("重新计时") {
		t.Fatal("countdown did not reach zero")
	}
	restartedAt := ctx.Now()
	click(t, tt, "重新计时")
	if timer.End != restartedAt.Add(3*time.Second) || !tt.HasText("03") {
		t.Fatalf("timer restart failed: end=%v want=%v", timer.End, restartedAt.Add(3*time.Second))
	}
}

func TestTableCursorMoveBudgetAndGridA11y(t *testing.T) {
	table := NewTable(5, 5)
	for r := range 5 {
		for c := range 5 {
			table.At(r, c).Blocks = Blocks{P("v")}
		}
	}
	block := New(table)
	tt := viewTester(t, func() { block.View() })

	// Tab lands on RoleGrid, not individual cells (cells are TabStop(false)).
	table.Select(1, 1, 1, 1)
	tt.Frame()
	cellEdge := bounds(t, tt, "第 2 行，第 2 列")
	tt.ClickAt(pt(cellEdge.X+3, cellEdge.Y+cellEdge.H/2))
	tt.Frame()
	if !tt.Focused("文档表格") {
		t.Fatal("grid did not receive focus on cell selection")
	}

	// O(1) bindings when moving cursor across a 25-cell table.
	before := tt.Stats()
	tt.Key(0, mygo.KeyRight)
	tt.Frame()
	after := tt.Stats()
	if made := after.Made - before.Made; made != 0 {
		t.Errorf("table cursor KeyRight made %d nodes, want 0", made)
	}
	if bindings := after.Bindings - before.Bindings; bindings > 10 {
		t.Errorf("table cursor KeyRight ran %d bindings on 5x5 grid, want <= 10 (O(1))", bindings)
	}
	if sel, ok := table.Selection(); !ok || sel != (CellRange{1, 2, 1, 2}) {
		t.Fatalf("cursor selection = %+v, %v, want {1 2 1 2}", sel, ok)
	}

	// Hovering an axis button runs zero reactive bindings.
	colBar := bounds(t, tt, "选择第 1 列")
	beforeHover := tt.Stats()
	tt.MoveTo(centerPt(colBar))
	tt.Frame()
	afterHover := tt.Stats()
	if bindings := afterHover.Bindings - beforeHover.Bindings; bindings != 0 {
		t.Errorf("hovering axis button ran %d bindings, want 0", bindings)
	}

	// Inserting/deleting rows and columns updates RoleGrid RowCount/ColumnCount
	// and cell RowIndex/ColumnIndex reactively.
	table.InsertRow(0)
	table.InsertColumn(0)
	tt.Frame()
	gridNode, ok := tt.AccessByRole(mygo.RoleGrid, "文档表格")
	if !ok || gridNode.RowCount != 6 || gridNode.ColumnCount != 6 {
		t.Fatalf("grid a11y dims after insert = %+v (ok=%v), want 6x6", gridNode, ok)
	}
	shifted, ok := tt.AccessByRole(mygo.RoleCell, "第 3 行，第 4 列")
	if !ok || shifted.RowIndex != 3 || shifted.ColumnIndex != 4 {
		t.Fatalf("shifted cell a11y coords = %+v (ok=%v), want row=3 col=4", shifted, ok)
	}
	table.DeleteRow(0)
	table.DeleteColumn(0)
	tt.Frame()
	gridNode, ok = tt.AccessByRole(mygo.RoleGrid, "文档表格")
	if !ok || gridNode.RowCount != 5 || gridNode.ColumnCount != 5 {
		t.Fatalf("grid a11y dims after delete = %+v (ok=%v), want 5x5", gridNode, ok)
	}
}
