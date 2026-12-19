package document

import (
	"fmt"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

const (
	tableBar       = 10
	tablePadTop    = 16
	tablePadRight  = 12
	tablePadBottom = 12
	tablePadLeft   = 16
	tableDragSlop  = 4
)

type cellPreview struct {
	bounds CellRange
	active bool
}

type tableSelection struct {
	t             *Table
	grid          mygo.Element
	previewActive *mygo.Signal[bool]
	previewCells  []*Cell
	previewSigs   map[*Cell]*mygo.Signal[bool]
	cells         map[*Cell]mygo.Element

	// Cell range drag (non-editing cell or 8pt left edge).
	pressed  bool
	dragging bool
	isEdge   bool
	shift    bool
	from     cellPoint
	anchor   cellPoint
	last     cellPoint
	startWin mygo.Point

	// Drag initiated inside an actively editing cell: stays as text selection
	// while inside the starting cell, switches to multi-cell range once the
	// pointer crosses into another cell.
	edPressed bool
	edMulti   bool
	edFrom    cellPoint
	edLast    cellPoint
}

func (ts *tableSelection) register(cell *Cell, el mygo.Element) {
	ts.cells[cell] = el
}

func (ts *tableSelection) unregister(cell *Cell, el mygo.Element) {
	if cur, ok := ts.cells[cell]; ok && cur == el {
		delete(ts.cells, cell)
		delete(ts.previewSigs, cell)
	}
}

func (ts *tableSelection) previewSignal(cell *Cell) *mygo.Signal[bool] {
	sig := ts.previewSigs[cell]
	if sig == nil {
		sig = mygo.NewSignal(slices.Contains(ts.previewCells, cell))
		ts.previewSigs[cell] = sig
	}
	return sig
}

func (ts *tableSelection) setPreview(p cellPreview) {
	var next []*Cell
	if p.active {
		for r := p.bounds.Top; r <= p.bounds.Bottom; r++ {
			for col := p.bounds.Left; col <= p.bounds.Right; col++ {
				if c := ts.t.At(r, col); c != nil && c.row == r && c.col == col {
					next = append(next, c)
				}
			}
		}
	}
	for _, old := range ts.previewCells {
		if !slices.Contains(next, old) {
			if sig := ts.previewSigs[old]; sig != nil {
				sig.Set(false)
			}
		}
	}
	for _, c := range next {
		if sig := ts.previewSigs[c]; sig != nil {
			sig.Set(true)
		}
	}
	ts.previewCells = next
	ts.previewActive.Set(p.active)
}

func (ts *tableSelection) cancel() bool {
	active := ts.dragging || ts.edMulti || ts.previewActive.Peek()
	ts.pressed, ts.dragging = false, false
	ts.edPressed, ts.edMulti = false, false
	if ts.previewActive.Peek() {
		ts.setPreview(cellPreview{})
	}
	return active
}

func (ts *tableSelection) slotAt(p mygo.Point, clamp bool) (cellPoint, bool) {
	var best cellPoint
	bestDist := float32(-1)
	for cell, el := range ts.cells {
		if !el.Valid() {
			continue
		}
		b := el.Bounds()
		if b.W <= 0 || b.H <= 0 {
			continue
		}
		if b.Contains(p) {
			return cellPoint{cell.row, cell.col}, true
		}
		if !clamp {
			continue
		}
		dx := max(b.X-p.X, max(0, p.X-(b.X+b.W)))
		dy := max(b.Y-p.Y, max(0, p.Y-(b.Y+b.H)))
		dist := dx*dx + dy*dy
		if bestDist < 0 || dist < bestDist {
			bestDist = dist
			best = cellPoint{cell.row, cell.col}
		}
	}
	return best, bestDist >= 0
}

func (ts *tableSelection) colAt(x float32) (int, bool) {
	bestCol := -1
	bestDist := float32(-1)
	for cell, el := range ts.cells {
		if !el.Valid() {
			continue
		}
		b := el.Bounds()
		if b.W <= 0 {
			continue
		}
		dx := max(b.X-x, max(0, x-(b.X+b.W)))
		if bestDist < 0 || dx < bestDist || (dx == bestDist && cell.cols == 1) {
			bestDist = dx
			// Map x proportionally inside merged columns.
			c := cell.col
			if cell.cols > 1 && b.W > 0 {
				frac := min(max((x-b.X)/b.W, 0), 0.9999)
				c = min(cell.col+cell.cols-1, cell.col+int(frac*float32(cell.cols)))
			}
			bestCol = c
		}
	}
	return bestCol, bestCol >= 0
}

func (ts *tableSelection) rowAt(y float32) (int, bool) {
	bestRow := -1
	bestDist := float32(-1)
	for cell, el := range ts.cells {
		if !el.Valid() {
			continue
		}
		b := el.Bounds()
		if b.H <= 0 {
			continue
		}
		dy := max(b.Y-y, max(0, y-(b.Y+b.H)))
		if bestDist < 0 || dy < bestDist || (dy == bestDist && cell.rows == 1) {
			bestDist = dy
			r := cell.row
			if cell.rows > 1 && b.H > 0 {
				frac := min(max((y-b.Y)/b.H, 0), 0.9999)
				r = min(cell.row+cell.rows-1, cell.row+int(frac*float32(cell.rows)))
			}
			bestRow = r
		}
	}
	return bestRow, bestRow >= 0
}

func (ts *tableSelection) handleEditPointer(cell *Cell, ev mygo.PointerEvent) {
	if ev.Button != 0 {
		return
	}
	switch ev.Kind {
	case mygo.PointerPress:
		ts.edPressed = true
		ts.edMulti = false
		ts.edFrom = cellPoint{cell.row, cell.col}
		ts.edLast = ts.edFrom
	case mygo.PointerMove:
		if !ts.edPressed {
			return
		}
		fromCell := ts.t.At(ts.edFrom.row, ts.edFrom.col)
		if fromCell == nil {
			return
		}
		fromEl := ts.cells[fromCell]
		inFrom := fromEl.Valid() && fromEl.Bounds().Contains(ev.Window)
		if inFrom {
			if ts.edMulti && ts.previewActive.Peek() {
				ts.setPreview(cellPreview{})
			}
			ts.edLast = ts.edFrom
			return
		}
		pt, ok := ts.slotAt(ev.Window, true)
		if !ok {
			return
		}
		if ts.t.At(pt.row, pt.col) == fromCell {
			if ts.edMulti && ts.previewActive.Peek() {
				ts.setPreview(cellPreview{})
			}
			return
		}
		ts.edMulti = true
		ts.edLast = pt
		ts.setPreview(cellPreview{active: true, bounds: ts.t.rectangle(ts.edFrom, pt)})
	case mygo.PointerRelease:
		if !ts.edPressed {
			return
		}
		multi := ts.edMulti
		from := ts.edFrom
		last := ts.edLast
		hadPreview := ts.previewActive.Peek()
		ts.edPressed, ts.edMulti = false, false
		if hadPreview {
			ts.setPreview(cellPreview{})
		}
		if multi && hadPreview {
			if pt, ok := ts.slotAt(ev.Window, true); ok {
				last = pt
			}
			ts.t.Select(from.row, from.col, last.row, last.col)
			ts.grid.Focus()
		}
	case mygo.PointerCancel:
		ts.edPressed, ts.edMulti = false, false
		if ts.previewActive.Peek() {
			ts.setPreview(cellPreview{})
		}
	}
}

func (ts *tableSelection) handleCellPointer(cell *Cell, isEdge bool, markEdited func(), ev mygo.PointerEvent) {
	if ev.Button != 0 {
		return
	}
	if !isEdge && ts.t.editing && ts.t.At(ts.t.cursor.row, ts.t.cursor.col) == cell {
		ts.handleEditPointer(cell, ev)
		return
	}
	switch ev.Kind {
	case mygo.PointerPress:
		ts.pressed = true
		ts.dragging = false
		ts.isEdge = isEdge
		ts.shift = ev.Mods&mygo.Shift != 0
		ts.from = cellPoint{cell.row, cell.col}
		ts.anchor = ts.from
		if ts.shift && (ts.t.selected || ts.t.editing) {
			ts.anchor = ts.t.anchor
		}
		ts.last = ts.from
		ts.startWin = ev.Window
	case mygo.PointerMove:
		if !ts.pressed {
			return
		}
		if !ts.dragging {
			dx, dy := ev.Window.X-ts.startWin.X, ev.Window.Y-ts.startWin.Y
			if dx*dx+dy*dy < tableDragSlop*tableDragSlop {
				return
			}
			ts.dragging = true
		}
		if pt, ok := ts.slotAt(ev.Window, true); ok {
			ts.last = pt
		}
		ts.setPreview(cellPreview{active: true, bounds: ts.t.rectangle(ts.anchor, ts.last)})
	case mygo.PointerRelease:
		if !ts.pressed {
			return
		}
		dragging := ts.dragging
		anchor := ts.anchor
		last := ts.last
		shift := ts.shift || ev.Mods&mygo.Shift != 0
		edge := ts.isEdge
		ts.pressed, ts.dragging = false, false
		if dragging {
			if ts.previewActive.Peek() {
				ts.setPreview(cellPreview{})
			}
			if pt, ok := ts.slotAt(ev.Window, true); ok {
				last = pt
			}
			ts.t.Select(anchor.row, anchor.col, last.row, last.col)
			ts.grid.Focus()
			return
		}
		r, col := cell.row, cell.col
		if shift && (ts.t.selected || ts.t.editing) {
			ts.t.Select(ts.t.anchor.row, ts.t.anchor.col, r, col)
			ts.grid.Focus()
			return
		}
		if edge {
			ts.t.Select(r, col, r, col)
			ts.grid.Focus()
			return
		}
		// Clicking inside a cell's text area puts the caret directly in place,
		// matching Quiet's document table editing (no extra input box or blue wash).
		if len(cell.Blocks) == 0 {
			cell.Blocks = Blocks{P("")}
		}
		markEdited()
		ts.t.editAt(r, col)
	case mygo.PointerCancel:
		ts.cancel()
	}
}

func (t *Table) draw(v blockView) {
	if t.Rows() == 0 {
		*t = *NewTable(1, 1)
	}
	rev := t.revision()
	outer := mygo.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(5))
	var paneHasFocus bool
	outer.OnFocusLeave(func() {
		paneHasFocus = false
		if t.editing {
			t.editing, t.focusEditor = false, false
			t.focusState().clear()
			t.syncSelection()
		}
	})
	mygo.Watch(outer.FocusWithin, func(in, _ bool) {
		if in {
			paneHasFocus = true
		}
	})
	paneFocused := func() bool {
		return paneHasFocus || outer.FocusWithin()
	}

	outer.Children(func() {
		scroll := mygo.ScrollView().Style(
			s.Direction(s.Horizontal), s.Overflow(s.ScrollX),
			s.Width(s.Fill), s.MinWidth(0),
		)
		scroll.Children(func() {
			// editor/table.rs BAR is 10pt. Keeping the pin gutters as padding on
			// grid (rather than scroll) keeps the 16pt left gutter in view when
			// focusing a wide table calls reveal on grid.
			totalWidth := func() float32 {
				rev.Get()
				w := float32(tableBar)
				for _, cw := range t.widths {
					w += cw
				}
				return w
			}
			gridHovered := mygo.NewSignal(false)
			previewActive := mygo.NewSignal(false)
			selMeta := t.selMeta()
			editSel := mygo.NewSelector(t.editCellSignal())
			cursorSel := mygo.NewSelector(t.cursorCellSignal())

			var grid mygo.Element
			grid = mygo.Box().Key("cells").Style(
				s.Width(func() float32 { return totalWidth() + tablePadLeft + tablePadRight }),
				s.Padding(tablePadTop, tablePadRight, tablePadBottom, tablePadLeft),
				s.NoShrink(true),
				s.Columns(func() s.TrackList {
					rev.Get()
					tracks := make([]s.Track, 0, len(t.widths)+1)
					tracks = append(tracks, s.Fixed(tableBar))
					for _, cw := range t.widths {
						tracks = append(tracks, s.Fixed(cw))
					}
					return s.Tracks(tracks...)
				}),
				s.Dynamic(func() s.Attr {
					if !selMeta.Get().hasSel && grid.Valid() && grid.FocusVisible() {
						return theme.FocusRingAttr(v.theme(), false)
					}
					return s.Attr{}
				}),
			).Role(mygo.RoleGrid).Multiselectable(true).Label("文档表格").
				RowCount(t.Rows()).ColumnCount(t.Columns()).
				Focusable().FocusRing(false).OnHover(gridHovered.Set)

			gridDims := mygo.NewMemo(func() [2]int {
				rev.Get()
				return [2]int{t.Rows(), t.Columns()}
			})
			firstDims := true
			mygo.Watch(gridDims.Get, func(d, _ [2]int) {
				if firstDims {
					firstDims = false
					return
				}
				grid.RowCount(d[0]).ColumnCount(d[1])
			})

			selCtl := &tableSelection{
				t:             t,
				grid:          grid,
				previewActive: previewActive,
				previewSigs:   make(map[*Cell]*mygo.Signal[bool]),
				cells:         make(map[*Cell]mygo.Element),
			}

			gridSize := grid.Size()
			active := func() bool {
				m := selMeta.Get()
				return m.hasSel || m.editing || gridHovered.Get() || grid.FocusWithin()
			}

			var axisEls []mygo.Element
			axisFocused := func() bool {
				for _, el := range axisEls {
					if el.Valid() && el.FocusWithin() {
						return true
					}
				}
				return false
			}

			doInsert := func(column bool, at int) {
				if column {
					t.InsertColumn(at)
				} else {
					t.InsertRow(at)
				}
				grid.Focus()
			}

			colIndices := func() []int {
				rev.Get()
				n := t.Columns()
				out := make([]int, n)
				for i := range n {
					out[i] = i
				}
				return out
			}
			rowIndices := func() []int {
				rev.Get()
				n := t.Rows()
				out := make([]int, n)
				for i := range n {
					out[i] = i
				}
				return out
			}

			grid.Children(func() {
				mygo.For(colIndices, func(c int) int { return c }, func(col int) {
					hotZ := mygo.NewSignal(0)
					h := mygo.Box().Style(
						s.ColumnStart(int16(col+2)), s.RowStart(1), s.Height(tableBar),
						s.ZIndex(hotZ),
					)
					axisEls = append(axisEls, h)
					mygo.OnCleanup(func() {
						for i, el := range axisEls {
							if el == h {
								axisEls = append(axisEls[:i], axisEls[i+1:]...)
								break
							}
						}
					})
					selected := func() bool {
						m := selMeta.Get()
						return m.fullCols && col >= m.colLeft && col <= m.colRight
					}
					h.Children(func() {
						var barDragging, pointerHandled bool
						barAnchor := col
						btn := axisButton(v, fmt.Sprintf("选择第 %d 列", col+1), active, selected)
						btn.OnPointer(func(e mygo.PointerEvent) {
							if e.Button != 0 {
								return
							}
							switch e.Kind {
							case mygo.PointerPress:
								barDragging = true
								pointerHandled = true
								if e.Mods&mygo.Shift != 0 && t.selected {
									barAnchor = t.anchor.col
								} else {
									barAnchor = col
								}
								t.Select(0, barAnchor, t.Rows()-1, col)
								grid.Focus()
							case mygo.PointerMove:
								if !barDragging {
									return
								}
								if target, ok := selCtl.colAt(e.Window.X); ok {
									t.Select(0, barAnchor, t.Rows()-1, target)
								}
							case mygo.PointerRelease:
								barDragging = false
								if !btn.Valid() || !btn.Bounds().Contains(e.Window) {
									pointerHandled = false
								}
							case mygo.PointerCancel:
								barDragging = false
								pointerHandled = false
							}
						})
						btn.OnClick(func() {
							if pointerHandled {
								pointerHandled = false
								return
							}
							t.Select(0, col, t.Rows()-1, col)
							grid.Focus()
						})
						var dragging bool
						var startWinX, startW float32
						edge := mygo.Box().Style(
							s.Position(s.Absolute), s.Right(0), s.Top(0), s.Bottom(0),
							s.Width(6), s.Cursor(s.CursorResizeEW),
						).Label(fmt.Sprintf("调整第 %d 列宽度", col+1))
						edge.OnPointer(func(e mygo.PointerEvent) {
							switch e.Kind {
							case mygo.PointerPress:
								if e.Button != 0 || col >= t.Columns() {
									return
								}
								dragging = true
								startWinX = e.Window.X
								startW = t.widths[col]
							case mygo.PointerMove:
								if !dragging || col >= t.Columns() {
									return
								}
								t.SetColumnWidth(col, startW+(e.Window.X-startWinX))
							case mygo.PointerRelease, mygo.PointerCancel:
								dragging = false
							}
						})
						tablePins(v, hotZ, true, col, func() int { rev.Get(); return t.Columns() }, func() float32 {
							return max(0, gridSize.Get().Height-tableBar-tablePadTop-tablePadBottom)
						}, active, doInsert)
					})
				})

				mygo.For(rowIndices, func(r int) int { return r }, func(r int) {
					hotZ := mygo.NewSignal(0)
					h := mygo.Box().Style(
						s.ColumnStart(1), s.RowStart(int16(r+2)), s.MinHeight(32),
						s.ZIndex(hotZ),
					)
					axisEls = append(axisEls, h)
					mygo.OnCleanup(func() {
						for i, el := range axisEls {
							if el == h {
								axisEls = append(axisEls[:i], axisEls[i+1:]...)
								break
							}
						}
					})
					selected := func() bool {
						m := selMeta.Get()
						return m.fullRows && r >= m.rowTop && r <= m.rowBottom
					}
					h.Children(func() {
						var barDragging, pointerHandled bool
						barAnchor := r
						btn := axisButton(v, fmt.Sprintf("选择第 %d 行", r+1), active, selected)
						btn.OnPointer(func(e mygo.PointerEvent) {
							if e.Button != 0 {
								return
							}
							switch e.Kind {
							case mygo.PointerPress:
								barDragging = true
								pointerHandled = true
								if e.Mods&mygo.Shift != 0 && t.selected {
									barAnchor = t.anchor.row
								} else {
									barAnchor = r
								}
								t.Select(barAnchor, 0, r, t.Columns()-1)
								grid.Focus()
							case mygo.PointerMove:
								if !barDragging {
									return
								}
								if target, ok := selCtl.rowAt(e.Window.Y); ok {
									t.Select(barAnchor, 0, target, t.Columns()-1)
								}
							case mygo.PointerRelease:
								barDragging = false
								if !btn.Valid() || !btn.Bounds().Contains(e.Window) {
									pointerHandled = false
								}
							case mygo.PointerCancel:
								barDragging = false
								pointerHandled = false
							}
						})
						btn.OnClick(func() {
							if pointerHandled {
								pointerHandled = false
								return
							}
							t.Select(r, 0, r, t.Columns()-1)
							grid.Focus()
						})
						tablePins(v, hotZ, false, r, func() int { rev.Get(); return t.Rows() }, func() float32 {
							return max(0, totalWidth()-tableBar)
						}, active, doInsert)
					})
				})

				mygo.For(func() []*Cell {
					rev.Get()
					return t.origins()
				}, func(c *Cell) *Cell { return c }, func(cell *Cell) {
					t.cellView(v, grid, cell, selCtl, editSel, cursorSel, paneFocused, func() { paneHasFocus = true })
				})
			})

			mygo.Watch(t.cursorCellSignal().Get, func(cur, _ *Cell) {
				if cur == nil {
					grid.ActiveDescendant(mygo.Element{})
					return
				}
				if el, ok := selCtl.cells[cur]; ok && el.Valid() {
					grid.ActiveDescendant(el)
				}
			})

			t.bindKeys(grid, selCtl, axisFocused)
		})

		mygo.Show(func() bool {
			return t.selMeta().Get().hasSel
		}, func() {
			t.toolbar(v)
		})
	})
}

