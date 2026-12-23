package document

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// InsertMenu owns only the transient keyboard, filtering and picker state.
type InsertOptions struct {
	ReadOnly        ui.ReadOnly
	Markdown, Tiles bool
	Text            *mygo.Signal[string]
	Insert          func(kind string, rows, cols int, below bool)
}
type InsertMenu struct {
	keyboard    bool
	cancelHover func()
	subIndex    *mygo.Signal[int]
	action      ButtonAction
	InsertOptions
	open     *mygo.Signal[bool]
	query    *mygo.Signal[string]
	index    *mygo.Signal[int]
	size     *mygo.Signal[[2]int]
	picking  *mygo.Signal[string]
	input    *mygo.TextAreaElement
	from, to int
}

func NewInsertMenu(opts InsertOptions) *InsertMenu {
	return &InsertMenu{
		InsertOptions: opts, from: -1,
		open: mygo.NewSignal(false), query: mygo.NewSignal(""),
		index: mygo.NewSignal(-1), subIndex: mygo.NewSignal(-1),
		size: mygo.NewSignal([2]int{}), picking: mygo.NewSignal(""),
	}
}
func (m *InsertMenu) tiles() bool {
	return m.Tiles && m.query.Peek() == ""
}
func (m *InsertMenu) items() []InsertCommand {
	return choices(m.query.Peek(), m.Markdown, m.from > 0 || m.from < 0 && m.Text.Peek() != "", m.tiles())
}

