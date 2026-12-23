package document

import (
	"slices"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// A boundary belongs to the track before it. Its index is one-based, so
// the zero value denotes no hover. A merge has no internal boundaries.
type tableBoundary struct {
	column bool
	after  int
}

// Keep the preview out of Table so autosave and history see only the final
// dimensions. For a fitted table freeze the widths as displayed on press.
type tableResize struct {
	tableBoundary
	initial float32
	size    *mygo.Signal[float32]
	widths  []float32
}

func (ts *tableSelection) rowHeight(row int) float32 {
	ts.t.revision().Get()
	if drag := ts.resize.Get(); drag != nil && !drag.column && drag.after == row+1 {
		return drag.size.Get()
	}
	return max(minRowHeight, ts.t.RowHeight(row))
}

// A manual row height adds room for alignment. Keep explicit choices
// (including top) and center an unconfigured cell in that extra room.
func (t *Table) vertical(c *Cell, preview *tableResize) s.Alignment {
	if c.Vertical != 0 {
		return c.Vertical
	}
	for row := c.row; row < c.row+c.rows; row++ {
		if t.RowHeight(row) > 0 || preview != nil && !preview.column && preview.after == row+1 && preview.size.Get() != preview.initial {
			return s.Center
		}
	}
	return s.Start
}

func (ts *tableSelection) resizeHandle(v blockView, cell *Cell, column bool) {
	t := ts.t
	boundary := func() tableBoundary {
		if column {
			return tableBoundary{true, cell.col + cell.cols}
		}
		return tableBoundary{false, cell.row + cell.rows}
	}
	edge := mygo.Box().Style(s.Dynamic(func() s.Attr {
		t.revision().Get()
		if column {
			// Quiet places seven points on the left and three on the right.
			return s.Of(s.ColumnStart(int16(cell.col+cell.cols+1)), s.RowStart(int16(cell.row+2)), s.RowSpan(int16(cell.rows)), s.AlignSelf(s.Stretch), s.JustifySelf(s.End), s.MarginEnd(-3), s.Width(10), s.ZIndex(4), s.Cursor(s.CursorResizeEW))
		}
		return s.Of(s.ColumnStart(int16(cell.col+2)), s.ColumnSpan(int16(cell.cols)), s.RowStart(int16(cell.row+cell.rows+1)), s.AlignSelf(s.End), s.JustifySelf(s.Stretch), s.MarginBottom(-3), s.Height(6), s.ZIndex(3), s.Cursor(s.CursorResizeNS))
	})).IgnoreInput(func() bool { return ts.lift.Get() != nil })
	if column {
		edge.Style(s.When(func() bool { t.revision().Get(); return cell.row == 0 && ts.sticky.Get() }, s.Position(s.Sticky), s.Top(tablePadTop+tableBar), s.ZIndex(6)))
	}
	edge.Label(func() string {
		t.revision().Get()
		if column {
			return locale.ResizeTableColumn(boundary().after)
		}
		return locale.ResizeTableRow(boundary().after)
	}).AccessHidden(true)
	// Undo replaces cells without a pointer-leave event. Retire only
	// the old handle, even when its replacement is on the same boundary.
	leave := func() {
		if ts.edgeOwner == edge {
			ts.edgeOwner = mygo.Element{}
			ts.hoverEdge.Set(tableBoundary{})
		}
	}
	edge.OnHover(func(in bool) {
		if in {
			ts.edgeOwner = edge
			ts.hoverEdge.Set(boundary())
		} else {
			leave()
		}
	})
	mygo.OnCleanup(leave)
	edge.Children(func() {
		line := mygo.Box().Style(s.Position(s.Absolute), s.Background(func() s.Color { return theme.TableAccent(v.theme()) })).IgnoreInput(true)
		if column {
			line.Style(s.Top(0), s.Bottom(0), s.Right(3), s.Width(2))
		} else {
			line.Style(s.Left(0), s.Right(0), s.Bottom(2), s.Height(2))
		}
		line.Hidden(func() bool { t.revision().Get(); return !ts.guide.Is(boundary()) })
	})
	var held *tableResize
	var start float32
	coordinate := func(p mygo.Point) float32 {
		if column {
			return p.X
		}
		return p.Y
	}
	edge.OnPointer(func(e mygo.PointerEvent) {
		switch e.Kind {
		case mygo.PointerPress:
			if e.Button != 0 {
				return
			}
			ts.cancel()
			if t.editing {
				t.ClearSelection()
			}
			ts.grid.Focus(mygo.FocusOptions{PreventScroll: true})
			b := boundary()
			i := b.after - 1
			if !column && e.Clicks >= 2 {
				t.SetRowHeight(i, 0)
				return
			}
			if column {
				widths := slices.Clone(t.widths)
				for k := range widths {
					if el := ts.bars[1][k]; el.Valid() {
						widths[k] = max(50, el.Bounds().W)
					}
				}
				held = &tableResize{tableBoundary: b, initial: widths[i], widths: widths}
			} else {
				held = &tableResize{tableBoundary: b, initial: ts.bars[0][i].Bounds().H}
			}
			held.size = mygo.NewSignal(held.initial)
			start = coordinate(e.Window)
			ts.resize.Set(held)
			ts.stopGesture = func() { held = nil; ts.resize.Set(nil); ts.stopGesture = nil }
		case mygo.PointerMove, mygo.PointerRelease, mygo.PointerCancel:
			if held == nil {
				return
			}
			if e.Kind == mygo.PointerCancel {
				ts.stopGesture()
				return
			}
			i := held.after - 1
			size := held.initial + coordinate(e.Window) - start
			if column {
				size = max(50, size)
				held.widths[i] = size
			} else {
				size = max(minRowHeight, size)
			}
			held.size.Set(size)
			if e.Kind != mygo.PointerRelease {
				return
			}
			drag := held
			ts.stopGesture()
			if size == drag.initial {
				return
			}
			if column {
				t.checkpoint()
				t.widths, t.fixedWidths = drag.widths, true
				t.bump()
			} else {
				t.SetRowHeight(i, size)
			}
		}
	})
}
