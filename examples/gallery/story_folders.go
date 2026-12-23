package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/imuxin/mygo-quietui/document"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	"github.com/imuxin/mygo-quietui/board/boardexample"
	"github.com/imuxin/mygo-quietui/document/sample"
	"github.com/imuxin/mygo-quietui/folder"
	"github.com/imuxin/mygo-quietui/theme"
	quiet "github.com/imuxin/mygo-quietui/ui"
)

// folderHome is the content below the shell's single 48-point header.
func (g *gallery) folderHome(id string, paneSize mygo.Reader[mygo.Size]) {
	c := mygo.Current()
	getTheme := theme.Bound()
	s := &g.library
	root := mygo.Column().Key(id).Style(
		style.Width(style.Fill), style.MinWidth(0), style.Gap(20), style.Padding(16, 24, 32),
	).ContextMenu(s.viewMenu)
	s.orders.Global.TrackPage(root)
	openItem := func(item folder.Item) { g.openItem(s, item, c.Now()) }
	isEmpty := func() bool {
		g.collectionRevSig.Get()
		g.treeRevSig.Get()
		s.orderRevSig.Get()
		return len(s.library.Items(id)) == 0
	}
	root.Children(func() {
		mygo.Dynamic(func() {
			list := s.listSig.Get()
			s.orderRevSig.Get()
			g.collectionRevSig.Get()
			var initialWidth float32
			if paneSize != nil {
				if pw := paneSize.Peek().Width; pw > 48 {
					initialWidth = pw - 48
				}
			}
			folder.Collection(folder.CollectionProps{
				Library:        &s.library,
				FolderID:       id,
				List:           list,
				Order:          *s.orders.For(id),
				Width:          initialWidth,
				OnOpenFolder:   func(childID string) { openItem(folder.Item{ID: childID, IsFolder: true}) },
				OnOpenDocument: func(docID string) { openItem(folder.Item{ID: docID}) },
				OnPlace: func(item folder.Item, parent string, before folder.Item) bool {
					if !s.library.Place(item, parent, before) {
						return false
					}
					g.bumpTree()
					return true
				},
				Actions: folder.CardActions{
					NewDocument: func(parent string) { s.newDocument(parent, false) },
					Menu:        func(item folder.Item) []folder.MenuAction { return g.itemMenu(id, item, openItem) },
				},
			}).Key("工作区文件")
		})
		mygo.Show(isEmpty, func() {
			mygo.Column().Style(style.Width(style.Fill), style.Padding(32, 0, 32, 0), style.Align(style.Center), style.Gap(12)).Children(func() {
				mygo.Text("这个文件夹还是空的").Style(
					style.FontSize(14),
					style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
				)
				quiet.Button("新建文档", quiet.ButtonProps{Icon: "plus", Variant: quiet.ButtonOutline, Size: quiet.SizeSM}).OnClick(func() {
					s.newDocument(id, false)
				})
			})
		})
	})
}

type folderWorkspace struct {
	library folder.Library
	storyID map[string]string
	// markdown marks the documents made or imported as Markdown files.
	markdown map[string]bool
	list     bool
	orders   folder.Orders
	nextID   int

	listSig       *mygo.Signal[bool]
	orderRevSig   *mygo.Signal[uint64]
	draftSig      *mygo.Signal[*folderDraft]
	draftTitleSig *mygo.Signal[string]
	draftBodySig  *mygo.Signal[string]
}

type folderDraft struct {
	markdown    bool
	item        folder.Item
	parent      string
	title, body string
}

func (s *folderWorkspace) setList(v bool) {
	s.list = v
	s.listSig.Set(v)
}

func (s *folderWorkspace) bumpOrder() {
	s.orderRevSig.Set(s.orderRevSig.Peek() + 1)
}

func (s *folderWorkspace) openDraft(d folderDraft) {
	s.draftTitleSig.Set(d.title)
	s.draftBodySig.Set(d.body)
	cp := d
	s.draftSig.Set(&cp)
}

func (s *folderWorkspace) viewMenu(menu *mygo.Menu) {
	menu.Item("宫格").Checked(!s.list).OnClick(func() { s.setList(false) })
	menu.Item("列表").Checked(s.list).OnClick(func() { s.setList(true) })
}

func (s *folderWorkspace) folderTitle(id string) string {
	if f, _ := s.library.LookupFolder(id); f != nil {
		return f.Title
	}
	return "我的文档"
}

func (g *gallery) openItem(s *folderWorkspace, item folder.Item, now time.Time) {
	g.openItemAt(s, item, now, rowOf(item))
}

