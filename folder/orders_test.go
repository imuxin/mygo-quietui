package folder_test

import (
	"testing"

	"github.com/imuxin/mygo-quietui/folder"
)

func TestLocalSortSurvivesGlobalChange(t *testing.T) {
	var orders folder.Orders
	choose := func(id, label string) {
		t.Helper()
		for _, item := range orders.MenuItems(id) {
			if item.Label == label && item.OnSelect != nil {
				item.OnSelect()
				return
			}
		}
		t.Fatalf("no option %s", label)
	}
	choose("draft", "标题")
	choose("", "类型")
	if orders.For("draft").Field != folder.SortTitle || orders.For("other").Field != folder.SortType {
		t.Fatal("global and local orders are coupled")
	}
	choose("", "全部改回跟随全局")
	if orders.For("draft") != &orders.Global {
		t.Fatal("reset did not drop override")
	}
}
