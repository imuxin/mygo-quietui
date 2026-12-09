package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/database"
	"github.com/imuxin/mygo-quietui/folder"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
)

// fileAccess is the window's native file picker and save panel. Each
// callback runs on the UI thread. Tests leave it nil, which disables the
// imports and downloads.
type fileAccess interface {
	open(directory bool, extensions []string, then func(paths []string))
	save(name string, data []byte, then func(error))
}

// Quiet's import limits: 2000 documents per folder import and 32 MB per file.
const (
	importFolderLimit = 2000
	importFileLimit   = 32 << 20
)

func (s *folderWorkspace) parentOf(item folder.Item) (string, bool) {
	if item.IsFolder {
		f, parent := s.library.LookupFolder(item.ID)
		return parent, f != nil
	}
	if d := s.library.LookupDocument(item.ID); d != nil {
		return d.FolderID, true
	}
	return "", false
}

func (s *folderWorkspace) documentGlyph(id string) icon.Name {
	d := s.library.LookupDocument(id)
	switch {
	case d == nil:
		return "doc"
	case d.Kind == folder.Database:
		return "database"
	case d.Kind == folder.Board:
		return "board"
	case s.markdown[id]:
		return "doc-md"
	}
	return "doc"
}

func (s *folderWorkspace) itemTitle(item folder.Item) string {
	if item.IsFolder {
		return s.folderTitle(item.ID)
	}
	if d := s.library.LookupDocument(item.ID); d != nil {
		return d.Title
	}
	return ""
}

func (g *gallery) folderExists(id string) bool {
	if id == "" {
		return true
	}
	f, _ := g.library.library.LookupFolder(id)
	return f != nil
}

// startRename opens the sidebar if hidden, unfolds ancestors so row is visible,
// and turns row's title into an inline text field (Quiet's start_rename).
func (g *gallery) startRename(row string, item folder.Item) {
	if _, ok := g.library.parentOf(item); !ok {
		return
	}
	g.setSideHidden(false)
	if g.compact {
		g.compactNavSig.Set(true)
	}
	if strings.HasPrefix(row, pinPrefix) {
		g.expanded[pinsID] = true
	} else {
		g.expanded[libFolder] = true
		parent, _ := g.library.parentOf(item)
		for hops := 0; parent != "" && hops <= len(g.library.library.Folders); hops++ {
			g.expanded[libFolder+parent] = true
			_, parent = g.library.library.LookupFolder(parent)
		}
	}
	g.renamingRow, g.renamingItem = row, item
	g.bumpTree()
}

func (g *gallery) finishRename(row, title string, commit bool, now time.Time) {
	if g.renamingRow != row {
		return
	}
	item := g.renamingItem
	g.renamingRow, g.renamingItem = "", folder.Item{}
	title = strings.TrimSpace(title)
	if !commit || title == "" {
		g.bumpTree()
		return
	}
	if item.IsFolder {
		g.library.library.RenameFolder(item.ID, title, now)
		g.bumpLibrary()
		return
	}
	if doc := g.library.library.LookupDocument(item.ID); doc != nil {
		doc.Title, doc.Modified = title, now
		g.bumpLibrary()
	}
}

// duplicate places "… 副本" right after the original. A folder is copied
// with everything inside it; copies of story documents show the same story.
func (s *folderWorkspace) duplicate(item folder.Item, now time.Time) {
	parent, ok := s.parentOf(item)
	if !ok {
		return
	}
	var made folder.Item
	if item.IsFolder {
		made = s.copyFolder(item.ID, parent, s.folderTitle(item.ID)+" 副本", now)
	} else {
		made = s.copyDocument(item.ID, parent, s.library.LookupDocument(item.ID).Title+" 副本", now)
	}
	items := s.library.Items(parent)
	var next folder.Item
	if i := slices.Index(items, item); i >= 0 && i+1 < len(items) {
		next = items[i+1]
	}
	if next != made {
		s.library.Place(made, parent, next)
	}
}

func (s *folderWorkspace) copyDocument(id, parent, title string, now time.Time) folder.Item {
	d := *s.library.LookupDocument(id)
	s.nextID++
	d.ID, d.FolderID, d.Title = fmt.Sprintf("%s-copy-%d", id, s.nextID), parent, title
	d.Lines, d.Rows = slices.Clone(d.Lines), slices.Clone(d.Rows)
	d.Created, d.Modified, d.Opened = now, now, time.Time{}
	s.library.AddDocument(d)
	s.storyID[d.ID], s.markdown[d.ID] = s.storyID[id], s.markdown[id]
	return folder.Item{ID: d.ID}
}

