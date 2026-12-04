package document

import (
	"bytes"
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func viewTester(draw func(*mygo.Context)) *mygo.Tester {
	return mygo.NewTester(func(c *mygo.Context) {
		mygo.Scroll(c).Fill().Children(func() { mygo.Column(c).FillWidth().Padding(12).Children(func() { draw(c) }) })
	}, 760, 660)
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
func center(r mygo.Rect) (float32, float32) { return r.X + r.W/2, r.Y + r.H/2 }
func drag(tt *mygo.Tester, from, to mygo.Rect, below bool) {
	x, y := center(from)
	tx, ty := center(to)
	if below {
		ty = to.Y + to.H*.8
	}
	tt.Press(x, y)
	tt.Move(x+5, y)
	tt.Move(tx, ty)
	tt.Release(tx, ty)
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
	tt := viewTester(func(c *mygo.Context) { blocks.View(c) })
	grip := bounds(t, tt, "移动「父项」")
	before := region(tt.Image(), grip)
	tt.Move(center(grip))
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
	backdrop := mygo.RGB(221, 234, 241)
	tt := viewTester(func(c *mygo.Context) {
		mygo.Column(c).FillWidth().Background(backdrop).Children(func() { block.View(c) })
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
	backdrop := mygo.RGB(248, 249, 250)
	tt := viewTester(func(c *mygo.Context) {
		mygo.Column(c).FillWidth().Background(backdrop).Gap(12).Children(func() {
			mygo.Button(c, "外部按钮")
			block.View(c)
		})
	})

	cell := bounds(t, tt, "第 2 行，第 1 列")
	// Clicking cell interior enters seamless inline editing immediately:
	// caret at end, no selection wash, no duplicate text node, no selection toolbar.
	tt.ClickAt(cell.X+cell.W/2, cell.Y+cell.H/2)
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
	tt.ClickAt(cell.X+3, cell.Y+cell.H/2)
	tt.Frame()
	if active, _ := tt.TextInputActive(); active {
		t.Fatal("clicking 8pt left edge should select cell, not open text input")
	}
	if sel, ok := table.Selection(); !ok || sel != (CellRange{1, 0, 1, 0}) {
		t.Fatalf("8pt left-edge selection = %+v, %v", sel, ok)
	}

	// Clicking outside the table exits editing.
	tt.ClickAt(cell.X+cell.W/2, cell.Y+cell.H/2)
	tt.Frame()
	click(t, tt, "外部按钮")
	if active, _ := tt.TextInputActive(); active {
		t.Fatal("clicking outside table did not exit cell editing")
	}

	// Viewport (reading editor / richtext.EditorBase) also supports caret-at-end and Tab stepping.
	vt := NewTable(1, 2)
	vt.At(0, 0).Blocks = Blocks{P("甲")}
	vt.At(0, 1).Blocks = Blocks{P("乙")}
	page := Page{Title: Plain("视口表格"), Blocks: Blocks{New(vt)}}
	prefs := ReadingPreferences{}
	vtt := viewTester(func(c *mygo.Context) { page.Viewport(c, &prefs).Fill() })
	vc := bounds(t, vtt, "第 1 行，第 1 列")
	vtt.ClickAt(vc.X+vc.W/2, vc.Y+vc.H/2)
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

func TestInlineActionsRichEditAndMath(t *testing.T) {
	var mentioned string
	var clicks int
	runs := RichText{{Text: "原文", Marks: Marks{Bold: true, Italic: true, Underline: true, Strike: true}}, {Text: " 查看 "}, {Object: DocLink{ID: "notes", Title: "记录"}}, {Text: " "}, {Object: Button{Label: "收藏", Action: FollowPage, Activate: func() { clicks++ }}}, {Text: " "}, {Text: "站点", Marks: Marks{Link: "https://quiet.md"}}, {Text: " "}, {Object: Equation(`\frac{x_1}{\sqrt{2}}`)}, {Text: " "}, {Object: Equation(`\unknown{x}`)}}
	page := Page{Title: Plain("记录页"), OpenDocument: func(id string) { mentioned = id }, Blocks: Blocks{Rich(runs...)}}
	tt := viewTester(func(c *mygo.Context) { page.View(c) })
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
	tt.ClickAt(x, y)
	tt.ClickAt(x, y)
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
	var tokens [][]mygo.Span
	look := preset.Light().Clone()
	look.ID, look.Mode = "typesetter", token.Dark
	look.Colors.Syntax.Keyword, look.Colors.Syntax.Comment = token.OKLCH(.7, .22, 150), token.RGB(115, 83, 64)
	tt := viewTester(func(c *mygo.Context) {
		theme.Scoped(c, look).Children(func() {
			block.View(c)
			tokens = highlightCode(theme.Current(c), code.Language, strings.Split(source, "\n"), mygo.RGB(20, 20, 20))
		})
	})
	tt.Move(center(bounds(t, tt, "代码块名称")))
	click(t, tt, "复制")
	if tt.Clipboard() != source {
		t.Fatalf("clipboard = %q", tt.Clipboard())
	}
	click(t, tt, "自动换行")
	if !code.Wrap {
		t.Fatal("wrap flag not applied")
	}
	comment := tokens[1][len(tokens[1])-1]
	if len(tokens[0]) < 2 || tokens[0][0].Color != theme.Color(look.Colors.Syntax.Keyword) || comment.Color != theme.Color(look.Colors.Syntax.Comment) || !comment.Italic {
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
	page := Page{Title: Plain("嵌入"), Embeds: &EmbedViews{Board: func(c *mygo.Context, e Embed) { board = e; mygo.Text(c, e.Source) }, Database: func(c *mygo.Context, e Embed) { db = e; mygo.Text(c, e.View) }}, Blocks: Blocks{New(timer), New(Board{Source: "a.excalidraw", Height: 40}), New(DataTable{Source: "reading.sqlite", Name: "书", View: "已读", Height: 40})}}
	tt := mygo.NewTesterWith(func(c *mygo.Context) { page.View(c) }, 640, 480, mygo.TesterOptions{Now: now})
	if !tt.HasText("03") || board.Source != "a.excalidraw" || db.View != "已读" {
		t.Fatal("timer or embed binding failed")
	}
	tt.Advance(3 * time.Second)
	if tt.HasText("03") || !tt.HasText("重新计时") {
		t.Fatal("countdown did not reach zero")
	}
	click(t, tt, "重新计时")
	if timer.End != tt.Now().Add(3*time.Second) {
		t.Fatal("timer restart failed")
	}
}
