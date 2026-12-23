package main

import (
	"slices"
	"strconv"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/workspace"
)

type openTab struct {
	id   int
	page galleryRoute
}
type windowTabs struct {
	pages  *mygo.Signal[[]openTab]
	index  *mygo.Signal[int]
	nextID int
	closed []galleryRoute
}

func newTabs(home galleryRoute) windowTabs {
	return windowTabs{pages: mygo.NewSignalFunc([]openTab{{page: home}}, slices.Equal), index: mygo.NewSignal(0)}
}
func (g *gallery) syncTabs(r galleryRoute, newTab bool) {
	tabs := &g.tabs
	pages := slices.Clone(tabs.pages.Peek())
	if index := tabs.index.Peek(); index >= 0 && index < len(pages) && pages[index].page == r {
		return
	}
	for i, t := range pages {
		if t.page.pageID == r.pageID && (r.pageID != homeID || t.page.folderID == r.folderID) {
			tabs.index.Set(i)
			pages[i].page = r
			tabs.pages.Set(pages)
			return
		}
	}
	if newTab || len(pages) == 0 {
		tabs.nextID++
		tabs.index.Set(len(pages))
		pages = append(pages, openTab{tabs.nextID, r})
	} else {
		pages[min(tabs.index.Peek(), len(pages)-1)].page = r
	}
	tabs.pages.Set(pages)
}
func (g *gallery) tabStrip() {
	tabs := &g.tabs
	c := mygo.Current()
	titlebar := c.TitleBar()
	list := mygo.NewMemoFunc(func() []workspace.Tab {
		g.treeRevSig.Get()
		var out []workspace.Tab
		for _, tab := range tabs.pages.Get() {
			r := tab.page
			name, glyph := g.title(r.pageID), storyGlyph(r.pageID)
			if r.pageID == homeID {
				name = g.library.folderTitle(r.folderID)
				glyph = "folder"
			}
			if r.pageID == settingsID {
				glyph = "settings-gear"
			}
			out = append(out, workspace.Tab{ID: strconv.Itoa(tab.id), Title: name, Icon: glyph})
		}
		return out
	}, slices.Equal)
	selectTab := func(i int) {
		if pages := tabs.pages.Peek(); i >= 0 && i < len(pages) {
			tabs.index.Set(i)
			g.navigate(pages[i].page)
		}
	}
	closeTab := func(i int) {
		pages := slices.Clone(tabs.pages.Peek())
		if len(pages) < 2 || i < 0 || i >= len(pages) {
			return
		}
		tabs.closed = append(tabs.closed, pages[i].page)
		tabs.pages.Set(slices.Delete(pages, i, i+1))
		if i == tabs.index.Peek() {
			selectTab(min(i, len(pages)-2))
		} else if i < tabs.index.Peek() {
			tabs.index.Set(tabs.index.Peek() - 1)
		}
	}
	newTab := func() {
		// A blank tab starts in the folder. The search sheet can open any page.
		r := galleryRoute{pageID: homeID, folderID: g.routePeek().folderID}
		tabs.nextID++
		pages := append(slices.Clone(tabs.pages.Peek()), openTab{tabs.nextID, r})
		tabs.pages.Set(pages)
		tabs.index.Set(len(pages) - 1)
		g.navigate(r)
		g.startSearch()
	}
	mygo.Shortcut(mygo.Cmd, mygo.KeyT, newTab)
	mygo.Shortcut(mygo.Cmd|mygo.Shift, mygo.KeyT, func() {
		if n := len(tabs.closed); n > 0 {
			page := tabs.closed[n-1]
			tabs.closed = tabs.closed[:n-1]
			g.syncTabs(page, true)
			g.navigate(page)
		}
	})
	mygo.Show(func() bool { return len(tabs.pages.Get()) > 1 }, func() {
		mygo.Shortcut(mygo.Cmd, mygo.KeyW, func() { closeTab(tabs.index.Peek()) })
		cycle := func(delta int) { n := len(tabs.pages.Peek()); selectTab((tabs.index.Peek() + delta + n) % n) }
		mygo.Shortcut(mygo.Ctrl, mygo.KeyTab, func() { cycle(1) })
		mygo.Shortcut(mygo.Ctrl|mygo.Shift, mygo.KeyTab, func() { cycle(-1) })
		workspace.TabStrip(tabs.index, list.Get, workspace.TabStripProps{
			OnNew: newTab, OnSelect: selectTab, OnClose: closeTab,
			OnMove: func(from, to int) { tabs.pages.Set(mygo.MoveItems(tabs.pages.Peek(), []int{from}, to)) },
			LeftInset: func() float32 {
				if g.sideHiddenSig.Get() || g.compact {
					return titlebar.Get().Left + 6
				}
				return 8
			},
		})
	})
}
