package database

import (
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Both the header and the field list reorder the same complete list. A
// hidden column keeps its relative position, including through undo.
func (g *gridView) moveField(key, before string) {
	if len(g.t.Fields) == 0 || key == before || key == g.t.Fields[0].key() || g.t.field(key) == nil {
		return
	}
	prior, after := g.t.fieldLayout(), g.t.fieldLayout()
	v := &after.views[g.activeIndex(false)]
	var order []string
	at := -1
	from := -1
	for i, f := range v.ordered(g.t, false) {
		if f.key() == key {
			from = i
			continue
		}
		if f.key() == before {
			at = len(order)
		}
		order = append(order, f.key())
	}
	if at < 0 {
		at = len(order)
	}
	at = max(1, at)
	if at == from {
		return
	}
	v.Order = slices.Insert(order, at, key)
	g.t.commitChange(sheetChange{beforeLayout: &prior, afterLayout: &after})
}

type draggedField struct {
	key  string
	view *gridView
}

func (g *gridView) fieldPanel() {
	query := mygo.NewSignal("")
	panelRow(func() {
		panelIcon("search", s.Palette.TextMuted)
		field := mygo.TextInputBase(query).Placeholder(locale.Search())
		field.Label(locale.SearchFields()).Style(s.Height(func() float32 { return g.theme().Geo.ResolvedMenu().RowHeight }), s.Grow(1), s.MinWidth(0), s.FontSize(func() float32 { return g.theme().Geo.ResolvedMenu().FontSize }), s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent)).FocusRing(false).AutoFocus()
	})
	ui.Separator()
	height := g.c.Size()
	list := panelList(locale.FieldList()).Style(s.MaxHeight(func() float32 { return min(420, max(68, height.Get().Height-278)) }))
	list.Children(func() {
		mygo.DynamicOn(func() string {
			g.t.viewVersion()
			return strings.Join(g.viewTracked().Order, "\x00") + "\x00" + query.Get()
		}, func(string) {
			search := strings.ToLower(strings.TrimSpace(query.Peek()))
			found := false
			for i, f := range g.view().ordered(g.t, false) {
				if search != "" && !strings.Contains(strings.ToLower(f.label()), search) {
					continue
				}
				found = true
				g.fieldRow(f, i == 0, search == "")
				if i == 0 && search == "" {
					ui.Separator()
				}
			}
			if !found {
				panelLabel(locale.NoResults())
			}
		})
	})
	ui.Separator()
	panelRow(func() {
		for _, hidden := range []bool{false, true} {
			name := locale.ShowAll()
			if hidden {
				name = locale.HideAll()
			}
			g.toolButton(name, "", name, false).OnClick(func() {
				v := g.view()
				v.Hidden = nil
				if hidden {
					for i := 1; i < len(g.t.Fields); i++ {
						v.Hidden = append(v.Hidden, g.t.Fields[i].key())
					}
					g.s.picked.Clear()
				}
				g.t.viewChanged()
			})
		}
	})
	ui.Separator()
	g.toolButton(locale.AddField(), "plus", locale.AddField(), false).Style(s.Width(s.Fill), s.Justify(s.Start)).OnClick(g.newField)
	// Keep Philo's independent header and column freeze choices in this panel.
	ui.Separator()
	pinned := mygo.NewSignal(!g.view().ScrollHeader)
	ui.Checkbox(pinned, locale.FreezeHeader()).OnChange(func() { g.view().ScrollHeader = !pinned.Peek(); g.t.viewChanged() })
	panelRow(func() {
		panelLabel(locale.FrozenColumnCount())
		mygo.DynamicOn(func() int { g.t.viewVersion(); return len(g.viewTracked().ordered(g.t, true)) }, func(n int) {
			choices := []string{locale.None()}
			for i := range n {
				choices = append(choices, locale.ColumnCount(i+1))
			}
			choice := mygo.NewSignal(choices[min(n, max(0, g.view().Frozen))])
			ui.Select(choice, choices, ui.FieldProps{AriaLabel: locale.FrozenColumnCount(), Size: ui.FieldSM}).Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).OnChange(func() { g.view().Frozen = max(0, slices.Index(choices, choice.Peek())); g.t.viewChanged() })
		})
	})
}

func (g *gridView) fieldRow(f *Field, primary, drag bool) {
	key := f.key()
	visible := func() bool { g.t.viewVersion(); return primary || !slices.Contains(g.viewTracked().Hidden, key) }
	tone := func() s.Color {
		if visible() {
			return s.Palette.Text
		}
		return s.Palette.TextMuted
	}
	row := mygo.Row().Style(menuLine(), s.Cursor(s.CursorDefault), panelGap())
	if !primary {
		var handle mygo.Element
		row.Children(func() {
			handle = panelIcon("grip-vertical", s.Palette.TextMuted).Label(locale.MoveField() + f.label())
		})
		if drag {
			handle.Style(s.Cursor(s.CursorGrab)).Drag(draggedField{key, g}).DragStartDistance(3)
			edge := mygo.NewSignal(0)
			row.OnDragOver(func(d draggedField, over bool) {
				if !over {
					edge.Set(0)
				}
			})
			row.OnDragMove(func(d draggedField, p mygo.Point) {
				if d.key == key || d.view != g {
					return
				}
				if p.Y < row.Bounds().Center().Y {
					edge.Set(-1)
				} else {
					edge.Set(1)
				}
			}).OnDrop(func(d draggedField, p mygo.Point) {
				edge.Set(0)
				if d.key == key || d.view != g {
					return
				}
				before := key
				if p.Y >= row.Bounds().Center().Y {
					before = ""
					ordered := g.view().ordered(g.t, false)
					at := slices.Index(ordered, f)
					if at >= 0 && at+1 < len(ordered) {
						before = ordered[at+1].key()
					}
				}
				g.moveField(d.key, before)
			})
			row.Children(func() {
				mygo.Show(func() bool { return edge.Get() != 0 }, func() {
					mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Height(2), s.Background(s.Palette.Accent), s.Dynamic(func() s.Attr {
						if edge.Get() > 0 {
							return s.Bottom(0)
						}
						return s.Top(0)
					})).IgnoreInput(true)
				})
			})
		}
	}
	row.Children(func() {
		panelIcon(fieldGlyph(f.Kind), s.Transparent).Style(s.TextColor(tone))
		name := mygo.Text(f.label()).Style(s.MinWidth(0), s.SingleLine(true), s.TextColor(tone))
		if primary {
			panelIcon("ft-lock", s.Palette.TextMuted)
			return
		}
		name.Style(s.Grow(1))
		on := mygo.NewSignal(mygo.Untrack(visible)).OwnedWrite()
		mygo.Watch(visible, func(next, _ bool) { on.Set(next) })
		ui.Switch(on, "", ui.ControlProps{AriaLabel: locale.ShowNamedField(f.label())}).Style(s.AlignSelf(s.Center)).OnChange(func() {
			g.view().showField(key, on.Peek())
			if !on.Peek() {
				g.s.picked.Delete(key)
			}
			g.t.viewChanged()
		})
	})
}
