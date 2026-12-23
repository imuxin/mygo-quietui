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

// SelectList lets a large or asynchronous data source mount only its
// visible options. Item uses the same checked state, focus and selection
// handling as a static Select option. A search field can highlight an option
// without taking focus from the field and commit it with Choose.
type SelectList struct {
	Panel  mygo.Element
	Item   func(value string, highlighted func() bool, preview func()) mygo.Element
	Choose func(value string)
}

type FieldProps struct {
	// OptionList replaces the static list when Select loads options on demand.
	OptionList func(SelectList)
	// OptionLabel formats a Select option for display without changing its stored value.
	OptionLabel func(string) string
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
	fieldFace(el, curTheme, p, isInvalid, func() s.Color { return theme.Color(curTheme().Colors.Control) }, nil, nil)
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
	fieldFace(el, curTheme, p, isInvalid, func() s.Color { return theme.Color(curTheme().Colors.Control) }, nil, nil)
	return area
}

func fieldHeight(g token.Geometry, size FieldSize) float32 {
	if size == FieldSM {
		return g.SmallHeight
	}
	return g.ControlHeight
}

func fieldFace(el mygo.Element, curTheme func() *token.Theme, p FieldProps, isInvalid func() bool, fill, hoverFill func() s.Color, suppressFocus func() bool) mygo.Element {
	if hoverFill != nil && !p.Disabled {
		theme.SurfaceHoverFunc(el, fill, hoverFill, func() float32 { return curTheme().Geo.ControlRadius })
	} else {
		theme.SurfaceFunc(el, fill, func() float32 { return curTheme().Geo.ControlRadius })
	}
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
		if inv {
			attrs = append(attrs, theme.FocusRingAttr(t, true))
		} else {
			attrs = append(attrs, theme.ShadowAttr(t.Shadows.XS))
			if !p.Disabled && (suppressFocus == nil || !suppressFocus()) {
				ring := theme.FocusRingAttr(t, false)
				if suppressFocus != nil {
					attrs = append(attrs, s.FocusVisible(ring))
				} else {
					attrs = append(attrs, s.Focused(ring))
				}
			}
		}
		return s.Of(attrs...)
	}))
	return el
}

// Select shows the bound value in a field with a chevron. MyGo's listbox handles focus,
// option selection, arrow keys and dismissal. Attach OnChange on the returned trigger.
func Select(value *mygo.Signal[string], options []string, props ...FieldProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || value == nil || (len(options) == 0 && p.OptionList == nil)
	value = controlSignal(value)
	label := func(id string) string {
		if id != "" && p.OptionLabel != nil {
			return p.OptionLabel(id)
		}
		return id
	}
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
	el.Style(
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Width(s.Fill),
		s.Height(func() s.Length { return s.Px(fieldHeight(curTheme().Geo, p.Size)) }),
		s.PaddingStart(10), s.PaddingEnd(8), s.Gap(6),
	).Label(func() string {
		return controlName(p.AriaLabel, controlName(label(value.Get()), p.Placeholder))
	})
	if !p.Disabled {
		el.Style(s.Cursor(s.CursorPointer))
	}
	fieldFace(el, curTheme, p, isInvalid,
		func() s.Color { return theme.Color(curTheme().Colors.Control) },
		func() s.Color { return theme.Color(curTheme().Colors.ControlHover) },
		sel.Open,
	)

	el.Children(func() {
		mygo.Text(func() string { return controlName(label(value.Get()), p.Placeholder) }).Style(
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
	winSize := mygo.Current().Size()
	place := mygo.Placement{Side: mygo.SideBottom, Align: s.Start, Offset: 4, MatchWidth: true}
	if p.OptionList != nil {
		place.Align, place.MatchWidth = s.End, false
	}
	sel.Popup(func(panel mygo.Element) {
		mg := mygo.Untrack(curTheme).Geo.ResolvedMenu()
		panel.Style(s.Direction(s.Vertical),
			s.Dynamic(func() s.Attr { return MenuText(curTheme().Geo.ResolvedMenu()) }),
			s.Dynamic(func() s.Attr { return theme.ShadowAttr(curTheme().Shadows.Popover) }))
		theme.SurfaceFunc(panel,
			func() s.Color { return theme.Color(curTheme().Colors.Popover) },
			func() float32 { return curTheme().Geo.ResolvedMenu().Radius },
		)
		optionRow := func(option string, highlighted func() bool, preview func()) mygo.Element {
			item := sel.Item(option)
			active := func() bool { return item.Focused() || highlighted != nil && highlighted() }
			inkFn := func() s.Color {
				cur := curTheme()
				if active() {
					return theme.Color(cur.Colors.AccentForeground)
				}
				return theme.Color(cur.Colors.Foreground)
			}
			item.Label(func() string { return label(option) }).Style(
				s.Direction(s.Horizontal), s.Align(s.Center),
				s.Height(mg.RowHeight), s.NoShrink(true),
				s.PaddingX(mg.PaddingX), s.Gap(mg.Gap),
				s.Cursor(s.CursorPointer),
				s.TextColor(inkFn),
			)
			item.Style(s.Radius(mg.RowRadius))
			item.MaterialFunc(func() mygo.Material {
				if !active() {
					return nil
				}
				return theme.ContinuousFill(theme.Color(curTheme().Colors.Accent))
			})
			item.Children(func() {
				mygo.Text(func() string { return label(option) }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				if preview != nil {
					preview()
				}
				mygo.Show(func() bool { return value.Get() == option }, func() {
					icon.Glyph("check", min(14, mg.IconSize), s.Color{}).AccessHidden(true)
				})
			})
			return item
		}
		if p.OptionList != nil {
			PopoverContent(func() {
				p.OptionList(SelectList{Panel: panel, Item: optionRow, Choose: func(option string) {
					sel.Close()
					if value.Peek() != option {
						value.Set(option)
						el.SetChanged()
					}
				}})
			})
			return
		}
		panel.Style(
			s.Height(func() s.Length {
				curMG := curTheme().Geo.ResolvedMenu()
				return s.Px(2*curMG.Padding + float32(len(options))*curMG.RowHeight)
			}),
			s.MaxHeight(func() s.Length {
				return s.Px(max(80, min(320, winSize.Get().Height-24)))
			}),
		)
		ScrollArea(nil, func() {
			for _, option := range options {
				optionRow(option, nil, nil)
			}
		}, ScrollAreaProps{
			PaddingWhen: func() float32 { return curTheme().Geo.ResolvedMenu().Padding },
			RadiusWhen:  func() float32 { return curTheme().Geo.ResolvedMenu().Radius },
		}).Style(s.Grow(1), s.MinHeight(0)).Role(mygo.RoleNone)
	}, place)
	return el
}
