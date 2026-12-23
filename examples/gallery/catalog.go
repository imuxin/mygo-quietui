package main

import (
	"strings"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	"github.com/imuxin/mygo-quietui/board/boardexample"
	"github.com/imuxin/mygo-quietui/folder"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/workspace/settings"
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
	initialRoute := galleryRoute{pageID: homeID}
	g := &gallery{
		tabs:               newTabs(initialRoute),
		prefs:              settings.New(),
		history:            []galleryRoute{initialRoute},
		expanded:           make(map[string]bool),
		byID:               make(map[string]story),
		routeSig:           mygo.NewSignal(initialRoute),
		lookSig:            mygo.NewSignal(lookSystem),
		craftCodeBlocksSig: mygo.NewSignal(false),
		sideWidthSig:       mygo.NewSignal[float32](sideMin),
		sideHiddenSig:      mygo.NewSignal(false),
		compactNavSig:      mygo.NewSignal(false),
		searchOpenSig:      mygo.NewSignal(false),
		querySig:           mygo.NewSignal(""),
		matchSig:           mygo.NewSignal(0),
		newFolderSig:       mygo.NewSignal(false),
		folderNameSig:      mygo.NewSignal(""),
		movingSig:          mygo.NewSignal[*folder.Item](nil),
		moveToSig:          mygo.NewSignal(""),
		deletingSig:        mygo.NewSignal[*folder.Item](nil),
		treeRevSig:         mygo.NewSignal[uint64](0),
		collectionRevSig:   mygo.NewSignal[uint64](0),
		noticesRevSig:      mygo.NewSignal[uint64](0),
		groups: []section{
			{id: "motion", name: "动效", glyph: "circle-play"}, {id: "documents", name: "文档", glyph: "doc"},
			{id: "databases", name: "数据库", glyph: "database"}, {id: "boards", name: "画板", glyph: "board"},
			{id: "controls", name: "基础控件", glyph: "sliders"}, {id: "overlays", name: "浮层与反馈", glyph: "view-card"},
			{id: "icons", name: "图标", glyph: "grid"}, {id: "files", name: "文件渲染", glyph: "folder-open"},
		},
	}
	week := readingWeekTable()
	guide, trip := board.NewState(boardexample.Guide()), board.NewState(boardexample.Trip())
	g.library = newFolderHome(guide, trip)
	for _, family := range [][]story{folderStories(&g.library.library), sidebarStories(), editorMotionStories(), readingMotionStories(), workspaceMotionStories(),
		g.documentStories(week, guide), databaseStories(week), boardStories(guide, trip), g.fileStories(), controlStories(), overlayStories(), iconStories()} {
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

func (g *gallery) route() galleryRoute     { return g.routeSig.Get() }
func (g *gallery) routePeek() galleryRoute { return g.routeSig.Peek() }
func (g *gallery) current() string         { return g.route().pageID }
func (g *gallery) currentPeek() string     { return g.routePeek().pageID }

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
func (g *gallery) showSettings(page settings.Page) { g.open(settingsID); g.prefs.Page.Set(page) }
func (g *gallery) activate(r galleryRoute) {
	item := g.byID[r.pageID]
	g.syncTabs(r, g.prefs.NewTab.Peek() && (item.viewport || item.Group == "文档" || r.pageID == settingsID && len(g.tabs.pages.Peek()) > 1))
	g.compactNavSig.Set(false)
	g.searchOpenSig.Set(false)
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
		g.bumpTree()
		return
	}
	for _, group := range g.groups {
		if g.byID[r.pageID].Group == group.name {
			g.expanded[group.id] = true
			break
		}
	}
	g.bumpTree()
}

func (g *gallery) open(id string) {
	if id == homeID {
		g.openFolder("")
		return
	}
	if _, ok := g.byID[id]; ok || g.section(id) != nil || id == settingsID {
		g.navigate(galleryRoute{pageID: id, folderID: g.routePeek().folderID})
	}
}

func (g *gallery) openFolder(id string) {
	g.navigate(galleryRoute{pageID: homeID, folderID: id})
}

func (g *gallery) navigate(next galleryRoute) {
	g.activate(next)
	if next != g.history[g.position] {
		g.history = append(g.history[:g.position+1], next)
		g.position++
		g.routeSig.Set(next)
	}
	g.bumpTree()
}

func (g *gallery) travel(by int) {
	n := g.position + by
	if n >= 0 && n < len(g.history) {
		g.position = n
		r := g.history[g.position]
		g.activate(r)
		g.routeSig.Set(r)
		g.bumpTree()
	}
}

func storyGlyph(id string) icon.Name {
	switch {
	case id == "engine-markdown":
		return "kind-markdown"
	case id == "engine-docxml":
		return "kind-doc"
	case id == "engine-sqlite":
		return "kind-datatable"
	case id == "engine-board":
		return "kind-board"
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

func (g *gallery) sectionIndex(group *section) {
	mygo.Dynamic(func() {
		g.treeRevSig.Get()
		for _, page := range group.pages {
			pageID := page.ID
			ui.Button(page.title(), ui.ButtonProps{
				Variant: ui.ButtonGhost,
				Icon:    storyGlyph(pageID),
				IconEnd: "chevron-right",
			}).Key(pageID).Style(style.Justify(style.Start)).OnClick(func() {
				g.open(pageID)
			})
		}
	})
}
