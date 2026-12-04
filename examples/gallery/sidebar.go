package main

import (
	"slices"
	"strings"
	"time"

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

func (g *gallery) navigation(c *mygo.Context) mygo.Element {
	for _, open := range []string{pinsID, libFolder} {
		if _, initialized := g.expanded[open]; !initialized {
			g.expanded[open] = true
		}
	}
	return workspace.Sidebar(c, g.sidebarTree(), workspace.SidebarProps{
		Selected: g.selectedRow(), Expanded: g.expanded, OnSelect: func(id string) { g.openRow(id, c.Now()) }, OnMove: g.moveRow,
		Menu: func(e workspace.Entry) []ui.MenuItem { return g.rowMenu(c, e.ID) },
		New: func(e workspace.Entry) []ui.MenuItem {
			if item, ok := g.libraryItem(e.ID); ok && item.IsFolder {
				return g.createItems(c, item.ID)
			}
			return nil
		},
		Renaming: g.renamingRow,
		OnRename: func(row, title string, commit bool) { g.finishRename(row, title, commit, c.Now()) },
	}).Grow(1).MinHeight(0).Label("组件库目录")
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
		g.navigate(galleryRoute{pageID: target, folderID: g.route().folderID, row: row})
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
	return g.library.library.Place(item, dest.ID, next)
}

func (g *gallery) togglePin(row string) {
	if i := slices.Index(g.pinned, row); i >= 0 {
		g.pinned = slices.Delete(g.pinned, i, i+1)
	} else {
		g.pinned = append(g.pinned, row)
	}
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
func (g *gallery) rowMenu(c *mygo.Context, row string) []ui.MenuItem {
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
		return g.folderMenu(c, row, item)
	}
	return g.documentMenu(c, row, item)
}

func (g *gallery) folderMenu(c *mygo.Context, row string, item folder.Item) []ui.MenuItem {
	s := &g.library
	return []ui.MenuItem{
		g.windowItem(rowOf(item)),
		{Label: "重命名", Icon: "pen-line", OnSelect: func() { g.startRename(row, item) }},
		{Label: "创建副本", Icon: "copy", OnSelect: func() { s.duplicate(item, c.Now()) }},
		{Label: "移动到", Icon: "folder-input", OnSelect: func() { g.askMove(item) }},
		revealItem,
		{Label: "删除", Icon: "bin", OnSelect: func() { g.deleting = &item }},
	}
}

func (g *gallery) documentMenu(c *mygo.Context, row string, item folder.Item) []ui.MenuItem {
	s := &g.library
	return []ui.MenuItem{
		g.windowItem(rowOf(item)),
		{Label: "创建副本", Icon: "copy", OnSelect: func() { s.duplicate(item, c.Now()) }},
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
		{Label: "删除", Icon: "bin", Destructive: true, OnSelect: func() { g.deleting = &item }},
	}
}

// sideHeader holds Quiet's two actions at the sidebar's end, clear of the
// window controls: 添加文件夹, then the toggle that hides the sidebar.
func (g *gallery) sideHeader(c *mygo.Context) {
	mygo.Row(c).Height(workspace.HeaderHeight).FillWidth().Shrink(0).Padding(0, sidebarInset+4, 0, max(18, c.TitleBar().Left+6)).
		Margin(0, 0, -4, 0).AlignItems(mygo.Center).Justify(mygo.End).Gap(2).DragWindow().Children(func() {
		add := ui.IconButton(c, "folder-plus", "添加文件夹").Size(32, 32).AlignSelf(mygo.Center)
		ui.Tooltip(c, add, "添加文件夹")
		if add.Clicked() {
			g.askFolder("")
		}
		hide := ui.IconButton(c, "sidebar", "收起侧栏").Size(32, 32).AlignSelf(mygo.Center)
		ui.Tooltip(c, hide, "收起侧栏")
		if hide.Clicked() {
			g.sideHidden = true
		}
	})
}

// sidebarInset is the sidebar's 14-point side margin, shared with its rows.
const sidebarInset = 14

// sideFooter is Quiet's single footer row. In 设置 the same spot reads 返回.
func (g *gallery) sideFooter(c *mygo.Context) {
	t := theme.Current(c)
	label, glyph := "设置", icon.Name("settings-gear")
	if g.current() == settingsID {
		label, glyph = "返回", "arrow-left"
	}
	mygo.Column(c).Shrink(0).Padding(6, sidebarInset, 10).Children(func() {
		row := mygo.ButtonBase(c.Key("footer")).Label(label).FillWidth().Justify(mygo.Start).Height(30).PaddingStart(6).PaddingEnd(4).Radius(9).AlignItems(mygo.Center)
		if row.Hovered() {
			row.Background(theme.Color(t.Colors.Foreground).Alpha(.045))
		}
		row.Children(func() {
			mygo.Box(c).Size(20, 20).Shrink(0).Center().MarginEnd(9).Children(func() {
				icon.Glyph(c, glyph, 18, theme.Color(t.Colors.MutedForeground))
			})
			mygo.Text(c, label).FontSize(13).TextColor(theme.Color(t.Colors.Foreground).Alpha(.85))
		})
		if row.Clicked() {
			if g.current() == settingsID {
				g.travel(-1)
			} else {
				g.open(settingsID)
			}
		}
	})
}

// sideResizer is a 15-point strip straddling the sidebar's edge. Only the
// cursor changes at rest; a line shows while it is hovered or dragged.
func (g *gallery) sideResizer(c *mygo.Context, window float32) {
	t := theme.Current(c)
	edge := mygo.Box(c.Key("sidebar-resize")).Absolute().Top(0).Bottom(0).Left(g.sideWidth - 6).Width(15).
		Cursor(mygo.CursorResizeEW).AccessHidden(true)
	dx, _, dragging := edge.Dragged()
	if dragging {
		g.sideWidth = clampSide(g.sideWidth+dx, window)
	}
	if dragging || edge.Hovered() {
		edge.Children(func() {
			mygo.Box(c).Absolute().Top(0).Bottom(0).Left(5).Width(2).Radius(1).Background(theme.Color(t.Colors.Primary))
		})
	}
}

func clampSide(w, window float32) float32 {
	return max(sideMin, min(w, min(sideMax, window-sideMinContent)))
}

// settings is the page behind the footer row: the gallery's display options.
func (g *gallery) settings(c *mygo.Context) {
	t := theme.Current(c)
	mygo.Column(c.Key(settingsID)).FillWidth().Padding(20, 24, 36).Gap(20).Children(func() {
		mygo.Text(c, "设置").FontSize(26).FontWeight(600).FixedLineHeight(34).Role(mygo.RoleHeading).Level(1)
		option := func(label string, selected *int, segments []ui.Segment) bool {
			changed := false
			mygo.Column(c.Key(label)).Gap(8).Children(func() {
				mygo.Text(c, label).FontSize(t.Geo.Caption).TextColor(theme.Color(t.Colors.MutedForeground))
				changed = ui.Segmented(c, selected, segments, ui.ControlProps{AriaLabel: label}).Changed()
			})
			return changed
		}
		look := slices.IndexFunc(looks, func(l look) bool { return l.mode == g.look })
		var lookSegments []ui.Segment
		for _, l := range looks {
			lookSegments = append(lookSegments, ui.Segment{Label: l.label})
		}
		if option("外观", &look, lookSegments) {
			g.appearance(looks[look].mode)
		}
		code := 0
		if g.craftCodeBlocks {
			code = 1
		}
		if option("代码块样式", &code, []ui.Segment{{Label: "飞书"}, {Label: "Craft"}}) {
			g.craftCodeBlocks = code == 1
		}
	})
}
