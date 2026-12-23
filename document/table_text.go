package document

import (
	"slices"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// One native field owns a paragraph's selection even when the selection
// crosses multiple formatting runs. Inline objects retain their own controls.
type cellTextEditor struct {
	field   *mygo.TextAreaElement
	value   *mygo.Signal[string]
	align   s.Alignment
	box     mygo.Element
	metrics LineMetrics
	capture func()
}

func (v blockView) cellParagraph(box mygo.Element, st textStyle) {
	if v.cellSelection == nil || slices.ContainsFunc(v.b.Text, func(r Run) bool { _, formula := r.Object.(Equation); return r.Object != nil && !formula }) {
		v.rich(v.b.Text, st)
		if v.page != nil && v.page.CommentLayer != nil && slices.ContainsFunc(v.b.Text, func(r Run) bool { return r.Marks.Threads != "" }) {
			rs := TextRuns(v.b.Text)
			box.ObserveInput(v.page.CommentLayer.Bind(box, func() []CellRun { return rs }, LineMetrics{Size: st.size, Height: st.height, Weight: max(400, st.weight)}, st.align))
		}
		return
	}
	mygo.Show(v.editCell, func() { v.editParagraph(box, st) }, func() {
		display := v.renderer
		display.editCell = nil
		display.rich(v.b.Text, st)
		if v.editTable != nil && v.editTable.Comments != nil {
			rs := TextRuns(v.b.Text)
			if slices.ContainsFunc(rs, func(r CellRun) bool { return r.Threads != "" }) {
				box.ObserveInput(v.editTable.Comments.Bind(box, func() []CellRun { return rs }, LineMetrics{Size: st.size, Height: st.height, Weight: max(400, st.weight)}, st.align))
			}
		}
	})
}

func (v blockView) editParagraph(box mygo.Element, st textStyle) {
	ts, t := v.cellSelection, v.editTable
	value := mygo.NewSignal(v.b.Text.String())
	runs := mygo.NewSignalFunc(TextRuns(v.b.Text), slices.Equal)
	field := mygo.TextAreaBase(value).Lines(1, 2000)
	met := LineMetrics{Size: st.size, Height: st.height, Weight: max(400, st.weight)}
	field.Style(s.Width(s.Fill), s.MinWidth(0), s.FontSize(st.size), s.FixedLineHeight(st.height), s.TextAlign(st.align),
		s.FontWeight(func() s.Weight {
			rs := runs.Get()
			if len(rs) == 1 && rs[0].Bold {
				return 700
			}
			return s.Weight(met.Weight)
		}),
		s.Italic(func() bool { rs := runs.Get(); return len(rs) == 1 && rs[0].Italic }),
		s.Strikethrough(func() bool { rs := runs.Get(); return st.strike != nil && st.strike() || len(rs) == 1 && rs[0].Strike }),
		s.Underline(func() bool { rs := runs.Get(); return len(rs) == 1 && rs[0].Underline }),
		s.TextColor(v.inkColor), s.CaretColor(v.inkColor), s.SelectionColor(func() s.Color { return theme.Color(v.theme().Colors.Selection) }),
		s.Background(s.Transparent), s.Padding(0), s.BorderWidth(0)).FocusRing(false).Label(locale.EditText())
	v.cellTextMarks(field, runs, met, st)
	commentInput := t.Comments.Bind(field.Element, runs.Get, met, st.align)

	visible := mygo.NewSignal(false)
	var lo, hi int
	dismiss := func() { visible.Set(false) }
	capture := func() {
		if !field.Valid() || !field.Focused() || field.Composing() {
			return
		}
		lo, hi = field.TextSelection()
		visible.Set(lo < hi)
	}
	selection := &cellTextEditor{field: field, value: value, align: st.align, box: box, metrics: met, capture: capture}
	ts.editors[v.b] = selection
	mygo.OnCleanup(func() {
		if ts.editors[v.b] == selection {
			delete(ts.editors, v.b)
		}
	})
	if v.editFocus.claim() {
		end := utf8.RuneCountInString(value.Peek())
		field.SetTextSelection(end, end).AutoFocus()
	}
	save := func(next []CellRun) {
		runs.Set(next)
		v.b.Text = RichRuns(next)
		if len(v.b.Text) == 0 {
			v.b.Text = Plain("")
		}
		t.notifyChange()
	}
	target := &textTarget{
		block: v.b,
		selected: func() []CellRun {
			if lo == hi {
				// With a caret, sample the typing style immediately before it.
				at := max(0, lo-1)
				return SliceRuns(runs.Get(), at, at+1)
			}
			return SliceRuns(runs.Get(), lo, hi)
		},
		full: func() bool { return lo == hi || lo == 0 && hi == utf8.RuneCountInString(value.Peek()) },
		focus: func() {
			if field.Valid() {
				field.Focus(mygo.FocusOptions{PreventScroll: true})
				field.SetTextSelection(lo, hi)
			}
		},
		link: mygo.NewSignal(false), comment: mygo.NewSignal(false),
	}
	target.changeBlock = func(fn func(*Block)) {
		if !field.Valid() {
			return
		}
		t.changeParagraph(v.b, fn)
	}
	target.replace = func(mid []CellRun, kind string) {
		if lo >= hi || !field.Valid() {
			return
		}
		rs := runs.Peek()
		next := JoinRuns(SliceRuns(rs, 0, lo), mid, SliceRuns(rs, hi, utf8.RuneCountInString(value.Peek())))
		if kind != "" || slices.ContainsFunc(mid, func(r CellRun) bool { return r.Kind != "" }) {
			target.changeBlock(func(b *Block) { b.Text = RichRuns(next); turnCellBlock(b, kind) })
			return
		}
		if !slices.Equal(rs, next) {
			t.checkpoint()
			save(next)
		}
	}
	if layer := t.Comments; layer != nil && layer.Begin != nil {
		target.startComment = func() {
			if field.Focused() {
				capture()
			}
			if lo >= hi {
				return
			}
			a, b := lo, hi
			block := v.b
			quote := RunText(SliceRuns(runs.Peek(), a, b))
			dismiss()
			layer.Begin(quote, func(id string) bool {
				rs := TextRuns(block.Text)
				if RunText(SliceRuns(rs, a, b)) != quote {
					return false
				}
				ok := false
				t.changeParagraph(block, func(next *Block) { next.Text = RichRuns(AnchorComment(rs, a, b, id)); ok = true })
				return ok
			})
		}
	}
	format := tableFormat{t: t, text: target}
	release := func() {
		if !field.Valid() || !field.Focused() || field.Composing() {
			return
		}
		p := t.Tools.brush.Peek()
		if !p.enabled {
			capture()
			return
		}
		lo, hi = field.TextSelection()
		lo, hi = p.extent(value.Peek(), lo, hi)
		if !p.repeat {
			t.Tools.cancelBrush()
		}
		if lo == hi {
			return
		}
		dismiss()
		format.paint(p)
		if field.Valid() {
			field.SetTextSelection(hi, hi)
		}
	}
	selection.capture = release
	AlignedSelectionToolbar(field, value, met, st.align, visible.Get, func() (int, int) { return lo, hi }, dismiss, format.toolbar)
	field.OnChange(func() {
		dismiss()
		t.beforeTyping()
		save(UpdateRuns(runs.Peek(), value.Peek()))
	})
	field.OnPointer(func(e mygo.PointerEvent) {
		if e.Kind == mygo.PointerPress {
			dismiss()
		}
		v.editDrag(e)
		if e.Kind == mygo.PointerRelease {
			mygo.Current().Post(release)
		}
	})
	full := func() bool { a, b := field.TextSelection(); return a == 0 && b == utf8.RuneCountInString(value.Peek()) }
	selectTable := func() {
		if !field.Valid() || !field.Focused() {
			return
		}
		dismiss()
		t.Select(0, 0, t.Rows()-1, t.Columns()-1)
		ts.grid.Focus(mygo.FocusOptions{PreventScroll: true})
	}
	field.ObserveInput(func(e mygo.InputEvent) {
		commentInput(e)
		if e.Kind == mygo.InputCommand && e.Text == "selectAll" && !field.Composing() {
			if full() {
				mygo.Current().Post(selectTable)
			} else {
				mygo.Current().Post(capture)
			}
		}
	})
	field.OnTextKey(func(k mygo.TextKey) bool {
		if field.Composing() {
			return false
		}
		if k.Key == mygo.KeyTab {
			ts.grid.Focus(mygo.FocusOptions{PreventScroll: true})
			t.stepCell(k.Mods&mygo.Shift == 0)
			return true
		}
		if k.Mods == mygo.Cmd {
			if k.Key == mygo.KeyA {
				if full() {
					selectTable()
				} else {
					field.SetTextSelection(0, utf8.RuneCountInString(value.Peek()))
					capture()
				}
				return true
			}
			if k.Key == mygo.KeyZ && t.history.typing == nil {
				return t.Undo()
			}
		}
		if k.Key == mygo.KeyEscape && t.Tools.cancelBrush() {
			return true
		}
		if k.Mods&(mygo.Cmd|mygo.Ctrl) != 0 {
			lo, hi = field.TextSelection()
			if lo == hi && k.Mods == mygo.Ctrl|mygo.Cmd|mygo.Shift {
				if k.Key == mygo.KeyV && t.Tools.copied.enabled {
					lo, hi = t.Tools.copied.extent(value.Peek(), lo, hi)
				}
				return format.shortcut(k.Mods, k.Key)
			}
			if hi > lo && format.shortcut(k.Mods, k.Key) {
				visible.Set(true)
				return true
			}
		}
		if k.Key == mygo.KeyEscape && visible.Peek() {
			dismiss()
			field.SetTextSelection(hi, hi)
			return true
		}
		dismiss()
		if k.Mods&mygo.Shift != 0 {
			mygo.Current().Post(capture)
		}
		return false
	})
}

// The first pointer press lands on the display paragraph. Transfer that
// range to its native editor while the original cell still owns capture.
func (ts *tableSelection) placeText(cell *Cell, from, to mygo.Point, final bool) {
	var nearest *cellTextEditor
	var distance float32
	for _, b := range cell.Blocks {
		ed := ts.editors[b]
		if ed == nil || !ed.box.Valid() {
			continue
		}
		r := ed.box.Bounds()
		dy := max(0, r.Y-from.Y, from.Y-r.Y-r.H)
		if nearest == nil || dy < distance {
			nearest, distance = ed, dy
		}
	}
	if nearest == nil {
		return
	}
	ed := nearest
	r := ed.box.Bounds()
	m := ed.metrics
	layout := mygo.ShapeText(ed.value.Peek(), s.Of(s.FontSize(m.Size), s.FixedLineHeight(m.Height), s.FontWeight(m.Weight), s.TextAlign(ed.align)), r.W)
	lo, hi := layout.IndexAt(from.X-r.X, from.Y-r.Y), layout.IndexAt(to.X-r.X, to.Y-r.Y)
	ed.field.Focus(mygo.FocusOptions{PreventScroll: true})
	ed.field.SetTextSelection(min(lo, hi), max(lo, hi))
	if final {
		mygo.Current().Post(ed.capture)
	}
}

// Native TextRanges handle colour, weight, highlights, selection and the
// caret. For a mix of italic, underline or strike runs, paint the glyphs in
// one rich paragraph on top. Never obscure an active IME composition.
func (v blockView) cellTextMarks(field *mygo.TextAreaElement, runs *mygo.Signal[[]CellRun], met LineMetrics, st textStyle) {
	composing := mygo.NewSignal(false)
	field.ObserveInput(func(e mygo.InputEvent) {
		switch e.Kind {
		case mygo.InputCompose:
			composing.Set(e.Text != "")
		case mygo.InputText:
			composing.Set(false)
		}
	})
	mixed := mygo.NewMemo(func() bool {
		rs := runs.Get()
		return !composing.Get() && len(rs) > 1 && slices.ContainsFunc(rs, func(r CellRun) bool { return r.Strike || r.Underline || r.Italic || r.Comment != "" })
	})
	field.Style(s.When(mixed.Get, s.TextColor(s.Transparent)))
	field.TextRanges(func() []mygo.TextRange {
		spans := RunRanges(runs.Get())
		if mixed.Get() {
			for i := range spans {
				spans[i].Color = s.Color{}
			}
		}
		return spans
	})
	mygo.Show(mixed.Get, func() {
		mygo.Dynamic(func() {
			rs := runs.Get()
			mygo.RichText(func() {
				for _, r := range rs {
					m := r.marks()
					m.Background = s.Color{}
					m.Code = false
					part := mygo.Text(r.Text).Style(markedRunAttr(v.renderer, &Run{Marks: m}, st.size, nil))
					if r.Code {
						part.Style(s.PaddingX(3))
					}
				}
			}).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.FontSize(met.Size), s.FixedLineHeight(met.Height), s.FontWeight(met.Weight), s.TextColor(v.inkColor), s.TextAlign(st.align)).IgnoreInput(true).AccessHidden(true)
		})
	})
}
