package database

import (
	"math"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

const (
	sheetTools    = 40
	numberWidth   = 56
	addFieldWidth = 145
	addHeight     = 36
	thumbTrack    = 10
	scrollRoom    = 12
	minSheetWidth = 320
	maxRowsHeight = 1120
)

func (g *gridView) rowHeight() float32 {
	g.t.viewVersion()
	if h := g.viewTracked().RowHeight; h > 0 {
		return h
	}
	return g.theme().Geo.TableRow
}

func defaultFieldWidth(i int) float32 {
	if i == 0 {
		return 240
	}
	return 180
}

// The declared widths are in visible field order. The number column is
// always pinned, even when the first data column scrolls.
type sheetColumns struct{ frozen, fields, total float32 }

func (g *gridView) measureColumns() sheetColumns {
	g.t.viewVersion()
	g.t.structVersion()
	v := g.viewTracked()
	c := sheetColumns{frozen: numberWidth, fields: numberWidth}
	for i, f := range v.ordered(g.t, true) {
		w := v.Widths[f.key()]
		if w <= 0 {
			w = defaultFieldWidth(i)
		}
		c.fields += max(60, w)
		if i < v.Frozen {
			c.frozen = c.fields
		}
	}
	c.total = c.fields + addFieldWidth
	return c
}

// Leave at least one editable line visible, including when a horizontal
// bar is needed. The append line has its own fixed height.
func (g *gridView) minimumHeight() float32 {
	return sheetTools + g.theme().Geo.TableHeader + addHeight + g.theme().Geo.TableRow + scrollRoom + 2
}

func (g *gridView) naturalHeight(width float32) float32 {
	rows := g.contentHeight() + addHeight
	h := sheetTools + g.theme().Geo.TableHeader + min(rows, maxRowsHeight) + 2
	if rows > maxRowsHeight {
		width -= scrollRoom
	}
	if g.columns.Get().total > width {
		h += scrollRoom
	}
	return h
}

// The outer column stays in the document flow. Only the inner frame can
// extend symmetrically into space explicitly made available by the host.
func (g *gridView) inlineFrame(root mygo.Element, build func()) {
	bounds := root.Size()
	size := mygo.NewSignal(mygo.Size{Width: g.props.Width, Height: g.props.Height})
	limit := func() float32 {
		w := bounds.Get().Width
		if g.props.WidthLimit != nil {
			w = max(w, g.props.WidthLimit())
		}
		return w
	}
	clamp := func(w float32) float32 {
		base := bounds.Get().Width
		return max(min(minSheetWidth, base), min(w, limit()))
	}
	width := func() float32 {
		if w := size.Get().Width; w > 0 {
			return clamp(w)
		}
		return bounds.Get().Width
	}
	root.Style(s.Align(s.Center), s.NoShrink(true), s.Height(func() float32 {
		if h := size.Get().Height; h > 0 {
			return max(g.minimumHeight(), h)
		}
		return g.naturalHeight(width())
	}))
	frame := mygo.Column().Style(s.Width(func() s.Length {
		if width() == 0 {
			return s.Fill
		}
		return s.Px(width())
	}), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.NoShrink(true))
	frame.Children(build)
	if g.props.LockSize {
		return
	}
	active := mygo.NewSignal(0)
	var saved, shown mygo.Size
	var origin mygo.Point
	cancel := func() {
		if active.Peek() != 0 {
			size.Set(saved)
			active.Set(0)
		}
	}
	mygo.Watch(g.c.WindowActive().Get, func(on, _ bool) {
		if !on {
			cancel()
		}
	})
	publish := func(next mygo.Size) {
		size.Set(next)
		if next != saved && g.props.OnResize != nil {
			g.props.OnResize(next.Width, next.Height)
		}
	}
	frame.Children(func() {
		for _, side := range []int{-1, 1, 2} {
			vertical := side == 2
			label := locale.ResizeDatabaseFromLeft()
			if side == 1 {
				label = locale.ResizeDatabaseFromRight()
			} else if vertical {
				label = locale.ResizeDatabaseHeight()
			}
			handle := mygo.Box().Group().Focusable().TabStop(false).FocusRing(false).Label(label).Style(s.Position(s.Absolute), s.Align(s.Center), s.Justify(s.Center), s.ZIndex(10))
			g.props.ReadOnly.Hide(handle)
			if vertical {
				handle.Style(s.Left(8), s.Right(8), s.Bottom(-14), s.Height(12), s.Cursor(s.CursorResizeNS))
			} else {
				handle.Style(s.Top(0), s.Bottom(0), s.Width(12), s.Cursor(s.CursorResizeEW))
				if side < 0 {
					handle.Style(s.Left(-14))
				} else {
					handle.Style(s.Right(-14))
				}
			}
			handle.Children(func() {
				line := mygo.Box().Style(s.Radius(2), s.Background(func() s.Color { return theme.TableAccent(g.theme()) }), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.When(func() bool {
					axis := active.Get()
					return axis != 0 && (axis == 2) == vertical
				}, s.Opacity(1))).IgnoreInput(true)
				if vertical {
					line.Style(s.Height(3), s.Width(s.Fill))
				} else {
					line.Style(s.Width(3), s.Height(s.Fill))
				}
			})
			handle.OnShortcut(0, mygo.KeyEscape, cancel)
			handle.OnPointer(func(e mygo.PointerEvent) {
				switch e.Kind {
				case mygo.PointerPress:
					if e.Button != 0 {
						return
					}
					saved = size.Peek()
					if e.Clicks >= 2 {
						next := saved
						if vertical {
							next.Height = 0
						} else {
							next.Width = 0
						}
						publish(next)
						return
					}
					handle.Focus(mygo.FocusOptions{PreventScroll: true})
					r := frame.Bounds()
					shown = mygo.Size{Width: r.W, Height: r.H}
					origin = e.Window
					active.Set(side)
				case mygo.PointerMove:
					if active.Peek() != side {
						return
					}
					next := saved
					if vertical {
						next.Height = max(mygo.Untrack(g.minimumHeight), shown.Height+e.Window.Y-origin.Y)
					} else {
						next.Width = clamp(shown.Width + float32(side)*2*(e.Window.X-origin.X))
					}
					size.Set(next)
				case mygo.PointerRelease:
					if active.Peek() != side {
						return
					}
					active.Set(0)
					next := size.Peek()
					if next == saved {
						return
					}
					if vertical {
						next.Height = float32(math.Round(float64(next.Height)))
						if math.Abs(float64(next.Height-shown.Height)) < 1 {
							next.Height = saved.Height
						}
					} else {
						next.Width = float32(math.Round(float64(next.Width)))
						if math.Abs(float64(next.Width-shown.Width)) < 1 {
							next.Width = saved.Width
						} else if math.Abs(float64(next.Width-bounds.Get().Width)) <= 4 {
							next.Width = 0
						}
					}
					publish(next)
				case mygo.PointerCancel:
					cancel()
				}
			})
		}
	})
}
