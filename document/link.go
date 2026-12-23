package document

import (
	"cmp"
	"runtime"
	"strings"
	"sync"
	"time"
	"weak"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// editor/link.rs uses the same dwell for arrival and departure. Crossing the
// seven-point gap into the card cancels departure, including over its submenu.
const linkDwell = time.Second

type linkCard struct {
	open        *mygo.Signal[bool]
	more        *mygo.Signal[bool]
	editing     *mygo.Signal[bool]
	suppressed  *mygo.Signal[bool]
	cardHovered *mygo.Signal[bool]
	moreHovered *mygo.Signal[bool]
	menuHovered *mygo.Signal[bool]
	cardFocused *mygo.Signal[bool]
	moreFocused *mygo.Signal[bool]
	menuFocused *mygo.Signal[bool]
	alpha       *mygo.Animated
	textSig     *mygo.Signal[string]
	urlSig      *mygo.Signal[string]
	cancelOpen  func()
	cancelLeave func()
	cancelMore  func()
}

type linkCards struct {
	pointer *mygo.Signal[*linkCard]
	showing *linkCard
}

var (
	linkHostsMu sync.Mutex
	linkHosts   = make(map[weak.Pointer[mygo.Context]]*linkCards)
)

func windowLinkCards() *linkCards {
	c := mygo.Current()
	if c == nil {
		return &linkCards{pointer: mygo.NewSignal[*linkCard](nil)}
	}
	key := weak.Make(c)
	linkHostsMu.Lock()
	defer linkHostsMu.Unlock()
	if h, ok := linkHosts[key]; ok {
		return h
	}
	h := &linkCards{pointer: mygo.NewSignal[*linkCard](nil)}
	linkHosts[key] = h
	runtime.AddCleanup(c, func(k weak.Pointer[mygo.Context]) {
		linkHostsMu.Lock()
		delete(linkHosts, k)
		linkHostsMu.Unlock()
	}, key)
	return h
}

func (h *linkCards) show(card *linkCard) {
	if h.showing != nil && h.showing != card {
		prev := h.showing
		prev.cancelTimers()
		prev.open.Set(false)
		prev.more.Set(false)
		prev.alpha.Jump(0)
	}
	h.showing = card
	card.cancelTimers()
	card.alpha.Jump(0)
	card.open.Set(true)
	card.alpha.Set(1)
}

func (s *linkCard) cancelTimers() {
	if s.cancelOpen != nil {
		s.cancelOpen()
		s.cancelOpen = nil
	}
	if s.cancelLeave != nil {
		s.cancelLeave()
		s.cancelLeave = nil
	}
	if s.cancelMore != nil {
		s.cancelMore()
		s.cancelMore = nil
	}
}

func newLinkCard() *linkCard {
	return &linkCard{
		open:        mygo.NewSignal(false),
		more:        mygo.NewSignal(false),
		editing:     mygo.NewSignal(false),
		suppressed:  mygo.NewSignal(false),
		cardHovered: mygo.NewSignal(false),
		moreHovered: mygo.NewSignal(false),
		menuHovered: mygo.NewSignal(false),
		cardFocused: mygo.NewSignal(false),
		moreFocused: mygo.NewSignal(false),
		menuFocused: mygo.NewSignal(false),
		alpha:       mygo.NewAnimated(0, mygo.Animation{Duration: 150 * time.Millisecond, Ease: mygo.Linear}),
		textSig:     mygo.NewSignal(""),
		urlSig:      mygo.NewSignal(""),
	}
}

func (v *inlineView) link(runs RichText, start int, cardsEnabled func() bool) {
	rev := v.state.rev
	anchor := mygo.Box().Key(struct{ link int }{start}).
		Focusable().Role(mygo.RoleLink).
		Style(style.Cursor(style.CursorPointer)).
		Label(func() string {
			rev.Get()
			return runs.String()
		}).
		Description(func() string {
			rev.Get()
			return runs[0].Marks.Link
		})
	anchor.Children(func() {
		innerAttrs := []style.Attr{
			style.FontSize(v.size),
			style.TextColor(v.inkColor),
		}
		if v.height > 0 {
			innerAttrs = append(innerAttrs, style.FixedLineHeight(v.height))
		}
		mygo.RichText(func() {
			for j := range runs {
				idx := j
				mygo.Text(func() string {
					rev.Get()
					return runs[idx].Text
				}).Style(markedRunAttr(v.renderer, &runs[idx], v.size, rev))
			}
		}).Style(innerAttrs...).IgnoreInput(true).AccessHidden(true)
	})

	openURL := func() {
		if url := runs[0].Marks.Link; url != "" {
			if v.reader == nil || !v.reader.follow(url) {
				mygo.Current().OpenURL(url)
			}
		}
	}
	anchor.OnClick(openURL)
	anchor.OnShortcut(0, mygo.KeyEnter, openURL)

	host := v.linkHost
	if host == nil {
		host = windowLinkCards()
	}
	card := newLinkCard()

	mygo.OnCleanup(func() {
		card.cancelTimers()
		if host.showing == card {
			host.showing = nil
		}
		if host.pointer.Peek() == card {
			host.pointer.Set(nil)
		}
	})

	anchor.OnHover(func(in bool) {
		if in {
			host.pointer.Set(card)
		} else if host.pointer.Peek() == card {
			host.pointer.Set(nil)
		}
	})

	anchor.OnShortcut(mygo.Cmd, mygo.KeyK, func() {
		if cardsEnabled() {
			card.edit(runs)
		}
	})

	anchor.OnShortcut(0, mygo.KeyDown, func() {
		if cardsEnabled() && !card.editing.Peek() {
			card.suppressed.Set(false)
			host.show(card)
		}
	})

	anchor.Expanded(card.open)

	// Dismissing the card externally (Escape / outside press) suppresses re-opening
	// until the pointer leaves the anchor.
	mygo.Watch(card.open.Get, func(open, prev bool) {
		if !open && prev {
			card.cancelTimers()
			card.more.Set(false)
			card.cardHovered.Set(false)
			card.moreHovered.Set(false)
			card.menuHovered.Set(false)
			card.cardFocused.Set(false)
			card.moreFocused.Set(false)
			card.menuFocused.Set(false)
			card.alpha.Jump(0)
			if host.showing == card {
				host.showing = nil
			}
			if !card.editing.Peek() {
				card.suppressed.Set(true)
			}
		}
	})

	// Dwell arrival and departure state machine.
	type dwellState struct {
		enabled    bool
		editing    bool
		open       bool
		hot        bool
		suppressed bool
		retained   bool
		anyPointer bool
	}
	ctx := mygo.Current()
	mygo.Watch(func() dwellState {
		ptr := host.pointer.Get()
		hot := ptr == card || (ptr == nil && anchor.FocusVisible())
		open := card.open.Get()
		inCard := open && (card.cardHovered.Get() || card.cardFocused.Get())
		inMenu := open && card.more.Get() && (card.menuHovered.Get() || card.menuFocused.Get())
		return dwellState{
			enabled:    cardsEnabled(),
			editing:    card.editing.Get(),
			open:       open,
			hot:        hot,
			suppressed: card.suppressed.Get(),
			retained:   inCard || inMenu,
			anyPointer: ptr != nil,
		}
	}, func(st, _ dwellState) {
		if !st.enabled || st.editing {
			card.cancelTimers()
			if st.open {
				card.open.Set(false)
			}
			return
		}
		if !st.hot && st.suppressed {
			card.suppressed.Set(false)
		}
		if !st.open {
			if card.cancelLeave != nil {
				card.cancelLeave()
				card.cancelLeave = nil
			}
			if st.hot && !st.suppressed {
				if card.cancelOpen == nil {
					card.cancelOpen = ctx.After(linkDwell, func() {
						card.cancelOpen = nil
						if !card.editing.Peek() && !card.suppressed.Peek() {
							host.show(card)
						}
					})
				}
			} else if card.cancelOpen != nil {
				card.cancelOpen()
				card.cancelOpen = nil
			}
			return
		}
		// Card is open: cancel any arrival timer.
		if card.cancelOpen != nil {
			card.cancelOpen()
			card.cancelOpen = nil
		}
		// A move to another link keeps the current card until the next
		// target's full dwell expires, even over several successive links.
		if st.hot || st.retained || st.anyPointer {
			if card.cancelLeave != nil {
				card.cancelLeave()
				card.cancelLeave = nil
			}
		} else if card.cancelLeave == nil {
			card.cancelLeave = ctx.After(linkDwell, func() {
				card.cancelLeave = nil
				card.more.Set(false)
				card.open.Set(false)
			})
		}
	})

	// Submenu 200ms leave timer.
	mygo.Watch(func() bool {
		if !card.more.Get() {
			return false
		}
		inMenu := card.menuHovered.Get() || card.menuFocused.Get()
		return !card.moreHovered.Get() && !card.moreFocused.Get() && !inMenu
	}, func(shouldLeave, _ bool) {
		if shouldLeave {
			if card.cancelMore == nil {
				card.cancelMore = ctx.After(200*time.Millisecond, func() {
					card.cancelMore = nil
					card.more.Set(false)
				})
			}
		} else if card.cancelMore != nil {
			card.cancelMore()
			card.cancelMore = nil
		}
	})

	card.mountCard(v.renderer, anchor, runs, rev)
	card.mountForm(v.renderer, anchor, runs, rev)
}

func (s *linkCard) mountCard(r renderer, anchor mygo.Element, runs RichText, rev *mygo.Signal[uint64]) {
	winSize := mygo.Current().Size()
	mygo.PopoverBase(anchor, s.open, func(card mygo.Element) {
		card.OnHover(s.cardHovered.Set)
		mygo.Watch(card.FocusWithin, func(in, _ bool) { s.cardFocused.Set(in) })
		mygo.OnCleanup(func() {
			s.cardHovered.Set(false)
			s.cardFocused.Set(false)
			s.moreHovered.Set(false)
			s.moreFocused.Set(false)
		})
		card.Style(
			style.Direction(style.Horizontal),
			style.Width(func() float32 { return min(313, max(0, winSize.Get().Width-16)) }),
			style.Height(40),
			style.PaddingX(8),
			style.Gap(8),
			style.Align(style.Center),
			mygo.LiveOpacity(s.alpha),
			style.Dynamic(func() style.Attr { return theme.ShadowAttr(r.theme().Shadows.Popover) }),
		).Role(mygo.RoleDialog).Label(locale.LinkPreview())
		theme.SurfaceFunc(card,
			func() style.Color { return theme.Color(r.theme().Colors.Popover) },
			func() float32 { return r.theme().Geo.ControlRadius },
		)
		anchor.Controls(card)
		mygo.Text(func() string {
			rev.Get()
			return runs[0].Marks.Link
		}).Style(
			style.MinWidth(0), style.MaxWidth(184), style.Grow(1),
			style.Padding(0, 6, 0, 6), style.SingleLine(true), style.FontSize(13),
			style.TextColor(func() style.Color { return theme.Color(r.theme().Colors.MutedForeground) }),
		)
		button := ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS}
		ui.IconButton("pen-line", locale.EditLink(), button).OnClick(func() {
			s.edit(runs)
		})
		ui.IconButton("unlink", locale.RemoveLink(), button).OnClick(func() {
			if r.editTable != nil {
				r.editTable.checkpoint()
				defer r.editTable.notifyChange()
			}
			for i := range runs {
				runs[i].Marks.Link = ""
			}
			rev.Set(rev.Peek() + 1)
			s.open.Set(false)
		})
		mygo.Box().Style(
			style.Width(1), style.Height(18),
			style.Background(func() style.Color { return theme.Color(r.theme().Colors.Border) }),
		).AccessHidden(true)
		more := ui.IconButton("grid", locale.MoreLinkActions(), ui.ButtonProps{
			Variant:  ui.ButtonGhost,
			Size:     ui.SizeXS,
			HasPopup: mygo.PopupMenu,
		}).Expanded(s.more)
		mygo.Watch(more.FocusVisible, func(in, _ bool) { s.moreFocused.Set(in) })
		more.OnHover(func(in bool) {
			s.moreHovered.Set(in)
			if in {
				s.more.Set(true)
			}
		}).OnClick(func() {
			s.more.Set(true)
		}).OnShortcut(0, mygo.KeyDown, func() {
			s.more.Set(true)
		})
		mygo.PopoverBase(more, s.more, func(menu mygo.Element) {
			menu.OnHover(s.menuHovered.Set)
			mygo.Watch(menu.FocusWithin, func(in, _ bool) { s.menuFocused.Set(in) })
			mygo.OnCleanup(func() {
				s.menuHovered.Set(false)
				s.menuFocused.Set(false)
			})
			menu.Style(
				style.Direction(style.Vertical),
				style.Width(func() float32 { return min(r.theme().Geo.ResolvedMenu().Width, max(0, winSize.Get().Width-16)) }),
				style.Padding(func() style.Edges { return style.Pad(r.theme().Geo.ResolvedMenu().Padding) }),
				style.Dynamic(func() style.Attr { return theme.ShadowAttr(r.theme().Shadows.Popover) }),
			).Role(mygo.RoleMenu)
			theme.SurfaceFunc(menu,
				func() style.Color { return theme.Color(r.theme().Colors.Popover) },
				func() float32 { return r.theme().Geo.ControlRadius },
			)
			ui.PopoverContent(func() {
				ui.Button(locale.CopyOriginalURL(), ui.ButtonProps{
					Variant: ui.ButtonGhost, Size: ui.SizeSM, Icon: "globe",
				}).Style(style.Width(style.Fill)).Role(mygo.RoleMenuItem).OnClick(func() {
					mygo.Current().WriteClipboard(runs[0].Marks.Link)
					s.more.Set(false)
				})
			})
		}, mygo.Placement{Side: mygo.SideBottom, Offset: 2, EdgeMargin: 8})
	}, mygo.Placement{Side: mygo.SideTop, Offset: 7, EdgeMargin: 8})
}

