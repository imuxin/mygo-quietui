package document

import (
	"fmt"
	"math"
	"slices"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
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
	resizing  *Block
	focusText bool
}

func (g Grid) columns(v blockView) {
	grid := mygo.Grid(v.c).FillWidth().MinWidth(0)
	if v.b.Folded {
		return
	}
	s := mygo.Local(grid, "columns", func() columnMotion { return columnMotion{} })
	width := grid.Bounds().W
	horizontal := width >= columnsHorizontal
	if !horizontal || g.ReadOnly {
		s.resizing = nil
	}
	grid.Draw(func(_ *mygo.Painter, r mygo.Rect) {
		if (r.W >= columnsHorizontal) != horizontal {
			v.c.Invalidate()
		}
	})
	children := v.b.Children
	ratios := columnShares(children)
	if len(s.from) == len(ratios) && len(ratios) > 0 {
		k := grid.AnimateTo("column widths", 1, mygo.Animation{Duration: 250 * time.Millisecond, Ease: mygo.Linear})
		for i, old := range s.from {
			ratios[i] = old + (ratios[i]-old)*k
		}
		if k >= 1 {
			s.from = nil
		}
	}
	if horizontal {
		tracks := make([]mygo.Track, 0, len(children)*2)
		for i, share := range ratios {
			if i > 0 {
				tracks = append(tracks, mygo.Fixed(columnGap))
			}
			tracks = append(tracks, mygo.Fr(share))
		}
		grid.ColumnTracks(tracks...)
	} else {
		grid.Columns(1).Gap(13)
	}
	add := -1
	active := !g.ReadOnly && (grid.Hovered() || grid.FocusWithin())
	grid.Children(func() {
		for i, child := range children {
			if child == nil {
				continue
			}
			col := mygo.Column(v.c).Key(child).MinWidth(0).PaddingX(2)
			if horizontal {
				col.ColumnStart(2*i + 1).RowStart(1)
			}
			col.Children(func() {
				r := v.renderer
				r.compact = true
				if child == s.inserted {
					r.editFocus = &s.focusText
				}
				r.blocks(Blocks{child})
				if active {
					mygo.Box(v.c).Key("column wash").Absolute().Left(-4).Right(-4).Top(-4).Bottom(-4).ZIndex(-1).
						Radius(5).Background(v.ink.Alpha(.035)).IgnoreInput(true).AccessHidden(true)
				}
				if horizontal && !g.ReadOnly && s.resizing != nil {
					mygo.Text(v.c, fmt.Sprintf("%.0f%%", 100*ratios[i])).Key("column width").Absolute().Top(-2).Right(-2).
						PaddingX(5).Radius(6).FontSize(11).FixedLineHeight(18).SingleLine().
						Background(theme.Color(v.t.Colors.Primary).Alpha(.85)).TextColor(theme.Color(v.t.Colors.PrimaryForeground)).IgnoreInput(true)
				}
				if !s.focusText {
					s.inserted = nil
				}
			})
			if !horizontal || g.ReadOnly {
				continue
			}
			last := i+1 == len(children)
			gap := func() {
				strip := mygo.Box(v.c).Key(struct{ gap *Block }{child}).MinHeight(26)
				if last {
					strip.Absolute().Right(-columnGap).Top(0).Bottom(0).Width(columnGap)
				} else {
					strip.ColumnStart(2*i + 2).RowStart(1)
				}
				if s.gap(v, strip, i, width) {
					add = i + 1
				}
			}
			if last {
				col.Children(gap)
			} else {
				gap()
			}
		}
	})
	if add >= 0 {
		s.from = slices.Insert(ratios, add, 0)
		s.inserted = insertColumn(v.b, add)
		s.focusText = true
		grid.Jump("column widths", 0)
		v.c.Invalidate()
	}
}

func columnShares(children Blocks) []float32 {
	shares := make([]float32, len(children))
	var sum float32
	for i, child := range children {
		shares[i] = columnRatio(child)
		sum += shares[i]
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

func (s *columnMotion) gap(v blockView, strip mygo.Element, i int, width float32) bool {
	children := v.b.Children
	last := i+1 == len(children)
	var add bool
	strip.Children(func() {
		hot := false
		if len(children) < maxColumns && s.resizing == nil {
			pin := mygo.ButtonBase(v.c).Key("column insert").Absolute().Top(-15).Left(2).Size(16, 16).ZIndex(1).
				Cursor(mygo.CursorPointer).Label(fmt.Sprintf("在第 %d 栏后新增分栏", i+1))
			hot = pin.Hovered() || pin.FocusVisible()
			k := float32(0)
			if hot {
				k = pin.AnimateTo("add pin", 1, mygo.Animation{Duration: 150 * time.Millisecond, Ease: mygo.Linear})
			} else {
				pin.Jump("add pin", 0)
			}
			if hot || strip.Hovered() {
				pin.Children(func() {
					glyph := mygo.Box(v.c).Absolute().Size(22, 24).Left(-3).Top(-4).IgnoreInput(true).AccessHidden(true)
					if hot {
						glyph.Top(-8).Opacity(k)
					}
					glyph.Draw(func(p *mygo.Painter, r mygo.Rect) {
						drawInsertPin(p, r, true, k, theme.Color(v.t.Colors.Link), theme.Color(v.t.Colors.MutedForeground))
					})
				})
			}
			ui.Tooltip(v.c, pin, "新增分栏", ui.TooltipProps{Side: ui.TooltipAbove})
			add = pin.Clicked()
		}
		if last {
			return
		}
		edge := mygo.Box(v.c).Key("column resize").Absolute().Left(4).Right(4).Top(0).Bottom(0).Cursor(mygo.CursorResizeColumn).
			Label(fmt.Sprintf("调整第 %d 栏宽度", i+1))
		if edge.Pressed() && s.resizing == nil {
			s.resizing = children[i]
			v.c.Invalidate()
		} else if !edge.Pressed() && s.resizing == children[i] {
			s.resizing = nil
			v.c.Invalidate()
		}
		if hot || strip.Hovered() || edge.Pressed() {
			top, bottom := float32(8), float32(8)
			if hot {
				top, bottom = -6, -14
			}
			edge.Children(func() {
				mygo.Box(v.c).Absolute().Left(5).Width(2).Top(top).Bottom(bottom).Radius(1).
					Background(theme.Color(v.t.Colors.Link)).IgnoreInput(true).AccessHidden(true)
			})
		}
		remainder := mygo.Local(edge, "unsnapped delta", func() float32 { return 0 })
		if !edge.Pressed() {
			*remainder = 0
		}
		if dx, _, dragged := edge.Dragged(); dragged && dx != 0 && width > 0 {
			s.from = nil
			shares := columnShares(children)
			pair := shares[i] + shares[i+1]
			if pair < 2*minColumnRatio {
				return
			}
			raw := max(float32(minColumnRatio), min(pair-minColumnRatio, shares[i]+dx/width+*remainder))
			left := raw
			tenth := float32(math.Round(float64(raw)*10) / 10)
			if math.Abs(float64(raw-pair/2)) < .01 {
				left = pair / 2
			} else if math.Abs(float64(raw-tenth)) < .01 {
				left = max(float32(minColumnRatio), min(pair-minColumnRatio, tenth))
			}
			*remainder = raw - left
			total := (columnRatio(children[i]) + columnRatio(children[i+1])) / pair
			setColumnRatio(children[i], left*total)
			setColumnRatio(children[i+1], (pair-left)*total)
		}
	})
	return add
}
