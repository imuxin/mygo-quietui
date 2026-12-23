package database

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

func panelLabel(text string) {
	cur := theme.Bound()
	mygo.Text(text).Style(s.FontWeight(500), s.TextColor(s.Palette.TextMuted), s.NoShrink(true), s.Dynamic(func() s.Attr {
		m := cur().Geo.ResolvedMenu()
		return s.Of(s.FontSize(m.ShortcutSize), s.FixedLineHeight(m.LineHeight))
	}))
}
func menuLine() s.Attr {
	cur := theme.Bound()
	return s.Of(s.Width(s.Fill), s.NoShrink(true), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start),
		s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
			m := cur().Geo.ResolvedMenu()
			return s.Of(ui.MenuText(m), s.Height(m.RowHeight), s.Gap(m.Gap), s.PaddingX(m.PaddingX), s.Radius(m.RowRadius))
		}))
}
func pickerStyle() s.Attr {
	cur := theme.Bound()
	return s.Of(s.Direction(s.Horizontal), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Start), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
		s.Dynamic(func() s.Attr {
			g := cur().Geo
			m := g.ResolvedMenu()
			return s.Of(ui.MenuText(m), s.Height(g.SmallHeight), s.PaddingX(m.PaddingX), s.Gap(cmp.Or(g.Popover.Gap, 6)), s.Radius(g.ControlRadius))
		}))
}

func panelGap() s.Attr {
	cur := theme.Bound()
	return s.Gap(func() float32 { return cmp.Or(cur().Geo.Popover.Gap, 8) })
}

func panelIcon(name icon.Name, color s.Color) mygo.Element {
	cur := theme.Bound()
	return icon.Glyph(name, 16, color).Style(s.NoShrink(true), s.Dynamic(func() s.Attr {
		size := cur().Geo.ResolvedMenu().IconSize
		return s.Of(s.Width(size), s.Height(size))
	}))
}

// Let the scroll viewport reach the edge of the card. The controls keep
// their original inset, including enough room for the focus halo on
// the first and last item, without moving the card's labels or footer.
func panelList(name string) mygo.Element {
	cur := theme.Bound()
	inset := func() float32 { return cmp.Or(cur().Geo.Popover.Padding, 12) }
	const halo = 4
	return ui.ScrollArea(nil, nil, ui.ScrollAreaProps{AriaLabel: name, PaddingWhen: inset}).Style(
		s.AlignSelf(s.Stretch), s.Dynamic(func() s.Attr { return s.Margin(-halo, -inset()) }), s.PaddingY(halo), s.MinHeight(0),
	)
}

func panelRow(draw func()) {
	mygo.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), panelGap(), s.NoShrink(true)).Children(draw)
}

func (g *gridView) toolPanel(anchor mygo.Element, name string, open *mygo.Signal[bool]) {
	win := g.c.Size()
	if name == "color" {
		mygo.Watch(open.Get, func(on, was bool) {
			v := g.view()
			if on && len(v.Colors) == 0 && len(g.t.Fields) > 0 {
				g.addCondition(true, g.t.Fields[0].key(), "")
			}
			if !on && was {
				n := len(v.Colors)
				v.Colors = slices.DeleteFunc(v.Colors, func(c ColorRule) bool { return !c.active() })
				if len(v.Colors) != n {
					g.t.viewChanged()
				}
			}
		})
	}
	mygo.PopoverBase(anchor, open, func(p mygo.Element) {
		width := func() float32 {
			g.t.viewVersion()
			v := g.viewTracked()
			switch name {
			case "filter":
				if len(v.Filters) > 0 {
					return 560
				}
			case "color":
				return 560
			case "sort":
				if len(v.Sorts) > 0 {
					return 400
				}
			case "group":
				if len(v.groups()) > 0 {
					return 400
				}
			case "rowHeight":
				return g.theme().Geo.ResolvedMenu().Width
			}
			return cmp.Or(g.theme().Geo.Popover.Width, 280)
		}
		g.popoverFace(p)
		anchor.Controls(p)
		p.Label(locale.Text(name)).Style(s.Direction(s.Vertical), s.Width(func() float32 { return min(width(), max(0, win.Get().Width-16)) }), s.MaxHeight(func() float32 { return max(112, win.Get().Height-18) }), s.Padding(func() s.Edges {
			geo := g.theme().Geo
			if name == "rowHeight" {
				return s.Pad(geo.ResolvedMenu().Padding)
			}
			return s.Pad(cmp.Or(geo.Popover.Padding, 12))
		}))
		body := ui.PopoverContent(func() {
			switch name {
			case "fields":
				g.fieldPanel()
			case "rowHeight":
				g.heightPanel(open)
			case "filter", "color":
				g.conditionPanel(name == "color")
			case "sort", "group":
				g.orderPanel(name == "group")
			case "searchRecords":
				ui.Field(g.s.search, ui.FieldProps{AriaLabel: locale.SearchAllCells(), Placeholder: locale.SearchAllCells(), Size: ui.FieldSM}).AutoFocus()
				mygo.Show(func() bool { return g.s.search.Get() != "" }, func() {
					g.toolButton(locale.ClearSearch(), "x", locale.ClearSearch(), false).OnClick(func() { g.s.search.Set("") })
				})
			}
		})
		if name != "rowHeight" {
			body.Style(panelGap())
		}
	}, mygo.Placement{Side: mygo.SideBottom, Align: s.End, Offset: 4, EdgeMargin: 8})
}