func (s *linkCard) edit(runs RichText) {
	s.cancelTimers()
	s.open.Set(false)
	s.more.Set(false)
	s.suppressed.Set(true)
	s.textSig.Set(runs.String())
	s.urlSig.Set(runs[0].Marks.Link)
	s.editing.Set(true)
}

func (s *linkCard) mountForm(r renderer, anchor mygo.Element, runs RichText, rev *mygo.Signal[uint64]) {
	winSize := mygo.Current().Size()
	mygo.PopoverBase(anchor, s.editing, func(form mygo.Element) {
		form.Style(
			style.Direction(style.Vertical),
			style.Width(func() float32 {
				return min(cmp.Or(r.theme().Geo.Popover.FormWidth, 360), max(0, winSize.Get().Width-16))
			}),
			style.Padding(func() style.Edges { return style.Pad(cmp.Or(r.theme().Geo.Popover.Padding, 12)) }),
			style.Dynamic(func() style.Attr { return theme.ShadowAttr(r.theme().Shadows.Popover) }),
		).Role(mygo.RoleDialog).Label(locale.EditLink())
		theme.SurfaceFunc(form,
			func() style.Color { return theme.Color(r.theme().Colors.Popover) },
			func() float32 { return r.theme().Geo.ControlRadius },
		)
		commit := func() {
			url := strings.TrimSpace(s.urlSig.Peek())
			if url == "" {
				return
			}
			if r.editTable != nil {
				r.editTable.checkpoint()
				defer r.editTable.notifyChange()
			}
			text := s.textSig.Peek()
			if text == "" {
				text = url
			}
			if text != runs.String() {
				runs[0].Text = text
				for i := 1; i < len(runs); i++ {
					runs[i].Text = ""
				}
			}
			for i := range runs {
				runs[i].Marks.Link = url
			}
			rev.Set(rev.Peek() + 1)
			s.editing.Set(false)
			anchor.Focus(mygo.FocusOptions{PreventScroll: true})
		}
		ui.PopoverContent(func() {
			label := ui.Field(s.textSig, ui.FieldProps{Size: ui.FieldSM, Placeholder: locale.TextBlock(), AriaLabel: locale.LinkText()})
			label.OnSubmit(commit)
			field := ui.Field(s.urlSig, ui.FieldProps{Size: ui.FieldSM, Placeholder: locale.LinkType(), AriaLabel: locale.LinkAddress()}).Keyboard(mygo.KeyboardURL)
			field.OnSubmit(commit)
			field.AutoFocus()
			ui.Button(locale.ConfirmAction(), ui.ButtonProps{
				Size:         ui.SizeSM,
				DisabledWhen: func() bool { return strings.TrimSpace(s.urlSig.Get()) == "" },
			}).OnClick(commit)
		}).Style(style.Gap(func() float32 { return cmp.Or(r.theme().Geo.Popover.Gap, 8) }))
		form.OnShortcut(0, mygo.KeyEnter, commit)
	}, mygo.Placement{EdgeMargin: 8})
}
