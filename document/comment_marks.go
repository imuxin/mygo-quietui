package document

import (
	"math"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// CommentLayer binds the same annotated text to an editable paragraph, a
// table cell or the reader. Thread state belongs to the containing page.
type CommentLayer struct {
	Lookup  func(id string) (visible, lit bool, length int)
	Hover   func(id string)
	Open    func(id string)
	Preview func() string
	Card    func(id string)
	Begin   func(quote string, attach func(id string) bool)
}

func CommentAction(begin func()) {
	button := ui.IconButton("comment", locale.Comment()).Style(s.Width(28), s.Height(28), s.AlignSelf(s.Center)).OnClick(begin)
	ui.Tooltip(button, locale.CommentM(), ui.TooltipProps{Side: ui.TooltipAbove})
}

// AnchorComment stores references on the selected runes rather than
// absolute offsets. Formatting, splits, joins and overlapping quotes share
// the same underlying runs.
func AnchorComment(runs []CellRun, lo, hi int, id string) []CellRun {
	mid := SliceRuns(runs, lo, hi)
	for i, r := range mid {
		if !slices.Contains(strings.Fields(r.Threads), id) {
			mid[i].Threads = strings.TrimSpace(r.Threads + " " + id)
		}
	}
	return JoinRuns(SliceRuns(runs, 0, lo), mid, SliceRuns(runs, hi, utf8.RuneCountInString(RunText(runs))))
}

type commentSegment struct {
	box mygo.Rect
	id  string
	lit bool
}

func (l *CommentLayer) Bind(el mygo.Element, runs func() []CellRun, met LineMetrics, align s.Alignment) func(mygo.InputEvent) {
	if l == nil || !el.Valid() {
		return func(mygo.InputEvent) {}
	}
	size := el.Size()
	cur := theme.Bound()
	var parts []commentSegment
	var layout *mygo.TextLayout
	var lastWidth float32
	var lastText string
	var ink, fill s.Color
	mygo.Effect(func() {
		rs := runs()
		if !slices.ContainsFunc(rs, func(r CellRun) bool { return r.Threads != "" }) {
			if len(parts) > 0 {
				parts = nil
				el.Repaint()
			}
			return
		}
		ink, fill = theme.CommentMark(cur())
		w := size.Get().Width
		if w <= 0 {
			parts = nil
			return
		}
		text := RunText(rs)
		if layout == nil || lastWidth != w || text != lastText {
			lastWidth, lastText = w, text
			layout = ParagraphLayout(text, met, align, w)
		}
		parts = parts[:0]
		start := 0
		for _, run := range rs {
			end := start + utf8.RuneCountInString(run.Text)
			id, lit, best := "", false, math.MaxInt
			for _, k := range strings.Fields(run.Threads) {
				visible, active, length := l.Lookup(k)
				if !visible {
					continue
				}
				lit = lit || active
				if length < best {
					id, best = k, length
				}
			}
			if id != "" {
				for _, r := range layout.Selection(start, end) {
					parts = append(parts, commentSegment{mygo.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}, id, lit})
				}
			}
			start = end
		}
		el.Repaint()
	})
	el.DrawOver(func(p *mygo.Painter, bounds mygo.Rect) {
		for _, piece := range parts {
			r := piece.box
			r.X += bounds.X
			r.Y += bounds.Y
			if piece.lit {
				p.Fill(r, fill, 0)
			}
			p.Fill(mygo.Rect{X: r.X, Y: r.Y + r.H - 1.5, W: r.W, H: 1.5}, ink, 0)
		}
	})
	hit := func(x, y float32) string {
		for _, piece := range parts {
			r := piece.box
			if x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H {
				return piece.id
			}
		}
		return ""
	}
	var over, press string
	var x, y float32
	move := func(id string) {
		if over == id {
			return
		}
		over = id
		l.Hover(id)
	}
	el.OnPointerMove(func(x, y float32) {
		if press == "" {
			move(hit(x, y))
		}
	}).OnHover(func(on bool) {
		if !on {
			move("")
		}
	})
	observe := func(e mygo.InputEvent) {
		if e.Button != 0 {
			return
		}
		switch e.Kind {
		case mygo.InputPointerDown:
			press = ""
			if e.Clicks <= 1 {
				press = hit(e.X, e.Y)
			}
			x, y = e.X, e.Y
		case mygo.InputPointerUp:
			id := press
			press = ""
			if !e.Canceled && id != "" && id == hit(e.X, e.Y) && absDelta(e.X-x) < 4 && absDelta(e.Y-y) < 4 {
				mygo.Current().Post(func() { l.Open(id) })
			}
		}
	}
	mygo.DynamicOn(func() string {
		rs := runs()
		if !slices.ContainsFunc(rs, func(r CellRun) bool { return r.Threads != "" }) {
			return ""
		}
		id := l.Preview()
		if id != "" && over == id {
			return id
		}
		return ""
	}, func(id string) {
		if id == "" {
			return
		}
		// Anchor the peek to the union of the marked line fragments.
		var left, top, right, bottom float32
		first := true
		for _, piece := range parts {
			if piece.id != id {
				continue
			}
			r := piece.box
			if first {
				left, top = r.X, r.Y
				first = false
			}
			left, top = min(left, r.X), min(top, r.Y)
			right, bottom = max(right, r.X+r.W), max(bottom, r.Y+r.H)
		}
		if first {
			return
		}
		anchor := mygo.Box().Style(s.Position(s.Absolute), s.Left(left), s.Top(top), s.Width(right-left), s.Height(bottom-top)).AccessHidden(true).IgnoreInput(true)
		mygo.AttachTo(anchor, mygo.Placement{Side: mygo.SideBottom, Align: s.Start, Offset: 4, EdgeMargin: 8}, func(panel mygo.Element) {
			panel.Style(s.Direction(s.Vertical), s.Width(300), mygo.Animate(&mygo.Transition{Opacity: true, Animation: mygo.Animation{Duration: 150 * time.Millisecond, Ease: mygo.Linear}}), s.Enter(s.Opacity(0)))
			panel.Children(func() { theme.WithScope(cur, func() { l.Card(id) }) })
		})
	})
	return observe
}
func absDelta(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}
