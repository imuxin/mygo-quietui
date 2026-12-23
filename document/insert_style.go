package document

import (
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// The basic grid describes the same editor commands as the turn menu.
// Tasks and callouts in the slash grid have label-only tooltips.
func insertTip(btn mygo.Element, opt InsertCommand) {
	var chord, hint string
	switch opt.Kind {
	case "text":
		chord = "⌘ ⌥ 0"
	case "h1", "h2", "h3", "h4", "h5":
		chord = "⌘ ⌥ " + opt.Kind[1:]
		hint = strings.Repeat("#", int(opt.Kind[1]-'0')) + locale.Space()
	case "ordered":
		chord, hint = "⌘ Shift 7", locale.Label1Space()
	case "bullet":
		chord, hint = "⌘ Shift 8", locale.SpaceOrSpace()
	case "code":
		chord, hint = "⌘ ⌥ C", locale.SpaceOrLanguageSpace()
	case "quote":
		chord, hint = "⌘ Shift >", locale.QuoteShortcut()
	case "divider":
		chord, hint = "⌘ ⌥ S", "---"
	case "link":
		chord = "⌘ K"
	}
	if hint != "" {
		hint = "Markdown: " + hint
	}
	ui.ShortcutTooltip(btn, opt.Label, strings.Fields(chord), hint)
}

func insertSurface(panel mygo.Element) {
	cur := theme.Bound()
	panel.Style(s.Direction(s.Horizontal), s.Align(s.Start), s.Gap(4), s.Dynamic(func() s.Attr {
		t := cur()
		return s.Of(s.Background(theme.Color(t.Colors.Popover)), s.Radius(t.Geo.ResolvedMenu().Radius), s.TextColor(theme.Color(t.Colors.Foreground)), theme.ShadowAttr(t.Shadows.Popover))
	}), mygo.Animate(&mygo.Transition{Opacity: true, Pose: true, Animation: mygo.Snappy}), s.Enter(s.Opacity(0), s.Y(-4)))
}

func insertItem(btn mygo.Element, label string, compact bool, active func() bool) mygo.Element {
	cur := theme.Bound()
	btn.Label(label).FocusRing(false).Style(s.Direction(s.Horizontal), s.Align(s.Center), s.NoShrink(true), s.Dynamic(func() s.Attr {
		t := cur()
		g := t.Geo.ResolvedMenu()
		attrs := s.Of(s.Radius(g.RowRadius), s.TextColor(theme.Color(t.Colors.Foreground)))
		if !compact {
			attrs = s.Of(attrs, s.Height(g.RowHeight), s.PaddingX(g.PaddingX), s.Gap(g.Gap))
		}
		return attrs
	}))
	btn.Style(s.Dynamic(func() s.Attr {
		if active() {
			return s.Background(theme.Color(cur().Colors.Accent))
		}
		return s.Attr{}
	}))
	if compact {
		return btn.Style(s.Width(s.Fill), s.Height(30), s.Justify(s.Center), s.Cursor(s.CursorPointer))
	}
	return btn.Style(s.Width(s.Fill), s.Justify(s.Start), s.Cursor(s.CursorDefault))
}
func insertIcon(name icon.Name, compact bool, ink s.Color) mygo.Element {
	cur := theme.Bound()
	return icon.InsertGlyph(name, 16, ink).AccessHidden(true).Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
		size := cur().Geo.ResolvedMenu().IconSize
		if compact {
			size += 2
		}
		return s.Of(s.Width(size), s.Height(size))
	}))
}
func insertLabel(label string) {
	cur := theme.Bound()
	mygo.Text(label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Dynamic(func() s.Attr {
		g := cur().Geo.ResolvedMenu()
		return ui.MenuText(g)
	}))
}

var buttonTypes = []struct {
	label  string
	glyph  icon.Name
	action ButtonAction
}{
	{"openHyperlink", "button-link", OpenLink},
	{"duplicate", "copy", DuplicatePage},
}

func (m *insertList) buttonPicker(opt InsertCommand) {
	cur := theme.Bound()
	mygo.Column().Style(s.Width(func() float32 { return cur().Geo.ResolvedMenu().Width }), s.Padding(4)).Children(func() {
		m.groupLabel(locale.ChooseButtonType())
		for i, t := range buttonTypes {
			btn := m.item()
			active := btn.Focused
			if m.parts == nil {
				active = func() bool { return m.subIndex.Get() == i }
			}
			insertItem(btn, locale.Text(t.label), false, active)
			btn.Children(func() {
				insertIcon(t.glyph, false, s.Color{})
				insertLabel(locale.Text(t.label))
			})
			if m.parts == nil {
				btn.OnHover(func(on bool) {
					if on {
						m.subIndex.Set(i)
					} else if m.subIndex.Peek() == i {
						m.subIndex.Set(-1)
					}
				})
			}
			btn.OnClick(func() { m.action = t.action; m.choose(opt, 0, 0) })
		}
	})
}

