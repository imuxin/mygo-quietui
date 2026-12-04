package ui

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

// MenuItemKind determines how an entry is presented to the user and to assistive technology.
type MenuItemKind uint8

const (
	MenuCommand MenuItemKind = iota
	MenuLabel
	MenuSeparator
	MenuCheck
	MenuRadio
	MenuSwitch
)

// MenuItem describes one row. Children opens a submenu. Checked reflects the
// caller's model and OnSelect updates it. Switch rows always keep the menu open.
// Assign an ID to a row whose position or label can change while the menu is open.
type MenuItem struct {
	ID, Label, Description, Shortcut string
	Icon                             icon.Name
	Kind                             MenuItemKind
	Checked, Disabled, Destructive   bool
	Inset, KeepOpen                  bool
	Children                         []MenuItem
	OnSelect                         func()
}

// MenuProps styles the trigger and panel. Width defaults to Quiet's 224-point
// small menu. AlignEnd lines up the ends of the button and its menu.
type MenuProps struct {
	Width              float32
	AlignEnd, Disabled bool
	AriaLabel          string
	Icon               icon.Name
	// IconOnly draws Icon in a square ghost button. The label still names the menu.
	IconOnly bool
}

type menuOpenKey struct{}

// Menu draws a menu button and returns its native trigger. The user and caller
// can both change open. Passing nil keeps that flag in this instance. MenuBase
// owns focus, typeahead, arrow navigation, outside dismissal and submenu grace.
func Menu(c *mygo.Context, open *bool, label string, items []MenuItem, props ...MenuProps) mygo.Element {
	owner := mygo.Box(c).AlignSelf(mygo.Start).Shrink(0)
	if !owner.Valid() {
		return owner
	}
	p, t := controlOption(props), theme.Current(c)
	if open == nil {
		open = mygo.Local(owner, menuOpenKey{}, func() bool { return false })
	}
	if p.Disabled || len(items) == 0 {
		*open = false
	}
	var trigger mygo.Element
	owner.Children(func() {
		m := mygo.MenuBase(c, open)
		trigger = m.Trigger.Label(controlName(p.AriaLabel, label))
		caption, trailing, variant := label, icon.Name("chevron-down"), ButtonOutline
		if p.IconOnly {
			trigger.Size(t.Geo.SmallHeight, t.Geo.SmallHeight)
			caption, trailing, variant = "", "", ButtonGhost
		} else {
			trigger.Height(t.Geo.ControlHeight).Padding(0, 8, 0, 10).Gap(6).FontSize(t.Geo.Body)
		}
		off := p.Disabled || len(items) == 0
		setControlAvailability(trigger, off)
		fill, ink := buttonColors(c, trigger, t, ButtonProps{Variant: variant, Selected: *open}, !off && trigger.Hovered())
		theme.Surface(trigger, fill, t.Geo.ControlRadius)
		controlFocus(trigger, t)
		buttonContent(c, trigger, caption, p.Icon, trailing, 16, ink)
		if off {
			*open = false
		}
		menu := quietMenu{c: c, parts: m, theme: t, width: p.Width}
		m.Popup(func(panel mygo.Element) {
			if p.AlignEnd {
				panel.AttachTo(trigger, mygo.AnchorBottomEnd, mygo.AnchorTopEnd)
			}
			panel.Margin(4, 0, 0, 0).Label(controlName(p.AriaLabel, label))
			menu.panel(panel, items)
		})
	})
	return trigger
}

type contextMenuKey struct{}

// ContextMenu gives target a menu of items in Menu's look, named label for
// assistive technology. It opens where target is secondary-clicked, or
// Control-clicked on macOS, and below target for the menu key or Shift+F10
// while target has focus. open works as in Menu. Empty items attach nothing.
func ContextMenu(c *mygo.Context, target mygo.Element, open *bool, label string, items []MenuItem) {
	if !target.Valid() || len(items) == 0 {
		if open != nil {
			*open = false
		}
		return
	}
	if open == nil {
		open = mygo.Local(target, contextMenuKey{}, func() bool { return false })
	}
	m := mygo.ContextMenuBase(c, target, open)
	menu := quietMenu{c: c, parts: m, theme: theme.Current(c)}
	m.Popup(func(panel mygo.Element) {
		panel.Label(label)
		menu.panel(panel, items)
	})
}

type quietMenu struct {
	c     *mygo.Context
	parts mygo.MenuParts
	theme *token.Theme
	width float32
}

