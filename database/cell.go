package database

import (
	"net/url"
	"strings"
	"unicode/utf8"

	mygostyle "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

func (g *gridView) chipSlot(f *Field, name string) int {
	slot := 9
	if i := f.optionIndex(name); i >= 0 {
		slot = (f.Options[i].Color%20 + 20) % 20
	}
	return slot
}

func (g *gridView) chipColors(f *Field, name string) (mygostyle.Color, mygostyle.Color) {
	return g.optionColors(g.chipSlot(f, name))
}
func (g *gridView) optionColors(slot int) (mygostyle.Color, mygostyle.Color) {
	slot = (slot%20 + 20) % 20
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
			mygostyle.Padding(0, 8, 0, 2), mygostyle.Radius(11), mygostyle.Overflow(mygostyle.Clip),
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
	g.checkMarkFunc(func() bool { return on })
}

func (g *gridView) checkMarkFunc(onFn func() bool) mygo.Element {
	box := mygo.Box().Style(
		mygostyle.Width(16), mygostyle.Height(16),
		mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
		mygostyle.Radius(4), mygostyle.BorderWidth(1),
		mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			if onFn() {
				return mygostyle.Of(
					mygostyle.BorderColor(theme.Color(th.Colors.Input)),
					mygostyle.Background(theme.Color(th.Colors.Primary)),
				)
			}
			return mygostyle.BorderColor(theme.Color(th.Colors.Input))
		}),
	)
	box.Children(func() {
		mygo.Show(onFn, func() {
			icon.Glyph("check", 13, mygostyle.Color{}).Style(
				mygostyle.TextColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.PrimaryForeground) }),
			)
		})
	})
	return box
}

