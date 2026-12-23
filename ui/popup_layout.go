package ui

import (
	"cmp"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

// MenuText applies the host's menu typography to standard and custom lists.
func MenuText(m token.MenuGeometry) s.Attr {
	a := s.Of(s.FontSize(m.FontSize), s.FixedLineHeight(m.LineHeight))
	if m.Family != "" {
		a = s.Of(a, s.Font(m.Family))
	}
	if m.FontWeight > 0 {
		a = s.Of(a, s.FontWeight(s.Weight(m.FontWeight)))
	}
	return a
}

// PopoverContent scopes field, button and choice metrics to a floating
// panel. Deferred views, including virtual rows, inherit the same theme.
// Hosts without a popover geometry keep their ordinary control sizes.
func PopoverContent(draw func()) mygo.Element {
	get := theme.Bound()
	var base, derived *token.Theme
	current := func() *token.Theme {
		t := get()
		if t == base {
			return derived
		}
		base, derived = t, t
		if t.Geo.Popover != (token.PopoverGeometry{}) {
			copy := *t
			g := &copy.Geo
			m, p := g.ResolvedMenu(), g.Popover
			g.Body, g.Caption = m.FontSize, m.ShortcutSize
			g.ControlHeight = cmp.Or(p.ControlHeight, g.ControlHeight)
			g.SmallHeight = cmp.Or(p.SmallHeight, g.SmallHeight)
			g.ToolHeight = m.RowHeight
			derived = &copy
		}
		return derived
	}
	return theme.ScopedFunc(current, draw).Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Background(s.Transparent),
		s.Dynamic(func() s.Attr {
			t := current()
			if t.Geo.Popover == (token.PopoverGeometry{}) {
				return s.Attr{}
			}
			return MenuText(t.Geo.ResolvedMenu())
		}))
}