func (m *insertList) pickerOffset() float32 {
	cur := theme.Bound()
	return mygo.Untrack(cur).Geo.ResolvedMenu().Padding + mygo.Untrack(m.scrollLane) + 4
}

// Open the second panel alongside its own row, without widening the list
// or moving the item beneath the pointer. The gap is safe to cross in either direction.
func (m *insertList) submenu(btn mygo.Element, opt InsertCommand) {
	cur := theme.Bound()
	mygo.Show(func() bool { return m.picking.Get() == opt.Kind }, func() {
		offset := m.pickerOffset()
		mygo.AttachTo(btn, mygo.Placement{Side: mygo.SideRight, Align: s.Center, Offset: offset, EdgeMargin: 8}, func(panel mygo.Element) {
			theme.WithScope(cur, func() {
				insertSurface(panel)
				m.row, m.panel = btn, panel
				panel.OnHover(func(over bool) {
					m.stopHover()
					m.pending = nil
					if !over && !m.keyboard {
						m.deferHover(insertSubDelay, m.leave)
					}
				})
				panel.Children(func() { m.picker(opt) })
			})
		})
	})
}

const insertSubDelay = 100 * time.Millisecond

// Keep the selector and pointer geometry local to the visible list, never
// on every paragraph in the editor.
type insertList struct {
	*InsertMenu
	parts      *mygo.MenuParts
	active     *mygo.Selector[int]
	scroll     *mygo.ScrollState
	row, panel mygo.Element
	fromRow    mygo.Point
	pending    func()
}

func (m *insertList) scrollLane() float32 {
	if m.scroll != nil && m.scroll.MaxY() > 1 {
		return 8
	}
	return 0
}

func (m *InsertMenu) stopHover() {
	if m.cancelHover != nil {
		m.cancelHover()
		m.cancelHover = nil
	}
}

func (m *InsertMenu) deferHover(delay time.Duration, f func()) {
	m.stopHover()
	m.cancelHover = mygo.Current().After(delay, func() {
		m.cancelHover = nil
		f()
	})
}

func (m *insertList) leave() {
	m.pending = nil
	m.index.Set(-1)
	m.pick("")
}

func (m *insertList) hover(i int, child string, over bool) {
	if !over && m.keyboard {
		return
	}
	m.stopHover()
	m.pending = nil
	if !over {
		if m.picking.Peek() == "" {
			m.index.Set(-1)
		} else {
			m.pending = m.leave
			m.deferHover(insertSubDelay, m.leave)
		}
		return
	}
	m.keyboard = false
	if m.picking.Peek() != "" {
		if m.index.Peek() == i {
			return
		}
		// Defer taking a neighbouring row while moving diagonally to the panel.
		m.pending = func() {
			m.pending = nil
			m.index.Set(i)
			m.pick(child)
		}
		m.deferHover(insertSubDelay, m.pending)
		return
	}
	m.index.Set(i)
	if child != "" {
		m.deferHover(insertSubDelay, func() { m.pick(child) })
	}
}

// A horizontal crossing of the gap can take as long as needed. For a
// diagonal crossing, keep the old row lit while inside the triangle from
// the last point on the row to the two near corners of the open panel.
func (m *insertList) track(p mygo.Point) {
	if m.keyboard || m.picking.Peek() == "" || !m.panel.Valid() {
		return
	}
	row, sub := m.row.Bounds(), m.panel.Bounds()
	if row.Contains(p) {
		m.fromRow = p
		return
	}
	if m.pending == nil {
		return
	}
	near, edge := sub.X, row.X+row.W
	if sub.Center().X < row.Center().X {
		near, edge = sub.X+sub.W, row.X
	}
	if p.X >= min(edge, near) && p.X <= max(edge, near) && p.Y >= row.Y && p.Y <= row.Y+row.H {
		m.stopHover()
		return
	}
	start := m.fromRow
	if !row.Contains(start) {
		start = row.Center()
	}
	if near == start.X {
		return
	}
	progress := (p.X - start.X) / (near - start.X)
	if progress >= 0 && progress <= 1 && p.Y >= start.Y+(sub.Y-start.Y)*progress && p.Y <= start.Y+(sub.Y+sub.H-start.Y)*progress {
		m.deferHover(40*time.Millisecond, m.pending)
	} else if m.cancelHover == nil {
		m.pending()
	}
}