func (g *gridView) heightPanel(open *mygo.Signal[bool]) {
	mygo.Box().Style(s.Width(s.Fill), s.Justify(s.Center), s.Dynamic(func() s.Attr {
		m := g.theme().Geo.ResolvedMenu()
		return s.Of(s.Height(m.LabelHeight), s.PaddingX(m.PaddingX))
	})).Children(func() { panelLabel(locale.SetRowHeight()) })
	for _, o := range []struct {
		label string
		h     float32
	}{{locale.Short(), 36}, {locale.MediumHeight(), 44}, {locale.Tall(), 88}, {locale.ExtraTall(), 128}, {locale.FitToContent(), 0}} {
		selected := func() bool {
			g.t.viewVersion()
			v := g.viewTracked()
			if v.FitRows {
				return o.h == 0
			}
			return o.h > 0 && (v.RowHeight == o.h || v.RowHeight == 0 && o.h == 36)
		}
		btn := mygo.ButtonBase().Label(o.label).Checked(selected).Style(menuLine())
		btn.Children(func() {
			mygo.Text(o.label).Style(s.Grow(1))
			mygo.Show(selected, func() { icon.Glyph("check", 14, s.Palette.Text) })
		})
		btn.OnClick(func() { v := g.view(); v.RowHeight = o.h; v.FitRows = o.h == 0; open.Set(false); g.t.viewChanged() })
	}
}

func (g *gridView) fieldPicker(label, cur string, skip []mygo.SortOrder, choose func(string)) mygo.Element {
	trigger := mygo.ButtonBase().Style(pickerStyle()).Label(label)
	trigger.Children(func() {
		if f := g.t.field(cur); f != nil {
			panelIcon(fieldGlyph(f.Kind), s.Palette.TextMuted)
			mygo.Text(f.label()).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		} else {
			mygo.Text(locale.ChooseCondition()).Style(s.Grow(1), s.TextColor(s.Palette.TextMuted))
		}
		panelIcon("chevron-down", s.Palette.TextMuted)
	})
	ui.MenuOn(trigger, mygo.NewSignal(false), label, func() []ui.MenuItem {
		var items []ui.MenuItem
		for _, f := range g.view().ordered(g.t, false) {
			key := f.key()
			if key != cur && slices.ContainsFunc(skip, func(o mygo.SortOrder) bool { return o.Column == key }) {
				continue
			}
			items = append(items, ui.MenuItem{Label: f.label(), Icon: fieldGlyph(f.Kind), Kind: ui.MenuRadio, Checked: key == cur, OnSelect: func() { choose(key) }})
		}
		return items
	})
	return trigger
}

func (g *gridView) setOrder(group bool, order []mygo.SortOrder) {
	v := g.view()
	if group {
		v.setGroups(order)
	} else {
		v.Sorts = order
		g.s.sorts.Set(slices.Clone(order))
	}
	g.t.viewChanged()
}
func directionLabels(f *Field) (string, string) {
	if f != nil {
		if f.numeric() || f.Kind == Date || f.Kind == CreatedTime || f.Kind == ModifiedTime {
			return "0 → 9", "9 → 0"
		}
		if f.Kind == SingleSelect || f.Kind == MultiSelect {
			return locale.OptionsFirstToLast(), locale.OptionsLastFirst()
		}
		if f.Kind == Checkbox {
			return locale.Ascending(), locale.Descending()
		}
	}
	return "A → Z", "Z → A"
}

