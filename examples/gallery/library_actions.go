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
		{Label: "从模板新建", Icon: "layout", Children: []ui.MenuItem{
			{Label: "山间行记", Icon: "kind-markdown", OnSelect: func() { g.fromTemplate(c, parent, "notes.md") }},
			{Label: "溪谷观察", Icon: "kind-doc", OnSelect: func() { g.fromTemplate(c, parent, "field.xml") }},
			{Label: "出行物资", Icon: "kind-datatable", OnSelect: func() { g.fromTemplate(c, parent, "supplies.sqlite") }},
			{Label: "路线图", Icon: "kind-board", OnSelect: func() { g.fromTemplate(c, parent, "route.excalidraw") }},
		}},
		{Label: "导入", Icon: "import", Children: []ui.MenuItem{
			{Label: "导入 Markdown 文件…", Icon: "doc-md", Disabled: pick, OnSelect: func() { g.importMarkdown(c, parent) }},
			{Label: "导入文件夹…", Icon: "folder", Description: "复制一份进来，原文件夹保持原样", Disabled: pick, OnSelect: func() { g.importFolder(c, parent) }},
			{Label: "从其他应用导入…", Icon: "import", Disabled: true},
			{Label: "导入 DocxXML…", Icon: "doc", Disabled: pick, OnSelect: func() { g.openQuietFiles(c, parent, "xml") }},
			{Label: "打开 Quiet 文件…", Icon: "folder-open", Disabled: pick, OnSelect: func() {
				g.openQuietFiles(c, parent, "xml", "md", "markdown", "mdown", "mdx", "excalidraw", "sqlite", "html", "htm", "base")
			}},
			{Label: "从 CSV 新建数据库…", Icon: "table-import", Disabled: pick, OnSelect: func() { g.importCSV(c, parent) }},
		}},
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
	parent, _ := g.library.parentOf(item)
	g.moveToSig.Set(g.folderPath(parent))
	cp := item
	g.movingSig.Set(&cp)
}

func (g *gallery) askDelete(item folder.Item) {
	cp := item
	g.deletingSig.Set(&cp)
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
	ui.DialogFor(g.movingSig, func(moving *folder.Item) (string, ui.DialogProps) {
		item, lib := *moving, &g.library.library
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
		return "移动“" + g.library.itemTitle(item) + "”", ui.DialogProps{Body: func() {
			ui.Select(g.moveToSig, paths, ui.FieldProps{AriaLabel: "目标文件夹"}).Style(style.Width(style.Fill))
		}, Footer: func() {
			ui.Button("取消", ui.ButtonProps{Variant: ui.ButtonGhost}).OnClick(func() {
				g.movingSig.Set(nil)
			})
			ui.Button("移动", ui.ButtonProps{
				DisabledWhen: func() bool {
					dest, ok := targets[g.moveToSig.Get()]
					return !ok || dest == parent
				},
			}).OnClick(func() {
				dest, ok := targets[g.moveToSig.Peek()]
				if ok && dest != parent && lib.Place(item, dest, folder.Item{}) {
					g.movingSig.Set(nil)
					g.bumpLibrary()
				}
			})
		}}
	})
}

