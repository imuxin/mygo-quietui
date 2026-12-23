package database

import (
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/motion"
	"github.com/imuxin/mygo-quietui/theme"
)

// Header selection precedes movement. Keep the table's real resize edges
// and layout model; only the narrow interval between lift and settle needs
// a second rendering of the visible fields.
type columnMotion struct {
	g      *gridView
	heads  map[string]mygo.Element
	active *mygo.Signal[*columnLift]
	held   *columnLift
}
type columnLift struct {
	from           int
	start          float32
	moving, rename bool
	tracks         []fieldTrack
	edges          []float32
	cells          []fieldRow
	body           mygo.Rect
	edge           *mygo.Signal[int]
	position       *mygo.Signal[float32]
	released       *mygo.Signal[bool]
}
type fieldTrack struct {
	field  *Field
	rect   mygo.Rect
	frozen bool
}
type fieldRow struct {
	id   string
	y, h float32
}

func newColumnMotion(g *gridView) *columnMotion {
	m := &columnMotion{g: g, heads: map[string]mygo.Element{}, active: mygo.NewSignal[*columnLift](nil)}
	mygo.DynamicOn(m.active.Get, func(l *columnLift) {
		if l != nil {
			m.preview(l)
		}
	})
	mygo.Watch(mygo.Current().WindowActive().Get, func(on, _ bool) {
		if !on {
			m.finish(true)
		}
	})
	return m
}
func fieldGlyph(k Kind) icon.Name {
	switch k {
	case Phone:
		return "ft-phone"
	case Location:
		return "ft-location"
	case Email:
		return "ft-mail"
	case Barcode:
		return "ft-barcode"
	case Progress:
		return "ft-progress"
	case Currency:
		return "ft-currency"
	case AutoNumber:
		return "ft-id"
	case CreatedTime, ModifiedTime:
		return "ft-clock"
	case Number:
		return "ft-number"
	case Date:
		return "ft-date"
	case Checkbox:
		return "ft-check"
	case SingleSelect:
		return "ft-select"
	case MultiSelect:
		return "ft-multi"
	case Formula:
		return "formula"
	case Attachment:
		return "ft-attach"
	case Rating:
		return "star"
	case Note:
		return "doc"
	case Lookup:
		return "search"
	case Link:
		return "link"
	case URL:
		return "ft-link"
	case Person:
		return "ft-person"
	default:
		return "ft-text"
	}
}
func (m *columnMotion) begin(rows *recordMotion, f *Field, x float32, selected bool) {
	g := m.g
	l := &columnLift{from: -1, start: x, rename: selected, released: mygo.NewSignal(false)}
	base := rows.table.Bounds()
	for i, field := range g.visibleFields() {
		head := m.heads[field.key()]
		if !head.Valid() {
			continue
		}
		r := head.Bounds()
		if field == f {
			l.from = len(l.tracks)
		}
		if len(l.tracks) == 0 {
			l.edges = append(l.edges, r.X)
		}
		l.edges = append(l.edges, r.X+r.W)
		l.tracks = append(l.tracks, fieldTrack{field, r, i < g.view().Frozen})
	}
	if l.from < 0 {
		return
	}
	for key, cells := range rows.cells {
		r := cells[0].Bounds()
		if r.H > 0 && r.Y+r.H > base.Y && r.Y < base.Y+base.H {
			l.cells = append(l.cells, fieldRow{g.rowsSig.Peek().byKey[key].record.ID, r.Y - base.Y, r.H})
		}
	}
	l.body = base
	l.position = mygo.NewSignal(l.tracks[l.from].rect.X)
	l.edge = mygo.NewSignal(l.from)
	m.held = l
}
func (m *columnMotion) move(x float32) {
	l := m.held
	if l == nil {
		return
	}
	dx := x - l.start
	if !l.moving && dx <= motion.ReorderThreshold && dx >= -motion.ReorderThreshold {
		return
	}
	if !l.rename {
		for _, c := range l.tracks {
			if x >= c.rect.X && x < c.rect.X+c.rect.W {
				m.g.pickFields(l.tracks[l.from].field.key(), c.field.key())
				break
			}
		}
		return
	}
	if l.tracks[l.from].field == &m.g.t.Fields[0] {
		l.rename = false
		return
	}
	if !l.moving {
		l.moving = true
		m.active.Set(l)
	}
	// A database always keeps its primary field first.
	l.edge.Set(max(1, motion.ColumnSlot(x, l.edges, l.from, l.from)))
	l.position.Set(l.tracks[l.from].rect.X + dx)
}
func (m *columnMotion) finish(cancel bool) {
	l := m.held
	m.held = nil
	if l == nil {
		return
	}
	g := m.g
	field := l.tracks[l.from].field
	if !l.moving {
		if !cancel && l.rename && g.s.picked.PeekLen() == 1 {
			g.beginRename(field.key())
		}
		return
	}
	if cancel {
		l.edge.Set(l.from)
	}
	l.released.Set(true)
	stop := func() {
		if m.active.Peek() == l {
			m.active.Set(nil)
		}
	}
	if mygo.Current().Preferences().ReduceMotion {
		stop()
	} else {
		g.c.After(400*time.Millisecond, stop)
	}
	to := l.edge.Peek()
	if to == l.from {
		return
	}
	// Reorder all field IDs, retaining the positions of hidden fields.
	before := ""
	if to > l.from {
		to++
	}
	if to < len(l.tracks) {
		before = l.tracks[to].field.key()
	}
	g.moveField(field.key(), before)
}

