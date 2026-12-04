// Package ui provides Quiet's controls for MyGo's immediate-mode UI. They
// read every style decision from the theme, so callers can restyle controls
// through tokens without branching here.
package ui

import (
	"cmp"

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

func (s ButtonSize) height(g token.Geometry) float32 {
	switch s {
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
	AriaLabel     string
	// HasPopup makes Selected describe whether the associated popup is open.
	HasPopup mygo.Popup
}

// Button returns a native button. Clicked reports pointer, keyboard and accessibility activation.
func Button(c *mygo.Context, label string, props ...ButtonProps) mygo.Element {
	p := controlOption(props)
	b := mygo.ButtonBase(c)
	if !b.Valid() {
		return b
	}
	t := theme.Current(c)
	b.Label(controlName(p.AriaLabel, label))
	if p.HasPopup != mygo.PopupNone {
		b.HasPopup(p.HasPopup).Expanded(p.Selected)
	} else if p.Selected {
		b.Role(mygo.RoleToggleButton).Checked(true)
	}
	setControlAvailability(b, p.Disabled)
	height := p.Size.height(t.Geo)
	square := label == "" && p.IconEnd == ""
	textSize, glyphSize := t.Geo.Body, float32(16)
	gap, padding, iconPadding := float32(6), float32(10), float32(8)
	radius := t.Geo.ControlRadius
	if p.Size == SizeXS {
		textSize, radius = t.Geo.Caption, min(radius, 8)
		if !square {
			glyphSize = 12
		}
	}
	if p.Size == SizeXS || p.Size == SizeTool {
		padding = 8
	}
	if p.Size == SizeXS || p.Size == SizeTool || p.Size == SizeSM {
		gap, iconPadding = 4, 6
	}
	b.Height(height).AlignSelf(mygo.Start).Gap(gap).FontSize(textSize)
	if square {
		b.Width(height)
	} else {
		b.PaddingX(padding)
		if p.Icon != "" {
			b.PaddingStart(iconPadding)
		}
		if p.IconEnd != "" {
			b.PaddingEnd(iconPadding)
		}
	}
	hover := !p.Disabled && b.Hovered()
	m := t.ResolvedMaterial()
	fill, ink := buttonColors(c, b, t, p, hover)
	if p.Variant != ButtonPrimary || !gradedFace(c, b, t, m, hover, radius) {
		buttonSurface(c, b, fill, radius)
	}
	b.TextColor(ink)
	if !p.Disabled && !p.Selected && b.Pressed() {
		if scale := float32(m.PressScale); scale > 0 {
			b.TransformOrigin(.5, .5).Scale(scale, scale)
		} else {
			b.Translate(0, 1)
		}
	}
	if p.Variant == ButtonLink && hover {
		b.Underline()
	}
	controlFocus(b, t)
	return buttonContent(c, b, label, p.Icon, p.IconEnd, glyphSize, ink)
}

func buttonColors(c *mygo.Context, b mygo.Element, t *token.Theme, p ButtonProps, hover bool) (fill, ink mygo.Color) {
	v := &t.Colors
	ink = theme.Color(v.Foreground)
	switch p.Variant {
	case ButtonOutline:
		fill = theme.Color(v.Outline)
		if p.Selected {
			fill = theme.Color(v.Muted)
		}
		if hover {
			fill = theme.Color(v.OutlineHover)
		}
		b.Border(1, theme.Color(v.OutlineBorder))
		theme.ApplyShadow(b, t.Shadows.XS)
	case ButtonSecondary:
		fill = theme.Color(v.Secondary)
		if hover {
			fill = theme.Color(v.SecondaryHover)
		}
	case ButtonGhost:
		fill = ghostFill(c, t, p.Selected, hover, false)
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
	return fill, ink
}

// gradedFace paints the primary face with the material's vertical grade, its
// graded 1 pt edge and the Raised shadow. A flat material paints nothing and
// reports false, leaving the face to buttonSurface.
func gradedFace(c *mygo.Context, b mygo.Element, t *token.Theme, m token.Material, hover bool, radius float32) bool {
	top, bottom := m.PrimaryTop, m.PrimaryBottom
	if top == (token.Color{}) || bottom == (token.Color{}) {
		return false
	}
	if hover {
		top, bottom = cmp.Or(m.PrimaryHoverTop, top), cmp.Or(m.PrimaryHoverBottom, bottom)
	}
	if group := currentButtonScope(c).group; group != nil {
		b.Gradient(theme.Color(top), theme.Color(bottom), 180)
		*group = append(*group, groupButton{b, radius})
	} else {
		b.Radius(radius).Gradient(theme.Color(top), theme.Color(bottom), 180)
	}
	if m.PrimaryEdgeTop != (token.Color{}) && m.PrimaryEdgeBottom != (token.Color{}) {
		b.BorderWidth(1).BorderLinearGradient(mygo.LinearGradient{Angle: 180, Stops: []mygo.GradientStop{
			{Color: theme.Color(m.PrimaryEdgeTop), At: 0}, {Color: theme.Color(m.PrimaryEdgeBottom), At: 1},
		}})
	}
	theme.ApplyShadow(b, t.Shadows.Raised)
	return true
}

// IconButton is square unless IconEnd is supplied. With no props it is a ghost tool button.
// The label names the icon for keyboard and assistive technology users.
func IconButton(c *mygo.Context, name icon.Name, label string, props ...ButtonProps) mygo.Element {
	p := ButtonProps{Variant: ButtonGhost, Size: SizeTool}
	if len(props) != 0 {
		p = props[0]
	}
	p.Icon, p.AriaLabel = name, controlName(p.AriaLabel, controlName(label, string(name)))
	return Button(c, "", p)
}

func buttonContent(c *mygo.Context, el mygo.Element, label string, leading, trailing icon.Name, size float32, ink mygo.Color) mygo.Element {
	return el.Children(func() {
		if leading != "" {
			icon.Glyph(c, leading, size, ink).AccessHidden(true)
		}
		if label != "" {
			mygo.Text(c, label).SingleLine()
		}
		if trailing != "" {
			icon.Glyph(c, trailing, size, ink).AccessHidden(true)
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

// Native bases bind a non-nil pointer. An absent model renders its disabled zero state.
func controlBinding[T any](value *T) *T {
	if value == nil {
		return new(T)
	}
	return value
}

func setControlAvailability(el mygo.Element, disabled bool) {
	if disabled {
		el.Disabled(true).DimDisabled(false).Opacity(0.5)
	} else {
		el.Cursor(mygo.CursorPointer)
	}
}

func controlFocus(el mygo.Element, t *token.Theme) {
	el.FocusRing(false)
	if el.FocusVisible() && !el.IsDisabled() {
		theme.ApplyFocusRing(el, t, false)
	}
}
