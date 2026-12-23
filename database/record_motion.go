package database

import (
	"slices"
	"sort"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/motion"
	"github.com/imuxin/mygo-quietui/theme"
)

// A drag is scoped to one mounted schema. The virtual table keeps capture,
// focus and selection. Its visible cells supply the exact frozen and scrolled
// column bounds for a temporary, non-interactive layer.
type recordMotion struct {
	g      *gridView
	fields []*Field
	table  *mygo.TableElement[sheetRow, string]
	cells  map[string]map[int]mygo.Element
	active *mygo.Signal[*recordLift]
	press  *recordLift
}

type recordLift struct {
	start, top         float32
	source             rowGeometry
	heldTops, restTops []float32
	body               mygo.Rect
	picked             []string
	rest               []string
	rows               []movingRecord
	to                 *mygo.Signal[int]
	y                  *mygo.Signal[float32]
	released, canceled *mygo.Signal[bool]
}

type movingRecord struct {
	id             string
	original, rank int
	held           bool
}

func newRecordMotion(g *gridView, fields []*Field) *recordMotion {
	return &recordMotion{g: g, fields: fields, cells: map[string]map[int]mygo.Element{}, active: mygo.NewSignal[*recordLift](nil)}
}
func (m *recordMotion) register(key string, col int, el mygo.Element) {
	if m.cells[key] == nil {
		m.cells[key] = map[int]mygo.Element{}
	}
	row := m.cells[key]
	row[col] = el
	mygo.OnCleanup(func() {
		if row[col] == el {
			delete(row, col)
			if len(row) == 0 {
				delete(m.cells, key)
			}
		}
	})
}
func (m *recordMotion) mount(t *mygo.TableElement[sheetRow, string]) {
	m.table = t
	t.Rows.ObserveInput(func(e mygo.InputEvent) {
		if e.Kind == mygo.InputKeyDown && e.Key == mygo.KeyEscape {
			m.finish(true)
		}
	})
	mygo.Watch(mygo.Current().WindowActive().Get, func(on, _ bool) {
		if !on {
			m.finish(true)
		}
	})
	mygo.DynamicOn(m.active.Get, func(l *recordLift) {
		if l != nil {
			m.draw(l)
		}
	})
}
func (m *recordMotion) manual() bool {
	v := m.g.view()
	return len(v.groups()) == 0 && len(v.Sorts) == 0
}
func (m *recordMotion) bind(grip mygo.Element, item sheetRow) {
	grip.Style(s.When(func() bool { return m.active.Get() != nil }, s.Cursor(s.CursorGrabbing)))
	grip.OnPointer(func(e mygo.PointerEvent) {
		switch e.Kind {
		case mygo.PointerPress:
			if e.Button != 0 || !m.manual() {
				return
			}
			m.table.Rows.Focus(mygo.FocusOptions{PreventScroll: true})
			m.begin(item, e.Window.Y)
		case mygo.PointerMove:
			m.move(e.Window.Y)
		case mygo.PointerCancel, mygo.PointerRelease:
			if e.Kind == mygo.PointerRelease {
				m.move(e.Window.Y)
			}
			m.finish(e.Kind == mygo.PointerCancel)
		}
	})
}
func (m *recordMotion) begin(item sheetRow, y float32) {
	row := m.cells[item.key][0].Bounds()
	rows := m.g.rowsSig.Peek()
	index, ok := rows.indexByKey[item.key]
	if row.H <= 0 || !ok {
		return
	}
	geo := m.g.geometry.Peek()
	l := &recordLift{start: y, top: row.Y - geo.top(index), source: geo, heldTops: []float32{0}, restTops: []float32{0}, body: m.table.Rows.Bounds(),
		y: mygo.NewSignal(row.Y), to: mygo.NewSignal(index), released: mygo.NewSignal(false), canceled: mygo.NewSignal(false)}
	group := m.g.s.cells.Peek().All && m.g.s.selection.PeekHas(item.key)
	for i, r := range rows.items {
		if r.recordID == "" {
			continue
		}
		held := r.key == item.key || group && m.g.s.selection.PeekHas(r.key)
		rank := len(l.rest)
		if held {
			if len(l.picked) == 0 {
				l.to.Set(i)
			}
			rank = len(l.picked)
			l.picked = append(l.picked, r.recordID)
			l.heldTops = append(l.heldTops, l.heldTops[rank]+geo.height(i))
		} else {
			l.rest = append(l.rest, r.recordID)
			l.restTops = append(l.restTops, l.restTops[rank]+geo.height(i))
		}
		if m.cells[r.key] != nil || held {
			l.rows = append(l.rows, movingRecord{r.recordID, i, rank, held})
		}
	}
	m.press = l
}
func (m *recordMotion) move(y float32) {
	l := m.press
	if l == nil {
		return
	}
	dy := y - l.start
	if l != m.active.Peek() {
		if dy >= -motion.ReorderThreshold && dy <= motion.ReorderThreshold {
			return
		}
		m.active.Set(l)
	}
	first := l.top
	for _, row := range l.rows {
		if row.held {
			first += l.source.top(row.original)
			break
		}
	}
	l.y.Set(first + dy)
	l.to.Set(sort.Search(len(l.rest), func(i int) bool { return (l.restTops[i]+l.restTops[i+1])/2 > first+dy-l.top }))
}
func (m *recordMotion) finish(cancel bool) {
	l := m.press
	m.press = nil
	if l == nil || l != m.active.Peek() {
		return
	}
	cancel = cancel || !m.manual()
	if !cancel {
		before := ""
		if i := l.to.Peek(); i < len(l.rest) {
			before = l.rest[i]
		}
		m.g.t.moveRecords(l.picked, before)
	}
	l.canceled.Set(cancel)
	l.released.Set(true)
	stop := func() {
		if m.active.Peek() == l {
			m.active.Set(nil)
		}
	}
	if mygo.Current().Preferences().ReduceMotion {
		stop()
		return
	}
	m.g.c.After(380*time.Millisecond, stop)
}

