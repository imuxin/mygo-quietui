package document

import (
	"slices"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// InlineEditor keeps a single IME and native selection owner for the paragraph.
// Between edits the same runs are shaped with live links and inline controls.
type InlineEditor struct {
	ReadOnly  ui.ReadOnly
	Align     s.Alignment
	Field     *mygo.TextAreaElement
	Metrics   LineMetrics
	Runs      *mygo.Signal[[]CellRun]
	Selecting func() bool
	Replace   func(start, end int, run CellRun)
	Activate  func(CellRun)
	Edit      func(start, end int, run CellRun)
}

func richObject(r CellRun) bool { return r.Kind != "" || r.Link != "" }

func (e InlineEditor) Mount() {
	field := e.Field
	rich := func() bool {
		return !field.Focused() && !e.Selecting() && slices.ContainsFunc(e.Runs.Get(), richObject)
	}
	field.Style(s.When(rich, s.Position(s.Absolute), s.Width(s.Fill), s.Opacity(0))).IgnoreInput(rich)
	mygo.Show(rich, func() {
		mygo.Dynamic(func() {
			runs := e.Runs.Get()
			e.paragraph(runs)
		})
	})
}
func (e InlineEditor) paragraph(runs []CellRun) {
	met := e.Metrics
	v := inlineView{renderer: newRenderer(), state: &inlineState{rev: mygo.NewSignal[uint64](0)}, size: met.Size, height: met.Height}
	offset := 0
	var spacing func() []float32
	if e.Align == Justified {
		text := RichRuns(runs)
		spacing = paragraphSpacing(e.Field.Element, func() RichText { return text }, met)
	}
	para := mygo.RichText(func() {
		for i, r := range runs {
			start, end := offset, offset+utf8.RuneCountInString(r.Text)
			offset = end
			commit := func(next CellRun) { e.Replace(start, end, next) }
			v.at = start
			switch {
			case r.Link != "":
				link := RichRuns([]CellRun{r})
				v.link(link, i, func() bool { return !e.ReadOnly.Active() })
				mygo.Watch(v.state.rev.Get, func(_, _ uint64) {
					if r.Text == link[0].Text && r.Link == link[0].Marks.Link {
						return
					}
					next := r
					next.Text, next.Link = link[0].Text, link[0].Marks.Link
					commit(next)
				})
			case r.Kind == "equation":
				e.ReadOnly.Lock(EquationEditor(mygo.NewSignal(r.Text), func(value string) { r.Text = value; commit(r) }))
			case r.Kind == "button":
				e.ReadOnly.Hide(InlineButton(r, func() { e.Activate(r) }, func() { e.Edit(start, end, r) }))
			case r.Kind == "reminder":
				date := r.reminder()
				e.ReadOnly.Lock(ReminderEditor(date, func(value Reminder) { commit(ReminderRun(value)) }))
			default:
				run := RichRuns([]CellRun{r})[0]
				var text mygo.Element
				if spacing == nil {
					text = mygo.Text(r.Text)
				} else {
					text = mygo.Spans(func() []mygo.Span { return spacedRun(r.Text, start, spacing()) })
				}
				text.Style(markedRunAttr(v.renderer, &run, met.Size, v.state.rev))
			}
		}
	}).Style(s.Grow(1), s.MinWidth(0), s.Basis(0), s.TextAlign(e.Align), s.FontSize(met.Size), s.FontWeight(met.Weight), s.FixedLineHeight(met.Height), s.MinHeight(met.Height), s.Cursor(s.CursorText))
	var origin int
	hit := func(x, y float32) int {
		layout := ParagraphLayout(RunText(runs), met, e.Align, para.Bounds().W)
		return layout.IndexAt(x, y)
	}
	para.OnPointer(func(ev mygo.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case mygo.PointerPress:
			origin = hit(ev.X, ev.Y)
		case mygo.PointerRelease:
			end := hit(ev.X, ev.Y)
			e.Field.Focus(mygo.FocusOptions{PreventScroll: true})
			e.Field.SetTextSelection(origin, end)
		}
	})
}

// InlineButton returns the edit control so a reader can lock it independently of the action.
func InlineButton(r CellRun, activate, edit func()) mygo.Element {
	var pen mygo.Element
	fill, _ := s.ParseHex(r.Background)
	ink, _ := s.ParseHex(r.Color)
	mygo.Row().Group().Style(s.Align(s.Center), s.Height(26), s.Gap(2)).Children(func() {
		btn := mygo.ButtonBase().Label(r.Text).Style(s.Height(24), s.Align(s.Center), s.Justify(s.Center), s.PaddingX(8), s.Radius(5), s.Cursor(s.CursorPointer))
		if !fill.IsSet() {
			fill = s.Hex("#e1eaff")
		}
		if !ink.IsSet() {
			ink = s.Hex("#245bdb")
		}
		if r.Background != "" && fill.A > 0 {
			ink = fill
			fill = fill.Alpha(.12)
		}
		btn.Style(s.Background(fill)).OnClick(activate)
		btn.Children(func() { mygo.Text(r.Text).Style(s.FontSize(14), s.TextColor(ink), s.SingleLine(true)) })
		pen = ui.IconButton("pen-line", locale.EditButton()).Style(s.Width(22), s.Height(22), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1))).OnClick(edit)
	})
	return pen
}

func ReminderRun(r Reminder) CellRun {
	run := CellRun{Kind: "reminder", Text: r.String(), Target: r.At.Format(time.RFC3339), WholeDay: r.WholeDay}
	if !r.NotifyAt.IsZero() {
		run.NotifyAt = r.NotifyAt.Format(time.RFC3339)
	}
	return run
}
func (r CellRun) reminder() Reminder {
	at, _ := time.Parse(time.RFC3339, r.Target)
	notify, _ := time.Parse(time.RFC3339, r.NotifyAt)
	return Reminder{At: at, NotifyAt: notify, WholeDay: r.WholeDay}
}