func (m quietMenu) panel(panel mygo.Element, rows []MenuItem) {
	c, t := m.c, m.theme
	w, _ := c.Size()
	width := m.width
	if width <= 0 {
		width = 224
	}
	panel.Column().Padding(t.Geo.MenuPadding).AttachEdgeMargin(8).FontSize(t.Geo.Body).TextColor(theme.Color(t.Colors.Foreground))
	theme.Surface(panel, theme.Color(t.Colors.Popover), t.Geo.ControlRadius)
	theme.ApplyShadow(panel, t.Shadows.Popover)
	for _, item := range rows {
		if item.ID != "" {
			c.Key(item.ID)
		}
		switch item.Kind {
		case MenuSeparator:
			mygo.Box(c).Role(mygo.RoleSeparator).Shrink(0).Height(.5).Margin(4, 8).Background(theme.Color(t.Colors.Border))
		case MenuLabel:
			mygo.Row(c).Height(28).Shrink(0).AlignItems(mygo.Center).PaddingX(8).Children(func() {
				mygo.Text(c, item.Label).SingleLine().FontSize(t.Geo.Caption).TextColor(theme.Color(t.Colors.MutedForeground))
			})
		default:
			m.item(item)
		}
	}
	extra := quietScrollbar(c, panel, nil, t, t.Geo.ControlRadius, t.Geo.MenuPadding)
	panel.Width(min(max(w-16, 0), max(128, width)+extra))
}

func (m quietMenu) item(it MenuItem) {
	c, t := m.c, m.theme
	var row mygo.Element
	switch {
	case len(it.Children) > 0:
		row = m.parts.SubmenuItem().HasPopup(mygo.PopupMenu)
	case it.Kind == MenuRadio:
		row = m.parts.RadioItem(it.Checked)
	case it.Kind == MenuCheck || it.Kind == MenuSwitch:
		row = m.parts.CheckItem(it.Checked)
	default:
		row = m.parts.Item()
	}
	row.Label(it.Label).Description(it.Description).Shrink(0).PaddingX(8).Gap(8).AlignItems(mygo.Center)
	if it.Description == "" {
		row.Height(t.Geo.MenuRow)
	} else {
		row.MinHeight(t.Geo.MenuRow).PaddingY(6)
	}
	setControlAvailability(row, it.Disabled)
	if it.KeepOpen || it.Kind == MenuSwitch {
		row.KeepOpen()
	}
	ink, caption := theme.Color(t.Colors.Foreground), theme.Color(t.Colors.MutedForeground)
	fill := t.Colors.Accent
	if it.Destructive {
		ink, fill = theme.Color(t.Colors.Destructive), t.Colors.DestructiveSoft
	}
	if row.Highlighted() && !it.Disabled {
		theme.Surface(row, theme.Color(fill), t.Geo.RowRadius)
		if !it.Destructive {
			ink = theme.Color(t.Colors.AccentForeground)
			caption = ink
		}
	}
	row.TextColor(ink).Children(func() {
		if it.Icon != "" {
			icon.Glyph(c, it.Icon, 16, ink).Shrink(0).AccessHidden(true)
		} else if it.Inset {
			mygo.Box(c).Width(16).Shrink(0)
		}
		mygo.Column(c).MinWidth(0).Grow(1).Children(func() {
			mygo.Text(c, it.Label).SingleLine().FixedLineHeight(20)
			if it.Description != "" {
				mygo.Text(c, it.Description).MaxLines(2).FontSize(t.Geo.Caption).FixedLineHeight(16).TextColor(caption)
			}
		})
		if it.Shortcut != "" {
			mygo.Text(c, it.Shortcut).SingleLine().Shrink(0).FontSize(t.Geo.Caption).LetterSpacing(t.Geo.Caption * .1).TextColor(caption)
		}
		switch {
		case len(it.Children) > 0:
			chevron := icon.Name("chevron-right")
			if c.Direction() == mygo.RightToLeft {
				chevron = "chevron-left"
			}
			icon.Glyph(c, chevron, 16, ink).Shrink(0).AccessHidden(true)
		case it.Kind == MenuSwitch:
			menuSwitch(c, t, it.Checked)
		case it.Kind == MenuCheck || it.Kind == MenuRadio:
			mygo.Box(c).Size(16, 16).Shrink(0).Children(func() {
				if it.Checked {
					icon.Glyph(c, "check", 16, ink).AccessHidden(true)
				}
			})
		}
	})
	if len(it.Children) > 0 {
		m.parts.Submenu(row, func(panel mygo.Element) {
			panel.Margin(-t.Geo.MenuPadding, 0, 0, t.Geo.MenuPadding)
			m.panel(panel, it.Children)
		})
	} else if !it.Disabled && row.Clicked() && it.OnSelect != nil {
		it.OnSelect()
	}
}

// The menu row owns the single keyboard stop and check-box semantics.
func menuSwitch(c *mygo.Context, t *token.Theme, on bool) {
	width, height, thumb := t.Geo.SwitchWidth, t.Geo.SwitchHeight, t.Geo.SwitchThumb
	track := mygo.Row(c).Size(width, height).Shrink(0).AlignItems(mygo.Center).PaddingX(1).AccessHidden(true).IgnoreInput(true)
	x := float32(0)
	if on {
		x = 1
	}
	x = track.Animate("checked", x, t.Motion.Switch)
	trackFill, thumbFill := switchColors(t, x)
	theme.Surface(track, trackFill, height/2)
	theme.ApplyShadow(track, t.Shadows.XS)
	track.Children(func() {
		theme.Surface(mygo.Box(c).Size(thumb, thumb).MarginStart((width-2-thumb)*x), thumbFill, thumb/2)
	})
}