func axisButton(v blockView, label string, active, selected func() bool) mygo.Element {
	return mygo.ButtonBase().Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
		s.Radius(2), s.Cursor(s.CursorPointer),
		s.Dynamic(func() s.Attr {
			if !active() {
				return s.Background(s.Transparent)
			}
			c := &v.theme().Colors
			if selected() {
				return s.Background(theme.Color(c.Link))
			}
			selFill := theme.Color(c.Selection)
			return s.Of(
				s.Background(theme.Color(c.Muted)),
				s.Hover(s.Background(selFill)),
				s.FocusVisible(s.Background(selFill)),
			)
		}),
	).Label(label)
}

// Each track owns its leading boundary. The last track owns its trailing one too.
func tablePins(v blockView, barZ *mygo.Signal[int], column bool, index int, countFn func() int, reachFn func() float32, active func() bool, onInsert func(column bool, at int)) {
	axis := "行"
	if column {
		axis = "列"
	}
	pinIndices := func() []int {
		n := countFn()
		if index == n-1 {
			return []int{index, index + 1}
		}
		return []int{index}
	}
	hotCount := 0
	mygo.For(pinIndices, func(at int) int { return at }, func(at int) {
		isLeading := at == index
		labelFn := func() string {
			n := countFn()
			if at == n {
				return "在末尾插入" + axis
			}
			return fmt.Sprintf("在第 %d %s前插入%s", at+1, axis, axis)
		}
		hovered := mygo.NewSignal(false)
		var pin mygo.Element
		hot := func() bool {
			return hovered.Get() || (pin.Valid() && pin.FocusVisible())
		}

		// editor/table.rs uses a 15 × 16 / 19 × 15 dot target, growing into
		// a 22 × 24 column pin or 24 × 22 row pin, with a 2pt insertion line.
		dims := func() (w, h float32) {
			if hot() {
				if column {
					return 22, 24
				}
				return 24, 22
			}
			if column {
				return 15, 16
			}
			return 19, 15
		}

		pin = mygo.ButtonBase().Key(at).Style(
			s.Position(s.Absolute), s.Cursor(s.CursorPointer),
			s.Dynamic(func() s.Attr {
				w, h := dims()
				attrs := []s.Attr{s.Width(w), s.Height(h)}
				if column {
					top := float32(-14)
					if hot() {
						top = -15.4
					}
					attrs = append(attrs, s.Top(top))
					if isLeading {
						attrs = append(attrs, s.Left(-w/2))
					} else {
						attrs = append(attrs, s.Right(-w/2))
					}
				} else {
					attrs = append(attrs, s.Left(-15.5))
					if isLeading {
						attrs = append(attrs, s.Top(-h/2))
					} else {
						attrs = append(attrs, s.Bottom(-h/2))
					}
				}
				return s.Of(attrs...)
			}),
		).Label(labelFn).OnHover(hovered.Set).OnClick(func() {
			onInsert(column, at)
		})

		k := mygo.NewAnimated(0, mygo.Animation{Duration: 200 * time.Millisecond, Ease: mygo.Linear})
		wasHot := false
		mygo.Watch(hot, func(isHot, _ bool) {
			if isHot != wasHot {
				wasHot = isHot
				if isHot {
					hotCount++
				} else {
					hotCount = max(0, hotCount-1)
				}
				if hotCount > 0 {
					barZ.Set(2)
				} else {
					barZ.Set(0)
				}
			}
			if isHot {
				k.Set(1)
			} else {
				k.Jump(0)
			}
		})
		mygo.OnCleanup(func() {
			if wasHot {
				hotCount = max(0, hotCount-1)
				if hotCount == 0 {
					barZ.Set(0)
				}
			}
		})

		mygo.Show(hot, func() {
			mygo.Box().Style(
				s.Position(s.Absolute),
				s.Background(func() s.Color { return theme.Color(v.theme().Colors.Link) }),
				s.Dynamic(func() s.Attr {
					reach := reachFn()
					if column {
						attrs := []s.Attr{s.Top(tableBar + 1), s.Width(2), s.Height(max(0, reach-1))}
						if isLeading {
							attrs = append(attrs, s.Left(-1))
						} else {
							attrs = append(attrs, s.Right(-1))
						}
						return s.Of(attrs...)
					}
					attrs := []s.Attr{s.Left(tableBar + 1), s.Width(max(0, reach-1)), s.Height(2)}
					if isLeading {
						attrs = append(attrs, s.Top(-1))
					} else {
						attrs = append(attrs, s.Bottom(-1))
					}
					return s.Of(attrs...)
				}),
			).IgnoreInput(true).AccessHidden(true)
		})

		var drawVisible bool
		var drawK float32
		var drawFill, drawDot s.Color
		mygo.Effect(func() {
			drawVisible = active() || hot()
			drawK = k.Get()
			drawFill = theme.Color(v.theme().Colors.Link)
			drawDot = theme.Color(v.theme().Colors.MutedForeground)
			pin.Repaint()
		})
		pin.Draw(func(p *mygo.Painter, rect mygo.Rect) {
			if !drawVisible {
				return
			}
			drawInsertPin(p, rect, column, drawK, drawFill, drawDot)
		})
		ui.Tooltip(pin, "插入"+axis, ui.TooltipProps{Side: ui.TooltipAbove})
	})
}

