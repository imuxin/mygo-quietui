package main

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	"github.com/imuxin/mygo-quietui/database"
	"github.com/imuxin/mygo-quietui/document"
	"github.com/imuxin/mygo-quietui/document/sample"
)

// Both document embeds refer to the models opened by the corresponding gallery stories.
func (g *gallery) documentStories(week *database.Table, guide *board.State) []story {
	slots := document.EmbedViews{
		Board: func(ref document.Embed) {
			board.Block(guide, board.Props{Label: ref.Name, Height: ref.Height}).Key(ref.Source)
		},
		Database: func(ref document.Embed) {
			database.Block(week, database.Props{EditColumns: true, View: ref.View, Height: ref.Height}).Key(ref.Source)
		},
	}
	var pages map[string]*document.Page
	openPage := func(id string) {
		page := pages[id]
		if page == nil {
			return
		}
		if _, exists := g.byID[id]; !exists {
			g.add(story{ID: id, Group: "文档", Title: page.Title.String(), Draw: func() { page.View() }})
			g.bumpTree()
		}
		g.open(id)
	}
	var stories []story
	for _, ch := range sample.Chapters() {
		chID := ch.ID
		stories = append(stories, story{ID: chID, Group: "文档", Title: ch.Title, Draw: func() {
			c := mygo.Current()
			if pages == nil {
				pages = sample.Pages(c.Now(), &slots, openPage)
			}
			pages[chID].View()
		}})
	}
	return stories
}
