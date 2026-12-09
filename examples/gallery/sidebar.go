package main

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/folder"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/workspace"
)

// Sidebar row IDs. Sections and stories keep their own IDs. Library folders
// and documents have separate ID namespaces, so each gets its own prefix;
// the bare folder prefix is 我的文档 itself. A pin repeats its target's ID.
const (
	libFolder = "lib-folder/"
	libDoc    = "lib-doc/"
	pinPrefix = "pin/"
	pinsID    = "pins"
)

// Quiet's sidebar geometry: 268 to 800 points wide, leaving 540 for the page.
const (
	sideMin, sideMax = 268, 800
	sideMinContent   = 540
)

func rowOf(item folder.Item) string {
	if item.IsFolder {
		return libFolder + item.ID
	}
	return libDoc + item.ID
}

// libraryItem resolves a library row. The root folder is the zero folder Item.
func (g *gallery) libraryItem(row string) (folder.Item, bool) {
	lib := &g.library.library
	if id, ok := strings.CutPrefix(row, libFolder); ok {
		f, _ := lib.LookupFolder(id)
		return folder.Item{ID: id, IsFolder: true}, id == "" || f != nil
	}
	if id, ok := strings.CutPrefix(row, libDoc); ok {
		return folder.Item{ID: id}, lib.LookupDocument(id) != nil
	}
	return folder.Item{}, false
}

func (g *gallery) rowTitle(row string) string {
	row = strings.TrimPrefix(row, pinPrefix)
	item, ok := g.libraryItem(row)
	switch {
	case !ok:
		return g.title(row)
	case item.IsFolder:
		return g.library.folderTitle(item.ID)
	default:
		return g.library.library.LookupDocument(item.ID).Title
	}
}

func (g *gallery) rowGlyph(row string) icon.Name {
	item, ok := g.libraryItem(row)
	switch {
	case !ok:
		return storyGlyph(row)
	case item.IsFolder:
		return "folder"
	}
	return g.library.documentGlyph(item.ID)
}

// selectedRow is the row that opened the current route, or the row that
// shows its page when it came from elsewhere.
func (g *gallery) selectedRow() string {
	r := g.route()
	if _, ok := g.rowEntry(r.row); ok {
		return r.row
	}
	if r.pageID == homeID {
		return libFolder + r.folderID
	}
	return r.pageID
}

func (g *gallery) rowEntry(row string) (string, bool) {
	if row == "" {
		return "", false
	}
	target := strings.TrimPrefix(row, pinPrefix)
	if target != row && !slices.Contains(g.pinned, target) {
		return "", false
	}
	if _, ok := g.libraryItem(target); ok {
		return target, true
	}
	_, story := g.byID[target]
	return target, story || g.section(target) != nil
}

func (g *gallery) sidebarTree() []workspace.Entry {
	var rows []workspace.Entry
	if len(g.pinned) != 0 {
		pins := workspace.Entry{ID: pinsID, Title: "置顶", Children: []workspace.Entry{}}
		for _, id := range g.pinned {
			pins.Children = append(pins.Children, workspace.Entry{ID: pinPrefix + id, Title: g.rowTitle(id), Icon: g.rowGlyph(id)})
		}
		rows = append(rows, pins)
	}
	rows = append(rows, workspace.Entry{ID: libFolder, Title: "我的文档", Children: g.libraryRows("")})
	for _, s := range g.groups {
		group := workspace.Entry{ID: s.id, Title: s.name, Children: []workspace.Entry{}}
		for _, page := range s.pages {
			group.Children = append(group.Children, workspace.Entry{ID: page.ID, Title: page.title(), Icon: storyGlyph(page.ID)})
		}
		rows = append(rows, group)
	}
	return rows
}

func (g *gallery) libraryRows(parent string) []workspace.Entry {
	rows := []workspace.Entry{}
	for _, item := range g.library.library.Items(parent) {
		row := workspace.Entry{ID: rowOf(item), Title: g.rowTitle(rowOf(item)), Icon: g.rowGlyph(rowOf(item))}
		if item.IsFolder {
			row.Children = g.libraryRows(item.ID)
		}
		rows = append(rows, row)
	}
	return rows
}

