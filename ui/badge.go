package ui

import (
	s "github.com/egoist/mygo/style"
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

// Badge displays a category or status. For a closable badge, attach OnClick to remove the item.
func Badge(text string, props ...BadgeProps) mygo.Element {
	p := controlOption(props)
	var el mygo.Element
	if p.Closable {
		el = mygo.ButtonBase().Label(controlName(p.AriaLabel, text)).Style(s.Cursor(s.CursorPointer))
	} else {
		el = mygo.Row()
	}
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	colors := func(t *token.Theme) (fill, ink token.Color) {
		fill, ink = t.Colors.Secondary, t.Colors.Foreground
		switch p.Variant {
		case BadgePrimary:
			fill, ink = t.Colors.Primary, t.Colors.PrimaryForeground
		case BadgeOutline:
			fill = token.Color{}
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
		return fill, ink
	}
	el.Style(
		s.Direction(s.Horizontal),
		s.Height(20), s.MaxWidth(180), s.AlignSelf(s.Start), s.Align(s.Center),
		s.Gap(4), s.PaddingX(8), s.Radius(10),
		s.Dynamic(func() s.Attr {
			t := curTheme()
			fill, ink := colors(t)
			attrs := []s.Attr{
				s.Background(theme.Color(fill)),
				s.FontSize(t.Geo.Caption),
				s.TextColor(theme.Color(ink)),
			}
			if p.Variant == BadgeOutline {
				attrs = append(attrs, s.BorderWidth(1), s.BorderColor(theme.Color(t.Colors.Border)))
			}
			return s.Of(attrs...)
		}),
	)
	if p.Closable {
		el.Style(s.PaddingEnd(6))
		controlFocus(el, false)
	}
	return el.Children(func() {
		mygo.Text(text).Style(s.SingleLine(true), s.MinWidth(0))
		if p.Closable {
			icon.Glyph("x", 12, s.Transparent).
				Style(s.TextColor(func() s.Color { _, ink := colors(curTheme()); return theme.Color(ink) })).
				AccessHidden(true)
		}
	})
}

// Kbd displays a single key. Its text remains available to assistive technology.
func Kbd(key string) mygo.Element {
	el := mygo.Row()
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	el.Style(
		s.Height(20), s.MinWidth(20), s.PaddingX(4), s.AlignSelf(s.Start), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			t := curTheme()
			return s.Of(s.FontSize(t.Geo.Caption), s.TextColor(theme.Color(t.Colors.MutedForeground)))
		}),
	)
	return theme.SurfaceFunc(el,
		func() s.Color { return theme.Color(curTheme().Colors.Muted) },
		func() float32 { return curTheme().Geo.RowRadius },
	).Children(func() { mygo.Text(key).Style(s.SingleLine(true)) })
}

// KbdGroup shows simultaneous keys side by side and inserts an arrow between successive strokes.
func KbdGroup(strokes ...[]string) mygo.Element {
	el := mygo.Row().Style(s.Gap(4), s.Align(s.Center), s.AlignSelf(s.Start))
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	return el.Children(func() {
		previous := false
		for _, keys := range strokes {
			if len(keys) == 0 {
				continue
			}
			if previous {
				mygo.Text("→").Style(s.Dynamic(func() s.Attr {
					t := curTheme()
					return s.Of(s.FontSize(t.Geo.Caption), s.TextColor(theme.Color(t.Colors.MutedForeground)))
				}))
			}
			for _, key := range keys {
				Kbd(key)
			}
			previous = true
		}
	})
}
