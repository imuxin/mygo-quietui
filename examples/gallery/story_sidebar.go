package main

import (
	"slices"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/workspace"
)

func sidebarStories() []story {
	return []story{{ID: "sidebar-motion", Group: "动效", Title: "侧栏树与置顶排序", Draw: sidebarMotionStory}}
}

type sidebarStudy struct {
	tree, pins []workspace.Entry
	expanded   map[string]bool
	selected   string
	pages      map[string]string
}

func newSidebarStudy() sidebarStudy {
	morning := workspace.Entry{ID: "morning", Title: "清晨的第一班渡船"}
	walk := workspace.Entry{ID: "walk", Title: "河岸散步路线", Icon: "list-tree"}
	voices := workspace.Entry{ID: "voices", Title: "桥下的声音"}
	return sidebarStudy{
		tree: []workspace.Entry{
			{ID: "journal", Title: "沿河手记", Children: []workspace.Entry{
				morning, {ID: "fieldwork", Title: "田野资料", Children: []workspace.Entry{voices}}, walk,
			}},
			{ID: "shelf", Title: "书桌", Children: []workspace.Entry{{ID: "reading", Title: "书店访谈提纲"}, {ID: "clippings", Title: "剪报", Children: []workspace.Entry{}}}},
		},
		pins: []workspace.Entry{walk, voices, morning}, expanded: map[string]bool{"journal": true, "shelf": true}, selected: "morning",
		pages: map[string]string{
			"morning": "六点半，第一班渡船从雾里驶来。船头靠岸时，桥上的路灯刚好熄了。",
			"walk":    "从老码头出发，沿左岸走过石桥，在堤顶的书店停一停。",
			"voices":  "录音里先是自行车的铃声，过了三秒，才听见船桨划水。",
			"reading": "想问店主，清早来买书的人，通常会在哪一排书架前停留？",
		},
	}
}

func sidebarMotionStory(c *mygo.Context) {
	root := mygo.Column(c).FillWidth().Gap(12)
	if !root.Valid() {
		return
	}
	s := mygo.Local(root, "侧栏示例", newSidebarStudy)
	colors := theme.Current(c).Colors
	selectPage := func(id string) { s.selected = id }
	root.Children(func() {
		mygo.Text(c, "拖动置顶文档可排序。把树中的文档停在折叠文件夹上可展开，松手移入，Esc 取消。").FontSize(13).TextColor(theme.Color(colors.MutedForeground))
		mygo.Row(c).FillWidth().Wrap().Gap(18).AlignItems(mygo.Start).Children(func() {
			panel := mygo.Column(c).Width(288).MaxWidthPercent(100).Height(434)
			theme.Surface(panel, theme.Color(colors.Sidebar), 12).Children(func() {
				mygo.Row(c).FillWidth().Height(34).Padding(6, 22, 0).AlignItems(mygo.Center).Children(func() {
					mygo.Text(c, "置顶").FontSize(13).FontWeight(600).TextColor(theme.Color(colors.Foreground))
				})
				workspace.Sidebar(c.Key("置顶"), s.pins, workspace.SidebarProps{Selected: s.selected, OnSelect: selectPage,
					OnMove: func(id, parent, before string) bool {
						return parent == "" && moveSidebarStoryEntry(&s.pins, id, parent, before)
					},
				}).Shrink(0).Height(float32(len(s.pins))*31 + 8).Label("置顶文档")
				workspace.Sidebar(c.Key("文件树"), s.tree, workspace.SidebarProps{Selected: s.selected, Expanded: s.expanded, OnSelect: selectPage,
					OnMove: func(id, parent, before string) bool { return moveSidebarStoryEntry(&s.tree, id, parent, before) },
				}).Grow(1).Label("工作区文档")
			})
			if items, i := findSidebarStoryEntry(&s.tree, s.selected); items != nil {
				entry := (*items)[i]
				mygo.Column(c).Grow(1).MinWidth(150).Padding(12, 2).Gap(10).Children(func() {
					mygo.Text(c, entry.Title).FontSize(18).FontWeight(600).TextColor(theme.Color(colors.PaperInk))
					if entry.Children != nil {
						for _, child := range entry.Children {
							mygo.Text(c, child.Title).FontSize(13)
						}
					} else {
						mygo.Text(c, s.pages[entry.ID]).FontSize(14).TextColor(theme.Color(colors.PaperInk))
					}
				})
			}
		})
	})
}

// The story owns the two orders. Pins refer to the same document IDs as the
// tree, so selecting a shortcut still opens the document after it is moved.
func findSidebarStoryEntry(items *[]workspace.Entry, id string) (*[]workspace.Entry, int) {
	for i := range *items {
		e := &(*items)[i]
		if e.ID == id {
			return items, i
		}
		if siblings, at := findSidebarStoryEntry(&e.Children, id); siblings != nil {
			return siblings, at
		}
	}
	return nil, -1
}

func moveSidebarStoryEntry(tree *[]workspace.Entry, id, parent, before string) bool {
	source, from := findSidebarStoryEntry(tree, id)
	if source == nil || id == parent || id == before {
		return false
	}
	entry := (*source)[from]
	children := func() *[]workspace.Entry {
		if parent == "" {
			return tree
		}
		list, i := findSidebarStoryEntry(tree, parent)
		if list == nil || (*list)[i].Children == nil {
			return nil
		}
		return &(*list)[i].Children
	}
	target := children()
	if target == nil {
		return false
	}
	if inside, _ := findSidebarStoryEntry(&entry.Children, parent); inside != nil {
		return false
	}
	at := len(*target)
	if before != "" {
		at = slices.IndexFunc(*target, func(e workspace.Entry) bool { return e.ID == before })
		if at < 0 {
			return false
		}
	}
	if source == target {
		if from < at {
			at--
		}
		if from == at {
			return false
		}
	}
	*source = slices.Delete(*source, from, from+1)
	// Removing a preceding sibling can relocate the destination folder itself.
	target = children()
	*target = slices.Insert(*target, at, entry)
	return true
}
