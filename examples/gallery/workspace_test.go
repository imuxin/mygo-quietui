package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
)

func TestGalleryDocumentEmbedsShareEdits(t *testing.T) {
	w := openGalleryWindow(t, 900, 820)
	w.click(t, "折叠 置顶", "折叠 我的文档", "展开 画板", "展开 数据库", "展开 文档", "子页面与嵌入")
	const book = "窗口里的阅读记录"
	cellText := w.visible(t, mygo.RoleText, "人月神话").Bounds
	w.ClickAt(mygo.Point{X: cellText.X + cellText.W/2, Y: cellText.Y + cellText.H/2})
	w.Key(0, mygo.KeyF2)
	w.visible(t, mygo.RoleTextField, "编辑书名")
	w.Key(mygo.Cmd, mygo.KeyA)
	w.Type(book)
	w.Key(0, mygo.KeyEnter)

	// Collapsing the section removes the live grid from the document.
	w.click(t, "折叠「阅读记录」")
	w.absent(t, mygo.RoleGrid, "本周阅读表格")

	const shape = "窗口里的画板文字"
	preview := w.visible(t, mygo.RoleButton, "想法与计划").Bounds
	x, y := preview.X+preview.W/2, preview.Y+preview.H/2
	w.ClickAt(mygo.Point{X: x, Y: y})
	w.ClickCount(mygo.Point{X: x, Y: y}, 2)
	w.Key(0, mygo.KeyBracketRight) // Select the first labeled shape.
	w.Key(0, mygo.KeyEnter)
	w.visible(t, mygo.RoleTextField, "画板文字")
	w.Key(mygo.Cmd, mygo.KeyA)
	w.Type(shape)
	w.Key(mygo.Cmd, mygo.KeyEnter)
	w.click(t, "文档内画板")
	canvas := w.visible(t, mygo.RoleGroup, "想法与计划")
	if !strings.Contains(canvas.Description, shape) {
		t.Fatalf("standalone board selection does not contain the edited label: %q", canvas.Description)
	}
	w.click(t, "画板菜单选项", "返回文档", "本周阅读")
	w.visible(t, mygo.RoleRow, book)
	w.click(t, "子页面与嵌入")
	if got := w.visible(t, mygo.RoleButton, "想法与计划").Description; !strings.Contains(got, shape) {
		t.Fatalf("collapsed document board lost the edit: %q", got)
	}
	w.click(t, "展开「阅读记录」")
	w.visible(t, mygo.RoleRow, book)
}

func TestGalleryHomeMovesDocuments(t *testing.T) {
	w := openGalleryWindow(t, 900, 620)
	const draft = "书写与列表"
	// Enter the card using the same Tab order as a keyboard-only user.
	for range 32 {
		w.Key(0, mygo.KeyTab)
		if w.Focused(draft) {
			break
		}
	}
	if !w.Focused(draft) {
		t.Fatalf("Tab did not reach the document card %q", draft)
	}
	w.Key(0, mygo.KeySpace)
	w.Key(0, mygo.KeyRight)
	w.Key(0, mygo.KeyEnter)
	w.absent(t, mygo.RoleButton, draft)
	w.click(t, "写作手记")
	w.visible(t, mygo.RoleButton, draft)
	w.openParent(t)

	const trip = "山里的周末"
	from := w.visible(t, mygo.RoleButton, trip).Bounds
	to := w.visible(t, mygo.RoleButton, "田野资料").Bounds
	x, y := to.X+to.W/2, to.Y+to.H/2
	w.Press(mygo.Point{X: from.X + from.W/2, Y: from.Y + from.H/2}, 0)
	w.MoveTo(mygo.Point{X: x, Y: y})
	w.Release(mygo.Point{X: x, Y: y})
	w.absent(t, mygo.RoleButton, trip)
	w.click(t, "田野资料")
	w.visible(t, mygo.RoleButton, trip)
}

