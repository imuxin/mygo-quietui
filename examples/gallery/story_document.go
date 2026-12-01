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
		Board: func(c *mygo.Context, ref document.Embed) {
			board.Block(c.Key(ref.Source), guide, board.Props{Label: ref.Name, Height: ref.Height})
		},
		Database: func(c *mygo.Context, ref document.Embed) {
			database.Block(c.Key(ref.Source), week, database.Props{View: ref.View, Height: ref.Height})
		},
	}
	var pages map[string]*document.Page
	openPage := func(id string) {
		page := pages[id]
		if page == nil {
			return
		}
		if _, exists := g.byID[id]; !exists {
			g.add(story{ID: id, Group: "文档", Title: page.Title.String(), Draw: func(c *mygo.Context) { page.View(c) }})
		}
		g.open(id)
	}
	var stories []story
	for _, ch := range sample.Chapters() {
		stories = append(stories, story{ID: ch.ID, Group: "文档", Title: ch.Title, Draw: func(c *mygo.Context) {
			if pages == nil {
				pages = sample.Pages(c.Now(), &slots, openPage)
			}
			pages[ch.ID].View(c)
		}})
	}
	return stories
}
