package document

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

func (Text) draw(v blockView) {
	if v.reader != nil && v.b.isTOC() {
		mygo.Show(func() bool { return len(v.reader.entries.Get()) > 0 }, func() { v.reader.inlineTOC(v) }, func() { v.line(textStyle{}, nil) })
		return
	}
	v.line(textStyle{}, nil)
}

func (h Heading) draw(v blockView) {
	level := max(1, min(9, h.Level))
	m := v.heading(level)
	el := v.line(textStyle{size: m.size, height: m.height, weight: m.weight, prefix: v.number}, nil)
	el.Role(mygo.RoleHeading).Level(level)
}

func (Bullet) draw(v blockView) {
	v.line(textStyle{}, func() {
		markers := [3]string{"•", "◦", "▪"}
		mygo.Text(markers[v.depth%3]).Style(s.Width(22), s.TextAlign(s.Center), s.FontSize(17), s.TextColor(v.inkColor))
	})
}

func (o Ordered) sequenceStart() int { return o.Start }

func (Ordered) draw(v blockView) {
	v.line(textStyle{}, func() {
		mygo.Text(v.number).Style(s.MinWidth(22), s.FontSize(14), s.TextColor(v.inkColor))
	})
}

func (todo *Todo) draw(v blockView) {
	done := mygo.NewSignal(todo.Done)
	mygo.Watch(done.Get, func(val, _ bool) {
		if todo.Done != val {
			todo.Done = val
			if v.editTable != nil {
				v.editTable.notifyChange()
			}
		}
	})
	baseInk := v.inkColor
	v.ink = func() s.Color {
		if done.Get() {
			return theme.Color(v.theme().Colors.MutedForeground)
		}
		return baseInk()
	}
	v.line(textStyle{strike: done.Get}, func() {
		ui.Checkbox(done, "", ui.ControlProps{AriaLabel: locale.ToggleTask(v.b.Text.String())}).Style(s.Height(22), s.MarginEnd(7))
	})
}

func (v blockView) line(st textStyle, marker func()) mygo.Element {
	if st.size == 0 {
		st.size, st.height = 15, 22
		if v.reader != nil {
			st.size, st.height = v.reader.FontSize, v.reader.LineHeight
		}
		if v.cell {
			st.size, st.height = 14, 20
		}
	}
	if len(v.b.Text) == 0 {
		v.b.Text = Plain("")
	}
	st.align = v.b.Align
	row := mygo.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Start))
	row.Children(func() {
		if marker != nil {
			marker()
		}
		box := mygo.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
		box.Children(func() { v.cellParagraph(box, st) })
	})
	b := v.b
	rev := b.revision()
	treeRev := v.treeRev
	hasChildren := func() bool {
		rev.Get()
		if treeRev != nil {
			treeRev.Get()
		}
		return !b.Folded && len(b.Children) > 0
	}
	mygo.Show(hasChildren, func() {
		child := v.renderer
		if marker != nil {
			child.depth++
		}
		child.nested = true
		var indent float32
		if child.compact || child.reader != nil {
			indent = 25
		} // A compact list has no gutter of its own.
		mygo.Column().Style(s.Width(s.Fill), s.PaddingStart(indent), s.Margin(6, 0, 0, 0)).Children(func() {
			child.blocks(&b.Children)
		})
	})
	return row
}

func (Quote) draw(v blockView) {
	b := v.b
	rev := b.revision()
	mygo.Column().Style(
		s.Width(s.Fill),
		s.BorderColor(func() s.Color { return theme.Color(v.theme().Colors.Quote) }),
		s.PaddingStart(12),
		s.BorderWidth(0, 0, 0, 4),
	).Children(func() {
		v.compact = true
		mygo.Show(func() bool { rev.Get(); return !b.Folded }, func() {
			v.blocks(&b.Children)
		})
	})
}

func (call Callout) draw(v blockView) {
	b := v.b
	rev := b.revision()
	fillFn := func() s.Color {
		if call.Fill.IsSet() {
			return call.Fill
		}
		return theme.Color(v.theme().Colors.Callout)
	}
	inkFn := func() s.Color {
		if call.Ink.IsSet() {
			return call.Ink
		}
		return theme.Color(v.theme().Colors.CalloutInk)
	}
	attrs := []s.Attr{
		s.Width(s.Fill), s.MinWidth(0), s.Gap(10), s.Padding(12, 14), s.Radius(4),
		s.Background(fillFn), s.Align(s.Start),
	}
	if call.Border.IsSet() {
		attrs = append(attrs, s.BorderWidth(1), s.BorderColor(call.Border))
	}
	row := mygo.Row().Style(attrs...)
	row.Children(func() {
		if call.Emoji != "" {
			mygo.Text(call.Emoji).Style(s.FontSize(20), s.Width(24))
		}
		mygo.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(func() {
			v.compact, v.ink = true, inkFn
			mygo.Show(func() bool { rev.Get(); return !b.Folded }, func() {
				v.blocks(&b.Children)
			})
		})
	})
}

