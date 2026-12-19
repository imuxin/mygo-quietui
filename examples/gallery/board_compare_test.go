package main

import (
	"testing"

	mygo "github.com/egoist/mygo/ui"
)

func TestGalleryComparedBoardEditsInOriginatingPane(t *testing.T) {
	w := openGalleryWindow(t, 1160, 780)
	w.click(t, "展开 画板", "展开画板", "显示", "浅深对照")
	var canvases []mygo.Rect
	for _, n := range w.AccessAll() {
		if n.Role == mygo.RoleGroup && n.Name == "山里的周末" && !n.Offscreen {
			canvases = append(canvases, n.Bounds)
		}
	}
	if len(canvases) != 2 || canvases[0].X+canvases[0].W > canvases[1].X {
		t.Fatalf("expected side-by-side canvases, got %v", canvases)
	}
	left, right := canvases[0], canvases[1]
	label := func(canvas mygo.Rect, want string) mygo.Rect {
		t.Helper()
		var fields []mygo.AccessInfo
		for _, n := range w.AccessAll() {
			if n.Role == mygo.RoleTextField && n.Name == "画板文字" {
				fields = append(fields, n)
			}
		}
		if len(fields) != 1 {
			t.Fatalf("found %d board text fields, want one in %+v", len(fields), canvas)
		}
		field := fields[0]
		r := field.Bounds
		if !field.Focused || !canvas.Contains(mygo.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}) || field.Value != want {
			t.Fatalf("editor in %+v: bounds %+v, focused=%t, text=%q, want %q", canvas, r, field.Focused, field.Value, want)
		}
		return r
	}
	x, y := right.X+.73*right.W, right.Y+.73*right.H
	lx, ly := left.X+.73*left.W, left.Y+.73*left.H
	w.ClickAt(mygo.Point{X: x - 30, Y: y - 30})
	w.Key(0, mygo.KeyN)
	w.ClickAt(mygo.Point{X: x, Y: y})
	field := label(right, "")
	w.Type("右栏便签")
	w.ClickAt(mygo.Point{X: field.X + field.W/2, Y: field.Y + field.H/2})
	label(right, "右栏便签")
	w.Key(mygo.Cmd, mygo.KeyA)
	w.Type("键盘提交的便签")
	w.Key(mygo.Cmd, mygo.KeyEnter)
	w.absent(t, mygo.RoleTextField, "画板文字")

	w.ClickAt(mygo.Point{X: lx, Y: ly})
	w.Key(0, mygo.KeyEnter)
	label(left, "键盘提交的便签")
	w.Key(mygo.Cmd, mygo.KeyEnter)
	w.ClickAt(mygo.Point{X: x, Y: y})
	w.ClickCount(mygo.Point{X: x, Y: y}, 2)
	label(right, "键盘提交的便签")
	w.Key(mygo.Cmd, mygo.KeyA)
	w.Type("点击画布保存的修改")
	w.ClickAt(mygo.Point{X: right.X + .87*right.W, Y: right.Y + .87*right.H})
	w.absent(t, mygo.RoleTextField, "画板文字")
	w.ClickAt(mygo.Point{X: lx, Y: ly})
	w.Key(0, mygo.KeyEnter)
	label(left, "点击画布保存的修改")
	w.Key(mygo.Cmd, mygo.KeyEnter)

	// Cancel a new shape before releasing the pointer. Undo in this pane
	// must now undo the preceding text change, which both canvases share.
	w.ClickAt(mygo.Point{X: right.X + .87*right.W, Y: right.Y + .87*right.H})
	w.Key(0, mygo.KeyR)
	w.Press(mygo.Point{X: x, Y: y + 48}, 0)
	w.MoveTo(mygo.Point{X: x + 26, Y: y + 70})
	w.Key(0, mygo.KeyEscape)
	w.Release(mygo.Point{X: x + 26, Y: y + 70})
	w.Key(mygo.Cmd, mygo.KeyZ)
	w.ClickAt(mygo.Point{X: lx, Y: ly})
	w.Key(0, mygo.KeyEnter)
	label(left, "键盘提交的便签")
}
