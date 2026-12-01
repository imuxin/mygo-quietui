package document

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
)

// Below this width even a compact menu and Copy cannot share a row with the
// disclosure and a single 13 pt caption character.
func (h codeHeader) toolbarOnSecondRow() bool {
	width := h.box.LayoutBounds().W
	room := width - 2 - (h.g.FoldStart + 24) - 2 - 2
	return width > 0 && room < 2*h.g.ToolIcon+2+13
}

// headerInsets keeps Quiet's caption and trailing insets until the three icon
// buttons and one editable character would no longer fit between them.
func (h codeHeader) headerInsets(code *Code) (start, end, gap float32) {
	if h.toolbarOnSecondRow() {
		return 16, 1, 0
	}
	start, end, gap = h.g.CaptionStart, h.g.HeaderInset, 16
	width := h.box.LayoutBounds().W
	if code.HideLineNumbers {
		start = 16
		if width > 0 && width < h.g.CaptionStart+276 {
			start = max(start, h.g.FoldStart+24)
		}
	}
	icons := 14 + 2*(h.g.ToolIcon+6) + 2*8
	if width > 0 && width-2-start-end-gap < icons+16 {
		return h.g.FoldStart + 24, 2, 2
	}
	return start, end, gap
}

func (h codeHeader) tools(code *Code, open *bool, folded, editing bool) {
	c := h.c
	width := h.box.LayoutBounds().W
	h.box.Draw(func(_ *mygo.Painter, r mygo.Rect) {
		if r.W != width {
			c.Invalidate()
		}
	})
	start, end, gap := h.headerInsets(code)
	room := max(0, width-2-start-end-gap)
	compact := width > 0 && width < h.g.CaptionStart+276
	spacing, iconWidth := float32(17), float32(0)
	stacked := h.toolbarOnSecondRow()
	switch {
	case stacked:
		room, spacing, iconWidth = width-2, 2, 14
		h.box.Padding(22, 0, 0, 0)
	case gap == 2:
		spacing, iconWidth = 2, h.g.ToolIcon
	case compact:
		spacing, iconWidth = 8, h.g.ToolIcon+6
	}
	// Quiet reserves 50 pt for the caption. In a narrow row it can still use
	// a third of the space while a long language name ellipsizes beside it.
	caption := min(50, room/3)
	tools := mygo.Row(c.Key("code actions")).Shrink(0).Gap(spacing).AlignItems(mygo.Center)
	if stacked {
		caption = 0
		tools.Absolute().Right(0).Top(32)
	}
	menuOpen := mygo.Local(tools, "more actions", func() bool { return false })
	overflow := compact && !folded && room-min(16, caption) < 14+2*iconWidth+2*spacing
	visible := h.box.Hovered() || editing || *open || (overflow && *menuOpen) || tools.FocusWithin()
	if !overflow {
		*menuOpen = false
		menuOpen = nil
	}
	if !visible {
		tools.Opacity(0).AccessHidden(true)
		if compact && !stacked {
			tools.Absolute().Right(end)
		}
	}
	if width > 0 && (folded || !compact) {
		tools.MaxWidth(room - caption)
	}
	tools.Children(func() {
		if folded {
			lang := mygo.Row(c.Key("folded language")).Height(22).MinWidth(0).PaddingX(4).AlignItems(mygo.Center)
			if gap < 16 {
				lang.PaddingX(0)
			}
			lang.Children(func() {
				mygo.Text(c, codeLanguageName(code.Language)).MinWidth(0).MaxWidth(120).SingleLine().FontSize(14).TextColor(theme.Color(h.colors.ToolText))
			})
			h.divider(lang, -8, compact)
		} else {
			h.languageAndWrap(code, open, menuOpen, iconWidth)
		}
		clipboard := c.Services()
		h.action("copy", "复制", "copy", iconWidth, func() { clipboard.WriteClipboard(code.Source) })
	})
}

// The overflow menu hands the same anchor and its keyboard focus to the
// searchable language picker. While the picker owns it, pressing it dismisses.
func (h codeHeader) languageAndWrap(code *Code, open, menuOpen *bool, iconWidth float32) {
	c := h.c
	name := codeLanguageName(code.Language)
	trigger := mygo.ButtonBase(c.Key("select language")).Description(name)
	wrapLabel := "自动换行"
	if code.Wrap {
		wrapLabel = "取消换行"
	}
	toggleWrap := func() { code.Wrap = !code.Wrap }
	if menuOpen != nil {
		trigger.Role(mygo.RoleMenuButton).Label("更多代码操作").Width(iconWidth)
		h.actionFace(trigger).Children(func() {
			icon.Glyph(c, "more", min(h.g.ToolIcon, iconWidth), theme.Color(h.colors.Icon))
		})
		if *open {
			h.onPress(trigger, func() { *open = false })
		} else {
			trigger.PopoverMenuButton(func(m *mygo.Menu) {
				if m.Item("代码语言").Chosen() {
					trigger.Focus(mygo.FocusOptions{PreventScroll: true})
					*open = true
				}
				if m.Item(wrapLabel).Chosen() {
					toggleWrap()
				}
			}, mygo.PopoverMenuButtonOptions{Open: menuOpen})
		}
		if !*open {
			return
		}
	} else {
		trigger.Label("代码语言").MinWidth(14).Shrink(1)
		h.actionFace(h.onPress(trigger, func() { *open = !*open })).Children(func() {
			if iconWidth == 0 {
				mygo.Text(c, name).MinWidth(0).MaxWidth(180).PaddingX(4).SingleLine().FontSize(14).TextColor(theme.Color(h.colors.Language))
			}
			icon.Glyph(c, "caret-down", 14, theme.Color(h.colors.Icon)).Shrink(0)
		})
		h.divider(trigger, -8, iconWidth > 0)
		wrap := h.action("wrap", wrapLabel, "wrap-text", iconWidth, toggleWrap)
		h.divider(wrap, h.g.WrapDivider, iconWidth > 0)
	}
	codeLanguagePicker(c, h.box, trigger, open, &code.Language)
}

func (h codeHeader) actionFace(button mygo.Element) mygo.Element {
	button.Height(22).Radius(4).Cursor(mygo.CursorPointer)
	if button.Pressed() {
		button.Background(theme.Color(h.colors.Pressed))
	} else if button.Hovered() || button.FocusVisible() {
		button.Background(theme.Color(h.colors.Hover))
	}
	return button
}

func (h codeHeader) action(key, label string, glyph icon.Name, iconWidth float32, activate func()) mygo.Element {
	button := mygo.ButtonBase(h.c.Key(key)).Label(label).Height(22).KeepFocus()
	face := h.actionFace(h.onPress(button, activate))
	size := h.g.ToolIcon
	if iconWidth > 0 {
		size = min(size, iconWidth)
		face.Width(iconWidth)
	} else {
		face.Padding(0, 4, 0, 2).Gap(4)
	}
	face.Children(func() {
		icon.Glyph(h.c, glyph, size, theme.Color(h.colors.Icon))
		if iconWidth == 0 {
			mygo.Text(h.c, label).SingleLine().FontSize(14).FixedLineHeight(22).TextColor(theme.Color(h.colors.ToolText))
		}
	})
	return button
}

func (h codeHeader) divider(item mygo.Element, inset float32, compact bool) {
	if compact {
		return
	}
	item.Children(func() {
		mygo.Box(h.c).Absolute().Right(inset).Top(3).Size(1, 16).Background(theme.Color(h.colors.Divider)).IgnoreInput(true).AccessHidden(true)
	})
}
