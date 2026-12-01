package main

import (
	"slices"
	"strings"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	"github.com/imuxin/mygo-quietui/board/boardexample"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/workspace"
)

type section struct {
	id, name string
	glyph    icon.Name
	pages    []story
}

type galleryRoute struct {
	pageID   string
	folderID string // Also supplies the destination for New while viewing a story or section.
}

func newGallery() *gallery {
	g := &gallery{history: []galleryRoute{{pageID: homeID}}, expanded: make(map[string]bool), byID: make(map[string]story), groups: []section{
		{id: "motion", name: "动效", glyph: "circle-play"}, {id: "documents", name: "文档", glyph: "doc"},
		{id: "databases", name: "数据库", glyph: "database"}, {id: "boards", name: "画板", glyph: "board"},
		{id: "controls", name: "基础控件", glyph: "sliders"}, {id: "overlays", name: "浮层与反馈", glyph: "view-card"},
		{id: "icons", name: "图标", glyph: "grid"},
	}}
	week := readingWeekTable()
	guide, trip := board.NewState(boardexample.Guide()), board.NewState(boardexample.Trip())
	g.library = newFolderHome(guide, trip)
	for _, family := range [][]story{folderStories(&g.library.library), sidebarStories(), editorMotionStories(), readingMotionStories(), workspaceMotionStories(),
		g.documentStories(week, guide), databaseStories(week), boardStories(guide, trip), controlStories(), overlayStories(), iconStories()} {
		for _, p := range family {
			g.add(p)
		}
	}
	g.pinned = []string{"folder-motion", "doc-table", "database-grid"}
	return g
}

func (g *gallery) add(p story) {
	if _, exists := g.byID[p.ID]; exists {
		panic("repeated gallery page " + p.ID)
	}
	for i := range g.groups {
		if g.groups[i].name == p.Group {
			g.groups[i].pages = append(g.groups[i].pages, p)
			g.byID[p.ID] = p
			g.stories = append(g.stories, p)
			return
		}
	}
	panic("gallery page has unknown section " + p.Group)
}

func (g *gallery) section(id string) *section {
	for i := range g.groups {
		if g.groups[i].id == id {
			return &g.groups[i]
		}
	}
	return nil
}
func (g *gallery) route() galleryRoute { return g.history[g.position] }
func (g *gallery) current() string     { return g.route().pageID }
func (g *gallery) title(id string) string {
	if id == homeID {
		return "我的文档"
	}
	if s := g.section(id); s != nil {
		return s.name
	}
	return g.byID[id].title()
}
func (g *gallery) activate(id string) {
	g.compactNav, g.searchOpen = false, false
	for _, group := range g.groups {
		if g.byID[id].Group == group.name {
			g.expanded[group.id] = true
			break
		}
	}
}
func (g *gallery) open(id string) {
	id = strings.TrimPrefix(id, "pin/")
	if id == homeID {
		g.openFolder("")
		return
	}
	if _, ok := g.byID[id]; ok || g.section(id) != nil {
		g.navigate(galleryRoute{pageID: id, folderID: g.route().folderID})
	}
}

func (g *gallery) openFolder(id string) {
	g.navigate(galleryRoute{pageID: homeID, folderID: id})
}

func (g *gallery) navigate(next galleryRoute) {
	g.activate(next.pageID)
	if next != g.route() {
		g.history = append(g.history[:g.position+1], next)
		g.position++
	}
}
func (g *gallery) travel(by int) {
	n := g.position + by
	if n >= 0 && n < len(g.history) {
		g.position = n
		g.activate(g.current())
	}
}

func (g *gallery) navigation(c *mygo.Context) mygo.Element {
	rows := []workspace.Entry{{ID: homeID, Title: "我的文档", Icon: "folder-open"}}
	if len(g.pinned) != 0 {
		pins := workspace.Entry{ID: "pins", Title: "置顶", Icon: "pin"}
		for _, id := range g.pinned {
			pins.Children = append(pins.Children, workspace.Entry{ID: "pin/" + id, Title: g.title(id), Icon: storyGlyph(id)})
		}
		if _, initialized := g.expanded[pins.ID]; !initialized {
			g.expanded[pins.ID] = true
		}
		rows = append(rows, pins)
	}
	for _, s := range g.groups {
		group := workspace.Entry{ID: s.id, Title: s.name, Icon: s.glyph}
		for _, page := range s.pages {
			group.Children = append(group.Children, workspace.Entry{ID: page.ID, Title: page.title(), Icon: storyGlyph(page.ID)})
		}
		rows = append(rows, group)
	}
	return workspace.Sidebar(c, rows, workspace.SidebarProps{Selected: g.current(), Expanded: g.expanded, OnSelect: g.open}).Grow(1).MinHeight(0).Label("组件库目录")
}

func storyGlyph(id string) icon.Name {
	switch {
	case id == "folder-motion":
		return "folder"
	case id == "sidebar-motion":
		return "sidebar"
	case id == "doc-table":
		return "table"
	case id == "doc-code":
		return "braces"
	case id == "doc-media":
		return "image"
	case strings.Contains(id, "motion"):
		return "play"
	case strings.HasPrefix(id, "database-"):
		return "database"
	case strings.HasPrefix(id, "board-"):
		return "board"
	case strings.HasPrefix(id, "control-"):
		return "sliders"
	case strings.HasPrefix(id, "overlay-"):
		return "view-card"
	case strings.HasPrefix(id, "icons"):
		return "grid"
	default:
		return "doc"
	}
}

func (g *gallery) sectionIndex(c *mygo.Context, group *section) {
	for _, page := range group.pages {
		b := ui.Button(c.Key(page.ID), page.title(), ui.ButtonProps{Variant: ui.ButtonGhost, Icon: storyGlyph(page.ID), IconEnd: "chevron-right"}).Justify(mygo.Start)
		if b.Clicked() {
			g.open(page.ID)
		}
	}
}

func (g *gallery) togglePin(id string) {
	if i := slices.Index(g.pinned, id); i >= 0 {
		g.pinned = slices.Delete(g.pinned, i, i+1)
	} else {
		g.pinned = slices.Insert(g.pinned, 0, id)
	}
}