// ButtonAction reports the preset chosen in the button submenu.
func (m *InsertMenu) ButtonAction() ButtonAction { return m.action }
func (m *InsertMenu) reset() {
	m.stopHover()
	m.keyboard = false
	m.action = OpenLink
	m.index.Set(-1)
	m.pick("")
}
func (m *InsertMenu) Add() {
	m.from = -1
	m.query.Set("")
	m.reset()
	m.open.Set(true)
}
func (m *InsertMenu) Typed() {
	if m.input.Composing() {
		return
	}
	text := []rune(m.Text.Peek())
	_, pos := m.input.TextSelection()
	pos = min(pos, len(text))
	start := pos - 1
	for start >= 0 && text[start] != '/' && text[start] != '／' && text[start] != '\n' && text[start] != ' ' && pos-start <= 40 {
		start--
	}
	if start < 0 || start >= len(text) || (text[start] != '/' && text[start] != '／') || start > 0 && (text[start-1] == '/' || text[start-1] == ':') {
		if m.open.Peek() {
			m.open.Set(false)
		}
		return
	}
	m.from, m.to = start, pos
	m.query.Set(string(text[start+1 : pos]))
	m.reset()
	m.open.Set(len(m.items()) > 0 || m.open.Peek())
}
func (m *InsertMenu) Key(k mygo.TextKey) bool {
	if !m.open.Peek() || m.input != nil && m.input.Composing() {
		return false
	}
	switch k.Key {
	case mygo.KeyEscape, mygo.KeyEnter, mygo.KeyTab, mygo.KeyUp, mygo.KeyDown, mygo.KeyLeft, mygo.KeyRight:
		m.stopHover()
		m.keyboard = true
	default:
		return false
	}
	list := m.items()
	if (k.Key == mygo.KeyLeft || k.Key == mygo.KeyEscape) && m.picking.Peek() != "" {
		m.pick("")
		return true
	}
	if k.Key == mygo.KeyEscape {
		m.open.Set(false)
		return true
	}
	if len(list) == 0 {
		if k.Key == mygo.KeyEnter {
			m.open.Set(false)
		}
		return false
	}
	i := min(m.index.Peek(), len(list)-1)
	if i < 0 && k.Key != mygo.KeyDown && k.Key != mygo.KeyRight {
		i = 0
	}
	if i >= 0 && m.picking.Peek() == "button" && m.subIndex.Peek() >= 0 {
		switch k.Key {
		case mygo.KeyDown, mygo.KeyUp:
			dir := 1
			if k.Key == mygo.KeyUp {
				dir = -1
			}
			m.subIndex.Set((m.subIndex.Peek() + dir + len(buttonTypes)) % len(buttonTypes))
			return true
		case mygo.KeyEnter, mygo.KeyTab:
			m.action = buttonTypes[m.subIndex.Peek()].action
			m.choose(list[i], 0, 0)
			return true
		}
	}
	switch k.Key {
	case mygo.KeyEnter, mygo.KeyTab:
		cmd := list[i]
		if cmd.Kind == "button" {
			m.index.Set(i)
			m.pick("button")
			m.subIndex.Set(0)
			return true
		}
		if cmd.Kind == "table" || cmd.Kind == "columns" {
			sz := m.size.Peek()
			if sz[1] == 0 {
				sz = [2]int{3, 3}
				if cmd.Kind == "columns" {
					sz = [2]int{1, 2}
				}
			}
			m.choose(cmd, sz[0], sz[1])
		} else {
			m.choose(cmd, 0, 0)
		}
		return true
	case mygo.KeyUp:
		i--
	case mygo.KeyDown:
		i++
	case mygo.KeyRight:
		if i >= 0 && list[i].Kind == "button" {
			m.pick("button")
			m.subIndex.Set(0)
			return true
		}
		if i >= 0 && (list[i].Kind == "table" || list[i].Kind == "columns") {
			m.pick(list[i].Kind)
			return true
		}
		i++
	case mygo.KeyLeft:
		i--
	default:
		return false
	}
	i = (i + len(list)) % len(list)
	m.index.Set(i)
	m.pick(hoverPicker(list[i].Kind, m.from < 0))
	return true
}
func hoverPicker(kind string, add bool) string {
	if kind == "button" || add && (kind == "table" || kind == "columns") {
		return kind
	}
	return ""
}
func (m *InsertMenu) pick(kind string) {
	m.subIndex.Set(-1)
	m.size.Set([2]int{})
	m.picking.Set(kind)
}
func (m *InsertMenu) choose(cmd InsertCommand, rows, cols int) {
	m.stopHover()
	below := m.from < 0 && m.Text.Peek() != ""
	if m.from >= 0 {
		text := []rune(m.Text.Peek())
		if m.to > len(text) {
			return
		}
		m.Text.Set(string(text[:m.from]) + string(text[m.to:]))
	}
	m.open.Set(false)
	m.Insert(cmd.Kind, rows, cols, below)
}
func (m *InsertMenu) Open() bool                       { return m.open.Get() }
func (m *InsertMenu) Bind(field *mygo.TextAreaElement) { m.input = field }
func (m *InsertMenu) Mount(anchor mygo.Element) {
	cur := theme.Bound()
	mygo.PopoverBase(anchor, m.open, func(panel mygo.Element) {
		if m.ReadOnly != nil {
			mygo.Watch(m.ReadOnly.Active, func(on, _ bool) {
				if on {
					m.open.Set(false)
				}
			})
		}
		theme.WithScope(cur, func() {
			panel.Label(locale.InsertBlock())
			insertSurface(panel)
			mygo.OnCleanup(m.stopHover)
			panel.Children(func() {
				mygo.DynamicOn(m.query.Get, func(q string) {
					list := &insertList{InsertMenu: m, active: mygo.NewSelector(m.index)}
					panel.OnHover(func(over bool) {
						if !over && !m.keyboard && m.picking.Peek() != "" {
							m.deferHover(insertSubDelay, list.leave)
						}
					})
					panel.OnPointerMove(func(x, y float32) {
						r := panel.Bounds()
						list.track(mygo.Point{X: r.X + x, Y: r.Y + y})
					})
					list.render(m.items(), m.tiles(), q == "")
				})
			})
		})
	}, mygo.Placement{Side: mygo.SideBottom, Align: s.Start, Offset: 4, EdgeMargin: 10})
}