func (m *recordMotion) draw(l *recordLift) {
	g := m.g
	root := m.table.Bounds()
	body := l.body
	color := func() s.Color { return theme.Color(g.theme().Colors.Background) }
	border := func() s.Color { return theme.Color(g.theme().Colors.Border) }
	// Read horizontal geometry once. All cells of a track have identical width.
	var boxes map[int]mygo.Element
	for _, row := range m.cells {
		if len(row) > len(boxes) {
			boxes = row
		}
	}
	var cols []int
	for col := range boxes {
		cols = append(cols, col)
	}
	slices.Sort(cols)
	geometry := map[int]mygo.Rect{}
	for _, col := range cols {
		geometry[col] = boxes[col].Bounds()
	}
	layer := mygo.Box().Style(s.Position(s.Absolute), s.Left(body.X-root.X), s.Top(body.Y-root.Y), s.Width(body.W), s.Height(body.H), s.ZIndex(6), s.Overflow(s.Clip), s.Background(color)).IgnoreInput(true).AccessHidden(true)
	layer.Children(func() {
		base := l.top - body.Y
		top := func(index int) float32 { return base + l.restTops[index] }
		gapHeight := l.heldTops[len(l.picked)]
		gap := mygo.Spring(func() float32 { return top(l.to.Get()) }, motion.ReorderSpring())
		mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(gapHeight), s.Background(func() s.Color { return theme.Color(g.theme().Colors.Muted) }), mygo.LivePose(mygo.AnimatedPose{Y: gap}), mygo.LiveOpacity(func() float32 {
			if l.released.Get() {
				return 0
			}
			return 1
		}))
		for _, row := range l.rows {
			place := func() int {
				if l.canceled.Get() {
					return row.original
				}
				if row.held {
					return l.to.Get() + row.rank
				}
				if row.rank >= l.to.Get() {
					return row.rank + len(l.picked)
				}
				return row.rank
			}
			y := motion.NewTrack(base + l.source.top(row.original))
			mygo.Watch(func() float32 {
				if row.held && !l.released.Get() {
					return l.y.Get() - body.Y + l.heldTops[row.rank]
				}
				if l.canceled.Get() {
					return base + l.source.top(row.original)
				}
				if row.held {
					return top(l.to.Get()) + l.heldTops[row.rank]
				}
				if row.rank >= l.to.Get() {
					return top(row.rank) + gapHeight
				}
				return top(row.rank)
			}, func(next, _ float32) {
				if row.held && !l.released.Peek() {
					y.Jump(next)
				} else {
					y.Set(next)
				}
			})
			el := mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(l.source.height(row.original)), s.Background(color), mygo.LivePose(mygo.AnimatedPose{Y: y}))
			if row.held {
				el.Style(s.ZIndex(2), s.Dynamic(func() s.Attr { return theme.ShadowAttr(g.theme().Shadows.Toast) }))
			}
			el.Children(func() {
				for _, col := range cols {
					r := geometry[col]
					box := mygo.Row().Style(s.Position(s.Absolute), s.Left(r.X-body.X), s.Top(0), s.Width(r.W), s.Height(l.source.height(row.original)), s.Align(s.Center), s.Background(color), s.BorderWidth(0, 1, 1, 0), s.BorderColor(border), s.Overflow(s.Clip))
					if col == 0 || col <= g.view().Frozen {
						box.Style(s.ZIndex(1))
					}
					if col > 0 {
						box.Style(s.PaddingX(func() float32 { return g.theme().Geo.CellPadding }), s.Gap(4))
					}
					box.Children(func() {
						if col > 0 {
							g.cellContent(row.id, m.fields[col-1], false)
							return
						}
						box.Style(s.Justify(s.Center))
						if row.held {
							icon.Glyph("grip-vertical", 14, s.Palette.TextMuted)
							g.checkMarkFunc(func() bool { return len(l.picked) > 1 })
							icon.Glyph("maximize", 12, s.Palette.TextMuted)
						} else {
							mygo.Text(func() string { return strconv.Itoa(place() + 1) }).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
						}
					})
				}
			})
		}
	})
}