func (Divider) draw(v blockView) {
	getTheme := v.getTheme
	var line s.Color
	box := mygo.Box().Style(
		s.Width(s.Fill),
		s.Height(20),
		s.TextColor(func() s.Color {
			line = theme.Color(getTheme().Colors.Quote).Alpha(.55)
			return line
		}),
	).Role(mygo.RoleSeparator)
	box.Draw(func(p *mygo.Painter, r mygo.Rect) {
		p.Fill(mygo.Rect{X: r.X, Y: r.Y + r.H/2, W: r.W, H: 1}, line, 0)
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
		b.bump()
	}
}

func (Column) draw(v blockView) {
	b := v.b
	rev := b.revision()
	v.compact = true
	mygo.Show(func() bool { rev.Get(); return !b.Folded }, func() {
		v.blocks(&b.Children)
	})
}

func (pages SubPageList) draw(v blockView) {
	var live *SubPageList
	if v.b != nil {
		live, _ = v.b.Content.(*SubPageList)
	}
	var listRev *mygo.Signal[uint64]
	if live != nil {
		listRev = live.revision()
	}
	blockRev := v.b.revision()
	currentPages := func() []ChildPage {
		if blockRev != nil {
			blockRev.Get()
		}
		if listRev != nil {
			listRev.Get()
			return live.Pages
		}
		return pages.Pages
	}
	title := pages.Title
	if title == "" && v.page != nil {
		title = v.page.Title.String()
	}
	if title != "" {
		mygo.Text(title).Style(
			s.FontSize(12),
			s.TextColor(func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }),
			s.Margin(0, 0, 6, 0),
		)
	}
	mygo.Column().Style(
		s.Width(s.Fill),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color { return theme.Color(v.theme().Colors.Border) }),
		s.Radius(5),
		s.Padding(4),
	).Children(func() {
		mygo.Show(func() bool { return len(currentPages()) == 0 }, func() {
			mygo.Text(locale.NoOtherDocumentsInThisFolder()).Style(
				s.Padding(16),
				s.TextColor(func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }),
			)
		})
		mygo.For(currentPages, func(p ChildPage) string { return p.ID }, func(p ChildPage) {
			row := mygo.Row().Style(
				s.Width(s.Fill), s.MinHeight(36), s.Gap(8), s.Padding(4, 6), s.Radius(4),
				s.Dynamic(func() s.Attr { return s.Hover(s.Background(theme.Color(v.theme().Colors.ControlHover))) }),
			).Label(p.Title)
			row.Children(func() {
				if p.Icon != "" {
					mygo.Text(p.Icon).Style(s.FontSize(16))
				} else {
					icon.Glyph("doc", 16, s.Color{}).Style(s.TextColor(v.inkColor))
				}
				mygo.Text(p.Title).Style(s.TextColor(v.inkColor))
			})
			if v.page != nil && v.page.OpenDocument != nil {
				id := p.ID
				openDoc := v.page.OpenDocument
				activateElement(row, mygo.RoleLink, p.Title, func() { openDoc(id) })
			}
		})
	})
}

