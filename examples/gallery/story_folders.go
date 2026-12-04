package main

import (
	"fmt"
	"strings"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	"github.com/imuxin/mygo-quietui/board/boardexample"
	"github.com/imuxin/mygo-quietui/document/sample"
	"github.com/imuxin/mygo-quietui/folder"
	"github.com/imuxin/mygo-quietui/theme"
	quiet "github.com/imuxin/mygo-quietui/ui"
)

// folderHome is the content below the shell's single 48-point header.
func (g *gallery) folderHome(c *mygo.Context) {
	if !c.Valid() {
		return
	}
	s := &g.library
	id := g.route().folderID
	root := mygo.Column(c.Key(id)).FillWidth().MinWidth(0).Gap(20).Padding(16, 24, 32).ContextMenu(s.viewMenu)
	s.order.TrackPage(root)
	openItem := func(item folder.Item) { g.openItem(s, item, c.Now()) }
	root.Children(func() {
		folder.Collection(c.Key("工作区文件"), folder.CollectionProps{
			Library: &s.library, FolderID: id, List: s.list, Order: s.order, OnPlace: s.library.Place,
			OnOpenFolder: func(id string) { openItem(folder.Item{ID: id, IsFolder: true}) }, OnOpenDocument: func(id string) { openItem(folder.Item{ID: id}) },
			Actions: folder.CardActions{NewDocument: func(parent string) { s.newDocument(parent, false) }, Menu: func(item folder.Item) []folder.MenuAction { return g.itemMenu(id, item, openItem) }},
		})
		if len(s.library.Items(id)) == 0 {
			mygo.Column(c).FillWidth().PaddingY(32).AlignItems(mygo.Center).Gap(12).Children(func() {
				mygo.Text(c, "这个文件夹还是空的").FontSize(14).TextColor(theme.Color(theme.Current(c).Colors.MutedForeground))
				if quiet.Button(c, "新建文档", quiet.ButtonProps{Icon: "plus", Variant: quiet.ButtonOutline, Size: quiet.SizeSM}).Clicked() {
					s.newDocument(id, false)
				}
			})
		}
	})
}

type folderWorkspace struct {
	library folder.Library
	storyID map[string]string
	// markdown marks the documents made or imported as Markdown files.
	markdown map[string]bool
	list     bool
	order    folder.Order
	draft    folderDraft
	nextID   int
}

type folderDraft struct {
	open, markdown bool
	item           folder.Item
	parent         string
	title, body    string
}

func (s *folderWorkspace) viewMenu(menu *mygo.Menu) {
	if menu.Item("宫格").Radio(!s.list).Chosen() {
		s.list = false
	}
	if menu.Item("列表").Radio(s.list).Chosen() {
		s.list = true
	}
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
		s.order.HoldVisit(item, s.library.Visit(item, now))
	}
	if item.IsFolder {
		g.navigate(galleryRoute{pageID: homeID, folderID: item.ID, row: row})
		return
	}
	if doc := s.library.LookupDocument(item.ID); doc != nil {
		if story := s.storyID[item.ID]; story != "" {
			g.navigate(galleryRoute{pageID: story, folderID: doc.FolderID, row: row})
			return
		}
		g.navigate(galleryRoute{pageID: homeID, folderID: doc.FolderID, row: row})
		s.draft = folderDraft{open: true, item: item, title: doc.Title, body: strings.Join(doc.Lines, "\n")}
	}
}

func (s *folderWorkspace) newDocument(parent string, markdown bool) {
	s.draft = folderDraft{open: true, parent: parent, markdown: markdown}
}

func (g *gallery) itemMenu(folderID string, item folder.Item, open func(folder.Item)) []folder.MenuAction {
	s := &g.library
	items := []folder.MenuAction{
		{Label: "打开", Run: func() { open(item) }},
		{Label: "重命名", Run: func() { g.startRename(rowOf(item), item) }},
	}
	if folderID != "" {
		_, parent := s.library.LookupFolder(folderID)
		items = append(items, folder.MenuAction{Label: "移到“" + s.folderTitle(parent) + "”", Run: func() { s.library.Place(item, parent, folder.Item{}) }})
	}
	return items
}

func (s *folderWorkspace) editDialog(c *mygo.Context, openFolder func(string)) {
	d := &s.draft
	if !d.open {
		return
	}
	heading := "新建文档"
	if d.markdown {
		heading = "新建 Markdown"
	}
	if d.item.ID != "" {
		heading = "编辑文档"
	}
	quiet.Dialog(c, &d.open, heading, quiet.DialogProps{
		Body: func() {
			quiet.Field(c, &d.title, quiet.FieldProps{AriaLabel: "标题", Placeholder: "标题"})
			if note := s.library.LookupDocument(d.item.ID); note != nil && note.Image != nil {
				w, h := note.Image.Size()
				mygo.Image(c, note.Image).FillWidth().AspectRatio(float32(w) / float32(h)).MaxHeight(180).Fit(mygo.Contain).Label(note.Title)
			}
			quiet.Textarea(c, &d.body, quiet.FieldProps{AriaLabel: "正文", Placeholder: "正文"})
		},
		Footer: func() {
			if quiet.Button(c, "取消", quiet.ButtonProps{Variant: quiet.ButtonGhost}).Clicked() {
				d.open = false
			}
			if quiet.Button(c, "保存", quiet.ButtonProps{Disabled: strings.TrimSpace(d.title) == ""}).Clicked() {
				s.saveDraft(c.Now(), openFolder)
			}
		},
	})
}

