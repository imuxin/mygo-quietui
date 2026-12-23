package database

import (
	"slices"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

// Fixed rows use arithmetic. Only the fit-to-content view builds a prefix
// sum, shared by sizing, the append button, fill and record drag gestures.
type rowGeometry struct {
	fixed float32
	tops  []float32
}

func (r rowGeometry) top(i int) float32 {
	if len(r.tops) > 0 {
		return r.tops[min(max(i, 0), len(r.tops)-1)]
	}
	return float32(i) * r.fixed
}
func (r rowGeometry) height(i int) float32 { return r.top(i+1) - r.top(i) }

func (g *gridView) newRowGeometry() *mygo.Memo[rowGeometry] {
	return mygo.NewMemoFunc(func() rowGeometry {
		g.t.viewVersion()
		v := g.viewTracked()
		h := g.rowHeight()
		if !v.FitRows {
			return rowGeometry{fixed: h}
		}
		g.t.dataVersion()
		th := g.theme()
		// The native variable-height table has a minimum of one header line.
		base := max(th.Geo.TableRow, th.Geo.TableHeader-1)
		attrs := s.Of(s.FontSize(th.Geo.Body), s.FixedLineHeight(20), s.MaxLines(8))
		rows := g.rowsMemo.Get().rows
		tops := make([]float32, len(rows)+1)
		fields := v.ordered(g.t, true)
		for i, r := range rows {
			height := base
			if r.record.ID != "" {
				for j, f := range fields {
					switch f.Kind {
					case Text, Email, URL, Phone, Location, Barcode:
					default:
						continue
					}
					if !v.wraps(f.key()) {
						continue
					}
					text := rawText(r.record.Values[f.key()])
					if text == "" {
						continue
					}
					w := v.Widths[f.key()]
					if w <= 0 {
						w = defaultFieldWidth(j)
					}
					layout := mygo.ShapeText(text, attrs, max(8, w-th.Geo.CellPadding*2-1))
					if len(layout.Lines) > 1 {
						height = max(height, 20*float32(min(8, len(layout.Lines)))+20)
					}
				}
			}
			tops[i+1] = tops[i] + height
		}
		return rowGeometry{fixed: base, tops: tops}
	}, func(a, b rowGeometry) bool { return a.fixed == b.fixed && slices.Equal(a.tops, b.tops) })
}
func (g *gridView) contentHeight() float32 { return g.geometry.Get().top(len(g.rowsMemo.Get().rows)) }
