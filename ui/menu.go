package ui

import (
	s "github.com/egoist/mygo/style"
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
	MenuGrid
)

// MenuItem describes one row. Children opens a submenu. Checked reflects the
// caller's model and OnSelect updates it; CheckedSig or CheckedWhen may also
// bind check/switch state reactively. Switch rows always keep the menu open.
type MenuItem struct {
	panel func(mygo.Element, *mygo.MenuParts)
	// Subpanel hosts a picker such as a table-size grid. Its callback closes
	// the entire menu tree once the user confirms a value.
	Subpanel                         func(close func())
	SubmenuWidth                     float32 // Zero inherits the parent menu width.
	ID, Label, Description, Shortcut string
	Icon                             icon.Name
	Kind                             MenuItemKind
	Checked, Disabled, Destructive   bool
	CheckedSig                       *mygo.Signal[bool]
	CheckedWhen                      func() bool
	Inset, KeepOpen                  bool
	Children                         []MenuItem
	OnSelect                         func()
}

// MenuPanel supplies a complete menu body in place of a list of rows.
// Use it as the Children of a submenu to keep native keyboard navigation,
// hover tracking and dismissal while sharing a custom layout with a popover.
func MenuPanel(build func(panel mygo.Element, parts *mygo.MenuParts)) []MenuItem {
	return []MenuItem{{panel: build}}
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

// Menu draws a menu button and returns its native trigger. Passing nil open
// keeps the open flag local to this instance.
func Menu(open *mygo.Signal[bool], label string, items []MenuItem, props ...MenuProps) mygo.Element {
	return MenuFunc(open, label, func() []MenuItem { return items }, props...)
}

// MenuFunc draws a menu button whose items are evaluated each time the menu opens.
func MenuFunc(open *mygo.Signal[bool], label string, itemsFn func() []MenuItem, props ...MenuProps) mygo.Element {
	p := controlOption(props)
	callerOpen := open
	if open == nil {
		open = mygo.NewSignal(false)
	}
	raised := isRaisedControls()
	curTheme := theme.Bound()
	initialEmpty := itemsFn == nil || len(mygo.Untrack(itemsFn)) == 0
	off := p.Disabled || initialEmpty
	menuOpen := open
	if off {
		menuOpen = mygo.NewSignal(false)
		if callerOpen != nil {
			mygo.Watch(callerOpen.Get, func(isOpen, _ bool) {
				if isOpen {
					callerOpen.Set(false)
				}
			})
		}
	}
	m := mygo.MenuBase(menuOpen)
	trigger := m.Trigger
	if !trigger.Valid() {
		return trigger
	}
	trigger.BaseStyle(s.AlignSelf(s.Start), s.NoShrink(true)).Label(controlName(p.AriaLabel, label))

	caption, trailing, variant := label, icon.Name("chevron-down"), ButtonOutline
	if p.IconOnly {
		caption, trailing, variant = "", "", ButtonGhost
	}
	setControlAvailability(trigger, off)

	trigger.Style(
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			t := curTheme()
			_, ink, hasBorder, shadowAttr := buttonAppearance(t, variant, menuOpen.Get(), false, raised)
			var attrs []s.Attr
			if p.IconOnly {
				attrs = append(attrs, s.Width(t.Geo.SmallHeight), s.Height(t.Geo.SmallHeight))
			} else {
				attrs = append(attrs,
					s.Height(t.Geo.ControlHeight),
					s.Padding(0, 8, 0, 10),
					s.Gap(6),
					s.FontSize(t.Geo.Body),
				)
			}
			attrs = append(attrs, s.TextColor(ink))
			if hasBorder {
				attrs = append(attrs, s.BorderWidth(1), s.BorderColor(theme.Color(t.Colors.OutlineBorder)))
			}
			if shadowAttr != (s.Attr{}) {
				attrs = append(attrs, shadowAttr)
			}
			if !off {
				attrs = append(attrs, s.FocusVisible(theme.FocusRingAttr(t, false)))
			}
			return s.Of(attrs...)
		}),
	).FocusRing(false)

	trigger.Style(s.Radius(func() float32 { return max(0, curTheme().Geo.ControlRadius) }))
	trigger.MaterialFunc(func() mygo.Material {
		t := curTheme()
		isOpen := menuOpen.Get()
		rest, _, _, _ := buttonAppearance(t, variant, isOpen, false, raised)
		if off {
			return theme.ContinuousFill(rest)
		}
		hover, _, _, _ := buttonAppearance(t, variant, isOpen, true, raised)
		return theme.ContinuousHoverFill(rest, hover)
	})

	buttonContent(trigger, caption, p.Icon, trailing, 16)

	m.Popup(func(panel mygo.Element) {
		var rows []MenuItem
		if itemsFn != nil {
			rows = mygo.Untrack(itemsFn)
		}
		panel.Label(controlName(p.AriaLabel, label))
		qm := quietMenu{parts: m, width: p.Width, curTheme: curTheme}
		qm.panel(panel, rows)
	}, menuPlacement(p))
	return trigger
}