// openItemAt opens a library item from the sidebar row that names it. A
// document without a story opens in the editing dialog over its folder.
func (g *gallery) openItemAt(s *folderWorkspace, item folder.Item, now time.Time, row string) {
	if item.ID != "" {
		parent, _ := s.parentOf(item)
		s.orders.For(parent).HoldVisit(item, s.library.Visit(item, now))
	}
	if item.IsFolder {
		g.navigate(galleryRoute{pageID: homeID, folderID: item.ID, row: row})
		return
	}
	if doc := s.library.LookupDocument(item.ID); doc != nil {
		story := s.storyID[item.ID]
		if story == "" && s.isMarkdown(item.ID) {
			story = g.markdownStory(doc)
		}
		if story != "" {
			g.navigate(galleryRoute{pageID: story, folderID: doc.FolderID, row: row})
			return
		}
		g.navigate(galleryRoute{pageID: homeID, folderID: doc.FolderID, row: row})
		s.openDraft(folderDraft{item: item, title: doc.Title, body: strings.Join(doc.Lines, "\n")})
	}
}

func (s *folderWorkspace) newDocument(parent string, markdown bool) {
	s.openDraft(folderDraft{parent: parent, markdown: markdown})
}

func (g *gallery) itemMenu(folderID string, item folder.Item, open func(folder.Item)) []folder.MenuAction {
	s := &g.library
	items := []folder.MenuAction{
		{Label: "打开", Run: func() { open(item) }},
		{Label: "重命名", Run: func() { g.startRename(rowOf(item), item) }},
	}
	if folderID != "" {
		_, parent := s.library.LookupFolder(folderID)
		items = append(items, folder.MenuAction{Label: "移到“" + s.folderTitle(parent) + "”", Run: func() {
			if s.library.Place(item, parent, folder.Item{}) {
				g.bumpLibrary()
			}
		}})
	}
	return items
}

func (s *folderWorkspace) editDialog(openFolder func(string), onMutate func()) {
	c := mygo.Current()
	quiet.DialogFor(s.draftSig, func(d *folderDraft) (string, quiet.DialogProps) {
		heading := "新建文档"
		if d.markdown {
			heading = "新建 Markdown"
		}
		if d.item.ID != "" {
			heading = "编辑文档"
		}
		return heading, quiet.DialogProps{
			Body: func() {
				quiet.Field(s.draftTitleSig, quiet.FieldProps{AriaLabel: "标题", Placeholder: "标题"})
				if note := s.library.LookupDocument(d.item.ID); note != nil && note.Image != nil {
					w, h := note.Image.Size()
					mygo.Image(note.Image).Fit(mygo.Contain).Style(
						style.Width(style.Fill),
						style.AspectRatio(float32(w)/float32(h)),
						style.MaxHeight(180),
					).Label(note.Title)
				}
				if d.markdown || s.isMarkdown(d.item.ID) {
					document.MarkdownEditor(s.draftBodySig).Style(style.Height(260), style.Grow(0))
				} else {
					quiet.Textarea(s.draftBodySig, quiet.FieldProps{AriaLabel: "正文", Placeholder: "正文"})
				}
			},
			Footer: func() {
				quiet.Button("取消", quiet.ButtonProps{Variant: quiet.ButtonGhost}).OnClick(func() {
					s.draftSig.Set(nil)
				})
				quiet.Button("保存", quiet.ButtonProps{
					DisabledWhen: func() bool { return strings.TrimSpace(s.draftTitleSig.Get()) == "" },
				}).OnClick(func() {
					s.saveDraft(*d, c.Now(), openFolder, onMutate)
				})
			},
		}
	})
}

func (s *folderWorkspace) saveDraft(d folderDraft, now time.Time, openFolder func(string), onMutate func()) {
	s.draftSig.Set(nil)
	title := strings.TrimSpace(s.draftTitleSig.Peek())
	lines := strings.Split(s.draftBodySig.Peek(), "\n")
	if doc := s.library.LookupDocument(d.item.ID); doc != nil {
		doc.Title, doc.Modified, doc.Lines = title, now, lines
		if onMutate != nil {
			onMutate()
		}
		return
	}
	s.nextID++
	id := fmt.Sprintf("note-%d", s.nextID)
	if s.library.AddDocument(folder.Document{ID: id, FolderID: d.parent, Title: title, Lines: lines, Created: now, Modified: now}) {
		s.markdown[id] = d.markdown
		if onMutate != nil {
			onMutate()
		}
		openFolder(d.parent)
	}
}

