package workspace

import (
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
func Header(c *mygo.Context, title string, props ...HeaderProps) mygo.Element {
	bar := mygo.Row(c).Direction(mygo.LeftToRight).FillWidth().MinWidth(0).Height(HeaderHeight).Shrink(0).
		AlignItems(mygo.Center).DragWindow().Role(mygo.RoleGroup).Label("工作区顶栏")
	if !bar.Valid() {
		return bar
	}
	var p HeaderProps
	if len(props) > 0 {
		p = props[0]
	}
	if p.ViewIcon == "" {
		p.ViewIcon = "view-grid"
	}
	// Window control insets are measured from physical window edges.
	bar.Padding(0, max((HeaderHeight-headerActionSize)/2, c.TitleBar().Right), 0, max(18, p.LeftInset))
	return bar.Children(func() {
		if p.Leading != nil {
			mygo.Row(c).Shrink(0).AlignItems(mygo.Center).MarginEnd(12).Children(p.Leading)
		}
		headerBreadcrumbs(c, p.Parent, title, p.OnParent)
		mygo.Row(c.Key("actions")).Height(headerActionSize).Shrink(0).Gap(2).AlignItems(mygo.Center).Children(func() {
			menu := func(label string, glyph icon.Name, items []ui.MenuItem) {
				b := ui.Menu(c, nil, label, items, ui.MenuProps{Icon: glyph, IconOnly: true, AlignEnd: true})
				b.Size(headerActionSize, headerActionSize)
				ui.Tooltip(c, b, label)
			}
			menu("新建", "plus", p.New)
			menu("显示", p.ViewIcon, p.Display)
			search := ui.IconButton(c, "search", "搜索", ui.ButtonProps{
				Variant: ui.ButtonGhost, Size: ui.SizeSM, Disabled: p.OnSearch == nil,
			}).Size(headerActionSize, headerActionSize)
			ui.Tooltip(c, search, "搜索")
			if p.OnSearch != nil && search.Clicked() {
				p.OnSearch()
			}
			menu("更多", "ellipsis", p.More)
		})
	})
}

func headerBreadcrumbs(c *mygo.Context, parent, title string, onParent func()) {
	colors := &theme.Current(c).Colors
	page, muted := theme.Color(colors.Foreground), theme.Color(colors.MutedForeground)
	mygo.Row(c.Key("path")).Grow(1).MinWidth(0).ClipX().MarginEnd(16).AlignItems(mygo.Center).
		Role(mygo.RoleNavigation).Label("路径").FontSize(14).FixedLineHeight(20).Children(func() {
		// Quiet centers the capital height on the window lights. With 14pt
		// system text in a 20pt line the native ink needs a half-point lift.
		text := func(s string, ink mygo.Color) mygo.Element {
			return mygo.Text(c, s).MinWidth(0).SingleLine().TextColor(ink).Top(-0.5)
		}
		if parent != "" {
			link := mygo.ButtonBase(c).Role(mygo.RoleLink).Label(parent).Height(headerActionSize).Shrink(1).
				MinWidth(0).MaxWidth(220).MaxWidthPercent(50).PaddingX(4).Radius(6).Disabled(onParent == nil)
			ink := muted
			if onParent != nil {
				link.Cursor(mygo.CursorPointer)
				if link.Hovered() {
					ink = page
				}
				if link.Clicked() {
					onParent()
				}
			}
			link.Children(func() { text(parent, ink) })
			icon.Glyph(c, "chevron-right", 12, muted).MarginX(3).Shrink(0).AccessHidden(true)
		}
		text(title, page).PaddingX(4).Current(mygo.CurrentPage)
	})
}
