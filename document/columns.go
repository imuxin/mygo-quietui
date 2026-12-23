package document

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// editor/grid.rs and core::add_column measure the content column, excluding
// its gutter. A newly inserted column starts at zero and takes its share in 250ms.
const (
	columnsHorizontal = 578
	columnGap         = 20
	maxColumns        = 10
	minColumnRatio    = 1.0 / 24
)

type columnMotion struct {
	from      []float32
	inserted  *Block
	resizing  *mygo.Signal[*Block]
	focusText *editFocus
	anim      *mygo.Animated
	rev       *mygo.Signal[uint64]
}

type columnPlacer struct {
	host     mygo.Element
	grid     mygo.Element
	width    *mygo.Signal[float32]
	readOnly *mygo.Signal[bool]
	checkRO  func() bool
	height   float32
}

func (p *columnPlacer) ContentSize() (w, h float32) {
	return 0, p.height
}

func (p *columnPlacer) Place(w, _ float32) {
	changed := false
	if p.width.Peek() != w {
		p.width.Set(w)
		changed = true
	}
	if ro := p.checkRO(); p.readOnly.Peek() != ro {
		p.readOnly.Set(ro)
		changed = true
	}
	if changed {
		p.host.Relayout()
		return
	}
	if !p.grid.Valid() {
		p.height = 0
		return
	}
	_, gh := p.grid.MeasureWithin(w, 1e30)
	p.height = gh
	p.grid.Place(0, 0, w, gh)
}

