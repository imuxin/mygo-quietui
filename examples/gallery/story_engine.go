package main

import (
	"strings"

	"github.com/imuxin/mygo-quietui/theme"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/document"
	"github.com/imuxin/mygo-quietui/engine"
	"github.com/imuxin/mygo-quietui/engine/sample"
	"github.com/imuxin/mygo-quietui/folder"
)

func (g *gallery) fileStories() []story {
	stories := []story{{ID: "engine-edit", Title: "正文编辑与插入", Group: "文件渲染", Draw: sample.Editing}}
	for _, spec := range []struct{ id, title, name string }{
		{"engine-markdown", "山间行记 · Markdown", "notes.md"},
		{"engine-docxml", "溪谷观察 · DocxXML", "field.xml"},
		{"engine-sqlite", "出行物资 · SQLite", "supplies.sqlite"},
		{"engine-board", "路线图 · Excalidraw", "route.excalidraw"},
	} {
		var file *engine.File
		stories = append(stories, story{ID: spec.id, Title: spec.title, Group: "文件渲染", viewport: true, Draw: func() {
			if file == nil {
				loaded, err := sample.Load(spec.name)
				if err != nil {
					mygo.Text(err.Error()).Role(mygo.RoleAlert)
					return
				}
				file = loaded
				if file.Page != nil {
					file.Page.Title = document.Plain(spec.title)
				}
			}
			if file.Page == nil {
				mygo.Text(spec.title).Role(mygo.RoleHeading).Level(1).Style(s.Padding(16, 24), s.FontSize(24), s.FontWeight(600))
			}
			g.renderFile(file)
		}})
	}
	return stories
}

func (g *gallery) renderFile(file *engine.File) {
	file.View(mygo.Untrack(g.prefs.Reading))
}

// The file picker and parsing are independent of the lifetime of the menu.
// Files are read in the background. Only the window mounts the result.
func (g *gallery) openQuietFiles(c *mygo.Context, parent string, extensions ...string) {
	if g.files == nil {
		return
	}
	g.files.open(false, extensions, func(paths []string) {
		go func() {
			for _, path := range paths {
				file, err := engine.OpenProgressive(path)
				c.Post(func() {
					if err != nil {
						g.addNotice(err.Error())
						return
					}
					g.mountFile(c, parent, file)
				})
			}
		}()
	})
}

func (g *gallery) markdownStory(doc *folder.Document) string {
	id, fallback := doc.ID, doc.Title
	current := func() *folder.Document {
		if item, ok := g.libraryItem(strings.TrimPrefix(g.routePeek().row, pinPrefix)); ok && !item.IsFolder && g.library.storyFor(item.ID) == id {
			return g.library.document(item.ID)
		}
		return g.library.document(id)
	}
	title := func() string {
		if item := current(); item != nil {
			return item.Title
		}
		return fallback
	}
	g.library.setStory(id, id)
	g.add(story{ID: id, Group: "文档", documentTitle: title, viewport: true, userCreated: true, Draw: func() {
		// Reparse after a source edit, without rebuilding the reader for unrelated tree changes.
		type source struct{ title, body string }
		cur := theme.Bound()
		mygo.DynamicOn(func() source {
			g.collectionRevSig.Get()
			if item := current(); item != nil {
				return source{item.Title, strings.Join(item.Lines, "\n")}
			}
			return source{}
		}, func(content source) {
			theme.WithScope(cur, func() {
				file, err := engine.ProgressiveMarkdown(content.title+".md", content.body, engine.Options{})
				if err != nil {
					mygo.Text(err.Error()).Role(mygo.RoleAlert)
					return
				}
				g.renderFile(file)
			})
		})
	}})
	g.bumpTree()
	return id
}

func (g *gallery) fromTemplate(c *mygo.Context, parent, name string) {
	file, err := sample.Load(name)
	if err != nil {
		g.addNotice(err.Error())
		return
	}
	switch name {
	case "notes.md":
		file.Name = "山间行记"
		file.Page.Title = document.Plain(file.Name)
	case "field.xml":
		file.Name = file.Page.Title.String()
	case "route.excalidraw":
		file.Name = "路线图"
	case "supplies.sqlite":
		file.Name = "出行物资"
	}
	g.mountFile(c, parent, file)
}
func (g *gallery) mountFile(c *mygo.Context, parent string, file *engine.File) {
	if !g.folderExists(parent) {
		g.addNotice("目标文件夹已不存在")
		return
	}
	s := &g.library
	doc := folder.Document{ID: s.newID("file"), Title: file.Name}
	group := "文档"
	if file.Board != nil {
		group = "画板"
		doc.Kind = folder.Board
		doc.Thumbnail = file.Board.Thumbnail(nil)
	}
	if file.Tables != nil {
		group = "数据库"
		doc.Kind = folder.Database
	}
	g.addDocumentStory(s, parent, doc, c.Now(), group, func(title string) { g.renderFile(file) }, true)
}
func (g *gallery) openFileDialog(c *mygo.Context) {
	if g.files != nil {
		g.openQuietFiles(c, g.routePeek().folderID, "xml", "md", "markdown", "mdown", "mdx", "excalidraw", "sqlite", "html", "htm", "base")
	}
}