func (l *columnLift) target(i int) float32 {
	n := l.edge.Get()
	r := l.tracks[i].rect
	w := l.tracks[l.from].rect.W
	switch {
	case i == l.from:
		dst := l.tracks[n].rect
		if n > i {
			return dst.X + dst.W - w
		}
		return dst.X
	case i > l.from && i <= n:
		return r.X - w
	case i < l.from && i >= n:
		return r.X + w
	}
	return r.X
}
func (m *columnMotion) preview(l *columnLift) {
	g := m.g
	bg := func() s.Color { return theme.Color(g.theme().Colors.Background) }
	border := func() s.Color { return theme.Color(g.theme().Colors.Border) }
	x0 := max(l.body.X+56, l.tracks[0].rect.X)
	layer := mygo.Box().Style(s.Position(s.Absolute), s.Left(x0-l.body.X), s.Top(0), s.Right(0), s.Height(l.body.H), s.ZIndex(7), s.Background(bg), s.Overflow(s.Clip)).IgnoreInput(true).AccessHidden(true)
	layer.Children(func() {
		gap := mygo.Spring(func() float32 { return l.target(l.from) - x0 }, motion.ReorderSpring())
		mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(l.tracks[l.from].rect.W), s.Height(s.Fill), s.Background(func() s.Color { return theme.Color(g.theme().Colors.Muted) }), mygo.LivePose(mygo.AnimatedPose{X: gap}))
		for i, t := range l.tracks {
			x := motion.NewTrack(t.rect.X - x0)
			mygo.Watch(func() float32 {
				if i == l.from && !l.released.Get() {
					return l.position.Get() - x0
				}
				return l.target(i) - x0
			}, func(next, _ float32) {
				if i == l.from && !l.released.Peek() {
					x.Jump(next)
				} else {
					x.Set(next)
				}
			})
			el := mygo.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Width(t.rect.W), s.Height(s.Fill), s.Background(bg), mygo.LivePose(mygo.AnimatedPose{X: x}))
			if t.frozen {
				el.Style(s.ZIndex(1))
			}
			if i == l.from {
				el.Style(s.ZIndex(2), s.Opacity(.92), s.BorderWidth(0, 0, 0, 1), s.BorderColor(border))
			}
			el.Children(func() {
				cell := func(y, h float32) mygo.Element {
					return mygo.Row().Style(s.Position(s.Absolute), s.Left(0), s.Top(y), s.Width(s.Fill), s.Height(h), s.Align(s.Center), s.PaddingX(func() float32 { return g.theme().Geo.CellPadding }), s.BorderColor(border), s.BorderWidth(0, 1, 1, 0), s.Gap(4), s.Overflow(s.Clip))
				}
				for _, r := range l.cells {
					cell(r.y, r.h).Children(func() { g.cellContent(r.id, t.field, false) })
				}
				cell(0, t.rect.H).Style(s.ZIndex(1), s.Background(func() s.Color { return theme.Color(g.theme().Colors.Muted) })).Children(func() {
					icon.Glyph(fieldGlyph(t.field.Kind), 14, s.Palette.TextMuted)
					mygo.Text(t.field.label()).Style(s.SingleLine(true), s.FontSize(13), s.FontWeight(600))
				})
			})
		}
	})
}