func (g *gallery) navigation() mygo.Element {
	c := mygo.Current()
	for _, open := range []string{pinsID, libFolder} {
		if _, initialized := g.expanded[open]; !initialized {
			g.expanded[open] = true
		}
	}
	return workspace.SidebarFunc(
		func() []workspace.Entry {
			g.treeRevSig.Get()
			return g.sidebarTree()
		},
		func() workspace.SidebarProps {
			g.treeRevSig.Get()
			return workspace.SidebarProps{
				Selected: g.selectedRow(),
				Expanded: g.expanded,
				OnSelect: func(id string) { g.openRow(id, c.Now()) },
				OnMove:   g.moveRow,
				Menu:     func(e workspace.Entry) []ui.MenuItem { return g.rowMenu(e.ID) },
				New: func(e workspace.Entry) []ui.MenuItem {
					if item, ok := g.libraryItem(e.ID); ok && item.IsFolder {
						return g.createItems(item.ID)
					}
					return nil
				},
				Renaming: g.renamingRow,
				OnRename: func(row, title string, commit bool) { g.finishRename(row, title, commit, c.Now()) },
			}
		},
	).Style(style.Grow(1), style.MinHeight(0)).Label("组件库目录")
}

func (g *gallery) openRow(row string, now time.Time) {
	target := strings.TrimPrefix(row, pinPrefix)
	if target == pinsID {
		return
	}
	if item, ok := g.libraryItem(target); ok {
		g.openItemAt(&g.library, item, now, row)
		return
	}
	if _, ok := g.byID[target]; ok || g.section(target) != nil {
		g.navigate(galleryRoute{pageID: target, folderID: g.routePeek().folderID, row: row})
	}
}

// moveRow commits a sidebar drop: library items move within 我的文档 and
// pins reorder among themselves.
func (g *gallery) moveRow(id, parent, before string) bool {
	if target, ok := strings.CutPrefix(id, pinPrefix); ok {
		if parent != pinsID {
			return false
		}
		from := slices.Index(g.pinned, target)
		pins := slices.Delete(slices.Clone(g.pinned), from, from+1)
		at := len(pins)
		if b, ok := strings.CutPrefix(before, pinPrefix); ok {
			at = slices.Index(pins, b)
		}
		g.pinned = slices.Insert(pins, max(0, at), target)
		g.bumpTree()
		return true
	}
	item, ok := g.libraryItem(id)
	dest, inside := g.libraryItem(parent)
	if !ok || !inside || !dest.IsFolder {
		return false
	}
	var next folder.Item
	if before != "" {
		if next, ok = g.libraryItem(before); !ok {
			return false
		}
	}
	if !g.library.library.Place(item, dest.ID, next) {
		return false
	}
	g.bumpLibrary()
	return true
}

func (g *gallery) togglePin(row string) {
	if i := slices.Index(g.pinned, row); i >= 0 {
		g.pinned = slices.Delete(g.pinned, i, i+1)
	} else {
		g.pinned = append(g.pinned, row)
	}
	g.bumpTree()
}

func (g *gallery) pinItem(row string) ui.MenuItem {
	if slices.Contains(g.pinned, row) {
		return ui.MenuItem{Label: "从“置顶”移除", Icon: "pin-off", OnSelect: func() { g.togglePin(row) }}
	}
	return ui.MenuItem{Label: "添加到“置顶”", Icon: "pin", OnSelect: func() { g.togglePin(row) }}
}

func (g *gallery) windowItem(row string) ui.MenuItem {
	return ui.MenuItem{Label: "在新窗口中打开", Icon: "copy", Disabled: g.openWindow == nil, OnSelect: func() { g.openWindow(row) }}
}

// revealItem stands in for Quiet's 在访达中显示. The library lives in memory,
// so there is no file to reveal.
var revealItem = ui.MenuItem{Label: "在访达中显示", Icon: "folder", Disabled: true}

// rowMenu is the row's "…" and secondary-click menu, after Quiet's row,
// folder and top-level folder menus.
func (g *gallery) rowMenu(row string) []ui.MenuItem {
	target := strings.TrimPrefix(row, pinPrefix)
	item, ok := g.libraryItem(target)
	switch {
	case target == pinsID || g.section(target) != nil:
		return nil
	case !ok:
		return []ui.MenuItem{g.windowItem(target), g.pinItem(target)}
	case item.IsFolder && item.ID == "":
		return []ui.MenuItem{g.windowItem(target), revealItem}
	case item.IsFolder:
		return g.folderMenu(row, item)
	}
	return g.documentMenu(row, item)
}