func (s *folderWorkspace) copyFolder(id, parent, title string, now time.Time) folder.Item {
	s.nextID++
	made := fmt.Sprintf("folder-%d", s.nextID)
	s.library.AddFolder(folder.Folder{ID: made, Title: title}, parent, now)
	for _, child := range s.library.Items(id) {
		if child.IsFolder {
			s.copyFolder(child.ID, made, s.folderTitle(child.ID), now)
		} else {
			s.copyDocument(child.ID, made, s.library.LookupDocument(child.ID).Title, now)
		}
	}
	return folder.Item{ID: made, IsFolder: true}
}

// createItems is Quiet's 新建 menu for parent: the kinds to make, each with
// its colored mark, then the ways to bring files in.
func (g *gallery) createItems(parent string) []ui.MenuItem {
	c := mygo.Current()
	s := &g.library
	pick := g.files == nil
	return []ui.MenuItem{
		{Label: "文档", Icon: "kind-doc", OnSelect: func() { g.draftDocument(parent, false) }},
		{Label: "Markdown", Icon: "kind-markdown", OnSelect: func() { g.draftDocument(parent, true) }},
		{Label: "数据库", Icon: "kind-datatable", OnSelect: func() { g.createTable(s, parent, nil, c.Now()) }},
		{Label: "画板", Icon: "kind-board", OnSelect: func() { g.createCanvas(s, parent, c.Now()) }},
		{Label: "文件夹", Icon: "kind-folder", OnSelect: func() { g.askFolder(parent) }},
		{Kind: ui.MenuSeparator},
		{Label: "导入 Markdown 文件…", Icon: "doc-md", Disabled: pick, OnSelect: func() { g.importMarkdown(parent) }},
		{Label: "导入文件夹…", Icon: "folder", Description: "复制一份进来，原文件夹保持原样", Disabled: pick, OnSelect: func() { g.importFolder(parent) }},
		{Label: "从其他应用导入…", Icon: "import", Disabled: true},
		{Label: "导入 DocxXML…", Icon: "doc", Disabled: true},
		{Label: "从 CSV 新建数据库…", Icon: "table-import", Disabled: pick, OnSelect: func() { g.importCSV(parent) }},
	}
}

func (g *gallery) draftDocument(parent string, markdown bool) {
	g.openFolder(parent)
	g.library.newDocument(parent, markdown)
}

func (g *gallery) askFolder(parent string) {
	g.folderParent = parent
	g.folderNameSig.Set("")
	g.newFolderSig.Set(true)
}

func (g *gallery) askMove(item folder.Item) {
	g.moving = &item
	parent, _ := g.library.parentOf(item)
	g.moveToSig.Set(g.folderPath(parent))
	g.movingRevSig.Set(g.movingRevSig.Peek() + 1)
	g.movingOpenSig.Set(true)
}

func (g *gallery) askDelete(item folder.Item) {
	g.deleting = &item
	g.deletingRevSig.Set(g.deletingRevSig.Peek() + 1)
	g.deletingOpenSig.Set(true)
}

// folderPath names a folder by its path from 我的文档, as the move dialog lists it.
func (g *gallery) folderPath(id string) string {
	path := g.library.folderTitle("")
	var names []string
	for hops := 0; id != "" && hops <= len(g.library.library.Folders); hops++ {
		names = append(names, g.library.folderTitle(id))
		_, id = g.library.library.LookupFolder(id)
	}
	for _, name := range slices.Backward(names) {
		path += " / " + name
	}
	return path
}

// moveDialog asks where to move one item, listing every folder that can take it.
func (g *gallery) moveDialog() {
	mygo.Watch(g.movingOpenSig.Get, func(open, _ bool) {
		if !open {
			g.moving = nil
		}
	})
	mygo.DynamicOn(g.movingRevSig.Get, func(_ uint64) {
		if g.moving == nil {
			return
		}
		item, lib := *g.moving, &g.library.library
		targets := map[string]string{g.folderPath(""): ""}
		paths := []string{g.folderPath("")}
		for _, f := range lib.Folders {
			if lib.CanPlace(item, f.ID) {
				path := g.folderPath(f.ID)
				targets[path] = f.ID
				paths = append(paths, path)
			}
		}
		slices.Sort(paths[1:])
		parent, _ := g.library.parentOf(item)
		ui.Dialog(g.movingOpenSig, "移动“"+g.library.itemTitle(item)+"”", ui.DialogProps{Body: func() {
			ui.Select(g.moveToSig, paths, ui.FieldProps{AriaLabel: "目标文件夹"}).Style(style.Width(style.Fill))
		}, Footer: func() {
			ui.Button("取消", ui.ButtonProps{Variant: ui.ButtonGhost}).OnClick(func() {
				g.movingOpenSig.Set(false)
			})
			ui.Button("移动", ui.ButtonProps{
				DisabledWhen: func() bool {
					dest, ok := targets[g.moveToSig.Get()]
					return !ok || dest == parent
				},
			}).OnClick(func() {
				dest, ok := targets[g.moveToSig.Peek()]
				if ok && dest != parent && lib.Place(item, dest, folder.Item{}) {
					g.movingOpenSig.Set(false)
					g.bumpLibrary()
				}
			})
		}})
	})
}