// BelowItems uses the same content as the slash popover. The enclosing menu
// owns focus and dismissal, and a choice never consumes the anchor's text.
func (m *InsertMenu) BelowItems() []ui.MenuItem {
	return ui.MenuPanel(func(panel mygo.Element, parts *mygo.MenuParts) {
		insertSurface(panel)
		list := &insertList{InsertMenu: m, parts: parts}
		list.render(choices("", m.Markdown, true, m.Tiles), m.Tiles, true)
	})
}

func (m *insertList) render(items []InsertCommand, tiles, basic bool) {
	if tiles {
		m.tileList(items)
		return
	}
	m.scroll = mygo.NewScrollState()
	cur := theme.Bound()
	ui.ScrollArea(m.scroll, func() {
		if len(items) == 0 {
			mygo.Text(locale.NoMatchingBlocks()).Style(s.Padding(12), s.TextColor(s.Palette.TextMuted))
		}
		start := 0
		if basic {
			for start < len(items) && items[start].Group == 0 {
				start++
			}
			if start > 0 {
				m.groupLabel(locale.Text(sections[0]))
				m.grid(items[:start])
			}
		}
		for i := start; i < len(items); i++ {
			if i == start || items[i-1].Group != items[i].Group {
				m.groupLabel(locale.Text(sections[items[i].Group]))
			}
			m.option(i, items[i], false)
		}
	}, ui.ScrollAreaProps{AriaLabel: locale.InsertList(), ContainScroll: true,
		RadiusWhen:  func() float32 { return cur().Geo.ResolvedMenu().Radius },
		PaddingWhen: func() float32 { return cur().Geo.ResolvedMenu().Padding },
	}).Style(s.Width(func() s.Length { return s.Px(cur().Geo.ResolvedMenu().Width + m.scrollLane()) }), s.MaxHeight(351), s.MinHeight(44))
}

func (m *insertList) groupLabel(label string) {
	cur := theme.Bound()
	mygo.Box().Style(s.NoShrink(true), s.Justify(s.Center), s.Dynamic(func() s.Attr {
		g := cur().Geo.ResolvedMenu()
		return s.Of(s.Height(g.LabelHeight), s.PaddingX(g.PaddingX))
	})).Children(func() {
		mygo.Text(label).Style(s.Dynamic(func() s.Attr {
			t := cur()
			g := t.Geo.ResolvedMenu()
			return s.Of(s.FontSize(g.ShortcutSize), s.FixedLineHeight(g.LineHeight), s.TextColor(theme.Color(t.Colors.MutedForeground)))
		}), s.FontWeight(500))
	})
}
func (m *insertList) grid(items []InsertCommand) {
	ui.MenuIconGrid(func() {
		for i, item := range items {
			m.option(i, item, true)
		}
	})
}

func (m *insertList) tileList(items []InsertCommand) {
	for group, section := range tileGroups {
		has := false
		for _, it := range items {
			if it.Group == group {
				has = true
				break
			}
		}
		if !has {
			continue
		}
		mygo.Column().Style(s.Width(134), s.Padding(4)).Children(func() {
			m.groupLabel(locale.Text(section.title))
			for i, it := range items {
				if it.Group == group {
					m.option(i, it, false)
				}
			}
		})
	}
}
func (m *insertList) option(i int, opt InsertCommand, compact bool) {
	child := hoverPicker(opt.Kind, m.parts != nil || m.from < 0)
	var sub *mygo.MenuParts
	var btn mygo.Element
	if m.parts != nil && child != "" {
		sub = m.parts.Submenu()
		btn = sub.Trigger.HasPopup(mygo.PopupMenu)
	} else {
		btn = m.item()
	}
	active := btn.Focused
	if m.parts == nil {
		active = func() bool { return m.active.Is(i) }
	}
	insertItem(btn, opt.Label, compact, active).Key("slash-" + opt.Kind + fmt.Sprint(opt.Group))
	if compact {
		insertTip(btn, opt)
	}
	btn.Children(func() {
		ink := s.Hex(opt.color)
		if compact {
			ink = s.Color{}
		}
		glyph := insertIcon(opt.Glyph, compact, ink)
		if opt.Kind == "formula" {
			cur := theme.Bound()
			glyph.Style(s.TextColor(func() s.Color { return theme.Color(cur().Colors.PaperInk) }))
		}
		if !compact {
			insertLabel(opt.Label)
			if child != "" {
				insertIcon("chevron-right", false, s.Color{})
			}
		}
	})
	if m.parts != nil {
		if sub != nil {
			cur := theme.Bound()
			sub.Popup(func(panel mygo.Element) {
				theme.WithScope(cur, func() {
					panel.Label(opt.Label)
					insertSurface(panel)
					childList := &insertList{InsertMenu: m.InsertMenu, parts: sub}
					childList.picker(opt)
				})
			}, mygo.Placement{Side: mygo.SideRight, Align: s.Center, Offset: m.pickerOffset(), EdgeMargin: 8})
		} else {
			btn.OnClick(func() { m.choose(opt, 0, 0) })
		}
		return
	}
	pickable := opt.Kind == "table" || opt.Kind == "columns" || opt.Kind == "button"
	btn.OnHover(func(over bool) { m.hover(i, child, over) })
	btn.OnClick(func() {
		m.stopHover()
		if pickable {
			m.index.Set(i)
			m.pick(opt.Kind)
			return
		}
		m.choose(opt, 0, 0)
	})
	if pickable {
		m.submenu(btn, opt)
	}
	mygo.Watch(active, func(on, _ bool) {
		if on && m.keyboard {
			btn.ScrollIntoView(mygo.ScrollIntoViewOptions{NearestContainer: true})
		}
	})
}

