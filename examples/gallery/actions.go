package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	"github.com/imuxin/mygo-quietui/database"
	"github.com/imuxin/mygo-quietui/folder"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/workspace"
)

func (g *gallery) header(c *mygo.Context, library *folderWorkspace, side, compact bool) {
	id := g.current()
	title := g.title(id)
	p := workspace.HeaderProps{Parent: "组件库", OnSearch: g.startSearch, OnParent: func() { g.open(homeID) }}
	if group := g.byID[id].Group; group != "" {
		p.Parent = group
		p.OnParent = func() {
			for _, s := range g.groups {
				if s.name == group {
					g.open(s.id)
					return
				}
			}
		}
	}
	if id == homeID {
		p.Parent, p.OnParent = "", nil
		if folderID := g.route().folderID; folderID != "" {
			title = library.folderTitle(folderID)
			_, parent := library.library.LookupFolder(folderID)
			p.Parent = library.folderTitle(parent)
			p.OnParent = func() { g.openItem(library, folder.Item{ID: parent, IsFolder: true}, c.Now()) }
		}
	}
	if !side {
		p.LeftInset = c.TitleBar().Left + 4
		p.Leading = func() {
			if ui.IconButton(c, "sidebar", "展开侧栏").Size(32, 32).Clicked() {
				if compact {
					g.compactNav = true
				} else {
					g.sideHidden = false
				}
			}
		}
	}
	p.New = []ui.MenuItem{
		{Label: "新建文档", Icon: "doc", Shortcut: "⌘ N", OnSelect: func() { g.draftDocument(library) }},
		{Label: "新建文件夹", Icon: "folder-plus", OnSelect: func() { g.folderName = ""; g.newFolder = true }},
		{Label: "新建画板", Icon: "board", OnSelect: func() { g.createCanvas(library, c.Now()) }},
		{Label: "新建数据库", Icon: "database", OnSelect: func() { g.createTable(library, c.Now()) }},
	}
	if id == homeID {
		if library.list {
			p.ViewIcon = "view-list"
		}
		p.Display = []ui.MenuItem{
			{Kind: ui.MenuLabel, Label: "视图"},
			{Label: "宫格", Icon: "view-grid", Kind: ui.MenuRadio, Checked: !library.list, OnSelect: func() { library.list = false }},
			{Label: "列表", Icon: "view-list", Kind: ui.MenuRadio, Checked: library.list, OnSelect: func() { library.list = true }},
			{Label: "排序", Children: library.order.MenuItems()},
			{Kind: ui.MenuSeparator},
		}
	}
	p.Display = append(p.Display, ui.MenuItem{Kind: ui.MenuLabel, Label: "外观"})
	for _, item := range []struct {
		label string
		glyph icon.Name
		mode  appearance
	}{{"跟随系统", "settings", lookSystem}, {"浅色", "sun", lookLight}, {"深色", "moon", lookDark}, {"浅深对照", "layout", lookPair}} {
		p.Display = append(p.Display, ui.MenuItem{Label: item.label, Icon: item.glyph, Kind: ui.MenuRadio, Checked: g.look == item.mode, OnSelect: func() { g.appearance(item.mode) }})
	}
	if g.byID[id].Group == "文档" {
		p.Display = append(p.Display,
			ui.MenuItem{Kind: ui.MenuSeparator},
			ui.MenuItem{Kind: ui.MenuLabel, Label: "代码块样式"},
			ui.MenuItem{Kind: ui.MenuRadio, Label: "飞书", Checked: !g.craftCodeBlocks, OnSelect: func() { g.craftCodeBlocks = false }},
			ui.MenuItem{Kind: ui.MenuRadio, Label: "Craft", Checked: g.craftCodeBlocks, OnSelect: func() { g.craftCodeBlocks = true }},
		)
	}
	if id == homeID {
		p.More = append(p.More, g.folderCommands(library)...)
	}
	p.More = append(p.More, ui.MenuItem{Label: "后退", Icon: "arrow-left", Disabled: g.position == 0, OnSelect: func() { g.travel(-1) }},
		ui.MenuItem{Label: "前进", Icon: "arrow-right", Disabled: g.position+1 == len(g.history), OnSelect: func() { g.travel(1) }},
		ui.MenuItem{Label: "复制标题", Icon: "copy", OnSelect: func() { c.WriteClipboard(title) }})
	if _, exists := g.byID[id]; exists {
		p.More = append(p.More, ui.MenuItem{Label: "置顶", Icon: "pin", Kind: ui.MenuCheck, Checked: slices.Contains(g.pinned, id), OnSelect: func() { g.togglePin(id) }})
	}
	workspace.Header(c, title, p)
}

