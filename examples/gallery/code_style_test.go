package main

import (
	"testing"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func TestGalleryCodeStyleMenu(t *testing.T) {
	w := openGalleryWindow(t, 1160, 780)
	type mountedPane struct {
		getTheme func() *token.Theme
	}
	mounted := make(map[uint64]mountedPane)
	seen := make(map[token.Mode]*token.Theme)
	paneIDs := make(map[token.Mode]uint64)
	for _, id := range []string{"doc-code", "doc-table"} {
		page := w.app.byID[id]
		draw := page.Draw
		page.Draw = func() {
			getTheme := theme.Bound()
			// A keyed child in the story must keep its native identity on a style change.
			elID := mygo.Box().Key("check pane identity").ID()
			mounted[elID] = mountedPane{getTheme: getTheme}
			mygo.OnCleanup(func() { delete(mounted, elID) })
			draw()
		}
		w.app.byID[id] = page
	}
	checkScenes := func(want ...*token.Theme) {
		t.Helper()
		clear(seen)
		clear(paneIDs)
		w.Frame()
		for elID, pane := range mounted {
			style := pane.getTheme()
			seen[style.Mode] = style
			paneIDs[style.Mode] = elID
		}
		if len(mounted) != len(want) || len(seen) != len(want) {
			t.Fatalf("page %s drew %d appearances (%d panes), want %d", w.app.current(), len(seen), len(mounted), len(want))
		}
		for _, style := range want {
			if got := seen[style.Mode]; got == nil || *got != *style {
				t.Fatalf("page %s drew the wrong %s code style", w.app.current(), style.Mode)
			}
		}
	}
	openMenu := func(craft bool) {
		t.Helper()
		w.click(t, "显示")
		w.visible(t, mygo.RoleText, "代码块样式")
		if w.visible(t, mygo.RoleMenuItemRadio, "飞书").Checked == craft || w.visible(t, mygo.RoleMenuItemRadio, "Craft").Checked != craft {
			t.Fatalf("page %s has incorrect code style selection, want Craft checked = %t", w.app.current(), craft)
		}
	}

	if err := visitStory(w.Tester, w.app, "doc-code"); err != nil {
		t.Fatal(err)
	}
	light := preset.WithFeishuCodeBlocks(preset.Light())
	dark := preset.WithFeishuCodeBlocks(preset.Dark())
	checkScenes(light)
	firstLight := seen[token.Light]
	openMenu(false)
	w.Key(0, mygo.KeyEscape)
	w.SetDark(true)
	checkScenes(dark)
	firstDark := seen[token.Dark]
	w.click(t, "显示", "浅深对照")
	checkScenes(light, dark)
	left, right := paneIDs[token.Light], paneIDs[token.Dark]
	w.click(t, "显示", "Craft")
	checkScenes(preset.Light(), preset.Dark())
	if left == right || paneIDs[token.Light] != left || paneIDs[token.Dark] != right {
		t.Fatal("switching the code style remounted or merged the comparison panes")
	}

	if err := visitStory(w.Tester, w.app, "doc-table"); err != nil {
		t.Fatal(err)
	}
	openMenu(true)
	w.click(t, "飞书")
	checkScenes(light, dark)
	if seen[token.Light] != firstLight || seen[token.Dark] != firstDark {
		t.Fatal("switching styles or pages rebuilt an existing scene theme")
	}
}
