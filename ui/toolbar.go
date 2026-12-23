package ui

import (
	"sync"

	s "github.com/egoist/mygo/style"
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
func Toggle(pressed *mygo.Signal[bool], label string, props ...ToggleProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || pressed == nil
	pressed = controlSignal(pressed)
	el := mygo.ToggleBase(pressed)
	if !el.Valid() {
		return el
	}
	raised := isRaisedControls()
	group := activeButtonGroup()
	curTheme := theme.Bound()

	el.Label(controlName(p.AriaLabel, controlName(label, string(p.Icon)))).FocusRing(false)
	setControlAvailability(el, p.Disabled)

	fillFor := func(t *token.Theme, on, hov bool) s.Color {
		if p.Outline && !on && !hov {
			return theme.Color(t.Colors.ToggleOutline)
		}
		return ghostFillWith(t, on, hov, true, raised)
	}

	el.Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.AlignSelf(s.Start), s.PaddingX(10), s.Gap(4),
		s.Dynamic(func() s.Attr {
			t := curTheme()
			height := t.Geo.SmallHeight
			switch p.Size {
			case ToggleDefault:
				height = t.Geo.ControlHeight
			case ToggleLG:
				height = 40
			}
			attrs := []s.Attr{
				s.Height(height), s.MinWidth(height),
				s.FontSize(t.Geo.Body),
				s.TextColor(theme.Color(t.Colors.Foreground)),
			}
			if label != "" && p.Icon != "" {
				padding := float32(8)
				if p.Size == ToggleSM {
					padding = 6
				}
				attrs = append(attrs, s.PaddingStart(padding))
			}
			if p.Outline {
				attrs = append(attrs,
					s.BorderWidth(1), s.BorderColor(theme.Color(t.Colors.Input)),
					theme.ShadowAttr(t.Shadows.XS),
				)
			}
			if group != nil {
				on := pressed.Get()
				rest := fillFor(t, on, false)
				attrs = append(attrs, s.Background(rest))
				if !p.Disabled {
					if hov := fillFor(t, on, true); hov != rest {
						attrs = append(attrs, s.Hover(s.Background(hov)))
					}
				}
			}
			if !p.Disabled {
				attrs = append(attrs, s.FocusVisible(theme.FocusRingAttr(t, false)))
			}
			return s.Of(attrs...)
		}),
	)

	if group != nil {
		outline := p.Outline
		*group = append(*group, groupButton{
			element:   el,
			radius:    func(t *token.Theme) float32 { return t.Geo.ControlRadius },
			hasBorder: func(*token.Theme) bool { return outline },
		})
	} else {
		el.Style(s.Radius(func() float32 { return max(0, curTheme().Geo.ControlRadius) }))
		el.MaterialFunc(func() mygo.Material {
			t := curTheme()
			on := pressed.Get()
			rest := fillFor(t, on, false)
			if p.Disabled {
				return theme.ContinuousFill(rest)
			}
			return theme.ContinuousHoverFill(rest, fillFor(t, on, true))
		})
	}
	return buttonContent(el, label, p.Icon, "", 16)
}

// The scope lasts only during the synchronous Children call of a card, toolbar or group.
// Keying by *mygo.Context keeps nested themes and parallel test windows isolated.
type buttonScope struct {
	raised bool
	group  *[]groupButton
}

type groupButton struct {
	element   mygo.Element
	radius    func(*token.Theme) float32
	hasBorder func(*token.Theme) bool
}

var (
	buttonScopesMu sync.Mutex
	buttonScopes   = make(map[*mygo.Context]*buttonScope)
)

func currentButtonScope() *buttonScope {
	c := mygo.Current()
	buttonScopesMu.Lock()
	defer buttonScopesMu.Unlock()
	sc := buttonScopes[c]
	if sc == nil {
		sc = &buttonScope{}
		buttonScopes[c] = sc
	}
	return sc
}

func releaseScopeIfIdle(c *mygo.Context, sc *buttonScope) {
	if !sc.raised && sc.group == nil {
		buttonScopesMu.Lock()
		if buttonScopes[c] == sc {
			delete(buttonScopes, c)
		}
		buttonScopesMu.Unlock()
	}
}

func isRaisedControls() bool {
	c := mygo.Current()
	buttonScopesMu.Lock()
	defer buttonScopesMu.Unlock()
	if sc := buttonScopes[c]; sc != nil {
		return sc.raised
	}
	return false
}

func activeButtonGroup() *[]groupButton {
	c := mygo.Current()
	buttonScopesMu.Lock()
	defer buttonScopesMu.Unlock()
	if sc := buttonScopes[c]; sc != nil {
		return sc.group
	}
	return nil
}

func raisedControls(draw func()) {
	if draw == nil {
		return
	}
	c := mygo.Current()
	scope := currentButtonScope()
	was := scope.raised
	scope.raised = true
	defer func() {
		scope.raised = was
		releaseScopeIfIdle(c, scope)
	}()
	draw()
}

