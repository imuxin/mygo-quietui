package database

import (
	"slices"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// A column pick has no cell cursor. In particular it must not paint the
// native cell-range border or expose a fill handle at the foot of the grid.
func (g *gridView) pickFields(first, last string) {
	b := g.s
	b.selection.Clear()
	b.cursor.Set("")
	b.cells.Set(mygo.ColumnRange{})
	b.pickAnchor = first
	if first == last {
		b.picked.Replace(first)
		return
	}
	var span []string
	for _, f := range g.visibleFields() {
		key := f.key()
		if key == first || key == last {
			if len(span) > 0 {
				span = append(span, key)
				break
			}
		} else if len(span) == 0 {
			continue
		}
		span = append(span, key)
	}
	b.picked.Replace(span...)
}

func (g *gridView) beginRename(key string) {
	g.pickFields(key, key)
	g.s.rename.Set(key)
}

func (g *gridView) addTextField() {
	if !g.props.EditColumns && len(g.t.Fields) == 0 {
		g.newField()
		return
	}
	if ed := g.s.edit.Peek(); ed != nil && ed.draft != nil {
		g.leaveText(ed, false)
		if ed.open.Peek() {
			return
		}
	}
	name := g.t.freeFieldName(locale.TextBlock())
	key := g.t.freeFieldID(name)
	if err := g.t.editField("", Field{Name: name, Kind: Text}, ""); err != nil {
		g.c.Toast(err.Error())
		return
	}
	g.s.pendingField = key
	g.beginRename(key)
}

// The text client is mounted inside the existing header. No floating
// dialog or global key handler is involved in accepting or canceling it.
func (g *gridView) renameInput(f *Field) {
	key := f.key()
	text := mygo.NewSignal(f.label())
	input := mygo.TextInputBase(text)
	input.Label(locale.FieldName()).Style(s.Grow(1), s.MinWidth(0), s.Basis(0), s.Height(26), s.Padding(0), s.Background(s.Transparent), s.BorderWidth(0), s.FontSize(13), s.FontWeight(500)).FocusRing(false)
	done := false
	finish := func(save, refocus bool) {
		if done {
			return
		}
		done = true
		name := strings.TrimSpace(text.Peek())
		if save && name != "" && name != f.label() {
			next := *f
			next.Name = name
			if err := g.t.editField(key, next, ""); err != nil {
				g.c.Toast(err.Error())
				if refocus {
					done = false
					input.Focus()
					return
				}
			} else {
				g.s.pendingField = key
			}
		}
		g.s.rename.Set("")
		if refocus {
			g.c.Post(g.focusGrid)
		}
	}
	input.OnSubmit(func() { finish(true, true) }).OnTextKey(func(k mygo.TextKey) bool {
		if k.Key == mygo.KeyEscape {
			finish(false, true)
			return true
		}
		if k.Key == mygo.KeyTab {
			finish(true, false)
			return true
		}
		return false
	})
	input.OnFocusLeave(func() { finish(true, false) })
	g.c.Post(func() {
		if input.Valid() && !done {
			input.Focus(mygo.FocusOptions{PreventScroll: true})
			input.SetTextSelection(0, utf8.RuneCountInString(text.Peek()))
		}
	})
}

func (m *columnMotion) header(head mygo.Element, f *Field, col int, rows *recordMotion) {
	g := m.g
	key := f.key()
	b := g.s
	m.heads[key] = head
	b.fieldAnchor[key] = head
	mygo.OnCleanup(func() {
		if m.heads[key] == head {
			delete(m.heads, key)
		}
		if b.fieldAnchor[key] == head {
			delete(b.fieldAnchor, key)
		}
	})
	picked := func() bool { return b.picked.Has(key) }
	renaming := func() bool { return b.rename.Get() == key }
	// Paint the entire native head, including the resize strip. Only the
	// controls are inset; the full-width backing has no unpainted seam.
	head.Style(s.Dynamic(func() s.Attr {
		if picked() {
			return s.Background(g.recordFill(g.theme()))
		}
		return s.Background(g.headerColor())
	}))
	bar := mygo.Row().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Right(5), s.PaddingStart(5), s.MinWidth(0), s.Gap(2), s.Align(s.Center))
	bar.Children(func() {
		ui.IconButton(fieldGlyph(f.Kind), locale.EditField()+f.label()).Style(s.Width(20), s.Height(22), s.TextColor(s.Palette.TextMuted), s.Padding(0), s.AlignSelf(s.Center), s.NoShrink(true)).OnClick(func() {
			g.pickFields(key, key)
			g.openFieldForm(key, f.Name, f.Kind)
		})
		mygo.Show(renaming, func() { g.renameInput(f) }, func() {
			name := mygo.ButtonBase().Label(f.label()).FocusRing(false).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Cursor(s.CursorText), s.When(picked, s.Cursor(s.CursorGrab)), s.When(func() bool { return m.active.Get() != nil }, s.Cursor(s.CursorGrabbing)))
			name.Children(func() { mygo.Text(f.label()).Style(s.SingleLine(true), s.FontSize(13), s.FontWeight(600)) })
			name.OnShortcut(0, mygo.KeyEscape, func() {
				if m.held != nil {
					m.finish(true)
				} else {
					b.picked.Clear()
				}
			})
			name.OnShortcut(0, mygo.KeyEnter, func() { g.beginRename(key) })
			name.OnPointer(func(ev mygo.PointerEvent) {
				switch ev.Kind {
				case mygo.PointerPress:
					if ev.Button != 0 {
						return
					}
					name.Focus(mygo.FocusOptions{PreventScroll: true})
					if ev.Clicks >= 2 {
						m.held = nil
						g.beginRename(key)
						return
					}
					if ev.Mods&mygo.Cmd != 0 {
						b.selection.Clear()
						b.cursor.Set("")
						b.picked.Set(key, !b.picked.PeekHas(key))
						b.pickAnchor = key
						return
					}
					if ev.Mods&mygo.Shift != 0 && b.pickAnchor != "" {
						g.pickFields(b.pickAnchor, key)
						return
					}
					selected := b.picked.PeekHas(key)
					if !selected {
						g.pickFields(key, key)
					}
					m.begin(rows, f, ev.Window.X, selected)
				case mygo.PointerMove:
					m.move(ev.Window.X)
				case mygo.PointerCancel:
					m.finish(true)
				case mygo.PointerRelease:
					m.finish(false)
				}
			})
		})
		open := mygo.NewSignal(false)
		arrow := ui.MenuFunc(open, locale.ColumnNameMenu(f.label()), func() []ui.MenuItem { return g.fieldMenuItems(f, col) }, ui.MenuProps{Icon: "chevron-down", IconOnly: true, AriaLabel: locale.ColumnNameMenu(f.label()), AlignEnd: true})
		arrow.Style(s.Width(20), s.Height(24), s.Padding(0), s.AlignSelf(s.Center), s.NoShrink(true), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1)), s.When(picked, s.Opacity(1)), s.When(open, s.Opacity(1)))
		arrow.ObserveInput(func(e mygo.InputEvent) {
			if e.Kind == mygo.InputPointerDown && !b.picked.PeekHas(key) {
				g.pickFields(key, key)
			}
		})
	})
	mygo.Show(renaming, func() {
		mygo.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.BorderWidth(2), s.BorderColor(func() s.Color { return theme.TableAccent(g.theme()) })).IgnoreInput(true)
	})
}