// The reference row-add.svg and column-add.svg use an 11pt circle with a
// 2pt pointed tip and a 10 × 1.5pt plus. The active theme supplies the accent.
func drawInsertPin(p *mygo.Painter, r mygo.Rect, column bool, k float32, fill, dot s.Color) {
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
	white := s.RGB(255, 255, 255)
	p.Fill(mygo.Rect{X: x - 5*k, Y: y - .75*k, W: 10 * k, H: 1.5 * k}, white, .75*k)
	p.Fill(mygo.Rect{X: x - .75*k, Y: y - 5*k, W: 1.5 * k, H: 10 * k}, white, .75*k)
}

func (t *Table) cellRadii(cell *Cell) [4]float32 {
	var tl, tr, br, bl float32
	if cell.row == 0 && cell.col == 0 {
		tl = 4
	}
	if cell.row == 0 && cell.col+cell.cols >= t.Columns() {
		tr = 4
	}
	if cell.row+cell.rows >= t.Rows() && cell.col+cell.cols >= t.Columns() {
		br = 4
	}
	if cell.row+cell.rows >= t.Rows() && cell.col == 0 {
		bl = 4
	}
	return [4]float32{tl, tr, br, bl}
}

func (t *Table) cellView(v blockView, grid mygo.Element, cell *Cell, selCtl *tableSelection, editSel, cursorSel *mygo.Selector[*Cell], paneFocused func() bool, markEdited func()) {
	rev := t.revision()
	isEditing := func() bool { return editSel.Is(cell) }
	cellSel := t.cellSelectedSignal(cell)
	isSelected := cellSel.Get

	role := mygo.RoleCell
	if cell.row < t.HeaderRows {
		role = mygo.RoleColumnHeader
	} else if t.HeaderColumn && cell.col == 0 {
		role = mygo.RoleRowHeader
	}

	cellPos := mygo.NewMemo(func() [2]int {
		rev.Get()
		return [2]int{cell.row, cell.col}
	})
	cellRadii := mygo.NewMemo(func() [4]float32 {
		rev.Get()
		return t.cellRadii(cell)
	})

	el := mygo.Column().Key(cell).Style(
		s.MinHeight(36), s.MinWidth(0), s.Padding(8, 8),
		s.BorderColor(func() s.Color { return theme.Color(v.theme().Colors.Border) }),
		s.Cursor(func() s.CursorShape {
			if isEditing() {
				return s.CursorDefault
			}
			return s.CursorText
		}),
		s.Dynamic(func() s.Attr {
			rev.Get()
			r, col := cell.row, cell.col
			fill := s.Transparent
			if r < t.HeaderRows || (t.HeaderColumn && col == 0) {
				fill = theme.Color(v.theme().Colors.Muted)
			}
			if cell.Background.A > 0 {
				fill = cell.Background
			}
			var top, left float32
			if r == 0 {
				top = 1
			}
			if col == 0 {
				left = 1
			}
			rad := t.cellRadii(cell)
			attrs := []s.Attr{
				s.ColumnStart(int16(col + 2)),
				s.RowStart(int16(r + 2)),
				s.ColumnSpan(int16(cell.cols)),
				s.RowSpan(int16(cell.rows)),
				s.Justify(cell.Vertical),
				s.Background(fill),
				s.BorderWidth(top, 1, 1, left),
			}
			if rad[0] > 0 || rad[1] > 0 || rad[2] > 0 || rad[3] > 0 {
				attrs = append(attrs, s.Radius(rad[0], rad[1], rad[2], rad[3]))
			}
			return s.Of(attrs...)
		}),
		s.Dynamic(func() s.Attr {
			if cursorSel.Is(cell) && grid.FocusVisible() {
				return theme.FocusRingAttr(v.theme(), false)
			}
			return s.Attr{}
		}),
	).RowIndex(cell.row + 1).ColumnIndex(cell.col + 1).
		Focusable().TabStop(false).FocusRing(false).Role(role).
		Label(func() string {
			p := cellPos.Get()
			return fmt.Sprintf("第 %d 行，第 %d 列", p[0]+1, p[1]+1)
		}).
		AccessSelected(isSelected)

	firstPos := true
	mygo.Watch(cellPos.Get, func(p, _ [2]int) {
		if firstPos {
			firstPos = false
			return
		}
		el.RowIndex(p[0] + 1).ColumnIndex(p[1] + 1)
	})

	selCtl.register(cell, el)
	mygo.OnCleanup(func() { selCtl.unregister(cell, el) })

	// Match Quiet's cell selection wash (table.rs): translucent selection
	// overlay over selected cells only — never while typing inside a cell.
	var paintSel bool
	var selColor s.Color
	var selRadii [4]float32
	previewCell := selCtl.previewSignal(cell)
	mygo.Effect(func() {
		if selCtl.previewActive.Get() {
			paintSel = previewCell.Get()
		} else {
			paintSel = isSelected()
		}
		selColor = theme.Color(v.theme().Colors.Selection)
		selRadii = cellRadii.Get()
		el.Repaint()
	})
	el.DrawOver(func(p *mygo.Painter, b mygo.Rect) {
		if paintSel {
			p.FillRadii(b, selRadii, selColor)
		}
	})

	el.OnPointer(func(ev mygo.PointerEvent) {
		selCtl.handleCellPointer(cell, false, markEdited, ev)
	})

	el.Children(func() {
		// Pressing within Quiet's 8pt left padding (CELL_EDGE) selects that one cell
		// (or extends with Shift / drags a multi-cell selection without ghost copy).
		edge := mygo.Box().Style(
			s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Width(8), s.Cursor(s.CursorDefault),
		).AccessHidden(true)
		edge.OnPointer(func(ev mygo.PointerEvent) {
			selCtl.handleCellPointer(cell, true, markEdited, ev)
		})
		cv := v
		cv.cell, cv.compact = true, true
		cv.editCell = isEditing
		cv.editFocus = t.focusState()
		cv.editTable = t
		cv.editDrag = func(ev mygo.PointerEvent) {
			selCtl.handleEditPointer(cell, ev)
		}
		cv.editPaneFocused = paneFocused
		cv.treeRev = rev
		cv.blocks(&cell.Blocks)
	})
}