func TestGalleryCreateInComparedFolder(t *testing.T) {
	w := openGalleryWindow(t, 900, 560)
	const folder, title, body = "本次测试的文件夹", "本次测试的文档", "本次输入的正文。"
	w.click(t, "新建")
	w.clickRole(t, mygo.RoleMenuItem, "文件夹")
	w.click(t, "文件夹名称")
	w.Type(folder)
	w.click(t, "创建", "设置", "浅深对照", "返回")
	w.clickRole(t, mygo.RoleTreeItem, folder)
	w.Key(mygo.Cmd, mygo.KeyN)
	w.visible(t, mygo.RoleDialog, "新建文档")
	// Only the top modal enters the accessibility tree. Each painted draft
	// dialog also renders one "保存" action, including any duplicate obscured behind it.
	dialogs := 0
	for _, label := range w.Texts() {
		if label == "保存" {
			dialogs++
		}
	}
	if dialogs != 1 {
		t.Errorf("paired appearance mounted %d draft dialogs for one Cmd+N, want 1", dialogs)
	}
	w.click(t, "标题")
	w.Type(title)
	w.click(t, "正文")
	w.Type(body)
	w.click(t, "保存")
	w.absent(t, mygo.RoleDialog, "新建文档")
	cards := 0
	for _, n := range w.AccessAll() {
		if n.Role == mygo.RoleButton && n.Name == title && !n.Offscreen {
			cards++
		}
	}
	if cards != 2 {
		t.Fatalf("found %d new document cards, want one in each appearance", cards)
	}
	w.click(t, "设置")
	w.clickRole(t, mygo.RoleRadio, "浅色")
	w.click(t, "返回", title)
	if got := w.visible(t, mygo.RoleTextField, "正文").Value; got != body {
		t.Fatalf("reopened document body = %q, want %q", got, body)
	}
	w.Key(0, mygo.KeyEscape)

	for _, item := range []struct {
		command, suffix string
		role            mygo.AccessRole
	}{{"画板", "", mygo.RoleGroup}, {"数据库", "表格", mygo.RoleGrid}} {
		w.click(t, "新建")
		w.clickRole(t, mygo.RoleMenuItem, item.command)
		name := w.currentTitle(t)
		w.visible(t, item.role, name+item.suffix)
		w.Key(mygo.Cmd, mygo.KeyBracketLeft)
		w.visible(t, mygo.RoleButton, name)
	}
	w.openParent(t)
	w.absent(t, mygo.RoleButton, title)
}

func (w galleryWindow) openParent(t *testing.T) {
	t.Helper()
	parent := w.visible(t, mygo.RoleLink, "我的文档").Bounds
	w.ClickAt(mygo.Point{X: parent.X + parent.W/2, Y: parent.Y + parent.H/2})
}

type stubFiles struct {
	openPaths []string
}

func (f *stubFiles) open(_ bool, _ []string, then func([]string)) {
	then(f.openPaths)
}

func (f *stubFiles) save(_ string, _ []byte, then func(error)) {
	then(nil)
}

func TestGalleryAsyncDiskImportsViaPost(t *testing.T) {
	dir := t.TempDir()
	mdPath := filepath.Join(dir, "后台导入笔记.md")
	if err := os.WriteFile(mdPath, []byte("# 标题\n正文行\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	subDir := filepath.Join(dir, "外置资料包")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "目录内文稿.md"), []byte("来自目录"), 0o644); err != nil {
		t.Fatal(err)
	}
	csvPath := filepath.Join(dir, "导入书单.csv")
	if err := os.WriteFile(csvPath, []byte("书名,作者\n编程珠玑,Jon\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	files := &stubFiles{}
	g := newGallery()
	g.files = files
	fixedNow := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)
	tt := mygo.NewTesterWith(g.view, 920, 720, mygo.TesterOptions{
		Now:          fixedNow,
		ReduceMotion: true,
		Preferences:  mygo.Preferences{ReduceMotion: true},
	})
	registerGalleryTesterCleanup(t, tt)
	tt.SetScale(0.5)
	w := galleryWindow{tt, g}

	waitUntil := func(desc string, cond func() bool) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			w.Frame()
			if cond() {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for %s", desc)
	}

	// 1. Async Markdown import
	files.openPaths = []string{mdPath}
	w.click(t, "新建", "导入")
	w.clickRole(t, mygo.RoleMenuItem, "导入 Markdown 文件…")
	waitUntil("imported markdown document", func() bool {
		_, ok := w.AccessByRole(mygo.RoleButton, "后台导入笔记")
		return ok
	})
	var foundMD bool
	for _, d := range g.library.library.Documents {
		if d.Title == "后台导入笔记" {
			foundMD = true
			if d.Created.Year() != 2026 || d.Created.Month() != 11 {
				t.Fatalf("imported doc did not use c.Now() clock: %v", d.Created)
			}
		}
	}
	if !foundMD {
		t.Fatal("missing imported markdown document in library")
	}

	// 2. Async folder tree import
	files.openPaths = []string{subDir}
	w.click(t, "新建", "导入")
	w.clickRole(t, mygo.RoleMenuItem, "导入文件夹…")
	waitUntil("imported folder contents", func() bool {
		_, ok := w.AccessByRole(mygo.RoleButton, "目录内文稿")
		return ok
	})

	// 3. Async CSV database import
	files.openPaths = []string{csvPath}
	w.click(t, "新建", "导入")
	w.clickRole(t, mygo.RoleMenuItem, "从 CSV 新建数据库…")
	waitUntil("imported CSV database", func() bool {
		_, ok := w.AccessByRole(mygo.RoleGrid, "导入书单表格")
		return ok
	})
}