func newFolderHome(guide, trip *board.State) folderWorkspace {
	s := folderWorkspace{
		storyID:       map[string]string{},
		markdown:      map[string]bool{},
		listSig:       mygo.NewSignal(false),
		orderRevSig:   mygo.NewSignal[uint64](0),
		draftSig:      mygo.NewSignal[*folderDraft](nil),
		draftTitleSig: mygo.NewSignal(""),
		draftBodySig:  mygo.NewSignal(""),
	}
	stamp := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)
	addFolder := func(id, title, parent string, daysAgo int) {
		s.library.AddFolder(folder.Folder{ID: id, Title: title}, parent, stamp.AddDate(0, 0, -daysAgo))
	}
	addFolder("journal", "写作手记", "", 45)
	addFolder("research", "田野资料", "", 35)
	addFolder("studio", "设计工作室", "", 40)
	addFolder("visits", "实地访谈", "research", 32)
	s.library.Visit(folder.Item{ID: "research", IsFolder: true}, stamp.Add(-time.Hour))
	add := func(route string, d folder.Document) {
		s.storyID[d.ID] = route
		d.Modified = stamp.AddDate(0, 0, -len(s.storyID))
		d.Created = stamp.AddDate(0, 0, -30+len(s.storyID))
		s.library.AddDocument(d)
	}
	pages := sample.Pages(stamp, nil, nil)
	chapter := func(route, id, parent string) {
		page := pages[route]
		d := folder.Document{ID: id, Title: page.Title.String(), FolderID: parent}
		if page.Cover != nil {
			d.Image = page.Cover.Bitmap
		}
		for _, block := range page.Blocks {
			if text := block.Text.String(); text != "" {
				d.Lines = append(d.Lines, text)
			}
			if len(d.Lines) == 9 {
				break
			}
		}
		add(route, d)
	}
	chapter("doc-media", "morning-notes", "journal")
	chapter("doc-inline", "listening", "journal")
	chapter("doc-columns", "reading", "journal")
	add("", folder.Document{ID: "field-photo", FolderID: "visits", Title: "山峦全景", Image: boardexample.Image(boardexample.TripPhoto), Lines: []string{"走访笔记", "山脚的溪流绕过村口，两侧是刚收完茶的坡地。", "下周再访，记录同一条路线的晨雾。"}})
	chapter("doc-outline", "meeting", "visits")
	week := readingWeekTable()
	rows := [][2]string{{"书名", "状态"}}
	for _, r := range week.Records {
		rows = append(rows, [2]string{fmt.Sprint(r.Values["书名"]), fmt.Sprint(r.Values["状态"])})
	}
	add("database-block", folder.Document{ID: "interviews", Title: week.Name, Kind: folder.Database, FolderID: "research", Rows: rows})
	add("board-block", folder.Document{ID: "moodboard", FolderID: "studio", Title: "想法与计划", Kind: folder.Board, Thumbnail: guide.Thumbnail(nil)})
	add("folder-motion", folder.Document{ID: "glass-study", Title: "玻璃文件夹动效", FolderID: "studio", Lines: []string{"三张纸依次抬起，前片向外展开。", "在文件夹上方松手，看纸页落入夹口。"}})
	chapter("doc-writing", "loose-draft", "")
	books := readingListTable()
	rows = [][2]string{{"书名", "作者"}}
	for _, r := range books.Records[:min(8, len(books.Records))] {
		rows = append(rows, [2]string{fmt.Sprint(r.Values["书名"]), fmt.Sprint(r.Values["作者"])})
	}
	add("database-grid", folder.Document{ID: "loose-grid", Title: books.Name, Kind: folder.Database, Rows: rows})
	add("board-canvas", folder.Document{ID: "loose-board", Title: "山里的周末", Kind: folder.Board, Thumbnail: trip.Thumbnail(boardexample.Image)})
	return s
}

func folderStories(home *folder.Library) []story {
	journal, _ := home.LookupFolder("journal")
	study := folder.Library{Folders: []folder.Folder{*journal}, Documents: append(home.Contents("journal"), *home.LookupDocument("loose-draft"))}
	return []story{{ID: "folder-motion", Group: "动效", Title: "玻璃文件夹", Draw: func() { folderMotionStory(&study) }}}
}

