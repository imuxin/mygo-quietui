package database

import (
	"cmp"
	"slices"
	"strings"

	mygo "github.com/egoist/mygo/ui"
)

// Operator compares a field with a filter value. The zero value is Contains.
type Operator string

const (
	Contains Operator = "包含"
	Equals   Operator = "等于"
	NotEqual Operator = "不等于"
	Greater  Operator = "大于"
	Less     Operator = "小于"
	Empty    Operator = "为空"
	Filled   Operator = "不为空"
)

// Filter refers to a stable field ID. An empty Field searches all fields.
type Filter struct {
	Field string
	Op    Operator
	Value string
}

// View is a saved grid over the same records. Filters are combined with AND.
// Sort columns, Group, Hidden, Order, Widths and ColorField use field IDs.
// Frozen counts visible data columns in addition to the sticky number gutter.
type View struct {
	Name              string
	Filters           []Filter
	Sorts             []mygo.SortOrder
	Group, ColorField string
	Hidden, Order     []string
	Widths            map[string]float32
	Frozen            int
	RowHeight         float32
}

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
	return f.Op == Empty || f.Op == Filled || strings.TrimSpace(f.Value) != ""
}
func (f Filter) matches(field *Field, val any) bool {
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
	case Greater, Less:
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
		if f.Op == Greater {
			return order > 0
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
func (t *Table) compare(a, b *Record, f *Field) int {
	av, bv := t.value(a, f, nil), t.value(b, f, nil)
	if av == nil && bv == nil {
		return 0
	}
	if av == nil {
		return -1
	}
	if bv == nil {
		return 1
	}
	if f.numeric() || f.Kind == Formula {
		an, aok := number(av)
		bn, bok := number(bv)
		if aok && bok {
			return cmp.Compare(an, bn)
		}
	}
	if f.Kind == SingleSelect {
		return cmp.Compare(f.optionIndex(rawText(av)), f.optionIndex(rawText(bv)))
	}
	return strings.Compare(strings.ToLower(f.display(av)), strings.ToLower(f.display(bv)))
}

// rows is the visual order. Group headers have an empty record ID. Their keys
// occupy a separate namespace so an arbitrary record ID may equal a group name.
type viewRow struct {
	record        Record
	group         string
	count, number int
}

func (r viewRow) key() string {
	if r.record.ID == "" {
		return "group:" + r.group
	}
	return "row:" + r.record.ID
}
func (t *Table) rows(v *View, folded map[string]bool, search string) ([]viewRow, int) {
	rows := make([]Record, 0, len(t.Records))
	group := t.field(v.Group)
	for _, r := range t.Records {
		if !t.matches(&r, Filter{Value: search}) {
			continue
		}
		if slices.ContainsFunc(v.Filters, func(f Filter) bool { return !t.matches(&r, f) }) {
			continue
		}
		rows = append(rows, r)
	}
	slices.SortStableFunc(rows, func(a, b Record) int {
		if group != nil {
			if n := t.compare(&a, &b, group); n != 0 {
				return n
			}
		}
		for _, sort := range v.Sorts {
			if field := t.field(sort.Column); field != nil {
				n := t.compare(&a, &b, field)
				if sort.Descending {
					n = -n
				}
				if n != 0 {
					return n
				}
			}
		}
		return 0
	})
	out := make([]viewRow, 0, len(rows))
	header := -1
	for i, r := range rows {
		if group != nil {
			name := group.display(t.value(&r, group, nil))
			if header < 0 || out[header].group != name {
				header = len(out)
				out = append(out, viewRow{group: name})
			}
			out[header].count++
			if folded[name] {
				continue
			}
		}
		out = append(out, viewRow{record: r, number: i + 1})
	}
	return out, len(rows)
}