func (g Grid) columns(v blockView) {
	b := v.b
	bRev := b.revision()
	treeRev := v.treeRev
	gridHovered := mygo.NewSignal(false)

	s := &columnMotion{
		resizing:  mygo.NewSignal[*Block](nil),
		focusText: newEditFocus(false),
		anim:      mygo.NewAnimated(1, mygo.Animation{Duration: 250 * time.Millisecond, Ease: mygo.Linear}),
		rev:       mygo.NewSignal[uint64](0),
	}

	isFolded := func() bool {
		bRev.Get()
		return b.Folded
	}
	var locked ui.ReadOnly
	if g.Editor != nil {
		locked = g.Editor.ReadOnly
	}
	checkReadOnly := func() bool {
		switch cur := b.Content.(type) {
		case Grid:
			return cur.ReadOnly
		case *Grid:
			if cur != nil {
				return cur.ReadOnly
			}
		}
		return g.ReadOnly
	}
	readOnlySig := mygo.NewSignal(checkReadOnly())
	isReadOnly := func() bool {
		bRev.Get()
		readOnlySig.Get()
		return checkReadOnly()
	}

	gridWidth := mygo.NewSignal[float32](0)
	horizontal := func() bool {
		return gridWidth.Get() >= columnsHorizontal
	}
	placer := &columnPlacer{
		width:    gridWidth,
		readOnly: readOnlySig,
		checkRO:  checkReadOnly,
	}
	host := mygo.Box().Style(style.Width(style.Fill), style.MinWidth(0)).Placer(placer)
	placer.host = host

	var grid mygo.Element
	host.Children(func() {
		grid = mygo.Box()
		placer.grid = grid

		ratios := mygo.NewMemoFunc(func() []float32 {
			bRev.Get()
			if treeRev != nil {
				treeRev.Get()
			}
			s.rev.Get()
			children := b.Children
			for _, child := range children {
				if child != nil {
					child.revision().Get()
				}
			}
			shares := columnShares(children)
			if len(s.from) == len(shares) && len(shares) > 0 {
				k := s.anim.Get()
				for i, old := range s.from {
					shares[i] = old + (shares[i]-old)*k
				}
				if k >= 1 {
					s.from = nil
				}
			}
			return shares
		}, slices.Equal)

		grid.Style(
			style.Width(style.Fill), style.MinWidth(0),
			style.Dynamic(func() style.Attr {
				if isFolded() {
					return style.Attr{}
				}
				if horizontal() {
					rs := ratios.Get()
					tracks := make([]style.Track, 0, len(rs)*2)
					for i, share := range rs {
						if i > 0 {
							tracks = append(tracks, style.Fixed(columnGap))
						}
						tracks = append(tracks, style.Fr(share))
					}
					return style.Columns(style.Tracks(tracks...))
				}
				return style.Of(style.Columns(style.Repeat(1, style.Fr(1))), style.Gap(13))
			}),
		).OnHover(gridHovered.Set)

		mygo.Watch(func() bool {
			return !horizontal() || isReadOnly() || locked.Active()
		}, func(disable, _ bool) {
			if disable && s.resizing.Peek() != nil {
				s.resizing.Set(nil)
			}
		})

		active := func() bool {
			return (gridHovered.Get() || grid.FocusWithin()) && !isReadOnly() && !locked.Active()
		}

		doInsert := func(at int) {
			oldRatios := ratios.Peek()
			s.from = slices.Insert(slices.Clone(oldRatios), at, float32(0))
			s.inserted = insertColumn(b, at)
			s.focusText.request()
			s.anim.Jump(0)
			s.anim.Set(1)
			s.rev.Set(s.rev.Peek() + 1)
			b.bump()
			v.bumpTree()
			if g.Editor != nil && g.Editor.Commit != nil {
				g.Editor.Commit(b.Children)
			}
		}

		grid.Children(func() {
			mygo.Show(func() bool { return !isFolded() }, func() {
				mygo.For(func() []*Block {
					bRev.Get()
					if treeRev != nil {
						treeRev.Get()
					}
					var out []*Block
					for _, ch := range b.Children {
						if ch != nil {
							out = append(out, ch)
						}
					}
					return out
				}, func(ch *Block) *Block { return ch }, func(child *Block) {
					indexOf := func() int {
						bRev.Get()
						if treeRev != nil {
							treeRev.Get()
						}
						return slices.Index(b.Children, child)
					}
					isLast := func() bool {
						bRev.Get()
						if treeRev != nil {
							treeRev.Get()
						}
						idx := slices.Index(b.Children, child)
						return idx >= 0 && idx+1 == len(b.Children)
					}

					col := mygo.Column().Key(child).Style(
						style.MinWidth(0), style.Padding(0, 2, 0, 2),
						style.Dynamic(func() style.Attr {
							if !horizontal() {
								return style.Attr{}
							}
							idx := indexOf()
							if idx < 0 {
								return style.Attr{}
							}
							return style.Of(style.ColumnStart(int16(2*idx+1)), style.RowStart(1))
						}),
					)
					col.Children(func() {
						r := v.renderer
						r.compact = true
						if child == s.inserted {
							r.editFocus = s.focusText
						}
						if g.Editor != nil && g.Editor.DrawColumn != nil {
							g.Editor.DrawColumn(child, func() bool { return horizontal() && indexOf() > 0 })
						} else if g.Editor != nil && g.Editor.Draw != nil {
							g.Editor.Draw(child)
						} else {
							one := Blocks{child}
							r.blocks(&one)
						}
						mygo.Show(active, func() {
							mygo.Box().Key("column wash").Style(
								style.Position(style.Absolute), style.Left(-4), style.Right(-4), style.Top(-4), style.Bottom(-4),
								style.ZIndex(-1), style.Radius(5),
								style.Background(func() style.Color { return v.inkColor().Alpha(.035) }),
							).IgnoreInput(true).AccessHidden(true)
						})
						mygo.Show(func() bool {
							return horizontal() && !isReadOnly() && s.resizing.Get() != nil
						}, func() {
							mygo.Text(func() string {
								rs := ratios.Get()
								idx := indexOf()
								if idx < 0 || idx >= len(rs) {
									return ""
								}
								return fmt.Sprintf("%.0f%%", 100*rs[idx])
							}).Key("column width").Style(
								style.Position(style.Absolute), style.Top(-2), style.Right(-2),
								style.Padding(0, 5, 0, 5), style.Radius(6),
								style.FontSize(11), style.FixedLineHeight(18), style.SingleLine(true),
								style.Background(func() style.Color { return theme.Color(v.theme().Colors.Primary).Alpha(.85) }),
								style.TextColor(func() style.Color { return theme.Color(v.theme().Colors.PrimaryForeground) }),
							).IgnoreInput(true)
						})
						mygo.Show(func() bool {
							return horizontal() && !isReadOnly() && isLast()
						}, func() {
							strip := mygo.Box().Key(struct{ gap *Block }{child}).Style(
								style.Position(style.Absolute), style.Right(-columnGap), style.Top(0), style.Bottom(0),
								style.Width(columnGap), style.MinHeight(26),
							)
							locked.Hide(strip)
							s.gap(v, strip, child, indexOf, true, gridWidth.Peek, doInsert)
						})
					})

					mygo.Show(func() bool {
						return horizontal() && !isReadOnly() && !isLast()
					}, func() {
						strip := mygo.Box().Key(struct{ gap *Block }{child}).Style(
							style.MinHeight(26),
							style.Dynamic(func() style.Attr {
								idx := indexOf()
								if idx < 0 {
									return style.Attr{}
								}
								return style.Of(style.ColumnStart(int16(2*idx+2)), style.RowStart(1))
							}),
						)
						locked.Hide(strip)
						s.gap(v, strip, child, indexOf, false, gridWidth.Peek, doInsert)
					})
				})
			})
		})
	})
}

