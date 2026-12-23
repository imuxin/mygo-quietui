package document

import (
	"unicode"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type paintSample struct {
	enabled, repeat                 bool
	bold, italic, strike, underline bool
	colors                          ColorPair
	kind                            string
}

func (f tableFormat) pickFormat() paintSample {
	r := f.sample()
	p := paintSample{enabled: true, bold: r.Bold, italic: r.Italic, strike: r.Strike, underline: r.Underline, colors: ColorPair{r.Color, r.Background}}
	if f.text != nil && f.text.full() {
		switch k := blockType(f.text.block); k {
		case "text", "h1", "h2", "h3", "h4", "h5", "ordered", "bullet", "todo":
			p.kind = k
		}
	}
	return p
}
func (p paintSample) apply(r *CellRun) {
	r.Bold, r.Italic, r.Underline, r.Strike = p.bold, p.italic, p.underline, p.strike
	r.Color, r.Background = p.colors.Text, p.colors.Background
}
func (f tableFormat) paint(p paintSample) {
	if f.text == nil {
		f.change(p.apply)
		return
	}
	rs := f.text.selected()
	for i := range rs {
		p.apply(&rs[i])
	}
	f.text.replace(rs, p.kind)
}

func (f tableFormat) painter() {
	tools := f.t.Tools
	double := false
	toolButton("paint-roller", locale.FormatPainter(), "⌘ Control Shift C", func() bool { return tools.brush.Get().enabled }, false).OnPointer(func(ev mygo.PointerEvent) {
		if ev.Kind == mygo.PointerPress {
			double = ev.Clicks >= 2
		}
	}).OnClick(func() {
		p := tools.brush.Peek()
		switch {
		case double && p.enabled:
			p.repeat = true
		case p.enabled:
			p = paintSample{}
		default:
			p = f.pickFormat()
			p.repeat = double
		}
		double = false
		tools.brush.Set(p)
		f.text.focus()
	})
}

func (t *TableTools) cancelBrush() bool {
	if !t.brush.Peek().enabled {
		return false
	}
	t.brush.Set(paintSample{})
	return true
}
func (t *TableTools) brushCursor(grid mygo.Element, over *mygo.Signal[bool]) {
	pos := mygo.NewSignal(mygo.Point{})
	grid.OnPointerMove(func(x, y float32) {
		if t.brush.Peek().enabled {
			bounds := grid.Bounds()
			pos.Set(mygo.Point{X: bounds.X + x, Y: bounds.Y + y})
		}
	})
	cur := theme.Bound()
	mygo.Show(func() bool { return t.brush.Get().enabled && over.Get() }, func() {
		// A window overlay keeps the roller visible beyond the last grid row.
		mygo.Overlay(func() {
			mygo.Box().IgnoreInput(true).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(18), s.Height(18), s.Radius(4), s.Justify(s.Center), s.Align(s.Center),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Background(theme.Color(cur().Colors.Popover)), s.TextColor(theme.Color(cur().Colors.Foreground)), theme.ShadowAttr(cur().Shadows.Popover))
				}),
				mygo.LivePose(func() s.Transform { p := pos.Get(); return s.Transform{X: p.X + 8, Y: p.Y + 10} })).Children(func() { icon.Glyph("paint-roller", 14, s.Color{}) })
		})
	})
}

// On a plain click the painter targets a word. Paragraph formats extend
// to the entire target paragraph. Explicit ranges always win.
func (p paintSample) extent(text string, lo, hi int) (int, int) {
	if lo < hi {
		return lo, hi
	}
	runes := []rune(text)
	if p.kind != "" {
		return 0, len(runes)
	}
	word := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '_' }
	for lo > 0 && word(runes[lo-1]) {
		lo--
	}
	for hi < len(runes) && word(runes[hi]) {
		hi++
	}
	return lo, hi
}

func (f tableFormat) shortcut(mod mygo.Modifiers, key mygo.Key) bool {
	tools := f.t.Tools
	switch mod {
	case mygo.Cmd:
		switch key {
		case mygo.KeyB:
			f.toggle("bold")
		case mygo.KeyI:
			f.toggle("italic")
		case mygo.KeyU:
			f.toggle("underline")
		case mygo.KeyK:
			if f.text == nil {
				return false
			}
			f.text.link.Set(true)
		default:
			return false
		}
	case mygo.Cmd | mygo.Shift:
		if key == mygo.KeyX {
			f.toggle("strikethrough")
			return true
		}
		a, ok := AlignmentKey(mod, key, false)
		if !ok {
			return false
		}
		f.changeBlock(func(b *Block) { b.Align = a })
	case mygo.Ctrl | mygo.Cmd:
		if key != mygo.KeyC {
			return false
		}
		f.toggle("code")
	case mygo.Cmd | mygo.Alt:
		if key == mygo.KeyM && f.text != nil {
			if f.text.startComment != nil {
				f.text.startComment()
			} else {
				f.text.comment.Set(true)
			}
			return true
		}
		if key != mygo.KeyH {
			return false
		}
		f.applyPair(tools.Colors.Peek().last())
	case mygo.Ctrl | mygo.Alt:
		if key < mygo.Key1 || key > mygo.Key8 {
			return false
		}
		p := tools.Colors.Peek().Presets[key-mygo.Key1]
		if p == (ColorPair{}) {
			return false
		}
		f.applyPair(p)
	case mygo.Ctrl | mygo.Cmd | mygo.Shift:
		switch key {
		case mygo.KeyC:
			tools.copied = f.pickFormat()
		case mygo.KeyV:
			if !tools.copied.enabled {
				return false
			}
			f.paint(tools.copied)
		default:
			return false
		}
	default:
		return false
	}
	return true
}
