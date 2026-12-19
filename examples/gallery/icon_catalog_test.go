package main

import (
	"testing"

	mygo "github.com/egoist/mygo/ui"

	"github.com/imuxin/mygo-quietui/icon"
)

func TestIconComparisonKeepsSearch(t *testing.T) {
	w := openGalleryWindow(t, 1140, 760)
	if err := visitStory(w.Tester, w.app, "icons.catalog"); err != nil {
		t.Fatal(err)
	}
	w.click(t, "搜索图标")
	w.Type("moon")
	w.click(t, "显示", "浅深对照")
	counts := map[string]int{}
	for _, node := range w.AccessAll() {
		if node.Role == mygo.RoleTextField && node.Name == "搜索图标" && node.Value == "moon" {
			counts["query"]++
		}
		if node.Role == mygo.RoleRadio && node.Name == "深色模式 · moon" && node.Checked {
			counts["selected"]++
		}
	}
	if counts["query"] != 2 || counts["selected"] != 2 {
		t.Fatalf("expected the same filter and selected icon in both panes: %v", counts)
	}
}

func TestIconShelvesCoverCatalog(t *testing.T) {
	listed := make(map[icon.Name]int)
	for _, shelf := range iconShelves() {
		for _, item := range shelf.icons {
			name := icon.Name(shelf.prefix) + item.name
			if item.label == "" {
				t.Errorf("%q has no gallery label", name)
			}
			listed[name]++
		}
	}
	for _, name := range icon.Names() {
		if count := listed[name]; count != 1 {
			t.Errorf("%q occurs %d times in the gallery, want once", name, count)
		}
		delete(listed, name)
	}
	for name := range listed {
		t.Errorf("gallery lists unknown icon %q", name)
	}
}
