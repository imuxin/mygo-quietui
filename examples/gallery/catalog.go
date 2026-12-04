package main

import (
	"strings"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	"github.com/imuxin/mygo-quietui/board/boardexample"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
)

type section struct {
	id, name string
	glyph    icon.Name
	pages    []story
}

type galleryRoute struct {
	pageID   string
	folderID string // Also supplies the destination for New while viewing a story or section.
	row      string // The sidebar row that opened the page, when one did.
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
	g.sideWidth = sideMin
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
	switch id {
	case homeID:
		return "我的文档"
	case settingsID:
		return "设置"
	}
	if s := g.section(id); s != nil {
		return s.name
	}
	return g.byID[id].title()
}

// activate closes the overlays that led to a page and unfolds the rows
// above the one that shows it.
func (g *gallery) activate(r galleryRoute) {
	g.compactNav, g.searchOpen = false, false
	row := strings.TrimPrefix(r.row, pinPrefix)
	if r.row == "" && r.pageID == homeID {
		row = libFolder + r.folderID
	}
	if item, ok := g.libraryItem(row); ok {
		g.expanded[libFolder] = true
		parent, _ := g.library.parentOf(item)
		for hops := 0; parent != "" && hops <= len(g.library.library.Folders); hops++ {
			g.expanded[libFolder+parent] = true
			_, parent = g.library.library.LookupFolder(parent)
		}
		return
	}
	for _, group := range g.groups {
		if g.byID[r.pageID].Group == group.name {
			g.expanded[group.id] = true
			break
		}
	}
}
func (g *gallery) open(id string) {
	if id == homeID {
		g.openFolder("")
		return
	}
	if _, ok := g.byID[id]; ok || g.section(id) != nil || id == settingsID {
		g.navigate(galleryRoute{pageID: id, folderID: g.route().folderID})
	}
}

func (g *gallery) openFolder(id string) {
	g.navigate(galleryRoute{pageID: homeID, folderID: id})
}

func (g *gallery) navigate(next galleryRoute) {
	g.activate(next)
	if next != g.route() {
		g.history = append(g.history[:g.position+1], next)
		g.position++
	}
}
func (g *gallery) travel(by int) {
	n := g.position + by
	if n >= 0 && n < len(g.history) {
		g.position = n
		g.activate(g.route())
	}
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
