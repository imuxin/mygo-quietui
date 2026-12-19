package document

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func TestCodeCellEditingFocus(t *testing.T) {
	code := &Code{Caption: "脚本", Source: "build"}
	block := New(code)
	block.Folded = true
	table := NewTable(1, 1)
	table.SetColumnWidth(0, 250)
	table.At(0, 0).Blocks = Blocks{block}
	page := New(table)
	w := guardTester(t, mygo.NewTester(func() {
		mygo.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			for pane := range 2 {
				mygo.Column().Key(pane).Style(s.Width(360)).Children(func() { page.View() })
			}
		})
	}, 720, 300))
	var right mygo.Rect
	for _, n := range w.AccessAll() {
		if n.Name == "代码块 脚本" && n.Bounds.X >= 360 {
			right = n.Bounds
		}
	}
	if right.W == 0 {
		t.Fatal("missing folded code in the right pane")
	}
	w.ClickAt(pt(right.X-4, right.Y+right.H/2))
	w.Key(0, mygo.KeyEnter)
	w.Type("run ")
	if block.Folded || code.Source != "run build" {
		t.Fatalf("entering cell editor: folded=%v, source=%q", block.Folded, code.Source)
	}
	for _, n := range w.AccessAll() {
		if n.Name == "代码内容" && n.Focused && n.Bounds.X >= 360 {
			w.Key(0, mygo.KeyEscape)
			if table.editing {
				t.Fatal("Escape did not leave cell editing")
			}
			return
		}
	}
	t.Fatal("source focus did not return to the initiating pane")
}

