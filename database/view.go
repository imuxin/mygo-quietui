package database

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	mygo "github.com/egoist/mygo/ui"
)

// Operator compares a field with a filter value. The zero value is Contains.
type Operator string

const (
	Contains     Operator = "包含"
	NotContains  Operator = "不包含"
	GreaterEqual Operator = "大于等于"
	LessEqual    Operator = "小于等于"
	Before       Operator = "早于"
	After        Operator = "晚于"
	Equals       Operator = "等于"
	NotEqual     Operator = "不等于"
	Greater      Operator = "大于"
	Less         Operator = "小于"
	Empty        Operator = "为空"
	Filled       Operator = "不为空"
)

// Filter refers to a stable field ID. An empty Field searches all fields.
type Filter struct {
	Field string
	Op    Operator
	Value string
	Date  string `json:",omitempty"`
}

// ColorRule uses the same condition semantics as filtering. The first
// matching rule supplies a color from the ten light tag colors.
type ColorRule struct {
	Filter
	Additional []Filter `json:",omitempty"`
	MatchAny   bool     `json:",omitempty"`
	Color      int
}

// View is a saved grid over the same records. Filters use AND by default and OR when MatchAny is set.
// Sort columns, Group, Hidden, Order, Widths and ColorField use field IDs.
// Frozen counts visible data columns in addition to the sticky number gutter.
type View struct {
	// ScrollHeader opts out of the default pinned field header.
	ScrollHeader      bool             `json:",omitempty"`
	MatchAny          bool             `json:",omitempty"`
	Groups            []mygo.SortOrder `json:",omitempty"`
	Folded            map[string]bool  `json:",omitempty"`
	NoWrap            []string         `json:",omitempty"`
	Colors            []ColorRule      `json:",omitempty"`
	FitRows           bool             `json:",omitempty"`
	Name              string
	Filters           []Filter
	Sorts             []mygo.SortOrder
	Group, ColorField string
	Hidden, Order     []string
	Widths            map[string]float32
	Frozen            int
	RowHeight         float32
}

// Group remains the single-field wire format used by older notebooks.
func (v *View) groups() []mygo.SortOrder {
	if len(v.Groups) > 0 {
		return v.Groups
	}
	if v.Group != "" {
		return []mygo.SortOrder{{Column: v.Group}}
	}
	return nil
}
func (v *View) setGroups(groups []mygo.SortOrder) {
	v.Groups = groups
	v.Group = ""
	if len(groups) > 0 {
		v.Group = groups[0].Column
	}
	v.Folded = nil
}
func (v *View) wraps(key string) bool { return !slices.Contains(v.NoWrap, key) }

func (v View) ordered(t *Table, visible bool) []*Field {
	fields := make([]*Field, 0, len(t.Fields))
	seen := map[string]bool{}
	add := func(f *Field) {
		if f == nil || f.key() == "" || seen[f.key()] {
			return
		}
		seen[f.key()] = true
		if !visible || !slices.Contains(v.Hidden, f.key()) || f == &t.Fields[0] {
			fields = append(fields, f)
		}
	}
	if len(t.Fields) > 0 {
		add(&t.Fields[0])
	}
	for _, id := range v.Order {
		add(t.field(id))
	}
	for i := range t.Fields {
		add(&t.Fields[i])
	}
	return fields
}
func (v *View) showField(id string, show bool) {
	v.Hidden = slices.DeleteFunc(v.Hidden, func(s string) bool { return s == id })
	if !show {
		v.Hidden = append(v.Hidden, id)
	}
}
func (f Filter) active() bool {
	return f.Op == Empty || f.Op == Filled || f.Date != "" && f.Date != "exact" || strings.TrimSpace(f.Value) != ""
}
func (f Filter) matches(field *Field, val any) bool {
	if field.Kind == Checkbox && (f.Op == Equals || f.Op == NotEqual) {
		return (checked(val) == checked(f.Value)) != (f.Op == NotEqual)
	}
	if field.dateField() && (f.Op == Equals || f.Op == NotEqual || f.Op == Before || f.Op == After) {
		return f.matchesDate(rawText(val))
	}
	cell := strings.ToLower(field.display(val))
	find := strings.ToLower(strings.TrimSpace(f.Value))
	switch f.Op {
	case Empty:
		return cell == ""
	case Filled:
		return cell != ""
	case Equals, NotEqual:
		equal := cell == find
		if ns := names(val); len(ns) > 1 {
			equal = slices.ContainsFunc(ns, func(n string) bool { return strings.EqualFold(n, find) })
		}
		if field.numeric() {
			if parsed, err := field.parse(f.Value); err == nil {
				a, ok := number(val)
				b, bok := number(parsed)
				equal = ok && bok && a == b
			}
		}
		if f.Op == NotEqual {
			return !equal
		}
		return equal
	case NotContains:
		return !strings.Contains(cell, find)
	case Greater, Less, GreaterEqual, LessEqual, Before, After:
		order := strings.Compare(cell, find)
		if field.numeric() || field.Kind == Formula {
			a, ok := number(val)
			parsed, err := field.parse(f.Value)
			b, bok := number(parsed)
			if !ok || !bok || err != nil {
				return false
			}
			order = cmp.Compare(a, b)
		}
		switch f.Op {
		case Greater, After:
			return order > 0
		case LessEqual:
			return order <= 0
		case GreaterEqual:
			return order >= 0
		}
		return order < 0
	default:
		return strings.Contains(cell, find)
	}
}
func (t *Table) matches(r *Record, f Filter) bool {
	if !f.active() {
		return true
	}
	if field := t.field(f.Field); field != nil {
		return f.matches(field, t.value(r, field, nil))
	}
	if f.Field != "" {
		return false
	}
	for i := range t.Fields {
		field := &t.Fields[i]
		if f.matches(field, t.value(r, field, nil)) {
			return true
		}
	}
	return false
}
func (t *Table) compare(a, b *Record, key orderKey) int {
	f := key.field
	av, bv := t.value(a, f, nil), t.value(b, f, nil)
	if f.Kind == Checkbox {
		av, bv = checked(av), checked(bv)
	}
	// A blank cell (including imported empty strings) is the last group in
	// either direction. Avoid evaluating computed columns again for DESC.
	if av == nil || bv == nil || av == "" || bv == "" {
		return cmp.Compare(boolCount(f.display(av) == ""), boolCount(f.display(bv) == ""))
	}
	if key.desc {
		av, bv = bv, av
	}
	if f.Kind == Checkbox {
		return cmp.Compare(boolCount(av.(bool)), boolCount(bv.(bool)))
	}
	if f.numeric() || f.Kind == Formula {
		an, aok := number(av)
		bn, bok := number(bv)
		if aok && bok {
			if n := cmp.Compare(an, bn); n != 0 {
				return n
			}
		}
	}
	if f.Kind == SingleSelect {
		if n := cmp.Compare(f.optionIndex(rawText(av)), f.optionIndex(rawText(bv))); n != 0 {
			return n
		}
	}
	return naturalCompare(f.display(av), f.display(bv))
}

