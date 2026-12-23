package database

import (
	"cmp"
	"fmt"
	"slices"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Filter values are part of the saved view. Localize only their labels.
func operatorLabel(value string) string {
	switch Operator(value) {
	case Contains:
		return locale.Contains()
	case NotContains:
		return locale.DoesNotContain()
	case GreaterEqual:
		return locale.GreaterThanOrEqualTo()
	case LessEqual:
		return locale.LessThanOrEqualTo()
	case Before:
		return locale.IsBefore()
	case After:
		return locale.IsAfter()
	case Equals:
		return locale.Is()
	case NotEqual:
		return locale.IsNot()
	case Greater:
		return locale.GreaterThan()
	case Less:
		return locale.LessThan()
	case Empty:
		return locale.IsEmpty()
	case Filled:
		return locale.IsNotEmpty()
	}
	return value
}

func operators(kind Kind) []Operator {
	switch kind {
	case Checkbox:
		return []Operator{Equals}
	case Attachment:
		return []Operator{Empty, Filled}
	case Date, CreatedTime, ModifiedTime:
		return []Operator{Equals, Before, After, Empty, Filled}
	case Number, Currency, Rating, AutoNumber, Progress:
		return []Operator{Equals, NotEqual, Greater, GreaterEqual, Less, LessEqual, Empty, Filled}
	case Formula, Lookup:
		return []Operator{Equals, NotEqual, Contains, NotContains, Greater, GreaterEqual, Less, LessEqual, Empty, Filled}
	default:
		return []Operator{Equals, NotEqual, Contains, NotContains, Empty, Filled}
	}
}
func (v *View) condition(color bool, index int) *Filter {
	if color {
		if index < len(v.Colors) {
			return &v.Colors[index].Filter
		}
	} else if index < len(v.Filters) {
		return &v.Filters[index]
	}
	return nil
}
func (g *gridView) conditionFor(id string, op Operator) Filter {
	f := g.t.field(id)
	if f == nil {
		return Filter{Op: Contains}
	}
	ops := operators(f.Kind)
	if !slices.Contains(ops, op) {
		op = ops[0]
	}
	c := Filter{Field: id, Op: op}
	if f.Kind == Checkbox {
		c.Value = "false"
	}
	return c
}
func (g *gridView) addCondition(color bool, id string, op Operator) {
	if len(g.t.Fields) == 0 {
		return
	}
	if id == "" {
		id = g.t.Fields[0].key()
	}
	// Standalone grids without spreadsheet-style headers keep the quick
	// text search that their toolbar has always offered.
	if !g.props.EditColumns && g.props.Standalone && !color && op == "" {
		op = Contains
	}
	c := g.conditionFor(id, op)
	v := g.view()
	if color {
		slot := 2
		for i := range 10 {
			p := (i + 2) % 10
			if !slices.ContainsFunc(v.Colors, func(r ColorRule) bool { return r.Color == p }) {
				slot = p
				break
			}
		}
		v.Colors = append(v.Colors, ColorRule{Filter: c, Color: slot})
	} else {
		v.Filters = append(v.Filters, c)
	}
	g.s.filterStruct.Set(g.s.filterStruct.Peek() + 1)
	g.t.viewChanged()
}
func (g *gridView) conditionPanel(color bool) {
	title := locale.Filter()
	if color {
		title = locale.Color()
	}
	panelLabel(locale.ConditionsTitle(title))
	mygo.DynamicOn(g.s.filterStruct.Get, func(int) {
		v := g.view()
		n := len(v.Filters)
		if color {
			n = len(v.Colors)
		} else if n > 1 {
			panelRow(func() {
				panelLabel(locale.Match())
				choice := mygo.NewSignal([]string{"all", "any"}[boolCount(v.MatchAny)])
				ui.Select(choice, []string{"all", "any"}, ui.FieldProps{OptionLabel: func(id string) string {
					if id == "any" {
						return locale.Any()
					}
					return locale.All()
				}, AriaLabel: locale.FilterLogic(), Size: ui.FieldSM}).Style(s.Width(82)).OnChange(func() { v.MatchAny = choice.Peek() == "any"; g.t.viewChanged() })
				panelLabel(locale.Condition())
			})
		}
		palette := mygo.NewSignal(-1)
		if n > 0 {
			win := g.c.Size()
			panelList(locale.ConditionsList(title)).Style(panelGap(), s.MaxHeight(func() float32 { return max(84, min(420, win.Get().Height-180)) })).Children(func() {
				for i := range n {
					panelRow(func() {
						if color {
							mygo.ButtonBase().Label(locale.ChooseFill(i+1)).Style(s.Dynamic(func() s.Attr {
								geo := g.theme().Geo
								side := cmp.Or(geo.Popover.SmallHeight, geo.SmallHeight-1)
								return s.Of(s.Height(side), s.Width(side), s.Radius(geo.ResolvedMenu().RowRadius))
							}), s.NoShrink(true), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Cursor(s.CursorPointer), s.Background(func() s.Color {
								g.t.viewVersion()
								if i >= len(v.Colors) {
									return s.Transparent
								}
								return g.swatch(v.Colors[i].Color)
							})).OnClick(func() {
								if palette.Peek() == i {
									palette.Set(-1)
								} else {
									palette.Set(i)
								}
							})
						}
						g.conditionControls(color, i, i == n-1)
						ui.IconButton("x", locale.RemoveCondition(title, i+1)).Style(s.Width(24), s.Height(24), s.AlignSelf(s.Center)).OnClick(func() {
							if color {
								v.Colors = slices.Delete(v.Colors, i, i+1)
							} else {
								v.Filters = slices.Delete(v.Filters, i, i+1)
							}
							g.s.filterStruct.Set(g.s.filterStruct.Peek() + 1)
							g.t.viewChanged()
						})
					})
					if color {
						mygo.Show(func() bool { return palette.Get() == i }, func() {
							selected := mygo.NewSignal(v.Colors[i].Color)
							panelRow(func() {
								for slot, label := range []string{locale.ColorBlue(), locale.ColorGreen(), locale.ColorYellow(), locale.ColorOrange(), locale.ColorRed(), locale.ColorPink(), locale.Purple(), locale.Cyan(), locale.SkyBlue(), locale.Gray()} {
									ui.Swatch(selected, slot, mygo.Untrack(func() s.Color { return g.swatch(slot) }), label).OnChange(func() { v.Colors[i].Color = slot; g.t.viewChanged(); palette.Set(-1) })
								}
							})
						})
					}
				}
			})
		}
		panelRow(func() {
			g.toolButton(locale.NewCondition(title), "plus", locale.AddCondition(), false).OnClick(func() { g.addCondition(color, "", "") })
			if n > 0 && !color {
				mygo.Box().Style(s.Grow(1))
				g.toolButton(locale.ClearFilters(), "x", locale.ClearFilters(), false).OnClick(func() { v.Filters = nil; g.s.filterStruct.Set(g.s.filterStruct.Peek() + 1); g.t.viewChanged() })
			}
		})
	})
}
func (g *gridView) conditionControls(color bool, i int, focus bool) {
	title := locale.Filter()
	width := float32(148)
	if color {
		title = locale.Color()
		width = 120
	}
	v := g.view()
	cur := func() *Filter { return v.condition(color, i) }
	c := *cur()
	g.fieldPicker(locale.ConditionField(title), c.Field, nil, func(id string) {
		if r := cur(); r != nil && r.Field != id {
			*r = g.conditionFor(id, r.Op)
			g.s.filterStruct.Set(g.s.filterStruct.Peek() + 1)
			g.t.viewChanged()
		}
	}).Style(s.Width(width), s.MinWidth(68))
	f := g.t.field(c.Field)
	k := Text
	if f != nil {
		k = f.Kind
	}
	if k == Checkbox {
		value := mygo.NewSignal([]string{"false", "true"}[boolCount(checked(c.Value))])
		ui.Select(value, []string{"true", "false"}, ui.FieldProps{OptionLabel: func(id string) string {
			if id == "true" {
				return locale.Checked()
			}
			return locale.Unchecked()
		}, AriaLabel: locale.ConditionValue(title), Size: ui.FieldSM}).Style(s.Width(130)).OnChange(func() {
			if r := cur(); r != nil {
				r.Value = fmt.Sprint(value.Peek() == "true")
				g.t.viewChanged()
			}
		})
		return
	}
	choices := operators(k)
	var labels []string
	for _, o := range choices {
		labels = append(labels, string(o))
	}
	op := mygo.NewSignal(string(c.Op))
	ui.Select(op, labels, ui.FieldProps{OptionLabel: operatorLabel, AriaLabel: locale.ConditionOperator(title), Size: ui.FieldSM}).Style(s.Width(112), s.MinWidth(68)).OnChange(func() {
		if r := cur(); r != nil {
			r.Op = Operator(op.Peek())
			g.t.viewChanged()
		}
	})
	mygo.Show(func() bool { return Operator(op.Get()) != Empty && Operator(op.Get()) != Filled }, func() {
		if f != nil && f.dateField() {
			g.dateCondition(title, cur, focus)
			return
		}
		value := mygo.NewSignal(cur().Value)
		update := func() {
			if r := cur(); r != nil {
				r.Value = value.Peek()
				g.t.viewChanged()
			}
		}
		props := ui.FieldProps{AriaLabel: locale.ConditionValue(title), Placeholder: locale.Enter(), Size: ui.FieldSM}
		if f != nil && (k == SingleSelect || k == MultiSelect || k == Person) && len(f.Options) > 0 {
			var names []string
			for _, option := range f.Options {
				names = append(names, option.Name)
			}
			props.Placeholder = locale.ChooseOptions()
			ui.Select(value, names, props).Style(s.Grow(1), s.Basis(0), s.MinWidth(68)).OnChange(update)
		} else {
			input := ui.Field(value, props)
			input.Style(s.Grow(1), s.Basis(0), s.MinWidth(54)).OnChange(update)
			if focus {
				input.AutoFocus()
			}
		}
	})
}

func (g *gridView) swatch(slot int) s.Color {
	fill, _ := g.optionColors(slot)
	return fill
}
func (g *gridView) recordBackground(id string, bg s.Color) s.Color {
	g.t.viewVersion()
	v := g.viewTracked()
	if len(v.Colors) == 0 && v.ColorField == "" {
		return bg
	}
	row := g.t.record(id)
	if row == nil {
		return bg
	}
	for _, rule := range v.Colors {
		if !rule.active() {
			continue
		}
		if f := g.t.field(rule.Field); f != nil {
			g.t.cellValueVersion(id, f)
		}
		matched := g.t.matches(row, rule.Filter)
		for _, test := range rule.Additional {
			if matched == rule.MatchAny {
				break
			}
			if !test.active() {
				continue
			}
			if f := g.t.field(test.Field); f != nil {
				g.t.cellValueVersion(id, f)
			}
			matched = g.t.matches(row, test)
		}
		if matched {
			return g.swatch(rule.Color).Alpha(.55).Over(bg)
		}
	}
	if f := g.t.field(v.ColorField); f != nil {
		g.t.cellValueVersion(id, f)
		if opts := names(row.Values[f.key()]); len(opts) > 0 {
			fill, _ := g.chipColors(f, opts[0])
			return fill.Alpha(.55).Over(bg)
		}
	}
	return bg
}
