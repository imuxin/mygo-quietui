package workspace

import (
	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

// HeaderHeight is the height of a document pane's ordinary title bar in points.
const HeaderHeight = 48

const headerActionSize = 32

// HeaderProps supplies the breadcrumb and actions for one document pane.
// Leading builds optional controls to the left of the path. Set LeftInset to
// the native left inset when the window controls overlap this pane. The header
// keeps 18 points before the path and 8 after the actions, with extra
// clearance for native window controls. ViewIcon defaults to the grid glyph.
// Empty menus and absent navigation or search callbacks disable their controls.
type HeaderProps struct {
	Parent             string
	OnParent           func()
	Leading            func()
	LeftInset          float32
	ViewIcon           icon.Name
	New, Display, More []ui.MenuItem
	OnSearch           func()
}

// Header draws the top row of a document pane. Mount it before the pane's
// scrolling content. The title and free space drag the window. The native
// links, buttons and menus take their own pointer and keyboard input.
func Header(title string, props ...HeaderProps) mygo.Element {
	c := mygo.Current()
	if c == nil {
		return mygo.Element{}
	}
	var p HeaderProps
	if len(props) > 0 {
		p = props[0]
	}
	if p.ViewIcon == "" {
		p.ViewIcon = "view-grid"
	}
	titleBar := c.TitleBar()
	leftInset := max(float32(18), p.LeftInset)
	// Window control insets are measured from physical window edges.
	bar := mygo.Row().Direction(mygo.LeftToRight).Style(
		style.Width(style.Fill),
		style.MinWidth(0),
		style.Height(HeaderHeight),
		style.NoShrink(true),
		style.Align(style.Center),
		style.Padding(func() style.Edges {
			return style.Pad(0, max(float32(HeaderHeight-headerActionSize)/2, titleBar.Get().Right), 0, leftInset)
		}),
	).DragWindow().Role(mygo.RoleGroup).Label("工作区顶栏")
	if !bar.Valid() {
		return bar
	}
	return bar.Children(func() {
		if p.Leading != nil {
			mygo.Row().Style(style.NoShrink(true), style.Align(style.Center), style.MarginEnd(12)).Children(p.Leading)
		}
		headerBreadcrumbs(p.Parent, title, p.OnParent)
		mygo.Row().Key("actions").Style(style.Height(headerActionSize), style.NoShrink(true), style.Gap(2), style.Align(style.Center)).Children(func() {
			menu := func(label string, glyph icon.Name, items []ui.MenuItem) {
				b := ui.Menu(nil, label, items, ui.MenuProps{Icon: glyph, IconOnly: true, AlignEnd: true})
				b.Style(style.Width(headerActionSize), style.Height(headerActionSize))
				ui.Tooltip(b, label)
			}
			menu("新建", "plus", p.New)
			menu("显示", p.ViewIcon, p.Display)
			search := ui.IconButton("search", "搜索", ui.ButtonProps{
				Variant: ui.ButtonGhost, Size: ui.SizeSM, Disabled: p.OnSearch == nil,
			}).Style(style.Width(headerActionSize), style.Height(headerActionSize))
			if p.OnSearch != nil {
				search.OnClick(p.OnSearch)
			}
			ui.Tooltip(search, "搜索")
			menu("更多", "ellipsis", p.More)
		})
	})
}

func headerBreadcrumbs(parent, title string, onParent func()) {
	getTheme := theme.Bound()
	mygo.Row().Key("path").Style(
		style.Grow(1),
		style.MinWidth(0),
		style.Overflow(style.ClipX),
		style.MarginEnd(16),
		style.Align(style.Center),
		style.FontSize(14),
		style.FixedLineHeight(20),
	).Role(mygo.RoleNavigation).Label("路径").Children(func() {
		// Quiet centers the capital height on the window lights. With 14pt
		// system text in a 20pt line the native ink needs a half-point lift.
		text := func(s string, ink func() style.Color) mygo.Element {
			return mygo.Text(s).Style(style.MinWidth(0), style.SingleLine(true), style.TextColor(ink), style.Top(-0.5))
		}
		if parent != "" {
			attrs := []style.Attr{
				style.Height(headerActionSize),
				style.Shrink(1),
				style.MinWidth(0),
				style.MaxWidth(style.Percent(50)),
				style.Padding(0, 4, 0, 4),
				style.Radius(6),
				style.Dynamic(func() style.Attr {
					colors := &getTheme().Colors
					if onParent != nil {
						return style.Of(
							style.TextColor(theme.Color(colors.MutedForeground)),
							style.Hover(style.TextColor(theme.Color(colors.Foreground))),
						)
					}
					return style.TextColor(theme.Color(colors.MutedForeground))
				}),
			}
			if onParent != nil {
				attrs = append(attrs, style.Cursor(style.CursorPointer))
			}
			link := mygo.ButtonBase().Role(mygo.RoleLink).Label(parent).Style(attrs...).Disabled(onParent == nil)
			if onParent != nil {
				link.OnClick(onParent)
			}
			link.Children(func() {
				mygo.Text(parent).Style(style.MinWidth(0), style.SingleLine(true), style.Top(-0.5))
			})
			icon.Glyph("chevron-right", 12, style.Transparent).
				Style(
					style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
					style.MarginX(3),
					style.NoShrink(true),
				).AccessHidden(true)
		}
		text(title, func() style.Color { return theme.Color(getTheme().Colors.Foreground) }).
			Style(style.PaddingX(4)).Current(mygo.CurrentPage)
	})
}
