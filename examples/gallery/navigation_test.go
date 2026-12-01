package main

import (
	"testing"

	mygo "github.com/egoist/mygo/ui"
)

func (w galleryWindow) clickRole(t *testing.T, role mygo.Role, name string) {
	t.Helper()
	b := w.visible(t, role, name).Bounds
	w.ClickAt(b.X+b.W/2, b.Y+b.H/2)
}

func (w galleryWindow) expectTitle(t *testing.T, want string) {
	t.Helper()
	if got := w.currentTitle(t); got != want {
		t.Fatalf("current breadcrumb = %q, want %q", got, want)
	}
}

func TestGalleryFolderHistory(t *testing.T) {
	w := openGalleryWindow(920, 720)
	const home, parent, child, renamed = "我的文档", "田野资料", "实地访谈", "访谈归档"
	w.click(t, parent, child)
	w.Key(mygo.Cmd, mygo.KeyBracketLeft)
	w.expectTitle(t, parent)
	w.click(t, "更多", "前进", "更多", "重命名文件夹", "标题")
	w.Key(mygo.Cmd, mygo.KeyA)
	w.Type(renamed)
	w.click(t, "保存")
	w.expectTitle(t, renamed)

	w.clickRole(t, mygo.RoleLink, parent)
	w.expectTitle(t, parent)
	w.click(t, "更多", "后退")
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
		role                                         mygo.Role
	}{
		{"新建数据库", "阅读清单", "阅读清单表格", "校对记录", "表格", mygo.RoleGrid},
		{"新建画板", "展开画板", "山里的周末", "校对草图", "", mygo.RoleGroup},
	} {
		t.Run(tc.command, func(t *testing.T) {
			w := openGalleryWindow(960, 800)
			w.click(t, "写作手记", "新建", tc.command)
			original := w.currentTitle(t)
			w.Key(mygo.Cmd, mygo.KeyBracketLeft)
			rename := func(from, to string) {
				t.Helper()
				card := w.visible(t, mygo.RoleButton, from).Bounds
				w.Move(card.X+card.W/2, card.Y+card.H/2)
				w.click(t, "“"+from+"”的更多操作", "重命名", "标题")
				w.Key(mygo.Cmd, mygo.KeyA)
				w.Type(to)
				w.click(t, "保存")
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
	w := openGalleryWindow(920, 720)
	w.Key(mygo.Cmd, mygo.KeyK)
	w.Type("周五的评审会")
	w.visible(t, mygo.RoleButton, "书写与列表")
	w.Type(" DOC-WRITING")
	w.Key(0, mygo.KeyEnter)
	w.expectTitle(t, "书写与列表")
	w.visible(t, mygo.RoleHeading, "周五的评审会")
}
