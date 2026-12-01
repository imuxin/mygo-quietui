package document

import (
	"strings"
	"time"
	"unicode/utf8"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

// editor/link.rs uses the same dwell for arrival and departure. Crossing the
// seven-point gap into the card cancels departure, including over its submenu.
const linkDwell = time.Second

type linkCard struct {
	open, more, editing, suppressed bool
	moreHover, focusURL             bool
	deadline, moreDeadline          time.Time
	text, url                       string
}

type linkCards struct{ pointer, showing *linkCard }

func (h *linkCards) show(card *linkCard) {
	if h.showing != nil && h.showing != card {
		h.showing.open, h.showing.more = false, false
	}
	h.showing, card.open = card, true
}

func (v *inlineView) link(runs RichText, cards bool) {
	start := v.at
	url := runs[0].Marks.Link
	spans := make([]mygo.Span, len(runs))
	for i, run := range runs {
		spans[i] = markedSpan(v.renderer, run, v.size)
		v.at += utf8.RuneCountInString(run.Text)
	}
	anchor := mygo.RichText(v.c, spans...).Key(struct{ link int }{start}).Focusable().Role(mygo.RoleLink).Cursor(mygo.CursorPointer).Description(url)
	if anchor.Clicked() || anchor.Shortcut(0, mygo.KeyEnter) {
		v.c.OpenURL(url)
	}
	if !cards {
		return
	}
	s := mygo.Local(anchor, "link card", func() linkCard { return linkCard{} })
	host := mygo.Local(v.c.Root(), linkCards{}, func() linkCards { return linkCards{} })
	anchor.OnUnmount(func() {
		if host.showing == s {
			host.showing = nil
		}
		if host.pointer == s {
			host.pointer = nil
		}
	})
	if anchor.Hovered() {
		host.pointer = s
	} else if host.pointer == s {
		host.pointer = nil
	}
	if anchor.Shortcut(mygo.Cmd, mygo.KeyK) {
		s.edit(runs)
	}
	if s.editing {
		s.form(v.renderer, anchor, runs)
		return
	}
	hot := host.pointer == s || host.pointer == nil && anchor.FocusVisible()
	if !hot {
		s.suppressed = false
	}
	if anchor.Shortcut(0, mygo.KeyDown) {
		host.show(s)
		s.suppressed = false
	}
	if !s.open {
		anchor.Jump("link appearance", 0)
		if hot && !s.suppressed && linkDelay(v.c, &s.deadline, linkDwell) {
			host.show(s)
			v.c.Invalidate()
		} else if !hot || s.suppressed {
			s.deadline = time.Time{}
		}
	}
	if !s.open {
		return
	}
	panel, retained := s.card(v.renderer, anchor, runs)
	switch {
	case !s.open:
		s.more, s.suppressed = false, true
		s.deadline = time.Time{}
	case hot || retained || host.pointer != nil:
		// A move to another link keeps the current card until the next
		// target's full dwell expires, even over several successive links.
		s.deadline = time.Time{}
	case linkDelay(v.c, &s.deadline, linkDwell):
		s.open, s.more = false, false
		panel.Hidden(true)
		v.c.Invalidate()
	}
}

func linkDelay(c *mygo.Context, deadline *time.Time, delay time.Duration) bool {
	now := c.Now()
	if deadline.IsZero() {
		*deadline = now.Add(delay)
	}
	if left := deadline.Sub(now); left > 0 {
		c.After(left)
		return false
	}
	*deadline = time.Time{}
	return true
}

func (s *linkCard) card(r renderer, anchor mygo.Element, runs RichText) (mygo.Element, bool) {
	c := r.c
	var retained bool
	alpha := anchor.AnimateTo("link appearance", 1, mygo.Animation{Duration: 150 * time.Millisecond, Ease: mygo.Linear})
	panel := mygo.PopoverBase(c, anchor, &s.open, func(card mygo.Element) {
		vw, _ := c.Size()
		card.Row().Width(min(313, max(0, vw-16))).Height(40).PaddingX(8).Gap(8).AlignItems(mygo.Center).
			AttachTo(anchor, mygo.AnchorTop, mygo.AnchorBottom).AttachEdgeMargin(8).Margin(0, 0, 7, 0).
			Role(mygo.RoleDialog).Label("链接预览").Opacity(alpha)
		theme.Surface(card, theme.Color(r.t.Colors.Popover), r.t.Geo.ControlRadius)
		theme.ApplyShadow(card, r.t.Shadows.Popover)
		url := runs[0].Marks.Link
		mygo.Text(c, url).MinWidth(0).MaxWidth(184).Grow(1).PaddingX(6).SingleLine().FontSize(13).TextColor(theme.Color(r.t.Colors.MutedForeground))
		button := ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS}
		if ui.IconButton(c, "pen-line", "编辑链接", button).Clicked() {
			s.edit(runs)
		}
		if ui.IconButton(c, "unlink", "移除链接", button).Clicked() {
			for i := range runs {
				runs[i].Marks.Link = ""
			}
			s.open = false
		}
		mygo.Box(c).Size(1, 18).Background(theme.Color(r.t.Colors.Border)).AccessHidden(true)
		more := ui.IconButton(c, "grid", "更多链接操作", button).HasPopup(mygo.PopupMenu)
		hover := more.Hovered()
		if hover && !s.moreHover || more.Clicked() || more.Shortcut(0, mygo.KeyDown) {
			s.more = true
		}
		s.moreHover = hover
		menu := mygo.PopoverBase(c, more, &s.more, func(menu mygo.Element) {
			menu.Column().Width(min(200, max(0, vw-16))).Padding(4).AttachEdgeMargin(8).Margin(2, 0, 0, 0).Role(mygo.RoleMenu)
			theme.Surface(menu, theme.Color(r.t.Colors.Popover), r.t.Geo.ControlRadius)
			theme.ApplyShadow(menu, r.t.Shadows.Popover)
			if ui.Button(c, "复制原始网页链接", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM, Icon: "globe"}).FillWidth().Role(mygo.RoleMenuItem).Clicked() {
				c.WriteClipboard(url)
				s.more = false
			}
		})
		inMenu := menu.Valid() && (menu.Hovered() || menu.FocusWithin())
		if !s.more || hover || more.FocusVisible() || inMenu {
			s.moreDeadline = time.Time{}
		} else if linkDelay(c, &s.moreDeadline, 200*time.Millisecond) {
			s.more = false
			menu.Hidden(true)
			c.Invalidate()
		}
		more.Expanded(s.more)
		retained = card.Hovered() || card.FocusWithin() || inMenu
	})
	anchor.Expanded(s.open)
	if panel.Valid() {
		anchor.Controls(panel)
	}
	return panel, retained
}