func (t *Table) selectionTSV() string {
	sel, ok := t.Selection()
	if !ok {
		return ""
	}
	var lines []string
	for r := sel.Top; r <= sel.Bottom; r++ {
		cols := make([]string, 0, sel.Right-sel.Left+1)
		for col := sel.Left; col <= sel.Right; col++ {
			cell := t.At(r, col)
			if cell != nil && cell.row == r && cell.col == col {
				var parts []string
				for _, b := range cell.Blocks {
					if b != nil {
						parts = append(parts, b.Text.String())
					}
				}
				cols = append(cols, strings.Join(parts, " "))
			} else {
				cols = append(cols, "")
			}
		}
		lines = append(lines, strings.Join(cols, "\t"))
	}
	return strings.Join(lines, "\n")
}

func (t *Table) bindKeys(grid mygo.Element, selCtl *tableSelection, axisFocused func() bool) {
	grid.OnShortcut(0, mygo.KeyEscape, func() {
		if selCtl.cancel() {
			return
		}
		if axisFocused() {
			return
		}
		if t.editing {
			t.exitEdit()
			grid.Focus()
		} else if t.selected {
			t.ClearSelection()
		}
	})
	grid.OnShortcut(mygo.Cmd, mygo.KeyEnter, func() {
		if axisFocused() {
			return
		}
		if t.editing {
			t.exitEdit()
			grid.Focus()
		}
	})
	grid.ObserveInput(func(e mygo.InputEvent) {
		if t.editing || !t.selected || axisFocused() {
			return
		}
		if e.Kind != mygo.InputText || e.Text == "" || strings.TrimSpace(e.Text) == "" {
			return
		}
		cell := t.At(t.cursor.row, t.cursor.col)
		if cell == nil {
			return
		}
		cell.Blocks = Blocks{P(e.Text)}
		t.editAt(cell.row, cell.col)
	})
	grid.OnKey(func(ev mygo.KeyEvent) bool {
		if ev.Key == mygo.KeyEscape && selCtl.cancel() {
			return true
		}
		if t.editing || !t.selected || axisFocused() {
			return false
		}
		switch {
		case ev.Mods == mygo.Cmd && ev.Key == mygo.KeyC:
			if c := mygo.Current(); c != nil {
				c.WriteClipboard(t.selectionTSV())
			}
			return true
		case ev.Mods == 0 && (ev.Key == mygo.KeyEnter || ev.Key == mygo.KeyF2):
			t.editAt(t.cursor.row, t.cursor.col)
			return true
		case ev.Mods == 0 && (ev.Key == mygo.KeyBackspace || ev.Key == mygo.KeyDelete):
			t.clearSelectionCells()
			return true
		case ev.Mods == 0 && ev.Key == mygo.KeyTab:
			t.stepCell(true)
			return true
		case ev.Mods == mygo.Shift && ev.Key == mygo.KeyTab:
			t.stepCell(false)
			return true
		}
		if ev.Mods != 0 && ev.Mods != mygo.Shift {
			return false
		}
		extend := ev.Mods == mygo.Shift
		var dr, dc int
		switch ev.Key {
		case mygo.KeyLeft:
			dc = -1
		case mygo.KeyRight:
			dc = 1
		case mygo.KeyUp:
			dr = -1
		case mygo.KeyDown:
			dr = 1
		default:
			return false
		}
		cell := t.At(t.cursor.row, t.cursor.col)
		if cell == nil {
			return true
		}
		row, col := cell.row, cell.col
		if dr > 0 {
			row += cell.rows
		} else {
			row += dr
		}
		if dc > 0 {
			col += cell.cols
		} else {
			col += dc
		}
		if t.At(row, col) == nil {
			return true
		}
		anchor := cellPoint{row, col}
		if extend {
			anchor = t.anchor
		}
		t.Select(anchor.row, anchor.col, row, col)
		return true
	})
}

