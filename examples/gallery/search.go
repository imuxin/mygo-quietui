package main

import (
	"slices"
	"strings"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/folder"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

func (g *gallery) startSearch() { g.searchOpen, g.query, g.match = true, "", 0 }

type result struct {
	id, title, group, text string
	item                   folder.Item
}

func (g *gallery) results(query string, s *folderWorkspace) []result {
	hits := []result{{id: homeID, title: "我的文档", group: "工作区", text: "library home"}}
	storyIndex := make(map[string]int, len(g.stories))
	for _, page := range g.stories {
		storyIndex[page.ID] = len(hits)
		hits = append(hits, result{id: page.ID, title: page.title(), group: page.Group})
	}
	for _, f := range s.library.Folders {
		hits = append(hits, result{title: f.Title, group: "文件夹", text: f.ID, item: folder.Item{ID: f.ID, IsFolder: true}})
	}
	for _, d := range s.library.Documents {
		body := strings.Join(d.Lines, " ")
		if i, ok := storyIndex[s.storyID[d.ID]]; ok && hits[i].title == d.Title {
			hits[i].text += " " + body
			continue
		}
		hits = append(hits, result{title: d.Title, group: "我的文档", text: body, item: folder.Item{ID: d.ID}})
	}
	words := strings.Fields(strings.ToLower(query))
	return slices.DeleteFunc(hits, func(hit result) bool {
		haystack := strings.ToLower(hit.id + " " + hit.title + " " + hit.group + " " + hit.text)
		return slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(haystack, w) })
	})
}

func (g *gallery) search(c *mygo.Context) {
	if !g.searchOpen {
		return
	}
	s := &g.library
	choose := func(r result) {
		if r.id != "" {
			g.open(r.id)
			return
		}
		g.openItem(s, r.item, c.Now())
	}
	ui.Dialog(c, &g.searchOpen, "搜索组件和文档", ui.DialogProps{Width: 520, Body: func() {
		field := ui.Field(c, &g.query, ui.FieldProps{Placeholder: "搜索名称、内容或组件 ID", AriaLabel: "搜索关键词"}).FillWidth().AutoFocus()
		if field.Changed() {
			g.match = 0
		}
		hits := g.results(g.query, s)
		g.match = min(max(0, g.match), max(0, len(hits)-1))
		field.OnTextKey(func(k mygo.TextKey) bool {
			switch k.Key {
			case mygo.KeyDown:
				g.match = min(g.match+1, max(0, len(hits)-1))
			case mygo.KeyUp:
				g.match = max(0, g.match-1)
			case mygo.KeyEnter:
				if current := g.results(k.Text(), s); len(current) > 0 {
					choose(current[min(g.match, len(current)-1)])
				}
			default:
				return false
			}
			return true
		})
		if len(hits) == 0 {
			ui.Label(c, "没有找到匹配的组件或文档", ui.LabelProps{Muted: true}).Role(mygo.RoleStatus).PaddingY(12)
			return
		}
		start := max(0, g.match-7)
		t := theme.Current(c)
		mygo.Column(c).FillWidth().Gap(1).PaddingY(6).Children(func() {
			for i, hit := range hits[start:min(len(hits), start+8)] {
				b := mygo.ButtonBase(c.Key(hit.id + "/" + hit.item.ID)).FillWidth().Height(32).PaddingX(8).Gap(8).Label(hit.title).Justify(mygo.Start).Cursor(mygo.CursorPointer)
				if b.Hovered() || b.FocusVisible() || i+start == g.match {
					theme.Surface(b, theme.Color(t.Colors.Accent), t.Geo.RowRadius)
				}
				b.Children(func() {
					glyph := storyGlyph(hit.id)
					if hit.item.IsFolder || hit.id == homeID {
						glyph = "folder"
					}
					icon.Glyph(c, glyph, 16, theme.Color(t.Colors.MutedForeground))
					mygo.Text(c, hit.title).SingleLine().MinWidth(0)
					mygo.Box(c).Grow(1)
					mygo.Text(c, hit.group).FontSize(t.Geo.Caption).TextColor(theme.Color(t.Colors.MutedForeground))
				})
				if b.Clicked() {
					choose(hit)
				}
			}
		})
	}})
}
