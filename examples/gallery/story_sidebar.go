package main

import (
	"slices"

	"github.com/egoist/mygo/style"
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

func sidebarMotionStory() {
	getTheme := theme.Bound()
	root := mygo.Column().Style(style.Width(style.Fill), style.Gap(12))
	if !root.Valid() {
		return
	}
	study := newSidebarStudy()
	s := &study
	rev := mygo.NewSignal[uint64](0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	selectPage := func(id string) {
		s.selected = id
		bump()
	}
	root.Children(func() {
		mygo.Text("拖动置顶文档可排序。把树中的文档停在折叠文件夹上可展开，松手移入，Esc 取消。").Style(
			style.FontSize(13),
			style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
		)
		mygo.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(18), style.Align(style.Start)).Children(func() {
			panel := mygo.Column().Style(style.Width(288), style.MaxWidth(style.Percent(100)), style.Height(434))
			theme.SurfaceFunc(panel,
				func() style.Color { return theme.Color(getTheme().Colors.Sidebar) },
				func() float32 { return 12 },
			).Children(func() {
				mygo.Row().Style(style.Width(style.Fill), style.Height(34), style.Align(style.Center), style.Padding(6, 22, 0)).Children(func() {
					mygo.Text("置顶").Style(
						style.FontSize(13), style.FontWeight(600),
						style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.Foreground) }),
					)
				})
				workspace.SidebarFunc(
					func() []workspace.Entry {
						rev.Get()
						return s.pins
					},
					func() workspace.SidebarProps {
						rev.Get()
						return workspace.SidebarProps{
							Selected: s.selected,
							OnSelect: selectPage,
							OnMove: func(id, parent, before string) bool {
								if parent != "" || !moveSidebarStoryEntry(&s.pins, id, parent, before) {
									return false
								}
								bump()
								return true
							},
						}
					},
				).Key("置顶").Style(
					style.NoShrink(true),
					style.Height(func() style.Length {
						rev.Get()
						return style.Px(float32(len(s.pins))*31 + 8)
					}),
				).Label("置顶文档")
				workspace.SidebarFunc(
					func() []workspace.Entry {
						rev.Get()
						return s.tree
					},
					func() workspace.SidebarProps {
						rev.Get()
						return workspace.SidebarProps{
							Selected: s.selected,
							Expanded: s.expanded,
							OnSelect: selectPage,
							OnMove: func(id, parent, before string) bool {
								if !moveSidebarStoryEntry(&s.tree, id, parent, before) {
									return false
								}
								bump()
								return true
							},
						}
					},
				).Key("文件树").Style(style.Grow(1), style.MinHeight(0)).Label("工作区文档")
			})
			mygo.Dynamic(func() {
				rev.Get()
				items, i := findSidebarStoryEntry(&s.tree, s.selected)
				if items == nil {
					return
				}
				entry := (*items)[i]
				mygo.Column().Style(style.Grow(1), style.MinWidth(150), style.Padding(12, 2), style.Gap(10)).Children(func() {
					mygo.Text(entry.Title).Style(
						style.FontSize(18), style.FontWeight(600),
						style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.PaperInk) }),
					)
					if entry.Children != nil {
						for _, child := range entry.Children {
							mygo.Text(child.Title).Style(style.FontSize(13))
						}
					} else {
						mygo.Text(s.pages[entry.ID]).Style(
							style.FontSize(14),
							style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.PaperInk) }),
						)
					}
				})
			})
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
