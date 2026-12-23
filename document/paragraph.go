package document

import (
	"slices"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

// ParagraphLayout keeps pointer hit testing, comment marks and the floating
// toolbar on the same line geometry, including justified paragraphs.
func ParagraphLayout(text string, met LineMetrics, align s.Alignment, width float32) *mygo.TextLayout {
	style := paragraphStyle(met)
	if align == Justified {
		return mygo.ShapeRichTextWith([]mygo.Span{{Text: text}}, style, mygo.TextShape{Width: width, Justify: true})
	}
	return mygo.ShapeText(text, s.Of(style, s.TextAlign(align)), width)
}

func paragraphStyle(met LineMetrics) s.Attr {
	return s.Of(s.FontSize(met.Size), s.FixedLineHeight(met.Height), s.FontWeight(met.Weight))
}

// Let MyGo choose the wrap points and expansion opportunities. Its native
// fields accept ranges rather than a TextShape, so apply only the added
// advances. No spaces are inserted into the text or the clipboard.
func paragraphGaps(spans []mygo.Span, met LineMetrics, width float32) []float32 {
	if width <= 0 {
		return nil
	}
	st := paragraphStyle(met)
	regular := mygo.ShapeRichText(spans, st, width)
	if len(regular.Lines) < 2 {
		return nil
	}
	expanded := mygo.ShapeRichTextWith(spans, st, mygo.TextShape{Width: width, Justify: true})
	var gaps []float32
	for i, line := range expanded.Lines {
		before := regular.Lines[i]
		if line.Width <= before.Width || len(line.Glyphs) != len(before.Glyphs) {
			continue
		}
		for j, g := range line.Glyphs {
			if extra := g.Advance - before.Glyphs[j].Advance; extra > 0 && g.Runes > 0 {
				if gaps == nil {
					gaps = make([]float32, len(regular.Runes))
				}
				// Leave a fraction of a point for rounding when the native
				// editor accumulates the separate advances.
				gaps[g.Cluster+g.Runes-1] += max(0, extra-1/float32(64*len(line.Glyphs)))
			}
		}
	}
	return gaps
}

func JustifiedRanges(text string, runs []CellRun, met LineMetrics, width float32) []mygo.TextRange {
	ranges := RunRanges(runs)
	spans := make([]mygo.Span, 0, max(1, len(runs)))
	if len(runs) == 0 {
		spans = append(spans, mygo.Span{Text: text})
	}
	for i, run := range runs {
		st := s.Attr{}
		if run.Bold {
			st = s.FontWeight(700)
		}
		if ranges[i].PaddingX > 0 {
			st = s.Of(st, s.PaddingX(ranges[i].PaddingX))
		}
		spans = append(spans, mygo.Span{Text: run.Text, Style: st})
	}
	// A native multiline field reserves one point for the caret.
	gaps := paragraphGaps(spans, met, width-1)
	ri := 0
	for i, extra := range gaps {
		if extra == 0 {
			continue
		}
		span := mygo.TextRange{Start: i, End: i + 1, PaddingX: extra / 2}
		for ri < len(runs) && ranges[ri].End <= i {
			ri++
		}
		if ri < len(runs) {
			if ranges[ri].PaddingX > 0 {
				continue
			}
			span.Background = ranges[ri].Background
		}
		ranges = append(ranges, span)
	}
	return ranges
}

func paragraphSpacing(el mygo.Element, rs func() RichText, met LineMetrics) func() []float32 {
	size := el.Size()
	gaps := mygo.NewMemoFunc(func() []float32 {
		text := rs()
		spans := make([]mygo.Span, 0, len(text))
		for _, run := range text {
			st := s.Attr{}
			if run.Marks.Bold {
				st = s.FontWeight(700)
			}
			if run.Marks.Code {
				st = s.Of(st, s.PaddingX(4), s.FontSize(met.Size*.92), s.Font("monospace"))
			}
			spans = append(spans, mygo.Span{Text: run.Text, Style: st})
		}
		return paragraphGaps(spans, met, size.Get().Width)
	}, slices.Equal)
	return gaps.Get
}

// Split only where the shaper adds space. The enclosing rich-text run
// keeps its marks and remains selectable.
func spacedRun(text string, start int, gaps []float32) []mygo.Span {
	if start >= len(gaps) {
		return []mygo.Span{{Text: text}}
	}
	var spans []mygo.Span
	from := 0
	for at, r := range text {
		if start >= len(gaps) {
			break
		}
		if extra := gaps[start]; extra > 0 {
			end := at + utf8.RuneLen(r)
			spans = append(spans, mygo.Span{Text: text[from:end], Box: uint32(start + 1), Style: s.MarginEnd(extra)})
			from = end
		}
		start++
	}
	if from < len(text) {
		spans = append(spans, mygo.Span{Text: text[from:]})
	}
	return spans
}
