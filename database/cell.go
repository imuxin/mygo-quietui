package database

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

func (g *gridView) chipColors(f *Field, name string) (mygo.Color, mygo.Color) {
	slot := 9
	if i := f.optionIndex(name); i >= 0 {
		slot = (f.Options[i].Color%20 + 20) % 20
	}
	if slot < 10 {
		pair := g.style.Colors.Chips[slot]
		return theme.Color(pair.Fill), theme.Color(pair.Ink)
	}
	// The second row of Quiet's stored option palette predates design-system chips.
	deep := [10][2]string{{"#bacefd", "#0c296e"}, {"#b7edb1", "#124b0c"}, {"#f8e6ab", "#5c3a00"}, {"#fed4a4", "#6f3604"}, {"#fbbfbc", "#7a1512"}, {"#f9aed9", "#6c0d47"}, {"#cdb2fa", "#3a1b85"}, {"#a9efe6", "#06443c"}, {"#b1e8fc", "#0a4563"}, {"#dee0e3", "#1f2329"}}
	return mygo.Hex(deep[slot-10][0]), mygo.Hex(deep[slot-10][1])
}
func (g *gridView) chip(f *Field, name string) {
	bg, ink := g.chipColors(f, name)
	c := g.c
	if f.Kind == Person {
		pill := mygo.Row(c).Height(22).Gap(4).AlignItems(mygo.Center).Padding(0, 8, 0, 2).Radius(11).Background(theme.Color(g.style.Colors.Secondary))
		pill.Children(func() {
			r, _ := utf8.DecodeRuneInString(name)
			mygo.Row(c).Size(18, 18).Center().Radius(9).Background(bg).Children(func() { mygo.Text(c, string(r)).FontSize(10).TextColor(ink) })
			mygo.Text(c, name).SingleLine().FontSize(g.style.Geo.Caption).TextColor(theme.Color(g.style.Colors.Foreground))
		})
		return
	}
	ui.Badge(c, name).AlignSelf(mygo.Center).Background(bg).TextColor(ink)
}
func (g *gridView) checkMark(on bool) {
	box := mygo.Box(g.c).Size(16, 16).Center().Radius(4).Border(1, theme.Color(g.style.Colors.Input))
	if on {
		box.Background(theme.Color(g.style.Colors.Primary)).Children(func() { icon.Glyph(g.c, "check", 13, theme.Color(g.style.Colors.PrimaryForeground)) })
	}
}
func (g *gridView) valueView(r *Record, f *Field, interactive bool) {
	c := g.c
	v := g.t.value(r, f, nil)
	text := f.display(v)
	ink := theme.Color(g.style.Colors.Foreground)
	title := g.t.title(r)
	switch f.Kind {
	case Checkbox:
		on := checked(v)
		if interactive {
			mygo.Box(c).Grow(1).Center().Children(func() {
				if ui.Checkbox(c, &on, "", ui.ControlProps{AriaLabel: f.label() + " · " + title}).AlignSelf(mygo.Center).Changed() {
					_ = g.t.SetCell(r.ID, f.key(), on)
				}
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
			ui.Badge(c, label).AlignSelf(mygo.Center)
		}
		return
	case Attachment:
		for _, a := range files(v) {
			mygo.Row(c).Height(22).MaxWidth(160).PaddingX(6).Gap(4).Radius(4).AlignItems(mygo.Center).Border(1, theme.Color(g.style.Colors.Border)).Children(func() {
				icon.Glyph(c, "paperclip", 12, theme.Color(g.style.Colors.MutedForeground))
				mygo.Text(c, a.title()).SingleLine().FontSize(g.style.Geo.Caption).TextColor(theme.Color(g.style.Colors.Foreground))
			})
		}
		return
	case Rating:
		n, _ := number(v)
		for i := 1; i <= f.stars(); i++ {
			color := theme.Color(g.style.Colors.Border)
			if float64(i) <= n {
				color = mygo.Hex("#ed9d34")
			}
			if interactive {
				b := mygo.ButtonBase(c).Size(15, 22).Label(fmt.Sprintf("%s · %s · %d 星", title, f.label(), i))
				if b.FocusVisible() {
					theme.ApplyFocusRing(b, g.style, false)
				}
				b.Children(func() { icon.Glyph(c, "star", 15, color) })
				if b.Clicked() {
					val := any(i)
					if n == float64(i) {
						val = nil
					}
					_ = g.t.SetCell(r.ID, f.key(), val)
				}
			} else {
				icon.Glyph(c, "star", 15, color)
			}
		}
		return
	case Progress:
		if v == nil {
			return
		}
		n, _ := number(v)
		mygo.Row(c).Grow(1).Height(6).Radius(3).Background(theme.Color(g.style.Colors.Muted)).Role(mygo.RoleProgress).Range(0, 1, n).Label(f.label()).Children(func() {
			mygo.Box(c).WidthPercent(float32(min(max(n, 0), 1)) * 100).Height(6).Radius(3).Background(theme.Color(g.style.Colors.Primary))
		})
	case URL, Email, Phone:
		if text != "" {
			ink = theme.Color(g.style.Colors.Link)
		}
	case Note:
		if text != "" {
			icon.Glyph(c, "doc", 14, theme.Color(g.style.Colors.MutedForeground))
		} else if !interactive {
			text = "空笔记"
			ink = theme.Color(g.style.Colors.MutedForeground)
		}
	default:
		if f.numeric() || f.Kind == Formula {
			mygo.Box(c).Grow(1)
		}
	}
	label := mygo.Text(c, text).MinWidth(0).Shrink(1).TextColor(ink).FontSize(g.style.Geo.Body)
	if g.v.RowHeight <= 44 {
		label.SingleLine()
	} else {
		label.MaxLines(max(1, int(g.v.RowHeight)/20))
	}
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
