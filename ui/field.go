package ui

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

type FieldSize uint8

const (
	FieldDefault FieldSize = iota
	FieldSM
)

type FieldProps struct {
	Size        FieldSize
	AriaLabel   string
	Placeholder string
	Disabled    bool
	Invalid     bool
	// ReadOnly keeps editable text selectable and copyable.
	ReadOnly bool
}

// Field edits a single line. The returned element accepts LabelledBy, DescribedBy and ErrorMessage.
func Field(c *mygo.Context, value *string, props ...FieldProps) mygo.Element {
	return textField(c, value, controlOption(props), false)
}

// Textarea edits multiple lines, starting at a height of 64 points.
func Textarea(c *mygo.Context, value *string, props ...FieldProps) mygo.Element {
	return textField(c, value, controlOption(props), true)
}

func textField(c *mygo.Context, value *string, p FieldProps, multiline bool) mygo.Element {
	p.Disabled = p.Disabled || value == nil
	value = controlBinding(value)
	var el mygo.Element
	if multiline {
		el = mygo.TextAreaBase(c, value).MinHeight(64).Padding(8, 10)
	} else {
		el = mygo.TextInputBase(c, value).PaddingX(10)
	}
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	if !multiline {
		el.Height(fieldHeight(t.Geo, p.Size))
	}
	el.FillWidth().Label(controlName(p.AriaLabel, p.Placeholder)).ReadOnly(p.ReadOnly).
		Placeholder(p.Placeholder).PlaceholderColor(theme.Color(t.Colors.MutedForeground)).
		CaretColor(theme.Color(t.Colors.Foreground)).SelectionColor(theme.Color(t.Colors.Selection))
	return fieldFace(el, t, p, theme.Color(t.Colors.Control), el.Focused())
}

func fieldHeight(g token.Geometry, size FieldSize) float32 {
	if size == FieldSM {
		return g.SmallHeight
	}
	return g.ControlHeight
}

func fieldFace(el mygo.Element, t *token.Theme, p FieldProps, fill mygo.Color, focus bool) mygo.Element {
	theme.Surface(el, fill, t.Geo.ControlRadius)
	el.FontSize(t.Geo.Body).TextColor(theme.Color(t.Colors.Foreground)).Invalid(p.Invalid).
		Border(1, theme.Color(t.Colors.Input)).FocusRing(false)
	if p.Disabled {
		setControlAvailability(el, true)
	}
	if p.Invalid || (focus && !el.IsDisabled()) {
		theme.ApplyFocusRing(el, t, p.Invalid)
	} else {
		theme.ApplyShadow(el, t.Shadows.XS)
	}
	return el
}

// Select shows the bound value in a field with a chevron. MyGO's listbox handles focus,
// option selection, arrow keys and dismissal. Changed reports a new choice on the trigger.
func Select(c *mygo.Context, value *string, options []string, props ...FieldProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || value == nil || len(options) == 0
	value = controlBinding(value)
	s := mygo.SelectBase(c, value)
	el := s.Trigger
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	if p.Disabled {
		s.SetOpen(false)
	}
	el.FillWidth().Height(fieldHeight(t.Geo, p.Size)).PaddingStart(10).PaddingEnd(8).Gap(6).
		Label(controlName(p.AriaLabel, controlName(*value, p.Placeholder)))
	fill := theme.Color(t.Colors.Control)
	if !p.Disabled {
		el.Cursor(mygo.CursorPointer)
		if el.Hovered() {
			fill = theme.Color(t.Colors.ControlHover)
		}
	}
	fieldFace(el, t, p, fill, !s.Open() && el.FocusVisible())
	el.Children(func() {
		text := mygo.Text(c, controlName(*value, p.Placeholder)).SingleLine().MinWidth(0).Grow(1)
		if *value == "" {
			text.TextColor(theme.Color(t.Colors.MutedForeground))
		}
		icon.Glyph(c, "chevron-down", 16, theme.Color(t.Colors.MutedForeground)).AccessHidden(true)
	})
	s.Popup(func(panel mygo.Element) {
		panel.Margin(4, 0, 0, 0).FontSize(t.Geo.Body).
			Height(2*t.Geo.MenuPadding + float32(len(options))*t.Geo.MenuRow)
		theme.Surface(panel, theme.Color(t.Colors.Popover), t.Geo.ControlRadius)
		theme.ApplyShadow(panel, t.Shadows.Popover)
		ScrollArea(c, nil, func() {
			for _, option := range options {
				item := s.Item(option).Label(option).Height(t.Geo.MenuRow).Shrink(0).PaddingX(8).Gap(8).Cursor(mygo.CursorPointer)
				ink := theme.Color(t.Colors.Foreground)
				if item.Highlighted() {
					theme.Surface(item, theme.Color(t.Colors.Accent), t.Geo.RowRadius)
					ink = theme.Color(t.Colors.AccentForeground)
				}
				item.TextColor(ink).Children(func() {
					mygo.Text(c, option).Grow(1).SingleLine()
					if option == *value {
						icon.Glyph(c, "check", 14, ink).AccessHidden(true)
					}
				})
			}
		}, ScrollAreaProps{Padding: t.Geo.MenuPadding, Radius: t.Geo.ControlRadius}).Grow(1).MinHeight(0).Role(mygo.RoleNone)
	})
	return el
}