// ContextMenu gives target a menu of items in Menu's look, named label for
// assistive technology. Empty items attach nothing.
func ContextMenu(target mygo.Element, open *mygo.Signal[bool], label string, items []MenuItem) {
	if !target.Valid() || len(items) == 0 {
		return
	}
	ContextMenuFunc(target, open, label, func() []MenuItem { return items })
}

// ContextMenuFunc gives target a context menu whose items are evaluated each time it opens.
func ContextMenuFunc(target mygo.Element, open *mygo.Signal[bool], label string, itemsFn func() []MenuItem) {
	if !target.Valid() || itemsFn == nil {
		return
	}
	if open == nil {
		open = mygo.NewSignal(false)
	}
	curTheme := theme.Bound()
	m := mygo.ContextMenuBase(target, open)
	m.Popup(func(panel mygo.Element) {
		rows := mygo.Untrack(itemsFn)
		panel.Label(label)
		qm := quietMenu{parts: m, curTheme: curTheme}
		qm.panel(panel, rows)
	}, mygo.Placement{EdgeMargin: 8})
}

type quietMenu struct {
	root     *mygo.MenuParts
	parts    *mygo.MenuParts
	width    float32
	curTheme func() *token.Theme
}

// MenuIconGrid lays out the six-column icon section used by block and insert menus.
func MenuIconGrid(draw func()) {
	mygo.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(6, s.Fr(1))), s.Gap(2), s.PaddingY(3), s.NoShrink(true)).Children(draw)
}

