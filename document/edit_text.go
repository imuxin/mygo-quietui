package document

import (
	"slices"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

// SelectionRange identifies blocks independently of row virtualization.
// A whole block selection includes hidden descendants. Partial endpoints use runes.
type SelectionRange struct {
	First, Last string
	Start, End  int
	Whole       bool
}

// TextRuns and RichRuns reuse the table cell wire format to keep clipboard,
// ordinary paragraphs and table content interoperable.
func TextRuns(text RichText) []CellRun {
	line := savedLine(Rich(text...))
	if len(line.Runs) == 0 && len(text) > 0 {
		return []CellRun{{Text: line.Text, Bold: line.Bold, Italic: line.Italic, Strike: line.Strike, Underline: line.Underline}}
	}
	return line.Runs
}
func RichRuns(runs []CellRun) RichText { return (CellLine{Runs: runs}).block().Text }
func RunText(runs []CellRun) string {
	var b strings.Builder
	for _, r := range runs {
		b.WriteString(r.Text)
	}
	return b.String()
}
func SliceRuns(runs []CellRun, start, end int) []CellRun {
	var out []CellRun
	for _, r := range runs {
		if end <= 0 {
			break
		}
		n := utf8.RuneCountInString(r.Text)
		if start < n && start < end {
			if r.Kind != "" && (start > 0 || end < n) {
				// An explicit edit inside an object turns that fragment into editable
				// text. Never duplicate its action or resource onto either half.
				r = CellRun{Text: r.Text}
			}
			r.Text = string([]rune(r.Text)[max(0, start):min(n, end)])
			out = append(out, r)
		}
		start -= n
		end -= n
	}
	return out
}
func JoinRuns(parts ...[]CellRun) []CellRun {
	var out []CellRun
	for _, part := range parts {
		for _, run := range part {
			if run.Text == "" {
				continue
			}
			if len(out) > 0 && run.Kind == "" {
				prev := &out[len(out)-1]
				match := run
				match.Text = prev.Text
				if *prev == match {
					prev.Text += run.Text
					continue
				}
			}
			out = append(out, run)
		}
	}
	return out
}

// UpdateRuns keeps marks outside one native edit and carries typing style
// forward, without treating a pasted object as ordinary text.
func UpdateRuns(runs []CellRun, text string) []CellRun {
	old := []rune(RunText(runs))
	next := []rune(text)
	i := 0
	for i < min(len(next), len(old)) && old[i] == next[i] {
		i++
	}
	a, b := len(old), len(next)
	for a > i && b > i && old[a-1] == next[b-1] {
		a--
		b--
	}
	prefix := SliceRuns(runs, 0, i)
	var inserted CellRun
	if len(prefix) > 0 {
		inserted = prefix[len(prefix)-1]
		if inserted.Kind != "" {
			inserted = CellRun{}
		}
	}
	// An insertion at the end of a comment does not extend its quote.
	if inserted.Threads != "" && a == i {
		suffix := SliceRuns(runs, a, a+1)
		if len(suffix) == 0 {
			inserted.Threads = ""
		} else {
			ids := strings.Fields(inserted.Threads)
			keep := strings.Fields(suffix[0].Threads)
			inserted.Threads = strings.Join(slices.DeleteFunc(ids, func(id string) bool { return !slices.Contains(keep, id) }), " ")
		}
	}
	inserted.Text = string(next[i:b])
	return JoinRuns(prefix, []CellRun{inserted}, SliceRuns(runs, a, len(old)))
}

func StyleRuns(runs []CellRun, lo, hi int, mark string) []CellRun {
	mid := SliceRuns(runs, lo, hi)
	if len(mid) == 0 {
		return slices.Clone(runs)
	}
	first := mid[0]
	for i := range mid {
		r := &mid[i]
		switch mark {
		case "**":
			r.Bold = !first.Bold
		case "*":
			r.Italic = !first.Italic
		case "~~":
			r.Strike = !first.Strike
		case "_":
			r.Underline = !first.Underline
		case "\x60":
			r.Code = !first.Code
		case "==":
			if first.Background == "" {
				r.Background = "#fff1a8"
			} else {
				r.Background = ""
			}
		case "$":
			if first.Kind == "equation" {
				r.Kind = ""
			} else {
				r.Kind = "equation"
			}
		}
	}
	return JoinRuns(SliceRuns(runs, 0, lo), mid, SliceRuns(runs, hi, utf8.RuneCountInString(RunText(runs))))
}
func RunRanges(runs []CellRun) []mygo.TextRange {
	var out []mygo.TextRange
	pos := 0
	for _, r := range runs {
		end := pos + utf8.RuneCountInString(r.Text)
		t := mygo.TextRange{Start: pos, End: end}
		if r.Bold {
			t.Weight = 700
		}
		if r.Color != "" {
			t.Color, _ = s.ParseHex(r.Color)
		}
		if r.Link != "" && r.Color == "" {
			t.Color = s.Palette.Accent
		}
		if r.Comment != "" {
			t.Background = s.Palette.Selection
		}
		if r.Background != "" {
			t.Background, _ = s.ParseHex(r.Background)
		}
		if r.Code || r.Kind != "" {
			t.Background = s.Palette.SurfaceHover
			t.Radius = 3
			t.PaddingX = 3
		}
		out = append(out, t)
		pos = end
	}
	return out
}

// ObserveRange uses pointer capture: a release over a different paragraph
// belongs to the field where the drag began. A normal in-field drag remains
// under the platform's selection and IME handling.
func ObserveRange(field *mygo.TextAreaElement, id string, hit func(string, float32, float32) int, fields map[string]*mygo.TextAreaElement, show func(SelectionRange, bool)) {
	pressed := false
	start := 0
	var preview SelectionRange
	field.OnPointer(func(ev mygo.PointerEvent) {
		switch ev.Kind {
		case mygo.PointerPress:
			pressed = ev.Button == 0 && ev.Mods&mygo.Alt == 0
			preview = SelectionRange{}
			if pressed {
				start = hit(id, ev.X, ev.Y)
			}
		case mygo.PointerCancel:
			pressed = false
			if preview.First != "" {
				show(SelectionRange{}, false)
			}
		case mygo.PointerMove, mygo.PointerRelease:
			if !pressed {
				return
			}
			release := ev.Kind == mygo.PointerRelease
			if release {
				pressed = false
			}
			r := field.Bounds()
			if ev.Window.Y >= r.Y && ev.Window.Y < r.Y+r.H && ev.Window.X >= r.X && ev.Window.X < r.X+r.W {
				if preview.First != "" {
					preview = SelectionRange{}
					show(preview, false)
				}
				return
			}
			nearest := float32(1e9)
			for key, other := range fields {
				if key == id || !other.Valid() {
					continue
				}
				box := other.Bounds()
				if ev.Window.Y < box.Y || ev.Window.Y >= box.Y+box.H {
					continue
				}
				dx := max(0, box.X-ev.Window.X, ev.Window.X-box.X-box.W)
				if dx >= nearest {
					continue
				}
				nearest = dx
				end := hit(key, ev.Window.X-box.X, ev.Window.Y-box.Y)
				preview = SelectionRange{First: id, Last: key, Start: start, End: end}
				if box.Y < r.Y || box.Y == r.Y && box.X < r.X {
					preview = SelectionRange{First: key, Last: id, Start: end, End: start}
				}
			}
			if preview.First == "" {
				return
			}
			if release {
				drag := preview
				mygo.Current().Post(func() {
					if field.Valid() {
						field.SetTextSelection(drag.Start, drag.Start)
						show(drag, true)
					}
				})
			} else {
				show(preview, false)
			}
		}
	})
}
