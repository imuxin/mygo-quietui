package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	"github.com/imuxin/mygo-quietui/database"
	"github.com/imuxin/mygo-quietui/folder"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/workspace"
	"github.com/imuxin/mygo-quietui/workspace/settings"
)

func wrapMenuItems(items []ui.MenuItem, after func()) []ui.MenuItem {
	out := make([]ui.MenuItem, len(items))
	for i, it := range items {
		if it.OnSelect != nil {
			orig := it.OnSelect
			it.OnSelect = func() {
				orig()
				after()
			}
		}
		if len(it.Children) > 0 {
			it.Children = wrapMenuItems(it.Children, after)
		}
		out[i] = it
	}
	return out
}

func (g *gallery) header(library *folderWorkspace, side, compact bool) {
	c := mygo.Current()
	r := g.route()
	g.treeRevSig.Get()

	id := r.pageID
	title := g.title(id)
	p := workspace.HeaderProps{Parent: "组件库", OnSearch: g.startSearch, OnParent: func() { g.open(homeID) }}
	if group := g.byID[id].Group; group != "" {
		p.Parent = group
		p.OnParent = func() {
			for _, sec := range g.groups {
				if sec.name == group {
					g.open(sec.id)
					return
				}
			}
		}
	}
	if id == homeID {
		p.Parent, p.OnParent = "", nil
		if folderID := r.folderID; folderID != "" {
			title = library.folderTitle(folderID)
			_, parent := library.library.LookupFolder(folderID)
			p.Parent = library.folderTitle(parent)
			p.OnParent = func() { g.openItem(library, folder.Item{ID: parent, IsFolder: true}, c.Now()) }
		}
	}
	if !side {
		p.LeftInset = c.TitleBar().Get().Left + 4
		p.Leading = func() {
			ui.IconButton("sidebar", "展开侧栏").Style(style.Width(32), style.Height(32)).OnClick(func() {
				if compact {
					g.compactNavSig.Set(true)
				} else {
					g.setSideHidden(false)
				}
			})
		}
	}
	if id == settingsID {
		mygo.Row().Style(style.Width(style.Fill), style.Height(workspace.HeaderHeight), style.NoShrink(true), style.PaddingStart(max(18, p.LeftInset)), style.Align(style.Center)).DragWindow().Children(func() {
			if !side {
				p.Leading()
				ui.IconButton("arrow-left", "返回").OnClick(func() { g.travel(-1) })
				var items []ui.MenuItem
				for _, page := range settings.Pages() {
					items = append(items, ui.MenuItem{Label: string(page), OnSelect: func() { g.prefs.Page.Set(page) }})
				}
				ui.Menu(nil, "设置", items)
			}
		})
		return
	}
	p.New = g.createItems(r.folderID)
	if id == homeID {
		list := library.listSig.Get()
		library.orderRevSig.Get()
		if list {
			p.ViewIcon = "view-list"
		}
		// Quiet's 显示: 视图 and 排序 in one menu.
		p.Display = append([]ui.MenuItem{
			{Kind: ui.MenuLabel, Label: "视图"},
			{Label: "宫格", Icon: "view-grid", Kind: ui.MenuRadio, Checked: !list, OnSelect: func() { library.setList(false) }},
			{Label: "列表", Icon: "view-list", Kind: ui.MenuRadio, Checked: list, OnSelect: func() { library.setList(true) }},
			{Kind: ui.MenuSeparator},
			{Kind: ui.MenuLabel, Label: "排序"},
		}, wrapMenuItems(library.orders.MenuItems(r.folderID), library.bumpOrder)...)
		// The folder page's "…" is its sidebar row's menu.
		p.More = g.rowMenu(libFolder + r.folderID)
		workspace.Header(title, p)
		return
	}
	p.Display = g.appearanceItems(id)
	p.More = []ui.MenuItem{
		{Label: "后退", Icon: "arrow-left", Disabled: g.position == 0, OnSelect: func() { g.travel(-1) }},
		{Label: "前进", Icon: "arrow-right", Disabled: g.position+1 == len(g.history), OnSelect: func() { g.travel(1) }},
		{Label: "复制标题", Icon: "copy", OnSelect: func() { c.WriteClipboard(title) }},
	}
	if item, ok := g.libraryItem(r.row); ok && !item.IsFolder && library.isMarkdown(item.ID) {
		p.More = append(p.More, ui.MenuItem{Label: "编辑 Markdown 源码", Icon: "pen-line", OnSelect: func() {
			if d := library.document(item.ID); d != nil {
				library.openDraft(folderDraft{item: item, title: d.Title, body: strings.Join(d.Lines, "\n")})
			}
		}})
	}
	if _, exists := g.byID[id]; exists {
		p.More = append(p.More, g.pinItem(id))
	}
	workspace.Header(title, p)
}