// deleteDialog confirms a deletion. The library lives in memory, so the
// items do not go to a trash.
func (g *gallery) deleteDialog() {
	mygo.Watch(g.deletingOpenSig.Get, func(open, _ bool) {
		if !open {
			g.deleting = nil
		}
	})
	mygo.DynamicOn(g.deletingRevSig.Get, func(_ uint64) {
		if g.deleting == nil {
			return
		}
		item := *g.deleting
		what := "这篇文档"
		if item.IsFolder {
			what = "这个文件夹和其中的全部内容"
		}
		ui.Dialog(g.deletingOpenSig, "删除“"+g.library.itemTitle(item)+"”？", ui.DialogProps{Description: what + "会从本窗口的示例资料中移除，无法撤销。", Footer: func() {
			ui.Button("取消", ui.ButtonProps{Variant: ui.ButtonGhost}).OnClick(func() {
				g.deletingOpenSig.Set(false)
			})
			ui.Button("删除", ui.ButtonProps{Variant: ui.ButtonDestructive}).OnClick(func() {
				g.remove(item)
				g.deletingOpenSig.Set(false)
			})
		}})
	})
}

// remove deletes an item with the pins, history entries and unreferenced user
// stories that showed it, leaving a deleted page for the item's parent folder.
func (g *gallery) remove(item folder.Item) {
	s := &g.library
	parent, ok := s.parentOf(item)
	if !ok {
		return
	}
	gone := map[string]bool{rowOf(item): true}
	if item.IsFolder {
		for stack := []string{item.ID}; len(stack) > 0; {
			id := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, child := range s.library.Items(id) {
				gone[rowOf(child)] = true
				if child.IsFolder {
					stack = append(stack, child.ID)
				}
			}
		}
	}
	var stories []string
	for _, d := range s.library.Remove(item) {
		if story := s.storyID[d.ID]; story != "" {
			stories = append(stories, story)
		}
		delete(s.storyID, d.ID)
		delete(s.markdown, d.ID)
	}
	for _, story := range stories {
		if !g.byID[story].userCreated || s.storyReferenced(story) {
			continue
		}
		g.removeStory(story)
		gone[story] = true
	}
	g.pinned = slices.DeleteFunc(g.pinned, func(row string) bool { return gone[row] })
	if g.renamingRow != "" && gone[strings.TrimPrefix(g.renamingRow, pinPrefix)] {
		g.renamingRow, g.renamingItem = "", folder.Item{}
	}
	g.pruneHistory(gone, parent)
	g.bumpLibrary()
}

func (s *folderWorkspace) storyReferenced(story string) bool {
	for _, id := range s.storyID {
		if id == story {
			return true
		}
	}
	return false
}

func (g *gallery) pruneHistory(gone map[string]bool, parent string) {
	routeGone := func(r galleryRoute) bool {
		if gone[r.pageID] || gone[strings.TrimPrefix(r.row, pinPrefix)] {
			return true
		}
		return r.pageID == homeID && r.folderID != "" && gone[libFolder+r.folderID]
	}
	currentGone := routeGone(g.history[g.position])
	kept := make([]galleryRoute, 0, len(g.history))
	pos := 0
	for i, r := range g.history {
		if routeGone(r) {
			continue
		}
		if r.folderID != "" && gone[libFolder+r.folderID] {
			r.folderID = parent
		}
		if len(kept) > 0 && kept[len(kept)-1] == r {
			if i <= g.position {
				pos = len(kept) - 1
			}
			continue
		}
		kept = append(kept, r)
		if i <= g.position {
			pos = len(kept) - 1
		}
	}
	fallback := galleryRoute{pageID: homeID, folderID: parent, row: libFolder + parent}
	if len(kept) == 0 {
		g.history, g.position = []galleryRoute{fallback}, 0
		g.activate(fallback)
		g.routeSig.Set(fallback)
		return
	}
	g.history, g.position = kept, pos
	g.routeSig.Set(g.history[g.position])
	if currentGone {
		if r := g.history[g.position]; r.pageID == homeID && r.folderID == parent {
			g.activate(r)
		} else {
			g.navigate(fallback)
		}
	}
}

func (g *gallery) removeStory(id string) {
	delete(g.byID, id)
	g.stories = slices.DeleteFunc(g.stories, func(p story) bool { return p.ID == id })
	for i := range g.groups {
		g.groups[i].pages = slices.DeleteFunc(g.groups[i].pages, func(p story) bool { return p.ID == id })
	}
}

