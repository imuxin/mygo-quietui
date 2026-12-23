package main

import (
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/workspace/settings"
)

func TestSettingsAndFileTabs(t *testing.T) {
	w := openGalleryWindow(t, 1180, 800)
	w.Key(mygo.Cmd, mygo.KeyComma)
	w.click(t, "昵称")
	w.Type("小满")
	for _, page := range settings.Pages() {
		w.clickRole(t, mygo.RoleButton, string(page))
		w.Frame()
		w.visible(t, mygo.RoleHeading, string(page))
		switch page {
		case settings.Appearance:
			w.clickRole(t, mygo.RoleRadio, "丰富")
		case settings.Shortcuts:
			w.click(t, "搜索快捷键")
			w.Type("加粗")
			w.Frame()
		case settings.Sync:
			w.click(t, "云同步", "用邮箱登录")
			w.Scroll(mygo.Point{X: 660, Y: 570}, 0, 620)
			w.Advance(time.Second)
			w.click(t, "退出登录")
		}
	}
	w.clickRole(t, mygo.RoleButton, "通用")
	if n := w.visible(t, mygo.RoleTextField, "昵称"); n.Value != "小满" {
		t.Fatal(n.Value)
	}
	w.click(t, "返回")
	w.Key(mygo.Cmd, mygo.KeyK)
	w.Type("engine-markdown")
	w.Key(0, mygo.KeyEnter)
	w.Frame()
	w.visible(t, mygo.RoleTab, "山间行记 · Markdown")
	w.visible(t, mygo.RoleLink, "行程安排")
	w.click(t, "收起侧栏")
	w.Advance(time.Second)
	w.click(t, "展开侧栏")
	w.Advance(time.Second)
	w.Key(mygo.Cmd, mygo.KeyW)
	if w.app.currentPeek() != homeID {
		t.Fatalf("close tab: %s", w.app.currentPeek())
	}
	w.Key(mygo.Cmd|mygo.Shift, mygo.KeyT)
	w.Frame()
	w.visible(t, mygo.RoleTab, "山间行记 · Markdown")
}
