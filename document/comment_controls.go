package document

import (
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

var artIcons sync.Map

func pageGlyph(name string, size float32) {
	var svg *mygo.SVG
	if cached, ok := artIcons.Load(name); ok {
		svg = cached.(*mygo.SVG)
	} else {
		data, _ := pageArt.ReadFile("pageart/" + name + ".svg")
		svg, _ = mygo.ParseSVG(data)
		if svg == nil {
			return
		}
		artIcons.Store(name, svg)
	}
	mygo.Icon(svg).Style(s.Width(size), s.Height(size), s.TextColor(s.Palette.TextMuted), s.AlignSelf(s.Center)).IgnoreInput(true)
}

func CommentAvatar(name string) {
	glyph := "?"
	if r := []rune(strings.TrimSpace(name)); len(r) > 0 {
		glyph = strings.ToUpper(string(r[0]))
	}
	mygo.Box().Style(s.Width(28), s.Height(28), s.Radius(14), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Hex("#e5d1ff"))).Children(func() {
		mygo.Text(glyph).Style(s.FontSize(14), s.FixedLineHeight(20), s.FontWeight(500), s.TextColor(s.Hex("#661aac")))
	})
}

func CommentCard(active func() bool) mygo.Element {
	th := theme.Bound()
	return mygo.Column().Group().Style(s.Width(s.Fill), s.Padding(12), s.Gap(10), s.Radius(10), s.NoShrink(true), s.BorderWidth(1), s.Background(s.Palette.Background),
		s.Dynamic(func() s.Attr {
			t := th()
			if active() {
				return s.Of(s.BorderColor(theme.Color(t.Colors.Border)), theme.ShadowAttr(t.Shadows.Popover))
			}
			return s.BorderColor(theme.Color(t.Colors.Border))
		}))
}

func ReactionButton(change func(string)) {
	open := mygo.NewSignal(false)
	button := mygo.ButtonBase().Label(locale.AddReaction()).Tooltip(locale.Reactions()).Style(s.Width(24), s.Height(24), s.AlignSelf(s.Center), s.Align(s.Center), s.Justify(s.Center), s.Radius(5), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer))
	button.Children(func() { pageGlyph("thumbs-up", 16) })
	button.OnClick(func() { open.Set(!open.Peek()) })
	ui.Popover(open, button, func() {
		mygo.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(5, s.Fr(1))), s.Gap(4)).Children(func() {
			for _, ch := range []string{"👍", "👌", "😊", "🎉", "❤️", "👏", "🙏", "😂", "🤔", "✅"} {
				b := mygo.ButtonBase().Label(locale.ReactWith()+ch).Style(s.Width(s.Fill), s.Height(30), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover)))
				b.Children(func() { mygo.Text(ch).Style(s.FontSize(19), s.FixedLineHeight(26)) })
				b.OnClick(func() { open.Set(false); change(ch) })
			}
		})
	}, ui.PopoverProps{AriaLabel: locale.Reactions(), Padding: 8, Width: 184, AlignEnd: true})
}

func CommentComposer(text *mygo.Signal[string], hint, action string, cancel, send func()) {
	input := ui.Textarea(text, ui.FieldProps{Placeholder: hint, AriaLabel: locale.CommentText()}).Lines(1, 6)
	input.Style(s.FontSize(14), s.FixedLineHeight(21), s.MinHeight(32), s.Padding(6, 9))
	input.OnTextKey(func(k mygo.TextKey) bool {
		if input.Composing() {
			return false
		}
		if k.Key == mygo.KeyEscape {
			cancel()
			return true
		}
		if k.Key == mygo.KeyEnter && k.Mods&mygo.Shift == 0 {
			send()
			return true
		}
		return false
	})
	input.AutoFocus()
	mygo.Current().Post(func() {
		if input.Valid() {
			input.Focus()
			end := len([]rune(text.Peek()))
			input.SetTextSelection(end, end)
			input.ScrollIntoView(mygo.ScrollIntoViewOptions{NearestContainer: true})
		}
	})
	mygo.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Button(locale.Cancel(), ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM, AriaLabel: locale.CancelComment()}).OnClick(cancel)
		ui.Button(action, ui.ButtonProps{Size: ui.SizeSM, DisabledWhen: func() bool { return strings.TrimSpace(text.Get()) == "" }}).OnClick(send)
	})
}
