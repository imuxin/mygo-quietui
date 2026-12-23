package database

import (
	"slices"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

func (g *gridView) attachCellMenu(box mygo.Element, table *mygo.TableElement[sheetRow, string], sel tableSelectors, item sheetRow, col int, f *Field) {
	items := func() []ui.MenuItem {
		// A secondary click inside a range keeps the selection. Outside
		// it, all actions target the cell under the pointer.
		if !table.CellSelected(item.key, col) {
			g.s.selection.Replace(item.key)
			g.s.cursor.Set(item.key)
			g.s.cells.Set(mygo.ColumnRange{Cursor: f.key(), Anchor: f.key()})
		}
		records, fields := g.selectedRecordsAndFields(table)
		ids := make([]string, 0, len(records))
		for _, r := range records {
			ids = append(ids, r.ID)
		}
		writable := slices.ContainsFunc(fields, func(field *Field) bool { return !field.readOnly() })
		details := ui.MenuItem{Label: locale.OpenRecord(), Icon: "expand", OnSelect: func() { g.s.edit.Set(nil); g.s.detail.Set(item.recordID) }}
		copyCell := ui.MenuItem{Label: locale.Copy(), Icon: "copy", OnSelect: func() { g.c.WriteClipboard(g.selectionTSV(table)) }}
		paste := ui.MenuItem{Label: locale.Paste(), Icon: "file-text", Disabled: !writable, OnSelect: func() { g.paste(table) }}
		duplicate := ui.MenuItem{Label: locale.Duplicate(), Icon: "copy", OnSelect: func() { g.t.duplicateRecords(ids) }}
		remove := ui.MenuItem{Label: locale.DeleteRecord(), Icon: "bin", Destructive: true, OnSelect: func() {
			g.t.RemoveRecords(ids...)
			g.s.selection.Clear()
			g.s.cursor.Set("")
			g.s.cells.Set(mygo.ColumnRange{})
			g.s.detail.Set("")
		}}
		separator := ui.MenuItem{Kind: ui.MenuSeparator}
		if !sel.customMenus {
			// Standalone lists with sortable headings expose the original
			// system menu, including explicit editing and range clearing.
			copyCell.Label = locale.CopyCells()
			duplicate.Label = locale.DuplicateAsNewRecord()
			duplicate.OnSelect = func() {
				if id := g.t.DuplicateRecord(item.recordID); id != "" {
					g.s.detail.Set(id)
				}
			}
			edit := ui.MenuItem{Label: locale.EditCell(), Disabled: f.readOnly(), OnSelect: func() { g.startEdit(g.t.record(item.recordID), f, false) }}
			clearCells := ui.MenuItem{Label: locale.ClearCells(), Disabled: !writable, OnSelect: func() { g.clearSelectedCells(table) }}
			return []ui.MenuItem{details, edit, copyCell, clearCells, paste, separator, duplicate, remove}
		}
		if len(ids) > 1 {
			remove.Label = locale.DeleteRecords(len(ids))
		}
		return []ui.MenuItem{details, copyCell, paste, duplicate, separator, remove}
	}
	if !sel.customMenus {
		box.ContextMenu(func(m *mygo.Menu) { populateNativeMenu(m, items()) })
		return
	}

	ui.ContextMenuFunc(box, nil, locale.CellActions(), func() []ui.MenuItem {
		// Keep the entire selection active while the popup owns focus,
		// even when a virtualized row disappears during an action.
		sel.menuOpen.Set(true)
		mygo.OnCleanup(func() { sel.menuOpen.Set(false) })
		return items()
	})
}
