package main

import (
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
)

func (w galleryWindow) clickRole(t *testing.T, role mygo.AccessRole, name string) {
	t.Helper()
	b := w.visible(t, role, name).Bounds
	w.ClickAt(mygo.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
}

func (w galleryWindow) expectTitle(t *testing.T, want string) {
	t.Helper()
	if got := w.currentTitle(t); got != want {
		t.Fatalf("current breadcrumb = %q, want %q", got, want)
	}
}

func TestGalleryFolderHistory(t *testing.T) {
	w := openGalleryWindow(t, 920, 720)
	const home, parent, child, renamed = "我的文档", "田野资料", "实地访谈", "访谈归档"
	w.click(t, parent, child)
	w.Key(mygo.Cmd, mygo.KeyBracketLeft)
	w.expectTitle(t, parent)
	w.Key(mygo.Cmd, mygo.KeyBracketRight)
	w.expectTitle(t, child)
	w.click(t, "更多", "重命名")
	w.visible(t, mygo.RoleTextField, "重命名 "+child)
	w.Type(renamed)
	w.Key(0, mygo.KeyEnter)
	w.expectTitle(t, renamed)

	w.clickRole(t, mygo.RoleLink, parent)
	w.expectTitle(t, parent)
	w.Key(mygo.Cmd, mygo.KeyBracketLeft)
	w.expectTitle(t, renamed)
	w.clickRole(t, mygo.RoleTreeItem, home)
	w.expectTitle(t, home)
	w.Key(mygo.Cmd, mygo.KeyBracketLeft)
	w.expectTitle(t, renamed)

	w.Key(mygo.Cmd, mygo.KeyK)
	w.Type("library home")
	w.Key(0, mygo.KeyEnter)
	w.expectTitle(t, home)
	w.Key(mygo.Cmd, mygo.KeyBracketLeft)
	w.expectTitle(t, renamed)
	w.Key(mygo.Cmd, mygo.KeyBracketRight)
	w.expectTitle(t, home)
	w.visible(t, mygo.RoleButton, parent)

	w.clickRole(t, mygo.RoleTreeItem, "文档")
	w.Key(mygo.Cmd, mygo.KeyK)
	w.Type(renamed)
	w.Key(0, mygo.KeyEnter)
	w.expectTitle(t, renamed)
	w.Key(mygo.Cmd, mygo.KeyBracketLeft)
	w.expectTitle(t, "文档")
}

func TestGalleryRenamedProjects(t *testing.T) {
	for _, tc := range []struct {
		command, example, exampleView, title, suffix string
		role                                         mygo.AccessRole
	}{
		{"数据库", "阅读清单", "阅读清单表格", "校对记录", "表格", mygo.RoleGrid},
		{"画板", "展开画板", "山里的周末", "校对草图", "", mygo.RoleGroup},
	} {
		t.Run(tc.command, func(t *testing.T) {
			w := openGalleryWindow(t, 960, 800)
			w.click(t, "写作手记", "新建")
			w.clickRole(t, mygo.RoleMenuItem, tc.command)
			original := w.currentTitle(t)
			w.Key(mygo.Cmd, mygo.KeyBracketLeft)
			rename := func(from, to string) {
				t.Helper()
				card := w.visible(t, mygo.RoleButton, from).Bounds
				w.MoveTo(mygo.Point{X: card.X + card.W/2, Y: card.Y + card.H/2})
				w.click(t, "“"+from+"”的更多操作", "重命名")
				w.visible(t, mygo.RoleTextField, "重命名 "+from)
				w.Type(to)
				w.Key(0, mygo.KeyEnter)
			}
			rename(original, tc.example)
			rename(tc.example, tc.title)
			w.clickRole(t, mygo.RoleButton, tc.title)
			w.expectTitle(t, tc.title)
			w.visible(t, tc.role, tc.title+tc.suffix)
			if !w.visible(t, mygo.RoleTreeItem, tc.title).Selected {
				t.Fatal("the sidebar did not select the renamed project")
			}

			w.Key(mygo.Cmd, mygo.KeyK)
			w.Type(tc.example)
			w.Key(0, mygo.KeyEnter)
			w.expectTitle(t, tc.example)
			w.visible(t, tc.role, tc.exampleView)
			w.Key(mygo.Cmd, mygo.KeyK)
			w.Type(tc.title)
			w.visible(t, mygo.RoleButton, tc.title)
			w.Key(0, mygo.KeyEnter)
			w.expectTitle(t, tc.title)
			w.visible(t, tc.role, tc.title+tc.suffix)
		})
	}
}

func TestGallerySearchMergedCardBody(t *testing.T) {
	w := openGalleryWindow(t, 920, 720)
	w.Key(mygo.Cmd, mygo.KeyK)
	w.Type("周五的评审会")
	w.visible(t, mygo.RoleButton, "书写与列表")
	w.Type(" DOC-WRITING")
	w.Key(0, mygo.KeyEnter)
	w.expectTitle(t, "书写与列表")
	w.visible(t, mygo.RoleHeading, "周五的评审会")
}

func TestGallerySidebarRowMenus(t *testing.T) {
	w := openGalleryWindow(t, 920, 900)
	hoverRow := func(title string) {
		b := w.visible(t, mygo.RoleTreeItem, title).Bounds
		w.MoveTo(mygo.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
		w.Advance(50 * time.Millisecond)
	}
	const doc, folder = "山里的周末", "设计工作室"
	hoverRow(doc)
	w.click(t, "“"+doc+"”的菜单", "添加到“置顶”")
	if pins := w.app.pinned; pins[len(pins)-1] != "lib-doc/loose-board" {
		t.Fatalf("pins = %q", pins)
	}
	if err := w.RightClick(folder); err != nil {
		t.Fatal(err)
	}
	w.click(t, "创建副本")
	w.visible(t, mygo.RoleTreeItem, folder+" 副本")
	hoverRow(folder + " 副本")
	w.click(t, "“"+folder+" 副本”的菜单", "删除")
	w.visible(t, mygo.RoleDialog, "删除“"+folder+" 副本”？")
	w.clickRole(t, mygo.RoleButton, "删除")
	w.absent(t, mygo.RoleTreeItem, folder+" 副本")

	hoverRow(doc)
	w.click(t, "“"+doc+"”的菜单", "移动到")
	w.click(t, "目标文件夹")
	w.click(t, "我的文档 / "+folder, "移动")
	w.clickRole(t, mygo.RoleTreeItem, folder)
	w.visible(t, mygo.RoleButton, doc)
	if !w.visible(t, mygo.RoleTreeItem, folder).Selected {
		t.Fatal("opening a folder from its row did not select the row")
	}

	// Inline rename from the sidebar row's "…" menu: Enter commits, Escape cancels.
	hoverRow(folder)
	w.click(t, "“"+folder+"”的菜单", "重命名")
	w.visible(t, mygo.RoleTextField, "重命名 "+folder)
	w.Type("工作室重命名")
	w.Key(0, mygo.KeyEnter)
	w.visible(t, mygo.RoleTreeItem, "工作室重命名")
	hoverRow("工作室重命名")
	w.click(t, "“工作室重命名”的菜单", "重命名")
	w.visible(t, mygo.RoleTextField, "重命名 工作室重命名")
	w.Type("取消改名")
	w.Key(0, mygo.KeyEscape)
	w.visible(t, mygo.RoleTreeItem, "工作室重命名")

	// Deleting a created board prunes history (Back does not crash) and leaves
	// its duplicate openable after the original is gone.
	w.click(t, "新建")
	w.clickRole(t, mygo.RoleMenuItem, "画板")
	board := w.currentTitle(t)
	hoverRow(board)
	w.click(t, "“"+board+"”的菜单", "创建副本")
	copyName := board + " 副本"
	w.visible(t, mygo.RoleTreeItem, copyName)
	hoverRow(board)
	w.click(t, "“"+board+"”的菜单", "删除")
	w.clickRole(t, mygo.RoleButton, "删除")
	w.absent(t, mygo.RoleTreeItem, board)
	w.Key(mygo.Cmd, mygo.KeyBracketLeft)
	w.clickRole(t, mygo.RoleTreeItem, copyName)
	w.expectTitle(t, copyName)
	w.visible(t, mygo.RoleGroup, copyName)
	hoverRow(copyName)
	w.click(t, "“"+copyName+"”的菜单", "删除")
	w.clickRole(t, mygo.RoleButton, "删除")
	w.absent(t, mygo.RoleTreeItem, copyName)
	w.Key(mygo.Cmd, mygo.KeyBracketLeft)
}
