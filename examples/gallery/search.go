package main

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/folder"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

func (g *gallery) startSearch() {
	g.querySig.Set("")
	g.matchSig.Set(0)
	g.searchOpenSig.Set(true)
}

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

func (g *gallery) search() {
	c := mygo.Current()
	s := &g.library
	getTheme := theme.Bound()
	choose := func(r result) {
		if r.id != "" {
			g.open(r.id)
			return
		}
		g.openItem(s, r.item, c.Now())
	}
	ui.Dialog(g.searchOpenSig, "搜索组件和文档", ui.DialogProps{Width: 520, Body: func() {
		field := ui.Field(g.querySig, ui.FieldProps{Placeholder: "搜索名称、内容或组件 ID", AriaLabel: "搜索关键词"})
		field.Style(style.Width(style.Fill)).AutoFocus()
		field.OnChange(func() {
			g.matchSig.Set(0)
		})
		field.OnTextKey(func(k mygo.TextKey) bool {
			hits := g.results(g.querySig.Peek(), s)
			switch k.Key {
			case mygo.KeyDown:
				g.matchSig.Set(min(g.matchSig.Peek()+1, max(0, len(hits)-1)))
			case mygo.KeyUp:
				g.matchSig.Set(max(0, g.matchSig.Peek()-1))
			case mygo.KeyEnter:
				if current := g.results(k.Text(), s); len(current) > 0 {
					choose(current[min(g.matchSig.Peek(), len(current)-1)])
				}
			default:
				return false
			}
			return true
		})
		mygo.Dynamic(func() {
			g.treeRevSig.Get()
			hits := g.results(g.querySig.Get(), s)
			if len(hits) == 0 {
				ui.Label("没有找到匹配的组件或文档", ui.LabelProps{Muted: true}).Role(mygo.RoleStatus).Style(style.PaddingY(12))
				return
			}
			m := min(max(0, g.matchSig.Get()), len(hits)-1)
			start := max(0, m-7)
			mygo.Column().Style(style.Width(style.Fill), style.Gap(1), style.Padding(6, 0, 6, 0)).Children(func() {
				for i, hit := range hits[start:min(len(hits), start+8)] {
					hit := hit
					selected := i+start == m
					hovered := mygo.NewSignal(false)
					b := mygo.ButtonBase().Key(hit.id+"/"+hit.item.ID).Style(
						style.Width(style.Fill), style.Height(32), style.Padding(0, 8, 0, 8),
						style.Gap(8), style.Justify(style.Start), style.Cursor(style.CursorPointer),
					).Label(hit.title)
					b.OnHover(hovered.Set)
					theme.SurfaceFunc(b, func() style.Color {
						if hovered.Get() || b.FocusVisible() || selected {
							return theme.Color(getTheme().Colors.Accent)
						}
						return style.Transparent
					}, func() float32 { return getTheme().Geo.RowRadius })
					b.Children(func() {
						glyph := storyGlyph(hit.id)
						if hit.item.IsFolder || hit.id == homeID {
							glyph = "folder"
						}
						icon.Glyph(glyph, 16, style.Transparent).Style(
							style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
						)
						mygo.Text(hit.title).Style(style.SingleLine(true), style.MinWidth(0))
						mygo.Box().Style(style.Grow(1))
						mygo.Text(hit.group).Style(
							style.FontSize(func() float32 { return getTheme().Geo.Caption }),
							style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
						)
					})
					b.OnClick(func() {
						choose(hit)
					})
				}
			})
		})
	}})
}