func (m quietMenu) panel(panel mygo.Element, rows []MenuItem) {
	if len(rows) == 1 && rows[0].panel != nil {
		theme.WithScope(m.curTheme, func() { rows[0].panel(panel, m.parts) })
		return
	}
	if m.root == nil {
		m.root = m.parts
	}
	c := mygo.Current()
	t := mygo.Untrack(m.curTheme)
	mg := t.Geo.ResolvedMenu()
	winSize := c.Size()
	scrollSt := mygo.NewScrollState()
	panel.Style(
		s.Direction(s.Vertical),
		s.Dynamic(func() s.Attr {
			cur := m.curTheme()
			curMG := cur.Geo.ResolvedMenu()
			return s.Of(
				s.Padding(curMG.Padding),
				MenuText(curMG),
				s.TextColor(theme.Color(cur.Colors.Foreground)),
				theme.ShadowAttr(cur.Shadows.Popover),
			)
		}),
	)
	theme.SurfaceFunc(panel,
		func() s.Color { return theme.Color(m.curTheme().Colors.Popover) },
		func() float32 { return m.curTheme().Geo.ResolvedMenu().Radius },
	)
	for _, item := range rows {
		switch item.Kind {
		case MenuGrid:
			MenuIconGrid(func() {
				for _, entry := range item.Children {
					cell := m.parts.Item().Label(entry.Label).Style(s.Width(s.Fill), s.Height(30), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
					cell.Children(func() {
						tile := mygo.Box().Style(s.Width(24), s.Height(24), s.Align(s.Center), s.Justify(s.Center), s.Radius(mg.RowRadius), s.Dynamic(func() s.Attr {
							t := m.curTheme()
							if entry.Checked || cell.Focused() {
								return s.Background(theme.Color(t.Colors.Accent))
							}
							return s.Attr{}
						})).IgnoreInput(true)
						tile.Children(func() { icon.Glyph(entry.Icon, 16, s.Color{}).AccessHidden(true) })
					})
					cell.OnClick(entry.OnSelect)
					Tooltip(cell, entry.Label)
				}
			})
		case MenuSeparator:
			m.parts.Separator().Style(
				s.NoShrink(true), s.Height(0.5),
				s.Margin(mg.SeparatorMargin, mg.PaddingX),
				s.Background(func() s.Color { return theme.Color(m.curTheme().Colors.Border) }),
			)
		case MenuLabel:
			mygo.Row().Style(
				s.Height(mg.LabelHeight), s.NoShrink(true),
				s.Align(s.Center), s.PaddingX(mg.PaddingX),
			).Children(func() {
				mygo.Text(item.Label).Style(
					s.SingleLine(true), s.FontSize(mg.ShortcutSize),
					s.TextColor(func() s.Color { return theme.Color(m.curTheme().Colors.MutedForeground) }),
				)
			})
		default:
			m.item(item, mg)
		}
	}
	extra := quietScrollbarFunc(panel, scrollSt, t,
		func() float32 { return m.curTheme().Geo.ResolvedMenu().Radius },
		func() float32 { return m.curTheme().Geo.ResolvedMenu().Padding },
	)
	// Ordinary menus use the host width. Only reserve extra width where
	// a shortcut and its translated label need to share the same row.
	width := m.width
	if width <= 0 {
		width = menuWidth(rows, mg)
	}
	panel.Style(s.Width(func() s.Length {
		return s.Px(min(max(winSize.Get().Width-16, 0), max(128, width)+extra()))
	}))
}

func menuWidth(rows []MenuItem, g token.MenuGeometry) float32 {
	width := g.Width
	for _, it := range rows {
		if it.Shortcut == "" {
			continue
		}
		label := MenuText(g)
		hint := s.Of(label, s.FontSize(g.ShortcutSize), s.LetterSpacing(g.ShortcutSize*.1))
		w := 2*(g.Padding+g.PaddingX) + g.Gap +
			mygo.ShapeText(it.Label, label, 0).Width + mygo.ShapeText(it.Shortcut, hint, 0).Width
		if it.Icon != "" || it.Inset {
			w += g.IconSize + g.Gap
		}
		if it.Kind == MenuCheck || it.Kind == MenuRadio || len(it.Children) > 0 || it.Subpanel != nil {
			w += g.IconSize + g.Gap
		}
		width = max(width, w)
	}
	return width
}

func (m quietMenu) item(it MenuItem, mg token.MenuGeometry) {
	c := mygo.Current()
	var (
		row        mygo.Element
		sub        *mygo.MenuParts
		expanded   *mygo.Signal[bool]
		checkedSig *mygo.Signal[bool]
	)
	switch {
	case len(it.Children) > 0 || it.Subpanel != nil:
		sub = m.parts.Submenu()
		expanded = mygo.NewSignal(false)
		row = sub.Trigger.HasPopup(mygo.PopupMenu)
	case it.Kind == MenuRadio:
		if it.CheckedSig != nil {
			checkedSig = it.CheckedSig
		} else {
			initVal := it.Checked
			if it.CheckedWhen != nil {
				initVal = mygo.Untrack(it.CheckedWhen)
			}
			checkedSig = mygo.NewSignal(initVal)
			if it.CheckedWhen != nil {
				mygo.Watch(it.CheckedWhen, func(v, _ bool) { checkedSig.Set(v) })
			}
		}
		row = m.parts.RadioItem(checkedSig, true)
	case it.Kind == MenuCheck || it.Kind == MenuSwitch:
		if it.CheckedSig != nil {
			checkedSig = it.CheckedSig
		} else {
			initVal := it.Checked
			if it.CheckedWhen != nil {
				initVal = mygo.Untrack(it.CheckedWhen)
			}
			checkedSig = mygo.NewSignal(initVal)
			if it.CheckedWhen != nil {
				mygo.Watch(it.CheckedWhen, func(v, _ bool) { checkedSig.Set(v) })
			}
		}
		row = m.parts.CheckItem(checkedSig)
	default:
		row = m.parts.Item()
	}

	row.Label(it.Label).Description(it.Description).FocusRing(false)
	setControlAvailability(row, it.Disabled)
	if it.KeepOpen || it.Kind == MenuSwitch {
		row.KeepOpen()
	}

	inkPair := func(t *token.Theme) (ink, caption, fill s.Color, hi bool) {
		ink, caption = theme.Color(t.Colors.Foreground), theme.Color(t.Colors.MutedForeground)
		fill = theme.Color(t.Colors.Accent)
		if it.Destructive {
			ink, fill = theme.Color(t.Colors.Destructive), theme.Color(t.Colors.DestructiveSoft)
		}
		hi = !it.Disabled && (row.Focused() || expanded != nil && expanded.Get())
		if hi && !it.Destructive {
			ink = theme.Color(t.Colors.AccentForeground)
			caption = ink
		}
		return ink, caption, fill, hi
	}

	rowAttrs := []s.Attr{
		s.Direction(s.Horizontal), s.NoShrink(true),
		s.PaddingX(mg.PaddingX), s.Gap(mg.Gap), s.Align(s.Center),
		s.Radius(mg.RowRadius),
	}
	if it.Description == "" {
		rowAttrs = append(rowAttrs, s.Height(mg.RowHeight))
	} else {
		rowAttrs = append(rowAttrs, s.MinHeight(mg.RowHeight), s.PaddingY(6))
	}
	rowAttrs = append(rowAttrs, s.TextColor(func() s.Color {
		ink, _, _, _ := inkPair(m.curTheme())
		return ink
	}))
	row.Style(rowAttrs...)
	row.MaterialFunc(func() mygo.Material {
		_, _, fill, hi := inkPair(m.curTheme())
		if !hi {
			return nil
		}
		return theme.ContinuousFill(fill)
	})

	captionFn := func() s.Color {
		_, caption, _, _ := inkPair(m.curTheme())
		return caption
	}

	row.Children(func() {
		if it.Icon != "" {
			icon.Glyph(it.Icon, mg.IconSize, s.Color{}).Style(s.NoShrink(true)).AccessHidden(true)
		} else if it.Inset {
			mygo.Box().Style(s.Width(mg.IconSize), s.NoShrink(true))
		}
		mygo.Column().Style(s.MinWidth(0), s.Grow(1)).Children(func() {
			mygo.Text(it.Label).Style(s.SingleLine(true), s.FixedLineHeight(mg.LineHeight))
			if it.Description != "" {
				mygo.Text(it.Description).Style(
					s.MaxLines(2), s.FontSize(mg.ShortcutSize),
					s.FixedLineHeight(mg.ShortcutSize+4), s.TextColor(captionFn),
				)
			}
		})
		if it.Shortcut != "" {
			mygo.Text(it.Shortcut).Style(
				s.SingleLine(true), s.NoShrink(true),
				s.FontSize(mg.ShortcutSize), s.LetterSpacing(mg.ShortcutSize*.1),
				s.TextColor(captionFn),
			)
		}
		switch {
		case len(it.Children) > 0 || it.Subpanel != nil:
			mygo.Show(func() bool { return c.Direction() == mygo.RightToLeft }, func() {
				icon.Glyph("chevron-left", mg.IconSize, s.Color{}).Style(s.NoShrink(true)).AccessHidden(true)
			}, func() {
				icon.Glyph("chevron-right", mg.IconSize, s.Color{}).Style(s.NoShrink(true)).AccessHidden(true)
			})
		case it.Kind == MenuSwitch:
			menuSwitch(checkedSig, m.curTheme)
		case it.Kind == MenuCheck || it.Kind == MenuRadio:
			mygo.Box().Style(s.Width(mg.IconSize), s.Height(mg.IconSize), s.NoShrink(true)).Children(func() {
				mygo.Show(checkedSig, func() {
					icon.Glyph("check", mg.IconSize, s.Color{}).AccessHidden(true)
				})
			})
		}
	})

	if sub != nil {
		children := it.Children
		sub.Popup(func(panel mygo.Element) {
			// Keep the parent row highlighted when keyboard or pointer focus
			// moves into the submenu. Closing it restores normal row focus.
			mygo.Watch(panel.FocusWithin, func(inside, _ bool) {
				if inside {
					expanded.Set(true)
				}
			})
			mygo.OnCleanup(func() { expanded.Set(false) })
			panel.Label(it.Label)
			if it.Subpanel != nil {
				panel.Style(s.Direction(s.Vertical), s.Dynamic(func() s.Attr { return theme.ShadowAttr(m.curTheme().Shadows.Popover) }))
				theme.SurfaceFunc(panel, func() s.Color { return theme.Color(m.curTheme().Colors.Popover) }, func() float32 { return m.curTheme().Geo.ControlRadius })
				theme.WithScope(m.curTheme, func() { it.Subpanel(m.root.Close) })
				return
			}
			width := it.SubmenuWidth
			if width <= 0 {
				width = m.width
			}
			sm := quietMenu{root: m.root, parts: sub, width: width, curTheme: m.curTheme}
			sm.panel(panel, children)
		}, mygo.Placement{Side: mygo.SideRight, Offset: 2, EdgeMargin: 8})
	} else if !it.Disabled && it.OnSelect != nil {
		onSel := it.OnSelect
		row.OnClick(onSel)
	}
}

// The menu row owns the single keyboard stop and check-box semantics.
func menuSwitch(on *mygo.Signal[bool], curTheme func() *token.Theme) {
	c := mygo.Current()
	initX := float32(0)
	if on.Peek() {
		initX = 1
	}
	anim := mygo.NewAnimated(initX, mygo.Animation{Duration: mygo.Untrack(curTheme).Motion.Switch})
	mygo.Watch(on.Get, func(cur, prev bool) {
		if cur == prev {
			return
		}
		target := float32(0)
		if cur {
			target = 1
		}
		dur := mygo.Untrack(curTheme).Motion.Switch
		if dur > 0 && !c.Preferences().ReduceMotion && !c.Instant() {
			anim.Animate(target, mygo.Animation{Duration: dur})
		} else {
			anim.Jump(target)
		}
	})

	track := mygo.Row().Style(
		s.NoShrink(true), s.Align(s.Center), s.PaddingX(1),
		s.Dynamic(func() s.Attr {
			t := curTheme()
			return s.Of(
				s.Width(t.Geo.SwitchWidth), s.Height(t.Geo.SwitchHeight),
				theme.ShadowAttr(t.Shadows.XS),
			)
		}),
	).AccessHidden(true).IgnoreInput(true)
	theme.SurfaceFunc(track, func() s.Color {
		trackFill, _ := switchColors(curTheme(), anim.Get())
		return trackFill
	}, func() float32 { return curTheme().Geo.SwitchHeight / 2 })
	track.Children(func() {
		knob := mygo.Box().Style(
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				thumb := curTheme().Geo.SwitchThumb
				return s.Of(s.Width(thumb), s.Height(thumb))
			}),
			mygo.LivePose(func() s.Transform {
				t := curTheme()
				dx := (t.Geo.SwitchWidth - 2 - t.Geo.SwitchThumb) * anim.Get()
				if c.Direction() == mygo.RightToLeft {
					dx = -dx
				}
				return s.Transform{X: dx}
			}),
		)
		theme.SurfaceFunc(knob, func() s.Color {
			_, thumbFill := switchColors(curTheme(), anim.Get())
			return thumbFill
		}, func() float32 { return curTheme().Geo.SwitchThumb / 2 })
	})
}

func menuPlacement(p MenuProps) mygo.Placement {
	place := mygo.Placement{Side: mygo.SideBottom, Align: s.Start, Offset: 4, EdgeMargin: 8}
	if p.AlignEnd {
		place.Align = s.End
	}
	return place
}

// MenuOn uses an existing control as the trigger, keeping its geometry and semantics.
func MenuOn(trigger mygo.Element, open *mygo.Signal[bool], label string, items func() []MenuItem, props ...MenuProps) {
	p := controlOption(props)
	cur := theme.Bound()
	m := trigger.MenuBase(open)
	m.Popup(func(panel mygo.Element) {
		panel.Label(label)
		qm := quietMenu{parts: m, width: p.Width, curTheme: cur}
		qm.panel(panel, mygo.Untrack(items))
	}, menuPlacement(p))
}