func (s *folderWorkspace) saveDraft(now time.Time, openFolder func(string)) {
	d := s.draft
	s.draft.open = false
	title := strings.TrimSpace(d.title)
	lines := strings.Split(d.body, "\n")
	if doc := s.library.LookupDocument(d.item.ID); doc != nil {
		doc.Title, doc.Modified, doc.Lines = title, now, lines
		return
	}
	s.nextID++
	id := fmt.Sprintf("note-%d", s.nextID)
	if s.library.AddDocument(folder.Document{ID: id, FolderID: d.parent, Title: title, Lines: lines, Created: now, Modified: now}) {
		s.markdown[id] = d.markdown
		openFolder(d.parent)
	}
}

func newFolderHome(guide, trip *board.State) folderWorkspace {
	s := folderWorkspace{storyID: map[string]string{}, markdown: map[string]bool{}}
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
	return []story{{ID: "folder-motion", Group: "动效", Title: "玻璃文件夹", Draw: func(c *mygo.Context) { folderMotionStory(c, &study) }}}
}

type folderStudyState struct {
	player   folder.Playback
	selected int
	current  string
	detail   string
}

func folderMotionStory(c *mygo.Context, study *folder.Library) {
	root := mygo.Column(c).FillWidth().MinWidth(0).Gap(14)
	if !root.Valid() {
		return
	}
	s := mygo.Local(root, "folder study", func() folderStudyState { return folderStudyState{} })
	sequences := [...]folder.Sequence{folder.Hover, folder.Drop, folder.Return, folder.Reentry}
	labels := []string{"悬停与按压", "拖入", "退回", "离开再进入"}
	seek := func(n int) {
		s.current, s.detail = "", ""
		s.player.Seek(sequences[s.selected], n)
	}
	root.Children(func() {
		if w := root.Bounds().W; w > 0 && w < 320 {
			label := labels[s.selected]
			if quiet.Select(c, &label, labels, quiet.FieldProps{AriaLabel: "动效片段"}).Changed() {
				for i, value := range labels {
					if value == label {
						s.selected = i
					}
				}
				seek(0)
			}
		} else if quiet.Segmented(c, &s.selected, []quiet.Segment{{Label: labels[0]}, {Label: labels[1]}, {Label: labels[2]}, {Label: labels[3]}}, quiet.ControlProps{AriaLabel: "动效片段"}).Changed() {
			seek(0)
		}
		seq := sequences[s.selected]
		_, frame, playing := s.player.FrameAt(c.Now())
		mygo.Row(c).FillWidth().Wrap().AlignItems(mygo.Center).Gap(8).Children(func() {
			if playing {
				if quiet.Button(c, "暂停", quiet.ButtonProps{Icon: "pause", Variant: quiet.ButtonOutline, Size: quiet.SizeSM}).Clicked() {
					seek(frame)
				}
			} else if quiet.Button(c, "重播", quiet.ButtonProps{Icon: "play", Variant: quiet.ButtonOutline, Size: quiet.SizeSM}).Clicked() {
				s.current, s.detail = "", ""
				s.player.Replay(seq)
			}
			if quiet.IconButton(c, "chevron-left", "上一帧", quiet.ButtonProps{Variant: quiet.ButtonGhost, Size: quiet.SizeSM, Disabled: frame <= 0}).Clicked() {
				seek(frame - 1)
			}
			if quiet.IconButton(c, "chevron-right", "下一帧", quiet.ButtonProps{Variant: quiet.ButtonGhost, Size: quiet.SizeSM, Disabled: frame >= folder.LastFrame}).Clicked() {
				seek(frame + 1)
			}
			value := float64(frame)
			if mygo.Slider(c, &value, 0, folder.LastFrame).Step(1).Width(132).Label("动效帧").Changed() {
				seek(int(value))
			}
			mygo.Text(c, fmt.Sprintf("%d / %d 帧", frame, folder.LastFrame)).FontSize(12).TextColor(theme.Color(theme.Current(c).Colors.MutedForeground))
			if quiet.Button(c, "重置实操", quiet.ButtonProps{Variant: quiet.ButtonGhost, Size: quiet.SizeSM}).Clicked() {
				s.player.Live()
				s.current, s.detail = "", ""
			}
		})
		mygo.Column(c).FillWidth().MinWidth(0).Padding(14, 12, 20).Gap(12).Children(func() {
			if s.current != "" && quiet.Button(c, "返回上一级", quiet.ButtonProps{Icon: "chevron-left", Variant: quiet.ButtonGhost, Size: quiet.SizeSM}).Clicked() {
				s.current, s.detail = "", ""
			}
			folder.MotionStudy(c, folder.CollectionProps{Library: study, FolderID: s.current,
				OnOpenFolder: func(id string) { s.current, s.detail = id, "" }, OnOpenDocument: func(id string) {
					if d := study.LookupDocument(id); d != nil {
						s.detail = d.Title + "\n" + strings.Join(d.Lines, "\n")
					}
				},
			}, &s.player)
		})
		if s.detail != "" {
			mygo.Text(c, s.detail).FontSize(13)
		}
	})
}