func columnShares(children Blocks) []float32 {
	shares := make([]float32, len(children))
	var sum float32
	for i, child := range children {
		shares[i] = columnRatio(child)
		sum += shares[i]
	}
	if sum == 0 {
		return shares
	}
	for i := range shares {
		shares[i] /= sum
	}
	return shares
}

func insertColumn(grid *Block, at int) *Block {
	shares := columnShares(grid.Children)
	newShare := 1 / float32(len(shares)+1)
	var donors float32
	for _, share := range shares {
		if share*(1-newShare) > minColumnRatio {
			donors += share
		}
	}
	for i, col := range grid.Children {
		if col == nil {
			continue
		}
		r := shares[i]
		if r*(1-newShare) > minColumnRatio && donors > newShare {
			r *= 1 - newShare/donors
		}
		setColumnRatio(col, r)
		if len(col.Children) == 0 {
			col.Children = Blocks{P("")}
		}
	}
	col := New(Column{Ratio: newShare}, P(""))
	grid.Children = slices.Insert(grid.Children, at, col)
	return col
}

func (s *columnMotion) gap(v blockView, strip mygo.Element, child *Block, indexOf func() int, last bool, widthFn func() float32, onInsert func(int)) {
	b := v.b
	bRev := b.revision()
	treeRev := v.treeRev
	stripHovered := mygo.NewSignal(false)
	strip.OnHover(stripHovered.Set)
	pinHot := mygo.NewSignal(false)

	strip.Children(func() {
		mygo.Show(func() bool {
			bRev.Get()
			if treeRev != nil {
				treeRev.Get()
			}
			return len(b.Children) < maxColumns && s.resizing.Get() == nil
		}, func() {
			pinHovered := mygo.NewSignal(false)
			var pin mygo.Element
			hot := func() bool {
				return pinHovered.Get() || (pin.Valid() && pin.FocusVisible())
			}
			k := mygo.NewAnimated(0, mygo.Animation{Duration: 150 * time.Millisecond, Ease: mygo.Linear})
			mygo.Watch(hot, func(isHot, _ bool) {
				pinHot.Set(isHot)
				if isHot {
					k.Set(1)
				} else {
					k.Jump(0)
				}
			})
			mygo.OnCleanup(func() { pinHot.Set(false) })

			pin = mygo.ButtonBase().Key("column insert").Style(
				style.Position(style.Absolute), style.Top(-15), style.Left(2),
				style.Width(16), style.Height(16), style.ZIndex(1), style.Cursor(style.CursorPointer),
			).Label(func() string {
				return locale.AddLayoutAfter(indexOf() + 1)
			}).OnHover(pinHovered.Set).OnClick(func() {
				if idx := indexOf(); idx >= 0 {
					onInsert(idx + 1)
				}
			})

			pin.Children(func() {
				mygo.Show(func() bool { return hot() || stripHovered.Get() }, func() {
					glyph := mygo.Box().Style(
						style.Position(style.Absolute), style.Left(-3), style.Width(22), style.Height(24),
						style.Top(func() float32 {
							if hot() {
								return -8
							}
							return -4
						}),
						mygo.LiveOpacity(func() float32 {
							if hot() {
								return k.Get()
							}
							return 1
						}),
					).IgnoreInput(true).AccessHidden(true)

					var drawK float32
					var drawFill, drawDot style.Color
					mygo.Effect(func() {
						drawK = k.Get()
						drawFill = theme.Color(v.theme().Colors.Link)
						drawDot = theme.Color(v.theme().Colors.MutedForeground)
						glyph.Repaint()
					})
					glyph.Draw(func(p *mygo.Painter, r mygo.Rect) {
						drawInsertPin(p, r, true, drawK, drawFill, drawDot)
					})
				})
			})
			ui.Tooltip(pin, locale.AddColumn(), ui.TooltipProps{Side: ui.TooltipAbove})
		})

		if last {
			return
		}

		edgePressed := mygo.NewSignal(false)
		var prevWinX, remainder float32
		var initial []float32
		commit := func() {
			if g, ok := b.Content.(Grid); ok && g.Editor != nil && g.Editor.Commit != nil {
				g.Editor.Commit(b.Children)
			}
		}
		edge := mygo.Box().Key("column resize").Style(
			style.Position(style.Absolute), style.Left(4), style.Right(4), style.Top(0), style.Bottom(0),
			style.Cursor(style.CursorResizeColumn),
		).Label(func() string {
			return locale.ResizeLayoutColumn(indexOf() + 1)
		})

		cancel := func() {
			if !edgePressed.Peek() {
				return
			}
			if len(initial) == len(b.Children) {
				for i, col := range b.Children {
					setColumnRatio(col, initial[i])
				}
				b.bump()
			}
			edgePressed.Set(false)
			remainder = 0
			s.resizing.Set(nil)
		}
		mygo.Watch(mygo.Current().WindowActive().Get, func(on, _ bool) {
			if !on {
				cancel()
			}
		})
		edge.Focusable().TabStop(false).FocusRing(false).OnShortcut(0, mygo.KeyEscape, cancel)
		edge.OnPointer(func(e mygo.PointerEvent) {
			switch e.Kind {
			case mygo.PointerPress:
				if e.Button != 0 {
					return
				}
				edge.Focus(mygo.FocusOptions{PreventScroll: true})
				initial = columnShares(b.Children)
				if e.Clicks >= 2 {
					for _, col := range b.Children {
						setColumnRatio(col, 1/float32(len(b.Children)))
					}
					b.bump()
					commit()
					return
				}
				edgePressed.Set(true)
				prevWinX = e.Window.X
				remainder = 0
				if s.resizing.Peek() == nil {
					s.resizing.Set(child)
				}
			case mygo.PointerMove:
				if !edgePressed.Peek() {
					return
				}
				dx := e.Window.X - prevWinX
				prevWinX = e.Window.X
				width := widthFn()
				if dx == 0 || width <= 0 {
					return
				}
				i := slices.Index(b.Children, child)
				if i < 0 || i+1 >= len(b.Children) {
					return
				}
				s.from = nil
				children := b.Children
				shares := columnShares(children)
				pair := shares[i] + shares[i+1]
				if pair < 2*minColumnRatio {
					return
				}
				raw := max(float32(minColumnRatio), min(pair-minColumnRatio, shares[i]+dx/width+remainder))
				left := raw
				tenth := float32(math.Round(float64(raw)*10) / 10)
				if math.Abs(float64(raw-pair/2)) < .01 {
					left = pair / 2
				} else if math.Abs(float64(raw-tenth)) < .01 {
					left = max(float32(minColumnRatio), min(pair-minColumnRatio, tenth))
				}
				remainder = raw - left
				total := (columnRatio(children[i]) + columnRatio(children[i+1])) / pair
				setColumnRatio(children[i], left*total)
				setColumnRatio(children[i+1], (pair-left)*total)
				s.rev.Set(s.rev.Peek() + 1)
				b.bump()
			case mygo.PointerRelease, mygo.PointerCancel:
				if !edgePressed.Peek() {
					return
				}
				if e.Kind == mygo.PointerCancel {
					cancel()
					return
				}
				if !slices.Equal(initial, columnShares(b.Children)) {
					commit()
				}
				edgePressed.Set(false)
				remainder = 0
				if s.resizing.Peek() == child {
					s.resizing.Set(nil)
				}
			}
		})

		edge.Children(func() {
			mygo.Show(func() bool {
				return pinHot.Get() || stripHovered.Get() || edgePressed.Get()
			}, func() {
				mygo.Box().Style(
					style.Position(style.Absolute), style.Left(5), style.Width(2), style.Radius(1),
					style.Top(func() float32 {
						if pinHot.Get() {
							return -6
						}
						return 8
					}),
					style.Bottom(func() float32 {
						if pinHot.Get() {
							return -14
						}
						return 8
					}),
					style.Background(func() style.Color { return theme.Color(v.theme().Colors.Link) }),
				).IgnoreInput(true).AccessHidden(true)
			})
		})
	})
}
