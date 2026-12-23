package workspace

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

// Tab describes an open page. ID must be unique within its window.
type Tab struct {
	ID, Title string
	Icon      icon.Name
}
type TabStripProps struct {
	OnSelect, OnClose func(int)
	OnMove            func(from, to int)
	OnNew             func()
	LeftInset         func() float32
}

// TabStrip delegates keyboard selection, movement and closing to TabsBase.
// A move uses the insertion index before removal, as accepted by mygo.MoveItems.
func TabStrip(selected *mygo.Signal[int], items func() []Tab, p TabStripProps) mygo.Element {
	if selected == nil {
		selected = mygo.NewSignal(0)
	}
	if items == nil {
		items = func() []Tab { return nil }
	}
	cur := theme.Bound()
	row := mygo.Row().Style(s.Width(s.Fill), s.Height(HeaderHeight), s.NoShrink(true), s.Align(s.Center), s.PaddingX(8), s.Background(func() s.Color { return theme.Color(cur().Colors.Muted) })).DragWindow()
	if p.LeftInset != nil {
		row.Style(s.PaddingStart(p.LeftInset))
	}
	return row.Children(func() {
		tabs := mygo.TabsBase(selected)
		if p.OnMove != nil {
			tabs.Reorder(p.OnMove)
		}
		if p.OnClose != nil {
			tabs.OnClose(p.OnClose)
		}
		tabs.List.Label("标签页").Style(s.Direction(s.Horizontal), s.MinWidth(0), s.Height(s.Fill), s.PaddingTop(8), s.Gap(2), s.Overflow(s.ScrollX)).Scrollbars(false)
		if p.OnSelect != nil {
			tabs.List.OnChange(func() { p.OnSelect(selected.Peek()) })
		}
		tabs.List.Children(func() {
			mygo.For(items, func(t Tab) Tab { return t }, func(item Tab) {
				tab := tabs.Tab().Label(item.Title).Style(s.Width(218), s.MinWidth(132), s.Height(40), s.Radius(10, 10, 0, 0), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7), s.Padding(0, 6, 6, 12), s.Dynamic(func() s.Attr {
					colors := cur().Colors
					return s.Of(s.TextColor(theme.Color(colors.MutedForeground)), s.Hover(s.Background(theme.Color(colors.ControlHover))), s.Checked(s.Background(theme.Color(colors.Background)), s.TextColor(theme.Color(colors.Foreground))))
				}), mygo.Animate(&mygo.Transition{Animation: mygo.Snappy, Position: true, Colors: true}))
				tab.Children(func() {
					if item.Icon != "" {
						icon.Glyph(item.Icon, 16, s.Color{})
					}
					mygo.Text(item.Title).Style(s.FontSize(13), s.SingleLine(true), s.MinWidth(0), s.Grow(1))
					if p.OnClose != nil {
						tabs.CloseButton().Style(s.Width(22), s.Height(22), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() { icon.Glyph("x", 14, s.Color{}) })
					}
				})
				mygo.Watch(func() bool {
					i := selected.Get()
					list := items()
					return i >= 0 && i < len(list) && list[i].ID == item.ID
				}, func(yes, _ bool) {
					if yes {
						tab.ScrollIntoView(mygo.ScrollIntoViewOptions{NearestContainer: true})
					}
				})
			})
		})
		if p.OnNew != nil {
			ui.IconButton("plus", "新建标签页").Style(s.AlignSelf(s.Center)).OnClick(p.OnNew)
		}
	})
}