func (g *gallery) draftDocument(s *folderWorkspace) {
	parent := g.route().folderID
	g.openFolder(parent)
	s.newDocument(parent)
}

func (g *gallery) folderDialog(c *mygo.Context, s *folderWorkspace) {
	ui.Dialog(c, &g.newFolder, "新建文件夹", ui.DialogProps{Body: func() {
		ui.Field(c, &g.folderName, ui.FieldProps{AriaLabel: "文件夹名称", Placeholder: "文件夹名称"}).AutoFocus()
	}, Footer: func() {
		if ui.Button(c, "取消", ui.ButtonProps{Variant: ui.ButtonGhost}).Clicked() {
			g.newFolder = false
		}
		name := strings.TrimSpace(g.folderName)
		if ui.Button(c, "创建", ui.ButtonProps{Disabled: name == ""}).Clicked() {
			s.nextID++
			id := fmt.Sprintf("folder-%d", s.nextID)
			parent := g.route().folderID
			if s.library.AddFolder(folder.Folder{ID: id, Title: name}, parent, c.Now()) {
				g.newFolder = false
				g.openFolder(parent)
			}
		}
	}})
}

func (g *gallery) createCanvas(s *folderWorkspace, now time.Time) {
	s.nextID++
	doc := folder.Document{ID: fmt.Sprintf("board-user-%d", s.nextID), Title: fmt.Sprintf("新画板 %d", s.nextID), Kind: folder.Board}
	canvas := board.NewState(nil)
	doc.Thumbnail = canvas.Thumbnail(nil)
	g.addDocumentStory(s, doc, now, "画板", func(c *mygo.Context, title string) {
		board.Canvas(c, canvas, board.Props{Label: title, Height: 480})
	})
}

func (g *gallery) createTable(s *folderWorkspace, now time.Time) {
	s.nextID++
	doc := folder.Document{ID: fmt.Sprintf("database-user-%d", s.nextID), Title: fmt.Sprintf("新数据库 %d", s.nextID), Kind: folder.Database}
	table := &database.Table{Fields: []database.Field{{Name: "名称", Kind: database.Text}, {Name: "已完成", Kind: database.Checkbox}}}
	g.addDocumentStory(s, doc, now, "数据库", func(c *mygo.Context, title string) {
		table.Name = title
		database.Block(c, table, database.Props{Standalone: true})
	})
}

func (g *gallery) addDocumentStory(s *folderWorkspace, doc folder.Document, now time.Time, group string, draw func(*mygo.Context, string)) {
	doc.FolderID = g.route().folderID
	doc.Created, doc.Modified, doc.Opened = now, now, now
	if !s.library.AddDocument(doc) {
		return
	}
	id := doc.ID
	// Adding another document can move the library's backing slice.
	title := func() string { return s.library.LookupDocument(id).Title }
	s.storyID[id] = id
	g.add(story{ID: id, Group: group, documentTitle: title, Draw: func(c *mygo.Context) { draw(c, title()) }})
	g.open(id)
}

func (g *gallery) folderCommands(s *folderWorkspace) []ui.MenuItem {
	id := g.route().folderID
	return []ui.MenuItem{
		{Label: "回到我的文档", Icon: "home", Disabled: id == "", OnSelect: func() { g.open(homeID) }},
		{Label: "重命名文件夹", Icon: "pen-line", Disabled: id == "", OnSelect: func() {
			s.draft = folderDraft{open: true, rename: true, item: folder.Item{ID: id, IsFolder: true}, title: s.folderTitle(id)}
		}},
		{Kind: ui.MenuSeparator},
	}
}
