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
	if index < 0 {
		return nil
	}
	if color {
		if index < len(v.Colors) {
			return &v.Colors[index].Filter
		}
	} else if index < len(v.Filters) {
		return &v.Filters[index]
	}
	return nil
}
func (v *View) conditionCount(color bool) int {
	if color {
		return len(v.Colors)
	}
	return len(v.Filters)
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
func (g *gridView) appendCondition(color bool, id string, op Operator) bool {
	if len(g.t.Fields) == 0 {
		return false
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
	return true
}

func (g *gridView) addCondition(color bool, id string, op Operator) {
	if g.appendCondition(color, id, op) {
		g.t.viewChanged()
	}
}

// A row's identity lives for the open panel. Only its position changes when
// a preceding rule is deleted, even when the two rules have identical values.
type conditionRow struct {
	index *mygo.Signal[int]
	field *mygo.Signal[string]
	sync  *mygo.Signal[int]
	last  Filter
	focus bool
}

func newConditionRow(i int, c Filter, focus bool) *conditionRow {
	return &conditionRow{
		index: mygo.NewSignal(i),
		field: mygo.NewSignal(c.Field),
		sync:  mygo.NewSignal(0),
		last:  c,
		focus: focus,
	}
}

func (row *conditionRow) focusInput(input *mygo.TextInputElement) {
	if row.focus {
		row.focus = false
		input.AutoFocus()
	}
}

func (g *gridView) conditionPanel(color bool) {
	title := locale.Filter()
	if color {
		title = locale.Color()
	}
	snapshot := func(v *View) []*conditionRow {
		n := v.conditionCount(color)
		out := make([]*conditionRow, n)
		for i := range out {
			out[i] = newConditionRow(i, *v.condition(color, i), false)
		}
		return out
	}
	lastView := g.activeIndex(false)
	initView := g.view()
	rows := mygo.NewSignalFunc(snapshot(initView), slices.Equal[[]*conditionRow])
	palette := mygo.NewSignal[*conditionRow](nil)
	var matchChoice *mygo.Signal[string]
	if !color {
		matchChoice = mygo.NewSignal([]string{"all", "any"}[boolCount(initView.MatchAny)])
	}

	type conditionSync struct {
		view int
		rev  int
	}
	mygo.Watch(func() conditionSync {
		return conditionSync{view: g.activeIndex(true), rev: g.t.viewVersion()}
	}, func(cur, _ conditionSync) {
		v := g.view()
		if matchChoice != nil {
			matchChoice.Set([]string{"all", "any"}[boolCount(v.MatchAny)])
		}
		if cur.view != lastView {
			lastView = cur.view
			palette.Set(nil)
			rows.Set(snapshot(v))
			return
		}
		n := v.conditionCount(color)
		list := rows.Peek()
		resized := len(list) != n
		if resized {
			if n == 0 {
				list = nil
			} else if n < len(list) {
				list = slices.Clone(list[:n])
			} else {
				prev := len(list)
				list = slices.Grow(slices.Clone(list), n-prev)
				for i := prev; i < n; i++ {
					list = append(list, newConditionRow(i, *v.condition(color, i), false))
				}
			}
		}
		for i, row := range list {
			c := *v.condition(color, i)
			if row.last == c {
				continue
			}
			row.last = c
			row.focus = false
			if row.field.Peek() != c.Field {
				row.field.Set(c.Field)
			} else {
				row.sync.Set(row.sync.Peek() + 1)
			}
		}
		if resized {
			palette.Set(nil)
			rows.Set(list)
		}
	})

	remove := func(row *conditionRow) {
		v := g.view()
		i := row.index.Peek()
		if i < 0 || i >= v.conditionCount(color) {
			return
		}
		if color {
			v.Colors = slices.Delete(v.Colors, i, i+1)
		} else {
			v.Filters = slices.Delete(v.Filters, i, i+1)
		}
		if palette.Peek() == row {
			palette.Set(nil)
		}
		cur := rows.Peek()
		if i < len(cur) {
			next := slices.Delete(slices.Clone(cur), i, i+1)
			for j := i; j < len(next); j++ {
				next[j].index.Set(j)
			}
			rows.Set(next)
		}
		g.t.viewChanged()
	}

	panelLabel(locale.ConditionsTitle(title))
	if !color {
		mygo.Show(func() bool { return len(rows.Get()) > 1 }, func() {
			panelRow(func() {
				panelLabel(locale.Match())
				ui.Select(matchChoice, []string{"all", "any"}, ui.FieldProps{OptionLabel: func(id string) string {
					if id == "any" {
						return locale.Any()
					}
					return locale.All()
				}, AriaLabel: locale.FilterLogic(), Size: ui.FieldSM}).Style(s.Width(82)).OnChange(func() {
					g.view().MatchAny = matchChoice.Peek() == "any"
					g.t.viewChanged()
				})
				panelLabel(locale.Condition())
			})
		})
	}
	hasRows := func() bool { return len(rows.Get()) > 0 }
	mygo.Show(hasRows, func() {
		win := g.c.Size()
		panelList(locale.ConditionsList(title)).Style(panelGap(), s.MaxHeight(func() float32 { return max(84, min(420, win.Get().Height-180)) })).Children(func() {
			mygo.For(rows, func(row *conditionRow) *conditionRow { return row }, func(row *conditionRow) {
				panelRow(func() {
					if color {
						g.conditionColor(row, palette)
					}
					g.conditionControls(title, color, row)
					ui.IconButton("x", "").Label(func() string {
						return locale.RemoveCondition(title, row.index.Get()+1)
					}).Style(s.Width(24), s.Height(24), s.AlignSelf(s.Center)).OnClick(func() { remove(row) })
				})
				if color {
					mygo.Show(func() bool { return palette.Get() == row }, func() {
						g.conditionPalette(row, palette)
					})
				}
			})
		})
	})
	panelRow(func() {
		g.toolButton(locale.NewCondition(title), "plus", locale.AddCondition(), false).OnClick(func() {
			if g.appendCondition(color, "", "") {
				v := g.view()
				cur := rows.Peek()
				i := v.conditionCount(color) - 1
				if i == len(cur) {
					row := newConditionRow(i, *v.condition(color, i), true)
					rows.Set(append(slices.Clone(cur), row))
				}
				g.t.viewChanged()
			}
		})
		if !color {
			mygo.Show(hasRows, func() {
				mygo.Box().Style(s.Grow(1))
				g.toolButton(locale.ClearFilters(), "x", locale.ClearFilters(), false).OnClick(func() {
					g.view().Filters = nil
					rows.Set(nil)
					g.t.viewChanged()
				})
			})
		}
	})
}

func (g *gridView) conditionColor(row *conditionRow, palette *mygo.Signal[*conditionRow]) {
	mygo.ButtonBase().Label(func() string { return locale.ChooseFill(row.index.Get() + 1) }).Style(s.Dynamic(func() s.Attr {
		geo := g.theme().Geo
		side := cmp.Or(geo.Popover.SmallHeight, geo.SmallHeight-1)
		return s.Of(s.Height(side), s.Width(side), s.Radius(geo.ResolvedMenu().RowRadius))
	}), s.NoShrink(true), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Cursor(s.CursorPointer), s.Background(func() s.Color {
		g.t.viewVersion()
		v, i := g.viewTracked(), row.index.Get()
		if i < 0 || i >= len(v.Colors) {
			return s.Transparent
		}
		return g.swatch(v.Colors[i].Color)
	})).OnClick(func() {
		if palette.Peek() == row {
			palette.Set(nil)
		} else {
			palette.Set(row)
		}
	})
}

func (g *gridView) conditionPalette(row *conditionRow, palette *mygo.Signal[*conditionRow]) {
	v := g.view()
	i := row.index.Peek()
	if i < 0 || i >= len(v.Colors) {
		return
	}
	selected := mygo.NewSignal(v.Colors[i].Color)
	mygo.Watch(func() int {
		g.t.viewVersion()
		v, idx := g.viewTracked(), row.index.Get()
		if idx < 0 || idx >= len(v.Colors) {
			return -1
		}
		return v.Colors[idx].Color
	}, func(slot, _ int) {
		if slot >= 0 {
			selected.Set(slot)
		}
	})
	panelRow(func() {
		for slot, label := range []string{locale.ColorBlue(), locale.ColorGreen(), locale.ColorYellow(), locale.ColorOrange(), locale.ColorRed(), locale.ColorPink(), locale.Purple(), locale.Cyan(), locale.SkyBlue(), locale.Gray()} {
			ui.Swatch(selected, slot, mygo.Untrack(func() s.Color { return g.swatch(slot) }), label).OnChange(func() {
				v := g.view()
				if idx := row.index.Peek(); idx >= 0 && idx < len(v.Colors) {
					v.Colors[idx].Color = slot
					g.t.viewChanged()
				}
				palette.Set(nil)
			})
		}
	})
}

func (g *gridView) conditionControls(title string, color bool, row *conditionRow) {
	cur := func() *Filter { return g.view().condition(color, row.index.Peek()) }
	mutate := func(fn func(*Filter)) {
		if r := cur(); r != nil {
			fn(r)
			row.last = *r
			g.t.viewChanged()
		}
	}
	width := float32(148)
	if color {
		width = 120
	}
	g.fieldPicker(locale.ConditionField(title), row.field, nil, func(id string) {
		if r := cur(); r != nil && r.Field != id {
			*r = g.conditionFor(id, r.Op)
			row.last = *r
			row.focus = false
			row.field.Set(id)
			g.t.viewChanged()
		}
	}).Style(s.Width(width), s.MinWidth(68))
	type valueKey struct {
		field string
		sync  int
	}
	mygo.DynamicOn(func() valueKey {
		return valueKey{field: row.field.Get(), sync: row.sync.Get()}
	}, func(valueKey) {
		g.conditionValues(title, cur, mutate, row)
	})
}

func (g *gridView) conditionValues(title string, cur func() *Filter, mutate func(func(*Filter)), row *conditionRow) {
	defer func() { row.focus = false }()
	r := cur()
	if r == nil {
		return
	}
	c := *r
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
			mutate(func(r *Filter) { r.Value = fmt.Sprint(value.Peek() == "true") })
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
		mutate(func(r *Filter) { r.Op = Operator(op.Peek()) })
	})
	mygo.Show(func() bool { return Operator(op.Get()) != Empty && Operator(op.Get()) != Filled }, func() {
		if f != nil && f.dateField() {
			g.dateCondition(title, cur, mutate, row.focusInput)
			return
		}
		r := cur()
		if r == nil {
			return
		}
		value := mygo.NewSignal(r.Value)
		update := func() {
			mutate(func(r *Filter) { r.Value = value.Peek() })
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
			row.focusInput(input)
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
