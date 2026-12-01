package document

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

type codeSourceLayout struct {
	lines  mygo.TextLines
	scroll mygo.ScrollState
}

func (code *Code) sourceView(v blockView, g token.CodeBlockGeometry, colors token.CodeBlockColors, focusStart bool) mygo.Element {
	leading := float32(16)
	if !code.HideLineNumbers {
		leading = g.NumberWidth + g.ColumnGap
	}
	font := v.t.Fonts.ResolvedCodeBlock()
	ink := theme.Color(colors.Text)
	folded := v.b != nil && v.b.Folded
	body := mygo.Column(v.c).Key("code source").Hidden(folded).Direction(mygo.LeftToRight).FillWidth().MinWidth(0).
		Padding(g.BodyTop, g.BodyEnd, g.BodyBottom, leading).
		Font(font).FontSize(g.FontSize).FontWeight(400).FixedLineHeight(g.LineHeight).TextColor(ink)
	return body.Children(func() {
		input := code.textInput(v.c, body, &code.Source).Label("代码内容").FillWidth().MinWidth(0).
			CaretColor(theme.Color(colors.Caret)).SelectionColor(theme.Color(colors.Selection)).
			Lines(1, math.MaxInt).Autocorrect(false).Capitalize(mygo.CapitalizeNone).FocusRing(false)
		layout := mygo.Local(body, "source layout", func() codeSourceLayout {
			// A new TextArea otherwise reveals the end of its last line, even before a click.
			input.SetTextSelection(0, 0)
			return codeSourceLayout{}
		})
		input.TrackLines(&layout.lines).TrackScroll(&layout.scroll)
		if !code.Wrap {
			input.NoWrap()
		}
		if folded {
			return // Retain the native input, skip tokenization and line-number paint.
		}
		if focusStart {
			input.SetTextSelection(0, 0).Focus(mygo.FocusOptions{PreventScroll: true})
		}
		highlighted := highlightCode(v.t, code.Language, strings.Split(code.Source, "\n"), ink)
		if spans := styleSourceInput(input, highlighted, ink); len(spans) > 0 {
			input.TextColor(mygo.Transparent)
			mygo.Box(v.c).Absolute().Left(leading).Right(g.BodyEnd).Top(g.BodyTop).Bottom(g.BodyBottom).
				Clip().IgnoreInput(true).AccessHidden(true).Children(func() {
				// TextArea reserves its last point for a caret on the right edge.
				text := mygo.RichText(v.c, spans...).Absolute().Left(-layout.scroll.X).Right(1).Top(-layout.scroll.Y).PreserveSpaces()
				if !code.Wrap {
					text.NoWrap()
				}
			})
		}
		numberInk := theme.Color(colors.LineNumber)
		if !code.HideLineNumbers && numberInk.A != 0 {
			body.DrawOver(func(p *mygo.Painter, r mygo.Rect) { layout.drawNumbers(p, r, g, font, numberInk) })
		}
	})
}

// TextRanges supports color and weight. The idle paragraph also preserves italic
// tokens while the native input owns measurement, selection and pointer placement.
func styleSourceInput(input mygo.Element, lines [][]mygo.Span, ink mygo.Color) []mygo.Span {
	preview := !input.Focused() && codeHasItalics(lines)
	var spans []mygo.Span
	var offset int // Native text ranges address runes, including newlines.
	for i, line := range lines {
		if preview {
			if i > 0 {
				spans = append(spans, mygo.Span{Text: "\n"})
			}
			spans = append(spans, line...)
		}
		for _, span := range line {
			end := offset + utf8.RuneCountInString(span.Text)
			style := mygo.TextRange{Start: offset, End: end, Weight: span.Weight}
			if !preview && span.Color != ink {
				style.Color = span.Color
			}
			if style.Color.A != 0 || style.Weight != 0 {
				input.TextRanges(style)
			}
			offset = end
		}
		offset++
	}
	return spans
}

func codeHasItalics(lines [][]mygo.Span) bool {
	for _, line := range lines {
		for _, span := range line {
			if span.Italic {
				return true
			}
		}
	}
	return false
}

func (layout *codeSourceLayout) drawNumbers(p *mygo.Painter, r mygo.Rect, g token.CodeBlockGeometry, font string, ink mygo.Color) {
	band := mygo.Rect{X: r.X, Y: r.Y + g.BodyTop, W: g.NumberWidth, H: r.H - g.BodyTop - g.BodyBottom}
	p.Clip(band, 0, func() {
		top := band.Y - layout.scroll.Y
		right := band.X + band.W - g.NumberInset
		visible := p.Visible()
		first := layout.lines.At(visible.Y - top)
		last := layout.lines.At(visible.Y + visible.H - top)
		for i := first; i <= last; i++ {
			number := mygo.Span{Text: strconv.Itoa(i + 1), Font: font, Size: g.NumberSize, Color: ink}
			w, h := p.MeasureText(0, number)
			p.RichText(right-w, top+layout.lines.Top(i)+(g.LineHeight-h)/2, 0, number)
		}
	})
}
