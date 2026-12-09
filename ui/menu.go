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
)

// MenuItem describes one row. Children opens a submenu. Checked reflects the
// caller's model and OnSelect updates it; CheckedSig or CheckedWhen may also
// bind check/switch state reactively. Switch rows always keep the menu open.
type MenuItem struct {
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
	owner := mygo.Box().Style(s.AlignSelf(s.Start), s.NoShrink(true))
	if !owner.Valid() {
		return owner
	}
	p := controlOption(props)
	callerOpen := open
	if open == nil {
		open = mygo.NewSignal(false)
	}
	raised := isRaisedControls()
	curTheme := theme.Bound()
	var trigger mygo.Element
	owner.Children(func() {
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
		trigger = m.Trigger.Label(controlName(p.AriaLabel, label))
		hovered := mygo.NewSignal(false)
		trigger.OnHover(func(on bool) { hovered.Set(on) })

		caption, trailing, variant := label, icon.Name("chevron-down"), ButtonOutline
		if p.IconOnly {
			caption, trailing, variant = "", "", ButtonGhost
		}
		setControlAvailability(trigger, off)

		trigger.Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				t := curTheme()
				hov := !off && hovered.Get()
				_, ink, hasBorder, shadowAttr := buttonAppearance(t, variant, menuOpen.Get(), hov, raised)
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
				if trigger.FocusVisible() && !off {
					attrs = append(attrs, theme.FocusRingAttr(t, false))
				}
				return s.Of(attrs...)
			}),
		).FocusRing(false)

		theme.SurfaceFunc(trigger, func() s.Color {
			t := curTheme()
			fill, _, _, _ := buttonAppearance(t, variant, menuOpen.Get(), !off && hovered.Get(), raised)
			return fill
		}, func() float32 { return curTheme().Geo.ControlRadius })

		buttonContent(trigger, caption, p.Icon, trailing, 16, func() s.Color {
			t := curTheme()
			_, ink, _, _ := buttonAppearance(t, variant, menuOpen.Get(), !off && hovered.Get(), raised)
			return ink
		})

		place := mygo.Placement{Side: mygo.SideBottom, Align: s.Start, Offset: 4, EdgeMargin: 8}
		if p.AlignEnd {
			place.Align = s.End
		}
		m.Popup(func(panel mygo.Element) {
			var rows []MenuItem
			if itemsFn != nil {
				rows = mygo.Untrack(itemsFn)
			}
			panel.Label(controlName(p.AriaLabel, label))
			qm := quietMenu{parts: m, width: p.Width, curTheme: curTheme}
			qm.panel(panel, rows)
		}, place)
	})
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
	parts    *mygo.MenuParts
	width    float32
	curTheme func() *token.Theme
}

func (m quietMenu) panel(panel mygo.Element, rows []MenuItem) {
	c := mygo.Current()
	t := mygo.Untrack(m.curTheme)
	mg := t.Geo.ResolvedMenu()
	winSize := c.Size()
	width := m.width
	if width <= 0 {
		width = mg.Width
	}
	scrollSt := mygo.NewScrollState()
	panel.Style(
		s.Direction(s.Vertical),
		s.Padding(mg.Padding),
		s.FontSize(mg.FontSize),
		s.TextColor(theme.Color(t.Colors.Foreground)),
		theme.ShadowAttr(t.Shadows.Popover),
	)
	theme.Surface(panel, theme.Color(t.Colors.Popover), mg.Radius)
	for _, item := range rows {
		switch item.Kind {
		case MenuSeparator:
			m.parts.Separator().Style(
				s.NoShrink(true), s.Height(0.5),
				s.Margin(mg.SeparatorMargin, mg.PaddingX),
				s.Background(theme.Color(t.Colors.Border)),
			)
		case MenuLabel:
			mygo.Row().Style(
				s.Height(mg.LabelHeight), s.NoShrink(true),
				s.Align(s.Center), s.PaddingX(mg.PaddingX),
			).Children(func() {
				mygo.Text(item.Label).Style(
					s.SingleLine(true), s.FontSize(mg.ShortcutSize),
					s.TextColor(theme.Color(t.Colors.MutedForeground)),
				)
			})
		default:
			m.item(item, mg)
		}
	}
	extra := quietScrollbar(panel, scrollSt, t, mg.Radius, mg.Padding)
	panel.Style(s.Width(func() s.Length {
		w := winSize.Get().Width
		return s.Px(min(max(w-16, 0), max(128, width)+extra()))
	}))
}