func (s *linkCard) edit(runs RichText) {
	*s = linkCard{editing: true, focusURL: true, suppressed: true, text: runs.String(), url: runs[0].Marks.Link}
}

func (s *linkCard) form(r renderer, anchor mygo.Element, runs RichText) {
	mygo.PopoverBase(r.c, anchor, &s.editing, func(form mygo.Element) {
		width, _ := r.c.Size()
		form.Column().Width(min(360, max(0, width-16))).Padding(12).Gap(8).AttachEdgeMargin(8).Role(mygo.RoleDialog).Label("编辑链接")
		theme.Surface(form, theme.Color(r.t.Colors.Popover), r.t.Geo.ControlRadius)
		theme.ApplyShadow(form, r.t.Shadows.Popover)
		label := ui.Field(r.c, &s.text, ui.FieldProps{Size: ui.FieldSM, Placeholder: "文本", AriaLabel: "链接文本"})
		field := ui.Field(r.c, &s.url, ui.FieldProps{Size: ui.FieldSM, Placeholder: "链接", AriaLabel: "链接地址"}).Keyboard(mygo.KeyboardURL)
		if s.focusURL {
			field.Focus()
			s.focusURL = false
		}
		url := strings.TrimSpace(s.url)
		save := ui.Button(r.c, "确认", ui.ButtonProps{Size: ui.SizeSM, Disabled: url == ""})
		if url == "" || !(save.Clicked() || field.Submitted() || label.Submitted() || form.Shortcut(0, mygo.KeyEnter)) {
			return
		}
		text := s.text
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
		s.editing = false
		anchor.Focus(mygo.FocusOptions{PreventScroll: true})
	})
}
