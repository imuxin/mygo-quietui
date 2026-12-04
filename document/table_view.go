package document

import (
	"fmt"
	"strings"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

type cellDrag struct {
	table *Table
	point cellPoint
}

func (t *Table) draw(v blockView) {
	if t.Rows() == 0 {
		*t = *NewTable(1, 1)
	}
	outer := mygo.Column(v.c).FillWidth().MinWidth(0).Gap(5)
	paneFocused := outer.FocusWithin()
	if t.editing && outer.FocusLeft() {
		t.editing, t.focusEditor = false, false
	}
	outer.Children(func() {
		scroll := mygo.ScrollHorizontal(v.c).FillWidth().MinWidth(0).Padding(16, 12, 12, 16)
		scroll.Children(func() {
			// editor/table.rs BAR is 10pt. The surrounding scroll padding leaves
			// room for the 26pt reach to the left and the final 12pt pin on the right.
			tracks := []mygo.Track{mygo.Fixed(tableBar)}
			width := float32(tableBar)
			for _, columnWidth := range t.widths {
				tracks = append(tracks, mygo.Fixed(columnWidth))
				width += columnWidth
			}
			grid := mygo.Grid(v.c).Key("cells").Width(width).Shrink(0).ColumnTracks(tracks...).
				Role(mygo.RoleGrid).Multiselectable(true).Label("文档表格").RowCount(t.Rows()).ColumnCount(t.Columns()).Focusable().FocusRing(false)
			preview := mygo.Local(grid, "drag selection", func() cellPreview { return cellPreview{} })
			var next cellPreview
			var insert tableInsert
			var axisFocused bool
			active := t.selected || t.editing || grid.Hovered() || grid.FocusWithin()
			sel, selected := t.Selection()
			grid.Children(func() {
				for col := 0; col < t.Columns(); col++ {
					h := mygo.Box(v.c).ColumnStart(col + 2).RowStart(1).Height(tableBar)
					on := selected && sel.Top == 0 && sel.Bottom == t.Rows()-1 && col >= sel.Left && col <= sel.Right
					h.Children(func() {
						if axisButton(v, fmt.Sprintf("选择第 %d 列", col+1), active, on).Clicked() {
							t.Select(0, col, t.Rows()-1, col)
							grid.Focus()
						}
						edge := mygo.Box(v.c).Absolute().Right(0).Top(0).Bottom(0).Width(6).Cursor(mygo.CursorResizeEW).Label(fmt.Sprintf("调整第 %d 列宽度", col+1))
						if dx, _, moving := edge.Dragged(); moving && dx != 0 {
							t.SetColumnWidth(col, t.widths[col]+dx)
						}
						if hit := tablePins(v, h, true, col, t.Columns(), grid.Bounds().H-tableBar, active); hit.clicked {
							insert = hit
						}
					})
					axisFocused = axisFocused || h.FocusWithin()
				}
				for r := 0; r < t.Rows(); r++ {
					h := mygo.Box(v.c).ColumnStart(1).RowStart(r + 2).MinHeight(32)
					on := selected && sel.Left == 0 && sel.Right == t.Columns()-1 && r >= sel.Top && r <= sel.Bottom
					h.Children(func() {
						if axisButton(v, fmt.Sprintf("选择第 %d 行", r+1), active, on).Clicked() {
							t.Select(r, 0, r, t.Columns()-1)
							grid.Focus()
						}
						if hit := tablePins(v, h, false, r, t.Rows(), width-tableBar, active); hit.clicked {
							insert = hit
						}
					})
					axisFocused = axisFocused || h.FocusWithin()
				}
				for _, cell := range t.origins() {
					if p := t.cellView(v, grid, cell, *preview, paneFocused); p.active {
						next = p
					}
				}
			})
			if *preview != next {
				*preview = next
				v.c.Invalidate()
			}
			if insert.clicked {
				if insert.column {
					t.InsertColumn(insert.at)
				} else {
					t.InsertRow(insert.at)
				}
				grid.Focus()
			}
			if !axisFocused {
				t.keys(grid)
			}
		})
		if sel, ok := t.Selection(); ok {
			t.toolbar(v, sel)
		}
	})
}

const tableBar = 10

type cellPreview struct {
	bounds CellRange
	active bool
}

func axisButton(v blockView, label string, active, selected bool) mygo.Element {
	h := mygo.ButtonBase(v.c).Absolute().Left(0).Right(0).Top(0).Bottom(0).Radius(2).Cursor(mygo.CursorPointer).Label(label)
	if !active {
		return h
	}
	fill := theme.Color(v.t.Colors.Muted)
	if selected {
		fill = theme.Color(v.t.Colors.Link)
	} else if h.Hovered() || h.FocusVisible() {
		fill = theme.Color(v.t.Colors.Selection)
	}
	return h.Background(fill)
}

type tableInsert struct {
	column, clicked bool
	at              int
}

// Each track owns its leading boundary. The last track owns its trailing one too.
func tablePins(v blockView, bar mygo.Element, column bool, index, count int, reach float32, active bool) tableInsert {
	end := index
	if index == count-1 {
		end++
	}
	axis := "行"
	if column {
		axis = "列"
	}
	var insert tableInsert
	for at := index; at <= end; at++ {
		label := fmt.Sprintf("在第 %d %s前插入%s", at+1, axis, axis)
		if at == count {
			label = "在末尾插入" + axis
		}
		pin := mygo.ButtonBase(v.c).Key(label).Absolute().Label(label).Cursor(mygo.CursorPointer)
		hot := pin.Hovered() || pin.FocusVisible()
		// editor/table.rs uses a 15 × 16 / 19 × 15 dot target, growing into
		// a 22 × 24 column pin or 24 × 22 row pin, with a 2pt insertion line.
		w, h := float32(19), float32(15)
		if column {
			w, h = 15, 16
		}
		if hot {
			w, h = 24, 22
			if column {
				w, h = 22, 24
			}
		}
		pin.Size(w, h)
		if column {
			top := float32(-14)
			if hot {
				top = -15.4
			}
			pin.Top(top)
			if at == index {
				pin.Left(-w / 2)
			} else {
				pin.Right(-w / 2)
			}
		} else {
			pin.Left(-15.5)
			if at == index {
				pin.Top(-h / 2)
			} else {
				pin.Bottom(-h / 2)
			}
		}
		k := float32(0)
		if hot {
			bar.ZIndex(2)
			k = pin.AnimateTo("insert pin", 1, mygo.Animation{Duration: 200 * time.Millisecond, Ease: mygo.Linear})
			line := mygo.Box(v.c).Absolute().Background(theme.Color(v.t.Colors.Link)).IgnoreInput(true).AccessHidden(true)
			if column {
				line.Top(tableBar+1).Size(2, max(0, reach-1))
				if at == index {
					line.Left(-1)
				} else {
					line.Right(-1)
				}
			} else {
				line.Left(tableBar+1).Size(max(0, reach-1), 2)
				if at == index {
					line.Top(-1)
				} else {
					line.Bottom(-1)
				}
			}
		} else {
			pin.Jump("insert pin", 0)
		}
		if active || hot {
			fill, dot := theme.Color(v.t.Colors.Link), theme.Color(v.t.Colors.MutedForeground)
			pin.Draw(func(p *mygo.Painter, rect mygo.Rect) { drawInsertPin(p, rect, column, k, fill, dot) })
		}
		ui.Tooltip(v.c, pin, "插入"+axis, ui.TooltipProps{Side: ui.TooltipAbove})
		if pin.Clicked() {
			insert = tableInsert{column: column, at: at, clicked: true}
		}
	}
	return insert
}

// The reference row-add.svg and column-add.svg use an 11pt circle with a
// 2pt pointed tip and a 10 × 1.5pt plus. The active theme supplies the accent.
func drawInsertPin(p *mygo.Painter, r mygo.Rect, column bool, k float32, fill, dot mygo.Color) {
	x, y := r.X+r.W/2, r.Y+r.H/2
	if k == 0 {
		p.Fill(mygo.Rect{X: x - 1.5, Y: y - 1.5, W: 3, H: 3}, dot, 1.5)
		return
	}
	var tip mygo.Path
	if column {
		y -= k
		tip.MoveTo(x-5.86*k, y+9.31*k).LineTo(x, y+13*k).LineTo(x+5.86*k, y+9.31*k)
	} else {
		x -= k
		tip.MoveTo(x+9.31*k, y-5.86*k).LineTo(x+13*k, y).LineTo(x+9.31*k, y+5.86*k)
	}
	p.FillPath(tip.Close(), fill)
	p.Fill(mygo.Rect{X: x - 11*k, Y: y - 11*k, W: 22 * k, H: 22 * k}, fill, 11*k)
	white := mygo.RGB(255, 255, 255)
	p.Fill(mygo.Rect{X: x - 5*k, Y: y - .75*k, W: 10 * k, H: 1.5 * k}, white, .75*k)
	p.Fill(mygo.Rect{X: x - .75*k, Y: y - 5*k, W: 1.5 * k, H: 10 * k}, white, .75*k)
}

func (t *Table) cellView(v blockView, grid mygo.Element, cell *Cell, preview cellPreview, paneFocused bool) cellPreview {
	c := v.c
	r, col := cell.row, cell.col
	el := mygo.Column(c).Key(cell).ColumnStart(col+2).RowStart(r+2).ColumnSpan(cell.cols).RowSpan(cell.rows).
		RowIndex(r+1).ColumnIndex(col+1).MinHeight(36).MinWidth(0).Padding(8, 8).Justify(cell.Vertical).
		Focusable().FocusRing(false).Role(mygo.RoleCell).Label(fmt.Sprintf("第 %d 行，第 %d 列", r+1, col+1)).Border(1, theme.Color(v.t.Colors.Border))
	fill := mygo.Transparent
	if r < t.HeaderRows {
		el.Role(mygo.RoleColumnHeader)
		fill = theme.Color(v.t.Colors.Muted)
	} else if t.HeaderColumn && col == 0 {
		el.Role(mygo.RoleRowHeader)
		fill = theme.Color(v.t.Colors.Muted)
	}
	if cell.Background.A > 0 {
		fill = cell.Background
	}
	el.Background(fill)
	top, left := float32(0), float32(0)
	if r == 0 {
		top = 1
	}
	if col == 0 {
		left = 1
	}
	el.BorderWidth(top, 1, 1, left)
	var tl, tr, br, bl float32
	if r == 0 && col == 0 {
		tl = 4
	}
	if r == 0 && col+cell.cols >= t.Columns() {
		tr = 4
	}
	if r+cell.rows >= t.Rows() && col+cell.cols >= t.Columns() {
		br = 4
	}
	if r+cell.rows >= t.Rows() && col == 0 {
		bl = 4
	}
	if tl > 0 || tr > 0 || br > 0 || bl > 0 {
		el.Radius(tl, tr, br, bl)
	}
	selected, ok := t.Selection()
	active := ok && selected.contains(r, col)
	el.AccessSelected(active)
	isEditing := t.editing && t.At(t.cursor.row, t.cursor.col) == cell
	paintSelection := active && !t.editing
	if preview.active {
		paintSelection = preview.bounds.contains(r, col)
	}
	if paintSelection {
		// Match Quiet's cell selection wash (table.rs): translucent selection
		// overlay over selected cells only — never while typing inside a cell.
		el.DrawOver(func(p *mygo.Painter, b mygo.Rect) { p.Fill(b, theme.Color(v.t.Colors.Selection), 0) })
	}
	justEdited := false
	if !isEditing {
		el.Cursor(mygo.CursorText)
		el.Drag(cellDrag{t, cellPoint{r, col}})
		if el.Clicked() {
			if el.ClickModifiers()&mygo.Shift != 0 && (t.selected || t.editing) {
				t.Select(t.anchor.row, t.anchor.col, r, col)
				grid.Focus()
			} else {
				// Clicking inside a cell's text area puts the caret directly in place,
				// matching Quiet's document table editing (no extra input box or blue wash).
				t.editAt(r, col)
				isEditing, justEdited = true, true
			}
		}
	}
	var next cellPreview
	if from, over := mygo.DragOver[cellDrag](el); over && from.table == t {
		next = cellPreview{active: true, bounds: t.rectangle(from.point, cellPoint{r, col})}
	}
	if from, dropped := mygo.Drop[cellDrag](el); dropped && from.table == t {
		t.Select(from.point.row, from.point.col, r, col)
		grid.Focus()
	}
	el.Children(func() {
		// Pressing within Quiet's 8pt left padding (CELL_EDGE) selects that one cell.
		edge := mygo.Box(c).Absolute().Left(0).Top(0).Bottom(0).Width(8).Cursor(mygo.CursorDefault).AccessHidden(true)
		edge.Drag(cellDrag{t, cellPoint{r, col}})
		if edge.Clicked() {
			t.Select(r, col, r, col)
			grid.Focus()
		}
		if isEditing && len(cell.Blocks) == 0 {
			cell.Blocks = Blocks{P("")}
		}
		v.cell, v.compact, v.editCell = true, true, isEditing
		if isEditing && (paneFocused || justEdited) {
			v.editFocus = &t.focusEditor
			v.editTable = t
		} else {
			v.editFocus = nil
			v.editTable = nil
		}
		v.blocks(cell.Blocks)
	})
	return next
}
func (t *Table) keys(grid mygo.Element) {
	if t.editing {
		if grid.Shortcut(0, mygo.KeyEscape) || grid.Shortcut(mygo.Cmd, mygo.KeyEnter) {
			t.exitEdit()
			grid.Focus()
		}
		return
	}
	if !t.selected {
		return
	}
	grid.HandleInput(func(e mygo.InputEvent) bool {
		if e.Kind != mygo.InputText || e.Text == "" || strings.TrimSpace(e.Text) == "" {
			return false
		}
		cell := t.At(t.cursor.row, t.cursor.col)
		if cell == nil {
			return false
		}
		cell.Blocks = Blocks{P(e.Text)}
		t.editAt(cell.row, cell.col)
		return true
	})
	switch {
	case grid.Shortcut(0, mygo.KeyEscape):
		t.ClearSelection()
		return
	case grid.Shortcut(0, mygo.KeyEnter), grid.Shortcut(0, mygo.KeyF2):
		t.editAt(t.cursor.row, t.cursor.col)
		return
	case grid.Shortcut(0, mygo.KeyBackspace), grid.Shortcut(0, mygo.KeyDelete):
		t.clearSelectionCells()
		return
	case grid.Shortcut(0, mygo.KeyTab):
		t.stepCell(true)
		return
	case grid.Shortcut(mygo.Shift, mygo.KeyTab):
		t.stepCell(false)
		return
	}
	for _, direction := range []struct {
		key    mygo.Key
		dr, dc int
	}{{mygo.KeyLeft, 0, -1}, {mygo.KeyRight, 0, 1}, {mygo.KeyUp, -1, 0}, {mygo.KeyDown, 1, 0}} {
		extend := grid.Shortcut(mygo.Shift, direction.key)
		if !extend && !grid.Shortcut(0, direction.key) {
			continue
		}
		cell := t.At(t.cursor.row, t.cursor.col)
		row, col := cell.row, cell.col
		if direction.dr > 0 {
			row += cell.rows
		} else {
			row += direction.dr
		}
		if direction.dc > 0 {
			col += cell.cols
		} else {
			col += direction.dc
		}
		if t.At(row, col) == nil {
			return
		}
		anchor := cellPoint{row, col}
		if extend {
			anchor = t.anchor
		}
		t.Select(anchor.row, anchor.col, row, col)
		return
	}
}
func (t *Table) toolbar(v blockView, sel CellRange) {
	bar := mygo.Row(v.c).FillWidth().Wrap().Gap(3).PaddingStart(15).Role(mygo.RoleToolbar).Label("表格工具")
	bar.Children(func() {
		first := t.grid[sel.Top][sel.Left]
		canMerge := first.Bounds() != sel
		if ui.Button(v.c, "合并", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS, Disabled: !canMerge}).Clicked() {
			t.Merge(sel.Top, sel.Left, sel.Bottom, sel.Right)
		}
		if ui.Button(v.c, "拆分", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS, Disabled: first.rows*first.cols <= 1}).Clicked() {
			t.Split(sel.Top, sel.Left)
		}
		if tool(v.c, "加行").Clicked() {
			t.InsertRow(sel.Bottom + 1)
		}
		if tool(v.c, "加列").Clicked() {
			t.InsertColumn(sel.Right + 1)
		}
		if ui.Button(v.c, "删行", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS, Disabled: t.Rows() == 1}).Clicked() {
			t.DeleteRow(sel.Top)
		}
		if ui.Button(v.c, "删列", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS, Disabled: t.Columns() == 1}).Clicked() {
			t.DeleteColumn(sel.Left)
		}
		if tool(v.c, "底色").Clicked() {
			fill := theme.Color(v.t.Colors.Selection)
			if first.Background == fill {
				fill = mygo.Color{}
			}
			for _, cell := range t.origins() {
				if sel.contains(cell.row, cell.col) {
					cell.Background = fill
				}
			}
		}
		if tool(v.c, "标题行").Clicked() {
			if t.HeaderRows > 0 {
				t.HeaderRows = 0
			} else {
				t.HeaderRows = 1
			}
		}
		if tool(v.c, "标题列").Clicked() {
			t.HeaderColumn = !t.HeaderColumn
		}
	})
}