func ghostFillWith(t *token.Theme, selected, hover, toggle, raised bool) s.Color {
	if !selected && !hover {
		return s.Transparent
	}
	if raised {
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

// ButtonGroup joins adjacent Button, IconButton and Toggle faces and shares their inner borders.
func ButtonGroup(children func()) mygo.Element {
	group := mygo.Row().Style(s.AlignSelf(s.Start), s.Align(s.Stretch)).Role(mygo.RoleGroup)
	if !group.Valid() || children == nil {
		return group
	}
	return group.Children(func() {
		c := mygo.Current()
		curTheme := theme.Bound()
		scope := currentButtonScope()
		parent := scope.group
		var buttons []groupButton
		scope.group = &buttons
		defer func() {
			scope.group = parent
			releaseScopeIfIdle(c, scope)
		}()
		children()
		for i, button := range buttons {
			idx := i
			btn := button
			last := len(buttons) - 1
			btn.element.Style(s.Dynamic(func() s.Attr {
				t := curTheme()
				r := btn.radius(t)
				rtl := c.Direction() == mygo.RightToLeft
				var start, end float32
				if idx == 0 {
					start = r
				}
				if idx == last {
					end = r
				}
				if rtl {
					start, end = end, start
				}
				attrs := []s.Attr{s.Radius(start, end, end, start)}
				if idx > 0 && btn.hasBorder(t) {
					attrs = append(attrs, s.BorderWidth(s.Pad(1, 1, 1, 0).Logical()))
				}
				return s.Of(attrs...)
			}))
		}
	})
}

// ToggleGroup joins multiple independently pressed toggles with one Tab stop and arrow navigation.
func ToggleGroup(label string, children func()) mygo.Element {
	return ButtonGroup(children).Label(label).FocusGroup(mygo.Horizontal)
}

// ButtonGroupSeparator is the one-point input-colored rule between groups of tools.
func ButtonGroupSeparator() mygo.Element {
	el := mygo.Box()
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	el.Style(
		s.Width(ToolbarSeparatorWidth), s.AlignSelf(s.Stretch), s.MarginY(1), s.NoShrink(true),
		s.Background(func() s.Color { return theme.Color(curTheme().Colors.Input) }),
	).Role(mygo.RoleSeparator).Orientation(mygo.Vertical)
	return el
}

// Toolbar keeps the native toolbar's keyboard navigation and overflow menu.
func Toolbar(children func()) mygo.Element {
	el := mygo.Toolbar(func() { raisedControls(children) })
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	el.Style(
		s.Padding(ToolbarPadding), s.Gap(ToolbarGap), s.AlignSelf(s.Start),
		s.Dynamic(func() s.Attr {
			t := curTheme()
			return s.Of(
				s.Height(t.Geo.SmallHeight+2*ToolbarPadding),
				theme.ShadowAttr(t.Shadows.Popover),
			)
		}),
	)
	theme.SurfaceFunc(el,
		func() s.Color { return theme.Color(curTheme().Colors.Popover) },
		func() float32 { return curTheme().Geo.ControlRadius },
	)
	return el
}

type BlockHandleProps struct {
	Narrow         bool
	Open, Disabled bool
	OpenWhen       func() bool
	GlyphColor     s.Color
	GlyphColorWhen func() s.Color
}

// BlockHandle is one button for the block's type and drag grip. An empty glyph shows the add button.
func BlockHandle(glyph icon.Name, label string, props ...BlockHandleProps) mygo.Element {
	p := controlOption(props)
	el := mygo.ButtonBase()
	if !el.Valid() {
		return el
	}
	isOpen := func() bool {
		if p.OpenWhen != nil {
			return p.OpenWhen()
		}
		return p.Open
	}
	width := float32(42)
	if glyph == "" {
		width = 28
	}
	if p.Narrow {
		width = 20
	}
	group := activeButtonGroup()
	curTheme := theme.Bound()
	el.Label(label).HasPopup(mygo.PopupMenu).Expanded(isOpen).FocusRing(false)
	setControlAvailability(el, p.Disabled)
	el.Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Width(width), s.Height(26), s.AlignSelf(s.Start),
		s.Dynamic(func() s.Attr {
			t := curTheme()
			attrs := []s.Attr{
				s.BorderWidth(1), s.BorderColor(theme.Color(t.Colors.OutlineBorder)),
				theme.ShadowAttr(t.Shadows.XS),
			}
			if glyph != "" && !p.Disabled {
				attrs = append(attrs, s.Cursor(s.CursorGrab))
			}
			if group != nil {
				fill := t.Colors.Outline
				if isOpen() {
					fill = t.Colors.Muted
				}
				attrs = append(attrs, s.Background(theme.Color(fill)))
			}
			if !p.Disabled {
				attrs = append(attrs, s.FocusVisible(theme.FocusRingAttr(t, false)))
			}
			return s.Of(attrs...)
		}),
	)
	if group != nil {
		*group = append(*group, groupButton{
			element:   el,
			radius:    func(t *token.Theme) float32 { return min(t.Geo.ControlRadius, 8) },
			hasBorder: func(*token.Theme) bool { return true },
		})
	} else {
		theme.SurfaceFunc(el, func() s.Color {
			t := curTheme()
			if isOpen() {
				return theme.Color(t.Colors.Muted)
			}
			return theme.Color(t.Colors.Outline)
		}, func() float32 { return min(curTheme().Geo.ControlRadius, 8) })
	}
	return el.Children(func() {
		if glyph == "" {
			icon.Glyph("plus", 12, s.Transparent).
				Style(s.TextColor(func() s.Color { return theme.Color(curTheme().Colors.Foreground) })).
				AccessHidden(true)
			return
		}
		inkFn := func() s.Color {
			if p.GlyphColorWhen != nil {
				if c := p.GlyphColorWhen(); c.A != 0 {
					return c
				}
			}
			if p.GlyphColor.A != 0 {
				return p.GlyphColor
			}
			return theme.Color(curTheme().Colors.Foreground)
		}
		if !p.Narrow {
			mygo.Box().Style(s.Width(24), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				icon.Glyph(glyph, 12, s.Transparent).Style(s.TextColor(inkFn)).AccessHidden(true)
			})
		}
		mygo.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			icon.Glyph("grip-vertical", 12, s.Transparent).
				Style(s.TextColor(func() s.Color { return theme.Color(curTheme().Colors.MutedForeground) })).
				AccessHidden(true)
		})
	})
}
