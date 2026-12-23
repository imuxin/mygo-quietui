package document

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type codeToolbarLayout struct {
	width     float32
	start     float32
	end       float32
	gap       float32
	room      float32
	compact   bool
	stacked   bool
	spacing   float32
	iconWidth float32
	caption   float32
	overflow  bool
}

// Below this width even a compact menu and Copy cannot share a row with the
// disclosure and a single 13 pt caption character.
func (h codeHeader) toolbarOnSecondRow(width float32) bool {
	g := h.geo()
	room := width - 2 - (g.FoldStart + 24) - 2 - 2
	return width > 0 && room < 2*g.ToolIcon+2+13
}

// headerInsets keeps Quiet's caption and trailing insets until the three icon
// buttons and one editable character would no longer fit between them.
func (h codeHeader) headerInsets(width float32) (start, end, gap float32) {
	if h.toolbarOnSecondRow(width) {
		return 16, 1, 0
	}
	g := h.geo()
	start, end, gap = g.CaptionStart, g.HeaderInset, 16
	if h.code.HideLineNumbers {
		start = 16
		if width > 0 && width < g.CaptionStart+276 {
			start = max(start, g.FoldStart+24)
		}
	}
	icons := 14 + 2*(g.ToolIcon+6) + 2*8
	if width > 0 && width-2-start-end-gap < icons+16 {
		return g.FoldStart + 24, 2, 2
	}
	return start, end, gap
}

func (h codeHeader) computeLayout(width float32, folded bool) codeToolbarLayout {
	g := h.geo()
	start, end, gap := h.headerInsets(width)
	room := max(0, width-2-start-end-gap)
	compact := width > 0 && width < g.CaptionStart+276
	spacing, iconWidth := float32(17), float32(0)
	stacked := h.toolbarOnSecondRow(width)
	switch {
	case stacked:
		room, spacing, iconWidth = width-2, 2, 14
	case gap == 2:
		spacing, iconWidth = 2, g.ToolIcon
	case compact:
		spacing, iconWidth = 8, g.ToolIcon+6
	}
	// Quiet reserves 50 pt for the caption. In a narrow row it can still use
	// a third of the space while a long language name ellipsizes beside it.
	caption := min(50, room/3)
	if stacked {
		caption = 0
	}
	overflow := compact && !folded && room-min(16, caption) < 14+2*iconWidth+2*spacing
	return codeToolbarLayout{
		width: width, start: start, end: end, gap: gap, room: room,
		compact: compact, stacked: stacked, spacing: spacing,
		iconWidth: iconWidth, caption: caption, overflow: overflow,
	}
}

func (h codeHeader) tools(open *mygo.Signal[bool], folded func() bool, editing func() bool) {
	menuOpen := mygo.NewSignal(false)
	layout := mygo.NewMemo(func() codeToolbarLayout {
		return h.computeLayout(h.boxWidth(), folded())
	})

	mygo.Watch(func() bool { return layout.Get().overflow }, func(ov, _ bool) {
		if !ov && menuOpen.Peek() {
			menuOpen.Set(false)
		}
	})

	var tools mygo.Element
	visible := func() bool {
		l := layout.Get()
		return h.boxHovered.Get() || editing() || open.Get() || (l.overflow && menuOpen.Get()) || (tools.Valid() && tools.FocusWithin())
	}

	tools = mygo.Row().Key("code actions").Style(
		s.NoShrink(true),
		s.Align(s.Center),
		s.Gap(func() float32 { return layout.Get().spacing }),
		s.Dynamic(func() s.Attr {
			l := layout.Get()
			vis := visible()
			var attrs []s.Attr
			if l.stacked {
				attrs = append(attrs, s.Position(s.Absolute), s.Right(0), s.Top(32))
			} else if !vis && l.compact {
				attrs = append(attrs, s.Position(s.Absolute), s.Right(l.end))
			}
			if l.width > 0 && (folded() || !l.compact) {
				attrs = append(attrs, s.MaxWidth(max(0, l.room-l.caption)))
			}
			if len(attrs) == 0 {
				return s.Attr{}
			}
			return s.Of(attrs...)
		}),
		mygo.LiveOpacity(func() float32 {
			if visible() {
				return 1
			}
			return 0
		}),
	).AccessHidden(func() bool { return !visible() })

	type toolsMode struct {
		folded    bool
		overflow  bool
		compact   bool
		iconWidth float32
		gapNarrow bool
	}
	tools.Children(func() {
		mygo.DynamicOn(func() toolsMode {
			l := layout.Get()
			return toolsMode{
				folded:    folded(),
				overflow:  l.overflow,
				compact:   l.compact,
				iconWidth: l.iconWidth,
				gapNarrow: l.gap < 16,
			}
		}, func(mode toolsMode) {
			if mode.folded {
				padX := float32(4)
				if mode.gapNarrow {
					padX = 0
				}
				lang := mygo.Row().Key("folded language").Style(
					s.Height(22), s.MinWidth(0), s.Padding(0, padX, 0, padX), s.Align(s.Center),
				)
				lang.Children(func() {
					mygo.Text(func() string {
						h.codeRev.Get()
						return codeLanguageName(h.code.Language)
					}).Style(
						s.MinWidth(0), s.MaxWidth(120), s.SingleLine(true), s.FontSize(14),
						s.TextColor(func() s.Color { return theme.Color(h.colors().ToolText) }),
					)
				})
				h.divider(lang, func() float32 { return -8 }, mode.compact)
			} else {
				h.languageAndWrap(open, menuOpen, mode.overflow, mode.iconWidth)
			}
			h.action("copy", func() string { return locale.Copy() }, "copy", mode.iconWidth, func() {
				mygo.Current().WriteClipboard(h.code.Source)
			})
		})
	})
}