func (t *Table) toolbar(v blockView) {
	rev := t.revision()
	selMeta := t.selMeta()
	bar := mygo.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(3), s.PaddingStart(15)).Role(mygo.RoleToolbar).Label("表格工具")
	bar.Children(func() {
		ui.Button("合并", ui.ButtonProps{
			Variant:      ui.ButtonGhost,
			Size:         ui.SizeXS,
			DisabledWhen: func() bool { return !selMeta.Get().canMerge },
		}).OnClick(func() {
			if r, ok := t.Selection(); ok {
				t.Merge(r.Top, r.Left, r.Bottom, r.Right)
			}
		})
		ui.Button("拆分", ui.ButtonProps{
			Variant:      ui.ButtonGhost,
			Size:         ui.SizeXS,
			DisabledWhen: func() bool { return !selMeta.Get().canSplit },
		}).OnClick(func() {
			if r, ok := t.Selection(); ok {
				t.Split(r.Top, r.Left)
			}
		})
		tool("加行").OnClick(func() {
			if r, ok := t.Selection(); ok {
				t.InsertRow(r.Bottom + 1)
			}
		})
		tool("加列").OnClick(func() {
			if r, ok := t.Selection(); ok {
				t.InsertColumn(r.Right + 1)
			}
		})
		ui.Button("删行", ui.ButtonProps{
			Variant: ui.ButtonGhost, Size: ui.SizeXS,
			DisabledWhen: func() bool { rev.Get(); return t.Rows() == 1 },
		}).OnClick(func() {
			if r, ok := t.Selection(); ok {
				for n := r.Bottom - r.Top + 1; n > 0 && t.Rows() > 1; n-- {
					t.DeleteRow(r.Top)
				}
			}
		})
		ui.Button("删列", ui.ButtonProps{
			Variant: ui.ButtonGhost, Size: ui.SizeXS,
			DisabledWhen: func() bool { rev.Get(); return t.Columns() == 1 },
		}).OnClick(func() {
			if r, ok := t.Selection(); ok {
				for n := r.Right - r.Left + 1; n > 0 && t.Columns() > 1; n-- {
					t.DeleteColumn(r.Left)
				}
			}
		})
		tool("底色").OnClick(func() {
			r, ok := t.Selection()
			if !ok {
				return
			}
			first := t.grid[r.Top][r.Left]
			fill := theme.Color(v.theme().Colors.Selection)
			if first.Background == fill {
				fill = s.Transparent
			}
			for _, cell := range t.origins() {
				if r.contains(cell.row, cell.col) {
					cell.Background = fill
				}
			}
			t.bump()
		})
		tool("标题行").OnClick(func() {
			if t.HeaderRows > 0 {
				t.HeaderRows = 0
			} else {
				t.HeaderRows = 1
			}
			t.bump()
		})
		tool("标题列").OnClick(func() {
			t.HeaderColumn = !t.HeaderColumn
			t.bump()
		})
	})
}
