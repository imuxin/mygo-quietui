package main

import (
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
)

func TestGalleryFolderSort(t *testing.T) {
	w := openGalleryWindow(t, 920, 720)
	const draft, trip, journal, research = "书写与列表", "山里的周末", "写作手记", "田野资料"
	card := func(name string) mygo.Rect { return w.visible(t, mygo.RoleButton, name).Bounds }
	before := func(first, second string) {
		t.Helper()
		a, b := card(first), card(second)
		if a.Y > b.Y || a.Y == b.Y && a.X >= b.X {
			t.Fatalf("expected %q before %q, bounds %+v and %+v", first, second, a, b)
		}
	}
	dragTo := func(source, dest string, fractionY float32) {
		a, b := card(source), card(dest)
		w.Press(mygo.Point{X: a.X + a.W/2, Y: a.Y + a.H/2}, 0)
		x, y := b.X+b.W/2, b.Y+b.H*fractionY
		w.MoveTo(mygo.Point{X: x, Y: y})
		w.Release(mygo.Point{X: x, Y: y})
		w.Advance(time.Second)
	}
	sortMenu := func() { w.click(t, "显示", "排序") }
	choose := func(name string) {
		t.Helper()
		sortMenu()
		role := mygo.RoleMenuItemRadio
		if name == "文件夹优先" {
			role = mygo.RoleMenuItemCheckBox
		}
		b := w.visible(t, role, name).Bounds
		w.ClickAt(mygo.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	}

	w.click(t, "显示", "列表")
	sortMenu()
	w.absent(t, mygo.RoleMenuItemRadio, "升序")
	if !w.visible(t, mygo.RoleMenuItemRadio, "手动排序").Checked || !w.visible(t, mygo.RoleMenuItemCheckBox, "文件夹优先").Disabled {
		t.Fatal("manual mode must disable folder grouping and hide directions")
	}
	w.click(t, "手动排序")
	dragTo(draft, journal, .12)
	before(draft, journal)

	w.Resize(920, 400)
	b := card(draft)
	w.Scroll(mygo.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0, 240)
	if first, _ := w.AccessByRole(mygo.RoleButton, draft); first.Bounds.Y >= b.Y {
		t.Fatal("the folder list did not scroll before sorting")
	}
	choose("最近访问时间")
	if first := card(research); first.Y != b.Y {
		t.Fatalf("after sorting, the first row starts at %g, want %g", first.Y, b.Y)
	}
	w.Resize(920, 720)
	before(research, draft)
	choose("最近修改时间")
	before(draft, trip)
	choose("创建时间")
	before(trip, draft)
	choose("标题")
	before(journal, trip)
	choose("标题")
	before(trip, journal)
	choose("升序")
	before(draft, journal)
	choose("文件夹优先")
	before(journal, draft)
	w.click(t, "显示", "宫格")
	before(journal, draft)
	w.click(t, "显示", "列表")
	dragTo(trip, draft, .12) // A sibling edge in an automatic order cannot rewrite manual ranks.
	before(draft, trip)
	choose("手动排序")
	before(draft, journal)
	before(draft, trip)

	sortMenu()
	group := w.visible(t, mygo.RoleMenuItemCheckBox, "文件夹优先")
	if !group.Disabled || group.Checked {
		t.Fatal("manual order still offers folder grouping")
	}
	w.click(t, "最近访问时间")
	before(research, journal)
	before(journal, trip) // The automatic order resumes grouping folders first.
	w.click(t, journal)
	w.openParent(t)
	before(journal, research)
	dragTo(trip, research, .12) // The whole folder row accepts a move in an automatic order.
	w.absent(t, mygo.RoleButton, trip)
	dragTo(journal, research, .5)
	w.absent(t, mygo.RoleButton, journal)
	w.click(t, research)
	w.visible(t, mygo.RoleButton, trip)
	w.visible(t, mygo.RoleButton, journal)
}
