// Package ui provides Quiet's controls for MyGo 1.0's retained, signal-based UI.
// They read every style decision from the theme, so callers can restyle controls
// through tokens without branching here.
package ui

import (
	"cmp"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

type ButtonVariant uint8

const (
	ButtonPrimary ButtonVariant = iota
	ButtonOutline
	ButtonSecondary
	ButtonGhost
	ButtonDestructive
	ButtonLink
)

type ButtonSize uint8

const (
	SizeDefault ButtonSize = iota
	SizeSM
	SizeTool
	SizeXS
	SizeLG
)

func (sz ButtonSize) height(g token.Geometry) float32 {
	switch sz {
	case SizeSM:
		return g.SmallHeight
	case SizeTool:
		return g.ToolHeight
	case SizeXS:
		return g.XSHeight
	case SizeLG:
		return cmp.Or(g.LargeHeight, 40)
	default:
		return g.ControlHeight
	}
}

type ButtonProps struct {
	Icon, IconEnd icon.Name
	Variant       ButtonVariant
	Size          ButtonSize
	Disabled      bool
	Selected      bool
	// SelectedWhen reactively overrides Selected when non-nil.
	SelectedWhen func() bool
	// DisabledWhen reactively overrides Disabled when non-nil.
	DisabledWhen func() bool
	AriaLabel    string
	// HasPopup makes Selected describe whether the associated popup is open.
	HasPopup mygo.Popup
}

// Button returns a native button. Attach OnClick for pointer, keyboard and accessibility activation.
func Button(label string, props ...ButtonProps) mygo.Element {
	p := controlOption(props)
	b := mygo.ButtonBase()
	if !b.Valid() {
		return b
	}
	raised := isRaisedControls()
	group := activeButtonGroup()
	curTheme := theme.Bound()

	isSelected := func() bool {
		if p.SelectedWhen != nil {
			return p.SelectedWhen()
		}
		return p.Selected
	}
	isDisabled := func() bool {
		if p.DisabledWhen != nil {
			return p.DisabledWhen()
		}
		return p.Disabled
	}

	b.Label(controlName(p.AriaLabel, label))
	if p.HasPopup != mygo.PopupNone {
		b.HasPopup(p.HasPopup).Expanded(isSelected)
	} else if p.Selected || p.SelectedWhen != nil {
		b.Role(mygo.RoleToggleButton).Checked(isSelected)
	}
	setControlAvailabilityFunc(b, isDisabled)

	square := label == "" && p.IconEnd == ""
	hovered := mygo.NewSignal(false)
	b.OnHover(func(on bool) { hovered.Set(on) })

	radiusOf := func(t *token.Theme) float32 {
		r := t.Geo.ControlRadius
		if p.Size == SizeXS {
			r = min(r, 8)
		}
		return r
	}
	hoverNow := func() bool { return !isDisabled() && hovered.Get() }

	glyphSize := float32(16)
	gap, padding, iconPadding := float32(6), float32(10), float32(8)
	if p.Size == SizeXS && !square {
		glyphSize = 12
	}
	if p.Size == SizeXS || p.Size == SizeTool {
		padding = 8
	}
	if p.Size == SizeXS || p.Size == SizeTool || p.Size == SizeSM {
		gap, iconPadding = 4, 6
	}

	b.Style(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.AlignSelf(s.Start),
		s.Gap(gap),
		s.Dynamic(func() s.Attr {
			t := curTheme()
			height := p.Size.height(t.Geo)
			textSize := t.Geo.Body
			if p.Size == SizeXS {
				textSize = t.Geo.Caption
			}
			sel := isSelected()
			dis := isDisabled()
			hov := !dis && hovered.Get()
			m := t.ResolvedMaterial()
			fill, ink, hasBorder, shadowAttr := buttonAppearance(t, p.Variant, sel, hov, raised)
			attrs := []s.Attr{
				s.Height(height),
				s.FontSize(textSize),
				s.TextColor(ink),
			}
			if square {
				attrs = append(attrs, s.Width(height))
			} else {
				attrs = append(attrs, s.PaddingX(padding))
				if p.Icon != "" {
					attrs = append(attrs, s.PaddingStart(iconPadding))
				}
				if p.IconEnd != "" {
					attrs = append(attrs, s.PaddingEnd(iconPadding))
				}
			}
			if hasBorder {
				attrs = append(attrs, s.BorderWidth(1), s.BorderColor(theme.Color(t.Colors.OutlineBorder)))
			}
			if shadowAttr != (s.Attr{}) {
				attrs = append(attrs, shadowAttr)
			}
			if p.Variant == ButtonPrimary && hasGradedFace(m) {
				attrs = append(attrs, gradedFaceAttrs(t, m, hov, radiusOf(t), group != nil)...)
			} else if group != nil {
				attrs = append(attrs, s.Background(fill))
			}
			if !dis && !sel {
				if scale := float32(m.PressScale); scale > 0 {
					attrs = append(attrs, s.Pressed(s.Origin(0.5, 0.5), s.Scale(scale)))
				} else {
					attrs = append(attrs, s.Pressed(s.Y(1)))
				}
			}
			if p.Variant == ButtonLink {
				attrs = append(attrs, s.Hover(s.Underline(true)))
			}
			if b.FocusVisible() && !dis {
				attrs = append(attrs, theme.FocusRingAttr(t, false))
			}
			return s.Of(attrs...)
		}),
	)

	b.FocusRing(false)

	if group != nil {
		t0 := mygo.Untrack(curTheme)
		hasBorder := p.Variant == ButtonOutline || (p.Variant == ButtonPrimary && hasGradedEdge(t0.ResolvedMaterial()))
		*group = append(*group, groupButton{element: b, radius: radiusOf(t0), hasBorder: hasBorder})
	} else {
		// Use continuous-corner shader when the button is not using a primary gradient face.
		b.Style(s.Radius(func() float32 { return max(0, radiusOf(curTheme())) }))
		b.MaterialFunc(func() mygo.Material {
			t := curTheme()
			if p.Variant == ButtonPrimary && hasGradedFace(t.ResolvedMaterial()) {
				return nil
			}
			fill, _, _, _ := buttonAppearance(t, p.Variant, isSelected(), hoverNow(), raised)
			return theme.ContinuousFill(fill)
		})
	}

	inkFn := func() s.Color {
		t := curTheme()
		_, ink, _, _ := buttonAppearance(t, p.Variant, isSelected(), hoverNow(), raised)
		return ink
	}
	return buttonContent(b, label, p.Icon, p.IconEnd, glyphSize, inkFn)
}

func buttonAppearance(t *token.Theme, variant ButtonVariant, selected, hover, raised bool) (fill, ink s.Color, hasBorder bool, shadow s.Attr) {
	v := &t.Colors
	ink = theme.Color(v.Foreground)
	switch variant {
	case ButtonOutline:
		fill = theme.Color(v.Outline)
		if selected {
			fill = theme.Color(v.Muted)
		}
		if hover {
			fill = theme.Color(v.OutlineHover)
		}
		hasBorder = true
		shadow = theme.ShadowAttr(t.Shadows.XS)
	case ButtonSecondary:
		fill = theme.Color(v.Secondary)
		if hover {
			fill = theme.Color(v.SecondaryHover)
		}
	case ButtonGhost:
		fill = ghostFillWith(t, selected, hover, false, raised)
	case ButtonDestructive:
		fill, ink = theme.Color(v.DestructiveSoft), theme.Color(v.Destructive)
		if hover {
			fill = theme.Color(v.DestructiveHover)
		}
	case ButtonLink:
		ink = theme.Color(v.Primary)
	default:
		fill, ink = theme.Color(v.Primary), theme.Color(v.PrimaryForeground)
		if hover {
			fill = theme.Color(v.PrimaryHover)
		}
	}
	return fill, ink, hasBorder, shadow
}

func hasGradedFace(m token.Material) bool {
	return m.PrimaryTop != (token.Color{}) && m.PrimaryBottom != (token.Color{})
}

func hasGradedEdge(m token.Material) bool {
	return m.PrimaryEdgeTop != (token.Color{}) && m.PrimaryEdgeBottom != (token.Color{})
}

func gradedFaceAttrs(t *token.Theme, m token.Material, hover bool, radius float32, inGroup bool) []s.Attr {
	top, bottom := m.PrimaryTop, m.PrimaryBottom
	if hover {
		top, bottom = cmp.Or(m.PrimaryHoverTop, top), cmp.Or(m.PrimaryHoverBottom, bottom)
	}
	attrs := []s.Attr{
		mygo.GradientFill(mygo.LinearGradient{Angle: 180, From: theme.Color(top), To: theme.Color(bottom)}),
		theme.ShadowAttr(t.Shadows.Raised),
	}
	if !inGroup {
		attrs = append(attrs, s.Radius(radius))
	}
	if hasGradedEdge(m) {
		attrs = append(attrs,
			s.BorderWidth(1),
			mygo.BorderGradient(mygo.LinearGradient{Angle: 180, Stops: []mygo.GradientStop{
				{Color: theme.Color(m.PrimaryEdgeTop), At: 0},
				{Color: theme.Color(m.PrimaryEdgeBottom), At: 1},
			}}),
		)
	}
	return attrs
}

// IconButton is square unless IconEnd is supplied. With no props it is a ghost tool button.
// The label names the icon for keyboard and assistive technology users.
func IconButton(name icon.Name, label string, props ...ButtonProps) mygo.Element {
	p := ButtonProps{Variant: ButtonGhost, Size: SizeTool}
	if len(props) != 0 {
		p = props[0]
	}
	p.Icon, p.AriaLabel = name, controlName(p.AriaLabel, controlName(label, string(name)))
	return Button("", p)
}

func buttonContent(el mygo.Element, label string, leading, trailing icon.Name, size float32, ink func() s.Color) mygo.Element {
	return el.Children(func() {
		if leading != "" {
			icon.Glyph(leading, size, s.Transparent).Style(s.TextColor(ink)).AccessHidden(true)
		}
		if label != "" {
			mygo.Text(label).Style(s.SingleLine(true))
		}
		if trailing != "" {
			icon.Glyph(trailing, size, s.Transparent).Style(s.TextColor(ink)).AccessHidden(true)
		}
	})
}

func controlName(aria, label string) string {
	if aria != "" {
		return aria
	}
	return label
}

func controlOption[T any](props []T) T {
	if len(props) != 0 {
		return props[0]
	}
	var zero T
	return zero
}

// Native bases bind a non-nil signal. An absent model renders its disabled zero state.
func controlSignal[T comparable](value *mygo.Signal[T]) *mygo.Signal[T] {
	if value == nil {
		var zero T
		return mygo.NewSignal(zero)
	}
	return value
}

func setControlAvailability(el mygo.Element, disabled bool) {
	if disabled {
		el.Disabled(true).DimDisabled(false).Style(s.Opacity(0.5))
	} else {
		el.Style(s.Cursor(s.CursorPointer))
	}
}

func setControlAvailabilityFunc(el mygo.Element, disabled func() bool) {
	el.Disabled(disabled).DimDisabled(false).Style(s.Dynamic(func() s.Attr {
		if disabled() {
			return s.Of(s.Opacity(0.5), s.Cursor(s.CursorDefault))
		}
		return s.Cursor(s.CursorPointer)
	}))
}

func controlFocus(el mygo.Element, disabled bool) {
	curTheme := theme.Bound()
	el.FocusRing(false)
	el.Style(s.Dynamic(func() s.Attr {
		if el.FocusVisible() && !disabled {
			return theme.FocusRingAttr(curTheme(), false)
		}
		return s.Attr{}
	}))
}
