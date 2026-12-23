package settings

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

func Navigation(draw func()) mygo.Element {
	return ui.ScrollArea(nil, func() {
		mygo.Column().Style(s.Width(s.Fill), s.Padding(12, 14, 20), s.Gap(1)).Children(draw)
	}, ui.ScrollAreaProps{AriaLabel: locale.SettingsNavigation()}).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
}

func Category(title string) {
	mygo.Text(title).Style(s.Padding(10, 8, 6), s.FontSize(13), s.FontWeight(600), s.FixedLineHeight(19), s.TextColor(s.Palette.TextMuted))
}
func NavItem(key string, title func() string, glyph icon.Name, selected func() bool, choose func()) {
	cur := theme.Bound()
	row := mygo.ButtonBase().Key(key).Label(title).AccessSelected(selected).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Height(30), s.Align(s.Center), s.Justify(s.Start), s.Radius(9), s.Gap(10), s.PaddingX(7), s.FontSize(13),
		s.Dynamic(func() s.Attr {
			ink := theme.Color(cur().Colors.Foreground)
			if selected() {
				return s.Of(s.Background(ink.Alpha(.075)), s.TextColor(ink))
			}
			return s.Of(s.TextColor(ink.Alpha(.86)), s.Hover(s.Background(ink.Alpha(.045))))
		}))
	row.Children(func() { icon.Glyph(glyph, 18, s.Color{}); mygo.Text(title) })

	row.OnClick(choose)
}

// Body supplies a responsive breakpoint based on the actual pane width.
func Body(draw func(narrow func() bool)) mygo.Element {
	root := mygo.Column().Key("settings").Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.MinWidth(0))
	size := root.Size()
	root.Children(func() { draw(func() bool { return size.Get().Width < 510 }) })
	return root
}

func Content(title func() string, action func(), narrow func() bool, draw func()) {
	ui.ScrollArea(nil, func() {
		mygo.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(24, 32, 64), s.When(narrow, s.PaddingX(16))).Children(func() {
			mygo.Column().Style(s.Width(s.Fill), s.MaxWidth(640), s.Gap(28)).Children(func() {
				mygo.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.PaddingX(4)).Children(func() {
					mygo.Text(title).Role(mygo.RoleHeading).Level(1).Style(s.FontWeight(600), s.FontSize(22), s.FixedLineHeight(28))
					if action != nil {
						action()
					}
				})
				mygo.Column().Style(s.Width(s.Fill), s.Gap(28)).Children(draw)
			})
		})
	}, ui.ScrollAreaProps{AriaLabel: locale.CurrentPage()}).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
}

// Row shares Quiet's baseline, wrapping and vertically centered control area.
type Row struct {
	Key, Label, Description string
	Draw, Trailing          func()
	Stack                   bool
}

func Group(title string, action func(), narrow func() bool, rows ...Row) {
	if len(rows) == 0 {
		return
	}
	cur := theme.Bound()
	mygo.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		if title != "" || action != nil {
			heading := mygo.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween))
			// Reserve the reset action's height before the first change.
			if action != nil {
				heading.Style(s.MinHeight(28))
			}
			heading.Children(func() {
				mygo.Text(title).Role(mygo.RoleHeading).Level(2).Style(s.PaddingX(4), s.FontSize(13), s.FixedLineHeight(18), s.FontWeight(600), s.TextColor(func() s.Color { return theme.Color(cur().Colors.Foreground).Alpha(.85) }))
				if action != nil {
					action()
				}
			})
		}
		ui.Card(func() {
			for i, r := range rows {
				if i > 0 {
					ui.Separator()
				}
				row := mygo.Row().Style(s.Width(s.Fill), s.Padding(14, 16), s.Align(s.Center), s.Gap(14))
				if r.Stack {
					row.Style(s.When(narrow, s.Direction(s.Vertical), s.Align(s.Start), s.Gap(8)))
				}
				row.Children(func() {
					text := mygo.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4))
					if r.Stack {
						text.Style(s.When(narrow, s.Width(s.Fill)))
					}
					text.Children(func() {
						caption := mygo.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6))
						if r.Trailing != nil {
							caption.Style(s.MinHeight(24))
						}
						caption.Children(func() {
							mygo.Text(r.Label).Style(s.MinWidth(0), s.FontSize(14), s.FontWeight(500), s.FixedLineHeight(21))
							if r.Trailing != nil {
								r.Trailing()
							}
						})
						if r.Description != "" {
							mygo.Text(r.Description).Style(s.FontSize(14), s.FixedLineHeight(20), s.TextColor(func() s.Color { return theme.Color(cur().Colors.MutedForeground) }))
						}
					})
					if r.Draw != nil {
						mygo.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(8), s.MaxWidth(s.Percent(100))).Children(r.Draw)
					}
				})
			}
		}).Style(s.Width(s.Fill))
	})
}
