package document

import (
	"fmt"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

func (Text) draw(v blockView) { v.line(textStyle{}, nil) }
func (h Heading) draw(v blockView) {
	m := headingStyle(max(1, min(9, h.Level)))
	el := v.line(textStyle{size: m.size, height: m.height, weight: m.weight, prefix: v.number}, nil)
	el.Role(mygo.RoleHeading).Level(max(1, min(9, h.Level)))
}
func (Bullet) draw(v blockView) {
	v.line(textStyle{}, func() {
		markers := [3]string{"•", "◦", "▪"}
		mygo.Text(v.c, markers[v.depth%3]).Width(22).TextAlign(mygo.Center).FontSize(17).TextColor(v.ink)
	})
}
func (o Ordered) sequenceStart() int { return o.Start }
func (Ordered) draw(v blockView) {
	v.line(textStyle{}, func() { mygo.Text(v.c, v.number).MinWidth(22).FontSize(14).TextColor(v.ink) })
}
func (todo *Todo) draw(v blockView) {
	if todo.Done {
		v.ink = theme.Color(v.t.Colors.MutedForeground)
	}
	v.line(textStyle{strike: todo.Done}, func() {
		ui.Checkbox(v.c, &todo.Done, "", ui.ControlProps{AriaLabel: "任务「" + v.b.Text.String() + "」"}).Height(22).MarginEnd(7)
	})
}
func (v blockView) line(style textStyle, marker func()) mygo.Element {
	if style.size == 0 {
		style.size, style.height = 15, 22
		if v.cell {
			style.size, style.height = 14, 20
		}
	}
	if len(v.b.Text) == 0 {
		v.b.Text = Plain("")
	}
	style.align = v.b.Align
	row := mygo.Row(v.c).FillWidth().MinWidth(0).AlignItems(mygo.Start)
	row.Children(func() {
		if marker != nil {
			marker()
		}
		mygo.Column(v.c).Grow(1).Basis(0).MinWidth(0).Children(func() { v.rich(v.b.Text, style) })
	})
	if !v.b.Folded && len(v.b.Children) > 0 {
		child := v.renderer
		if marker != nil {
			child.depth++
		}
		child.nested = true
		var indent float32
		if child.compact {
			indent = 25
		} // A compact list has no gutter of its own.
		mygo.Column(v.c).FillWidth().PaddingStart(indent).Margin(6, 0, 0, 0).Children(func() { child.blocks(v.b.Children) })
	}
	return row
}
func (Quote) draw(v blockView) {
	mygo.Column(v.c).FillWidth().BorderWidth(0, 0, 0, 4).BorderColor(theme.Color(v.t.Colors.Quote)).PaddingStart(12).Children(func() {
		v.compact = true
		if !v.b.Folded {
			v.blocks(v.b.Children)
		}
	})
}
func (call Callout) draw(v blockView) {
	fill, ink := call.Fill, call.Ink
	if fill.A == 0 {
		fill = theme.Color(v.t.Colors.Callout)
	}
	if ink.A == 0 {
		ink = theme.Color(v.t.Colors.CalloutInk)
	}
	row := mygo.Row(v.c).FillWidth().MinWidth(0).Gap(10).Padding(12, 14).Radius(4).Background(fill).AlignItems(mygo.Start)
	if call.Border.A > 0 {
		row.Border(1, call.Border)
	}
	row.Children(func() {
		if call.Emoji != "" {
			mygo.Text(v.c, call.Emoji).FontSize(20).Width(24)
		}
		mygo.Column(v.c).Grow(1).Basis(0).MinWidth(0).Children(func() {
			v.compact, v.ink = true, ink
			if !v.b.Folded {
				v.blocks(v.b.Children)
			}
		})
	})
}
func (Divider) draw(v blockView) {
	line := theme.Color(v.t.Colors.Quote).Alpha(.55)
	mygo.Box(v.c).FillWidth().Height(20).Role(mygo.RoleSeparator).Draw(func(p *mygo.Painter, r mygo.Rect) {
		for x := r.X + 1; x < r.X+r.W-1; x += 5 {
			p.Fill(mygo.Rect{X: x, Y: r.Y + r.H/2, W: 1.5, H: 1.5}, line, .75)
		}
	})
}
func (g Grid) draw(v blockView) { g.columns(v) }
func columnRatio(b *Block) float32 {
	if b != nil {
		switch c := b.Content.(type) {
		case Column:
			if c.Ratio > 0 {
				return c.Ratio
			}
		case *Column:
			if c.Ratio > 0 {
				return c.Ratio
			}
		}
	}
	return 1
}
func setColumnRatio(b *Block, ratio float32) {
	if b != nil {
		switch col := b.Content.(type) {
		case Column:
			col.Ratio = ratio
			b.Content = col
		case *Column:
			col.Ratio = ratio
		}
	}
}
func (Column) draw(v blockView) {
	v.compact = true
	if !v.b.Folded {
		v.blocks(v.b.Children)
	}
}

func (pages SubPageList) draw(v blockView) {
	title := pages.Title
	if title == "" && v.page != nil {
		title = v.page.Title.String()
	}
	if title != "" {
		mygo.Text(v.c, title).FontSize(12).TextColor(theme.Color(v.t.Colors.MutedForeground)).Margin(0, 0, 6, 0)
	}
	mygo.Column(v.c).FillWidth().Border(1, theme.Color(v.t.Colors.Border)).Radius(5).Padding(4).Children(func() {
		if len(pages.Pages) == 0 {
			mygo.Text(v.c, "此文件夹中没有其他文档").Padding(16).TextColor(theme.Color(v.t.Colors.MutedForeground))
		}
		for _, p := range pages.Pages {
			row := mygo.Row(v.c).Key(p.ID).FillWidth().MinHeight(36).Gap(8).Padding(4, 6).Radius(4).Label(p.Title)
			if row.Hovered() {
				row.Background(theme.Color(v.t.Colors.ControlHover))
			}
			row.Children(func() {
				if p.Icon != "" {
					mygo.Text(v.c, p.Icon).FontSize(16)
				} else {
					icon.Glyph(v.c, "doc", 16, v.ink)
				}
				mygo.Text(v.c, p.Title).TextColor(v.ink)
			})
			if v.page != nil && v.page.OpenDocument != nil && activated(row, mygo.RoleLink, p.Title) {
				v.page.OpenDocument(p.ID)
			}
		}
	})
}
func (c *Countdown) draw(v blockView) {
	left := max(time.Duration(0), c.End.Sub(v.c.Now()))
	seconds := int64(left / time.Second)
	if left%time.Second > 0 {
		seconds++
	}
	if left > 0 {
		v.c.After(left - time.Duration(seconds-1)*time.Second)
	}
	color := c.Color
	if color.A == 0 {
		color = mygo.Hex("#ff8800")
	}
	parts := [4]int64{seconds / 86400, seconds / 3600 % 24, seconds / 60 % 60, seconds % 60}
	units := [4]string{"天", "时", "分", "秒"}
	row := mygo.Row(v.c).Gap(3).AlignItems(mygo.Start)
	row.Children(func() {
		for i, value := range parts {
			if i > 0 {
				mygo.Text(v.c, ":").TextColor(color).FontSize(25).Padding(7, 0)
			}
			mygo.Column(v.c).AlignItems(mygo.Center).Gap(4).Children(func() {
				mygo.Box(v.c).MinWidth(48).Height(48).PaddingX(5).Radius(7).Background(color).AlignItems(mygo.Center).Justify(mygo.Center).Children(func() {
					mygo.Text(v.c, fmt.Sprintf("%02d", value)).FontSize(25).FontWeight(700).TextColor(mygo.RGB(255, 255, 255))
				})
				mygo.Text(v.c, units[i]).FontSize(12).TextColor(theme.Color(v.t.Colors.MutedForeground))
			})
		}
		if c.Duration > 0 && (row.Hovered() || row.FocusWithin() || seconds == 0) {
			if tool(v.c, "重新计时").Clicked() {
				c.End = v.c.Now().Add(c.Duration)
			}
		}
	})
}
func (b Board) draw(v blockView) {
	var build func(*mygo.Context, Embed)
	if v.page != nil && v.page.Embeds != nil {
		build = v.page.Embeds.Board
	}
	v.embed(Embed(b), "board", "画板", build)
}
func (d DataTable) draw(v blockView) {
	var build func(*mygo.Context, Embed)
	if v.page != nil && v.page.Embeds != nil {
		build = v.page.Embeds.Database
	}
	v.embed(Embed(d), "doc-table", "数据库", build)
}
func (v blockView) embed(ref Embed, glyph icon.Name, label string, build func(*mygo.Context, Embed)) {
	box := mygo.Column(v.c).FillWidth().MinWidth(0).Border(1, theme.Color(v.t.Colors.Border)).Radius(6).Clip().Label(label)
	if ref.Width > 0 {
		box.MaxWidth(ref.Width)
	}
	if build != nil {
		if ref.Height > 0 {
			box.Height(ref.Height)
		}
		box.Children(func() { build(v.c, ref) })
		return
	}
	box.Padding(12).Children(func() {
		mygo.Row(v.c).Gap(8).Children(func() { icon.Glyph(v.c, glyph, 18, v.ink); mygo.Text(v.c, ref.Name).TextColor(v.ink).FontWeight(600) })
		mygo.Text(v.c, ref.Source).FontSize(12).TextColor(theme.Color(v.t.Colors.MutedForeground))
	})
}
func (raw Raw) draw(v blockView) {
	box := mygo.Column(v.c).FillWidth().Padding(8, 12).Background(theme.Color(v.t.Colors.Muted)).Radius(5)
	open := mygo.Local(box, "source", func() bool { return false })
	box.Children(func() {
		mygo.Row(v.c).Gap(8).Children(func() {
			mygo.Text(v.c, "<"+raw.Tag+"> · 原始内容已保留").TextColor(theme.Color(v.t.Colors.MutedForeground)).FontSize(13)
			if raw.XML != "" {
				label := "查看源码"
				if *open {
					label = "收起源码"
				}
				if tool(v.c, label).Clicked() {
					*open = !*open
				}
			}
		})
		if *open {
			mygo.Text(v.c, raw.XML).Font("monospace").FontSize(13).TextColor(v.ink).Selectable()
		}
	})
}
