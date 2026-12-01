package ui

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

const (
	ToolbarPadding        = 4
	ToolbarGap            = 4
	ToolbarHeight         = 40
	ToolbarToggleWidth    = 36
	ToolbarButtonWidth    = 32
	ToolbarDropdownWidth  = 48
	ToolbarSplitWidth     = 64
	ToolbarSeparatorWidth = 1
)

// ToolbarLayout returns the start of each item and the total width, including Quiet's padding and gaps.
func ToolbarLayout(widths ...float32) ([]float32, float32) {
	starts := make([]float32, len(widths))
	x := float32(ToolbarPadding)
	for i, width := range widths {
		if i > 0 {
			x += ToolbarGap
		}
		starts[i] = x
		x += width
	}
	return starts, x + ToolbarPadding
}

type ToggleSize uint8

const (
	ToggleSM ToggleSize = iota
	ToggleDefault
	ToggleLG
)

type ToggleProps struct {
	Icon      icon.Name
	AriaLabel string
	Size      ToggleSize
	Outline   bool
	Disabled  bool
}

// Toggle binds a native toggle button to pressed. A small icon toggle takes 36 × 32 points in a toolbar.
func Toggle(c *mygo.Context, pressed *bool, label string, props ...ToggleProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || pressed == nil
	pressed = controlBinding(pressed)
	el := mygo.ToggleBase(c, pressed)
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	height := t.Geo.SmallHeight
	switch p.Size {
	case ToggleDefault:
		height = t.Geo.ControlHeight
	case ToggleLG:
		height = 40
	}
	el.Height(height).MinWidth(height).AlignSelf(mygo.Start).PaddingX(10).Gap(4).
		Label(controlName(p.AriaLabel, controlName(label, string(p.Icon)))).FontSize(t.Geo.Body)
	if label != "" && p.Icon != "" {
		padding := float32(8)
		if p.Size == ToggleSM {
			padding = 6
		}
		el.PaddingStart(padding)
	}
	setControlAvailability(el, p.Disabled)
	hover := !p.Disabled && el.Hovered()
	fill := ghostFill(c, t, *pressed, hover, true)
	if p.Outline {
		el.Border(1, theme.Color(t.Colors.Input))
		theme.ApplyShadow(el, t.Shadows.XS)
		if !*pressed && !hover {
			fill = theme.Color(t.Colors.ToggleOutline)
		}
	}
	buttonSurface(c, el, fill, t.Geo.ControlRadius)
	controlFocus(el, t)
	ink := theme.Color(t.Colors.Foreground)
	return buttonContent(c, el.TextColor(ink), label, p.Icon, "", 16, ink)
}

// The scope lasts only during the synchronous Children call of a card, toolbar or group.
// Storing it on the window's root keeps nested themes and independent windows isolated.
type buttonScopeKey struct{}
type buttonScope struct {
	raised bool
	group  *[]groupButton
}

type groupButton struct {
	element mygo.Element
	radius  float32
}

func currentButtonScope(c *mygo.Context) *buttonScope {
	return mygo.Local(c.Root(), buttonScopeKey{}, func() buttonScope { return buttonScope{} })
}

func raisedControls(c *mygo.Context, draw func()) {
	if draw == nil {
		return
	}
	scope := currentButtonScope(c)
	was := scope.raised
	scope.raised = true
	defer func() { scope.raised = was }()
	draw()
}

func ghostFill(c *mygo.Context, t *token.Theme, selected, hover, toggle bool) mygo.Color {
	if !selected && !hover {
		return mygo.Transparent
	}
	if currentButtonScope(c).raised {
		if selected {
			return theme.Color(t.Colors.Accent)
		}
		return theme.Color(t.Colors.RaisedHover)
	}
	if selected || toggle {
		return theme.Color(t.Colors.Muted)
	}
	return theme.Color(t.Colors.GhostHover)
}

func buttonSurface(c *mygo.Context, el mygo.Element, fill mygo.Color, radius float32) {
	group := currentButtonScope(c).group
	if group == nil {
		theme.Surface(el, fill, radius)
		return
	}
	// MyGO's per-corner radius lets one focus ring follow each joined button's outline.
	el.Background(fill)
	*group = append(*group, groupButton{el, radius})
}

