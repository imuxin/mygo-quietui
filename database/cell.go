package database

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	mygostyle "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

func (g *gridView) chipSlot(f *Field, name string) int {
	slot := 9
	if i := f.optionIndex(name); i >= 0 {
		slot = (f.Options[i].Color%20 + 20) % 20
	}
	return slot
}

func (g *gridView) chipColors(f *Field, name string) (mygostyle.Color, mygostyle.Color) {
	slot := g.chipSlot(f, name)
	if slot < 10 {
		pair := g.theme().Colors.Chips[slot]
		return theme.Color(pair.Fill), theme.Color(pair.Ink)
	}
	// The second row of Quiet's stored option palette predates design-system chips.
	deep := [10][2]string{{"#bacefd", "#0c296e"}, {"#b7edb1", "#124b0c"}, {"#f8e6ab", "#5c3a00"}, {"#fed4a4", "#6f3604"}, {"#fbbfbc", "#7a1512"}, {"#f9aed9", "#6c0d47"}, {"#cdb2fa", "#3a1b85"}, {"#a9efe6", "#06443c"}, {"#b1e8fc", "#0a4563"}, {"#dee0e3", "#1f2329"}}
	return mygostyle.Hex(deep[slot-10][0]), mygostyle.Hex(deep[slot-10][1])
}

func (g *gridView) chip(f *Field, name string) {
	slot := g.chipSlot(f, name)
	if f.Kind == Person {
		pill := mygo.Row().Style(
			mygostyle.Height(22), mygostyle.Gap(4), mygostyle.Align(mygostyle.Center),
			mygostyle.Padding(0, 8, 0, 2), mygostyle.Radius(11),
			mygostyle.Background(func() mygostyle.Color { return theme.Color(g.theme().Colors.Secondary) }),
		)
		pill.Children(func() {
			r, _ := utf8.DecodeRuneInString(name)
			mygo.Row().Style(
				mygostyle.Width(18), mygostyle.Height(18),
				mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Radius(9),
				mygostyle.Background(func() mygostyle.Color {
					bg, _ := g.chipColors(f, name)
					return bg
				}),
			).Children(func() {
				mygo.Text(string(r)).Style(
					mygostyle.FontSize(10),
					mygostyle.TextColor(func() mygostyle.Color {
						_, ink := g.chipColors(f, name)
						return ink
					}),
				)
			})
			mygo.Text(name).Style(
				mygostyle.SingleLine(true),
				mygostyle.Dynamic(func() mygostyle.Attr {
					th := g.theme()
					return mygostyle.Of(mygostyle.FontSize(th.Geo.Caption), mygostyle.TextColor(theme.Color(th.Colors.Foreground)))
				}),
			)
		})
		return
	}
	if slot < 10 {
		ui.Badge(name, ui.BadgeProps{Variant: ui.BadgeChip, Chip: slot}).Style(mygostyle.AlignSelf(mygostyle.Center))
		return
	}
	bg, ink := g.chipColors(f, name)
	ui.Badge(name).Style(mygostyle.AlignSelf(mygostyle.Center), mygostyle.Background(bg), mygostyle.TextColor(ink))
}

func (g *gridView) checkMark(on bool) {
	box := mygo.Box().Style(
		mygostyle.Width(16), mygostyle.Height(16),
		mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
		mygostyle.Radius(4), mygostyle.BorderWidth(1),
		mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			if on {
				return mygostyle.Of(
					mygostyle.BorderColor(theme.Color(th.Colors.Input)),
					mygostyle.Background(theme.Color(th.Colors.Primary)),
				)
			}
			return mygostyle.BorderColor(theme.Color(th.Colors.Input))
		}),
	)
	if on {
		box.Children(func() {
			icon.Glyph("check", 13, mygostyle.Transparent).Style(
				mygostyle.TextColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.PrimaryForeground) }),
			)
		})
	}
}

