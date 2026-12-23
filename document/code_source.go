package document

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type codeSourceLayout struct {
	lines       mygo.TextLines
	scrollY     float32
	g           token.CodeBlockGeometry
	font        string
	numberInk   s.Color
	hideNumbers bool
	folded      bool
}

func (code *Code) sourceView(
	v blockView,
	getGeo func() token.CodeBlockGeometry,
	getColors func() token.CodeBlockColors,
	focusStart *mygo.Signal[bool],
) (mygo.Element, *mygo.TextAreaElement) {
	codeRev := code.revision()
	var blockRev *mygo.Signal[uint64]
	if v.b != nil {
		blockRev = v.b.revision()
	}
	isFolded := func() bool {
		if v.b == nil {
			return false
		}
		blockRev.Get()
		return v.b.Folded
	}
	getTheme := v.getTheme
	leading := func() float32 {
		if code.HideLineNumbers {
			return 16
		}
		g := getGeo()
		return g.NumberWidth + g.ColumnGap
	}

	body := mygo.Column().Key("code source").Hidden(isFolded).Direction(mygo.LeftToRight).Style(
		s.Width(s.Fill), s.MinWidth(0), s.FontWeight(400),
		s.Dynamic(func() s.Attr {
			g := getGeo()
			colors := getColors()
			font := v.theme().Fonts.ResolvedCodeBlock()
			return s.Of(
				s.Padding(g.BodyTop, g.BodyEnd, g.BodyBottom, leading()),
				s.Font(font), s.FontSize(g.FontSize),
				s.FixedLineHeight(g.LineHeight), s.TextColor(theme.Color(colors.Text)),
			)
		}),
	)

	var input *mygo.TextAreaElement
	body.Children(func() {
		input = code.sourceInput()
		// A new TextArea otherwise reveals the end of its last line, even before a click.
		input.SetTextSelection(0, 0)
		linesReader := input.TrackLines()
		input.Lines(1, math.MaxInt).Autocorrect(false).Capitalize(mygo.CapitalizeNone).
			Label(locale.Code()).FocusRing(false)

		highlighted := mygo.NewMemoFunc(func() [][]codeSpan {
			if isFolded() {
				return nil
			}
			codeRev.Get()
			return highlightCodeSpans(getTheme(), code.Language, strings.Split(code.Source, "\n"), theme.Color(getColors().Text))
		}, func(_, _ [][]codeSpan) bool { return false })

		italicPreview := mygo.NewMemo(func() bool {
			if isFolded() || input.Focused() {
				return false
			}
			return codeHasItalics(highlighted.Get())
		})

		input.Style(
			s.Width(s.Fill), s.MinWidth(0),
			s.CaretColor(func() s.Color { return theme.Color(getColors().Caret) }),
			s.SelectionColor(func() s.Color { return theme.Color(getColors().Selection) }),
			s.NoWrap(func() bool {
				codeRev.Get()
				return !code.Wrap
			}),
			s.TextColor(func() s.Color {
				if italicPreview.Get() {
					return s.Transparent
				}
				return theme.Color(getColors().Text)
			}),
		)

		input.TextRanges(func() []mygo.TextRange {
			lines := highlighted.Get()
			if len(lines) == 0 {
				return nil
			}
			return buildSourceTextRanges(lines, theme.Color(getColors().Text), italicPreview.Get())
		})

		if focusStart != nil {
			mygo.Watch(focusStart.Get, func(want, _ bool) {
				if want {
					focusStart.Set(false)
					input.SetTextSelection(0, 0)
					input.Focus(mygo.FocusOptions{PreventScroll: true})
				}
			})
		}

		mygo.Show(italicPreview.Get, func() {
			mygo.Box().Style(
				s.Position(s.Absolute), s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					g := getGeo()
					return s.Of(s.Left(leading()), s.Right(g.BodyEnd), s.Top(g.BodyTop), s.Bottom(g.BodyBottom))
				}),
			).IgnoreInput(true).AccessHidden(true).Children(func() {
				// TextArea reserves its last point for a caret on the right edge.
				mygo.Spans(func() []mygo.Span {
					return flattenCodeSpans(highlighted.Get())
				}).Style(
					s.Position(s.Absolute),
					s.Left(func() float32 { return -linesReader.Get().ScrollX }),
					s.Right(1),
					s.Top(func() float32 { return -linesReader.Get().ScrollY }),
					s.NoWrap(func() bool {
						codeRev.Get()
						return !code.Wrap
					}),
				).PreserveSpaces()
			})
		})

		layout := &codeSourceLayout{
			hideNumbers: code.HideLineNumbers,
		}
		mygo.Effect(func() {
			lines := linesReader.Get()
			layout.lines = lines
			layout.scrollY = lines.ScrollY
			layout.g = getGeo()
			layout.font = v.theme().Fonts.ResolvedCodeBlock()
			layout.numberInk = theme.Color(getColors().LineNumber)
			layout.folded = isFolded()
			body.Repaint()
		})
		if !code.HideLineNumbers {
			body.DrawOver(func(p *mygo.Painter, r mygo.Rect) {
				if layout.folded || layout.numberInk.A == 0 {
					return
				}
				layout.drawNumbers(p, r)
			})
		}
	})
	return body, input
}

// TextRanges supports color and weight. The idle paragraph also preserves italic
// tokens while the native input owns measurement, selection and pointer placement.
func buildSourceTextRanges(lines [][]codeSpan, ink s.Color, preview bool) []mygo.TextRange {
	var ranges []mygo.TextRange
	var offset int // Native text ranges address runes, including newlines.
	for _, line := range lines {
		for _, span := range line {
			end := offset + utf8.RuneCountInString(span.text)
			tr := mygo.TextRange{Start: offset, End: end, Weight: span.weight}
			if !preview && span.color != ink {
				tr.Color = span.color
			}
			if tr.Color.A != 0 || tr.Weight != 0 {
				ranges = append(ranges, tr)
			}
			offset = end
		}
		offset++
	}
	return ranges
}

func flattenCodeSpans(lines [][]codeSpan) []mygo.Span {
	var spans []mygo.Span
	for i, line := range lines {
		if i > 0 {
			spans = append(spans, mygo.Span{Text: "\n"})
		}
		for _, cs := range line {
			spans = append(spans, cs.span())
		}
	}
	return spans
}

func codeHasItalics(lines [][]codeSpan) bool {
	for _, line := range lines {
		for _, span := range line {
			if span.italic {
				return true
			}
		}
	}
	return false
}

func (layout *codeSourceLayout) drawNumbers(p *mygo.Painter, r mygo.Rect) {
	if layout.lines.Count() == 0 {
		return
	}
	g := layout.g
	band := mygo.Rect{X: r.X, Y: r.Y + g.BodyTop, W: g.NumberWidth, H: r.H - g.BodyTop - g.BodyBottom}
	p.Clip(band, 0, func() {
		top := band.Y - layout.scrollY
		right := band.X + band.W - g.NumberInset
		visible := p.Visible()
		first := layout.lines.At(visible.Y - top)
		last := layout.lines.At(visible.Y + visible.H - top)
		st := s.Of(s.Font(layout.font), s.FontSize(g.NumberSize))
		for i := first; i <= last; i++ {
			l := p.ShapeText(strconv.Itoa(i+1), st, 0)
			p.Text(l, right-l.Width, top+layout.lines.Top(i)+(g.LineHeight-l.Height)/2, layout.numberInk)
		}
	})
}
