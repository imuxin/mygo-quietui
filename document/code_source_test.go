package document

import (
	"bytes"
	"strings"
	"testing"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

func TestCodeSourceWrappedGutterAndNativeInput(t *testing.T) {
	long := "# " + strings.Repeat("word ", 12)
	source := long + "\nβeta\n\nlast\n"
	code := &Code{Language: "python", Source: source}
	g := (&token.Geometry{}).ResolvedCodeBlock()
	var focused bool
	tt := mygo.NewTester(func(c *mygo.Context) {
		mygo.Scroll(c).Fill().Children(func() {
			v := blockView{renderer: newRenderer(c)}
			colors := v.t.Colors.ResolvedCodeBlock()
			colors.LineNumber = token.RGB(240, 0, 0)
			body := code.sourceView(v, g, colors, false).Label("source body")
			focused = body.FocusWithin()
		})
	}, 230, 640)
	body, field := bounds(t, tt, "source body"), bounds(t, tt, "代码内容")
	if field.H != 5*g.LineHeight || field.X != body.X+g.NumberWidth+g.ColumnGap || field.Y != body.Y+g.BodyTop ||
		body.H != field.H+g.BodyTop+g.BodyBottom || field.X+field.W != body.X+body.W-g.BodyEnd {
		t.Fatalf("five-line geometry = body %+v, field %+v", body, field)
	}
	code.Wrap = true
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
			for x := int(body.X); x < int(body.X+g.NumberWidth-g.NumberInset); x++ {
				pixel := img.RGBAAt(x, y)
				red = red || int(pixel.R)-int(pixel.G) > 100
			}
		}
		if want := row == 0 || row >= rows-4; red != want {
			t.Fatalf("visual row %d of %d has line number %t, want %t", row, rows, red, want)
		}
	}
	gutter := mygo.Rect{X: body.X, Y: field.Y, W: g.NumberWidth, H: field.H}
	before := region(img, gutter)
	lastLine := mygo.Rect{X: field.X, Y: field.Y + field.H - 2*g.LineHeight, W: field.W, H: g.LineHeight}
	beforeLast := region(img, lastLine)
	// Click the start of the empty third line, below the wrapped first line.
	tt.ClickAt(field.X+.25, field.Y+field.H-2.5*g.LineHeight)
	if active, disabledIME := tt.TextInputActive(); !active || disabledIME || !focused {
		t.Fatalf("first click focus = %t, text input = %t, IME disabled = %t", focused, active, disabledIME)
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
	tt := mygo.NewTester(func(c *mygo.Context) {
		mygo.Column(c).FillWidth().Children(func() {
			v := blockView{renderer: newRenderer(c)}
			colors := v.t.Colors.ResolvedCodeBlock()
			code.sourceView(v, g, colors, false)
			ink := theme.Color(colors.Text)
			runs := highlightCode(v.t, "python", []string{comment}, ink)[0]
			prefixWidth, _ = c.MeasureText(0, mygo.Span{Text: "# source", Font: "monospace", Size: g.FontSize, Italic: true})
			mygo.RichText(c, runs...).Label("reference comment").Font("monospace").FontSize(g.FontSize).
				FontWeight(400).FixedLineHeight(g.LineHeight).TextColor(ink)
		})
	}, 230, 320)
	field := bounds(t, tt, "代码内容")
	reference := bounds(t, tt, "reference comment")
	line := mygo.Rect{X: field.X, Y: field.Y, W: 136, H: g.LineHeight}
	ref := mygo.Rect{X: reference.X, Y: reference.Y, W: line.W, H: line.H}
	commentInk := region(tt.Image(), ref)
	if !bytes.Equal(region(tt.Image(), line), commentInk) {
		t.Fatal("idle source did not paint the original italic syntax span at the input origin")
	}
	tt.Scroll(field.X+20, field.Y+g.LineHeight, 180, 0)
	if bytes.Equal(region(tt.Image(), line), commentInk) {
		t.Fatal("idle source did not scroll with its input")
	}
	tt.Scroll(field.X+20, field.Y+g.LineHeight, -180, 0)
	if !bytes.Equal(region(tt.Image(), line), commentInk) {
		t.Fatal("idle source did not return to the beginning of the line")
	}
	tt.ClickAt(field.X+prefixWidth, field.Y+g.LineHeight/2)
	tt.Type("x")
	if !strings.HasPrefix(code.Source, "# sourcex comment\n") {
		t.Fatalf("first click in overflowing source inserted at the wrong offset: %q", code.Source)
	}
}

func TestCodeSourceFocusAcrossMounts(t *testing.T) {
	code := &Code{HideLineNumbers: true, Source: strings.Repeat("行\n", 25)}
	g := (&token.Geometry{}).ResolvedCodeBlock()
	g.FontSize, g.LineHeight = 14, 22
	var focusStart, focused [2]bool
	tt := mygo.NewTester(func(c *mygo.Context) {
		mygo.Row(c).FillWidth().Children(func() {
			for i := range focused {
				mygo.Column(c).Key(i).Width(180).Children(func() {
					v := blockView{renderer: newRenderer(c)}
					body := code.sourceView(v, g, v.t.Colors.ResolvedCodeBlock(), focusStart[i])
					focusStart[i] = false
					focused[i] = body.FocusWithin()
				})
			}
		})
	}, 360, 680)
	field := bounds(t, tt, "代码内容")
	if field.X != 16 || field.H != 26*g.LineHeight {
		t.Fatalf("26-line source with hidden numbers = %+v", field)
	}
	focusStart[1] = true
	tt.Frame()
	tt.Type("📝")
	if focused != [2]bool{false, true} || !strings.HasPrefix(code.Source, "📝行\n") {
		t.Fatalf("focus-at-start = %v, source = %q", focused, code.Source)
	}
	tt.ClickAt(field.X+.25, field.Y+.5*g.LineHeight)
	tt.Key(0, mygo.KeyDelete)
	if focused != [2]bool{true, false} || code.Source != strings.Repeat("行\n", 25) {
		t.Fatalf("edit in other mount = %v, source = %q", focused, code.Source)
	}
}