// appearanceItems are the gallery's own display options for story pages.
// Folder pages show Quiet's 显示 menu instead, and 设置 offers both.
func (g *gallery) appearanceItems(id string) []ui.MenuItem {
	items := []ui.MenuItem{{Kind: ui.MenuLabel, Label: "外观"}}
	for _, look := range looks {
		mode := look.mode
		items = append(items, ui.MenuItem{
			Label: look.label, Icon: look.glyph, Kind: ui.MenuRadio,
			CheckedWhen: func() bool { return g.lookSig.Get() == mode },
			OnSelect:    func() { g.appearance(mode) },
		})
	}
	if g.byID[id].Group == "文档" || id == "engine-markdown" || id == "engine-docxml" {
		items = append(items, ui.MenuItem{Kind: ui.MenuSeparator}, ui.MenuItem{Kind: ui.MenuLabel, Label: "代码块样式"},
			ui.MenuItem{Kind: ui.MenuRadio, Label: "飞书", CheckedWhen: func() bool { return !g.craftCodeBlocksSig.Get() }, OnSelect: func() { g.setCraftCodeBlocks(false) }},
			ui.MenuItem{Kind: ui.MenuRadio, Label: "Craft", CheckedWhen: func() bool { return g.craftCodeBlocksSig.Get() }, OnSelect: func() { g.setCraftCodeBlocks(true) }})
	}
	return items
}

type look struct {
	label string
	glyph icon.Name
	mode  appearance
}

var looks = []look{{"跟随系统", "settings", lookSystem}, {"浅色", "sun", lookLight}, {"深色", "moon", lookDark}, {"浅深对照", "layout", lookPair}}

func (g *gallery) folderDialog(s *folderWorkspace) {
	c := mygo.Current()
	ui.Dialog(g.newFolderSig, "新建文件夹", ui.DialogProps{Body: func() {
		ui.Field(g.folderNameSig, ui.FieldProps{AriaLabel: "文件夹名称", Placeholder: "文件夹名称"}).AutoFocus()
	}, Footer: func() {
		ui.Button("取消", ui.ButtonProps{Variant: ui.ButtonGhost}).OnClick(func() {
			g.newFolderSig.Set(false)
		})
		ui.Button("创建", ui.ButtonProps{
			DisabledWhen: func() bool { return strings.TrimSpace(g.folderNameSig.Get()) == "" },
		}).OnClick(func() {
			name := strings.TrimSpace(g.folderNameSig.Peek())
			if name == "" {
				return
			}
			s.nextID++
			id := fmt.Sprintf("folder-%d", s.nextID)
			parent := g.folderParent
			if s.library.AddFolder(folder.Folder{ID: id, Title: name}, parent, c.Now()) {
				g.newFolderSig.Set(false)
				g.bumpLibrary()
				g.openFolder(parent)
			}
		})
	}})
}

func (g *gallery) createCanvas(s *folderWorkspace, parent string, now time.Time) {
	s.nextID++
	doc := folder.Document{ID: fmt.Sprintf("board-user-%d", s.nextID), Title: fmt.Sprintf("新画板 %d", s.nextID), Kind: folder.Board}
	canvas := board.NewState(nil)
	doc.Thumbnail = canvas.Thumbnail(nil)
	g.addDocumentStory(s, parent, doc, now, "画板", func(title string) {
		board.Canvas(canvas, board.Props{Label: title, Height: 480})
	})
}

// createTable adds a database story. A nil table starts empty with two fields.
func (g *gallery) createTable(s *folderWorkspace, parent string, table *database.Table, now time.Time) {
	s.nextID++
	doc := folder.Document{ID: fmt.Sprintf("database-user-%d", s.nextID), Title: fmt.Sprintf("新数据库 %d", s.nextID), Kind: folder.Database}
	if table == nil {
		table = &database.Table{Fields: []database.Field{{Name: "名称", Kind: database.Text}, {Name: "已完成", Kind: database.Checkbox}}}
	} else {
		doc.Title = table.Name
		for _, r := range table.Records[:min(8, len(table.Records))] {
			row := [2]string{}
			for i, f := range table.Fields[:min(2, len(table.Fields))] {
				row[i] = fmt.Sprint(r.Values[f.Name])
			}
			doc.Rows = append(doc.Rows, row)
		}
	}
	g.addDocumentStory(s, parent, doc, now, "数据库", func(title string) {
		table.Name = title
		database.Block(table, database.Props{EditColumns: true, Standalone: true})
	})
}

func (g *gallery) addDocumentStory(s *folderWorkspace, parent string, doc folder.Document, now time.Time, group string, draw func(string), viewport ...bool) {
	doc.FolderID = parent
	doc.Created, doc.Modified, doc.Opened = now, now, now
	if !s.library.AddDocument(doc) {
		return
	}
	id, fallback := doc.ID, doc.Title
	// Adding another document can move the library's backing slice, and a
	// copy can outlive the original document while sharing this story.
	title := func() string {
		if item, ok := g.libraryItem(strings.TrimPrefix(g.routePeek().row, pinPrefix)); ok && !item.IsFolder && s.storyID[item.ID] == id {
			if d := s.library.LookupDocument(item.ID); d != nil {
				fallback = d.Title
				return d.Title
			}
		}
		if d := s.library.LookupDocument(id); d != nil {
			fallback = d.Title
			return d.Title
		}
		for docID, sid := range s.storyID {
			if sid == id {
				if d := s.library.LookupDocument(docID); d != nil {
					fallback = d.Title
					return d.Title
				}
			}
		}
		return fallback
	}
	s.storyID[id] = id
	g.add(story{ID: id, Group: group, documentTitle: title, viewport: len(viewport) > 0 && viewport[0], userCreated: true, Draw: func() { draw(title()) }})
	g.bumpLibrary()
	g.navigate(galleryRoute{pageID: id, folderID: parent, row: libDoc + id})
}