func (c *Countdown) draw(v blockView) {
	ctx := mygo.Current()
	calcSeconds := func() (int64, time.Duration) {
		left := max(time.Duration(0), c.End.Sub(ctx.Now()))
		sec := int64(left / time.Second)
		if left%time.Second > 0 {
			sec++
		}
		return sec, left
	}
	initSec, initLeft := calcSeconds()
	seconds := mygo.NewSignal(initSec)
	var cancelTimer func()
	var schedule func()
	schedule = func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
		sec, left := calcSeconds()
		seconds.Set(sec)
		if left > 0 {
			wait := left - time.Duration(sec-1)*time.Second
			cancelTimer = ctx.After(wait, schedule)
		}
	}
	if initLeft > 0 {
		wait := initLeft - time.Duration(initSec-1)*time.Second
		cancelTimer = ctx.After(wait, schedule)
	}
	mygo.OnCleanup(func() {
		if cancelTimer != nil {
			cancelTimer()
			cancelTimer = nil
		}
	})

	color := c.Color
	if !color.IsSet() {
		color = s.Hex("#ff8800")
	}
	units := [4]string{locale.D(), locale.H(), locale.Min(), locale.S()}
	hovered := mygo.NewSignal(false)
	row := mygo.Row().Style(s.Width(s.Fill), s.PaddingY(18), s.Radius(8), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Justify(s.Center), s.Gap(3), s.Align(s.Start)).OnHover(func(in bool) { hovered.Set(in) })
	row.Focusable().FocusRing(false).Label(locale.Countdown()).OnClick(func() { row.Focus() }).Style(s.Dynamic(func() s.Attr {
		if row.Focused() {
			return s.BorderColor(theme.Color(v.theme().Colors.Link))
		}
		return s.Attr{}
	}))
	row.Children(func() {
		for i := range units {
			idx := i
			if i > 0 {
				mygo.Text(":").Style(s.TextColor(color), s.FontSize(25), s.FixedLineHeight(48))
			}
			mygo.Column().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				mygo.Box().Style(s.MinWidth(48), s.Height(48), s.Padding(0, 5, 0, 5), s.Radius(7), s.Background(color), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					mygo.Text(func() string {
						sec := seconds.Get()
						var val int64
						switch idx {
						case 0:
							val = sec / 86400
						case 1:
							val = sec / 3600 % 24
						case 2:
							val = sec / 60 % 60
						case 3:
							val = sec % 60
						}
						return fmt.Sprintf("%02d", val)
					}).Style(s.FontSize(25), s.FontWeight(700), s.TextColor(s.RGB(255, 255, 255)))
				})
				mygo.Text(units[i]).Style(
					s.FontSize(12),
					s.TextColor(func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }),
				)
			})
		}
		if c.Duration > 0 && !c.ByDate {
			mygo.Show(func() bool {
				return hovered.Get() || row.FocusWithin() || seconds.Get() == 0
			}, func() {
				tool(locale.RestartCountdown()).Style(s.Position(s.Absolute), s.Right(8), s.Bottom(6)).OnClick(func() {
					c.End = mygo.Current().Now().Add(c.Duration)
					if c.Restart != nil {
						c.Restart(c.End)
					}
					schedule()
				})
			})
		}
	})
}

func (b Board) draw(v blockView) {
	var build func(Embed)
	if v.page != nil && v.page.Embeds != nil {
		build = v.page.Embeds.Board
	}
	v.embed(Embed(b), "board", locale.Board(), build)
}

func (d DataTable) draw(v blockView) {
	var build func(Embed)
	if v.page != nil && v.page.Embeds != nil {
		build = v.page.Embeds.Database
		if build != nil {
			build(Embed(d))
			return
		}
	}
	v.embed(Embed(d), "doc-table", locale.Database(), build)
}

func (v blockView) embed(ref Embed, glyph icon.Name, label string, build func(Embed)) {
	attrs := []s.Attr{
		s.Width(s.Fill), s.MinWidth(0), s.BorderWidth(1),
		s.BorderColor(func() s.Color { return theme.Color(v.theme().Colors.Border) }),
		s.Radius(6), s.Overflow(s.Clip),
	}
	if ref.Width > 0 {
		attrs = append(attrs, s.MaxWidth(ref.Width))
	}
	if build != nil {
		if ref.Height > 0 {
			attrs = append(attrs, s.Height(ref.Height))
		}
		box := mygo.Column().Style(attrs...).Label(label)
		box.Children(func() { build(ref) })
		return
	}
	attrs = append(attrs, s.Padding(12))
	box := mygo.Column().Style(attrs...).Label(label)
	box.Children(func() {
		mygo.Row().Style(s.Gap(8)).Children(func() {
			icon.Glyph(glyph, 18, s.Transparent).Style(s.TextColor(v.inkColor))
			mygo.Text(ref.Name).Style(s.TextColor(v.inkColor), s.FontWeight(600))
		})
		mygo.Text(ref.Source).Style(
			s.FontSize(12),
			s.TextColor(func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }),
		)
	})
}

func (raw Raw) draw(v blockView) {
	open := mygo.NewSignal(false)
	box := mygo.Column().Style(
		s.Width(s.Fill), s.Padding(8, 12),
		s.Background(func() s.Color { return theme.Color(v.theme().Colors.Muted) }),
		s.Radius(5),
	)
	box.Children(func() {
		mygo.Row().Style(s.Gap(8)).Children(func() {
			mygo.Text(locale.RawPreserved(raw.Tag)).Style(
				s.TextColor(func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }),
				s.FontSize(13),
			)
			if raw.XML != "" {
				toolFunc(func() string {
					if open.Get() {
						return locale.HideSource()
					}
					return locale.ViewSource()
				}).OnClick(func() {
					open.Set(!open.Peek())
				})
			}
		})
		mygo.Show(open, func() {
			mygo.Text(raw.XML).Style(s.Font("monospace"), s.FontSize(13), s.TextColor(v.inkColor)).Selectable()
		})
	})
}