func (g *gallery) folderMenu(row string, item folder.Item) []ui.MenuItem {
	c := mygo.Current()
	s := &g.library
	return []ui.MenuItem{
		g.windowItem(rowOf(item)),
		{Label: "重命名", Icon: "pen-line", OnSelect: func() { g.startRename(row, item) }},
		{Label: "创建副本", Icon: "copy", OnSelect: func() { s.duplicate(item, c.Now()); g.bumpLibrary() }},
		{Label: "移动到", Icon: "folder-input", OnSelect: func() { g.askMove(item) }},
		revealItem,
		{Label: "删除", Icon: "bin", OnSelect: func() { g.askDelete(item) }},
	}
}

func (g *gallery) documentMenu(row string, item folder.Item) []ui.MenuItem {
	c := mygo.Current()
	s := &g.library
	return []ui.MenuItem{
		g.windowItem(rowOf(item)),
		{Label: "创建副本", Icon: "copy", OnSelect: func() { s.duplicate(item, c.Now()); g.bumpLibrary() }},
		{Label: "移动到", Icon: "folder-input", OnSelect: func() { g.askMove(item) }},
		revealItem,
		g.pinItem(rowOf(item)),
		{Kind: ui.MenuSeparator},
		{Label: "下载", Icon: "export", Children: []ui.MenuItem{
			{Label: "PDF", Disabled: true},
			{Label: "Markdown", Disabled: g.files == nil, OnSelect: func() { g.downloadMarkdown(item.ID) }},
		}},
		{Label: "重命名", Icon: "pen-line", OnSelect: func() { g.startRename(row, item) }},
		{Kind: ui.MenuSeparator},
		{Label: "删除", Icon: "bin", Destructive: true, OnSelect: func() { g.askDelete(item) }},
	}
}

// sideHeader holds Quiet's two actions at the sidebar's end, clear of the
// window controls: 添加文件夹, then the toggle that hides the sidebar.
func (g *gallery) sideHeader() {
	c := mygo.Current()
	titleBar := c.TitleBar()
	mygo.Row().Style(
		style.Height(workspace.HeaderHeight),
		style.Width(style.Fill),
		style.NoShrink(true),
		style.Padding(func() style.Edges {
			return style.Pad(0, sidebarInset+4, 0, max(18, titleBar.Get().Left+6))
		}),
		style.Margin(0, 0, -4, 0),
		style.Align(style.Center),
		style.Justify(style.End),
		style.Gap(2),
	).DragWindow().Children(func() {
		add := ui.IconButton("folder-plus", "添加文件夹").Style(style.Width(32), style.Height(32), style.AlignSelf(style.Center))
		ui.Tooltip(add, "添加文件夹")
		add.OnClick(func() { g.askFolder("") })
		hide := ui.IconButton("sidebar", "收起侧栏").Style(style.Width(32), style.Height(32), style.AlignSelf(style.Center))
		ui.Tooltip(hide, "收起侧栏")
		hide.OnClick(func() { g.setSideHidden(true) })
	})
}

// sidebarInset is the sidebar's 14-point side margin, shared with its rows.
const sidebarInset = 14

// sideFooter is Quiet's single footer row. In 设置 the same spot reads 返回.
func (g *gallery) sideFooter() {
	getTheme := theme.Bound()
	inSettings := func() bool { return g.current() == settingsID }
	labelFn := func() string {
		if inSettings() {
			return "返回"
		}
		return "设置"
	}
	mygo.Column().Style(style.NoShrink(true), style.Padding(6, sidebarInset, 10)).Children(func() {
		hovered := mygo.NewSignal(false)
		row := mygo.ButtonBase().Key("footer").Label(labelFn).Style(
			style.Width(style.Fill),
			style.Justify(style.Start),
			style.Height(30),
			style.PaddingStart(6),
			style.PaddingEnd(4),
			style.Radius(9),
			style.Align(style.Center),
			style.Background(func() style.Color {
				if hovered.Get() {
					return theme.Color(getTheme().Colors.Foreground).Alpha(.045)
				}
				return style.Transparent
			}),
		)
		row.OnHover(hovered.Set)
		row.Children(func() {
			mygo.Box().Style(style.Width(20), style.Height(20), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.MarginEnd(9)).Children(func() {
				mygo.Show(inSettings, func() {
					icon.Glyph("arrow-left", 18, style.Transparent).Style(
						style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
					)
				}, func() {
					icon.Glyph("settings-gear", 18, style.Transparent).Style(
						style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
					)
				})
			})
			mygo.Text(labelFn).Style(
				style.FontSize(13),
				style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.Foreground).Alpha(.85) }),
			)
		})
		row.OnClick(func() {
			if g.currentPeek() == settingsID {
				g.travel(-1)
			} else {
				g.open(settingsID)
			}
		})
	})
}