func (g *gridView) cellContent(recordID string, f *Field, interactive bool) {
	fieldKey := f.key()
	readVal := func() any {
		g.t.cellValueVersion(recordID, f)
		if r := g.t.record(recordID); r != nil {
			return g.t.value(r, f, nil)
		}
		return nil
	}
	titleFn := func() string {
		if len(g.t.Fields) > 0 {
			g.t.cellValueVersion(recordID, &g.t.Fields[0])
		}
		return g.t.title(g.t.record(recordID))
	}
	switch f.Kind {
	case Checkbox:
		if interactive {
			sig := mygo.NewSignal(checked(mygo.Untrack(readVal))).OwnedWrite()
			mygo.Watch(func() bool { return checked(readVal()) }, func(on, _ bool) {
				if sig.Peek() != on {
					sig.Set(on)
				}
			})
			mygo.Box().Style(mygostyle.Grow(1), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).Children(func() {
				ui.Checkbox(sig, "", ui.ControlProps{AriaLabel: f.label() + " · " + mygo.Untrack(titleFn)}).
					Label(func() string { return f.label() + " · " + titleFn() }).
					Style(mygostyle.AlignSelf(mygostyle.Center)).
					OnChange(func() {
						_ = g.t.SetCell(recordID, fieldKey, sig.Peek())
					})
			})
		} else {
			g.checkMarkFunc(func() bool { return checked(readVal()) })
		}
		return
	case SingleSelect, MultiSelect, Person:
		mygo.For(func() []string { return names(readVal()) }, func(name string) string { return name }, func(name string) {
			g.chip(f, name)
		})
		return
	case Link:
		mygo.For(func() []string { return names(readVal()) }, func(id string) string { return id }, func(id string) {
			label := func() string {
				if f.Relation != nil {
					f.Relation.dataVersion()
					if target := f.Relation.record(id); target != nil {
						return f.Relation.title(target)
					}
				}
				return id
			}
			ui.Badge(mygo.Untrack(label)).Style(mygostyle.AlignSelf(mygostyle.Center))
		})
		return
	case Attachment:
		mygo.For(func() []File { return files(readVal()) }, func(a File) string { return a.Path + "\x00" + a.Name }, func(a File) {
			mygo.Row().Style(
				mygostyle.Height(22), mygostyle.MaxWidth(160), mygostyle.Padding(0, 6, 0, 6),
				mygostyle.Gap(4), mygostyle.Radius(4), mygostyle.Overflow(mygostyle.Clip), mygostyle.Align(mygostyle.Center),
				mygostyle.BorderWidth(1),
				mygostyle.BorderColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.Border) }),
			).Children(func() {
				icon.Glyph("paperclip", 12, mygostyle.Color{}).Style(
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
		})
		return
	case Rating:
		for i := 1; i <= f.stars(); i++ {
			star := i
			starColor := func() mygostyle.Color {
				n, _ := number(readVal())
				if float64(star) <= n {
					return mygostyle.Hex("#ed9d34")
				}
				return theme.Color(g.theme().Colors.Border)
			}
			if interactive {
				b := mygo.ButtonBase().Style(
					mygostyle.Width(15), mygostyle.Height(22),
					mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center),
					mygostyle.Dynamic(func() mygostyle.Attr {
						return mygostyle.FocusVisible(theme.FocusRingAttr(g.theme(), false))
					}),
				).Label(func() string { return locale.FieldRating(titleFn(), f.label(), star) }).FocusRing(false)
				b.Children(func() {
					icon.Glyph("star", 15, mygostyle.Color{}).Style(mygostyle.TextColor(starColor))
				})
				b.OnClick(func() {
					n, _ := number(mygo.Untrack(readVal))
					val := any(star)
					if n == float64(star) {
						val = nil
					}
					_ = g.t.SetCell(recordID, fieldKey, val)
				})
			} else {
				icon.Glyph("star", 15, mygostyle.Color{}).Style(mygostyle.TextColor(starColor))
			}
		}
		return
	case Progress:
		mygo.Show(func() bool { return readVal() != nil }, func() {
			mygo.Row().Style(
				mygostyle.Grow(1), mygostyle.Height(6), mygostyle.Radius(3), mygostyle.Overflow(mygostyle.Clip),
				mygostyle.Background(func() mygostyle.Color { return theme.Color(g.theme().Colors.Muted) }),
			).Role(mygo.RoleProgress).Range(0, 1, func() float64 {
				n, _ := number(readVal())
				return n
			}).Label(f.label()).Children(func() {
				mygo.Box().Style(
					mygostyle.Width(func() mygostyle.Length {
						n, _ := number(readVal())
						return mygostyle.Percent(float32(min(max(n, 0), 1)) * 100)
					}),
					mygostyle.Height(6), mygostyle.Radius(3),
					mygostyle.Background(func() mygostyle.Color { return theme.Color(g.theme().Colors.Primary) }),
				)
			})
		})
		return
	case URL, Email, Phone:
	case Note:
		mygo.Show(func() bool { return f.display(readVal()) != "" }, func() {
			icon.Glyph("doc", 14, mygostyle.Color{}).Style(
				mygostyle.TextColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.MutedForeground) }),
			)
		})
	default:
		if f.numeric() || f.Kind == Formula {
			mygo.Box().Style(mygostyle.Grow(1))
		}
	}

	textFn := func() string {
		text := f.display(readVal())
		if f.dateField() && (g.props.EditColumns || f.DateFormat != "") {
			text = f.formatDate(text)
		}
		if f.Kind == Note && !interactive && text == "" {
			return locale.Empty()
		}
		return text
	}
	mygo.Text(textFn).Style(
		mygostyle.MinWidth(0), mygostyle.Shrink(1),
		mygostyle.Dynamic(func() mygostyle.Attr {
			th := g.theme()
			ink := theme.Color(th.Colors.Foreground)
			if (f.Kind == URL || f.Kind == Email || f.Kind == Phone) && f.display(readVal()) != "" {
				ink = theme.Color(th.Colors.Link)
			} else if f.Kind == Note && !interactive && f.display(readVal()) == "" {
				ink = theme.Color(th.Colors.MutedForeground)
			}
			g.t.viewVersion()
			view := g.viewTracked()
			rh := view.RowHeight
			attrs := []mygostyle.Attr{mygostyle.TextColor(ink), mygostyle.FontSize(th.Geo.Body)}
			if !view.wraps(fieldKey) || !view.FitRows && rh <= 44 {
				attrs = append(attrs, mygostyle.SingleLine(true))
			} else {
				limit := 8
				if !view.FitRows {
					limit = max(1, int(rh-12)/20)
				}
				attrs = append(attrs, mygostyle.NoWrap(false), mygostyle.SingleLine(false), mygostyle.MaxLines(limit), mygostyle.FixedLineHeight(20), mygostyle.AlignSelf(mygostyle.Start), mygostyle.MarginTop(9))
			}
			return mygostyle.Of(attrs...)
		}),
	)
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
