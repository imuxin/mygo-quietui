package ui

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
)

// Card holds its children in a column on a raised surface with Quiet's frame edge.
func Card(children func()) mygo.Element {
	el := mygo.Column()
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	el.Style(s.Dynamic(func() s.Attr {
		t := curTheme()
		return s.Of(
			s.FontSize(t.Geo.Body),
			s.TextColor(theme.Color(t.Colors.Foreground)),
			theme.ShadowAttr(t.Shadows.Frame),
		)
	}))
	theme.SurfaceFunc(el,
		func() s.Color { return theme.Color(curTheme().Colors.Card) },
		func() float32 { return curTheme().Geo.CardRadius },
	)
	return el.Children(func() { raisedControls(children) })
}

// Item is a card row with a title, optional description and trailing actions.
func Item(title, description string, actions func()) mygo.Element {
	row := mygo.Row().Style(
		s.Width(s.Fill), s.Padding(14, 16), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(14),
	)
	if !row.Valid() {
		return row
	}
	curTheme := theme.Bound()
	return row.Children(func() {
		mygo.Column().Style(s.MinWidth(0), s.Grow(1), s.Gap(4)).Children(func() {
			mygo.Text(title).Style(s.Dynamic(func() s.Attr {
				t := curTheme()
				return s.Of(
					s.FontSize(t.Geo.Body), s.LineHeight(1.375),
					s.TextColor(theme.Color(t.Colors.Foreground)),
				)
			}))
			if description != "" {
				Label(description, LabelProps{Muted: true})
			}
		})
		if actions != nil {
			mygo.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(actions)
		}
	})
}

type SeparatorProps struct{ Vertical bool }

// Separator draws a one-point horizontal or vertical rule that stretches across its container.
func Separator(props ...SeparatorProps) mygo.Element {
	p := controlOption(props)
	el := mygo.Box().Style(s.NoShrink(true)).Role(mygo.RoleSeparator)
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	el.Style(s.Dynamic(func() s.Attr {
		return s.Background(theme.Color(curTheme().Colors.Border))
	}))
	if p.Vertical {
		return el.Style(s.Width(1), s.AlignSelf(s.Stretch)).Orientation(mygo.Vertical)
	}
	return el.Style(s.Height(1), s.Width(s.Fill)).Orientation(mygo.Horizontal)
}
