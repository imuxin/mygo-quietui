package document

import (
	"testing"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func TestNarrowCodeToolbar(t *testing.T) {
	for _, tc := range []struct {
		name     string
		column   float32
		overflow bool
		stacked  bool
	}{
		{"minimum table column", 50, true, true},
		{"100 pt table column", 100, true, false},
		{"176 pt code block", 193, false, false},
		{"346 pt code block with text buttons", 363, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const language = "OpenGL Shading Language"
			code := &Code{Caption: "shader", Language: "text", Source: "a\nb"}
			block := New(code)
			table := NewTable(1, 1)
			table.SetColumnWidth(0, tc.column)
			table.At(0, 0).Blocks = Blocks{block}
			page := Page{Blocks: Blocks{New(table)}}
			style := preset.WithFeishuCodeBlocks(preset.Light())
			w := guardTester(t, mygo.NewTester(func() {
				theme.Apply(style)
				mygo.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() { page.View() })
			}, 740, 480))
			box := bounds(t, w, "代码块 shader")
			hover := func() { w.MoveTo(pt(box.X+3, box.Y+16)) }
			node := func(role mygo.AccessRole, label string) mygo.AccessInfo {
				t.Helper()
				n, ok := w.AccessByRole(role, label)
				if !ok || n.Disabled || n.Offscreen || n.Bounds.W <= 0 || n.Bounds.H <= 0 {
					t.Fatalf("%q missing or clipped: %+v", label, n)
				}
				return n
			}
			// Move completely off the block before pressing an option in its popup.
			choose := func(role mygo.AccessRole, label string) {
				t.Helper()
				r := node(role, label).Bounds
				w.MoveTo(pt(box.X+box.W+8, r.Y+r.H/2))
				r = node(role, label).Bounds
				x, y := r.X+r.W-5, r.Y+r.H/2
				w.MoveTo(pt(x, y))
				w.ClickAt(pt(x, y))
			}
			w.MoveTo(pt(-1, -1))
			atRest := node(mygo.RoleTextField, "代码块名称").Bounds
			if _, ok := w.AccessByRole(mygo.RoleButton, "复制"); ok {
				t.Fatal("toolbar visible at rest")
			}
			hover()
			caption := node(mygo.RoleTextField, "代码块名称").Bounds
			copy := node(mygo.RoleButton, "复制").Bounds
			fold := node(mygo.RoleButton, "折叠代码块").Bounds
			if caption.W < 13 || copy.W < 14 || caption.X < fold.X+fold.W || (!tc.stacked && caption.X+caption.W > copy.X) {
				t.Fatalf("header geometry: caption %+v, fold %+v, copy %+v", caption, fold, copy)
			}
			if tc.column == 100 && caption.W >= atRest.W {
				t.Fatalf("100 pt column caption on hover %g, at rest %g", caption.W, atRest.W)
			}
			w.ClickAt(centerPt(caption))
			w.MoveTo(pt(-1, -1))
			w.Key(0, mygo.KeyTab)
			if tc.overflow {
				if !node(mygo.RoleMenuButton, "更多代码操作").Focused {
					t.Fatal("Tab from the caption did not reveal the overflow menu")
				}
				w.Key(0, mygo.KeyEnter)
				choose(mygo.RoleMenuItem, "自动换行")
				w.Key(0, mygo.KeySpace)
				choose(mygo.RoleMenuItem, "代码语言")
			} else {
				if !node(mygo.RoleButton, "代码语言").Focused {
					t.Fatal("Tab from the caption did not reveal the language selector")
				}
				w.ClickAt(centerPt(node(mygo.RoleButton, "自动换行").Bounds))
				w.ClickAt(centerPt(node(mygo.RoleButton, "代码语言").Bounds))
			}
			if !code.Wrap || !w.Focused("搜索语言") {
				t.Fatalf("wrap=%v, language search focused=%v", code.Wrap, w.Focused("搜索语言"))
			}
			w.Type("glsl")
			choose(mygo.RoleListItem, language)
			if code.Language != language {
				t.Fatalf("language search committed %q", code.Language)
			}
			if tc.overflow {
				w.Key(0, mygo.KeyEnter) // Reopen the menu and choose its first item.
				w.Key(0, mygo.KeyEnter)
				node(mygo.RoleDialog, "代码语言")
				w.ClickAt(centerPt(node(mygo.RoleMenuButton, "更多代码操作").Bounds))
				_, dialog := w.AccessByRole(mygo.RoleDialog, "代码语言")
				_, menu := w.AccessByRole(mygo.RoleMenuItem, "取消换行")
				if dialog || menu {
					t.Fatal("pressing the search anchor again left a popup open")
				}
			}
			hover()
			if got := node(mygo.RoleTextField, "代码块名称").Bounds.W; got < 13 {
				t.Fatalf("selected %q left only %g pt for the caption", language, got)
			}
			node(mygo.RoleButton, "复制")
			w.ClickAt(centerPt(fold))
			if !block.Folded {
				t.Fatal("fold did not activate")
			}
			w.MoveTo(pt(-1, -1))
			if _, ok := w.AccessByRole(mygo.RoleButton, "复制"); ok {
				t.Fatal("folded actions still visible away from the block")
			}
			hover()
			caption = node(mygo.RoleTextField, "代码块名称").Bounds
			plain := node(mygo.RoleText, language)
			copy = node(mygo.RoleButton, "复制").Bounds
			if plain.Focusable || plain.Selectable || (!tc.stacked && caption.X+caption.W > plain.Bounds.X) || plain.Bounds.X+plain.Bounds.W > copy.X {
				t.Fatalf("folded caption %+v, language %+v, copy %+v", caption, plain, copy)
			}
			w.ClickAt(centerPt(copy))
			w.ClickAt(centerPt(caption))
			w.Command("selectAll")
			w.Type("renamed")
			if w.Clipboard() != code.Source || code.Caption != "renamed" || !block.Folded {
				t.Fatalf("folded copy=%q, caption=%q, folded=%t", w.Clipboard(), code.Caption, block.Folded)
			}
		})
	}
}