func (g *gridView) orderPanel(group bool) {
	title := locale.Sort()
	if group {
		title = locale.Group()
	}
	panelLabel(locale.ConditionsTitle(title))
	get := func() []mygo.SortOrder {
		v := g.view()
		if group {
			return v.groups()
		}
		return v.Sorts
	}
	win := g.c.Size()
	panelList(locale.ConditionsList(title)).Style(s.MaxHeight(func() float32 { return max(96, min(410, win.Get().Height-150)) }), panelGap()).Children(func() {
		mygo.DynamicOn(func() string {
			g.t.viewVersion()
			g.s.active.Get()
			var b strings.Builder
			for _, k := range get() {
				b.WriteString(k.Column)
				b.WriteByte(0)
			}
			return b.String()
		}, func(string) {
			current := get()
			for i, rule := range current {
				panelRow(func() {
					g.fieldPicker(locale.ConditionField(title), rule.Column, current, func(key string) {
						next := slices.Clone(get())
						next[i].Column = key
						g.setOrder(group, next)
					}).Style(s.Width(138))
					asc, desc := directionLabels(g.t.field(rule.Column))
					index := mygo.NewSignal(boolCount(rule.Descending))
					ui.Segmented(index, []ui.Segment{{Label: asc}, {Label: desc}}, ui.ControlProps{AriaLabel: locale.SortDirection(title)}).Style(s.AlignSelf(s.Center), s.MinWidth(0)).OnChange(func() {
						next := slices.Clone(get())
						next[i].Descending = index.Peek() == 1
						if group {
							g.view().Groups = next
							g.t.viewChanged()
						} else {
							g.setOrder(false, next)
						}
					})
					ui.IconButton("x", locale.RemoveOrder(title, i+1)).Style(s.MarginStart(s.AutoMargin), s.Width(24), s.Height(24), s.AlignSelf(s.Center)).OnClick(func() { g.setOrder(group, slices.Delete(slices.Clone(get()), i, i+1)) })
				})
			}
			if len(current) < len(g.t.Fields) && (!group || len(current) < 3) {
				g.fieldPicker(locale.NewItemByName(title), "", current, func(key string) {
					g.setOrder(group, append(slices.Clone(get()), mygo.SortOrder{Column: key}))
				}).Style(s.Width(138), s.AlignSelf(s.Start))
			}
			if group && len(current) > 0 {
				ui.Separator()
				panelRow(func() {
					for _, fold := range []bool{true, false} {
						label := locale.ExpandAll()
						if fold {
							label = locale.CollapseAll()
						}
						g.toolButton(label, "", label, false).OnClick(func() {
							v := g.view()
							if fold {
								if v.Folded == nil {
									v.Folded = map[string]bool{}
								}
								for _, r := range g.rowsSig.Peek().rows {
									if r.path != "" {
										v.Folded[r.path] = true
									}
								}
							} else {
								v.Folded = nil
							}
							g.t.viewChanged()
						})
					}
				})
			}
		})
	})
}

// A section is one cell spanning the entire scrollable sheet. Place its
// controls in the part visible this frame, before painting or hit testing.
// ScrollState.X reports the previous frame and would trail a trackpad swipe.
type groupStrip struct{ strip, controls mygo.Element }

func (r groupStrip) ContentSize() (float32, float32) { return 0, 0 }
func (r groupStrip) Place(w, h float32) {
	visible := r.strip.Shown()
	r.controls.Place(visible.X, 0, visible.W, h)
}

func (g *gridView) groupRow(item sheetRow) {
	mygo.Dynamic(func() {
		r, ok := g.rowsSig.Get().byKey[item.key]
		if !ok {
			return
		}
		v := g.viewTracked()
		g.t.viewVersion()
		if len(v.groups()) <= r.depth {
			return
		}
		f := g.t.field(v.groups()[r.depth].Column)
		if f == nil {
			return
		}
		value := r.group
		if value == "" {
			value = locale.EmptyValue()
		}
		caption := f.label() + " " + value
		arrow := icon.Name("triangle-down")
		if v.Folded[r.path] {
			arrow = "triangle-right"
		}
		size := g.s.table.Size()
		strip := mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0),
			s.Width(func() float32 { return max(g.columns.Get().total, size.Get().Width) }),
			s.Background(g.headerColor), s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border))
		g.props.ReadOnly.Lock(strip)
		strip.Children(func() {
			row := mygo.Row().Group().Style(
				s.Align(s.Center), s.Gap(4), s.PaddingStart(14+float32(20*r.depth)), s.PaddingEnd(10))
			strip.Placer(groupStrip{strip, row})
			row.Children(func() {
				button := mygo.ButtonBase().Label(locale.ExpandOrCollapse()+caption).Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.MinWidth(0), s.Height(26), s.Cursor(s.CursorPointer))
				button.Children(func() {
					icon.Glyph(arrow, 11, s.Palette.TextMuted)
					mygo.Text(f.label()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
					label := mygo.Text(value).Style(s.MinWidth(0), s.FontSize(14), s.FontWeight(500), s.SingleLine(true))
					if r.group == "" {
						label.Style(s.TextColor(s.Palette.TextMuted))
					}
					mygo.Text(fmt.Sprint(r.count)).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
				})
				button.OnClick(func() {
					if v.Folded == nil {
						v.Folded = map[string]bool{}
					}
					if v.Folded[r.path] {
						delete(v.Folded, r.path)
					} else {
						v.Folded[r.path] = true
					}
					g.t.viewChanged()
				})
				ui.IconButton("plus", locale.AddInGroup(caption)).Style(s.Width(22), s.Height(22), s.AlignSelf(s.Center), s.NoShrink(true), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1))).OnClick(func() { g.addInGroup(r) })
			})
		})
	})
}