func (m quietMenu) item(it MenuItem, mg token.MenuGeometry) {
	c := mygo.Current()
	var (
		row        mygo.Element
		sub        *mygo.MenuParts
		checkedSig *mygo.Signal[bool]
	)
	switch {
	case len(it.Children) > 0:
		sub = m.parts.Submenu()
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
		hi = row.Focused() && !it.Disabled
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

	inkFn := func() s.Color {
		ink, _, _, _ := inkPair(m.curTheme())
		return ink
	}
	captionFn := func() s.Color {
		_, caption, _, _ := inkPair(m.curTheme())
		return caption
	}

	row.Children(func() {
		if it.Icon != "" {
			icon.Glyph(it.Icon, mg.IconSize, s.Transparent).Style(s.NoShrink(true), s.TextColor(inkFn)).AccessHidden(true)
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
		case len(it.Children) > 0:
			mygo.Show(func() bool { return c.Direction() == mygo.RightToLeft }, func() {
				icon.Glyph("chevron-left", mg.IconSize, s.Transparent).Style(s.NoShrink(true), s.TextColor(inkFn)).AccessHidden(true)
			}, func() {
				icon.Glyph("chevron-right", mg.IconSize, s.Transparent).Style(s.NoShrink(true), s.TextColor(inkFn)).AccessHidden(true)
			})
		case it.Kind == MenuSwitch:
			menuSwitch(checkedSig, m.curTheme)
		case it.Kind == MenuCheck || it.Kind == MenuRadio:
			mygo.Box().Style(s.Width(mg.IconSize), s.Height(mg.IconSize), s.NoShrink(true)).Children(func() {
				mygo.Show(checkedSig, func() {
					icon.Glyph("check", mg.IconSize, s.Transparent).Style(s.TextColor(inkFn)).AccessHidden(true)
				})
			})
		}
	})

	if sub != nil {
		children := it.Children
		sub.Popup(func(panel mygo.Element) {
			panel.Label(it.Label)
			sm := quietMenu{parts: sub, width: m.width, curTheme: m.curTheme}
			sm.panel(panel, children)
		}, mygo.Placement{Side: mygo.SideRight, Offset: 2, EdgeMargin: 8})
	} else if !it.Disabled && it.OnSelect != nil {
		onSel := it.OnSelect
		row.OnClick(onSel)
	}
}

// The menu row owns the single keyboard stop and check-box semantics.
func menuSwitch(on *mygo.Signal[bool], curTheme func() *token.Theme) {
	initX := float32(0)
	if on.Peek() {
		initX = 1
	}
	anim := mygo.NewAnimated(initX, mygo.Animation{Duration: mygo.Untrack(curTheme).Motion.Switch})
	mygo.Watch(on.Get, func(cur, _ bool) {
		target := float32(0)
		if cur {
			target = 1
		}
		anim.Animate(target, mygo.Animation{Duration: mygo.Untrack(curTheme).Motion.Switch})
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
		knob := mygo.Box().Style(s.Dynamic(func() s.Attr {
			t := curTheme()
			width, thumb := t.Geo.SwitchWidth, t.Geo.SwitchThumb
			return s.Of(
				s.Width(thumb), s.Height(thumb),
				s.MarginStart((width-2-thumb)*anim.Get()),
			)
		}))
		theme.SurfaceFunc(knob, func() s.Color {
			_, thumbFill := switchColors(curTheme(), anim.Get())
			return thumbFill
		}, func() float32 { return curTheme().Geo.SwitchThumb / 2 })
	})
}