func (g *gallery) importMarkdown(parent string) {
	g.files.open(false, []string{"md", "markdown"}, func(paths []string) {
		if !g.folderExists(parent) {
			g.addNotice("目标文件夹已不存在，导入已取消")
			return
		}
		for _, path := range paths {
			if err := g.addMarkdown(path, parent); err != nil {
				g.addNotice(err.Error())
			}
		}
		g.bumpLibrary()
		g.openFolder(parent)
	})
}

func (g *gallery) addMarkdown(path, parent string) error {
	data, err := readImport(path)
	if err != nil {
		return err
	}
	s := &g.library
	s.nextID++
	now := time.Now()
	d := folder.Document{ID: fmt.Sprintf("import-%d", s.nextID), FolderID: parent, Created: now, Modified: now,
		Title: strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)), Lines: strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")}
	if !s.library.AddDocument(d) {
		return fmt.Errorf("无法导入 %s", filepath.Base(path))
	}
	s.markdown[d.ID] = true
	return nil
}

// importFolder copies a folder's subfolders and Markdown files into parent.
func (g *gallery) importFolder(parent string) {
	g.files.open(true, nil, func(paths []string) {
		if len(paths) == 0 {
			return
		}
		if !g.folderExists(parent) {
			g.addNotice("目标文件夹已不存在，导入已取消")
			return
		}
		root, s := paths[0], &g.library
		made := map[string]string{}
		docs := 0
		err := filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if path != root && strings.HasPrefix(e.Name(), ".") {
				if e.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			// WalkDir visits a directory before its contents.
			dir := parent
			if path != root {
				dir = made[filepath.Dir(path)]
			}
			if e.IsDir() {
				s.nextID++
				id := fmt.Sprintf("folder-%d", s.nextID)
				if !s.library.AddFolder(folder.Folder{ID: id, Title: e.Name()}, dir, time.Now()) {
					return fmt.Errorf("无法创建文件夹 %s", e.Name())
				}
				made[path] = id
				return nil
			}
			if ext := strings.ToLower(filepath.Ext(path)); ext != ".md" && ext != ".markdown" {
				return nil
			}
			if docs++; docs > importFolderLimit {
				return fmt.Errorf("文件夹里的文档超过 %d 篇", importFolderLimit)
			}
			return g.addMarkdown(path, dir)
		})
		if err != nil {
			g.addNotice("导入文件夹未完成：" + err.Error())
		}
		g.bumpLibrary()
		if id := made[root]; id != "" {
			g.openFolder(id)
		}
	})
}

// importCSV makes a database from a CSV file: its first row names the text
// fields and each later row becomes a record.
func (g *gallery) importCSV(parent string) {
	g.files.open(false, []string{"csv"}, func(paths []string) {
		if !g.folderExists(parent) {
			g.addNotice("目标文件夹已不存在，导入已取消")
			return
		}
		now := time.Now()
		for _, path := range paths {
			table, err := readCSV(path)
			if err != nil {
				g.addNotice(err.Error())
				continue
			}
			g.createTable(&g.library, parent, table, now)
		}
	})
}

func readCSV(path string) (*database.Table, error) {
	data, err := readImport(path)
	if err != nil {
		return nil, err
	}
	rows, err := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(data, []byte("\uFEFF")))).ReadAll()
	if err == nil && len(rows) == 0 {
		err = errors.New("文件是空的")
	}
	if err != nil {
		return nil, fmt.Errorf("%s 不是可读的 CSV：%w", filepath.Base(path), err)
	}
	t := &database.Table{Name: strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))}
	for i, name := range rows[0] {
		if name = strings.TrimSpace(name); name == "" {
			name = fmt.Sprintf("列 %d", i+1)
		}
		t.Fields = append(t.Fields, database.Field{Name: name, Kind: database.Text})
	}
	for i, row := range rows[1:] {
		r := database.Record{ID: fmt.Sprintf("r%d", i+1), Values: map[string]any{}}
		for j, f := range t.Fields {
			if j < len(row) {
				r.Values[f.Name] = row[j]
			}
		}
		t.Records = append(t.Records, r)
	}
	return t, nil
}

func readImport(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.Size() > importFileLimit {
		return nil, fmt.Errorf("%s 超过 32 MB，不是文档", filepath.Base(path))
	}
	return os.ReadFile(path)
}

// downloadMarkdown saves a document's title and text as a Markdown file.
func (g *gallery) downloadMarkdown(id string) {
	d := g.library.library.LookupDocument(id)
	if d == nil {
		return
	}
	text := strings.Join(d.Lines, "\n")
	if !g.library.markdown[id] {
		text = "# " + d.Title + "\n\n" + strings.Join(d.Lines, "\n\n")
	}
	g.files.save(d.Title+".md", []byte(text+"\n"), func(err error) {
		if err != nil {
			g.addNotice("下载未完成：" + err.Error())
		}
	})
}
