package database

import (
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

// Replacing the table exercises a host that reuses one slot. A nil table
// removes the entire block without first moving focus to another control.
func tableSlot(t *testing.T, table *Table) (*mygo.Tester, func(*Table)) {
	t.Helper()
	sig := mygo.NewSignal(table)
	var ctx *mygo.Context
	tt := mygo.NewTester(func() {
		ctx = mygo.Current()
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			mygo.DynamicOn(sig.Get, func(tbl *Table) {
				if tbl != nil {
					Block(tbl, Props{Standalone: true})
				}
			})
		})
	}, 900, 500)
	guardTester(t, tt)
	return tt, func(next *Table) {
		ctx.Post(func() { sig.Set(next) })
		tt.Frame()
	}
}

func TestCellEditEndsOnce(t *testing.T) {
	for _, tc := range []struct {
		name    string
		key     mygo.Key
		want    string
		changes int
	}{
		{"enter", mygo.KeyEnter, "重读", 1},
		{"tab", mygo.KeyTab, "重读", 1},
		{"escape", mygo.KeyEscape, "人月神话", 0},
		{"unmount", mygo.KeyUnknown, "重读", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			table := week()
			changes := 0
			table.OnChange = func() { changes++ }
			tt, mount := tableSlot(t, table)
			clickCell(t, tt, "人月神话")
			tt.Key(0, mygo.KeyF2)
			tt.Key(mygo.Cmd, mygo.KeyA)
			tt.Type("重读")
			if got := table.Cell("a", "书名"); got != "人月神话" || changes != 0 {
				t.Fatalf("typing set title to %v, changes = %d", got, changes)
			}
			if tc.key != mygo.KeyUnknown {
				tt.Key(0, tc.key)
			}
			mount(nil)
			if got := table.Cell("a", "书名"); got != tc.want || changes != tc.changes {
				t.Fatalf("after removal title = %v, changes = %d, want %q and %d", got, changes, tc.want, tc.changes)
			}
		})
	}
}

func TestCellValidationWhenReplacingTable(t *testing.T) {
	first, second := week(), week() // Identical record and field IDs in both tables.
	firstChanges, secondChanges := 0, 0
	first.OnChange = func() { firstChanges++ }
	second.OnChange = func() { secondChanges++ }
	tt, mount := tableSlot(t, first)
	clickCell(t, tt, "40")
	tt.Key(0, mygo.KeyF2)
	tt.Key(mygo.Cmd, mygo.KeyA)
	tt.Type("一小时")
	mount(second)
	if got := first.Cell("a", "分钟"); got != 40 || firstChanges != 0 {
		t.Fatalf("invalid draft changed the first table to %v, changes = %d", got, firstChanges)
	}
	if field, ok := tt.AccessByRole(mygo.RoleTextField, "编辑分钟"); ok {
		t.Fatalf("second table inherited the first editor: %+v", field)
	}
	clickCell(t, tt, "40")
	tt.Key(0, mygo.KeyF2)
	tt.Key(mygo.Cmd, mygo.KeyA)
	tt.Type("62.5")
	mount(first)
	if got := second.Cell("a", "分钟"); got != 62.5 || secondChanges != 1 {
		t.Fatalf("valid draft in the second table = %v, changes = %d", got, secondChanges)
	}
	if got := first.Cell("a", "分钟"); got != 40 || firstChanges != 0 {
		t.Fatalf("second edit leaked into first table: %v, changes = %d", got, firstChanges)
	}
	if field, ok := tt.AccessByRole(mygo.RoleTextField, "编辑分钟"); !ok || field.Value != "一小时" || !field.Invalid {
		t.Fatalf("first table lost its local draft: %+v", field)
	}
	click(t, tt, "编辑分钟")
	tt.Key(mygo.Cmd, mygo.KeyA)
	tt.Type("45")
	tt.SetFocused(false)
	mount(nil)
	if got := first.Cell("a", "分钟"); got != float64(45) || firstChanges != 1 {
		t.Fatalf("corrected draft after blur and removal = %v, changes = %d", got, firstChanges)
	}
}

func TestSharedTableSeesLastInputOnUnmount(t *testing.T) {
	for _, start := range []string{"F2", "type into cell"} {
		t.Run(start, func(t *testing.T) {
			table := week()
			editingBlock := mygo.NewSignal(true)
			var ctx *mygo.Context
			tt := mygo.NewTester(func() {
				ctx = mygo.Current()
				mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					mygo.Show(editingBlock.Get, func() {
						Block(table, Props{Height: 200})
					})
					Block(table, Props{Height: 200})
				})
			}, 900, 480)
			guardTester(t, tt)
			clickCell(t, tt, "人月神话")
			if start == "F2" {
				tt.Key(0, mygo.KeyF2)
				tt.Key(mygo.Cmd, mygo.KeyA)
			}
			// Input targets the displayed cell. Its next frame will build only
			// the other block, which shares the same table.
			ctx.Post(func() { editingBlock.Set(false) })
			tt.Type("最后输入的书名")
			if row, ok := tt.AccessByRole(mygo.RoleRow, "最后输入的书名"); !ok || row.Offscreen {
				t.Fatalf("remaining block shows a stale row, model title = %v", table.Cell("a", "书名"))
			}
			if field, ok := tt.AccessByRole(mygo.RoleTextField, "编辑书名"); ok {
				t.Fatalf("remaining block inherited the editor: %+v", field)
			}
		})
	}
}

func TestCellEditWhileVirtualRowScrollsAway(t *testing.T) {
	table := week()
	for i := range 80 {
		id := strconv.Itoa(i)
		table.Records = append(table.Records, Record{ID: id, Values: map[string]any{"书名": "书 " + id}})
	}
	changes := 0
	table.OnChange = func() { changes++ }
	tt, mount := tableSlot(t, table)
	clickCell(t, tt, "人月神话")
	tt.Key(0, mygo.KeyF2)
	tt.Key(mygo.Cmd, mygo.KeyA)
	tt.Type("在读")
	grid, _ := tt.AccessByRole(mygo.RoleGrid, "本周阅读表格")
	b := grid.Bounds
	tt.Scroll(mygo.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0, 2000)
	if field, ok := tt.AccessByRole(mygo.RoleTextField, "编辑书名"); !ok || !field.Offscreen || !field.Focused {
		t.Fatalf("editor after scrolling its row away = %+v", field)
	}
	tt.Type("第二章")
	if got := table.Cell("a", "书名"); got != "人月神话" || changes != 0 {
		t.Fatalf("scrolling committed %v, changes = %d", got, changes)
	}
	mount(nil)
	if got := table.Cell("a", "书名"); got != "在读第二章" || changes != 1 {
		t.Fatalf("unmounting the grid committed %v, changes = %d", got, changes)
	}
}