func (g *gridView) valueView(r *Record, f *Field, interactive bool) {
	v := g.t.value(r, f, nil)
	text := f.display(v)
	title := g.t.title(r)
	recordID := r.ID
	fieldKey := f.key()
	switch f.Kind {
	case Checkbox:
		on := checked(v)
		if interactive {
			sig := mygo.NewSignal(on)
			mygo.Box().Style(mygostyle.Grow(1), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
				ui.Checkbox(sig, "", ui.ControlProps{AriaLabel: f.label() + " · " + title}).
					Style(mygostyle.AlignSelf(mygostyle.Center)).
					OnChange(func() {
						_ = g.t.SetCell(recordID, fieldKey, sig.Peek())
					})
			})
		} else {
			g.checkMark(on)
		}
		return
	case SingleSelect, MultiSelect, Person:
		for _, name := range names(v) {
			g.chip(f, name)
		}
		return
	case Link:
		for _, id := range names(v) {
			label := id
			if target := f.Relation.record(id); target != nil {
				label = f.Relation.title(target)
			}
			ui.Badge(label).Style(mygostyle.AlignSelf(mygostyle.Center))
		}
		return
	case Attachment:
		for _, a := range files(v) {
			mygo.Row().Style(
				mygostyle.Height(22), mygostyle.MaxWidth(160), mygostyle.Padding(0, 6, 0, 6),
				mygostyle.Gap(4), mygostyle.Radius(4), mygostyle.Align(mygostyle.Center),
				mygostyle.BorderWidth(1),
				mygostyle.BorderColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.Border) }),
			).Children(func() {
				icon.Glyph("paperclip", 12, mygostyle.Transparent).Style(
					mygostyle.TextColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.MutedForeground) }),
				)
				mygo.Text(a.title()).Style(
					mygostyle.SingleLine(true),
					mygostyle.Dynamic(func() mygostyle.Attr {
						th := g.theme()
						return mygostyle.Of(mygostyle.FontSize(th.Geo.Caption), mygostyle.TextColor(theme.Color(th.Colors.Foreground)))
					}),
				)
			})
		}
		return
	case Rating:
		n, _ := number(v)
		for i := 1; i <= f.stars(); i++ {
			star := i
			filled := float64(star) <= n
			starColor := func() mygostyle.Color {
				if filled {
					return mygostyle.Hex("#ed9d34")
				}
				return theme.Color(g.theme().Colors.Border)
			}
			if interactive {
				var b mygo.Element
				b = mygo.ButtonBase().Style(
					mygostyle.Width(15), mygostyle.Height(22),
					mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
					mygostyle.Dynamic(func() mygostyle.Attr {
						if b.FocusVisible() {
							return theme.FocusRingAttr(g.theme(), false)
						}
						return mygostyle.Attr{}
					}),
				).Label(fmt.Sprintf("%s · %s · %d 星", title, f.label(), star)).FocusRing(false)
				b.Children(func() {
					icon.Glyph("star", 15, mygostyle.Transparent).Style(mygostyle.TextColor(starColor))
				})
				b.OnClick(func() {
					val := any(star)
					if n == float64(star) {
						val = nil
					}
					_ = g.t.SetCell(recordID, fieldKey, val)
				})
			} else {
				icon.Glyph("star", 15, mygostyle.Transparent).Style(mygostyle.TextColor(starColor))
			}
		}
		return
	case Progress:
		if v == nil {
			return
		}
		n, _ := number(v)
		mygo.Row().Style(
			mygostyle.Grow(1), mygostyle.Height(6), mygostyle.Radius(3),
			mygostyle.Background(func() mygostyle.Color { return theme.Color(g.theme().Colors.Muted) }),
		).Role(mygo.RoleProgress).Range(0, 1, n).Label(f.label()).Children(func() {
			mygo.Box().Style(
				mygostyle.Width(mygostyle.Percent(float32(min(max(n, 0), 1))*100)),
				mygostyle.Height(6), mygostyle.Radius(3),
				mygostyle.Background(func() mygostyle.Color { return theme.Color(g.theme().Colors.Primary) }),
			)
		})
	case URL, Email, Phone:
	case Note:
		if text != "" {
			icon.Glyph("doc", 14, mygostyle.Transparent).Style(
				mygostyle.TextColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.MutedForeground) }),
			)
		} else if !interactive {
			text = "空笔记"
		}
	default:
		if f.numeric() || f.Kind == Formula {
			mygo.Box().Style(mygostyle.Grow(1))
		}
	}

	isLink := (f.Kind == URL || f.Kind == Email || f.Kind == Phone) && text != ""
	isEmptyNote := f.Kind == Note && !interactive && f.display(v) == ""
	label := mygo.Text(text).Style(
		mygostyle.MinWidth(0), mygostyle.Shrink(1),
		mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			ink := theme.Color(th.Colors.Foreground)
			if isLink {
				ink = theme.Color(th.Colors.Link)
			} else if isEmptyNote {
				ink = theme.Color(th.Colors.MutedForeground)
			}
			g.t.viewVersion()
			rh := g.view().RowHeight
			attrs := []mygostyle.Attr{mygostyle.TextColor(ink), mygostyle.FontSize(th.Geo.Body)}
			if rh <= 44 {
				attrs = append(attrs, mygostyle.SingleLine(true))
			} else {
				attrs = append(attrs, mygostyle.MaxLines(max(1, int(rh)/20)))
			}
			return mygostyle.Of(attrs...)
		}),
	)
	_ = label
}

func href(f *Field, text string) string {
	s := strings.TrimSpace(text)
	if s == "" {
		return ""
	}
	switch f.Kind {
	case Email:
		return "mailto:" + s
	case Phone:
		return "tel:" + s
	case URL:
		if u, err := url.Parse(s); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
			return s
		}
	}
	return ""
}
