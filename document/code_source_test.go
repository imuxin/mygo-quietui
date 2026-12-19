package document

import (
	"bytes"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

func TestCodeSourceWrappedGutterAndNativeInput(t *testing.T) {
	long := "# " + strings.Repeat("word ", 12)
	source := long + "\nβeta\n\nlast\n"
	code := &Code{Language: "python", Source: source}
	g := (&token.Geometry{}).ResolvedCodeBlock()
	var body mygo.Element
	tt := guardTester(t, mygo.NewTester(func() {
		mygo.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			v := blockView{renderer: newRenderer()}
			colors := mygo.Untrack(v.theme).Colors.ResolvedCodeBlock()
			colors.LineNumber = token.RGB(240, 0, 0)
			body, _ = code.sourceView(v, func() token.CodeBlockGeometry { return g }, func() token.CodeBlockColors { return colors }, nil)
			body.Label("source body")
		})
	}, 230, 640))
	bodyRect, field := bounds(t, tt, "source body"), bounds(t, tt, "代码内容")
	if field.H != 5*g.LineHeight || field.X != bodyRect.X+g.NumberWidth+g.ColumnGap || field.Y != bodyRect.Y+g.BodyTop ||
		bodyRect.H != field.H+g.BodyTop+g.BodyBottom || field.X+field.W != bodyRect.X+bodyRect.W-g.BodyEnd {
		t.Fatalf("five-line geometry = body %+v, field %+v", bodyRect, field)
	}
	code.Wrap = true
	code.revision().Set(code.revision().Peek() + 1)
	tt.Frame()
	field = bounds(t, tt, "代码内容")
	rows := int(field.H / g.LineHeight)
	if rows <= 5 || float32(rows)*g.LineHeight != field.H {
		t.Fatalf("wrapped five-line field height = %v", field.H)
	}
	// Only the first logical line wraps. Its continuations must have empty gutters.
	img := tt.Image()
	for row := range rows {
		red := false
		for y := int(field.Y + float32(row)*g.LineHeight); y < int(field.Y+float32(row+1)*g.LineHeight); y++ {
			for x := int(bodyRect.X); x < int(bodyRect.X+g.NumberWidth-g.NumberInset); x++ {
				pixel := img.RGBAAt(x, y)
				red = red || int(pixel.R)-int(pixel.G) > 100
			}
		}
		if want := row == 0 || row >= rows-4; red != want {
			t.Fatalf("visual row %d of %d has line number %t, want %t", row, rows, red, want)
		}
	}
	gutter := mygo.Rect{X: bodyRect.X, Y: field.Y, W: g.NumberWidth, H: field.H}
	before := region(img, gutter)
	lastLine := mygo.Rect{X: field.X, Y: field.Y + field.H - 2*g.LineHeight, W: field.W, H: g.LineHeight}
	beforeLast := region(img, lastLine)
	// Click the start of the empty third line, below the wrapped first line.
	tt.ClickAt(pt(field.X+.25, field.Y+field.H-2.5*g.LineHeight))
	if active, disabledIME := tt.TextInputActive(); !active || disabledIME || !body.FocusWithin() {
		t.Fatalf("first click focus = %t, text input = %t, IME disabled = %t", body.FocusWithin(), active, disabledIME)
	}
	if got := bounds(t, tt, "代码内容"); got != field {
		t.Fatalf("focus changed source geometry from %+v to %+v", field, got)
	}
	if !bytes.Equal(before, region(tt.Image(), gutter)) || !bytes.Equal(beforeLast, region(tt.Image(), lastLine)) {
		t.Fatal("wrapped lines or their numbers moved when the caret took focus")
	}
	tt.Compose("ni", 2)
	if code.Source != source {
		t.Fatalf("source during uncommitted IME composition = %q", code.Source)
	}
	tt.Key(0, mygo.KeyEnter)
	tt.Type("你")
	if want := long + "\nβeta\n你\nlast\n"; code.Source != want {
		t.Fatalf("composed text at clicked line = %q, want %q", code.Source, want)
	}
	tt.Key(mygo.Shift, mygo.KeyLeft)
	tt.Command("copy")
	if tt.Clipboard() != "你" {
		t.Fatalf("native selection copied %q", tt.Clipboard())
	}
	tt.Type("α")
	tt.Command("undo")
	if !strings.Contains(code.Source, "\n你\n") {
		t.Fatalf("undo of selection replacement = %q", code.Source)
	}
}

