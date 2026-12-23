package engine_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
	d "github.com/imuxin/mygo-quietui/document"
	"github.com/imuxin/mygo-quietui/engine"
	"github.com/imuxin/mygo-quietui/engine/sample"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func TestMarkdown(t *testing.T) {
	raw := "---\ntags: [log]\n---\n# 一 *Two*\n\n**bold** and [link](https://quiet.md) with $x^2$\n\n- [x] ok\n  - item\n\n> [!TIP]\n> 说明\n\n|task|result|\n|---|---|\n|[ ] test<br>[x] ok|~~done~~|\n\n## 一 Two\n"
	f, err := engine.Decode("笔记.MDX", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	heads := f.Page.Headings()
	if f.Page.Title.String() != "笔记" || len(heads) != 2 || heads[1].Anchor != "一-two-1" || heads[1].Level != 2 {
		t.Fatalf("headings %v", heads)
	}
	blocks := f.Page.Blocks
	if len(blocks) != 6 {
		t.Fatalf("blocks: %d", len(blocks))
	}
	runs := blocks[1].Text
	if !runs[0].Marks.Bold || runs[2].Marks.Link != "https://quiet.md" || runs[len(runs)-1].Object != d.Equation("x^2") {
		t.Fatalf("runs %+v", runs)
	}
	if todo, ok := blocks[2].Content.(*d.Todo); !ok || !todo.Done || len(blocks[2].Children) != 1 {
		t.Fatal("nested task lost")
	}
	if _, ok := blocks[3].Content.(d.Callout); !ok {
		t.Fatalf("alert: %T %q", blocks[3].Content, blocks[3].Children[0].Text.String())
	}
	table := blocks[4].Content.(*d.Table)
	if table.HeaderRows != 1 || table.Rows() != 2 || len(table.At(1, 0).Blocks) != 2 || !table.At(1, 1).Blocks[0].Text[0].Marks.Strike {
		t.Fatal("table lost task or strikethrough")
	}
}
func TestDecode(t *testing.T) {
	for _, name := range []string{"notes.md", "field.xml", "supplies.sqlite", "route.excalidraw"} {
		t.Run(name, func(t *testing.T) {
			f, err := sample.Load(name)
			if err != nil {
				t.Fatal(err)
			}
			switch f.Kind {
			case engine.Database:
				if len(f.Tables) != 1 || len(f.Tables[0].Records) != 5 || len(f.Tables[0].Views) != 2 || f.Tables[0].Records[0].Values["5"] != true {
					t.Fatal("incorrect SQLite metadata or values")
				}
			case engine.Board:
				scene := f.Board.Snapshot()
				if len(scene) != 8 || scene[6].Start != "a" || scene[6].End != "b" {
					t.Fatal("missing arrow bindings")
				}
			default:
				if f.Page == nil || len(f.Page.Headings()) < 4 {
					t.Fatal("missing body or headings")
				}
			}
			tt := mygo.NewTester(func() { theme.ApplyThemes(preset.Light(), preset.Dark()); f.View() }, 1140, 1100)
			t.Cleanup(tt.Close)
			tt.SetDark(true)
			if f.Page != nil {
				if _, ok := tt.AccessByRole(mygo.RoleImage, "Mermaid"); !ok {
					t.Fatal("diagram failed to render")
				}
				if err := tt.Click("查看源码"); err != nil {
					t.Fatal(err)
				}
				if err := tt.Click("预览图表"); err != nil {
					t.Fatal(err)
				}
			}
			diagnostics(t, tt)
		})
	}
}
func diagnostics(t *testing.T, tt *mygo.Tester) {
	t.Helper()
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects())+len(tt.StoreWrites())+len(tt.DisposedMemos()) > 0 {
		t.Fatalf("diagnostics: %v %v %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects(), tt.StoreWrites(), tt.DisposedMemos())
	}
}
func TestCatalogue(t *testing.T) {
	page := engine.ParseMarkdown("# First\n\n## Section\n\n" + strings.Repeat("Paragraph\n\n", 22) + "# Last\n\n" + strings.Repeat("Appendix\n\n", 20))
	scroll := mygo.NewScrollState()
	tt := mygo.NewTester(func() {
		theme.Apply(preset.Light())
		page.Reader(d.ReaderOptions{Scroll: scroll, Outline: d.OutlineLeft})
	}, 1100, 540)
	t.Cleanup(tt.Close)
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
	}
	tt.Frame()
	click("折叠 First")
	if _, ok := tt.AccessByRole(mygo.RoleLink, "Section"); ok {
		t.Fatal("collapsed heading visible in catalogue")
	}
	click("展开 First")
	click("Last")
	if scroll.Y() < 400 {
		t.Fatalf("jump did not scroll: %.1f", scroll.Y())
	}
	if n, ok := tt.AccessByRole(mygo.RoleLink, "Last"); !ok || !n.Selected {
		t.Fatal("active heading did not follow scroll")
	}
	click("收起目录")
	click("展开目录")
	tt.Resize(540, 600)
	tt.Frame()
	click("展开目录")
	click("First")
	if scroll.Y() > 80 {
		t.Fatalf("floating jump to first: %f", scroll.Y())
	}
	if _, ok := tt.AccessByRole(mygo.RoleGroup, "文档大纲"); ok {
		t.Fatal("floating outline stayed open")
	}
	diagnostics(t, tt)
}
func TestFormatsAndErrors(t *testing.T) {
	for name, data := range map[string]string{"x.xml": "<p>", "x.sqlite": "text", "x.excalidraw": "{}", "x.md": string([]byte{0xff})} {
		if _, err := engine.Decode(name, []byte(data)); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := engine.Decode("file.txt", nil); !errors.Is(err, engine.ErrUnsupported) {
		t.Fatal(err)
	}
	f, err := engine.Decode("a.xml", []byte(`<title>一 <b>二</b></title><h9>深</h9><table><tr><th>A</th><th>B</th></tr><tr><td colspan="2"><p>merged</p></td></tr></table><whiteboard>{"elements":[]}</whiteboard>`))
	if err != nil {
		t.Fatal(err)
	}
	tbl := f.Page.Blocks[1].Content.(*d.Table)
	if !f.Page.Title[1].Marks.Bold || f.Page.Headings()[0].Level != 9 || tbl.At(1, 0) != tbl.At(1, 1) || f.Page.Embeds.Board == nil {
		t.Fatal("missing XML content")
	}
	html, err := engine.Decode("a.htm", []byte("<title>Page</title><script>hidden</script><h2>Section</h2><p>one <b>two</b>"))
	if err != nil || len(html.Page.Blocks) != 2 || html.Page.Blocks[1].Text.String() != "one two" {
		t.Fatalf("HTML %v %v", html, err)
	}
	base, err := engine.Decode("a.base", []byte("views:\n  - type: table\n    name: Tasks\n    order: [file.name, note.status]"))
	if err != nil || base.Tables[0].Fields[1].Name != "status" {
		t.Fatal("base", err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "file.md")
	if err := os.WriteFile(path, []byte("![x](../other.png)"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Open(path, engine.Options{ReadAsset: func(string) ([]byte, error) { t.Fatal("escaped asset root"); return nil, nil }}); err != nil {
		t.Fatal(err)
	}
}

func TestInlineTOCAndFoldedSection(t *testing.T) {
	f, err := engine.Decode("a.xml", []byte(`<title>Page</title><p>[Toc]</p><h2 folded="true">Parent</h2><h4>Child</h4><p>hidden body</p><p><code>[TOC]</code></p>`))
	if err != nil {
		t.Fatal(err)
	}
	tt := mygo.NewTester(func() { theme.Apply(preset.Light()); f.View(d.ReaderOptions{Outline: d.OutlineOff}) }, 920, 640)
	t.Cleanup(tt.Close)
	if _, ok := tt.AccessByRole(mygo.RoleGroup, "正文目录"); !ok {
		t.Fatal("missing inline TOC")
	}
	if err := tt.Click("Child"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if _, ok := tt.Find("hidden body"); !ok {
		t.Fatal("jump did not expand folded section")
	}
	if err := tt.Click("折叠「Parent」"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("hidden body"); ok {
		t.Fatal("section still visible")
	}
	diagnostics(t, tt)
}