func folderMotionStory(study *folder.Library) {
	c := mygo.Current()
	getTheme := theme.Bound()
	root := mygo.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(14))
	if !root.Valid() {
		return
	}
	rootSize := root.Size()
	player := &folder.Playback{}
	selected := mygo.NewSignal(0)
	selectedLabel := mygo.NewSignal("悬停与按压")
	current := mygo.NewSignal("")
	detail := mygo.NewSignal("")
	sliderVal := mygo.NewSignal(0.0)

	sequences := [...]folder.Sequence{folder.Hover, folder.Drop, folder.Return, folder.Reentry}
	labels := []string{"悬停与按压", "拖入", "退回", "离开再进入"}
	seek := func(n int) {
		current.Set("")
		detail.Set("")
		player.Seek(sequences[selected.Peek()], n)
	}
	curFrame := func() (int, bool) {
		_, f, playing := player.FrameAt(c.Now())
		return f, playing
	}
	mygo.Watch(func() int {
		f, _ := curFrame()
		return f
	}, func(f, _ int) {
		sliderVal.Set(float64(f))
	})

	root.Children(func() {
		narrow := mygo.NewMemo(func() bool {
			w := rootSize.Get().Width
			return w > 0 && w < 320
		})
		mygo.Show(narrow, func() {
			quiet.Select(selectedLabel, labels, quiet.FieldProps{AriaLabel: "动效片段"}).OnChange(func() {
				v := selectedLabel.Peek()
				for i, label := range labels {
					if label == v {
						selected.Set(i)
						break
					}
				}
				seek(0)
			})
		}, func() {
			quiet.Segmented(selected, []quiet.Segment{
				{Label: labels[0]}, {Label: labels[1]}, {Label: labels[2]}, {Label: labels[3]},
			}, quiet.ControlProps{AriaLabel: "动效片段"}).OnChange(func() {
				selectedLabel.Set(labels[selected.Peek()])
				seek(0)
			})
		})

		mygo.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Gap(8)).Children(func() {
			mygo.Show(func() bool {
				_, playing := curFrame()
				return playing
			}, func() {
				quiet.Button("暂停", quiet.ButtonProps{Icon: "pause", Variant: quiet.ButtonOutline, Size: quiet.SizeSM}).OnClick(func() {
					f, _ := curFrame()
					seek(f)
				})
			}, func() {
				quiet.Button("重播", quiet.ButtonProps{Icon: "play", Variant: quiet.ButtonOutline, Size: quiet.SizeSM}).OnClick(func() {
					current.Set("")
					detail.Set("")
					player.Replay(sequences[selected.Peek()])
				})
			})
			quiet.IconButton("chevron-left", "上一帧", quiet.ButtonProps{
				Variant:      quiet.ButtonGhost,
				Size:         quiet.SizeSM,
				DisabledWhen: func() bool { f, _ := curFrame(); return f <= 0 },
			}).OnClick(func() {
				f, _ := curFrame()
				seek(f - 1)
			})
			quiet.IconButton("chevron-right", "下一帧", quiet.ButtonProps{
				Variant:      quiet.ButtonGhost,
				Size:         quiet.SizeSM,
				DisabledWhen: func() bool { f, _ := curFrame(); return f >= folder.LastFrame },
			}).OnClick(func() {
				f, _ := curFrame()
				seek(f + 1)
			})
			mygo.StepSlider(sliderVal, 0, folder.LastFrame, 1).Style(style.Width(132)).Label("动效帧").OnChange(func() {
				seek(int(sliderVal.Peek()))
			})
			mygo.Text(func() string {
				f, _ := curFrame()
				return fmt.Sprintf("%d / %d 帧", f, folder.LastFrame)
			}).Style(
				style.FontSize(12),
				style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
			)
			quiet.Button("重置实操", quiet.ButtonProps{Variant: quiet.ButtonGhost, Size: quiet.SizeSM}).OnClick(func() {
				player.Live()
				current.Set("")
				detail.Set("")
			})
		})

		mygo.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12), style.Padding(14, 12, 20)).Children(func() {
			mygo.Show(func() bool { return current.Get() != "" }, func() {
				quiet.Button("返回上一级", quiet.ButtonProps{Icon: "chevron-left", Variant: quiet.ButtonGhost, Size: quiet.SizeSM}).OnClick(func() {
					current.Set("")
					detail.Set("")
				})
			})
			mygo.DynamicOn(current.Get, func(folderID string) {
				folder.MotionStudy(folder.CollectionProps{
					Library:  study,
					FolderID: folderID,
					OnOpenFolder: func(id string) {
						current.Set(id)
						detail.Set("")
					},
					OnOpenDocument: func(id string) {
						if d := study.LookupDocument(id); d != nil {
							detail.Set(d.Title + "\n" + strings.Join(d.Lines, "\n"))
						}
					},
				}, player)
			})
		})

		mygo.Show(func() bool { return detail.Get() != "" }, func() {
			mygo.Text(detail).Style(style.FontSize(13))
		})
	})
}

func (s *folderWorkspace) newID(prefix string) string {
	s.nextID++
	return fmt.Sprintf("%s-%d", prefix, s.nextID)
}
func (s *folderWorkspace) setStory(id, story string)           { s.storyID[id] = story }
func (s *folderWorkspace) document(id string) *folder.Document { return s.library.LookupDocument(id) }
func (s *folderWorkspace) isMarkdown(id string) bool           { return s.markdown[id] }

func (s *folderWorkspace) forgetOrder(id string)     { s.orders.Forget(id) }
func (s *folderWorkspace) storyFor(id string) string { return s.storyID[id] }