// sideResizer is a 15-point strip straddling the sidebar's edge. Only the
// cursor changes at rest; a line shows while it is hovered or dragged.
func (g *gallery) sideResizer(winSize mygo.Reader[mygo.Size]) {
	getTheme := theme.Bound()
	hovered := mygo.NewSignal(false)
	dragging := mygo.NewSignal(false)
	var lastWinX float32

	edge := mygo.Box().Key("sidebar-resize").Style(
		style.Position(style.Absolute),
		style.Top(0),
		style.Bottom(0),
		style.Left(func() float32 { return clampSide(g.sideWidthSig.Get(), winSize.Get().Width) - 6 }),
		style.Width(15),
		style.Cursor(style.CursorResizeEW),
	).AccessHidden(true)
	edge.OnHover(hovered.Set)
	edge.OnPointer(func(ev mygo.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case mygo.PointerPress:
			dragging.Set(true)
			lastWinX = ev.Window.X
		case mygo.PointerMove:
			if !dragging.Peek() {
				return
			}
			dx := ev.Window.X - lastWinX
			lastWinX = ev.Window.X
			g.setSideWidth(clampSide(g.sideWidthSig.Peek()+dx, winSize.Peek().Width))
		case mygo.PointerRelease, mygo.PointerCancel:
			dragging.Set(false)
		}
	})
	edge.Children(func() {
		mygo.Show(func() bool { return dragging.Get() || hovered.Get() }, func() {
			mygo.Box().Style(
				style.Position(style.Absolute),
				style.Top(0),
				style.Bottom(0),
				style.Left(5),
				style.Width(2),
				style.Radius(1),
				style.Background(func() style.Color { return theme.Color(getTheme().Colors.Primary) }),
			)
		})
	})
}

func clampSide(w, window float32) float32 {
	return max(sideMin, min(w, min(sideMax, window-sideMinContent)))
}

// settings is the page behind the footer row: the gallery's display options.
func (g *gallery) settings() {
	getTheme := theme.Bound()
	mygo.Column().Key(settingsID).Style(style.Width(style.Fill), style.Gap(20), style.Padding(20, 24, 36)).Children(func() {
		mygo.Text("设置").Style(style.FontSize(26), style.FontWeight(600), style.FixedLineHeight(34)).Role(mygo.RoleHeading).Level(1)
		option := func(label string, selected *mygo.Signal[int], segments []ui.Segment, onChange func(int)) {
			mygo.Column().Key(label).Style(style.Gap(8)).Children(func() {
				mygo.Text(label).Style(
					style.FontSize(func() float32 { return getTheme().Geo.Caption }),
					style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
				)
				ui.Segmented(selected, segments, ui.ControlProps{AriaLabel: label}).OnChange(func() {
					onChange(selected.Peek())
				})
			})
		}
		lookIndex := func(m appearance) int {
			return max(0, slices.IndexFunc(looks, func(l look) bool { return l.mode == m }))
		}
		lookIdx := mygo.NewSignal(lookIndex(g.lookSig.Peek()))
		mygo.Watch(g.lookSig.Get, func(m, _ appearance) { lookIdx.Set(lookIndex(m)) })
		var lookSegments []ui.Segment
		for _, l := range looks {
			lookSegments = append(lookSegments, ui.Segment{Label: l.label})
		}
		option("外观", lookIdx, lookSegments, func(i int) {
			g.appearance(looks[i].mode)
		})

		codeIndex := func(craft bool) int {
			if craft {
				return 1
			}
			return 0
		}
		codeIdx := mygo.NewSignal(codeIndex(g.craftCodeBlocksSig.Peek()))
		mygo.Watch(g.craftCodeBlocksSig.Get, func(craft, _ bool) { codeIdx.Set(codeIndex(craft)) })
		option("代码块样式", codeIdx, []ui.Segment{{Label: "飞书"}, {Label: "Craft"}}, func(i int) {
			g.setCraftCodeBlocks(i == 1)
		})
	})
}
