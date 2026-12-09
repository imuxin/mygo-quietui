package ui

import (
	s "github.com/egoist/mygo/style"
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
	// InvalidWhen reactively overrides Invalid when non-nil.
	InvalidWhen func() bool
	// ReadOnly keeps editable text selectable and copyable.
	ReadOnly bool
}

// Field edits a single line. The returned element accepts LabelledBy, DescribedBy,
// ErrorMessage, OnSubmit, OnChange, OnTextKey and Keyboard.
func Field(value *mygo.Signal[string], props ...FieldProps) *mygo.TextInputElement {
	p := controlOption(props)
	p.Disabled = p.Disabled || value == nil
	value = controlSignal(value)
	in := mygo.TextInputBase(value).Placeholder(p.Placeholder)
	el := in.Element
	if !el.Valid() {
		return in
	}
	curTheme := theme.Bound()
	isInvalid := func() bool {
		if p.InvalidWhen != nil {
			return p.InvalidWhen()
		}
		return p.Invalid
	}
	el.Style(
		s.Width(s.Fill),
		s.PaddingX(10),
		s.Height(func() s.Length { return s.Px(fieldHeight(curTheme().Geo, p.Size)) }),
		s.Dynamic(func() s.Attr {
			t := curTheme()
			return s.Of(
				s.PlaceholderColor(theme.Color(t.Colors.MutedForeground)),
				s.CaretColor(theme.Color(t.Colors.Foreground)),
				s.SelectionColor(theme.Color(t.Colors.Selection)),
			)
		}),
	).Label(controlName(p.AriaLabel, p.Placeholder)).ReadOnly(p.ReadOnly)
	fieldFace(el, curTheme, p, isInvalid, func() s.Color { return theme.Color(curTheme().Colors.Control) }, el.Focused)
	return in
}

// Textarea edits multiple lines, starting at a height of 64 points.
func Textarea(value *mygo.Signal[string], props ...FieldProps) *mygo.TextAreaElement {
	p := controlOption(props)
	p.Disabled = p.Disabled || value == nil
	value = controlSignal(value)
	area := mygo.TextAreaBase(value).Placeholder(p.Placeholder)
	el := area.Element
	if !el.Valid() {
		return area
	}
	curTheme := theme.Bound()
	isInvalid := func() bool {
		if p.InvalidWhen != nil {
			return p.InvalidWhen()
		}
		return p.Invalid
	}
	el.Style(
		s.Width(s.Fill),
		s.MinHeight(64),
		s.Padding(8, 10),
		s.Dynamic(func() s.Attr {
			t := curTheme()
			return s.Of(
				s.PlaceholderColor(theme.Color(t.Colors.MutedForeground)),
				s.CaretColor(theme.Color(t.Colors.Foreground)),
				s.SelectionColor(theme.Color(t.Colors.Selection)),
			)
		}),
	).Label(controlName(p.AriaLabel, p.Placeholder)).ReadOnly(p.ReadOnly)
	fieldFace(el, curTheme, p, isInvalid, func() s.Color { return theme.Color(curTheme().Colors.Control) }, el.Focused)
	return area
}

func fieldHeight(g token.Geometry, size FieldSize) float32 {
	if size == FieldSM {
		return g.SmallHeight
	}
	return g.ControlHeight
}

func fieldFace(el mygo.Element, curTheme func() *token.Theme, p FieldProps, isInvalid func() bool, fill func() s.Color, focus func() bool) mygo.Element {
	theme.SurfaceFunc(el, fill, func() float32 { return curTheme().Geo.ControlRadius })
	el.Invalid(isInvalid).FocusRing(false)
	if p.Disabled {
		setControlAvailability(el, true)
	}
	el.Style(s.Dynamic(func() s.Attr {
		t := curTheme()
		inv := isInvalid()
		attrs := []s.Attr{
			s.FontSize(t.Geo.Body),
			s.TextColor(theme.Color(t.Colors.Foreground)),
			s.BorderWidth(1),
			s.BorderColor(theme.Color(t.Colors.Input)),
		}
		if inv || (focus() && !p.Disabled) {
			attrs = append(attrs, theme.FocusRingAttr(t, inv))
		} else {
			attrs = append(attrs, theme.ShadowAttr(t.Shadows.XS))
		}
		return s.Of(attrs...)
	}))
	return el
}

