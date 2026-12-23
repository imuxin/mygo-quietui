package folder

import (
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Orders holds the sidebar's global order and explicit folder overrides.
// An empty ID denotes the library root. A zero value is ready to use.
type Orders struct {
	Global Order
	local  map[string]*Order
}

// For returns the order to use when drawing the page or its sidebar rows.
func (o *Orders) For(id string) *Order {
	if order := o.local[id]; order != nil {
		return order
	}
	return &o.Global
}

// Forget removes the override when its folder is deleted.
func (o *Orders) Forget(id string) {
	if prev := o.local[id]; prev != nil {
		prev.RefreshVisits()
		delete(o.local, id)
	}
}

// MenuItems for a child edits a detached copy until the first selection.
// Changing the global order never mutates an existing override.
func (o *Orders) MenuItems(id string) []ui.MenuItem {
	if id == "" {
		items := o.Global.MenuItems()
		if n := len(o.local); n > 0 {
			items = append(items, ui.MenuItem{Kind: ui.MenuSeparator}, ui.MenuItem{Kind: ui.MenuLabel, Label: locale.SortedFolders(n)}, ui.MenuItem{Label: locale.AllFollowGlobal(), OnSelect: func() { clear(o.local); o.Global.scrollRequest++; o.Global.notifyScroll() }})
		}
		return items
	}
	current := o.For(id)
	rows := []ui.MenuItem{{Kind: ui.MenuRadio, Label: locale.FollowGlobal(), Checked: o.local[id] == nil, OnSelect: func() {
		if old := o.local[id]; old != nil {
			o.Global.scrollRequest++
			o.Global.notifyScroll()
			o.Forget(id)
		}
	}}, {Kind: ui.MenuSeparator}}
	draft := &Order{Field: current.Field, Descending: current.Descending, FoldersFirst: current.FoldersFirst}
	for _, item := range draft.MenuItems() {
		if selectItem := item.OnSelect; selectItem != nil {
			item.OnSelect = func() {
				selectItem()
				if o.local == nil {
					o.local = make(map[string]*Order)
				}
				o.local[id] = draft
				o.Global.scrollRequest++
				o.Global.notifyScroll()
			}
		}
		rows = append(rows, item)
	}
	return rows
}
