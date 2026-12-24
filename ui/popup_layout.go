package ui

import (
	"cmp"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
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

// PopoverSurface applies Quiet's floating panel surface, corner radius, shadow,
// foreground typography, dialog role and viewport width clamping to panel.
// Callers keep ownership of PopoverBase triggers, scrolling and dismissal.
func PopoverSurface(panel mygo.Element, label string, width func() float32) mygo.Element {
	cur := theme.Bound()
	winSize := mygo.Current().Size()
	panel.Style(
		s.Direction(s.Vertical),
		s.Width(func() s.Length {
			w := float32(288)
			if width != nil {
				w = width()
			}
			return s.Px(min(w, max(0, winSize.Get().Width-16)))
		}),
		s.TextColor(func() s.Color { return theme.Color(cur().Colors.Foreground) }),
		s.FontSize(func() float32 { return cur().Geo.Body }),
		s.Dynamic(func() s.Attr { return theme.ShadowAttr(cur().Shadows.Popover) }),
	).Role(mygo.RoleDialog).Label(label)
	theme.SurfaceFunc(panel,
		func() s.Color { return theme.Color(cur().Colors.Popover) },
		func() float32 { return cur().Geo.ControlRadius },
	)
	return panel
}

type menuRowLook struct {
	curTheme    func() *token.Theme
	active      func() bool
	destructive bool
	hoverFill   bool
	multiline   bool
	includeText bool
}

func (l menuRowLook) fillColor(t *token.Theme) s.Color {
	if l.destructive {
		return theme.Color(t.Colors.DestructiveSoft)
	}
	return theme.Color(t.Colors.Accent)
}

func (l menuRowLook) inkColor(t *token.Theme, hi bool) s.Color {
	if l.destructive {
		return theme.Color(t.Colors.Destructive)
	}
	if hi {
		return theme.Color(t.Colors.AccentForeground)
	}
	return theme.Color(t.Colors.Foreground)
}

// applyMenuRow shares row metrics, text color and continuous-corner highlight
// material across Menu, Select and ChoiceRow while leaving native role and
// focus behavior to each caller.
func applyMenuRow(row mygo.Element, l menuRowLook) {
	isActive := func() bool { return l.active != nil && l.active() }
	row.Style(
		s.Direction(s.Horizontal), s.NoShrink(true), s.Align(s.Center),
		s.Radius(func() float32 { return max(0, l.curTheme().Geo.ResolvedMenu().RowRadius) }),
		s.Dynamic(func() s.Attr {
			t := l.curTheme()
			mg := t.Geo.ResolvedMenu()
			attrs := []s.Attr{s.PaddingX(mg.PaddingX), s.Gap(mg.Gap)}
			if l.includeText {
				attrs = append(attrs, MenuText(mg))
			}
			if l.multiline {
				attrs = append(attrs, s.MinHeight(mg.RowHeight), s.PaddingY(6))
			} else {
				attrs = append(attrs, s.Height(mg.RowHeight))
			}
			attrs = append(attrs, s.TextColor(l.inkColor(t, isActive())))
			if l.hoverFill {
				attrs = append(attrs, s.Hover(s.TextColor(l.inkColor(t, true))))
			}
			return s.Of(attrs...)
		}),
	)
	row.MaterialFunc(func() mygo.Material {
		t := l.curTheme()
		fill := l.fillColor(t)
		if isActive() {
			return theme.ContinuousFill(fill)
		}
		if l.hoverFill {
			return theme.ContinuousHoverFill(s.Transparent, fill)
		}
		return nil
	})
}

func menuCheckGlyph(curTheme func() *token.Theme, checked func() bool, reserve bool) {
	size := func() float32 { return curTheme().Geo.ResolvedMenu().IconSize }
	draw := func() {
		icon.Glyph("check", 14, s.Color{}).Style(
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				sz := size()
				return s.Of(s.Width(sz), s.Height(sz))
			}),
		).AccessHidden(true)
	}
	if reserve {
		mygo.Box().Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
			sz := size()
			return s.Of(s.Width(sz), s.Height(sz))
		})).Children(func() { mygo.Show(checked, draw) })
		return
	}
	mygo.Show(checked, draw)
}

// ChoiceRowProps configures a selectable row inside popovers, inline pickers
// or searchable option lists.
type ChoiceRowProps struct {
	Label       string
	Icon        icon.Name
	Checked     bool
	CheckedWhen func() bool
	// ActiveWhen replaces pointer hover with an external highlight, for example
	// the current search result. Keyboard focus always highlights an enabled row.
	ActiveWhen func() bool
	Disabled   bool
	// Content replaces the default icon and label body while preserving row
	// geometry, highlight, trailing check mark and option selection semantics.
	Content func()
}

// ChoiceRow returns a focusable option button styled with ChoiceRowStyle.
func ChoiceRow(p ChoiceRowProps) mygo.Element {
	return ChoiceRowStyle(mygo.ButtonBase().FocusRing(false), p)
}

// ChoiceRowStyle applies Quiet's menu metrics, continuous highlight material,
// trailing check mark and RoleOption selection semantics to row, leaving
// element type and focusability to the caller (for example, mygo.Row when a
// search input keeps focus).
func ChoiceRowStyle(row mygo.Element, p ChoiceRowProps) mygo.Element {
	if !row.Valid() {
		return row
	}
	cur := theme.Bound()
	isChecked := func() bool {
		if p.CheckedWhen != nil {
			return p.CheckedWhen()
		}
		return p.Checked
	}
	row.Role(mygo.RoleOption).Label(p.Label).Checked(isChecked)
	setControlAvailability(row, p.Disabled)
	if p.Disabled {
		row.Style(s.Opacity(.4))
	}
	active := func() bool {
		if p.Disabled {
			return false
		}
		return row.FocusVisible() || p.ActiveWhen != nil && p.ActiveWhen()
	}
	row.Style(s.Width(s.Fill), s.Justify(s.Start))
	applyMenuRow(row, menuRowLook{
		curTheme:    cur,
		active:      active,
		hoverFill:   !p.Disabled && p.ActiveWhen == nil,
		includeText: true,
	})
	row.Children(func() {
		if p.Content != nil {
			mygo.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center)).Children(p.Content)
		} else {
			if p.Icon != "" {
				icon.Glyph(p.Icon, 16, s.Color{}).Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
					sz := cur().Geo.ResolvedMenu().IconSize
					return s.Of(s.Width(sz), s.Height(sz))
				})).AccessHidden(true)
			}
			mygo.Text(p.Label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FixedLineHeight(func() float32 {
				return cur().Geo.ResolvedMenu().LineHeight
			}))
		}
		menuCheckGlyph(cur, isChecked, false)
	})
	return row
}