// Select shows the bound value in a field with a chevron. MyGo's listbox handles focus,
// option selection, arrow keys and dismissal. Attach OnChange on the returned trigger.
func Select(value *mygo.Signal[string], options []string, props ...FieldProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || value == nil || len(options) == 0
	value = controlSignal(value)
	sel := mygo.SelectBase(value)
	el := sel.Trigger
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	isInvalid := func() bool {
		if p.InvalidWhen != nil {
			return p.InvalidWhen()
		}
		return p.Invalid
	}
	hovered := mygo.NewSignal(false)
	if !p.Disabled {
		el.OnHover(func(on bool) { hovered.Set(on) })
	}
	el.Style(
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Width(s.Fill),
		s.Height(func() s.Length { return s.Px(fieldHeight(curTheme().Geo, p.Size)) }),
		s.PaddingStart(10), s.PaddingEnd(8), s.Gap(6),
	).Label(func() string {
		return controlName(p.AriaLabel, controlName(value.Get(), p.Placeholder))
	})
	if !p.Disabled {
		el.Style(s.Cursor(s.CursorPointer))
	}
	fieldFace(el, curTheme, p, isInvalid, func() s.Color {
		t := curTheme()
		if !p.Disabled && hovered.Get() {
			return theme.Color(t.Colors.ControlHover)
		}
		return theme.Color(t.Colors.Control)
	}, func() bool { return !sel.Open() && el.FocusVisible() })

	el.Children(func() {
		mygo.Text(func() string { return controlName(value.Get(), p.Placeholder) }).Style(
			s.SingleLine(true), s.MinWidth(0), s.Grow(1),
			s.Dynamic(func() s.Attr {
				if value.Get() == "" {
					return s.TextColor(theme.Color(curTheme().Colors.MutedForeground))
				}
				return s.Attr{}
			}),
		)
		icon.Glyph("chevron-down", 16, s.Transparent).Style(
			s.TextColor(func() s.Color { return theme.Color(curTheme().Colors.MutedForeground) }),
		).AccessHidden(true)
	})
	sel.Popup(func(panel mygo.Element) {
		t := mygo.Untrack(curTheme)
		mg := t.Geo.ResolvedMenu()
		panel.Style(
			s.Direction(s.Vertical),
			s.FontSize(mg.FontSize),
			s.Height(2*mg.Padding+float32(len(options))*mg.RowHeight),
			theme.ShadowAttr(t.Shadows.Popover),
		)
		theme.Surface(panel, theme.Color(t.Colors.Popover), mg.Radius)
		ScrollArea(nil, func() {
			for _, opt := range options {
				option := opt
				item := sel.Item(option)
				inkFn := func() s.Color {
					cur := curTheme()
					if item.Focused() {
						return theme.Color(cur.Colors.AccentForeground)
					}
					return theme.Color(cur.Colors.Foreground)
				}
				item.Label(option).Style(
					s.Direction(s.Horizontal), s.Align(s.Center),
					s.Height(mg.RowHeight), s.NoShrink(true),
					s.PaddingX(mg.PaddingX), s.Gap(mg.Gap),
					s.Cursor(s.CursorPointer),
					s.TextColor(inkFn),
				)
				item.Style(s.Radius(mg.RowRadius))
				item.MaterialFunc(func() mygo.Material {
					if !item.Focused() {
						return nil
					}
					return theme.ContinuousFill(theme.Color(curTheme().Colors.Accent))
				})
				item.Children(func() {
					mygo.Text(option).Style(s.Grow(1), s.SingleLine(true))
					mygo.Show(func() bool { return value.Get() == option }, func() {
						icon.Glyph("check", min(14, mg.IconSize), s.Transparent).Style(s.TextColor(inkFn)).AccessHidden(true)
					})
				})
			}
		}, ScrollAreaProps{Padding: mg.Padding, Radius: mg.Radius}).Style(s.Grow(1), s.MinHeight(0)).Role(mygo.RoleNone)
	}, mygo.Placement{Side: mygo.SideBottom, Align: s.Start, Offset: 4, MatchWidth: true})
	return el
}