func (m *insertList) item() mygo.Element {
	if m.parts != nil {
		return m.parts.Item()
	}
	return mygo.ButtonBase().KeepFocus()
}

func (m *insertList) choose(cmd InsertCommand, rows, cols int) {
	if m.parts != nil {
		m.Insert(cmd.Kind, rows, cols, true)
		return
	}
	m.InsertMenu.choose(cmd, rows, cols)
}

func (m *insertList) picker(opt InsertCommand) {
	if opt.Kind == "button" {
		m.buttonPicker(opt)
	} else {
		m.sizePicker(opt.Kind)
	}
}

func (m *insertList) sizePicker(kind string) {
	cur := theme.Bound()
	selection := m.size
	if m.parts != nil {
		selection = mygo.NewSignal([2]int{})
	}
	table := kind == "table"
	rows, cols, height := 9, 9, 24
	title := locale.InsertARichTextTable()
	if !table {
		rows, cols, height = 1, 5, 80
		title = locale.ChooseNumberOfColumns()
	}
	mygo.Column().Style(s.Width(284), s.Padding(8), s.Gap(6)).Children(func() {
		mygo.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.PaddingY(5), s.FontSize(func() float32 { return cur().Geo.ResolvedMenu().FontSize }), s.TextColor(s.Palette.TextMuted)).Children(func() {
			mygo.Text(title)
			mygo.Text(func() string {
				size := selection.Get()
				if size[1] == 0 {
					return ""
				}
				if table {
					return fmt.Sprintf("%d × %d", size[1], size[0])
				}
				return fmt.Sprint(size[1])
			})
		})
		for y := 1; y <= rows; y++ {
			mygo.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				for x := 1; x <= cols; x++ {
					label := locale.TableDimensions(y, x)
					if !table {
						label = locale.LayoutColumns(x)
					}
					btn := m.item().Label(label).Disabled(!table && x == 1).Style(s.Grow(1), s.Basis(0), s.Height(float32(height)), s.Radius(4), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface), s.When(func() bool { size := selection.Get(); return x <= size[1] && y <= size[0] }, s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent)))
					highlight := func(in bool) {
						if in {
							selection.Set([2]int{y, x})
						}
					}
					if m.parts != nil {
						btn.OnFocus(highlight)
					} else {
						btn.OnHover(highlight)
					}
					btn.OnClick(func() { m.choose(InsertCommand{Kind: kind}, y, x) })
				}
			})
		}
	})
}

// Offset is the rune position of the slash after removing the query.
func (m *InsertMenu) Offset() int { return max(0, m.from) }