// The overflow menu hands the same anchor and its keyboard focus to the
// searchable language picker. While the picker owns it, pressing it dismisses.
func (h codeHeader) languageAndWrap(open, menuOpen *mygo.Signal[bool], overflow bool, iconWidth float32) {
	nameFn := func() string {
		h.codeRev.Get()
		return codeLanguageName(h.code.Language)
	}
	wrapLabelFn := func() string {
		h.codeRev.Get()
		if h.code.Wrap {
			return locale.UnwrapLines()
		}
		return locale.WrapLines()
	}
	toggleWrap := func() {
		h.code.Wrap = !h.code.Wrap
		h.code.syncHistory()
	}

	trigger := mygo.ButtonBase().Key("select language").Description(nameFn)
	h.code.ReadOnly.Lock(trigger)
	if overflow {
		trigger.Role(mygo.RoleMenuButton).Label(locale.MoreCodeActions()).Style(s.Width(iconWidth))
		h.actionFace(trigger).Children(func() {
			sizeFn := func() float32 { return min(h.geo().ToolIcon, iconWidth) }
			icon.Glyph("more", 16, s.Transparent).Style(
				s.Width(sizeFn), s.Height(sizeFn),
				s.TextColor(func() s.Color { return theme.Color(h.colors().Icon) }),
			)
		})
		var suppressMenu bool
		trigger.PopoverMenuButton(func(m *mygo.Menu) {
			if suppressMenu {
				suppressMenu = false
				return
			}
			m.Item(locale.CodeLanguage()).OnClick(func() {
				trigger.Focus(mygo.FocusOptions{PreventScroll: true})
				open.Set(true)
			})
			label := locale.WrapLines()
			if h.code.Wrap {
				label = locale.UnwrapLines()
			}
			m.Item(label).OnClick(toggleWrap)
		}, mygo.PopoverMenuButtonOptions{Open: menuOpen})
		// Registered after PopoverMenuButton so it runs before the menu's pointer handler.
		trigger.OnPointer(func(e mygo.PointerEvent) {
			if e.Button == 0 && e.Kind == mygo.PointerPress && open.Peek() {
				suppressMenu = true
				open.Set(false)
			}
		})
	} else {
		trigger.Label(locale.CodeLanguage()).Style(s.MinWidth(14), s.Shrink(1))
		h.actionFace(h.onPress(trigger, func() { open.Set(!open.Peek()) })).Children(func() {
			if iconWidth == 0 {
				mygo.Text(nameFn).Style(
					s.MinWidth(0), s.MaxWidth(180), s.Padding(0, 4, 0, 4),
					s.SingleLine(true), s.FontSize(14),
					s.TextColor(func() s.Color { return theme.Color(h.colors().Language) }),
				)
			}
			icon.Glyph("caret-down", 14, s.Transparent).Style(
				s.Shrink(0),
				s.TextColor(func() s.Color { return theme.Color(h.colors().Icon) }),
			)
		})
		h.divider(trigger, func() float32 { return -8 }, iconWidth > 0)
		wrap := h.action("wrap", wrapLabelFn, "wrap-text", iconWidth, toggleWrap)
		h.code.ReadOnly.Lock(wrap)
		h.divider(wrap, func() float32 { return h.geo().WrapDivider }, iconWidth > 0)
	}
	codeLanguagePicker(h.box, trigger, open, &h.code.Language, func() {
		h.code.syncHistory()
	})
}

func (h codeHeader) actionFace(button mygo.Element) mygo.Element {
	return button.Style(
		s.Height(22), s.Radius(4), s.Cursor(s.CursorPointer),
		s.Dynamic(func() s.Attr {
			c := h.colors()
			return s.Of(
				s.Hover(s.Background(theme.Color(c.Hover))),
				s.FocusVisible(s.Background(theme.Color(c.Hover))),
				s.Pressed(s.Background(theme.Color(c.Pressed))),
			)
		}),
	)
}

func (h codeHeader) action(key string, label func() string, glyph icon.Name, iconWidth float32, activate func()) mygo.Element {
	button := mygo.ButtonBase().Key(key).Label(label).Style(s.Height(22)).KeepFocus()
	face := h.actionFace(h.onPress(button, activate))
	if iconWidth > 0 {
		face.Style(s.Width(iconWidth))
	} else {
		face.Style(s.Padding(0, 4, 0, 2), s.Gap(4))
	}
	face.Children(func() {
		sizeFn := func() float32 {
			sz := h.geo().ToolIcon
			if iconWidth > 0 {
				return min(sz, iconWidth)
			}
			return sz
		}
		icon.Glyph(glyph, 16, s.Transparent).Style(
			s.Width(sizeFn), s.Height(sizeFn),
			s.TextColor(func() s.Color { return theme.Color(h.colors().Icon) }),
		)
		if iconWidth == 0 {
			mygo.Text(label).Style(
				s.SingleLine(true), s.FontSize(14), s.FixedLineHeight(22),
				s.TextColor(func() s.Color { return theme.Color(h.colors().ToolText) }),
			)
		}
	})
	return button
}

func (h codeHeader) divider(item mygo.Element, inset func() float32, compact bool) {
	if compact {
		return
	}
	item.Children(func() {
		mygo.Box().Style(
			s.Position(s.Absolute), s.Right(inset), s.Top(3),
			s.Width(1), s.Height(16),
			s.Background(func() s.Color { return theme.Color(h.colors().Divider) }),
		).IgnoreInput(true).AccessHidden(true)
	})
}