func (g *gridView) fieldMenuItems(f *Field, col int) []ui.MenuItem {
	id := f.key()
	v := g.view()
	primary := len(g.t.Fields) > 0 && g.t.Fields[0].key() == id
	fields := []string{id}
	if g.s.picked.PeekHas(id) {
		fields = g.s.picked.PeekKeys()
	}
	editable := slices.DeleteFunc(slices.Clone(fields), func(k string) bool { return k == g.t.Fields[0].key() })
	sep := ui.MenuItem{Kind: ui.MenuSeparator}
	action := func(label string, glyph icon.Name, fn func()) ui.MenuItem {
		return ui.MenuItem{Label: label, Icon: glyph, OnSelect: fn}
	}
	items := []ui.MenuItem{
		action(locale.EditColumn(), "pen-line", func() { g.openFieldForm(id, f.Name, f.Kind) }),
		action(locale.DuplicateField(), "copy", func() {
			if err := g.t.duplicateField(id); err != nil {
				g.c.Toast(err.Error())
			}
		}), sep,
	}
	insert := func(right bool) {
		g.fieldEditor("", "", Text, fieldEdit{view: g.activeIndex(false), beside: id, after: right}, g.s.fieldAnchor[id])
	}
	if !primary {
		items = append(items, action(locale.InsertFieldLeft(), "indent-decrease", func() { insert(false) }))
	}
	freeze, glyph := locale.FreezeUpToThisField(), icon.Name("pin")
	if col == v.Frozen {
		freeze, glyph = locale.Unfreeze(), "pin-off"
	}
	sortBy := func(desc bool) { g.setOrder(false, []mygo.SortOrder{{Column: id, Descending: desc}}) }
	items = append(items, action(locale.InsertFieldRight(), "indent-increase", func() { insert(true) }),
		action(freeze, glyph, func() {
			if v.Frozen == col {
				v.Frozen = 0
			} else {
				v.Frozen = col
			}
			g.t.viewChanged()
		}),
		ui.MenuItem{Label: locale.WrapLines(), Kind: ui.MenuSwitch, Icon: "wrap-text", CheckedWhen: func() bool { g.t.viewVersion(); return g.viewTracked().wraps(id) }, OnSelect: func() {
			wrap := !v.wraps(id)
			for _, k := range fields {
				v.NoWrap = slices.DeleteFunc(v.NoWrap, func(x string) bool { return x == k })
				if !wrap {
					v.NoWrap = append(v.NoWrap, k)
				}
			}
			g.t.viewChanged()
		}}, sep,
		action(locale.SortAToZ(), "field-sort", func() { sortBy(false) }), action(locale.SortZToA(), "field-sort", func() { sortBy(true) }),
		action(locale.FilterByThisField(), "field-filter", func() { g.addCondition(false, id, Contains); g.c.Post(func() { g.s.openTool("filter") }) }),
		action(locale.GroupByThisField(), "field-groups", func() { g.setOrder(true, []mygo.SortOrder{{Column: id}}) }), sep)
	if len(editable) == 0 {
		return append(items, ui.MenuItem{Label: locale.DeleteField(), Icon: "bin", Description: locale.KeptAsEachRecordSTitle(), Disabled: true, Destructive: true})
	}
	hide, remove := locale.HideField(), locale.DeleteField()
	if len(editable) > 1 {
		hide = locale.HideFields(len(editable))
		remove = locale.DeleteFields(len(editable))
	}
	return append(items, action(hide, "eye", func() {
		for _, k := range editable {
			v.showField(k, false)
		}
		g.s.picked.Clear()
		g.t.viewChanged()
	}),
		ui.MenuItem{Label: remove, Icon: "bin", Destructive: true, OnSelect: func() {
			if err := g.t.deleteFields(editable); err != nil {
				g.c.Toast(err.Error())
			} else {
				g.s.picked.Clear()
			}
		}})
}