// ButtonGroup joins adjacent Button, IconButton and Toggle faces and shares their inner borders.
func ButtonGroup(c *mygo.Context, children func()) mygo.Element {
	group := mygo.Row(c).AlignSelf(mygo.Start).AlignItems(mygo.Stretch).Role(mygo.RoleGroup)
	if !group.Valid() || children == nil {
		return group
	}
	return group.Children(func() {
		scope := currentButtonScope(c)
		parent := scope.group
		var buttons []groupButton
		scope.group = &buttons
		defer func() { scope.group = parent }()
		children()
		rtl := c.Direction() == mygo.RightToLeft
		for i, button := range buttons {
			var start, end float32
			if i == 0 {
				start = button.radius
			} else {
				button.element.BorderStartWidth(0)
			}
			if i == len(buttons)-1 {
				end = button.radius
			}
			if rtl {
				start, end = end, start
			}
			button.element.Radius(start, end, end, start)
		}
	})
}

// ToggleGroup joins multiple independently pressed toggles with one Tab stop and arrow navigation.
func ToggleGroup(c *mygo.Context, label string, children func()) mygo.Element {
	return ButtonGroup(c, children).Label(label).FocusGroup(mygo.Horizontal)
}

// ButtonGroupSeparator is the one-point input-colored rule between groups of tools.
func ButtonGroupSeparator(c *mygo.Context) mygo.Element {
	el := mygo.Box(c).Width(ToolbarSeparatorWidth).AlignSelf(mygo.Stretch).MarginY(1).Shrink(0).
		Role(mygo.RoleSeparator).Orientation(mygo.Vertical)
	if el.Valid() {
		el.Background(theme.Color(theme.Current(c).Colors.Input))
	}
	return el
}

// Toolbar keeps the native toolbar's keyboard navigation and overflow menu.
func Toolbar(c *mygo.Context, children func()) mygo.Element {
	el := mygo.Toolbar(c, func() { raisedControls(c, children) })
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	el.Height(t.Geo.SmallHeight + 2*ToolbarPadding).Padding(ToolbarPadding).Gap(ToolbarGap).AlignSelf(mygo.Start)
	theme.Surface(el, theme.Color(t.Colors.Popover), t.Geo.ControlRadius)
	return theme.ApplyShadow(el, t.Shadows.Popover)
}

type BlockHandleProps struct {
	Open, Disabled bool
	GlyphColor     mygo.Color
}

// BlockHandle is one button for the block's type and drag grip. An empty glyph shows the add button.
func BlockHandle(c *mygo.Context, glyph icon.Name, label string, props ...BlockHandleProps) mygo.Element {
	p := controlOption(props)
	el := mygo.ButtonBase(c)
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	width := float32(42)
	if glyph == "" {
		width = 28
	}
	el.Size(width, 26).AlignSelf(mygo.Start).Label(label).HasPopup(mygo.PopupMenu).Expanded(p.Open)
	fill := theme.Color(t.Colors.Outline)
	if p.Open {
		fill = theme.Color(t.Colors.Muted)
	}
	buttonSurface(c, el, fill, min(t.Geo.ControlRadius, 8))
	el.Border(1, theme.Color(t.Colors.OutlineBorder))
	theme.ApplyShadow(el, t.Shadows.XS)
	setControlAvailability(el, p.Disabled)
	if glyph != "" && !p.Disabled {
		el.Cursor(mygo.CursorGrab)
	}
	controlFocus(el, t)
	return el.Children(func() {
		ink := theme.Color(t.Colors.Foreground)
		if glyph == "" {
			icon.Glyph(c, "plus", 12, ink).AccessHidden(true)
			return
		}
		if p.GlyphColor.A != 0 {
			ink = p.GlyphColor
		}
		mygo.Box(c).Width(24).Center().Children(func() { icon.Glyph(c, glyph, 12, ink).AccessHidden(true) })
		mygo.Box(c).Grow(1).Center().Children(func() {
			icon.Glyph(c, "grip-vertical", 12, theme.Color(t.Colors.MutedForeground)).AccessHidden(true)
		})
	})
}