// GroupPath encodes nested group labels for View.Folded. Byte lengths
// distinguish a blank label and arbitrary user text containing separators.
func GroupPath(labels ...string) string {
	var path strings.Builder
	for _, label := range labels {
		path.WriteString(strconv.Itoa(len(label)))
		path.WriteByte(':')
		path.WriteString(label)
	}
	return path.String()
}

// rows is the visual order. Group headers have an empty record ID. Their keys
// occupy a separate namespace so an arbitrary record ID may equal a group name.
type viewRow struct {
	record               Record
	group, path, sample  string
	depth, count, number int
}

func (r viewRow) key() string {
	if r.record.ID == "" {
		return "group:" + r.path
	}
	return "row:" + r.record.ID
}
func (t *Table) matchesFilters(row *Record, v *View) bool {
	active := false
	for _, f := range v.Filters {
		if !f.active() {
			continue
		}
		active = true
		if t.matches(row, f) == v.MatchAny {
			return v.MatchAny
		}
	}
	return !active || !v.MatchAny
}

// Compare numeric runs by length before their digits. This also handles IDs
// too large for machine integers, without rounding or stripping their text.
func naturalCompare(a, b string) int {
	x, y := strings.ToLower(a), strings.ToLower(b)
	digit := func(c byte) bool { return c >= '0' && c <= '9' }
	take := func(s string) (string, string) {
		i := 0
		for i < len(s) && digit(s[i]) {
			i++
		}
		return strings.TrimLeft(s[:i], "0"), s[i:]
	}
	for len(x) > 0 && len(y) > 0 {
		if digit(x[0]) && digit(y[0]) {
			var u, v string
			u, x = take(x)
			v, y = take(y)
			if len(u) != len(v) {
				return cmp.Compare(len(u), len(v))
			}
			if u != v {
				return strings.Compare(u, v)
			}
		} else if x[0] != y[0] {
			return cmp.Compare(x[0], y[0])
		} else {
			x, y = x[1:], y[1:]
		}
	}
	if len(x) != len(y) {
		return cmp.Compare(len(x), len(y))
	}
	return strings.Compare(a, b)
}

type orderKey struct {
	field *Field
	desc  bool
}

func (t *Table) orderKeys(orders []mygo.SortOrder) []orderKey {
	var keys []orderKey
	for _, o := range orders {
		if f := t.field(o.Column); f != nil {
			keys = append(keys, orderKey{f, o.Descending})
		}
	}
	return keys
}

func (t *Table) rows(v *View, search string) ([]viewRow, int) {
	records := make([]Record, 0, len(t.Records))
	for _, r := range t.Records {
		if (search == "" || t.matches(&r, Filter{Value: search})) && t.matchesFilters(&r, v) {
			records = append(records, r)
		}
	}
	groups := t.orderKeys(v.groups())
	order := append(slices.Clone(groups), t.orderKeys(v.Sorts)...)
	if len(order) > 0 {
		slices.SortStableFunc(records, func(a, b Record) int {
			for _, key := range order {
				if n := t.compare(&a, &b, key); n != 0 {
					return n
				}
			}
			return 0
		})
	}
	out := make([]viewRow, 0, len(records))
	var visit func(int, int, int, string)
	visit = func(first, last, depth int, parent string) {
		if depth == len(groups) {
			for i := first; i < last; i++ {
				out = append(out, viewRow{record: records[i], number: i + 1})
			}
			return
		}
		f := groups[depth].field
		name := func(i int) string {
			val := t.value(&records[i], f, nil)
			return f.display(val)
		}
		for i := first; i < last; {
			label := name(i)
			end := i + 1
			for end < last && name(end) == label {
				end++
			}
			path := parent + GroupPath(label)
			out = append(out, viewRow{group: label, path: path, sample: records[i].ID, depth: depth, count: end - i})
			if !v.Folded[path] {
				visit(i, end, depth+1, path)
			}
			i = end
		}
	}
	visit(0, len(records), 0, "")
	return out, len(records)
}
