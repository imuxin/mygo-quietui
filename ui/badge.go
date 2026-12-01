package ui

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

type BadgeVariant uint8

const (
	BadgeSecondary BadgeVariant = iota
	BadgePrimary
	BadgeOutline
	BadgeDestructive
	BadgeChip
	BadgeColored
)

type BadgeProps struct {
	Variant BadgeVariant
	// Chip indexes the theme's nine option colors. Other indexes use its neutral color.
	Chip int
	// Colors supplies the fill and ink for BadgeColored.
	Colors token.ColorPair
	// Closable adds a trailing cross and makes the badge keyboard and pointer activatable.
	Closable  bool
	AriaLabel string
}

// Badge displays a category or status. For a closable badge, remove the item when Clicked reports activation.
func Badge(c *mygo.Context, text string, props ...BadgeProps) mygo.Element {
	p := controlOption(props)
	var el mygo.Element
	if p.Closable {
		el = mygo.ButtonBase(c).Label(controlName(p.AriaLabel, text)).Cursor(mygo.CursorPointer)
	} else {
		el = mygo.Row(c)
	}
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	fill, ink := t.Colors.Secondary, t.Colors.Foreground
	switch p.Variant {
	case BadgePrimary:
		fill, ink = t.Colors.Primary, t.Colors.PrimaryForeground
	case BadgeOutline:
		fill = token.Color{}
		el.Border(1, theme.Color(t.Colors.Border))
	case BadgeDestructive:
		fill, ink = t.Colors.DestructiveSoft, t.Colors.Destructive
	case BadgeChip:
		i := p.Chip
		if i < 0 || i >= len(t.Colors.Chips) {
			i = len(t.Colors.Chips) - 1
		}
		pair := t.Colors.Chips[i]
		fill, ink = pair.Fill, pair.Ink
	case BadgeColored:
		fill, ink = p.Colors.Fill, p.Colors.Ink
	}
	el.Height(20).MaxWidth(180).AlignSelf(mygo.Start).AlignItems(mygo.Center).Gap(4).PaddingX(8).
		Radius(10).Background(theme.Color(fill)).FontSize(t.Geo.Caption).TextColor(theme.Color(ink))
	if p.Closable {
		el.PaddingEnd(6)
		controlFocus(el, t)
	}
	return el.Children(func() {
		mygo.Text(c, text).SingleLine().MinWidth(0)
		if p.Closable {
			icon.Glyph(c, "x", 12, theme.Color(ink)).AccessHidden(true)
		}
	})
}

// Kbd displays a single key. Its text remains available to assistive technology.
func Kbd(c *mygo.Context, key string) mygo.Element {
	el := mygo.Row(c)
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	el.Height(20).MinWidth(20).PaddingX(4).AlignSelf(mygo.Start).Shrink(0).Center().
		FontSize(t.Geo.Caption).TextColor(theme.Color(t.Colors.MutedForeground))
	return theme.Surface(el, theme.Color(t.Colors.Muted), t.Geo.RowRadius).Children(func() { mygo.Text(c, key).SingleLine() })
}

// KbdGroup shows simultaneous keys side by side and inserts an arrow between successive strokes.
func KbdGroup(c *mygo.Context, strokes ...[]string) mygo.Element {
	el := mygo.Row(c).Gap(4).AlignItems(mygo.Center).AlignSelf(mygo.Start)
	return el.Children(func() {
		t := theme.Current(c)
		previous := false
		for _, keys := range strokes {
			if len(keys) == 0 {
				continue
			}
			if previous {
				mygo.Text(c, "→").FontSize(t.Geo.Caption).TextColor(theme.Color(t.Colors.MutedForeground))
			}
			for _, key := range keys {
				Kbd(c, key)
			}
			previous = true
		}
	})
}
