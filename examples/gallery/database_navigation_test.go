package main

import (
	"testing"

	mygo "github.com/egoist/mygo/ui"
)

func TestGalleryDatabaseEditAcrossHistory(t *testing.T) {
	for _, tc := range []struct {
		name   string
		detail bool
		menu   bool
	}{
		{name: "cell shortcuts"},
		{name: "cell menu", menu: true},
		{name: "detail shortcuts", detail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := openGalleryWindow(t, 1000, 760)
			w.click(t, "数据库", "本周阅读")
			b := w.visible(t, mygo.RoleText, "人月神话").Bounds
			w.ClickAt(mygo.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			if tc.detail {
				w.Key(0, mygo.KeySpace)
				w.click(t, "编辑详情 书名")
			} else {
				w.Key(0, mygo.KeyF2)
			}
			const book = "人月神话（重读）"
			w.Key(mygo.Cmd, mygo.KeyA)
			w.Type(book)
			if field := w.visible(t, mygo.RoleTextField, "编辑书名"); !field.Focused || field.Value != book {
				t.Fatalf("book editor before navigation = %q, focused = %t", field.Value, field.Focused)
			}
			if tc.menu {
				w.click(t, "更多", "后退")
			} else {
				w.Key(mygo.Cmd, mygo.KeyBracketLeft)
			}
			w.visible(t, mygo.RoleHeading, "数据库")
			if tc.menu {
				w.click(t, "更多", "前进")
			} else {
				w.Key(mygo.Cmd, mygo.KeyBracketRight)
			}
			w.visible(t, mygo.RoleHeading, "本周阅读")
			w.visible(t, mygo.RoleRow, book)
		})
	}
}