func TestCodeSourceItalicPreviewAndScrollOrigin(t *testing.T) {
	const comment = "# source comment"
	code := &Code{Language: "python", Source: comment + "\n" + strings.Repeat("tail", 40)}
	var prefixWidth float32
	g := (&token.Geometry{}).ResolvedCodeBlock()
	tt := guardTester(t, mygo.NewTester(func() {
		mygo.Column().Style(s.Width(s.Fill)).Children(func() {
			v := blockView{renderer: newRenderer()}
			th := mygo.Untrack(v.theme)
			colors := th.Colors.ResolvedCodeBlock()
			code.sourceView(v, func() token.CodeBlockGeometry { return g }, func() token.CodeBlockColors { return colors }, nil)
			ink := theme.Color(colors.Text)
			runs := highlightCode(th, "python", []string{comment}, ink)[0]
			prefixWidth = mygo.ShapeText("# source", s.Of(s.Font("monospace"), s.FontSize(g.FontSize), s.Italic(true)), 0).Width
			mygo.Spans(runs).Label("reference comment").Style(s.Font("monospace"), s.FontSize(g.FontSize), s.FontWeight(400), s.FixedLineHeight(g.LineHeight), s.TextColor(ink))
		})
	}, 230, 320))
	field := bounds(t, tt, "代码内容")
	reference := bounds(t, tt, "reference comment")
	line := mygo.Rect{X: field.X, Y: field.Y, W: 136, H: g.LineHeight}
	ref := mygo.Rect{X: reference.X, Y: reference.Y, W: line.W, H: line.H}
	commentInk := region(tt.Image(), ref)
	if !bytes.Equal(region(tt.Image(), line), commentInk) {
		t.Fatal("idle source did not paint the original italic syntax span at the input origin")
	}
	tt.Scroll(pt(field.X+20, field.Y+g.LineHeight), 180, 0)
	tt.Frame()
	if bytes.Equal(region(tt.Image(), line), commentInk) {
		t.Fatal("idle source did not scroll with its input")
	}
	tt.Scroll(pt(field.X+20, field.Y+g.LineHeight), -180, 0)
	tt.Frame()
	if !bytes.Equal(region(tt.Image(), line), commentInk) {
		t.Fatal("idle source did not return to the beginning of the line")
	}
	tt.ClickAt(pt(field.X+prefixWidth, field.Y+g.LineHeight/2))
	tt.Type("x")
	if !strings.HasPrefix(code.Source, "# sourcex comment\n") {
		t.Fatalf("first click in overflowing source inserted at the wrong offset: %q", code.Source)
	}
}

func TestCodeSourceFocusAcrossMounts(t *testing.T) {
	code := &Code{HideLineNumbers: true, Source: strings.Repeat("行\n", 25)}
	g := (&token.Geometry{}).ResolvedCodeBlock()
	g.FontSize, g.LineHeight = 14, 22
	focusStart := [2]*mygo.Signal[bool]{mygo.NewSignal(false), mygo.NewSignal(false)}
	var bodies [2]mygo.Element
	tt := guardTester(t, mygo.NewTester(func() {
		mygo.Row().Style(s.Width(s.Fill)).Children(func() {
			for i := range bodies {
				mygo.Column().Key(i).Style(s.Width(180)).Children(func() {
					v := blockView{renderer: newRenderer()}
					bodies[i], _ = code.sourceView(v, func() token.CodeBlockGeometry { return g }, func() token.CodeBlockColors { return v.theme().Colors.ResolvedCodeBlock() }, focusStart[i])
				})
			}
		})
	}, 360, 680))
	field := bounds(t, tt, "代码内容")
	if field.X != 16 || field.H != 26*g.LineHeight {
		t.Fatalf("26-line source with hidden numbers = %+v", field)
	}
	focusStart[1].Set(true)
	tt.Frame()
	tt.Type("📝")
	focused := [2]bool{bodies[0].FocusWithin(), bodies[1].FocusWithin()}
	if focused != [2]bool{false, true} || !strings.HasPrefix(code.Source, "📝行\n") {
		t.Fatalf("focus-at-start = %v, source = %q", focused, code.Source)
	}
	tt.ClickAt(pt(field.X+.25, field.Y+.5*g.LineHeight))
	tt.Key(0, mygo.KeyDelete)
	focused = [2]bool{bodies[0].FocusWithin(), bodies[1].FocusWithin()}
	if focused != [2]bool{true, false} || code.Source != strings.Repeat("行\n", 25) {
		t.Fatalf("edit in other mount = %v, source = %q", focused, code.Source)
	}
}