// At 100% document size, the native Quiet fixture is 728 pt wide and has
// five logical lines. All sizes below include the shell's 1 pt border.
func TestQuietCodeHeaderAndFold(t *testing.T) {
	for _, tc := range []struct {
		name                              string
		theme                             *token.Theme
		expanded, folded, captionX, foldX float32
		body, gutter, border, hover       uint32
	}{
		{"Craft light", preset.Light(), 150, 38, 47, 7, 0xfbfbfb, 0xf8f8f8, 0xeaebeb, 0xc9cacb},
		{"Craft dark", preset.Dark(), 150, 38, 47, 7, 0x1f1f1f, 0x212121, 0x292a2a, 0x414142},
		{"Feishu light", preset.WithFeishuCodeBlocks(preset.Light()), 178, 40, 29, 4, 0xf5f6f7, 0xf5f6f7, 0xdee0e3, 0x336df4},
		{"Feishu dark", preset.WithFeishuCodeBlocks(preset.Dark()), 178, 40, 29, 4, 0x222324, 0x222324, 0x303234, 0x3f7bff},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code := &Code{Language: "python", Caption: "word_count.py", Source: "one\n\nthree\nfour\nfive"}
			block := New(code)
			w := guardTester(t, mygo.NewTester(func() {
				theme.Apply(tc.theme)
				mygo.Column().Style(s.Position(s.Absolute), s.Left(10), s.Top(10), s.Width(728)).Children(func() { block.View() })
			}, 750, 250))
			w.SetScale(2)
			w.MoveTo(pt(-1, -1))
			box := bounds(t, w, "代码块 word_count.py")
			caption := bounds(t, w, "代码块名称")
			fold := bounds(t, w, "折叠代码块")
			if box.W != 728 || box.H != tc.expanded || caption.X-box.X != tc.captionX || fold != (mygo.Rect{X: box.X + tc.foldX, Y: box.Y + 8, W: 24, H: 24}) {
				t.Fatalf("expanded geometry: box %+v, caption %+v, disclosure %+v", box, caption, fold)
			}
			pixel := func(x, y float32, rgb uint32) {
				t.Helper()
				got := w.Image().RGBAAt(int(2*(box.X+x)), int(2*(box.Y+y)))
				want := color.RGBA{uint8(rgb >> 16), uint8(rgb >> 8), uint8(rgb), 255}
				if got != want {
					t.Fatalf("at (%g,%g) inside the block: %v, want %v", x, y, got, want)
				}
			}
			tool := func(role mygo.AccessRole, name string, visible bool) {
				t.Helper()
				_, found := w.AccessByRole(role, name)
				if found != visible {
					t.Fatalf("%q visibility = %t, want %t", name, found, visible)
				}
			}
			pixel(250, 20, tc.body)
			pixel(5, 29, tc.gutter)
			pixel(0, 22, tc.border)
			// Check the composited gutter on each row, including the blank line.
			metrics := tc.theme.Geo.ResolvedCodeBlock()
			img := w.Image()
			for i := range 5 {
				bg := color.RGBA{uint8(tc.gutter >> 16), uint8(tc.gutter >> 8), uint8(tc.gutter), 255}
				digits := 0
				y0 := int(2 * (box.Y + 1 + metrics.BodyTop + float32(i)*metrics.LineHeight))
				for y := y0; y < y0+int(2*metrics.LineHeight); y++ {
					for x := int(2 * (box.X + 2)); x < int(2*(box.X+metrics.NumberWidth)); x++ {
						if img.RGBAAt(x, y) != bg {
							digits++
						}
					}
				}
				if digits < 10 {
					t.Fatalf("line %d is missing its number", i+1)
				}
			}
			tool(mygo.RoleButton, "复制", false)
			w.MoveTo(pt(box.X+350, box.Y+50))
			pixel(0, 22, tc.hover)
			tool(mygo.RoleButton, "自动换行", true)
			copyButton := bounds(t, w, "复制")
			if copyButton.H != 22 || copyButton.X+copyButton.W != box.X+box.W-1-tc.theme.Geo.CodeBlock.HeaderInset {
				t.Fatalf("right edge of toolbar: box %+v, copy %+v", box, copyButton)
			}
			x, y := center(fold)
			w.Press(pt(x, y), 0)
			if !block.Folded {
				t.Fatal("pointer down on the internal disclosure did not fold the block")
			}
			w.Release(pt(x, y))
			w.MoveTo(pt(-1, -1))
			if got := bounds(t, w, "代码块 word_count.py"); got.H != tc.folded || got.Y != box.Y || got.X != box.X {
				t.Fatalf("folded box = %+v", got)
			}
			pixel(5, 29, tc.body)
			pixel(0, 22, tc.border)
			tool(mygo.RoleTextField, "代码内容", false)
			tool(mygo.RoleButton, "复制", false)
			if got := bounds(t, w, "展开代码块"); got != fold {
				t.Fatalf("folding moved its own control: %+v → %+v", fold, got)
			}
			w.MoveTo(pt(box.X+350, box.Y+18))
			tool(mygo.RoleText, "Python", true)
			tool(mygo.RoleButton, "自动换行", false)
			tool(mygo.RoleButton, "代码语言", false)
			click(t, w, "复制")
			if w.Clipboard() != code.Source || !block.Folded {
				t.Fatal("folded copy changed the fold or lost the hidden source")
			}
			click(t, w, "代码块名称")
			w.Command("selectAll")
			img = w.Image()
			// Sample the selection above and below the filename glyphs at 2×.
			caption = bounds(t, w, "代码块名称")
			xPixel := int(2 * (caption.X + 2))
			bg := img.RGBAAt(xPixel, int(2*(box.Y+2)))
			first, last := -1, -1
			for y := int(2 * (box.Y + 2)); y < int(2*(box.Y+tc.folded-2)); y++ {
				if img.RGBAAt(xPixel, y) != bg {
					if first == -1 {
						first = y
					}
					last = y
				}
			}
			if got, want := float32(first+last+1)/4, fold.Center().Y; first == -1 || got != want {
				t.Errorf("selected caption center = %g, disclosure center = %g (pixels %d through %d)", got, want, first, last)
			}
			w.Type("renamed.py")
			if code.Caption != "renamed.py" || !block.Folded {
				t.Fatal("editing a folded caption changed the disclosure state")
			}
			w.Key(0, mygo.KeyEnter)
			if block.Folded || !w.Focused("代码内容") {
				t.Fatal("submitting the folded caption did not reveal and focus the source")
			}
			w.Type("#")
			if code.Source != "#one\n\nthree\nfour\nfive" {
				t.Fatalf("caption did not send the caret to the start: %q", code.Source)
			}
			w.MoveTo(pt(box.X+350, box.Y+50))
			click(t, w, "折叠代码块")
			w.Key(0, mygo.KeySpace)
			if block.Folded {
				t.Fatal("keyboard activation did not expand the focused disclosure")
			}
			click(t, w, "代码内容")
			w.Command("undo")
			if code.Source != "one\n\nthree\nfour\nfive" {
				t.Fatal("fold cycle discarded source undo history")
			}
		})
	}
}
