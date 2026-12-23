package document

import (
	"cmp"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// EditContainer lays out the actual child flow. A quote has no separate
// text field. The emoji is centered on the callout's first line.
func EditContainer(call *Callout, height float32, change func(Callout), body func()) {
	EditContainerIn(nil, call, height, change, body)
}

func EditContainerIn(readOnly ui.ReadOnly, call *Callout, height float32, change func(Callout), body func()) {
	cur := theme.Bound()
	row := mygo.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start), s.Gap(6))
	if call == nil {
		row.Style(s.BorderWidth(0, 0, 0, 2), s.BorderColor(s.Palette.Border), s.PaddingStart(12), s.TextColor(s.Palette.TextMuted))
		row.Children(func() { mygo.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(body) })
		return
	}
	palette := mygo.NewSignal(*call)
	row.Style(s.Padding(14), s.Radius(8), s.BorderWidth(1), s.Dynamic(func() s.Attr {
		v := palette.Get()
		th := cur()
		if !v.Fill.IsSet() {
			v.Fill = theme.Color(th.Colors.Callout)
		}
		if !v.Border.IsSet() {
			v.Border = s.Hex("#f4d6ae")
		}
		if !v.Ink.IsSet() {
			v.Ink = theme.Color(th.Colors.CalloutInk)
		}
		return s.Of(s.Background(v.Fill), s.BorderColor(v.Border), s.TextColor(v.Ink))
	}))
	hover, open := mygo.NewSignal(false), mygo.NewSignal(false)
	var hide func()
	enter := func(over bool) {
		if hide != nil {
			hide()
			hide = nil
		}
		if over {
			hover.Set(true)
			return
		}
		hide = mygo.Current().After(140*time.Millisecond, func() { hover.Set(false); hide = nil })
	}
	mygo.OnCleanup(func() {
		if hide != nil {
			hide()
		}
	})
	row.OnHover(enter)
	update := func(fn func(*Callout)) {
		next := palette.Peek()
		fn(&next)
		if next == palette.Peek() {
			return
		}
		palette.Set(next)
		change(next)
	}
	row.Children(func() {
		emoji := mygo.NewSignal(cmp.Or(call.Emoji, "💡"))
		readOnly.Lock(EmojiPicker(emoji, height, func(value string) { emoji.Set(value); update(func(v *Callout) { v.Emoji = value }) }))
		mygo.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(body)
		mygo.Show(func() bool { return (hover.Get() || open.Get()) && !readOnly.Active() }, func() {
			mygo.AttachTo(row, mygo.Placement{Side: mygo.SideTop, Align: s.Center, Offset: 9, EdgeMargin: 8}, func(panel mygo.Element) {
				panel.OnHover(enter).Children(func() {
					ui.Toolbar(func() {
						var items []ui.MenuItem
						for i, label := range []string{locale.TextColor(), locale.BackgroundColor(), locale.BorderColor()} {
							items = append(items, ui.MenuItem{Label: label, Children: ColorActions(func(value string) {
								color, _ := s.ParseHex(value)
								update(func(v *Callout) {
									switch i {
									case 0:
										v.Ink = color
									case 1:
										if color.IsSet() {
											color = color.Alpha(.12)
										}
										v.Fill = color
									case 2:
										v.Border = color
									}
								})
							})})
						}
						ui.Menu(open, locale.CalloutColors(), items, ui.MenuProps{Icon: "palette", IconOnly: true})
					})
				})
			})
		})
	})
}

// CalloutColors stores authored values only. Theme defaults stay unset.
func CalloutColors(c Callout) (ink, fill, border string) {
	return storedColor(c.Ink), storedColor(c.Fill), storedColor(c.Border)
}
