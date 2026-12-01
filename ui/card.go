package ui

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
)

// Card holds its children in a column on a raised surface with Quiet's frame edge.
func Card(c *mygo.Context, children func()) mygo.Element {
	el := mygo.Column(c)
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	el.FontSize(t.Geo.Body).TextColor(theme.Color(t.Colors.Foreground))
	theme.Surface(el, theme.Color(t.Colors.Card), t.Geo.CardRadius)
	return theme.ApplyShadow(el, t.Shadows.Frame).Children(func() { raisedControls(c, children) })
}

// Item is a card row with a title, optional description and trailing actions.
func Item(c *mygo.Context, title, description string, actions func()) mygo.Element {
	row := mygo.Row(c).FillWidth().Padding(14, 16).AlignItems(mygo.Center).Justify(mygo.SpaceBetween).Gap(14)
	return row.Children(func() {
		t := theme.Current(c)
		mygo.Column(c).MinWidth(0).Grow(1).Gap(4).Children(func() {
			mygo.Text(c, title).FontSize(t.Geo.Body).LineHeight(1.375).TextColor(theme.Color(t.Colors.Foreground))
			if description != "" {
				Label(c, description, LabelProps{Muted: true})
			}
		})
		if actions != nil {
			mygo.Row(c).Shrink(0).Gap(8).AlignItems(mygo.Center).Children(actions)
		}
	})
}

type SeparatorProps struct{ Vertical bool }

// Separator draws a one-point horizontal or vertical rule that stretches across its container.
func Separator(c *mygo.Context, props ...SeparatorProps) mygo.Element {
	p := controlOption(props)
	el := mygo.Box(c).Shrink(0).Role(mygo.RoleSeparator)
	if !el.Valid() {
		return el
	}
	el.Background(theme.Color(theme.Current(c).Colors.Border))
	if p.Vertical {
		return el.Width(1).AlignSelf(mygo.Stretch).Orientation(mygo.Vertical)
	}
	return el.Height(1).FillWidth().Orientation(mygo.Horizontal)
}