// deleteDialog confirms a deletion. The library lives in memory, so the
// items do not go to a trash.
func (g *gallery) deleteDialog() {
	ui.DialogFor(g.deletingSig, func(deleting *folder.Item) (string, ui.DialogProps) {
		item := *deleting
		what := "这篇文档"
		if item.IsFolder {
			what = "这个文件夹和其中的全部内容"
		}
		return "删除“" + g.library.itemTitle(item) + "”？", ui.DialogProps{Description: what + "会从本窗口的示例资料中移除，无法撤销。", Footer: func() {
			ui.Button("取消", ui.ButtonProps{Variant: ui.ButtonGhost}).OnClick(func() {
				g.deletingSig.Set(nil)
			})
			ui.Button("删除", ui.ButtonProps{Variant: ui.ButtonDestructive}).OnClick(func() {
				g.remove(item)
				g.deletingSig.Set(nil)
			})
		}}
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
			s.forgetOrder(id)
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
	g.tabs.closed = slices.DeleteFunc(g.tabs.closed, routeGone)
	g.tabs.pages.Set(slices.DeleteFunc(slices.Clone(g.tabs.pages.Peek()), func(t openTab) bool { return routeGone(t.page) }))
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
	g.syncTabs(g.history[g.position], false)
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

type importedMarkdown struct {
	name  string
	title string
	lines []string
	err   error
}

type importedTreeEntry struct {
	path       string
	parentPath string
	name       string
	title      string
	isDir      bool
	lines      []string
}

func loadMarkdownFile(path string) importedMarkdown {
	data, err := readImport(path)
	if err != nil {
		return importedMarkdown{name: filepath.Base(path), err: err}
	}
	base := filepath.Base(path)
	return importedMarkdown{
		name:  base,
		title: strings.TrimSuffix(base, filepath.Ext(path)),
		lines: strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"),
	}
}

func (g *gallery) appendImportedMarkdown(doc importedMarkdown, parent string, now time.Time) error {
	if doc.err != nil {
		return doc.err
	}
	s := &g.library
	s.nextID++
	d := folder.Document{
		ID: fmt.Sprintf("import-%d", s.nextID), FolderID: parent,
		Created: now, Modified: now, Title: doc.title, Lines: doc.lines,
	}
	if !s.library.AddDocument(d) {
		return fmt.Errorf("无法导入 %s", doc.name)
	}
	s.markdown[d.ID] = true
	return nil
}

func (g *gallery) importMarkdown(c *mygo.Context, parent string) {
	g.files.open(false, []string{"md", "markdown", "mdown", "mdx"}, func(paths []string) {
		if len(paths) == 0 {
			return
		}
		picked := slices.Clone(paths)
		go func() {
			loaded := make([]importedMarkdown, len(picked))
			for i, path := range picked {
				loaded[i] = loadMarkdownFile(path)
			}
			c.Post(func() {
				if !g.folderExists(parent) {
					g.addNotice("目标文件夹已不存在，导入已取消")
					return
				}
				now := c.Now()
				for _, doc := range loaded {
					if err := g.appendImportedMarkdown(doc, parent, now); err != nil {
						g.addNotice(err.Error())
					}
				}
				g.bumpLibrary()
				g.openFolder(parent)
			})
		}()
	})
}

// importFolder copies a folder's subfolders and Markdown files into parent.
func (g *gallery) importFolder(c *mygo.Context, parent string) {
	g.files.open(true, nil, func(paths []string) {
		if len(paths) == 0 {
			return
		}
		root := paths[0]
		go func() {
			var entries []importedTreeEntry
			docs := 0
			walkErr := filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if path != root && strings.HasPrefix(e.Name(), ".") {
					if e.IsDir() {
						return fs.SkipDir
					}
					return nil
				}
				parentPath := ""
				if path != root {
					parentPath = filepath.Dir(path)
				}
				if e.IsDir() {
					entries = append(entries, importedTreeEntry{
						path: path, parentPath: parentPath, name: e.Name(), isDir: true,
					})
					return nil
				}
				if ext := strings.ToLower(filepath.Ext(path)); ext != ".md" && ext != ".markdown" && ext != ".mdown" && ext != ".mdx" {
					return nil
				}
				if docs++; docs > importFolderLimit {
					return fmt.Errorf("文件夹里的文档超过 %d 篇", importFolderLimit)
				}
				doc := loadMarkdownFile(path)
				if doc.err != nil {
					return doc.err
				}
				entries = append(entries, importedTreeEntry{
					path: path, parentPath: parentPath, name: doc.name, title: doc.title, lines: doc.lines,
				})
				return nil
			})
			c.Post(func() {
				if !g.folderExists(parent) {
					g.addNotice("目标文件夹已不存在，导入已取消")
					return
				}
				s := &g.library
				now := c.Now()
				made := map[string]string{}
				applyErr := walkErr
				for _, entry := range entries {
					dir := parent
					if entry.parentPath != "" {
						dir = made[entry.parentPath]
					}
					if entry.isDir {
						s.nextID++
						id := fmt.Sprintf("folder-%d", s.nextID)
						if !s.library.AddFolder(folder.Folder{ID: id, Title: entry.name}, dir, now) {
							applyErr = fmt.Errorf("无法创建文件夹 %s", entry.name)
							break
						}
						made[entry.path] = id
						continue
					}
					if err := g.appendImportedMarkdown(importedMarkdown{
						name: entry.name, title: entry.title, lines: entry.lines,
					}, dir, now); err != nil {
						applyErr = err
						break
					}
				}
				if applyErr != nil {
					g.addNotice("导入文件夹未完成：" + applyErr.Error())
				}
				g.bumpLibrary()
				if id := made[root]; id != "" {
					g.openFolder(id)
				}
			})
		}()
	})
}

type importedCSV struct {
	table *database.Table
	err   error
}

// importCSV makes a database from a CSV file: its first row names the text
// fields and each later row becomes a record.
func (g *gallery) importCSV(c *mygo.Context, parent string) {
	g.files.open(false, []string{"csv"}, func(paths []string) {
		if len(paths) == 0 {
			return
		}
		picked := slices.Clone(paths)
		go func() {
			loaded := make([]importedCSV, len(picked))
			for i, path := range picked {
				table, err := readCSV(path)
				loaded[i] = importedCSV{table: table, err: err}
			}
			c.Post(func() {
				if !g.folderExists(parent) {
					g.addNotice("目标文件夹已不存在，导入已取消")
					return
				}
				now := c.Now()
				for _, item := range loaded {
					if item.err != nil {
						g.addNotice(item.err.Error())
						continue
					}
					g.createTable(&g.library, parent, item.table, now)
				}
			})
		}()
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
