package database

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// A schema edit keeps only the two column descriptions, display orders
// and cells that changed. Undo never needs to reload or copy every record.
type fieldLayout struct {
	fields []Field
	views  []View
}

func (t *Table) fieldLayout() fieldLayout {
	layout := fieldLayout{fields: slices.Clone(t.Fields), views: make([]View, len(t.Views))}
	for i, f := range layout.fields {
		layout.fields[i].Options = slices.Clone(f.Options)
	}
	for i, v := range t.Views {
		layout.views[i] = v.clone()
	}
	return layout
}
func (t *Table) applyLayout(layout fieldLayout) {
	t.schemaVersion++
	t.Fields = slices.Clone(layout.fields)
	t.Views = make([]View, len(layout.views))
	for i, v := range layout.views {
		t.Views[i] = v.clone()
	}
	// Seed native layout before invalidating the old grid. Otherwise a
	// newly mounted grid can write its previous order back during undo.
	for _, slot := range t.blocks {
		state := slot.state
		if state == nil || !slot.inUse || len(t.Views) == 0 {
			continue
		}
		v := t.Views[min(len(t.Views)-1, max(0, state.active.Peek()))].clone()
		state.layout.Set(mygo.TableLayout{Order: v.Order, Widths: v.Widths})
		state.sorts.Set(v.Sorts)
	}
	t.bumpView()
}

type fieldEdit struct {
	renames map[string]string
	view    int
	beside  string
	after   bool
}

func (t *Table) editField(beforeID string, next Field, copyFrom string) error {
	return t.editFieldAt(beforeID, next, copyFrom, fieldEdit{})
}
func (t *Table) editFieldAt(beforeID string, next Field, copyFrom string, place fieldEdit) error {
	old := t.field(beforeID)
	next.Name = strings.TrimSpace(next.Name)
	if next.Name == "" {
		return errors.New(locale.EnterAFieldName())
	}
	if old != nil {
		next.ID = old.key()
	} else {
		next.ID = t.freeFieldID(next.Name)
	}
	for i := range t.Fields {
		f := &t.Fields[i]
		if f != old && (strings.EqualFold(f.label(), next.Name) || f.key() == next.key()) {
			return errors.New(locale.AFieldWithThatNameAlreadyExists())
		}
	}
	if next.Default != "" && !(next.Kind == Date && next.Default == "now") {
		if _, err := next.clipboardValue(next.Default); err != nil {
			return fmt.Errorf("%s: %w", locale.DefaultValue(), err)
		}
	}
	if old != nil && old.Kind != next.Kind && old.readOnly() {
		return errors.New(locale.ReadOnlyFieldsCannotBeConverted())
	}
	if next.Kind == Link && next.Relation == nil {
		next.SelfRelation = true
		next.Relation = t
	}
	if next.Kind == Lookup {
		via := t.field(next.Via)
		if via == nil || via.Relation == nil || via.Relation.field(next.Target) == nil || next.Target == next.key() {
			return errors.New(locale.ChooseAValidRelationAndFieldToReference())
		}
	}
	if next.Kind == Formula && next.Compute == nil {
		var err error
		next.program, err = t.compileFormula(next.Expression, next.key())
		if err != nil {
			return err
		}
	}
	prior := t.fieldLayout()
	after := t.fieldLayout()
	if old != nil {
		index := slices.IndexFunc(after.fields, func(f Field) bool { return f.key() == beforeID })
		after.fields[index] = next
		if len(place.renames) > 0 {
			rename := func(c *Filter) {
				if name := place.renames[c.Value]; c.Field == beforeID && name != "" {
					c.Value = name
				}
			}
			for _, v := range after.views {
				for j := range v.Filters {
					rename(&v.Filters[j])
				}
				for j := range v.Colors {
					rename(&v.Colors[j].Filter)
					for k := range v.Colors[j].Additional {
						rename(&v.Colors[j].Additional[k])
					}
				}
			}
		}
		for j, dep := range after.fields {
			if !slices.Contains(dep.program.fields, beforeID) {
				continue
			}
			if !next.numeric() {
				return errors.New(locale.FieldReferenced(dep.label()))
			}
			after.fields[j].Expression = strings.ReplaceAll(dep.Expression, "["+old.label()+"]", "["+next.Name+"]")
		}
	} else {
		at := len(after.fields)
		if place.beside != "" && place.view >= 0 && place.view < len(after.views) {
			at = slices.IndexFunc(after.fields, func(f Field) bool { return f.key() == place.beside })
			if at < 0 {
				return errors.New(locale.FieldNotFound())
			}
			if place.after {
				at++
			}
			at = max(1, at)
			for i := range after.views {
				if i != place.view && copyFrom == "" {
					continue
				}
				v := &after.views[i]
				var order []string
				for _, f := range v.ordered(t, false) {
					order = append(order, f.key())
				}
				pos := slices.Index(order, place.beside) + boolCount(place.after)
				v.Order = slices.Insert(order, max(1, pos), next.ID)
			}
		}
		after.fields = slices.Insert(after.fields, at, next)
	}
	op := sheetChange{beforeLayout: &prior, afterLayout: &after}
	now := time.Now().Format(time.DateTime)
	for i, r := range t.Records {
		prev := r.Values[next.key()]
		var val any
		switch {
		case old != nil && old.Kind == next.Kind:
			if next.Kind == SingleSelect || next.Kind == MultiSelect || next.Kind == Person {
				value, changed := place.replaceOptions(prev)
				if _, err := next.parse(value); err != nil {
					return errors.New(locale.OptionInUse(i + 1))
				}
				if changed {
					op.cells = append(op.cells, cellChange{r.ID, next.key(), prev, value})
				}
			}
			continue
		case next.Kind == AutoNumber:
			val = float64(i + 1)
		case next.Kind == CreatedTime || next.Kind == ModifiedTime:
			val = now
		case next.readOnly():
		case copyFrom != "" && next.Kind != Note:
			val = r.Values[copyFrom]
		case old != nil && prev != nil:
			var err error
			val, err = next.clipboardValue(old.display(prev))
			if err != nil {
				return fmt.Errorf("%s: %w", locale.CannotConvert(i+1), err)
			}
		}
		if prev != nil || val != nil {
			op.cells = append(op.cells, cellChange{r.ID, next.key(), prev, val})
		}
	}
	t.commitChange(op)
	return nil
}

func (t *Table) duplicateField(key string) error {
	f := t.field(key)
	if f == nil {
		return errors.New(locale.FieldNotFound())
	}
	next := *f
	next.Options = slices.Clone(f.Options)
	next.Name = t.freeFieldName(locale.NewCopy(f.label()))
	return t.editFieldAt("", next, key, fieldEdit{beside: key, after: true})
}

func (t *Table) freeFieldName(base string) string {
	name := base
	for n := 2; slices.ContainsFunc(t.Fields, func(f Field) bool { return strings.EqualFold(name, f.label()) }); n++ {
		name = base + " " + strconv.Itoa(n)
	}
	return name
}

// A name can be reused after a rename. Keep the old column ID reserved
// so values and formulas cannot accidentally follow the reused label.
func (t *Table) freeFieldID(name string) string {
	id := name
	for i := 1; t.field(id) != nil; i++ {
		id = name + "-" + strconv.Itoa(i)
	}
	return id
}

func (t *Table) deleteFields(keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	remove := make(map[string]bool, len(keys))
	for _, key := range keys {
		if len(t.Fields) == 0 || key == t.Fields[0].key() {
			return errors.New(locale.ThePrimaryFieldCannotBeDeleted())
		}
		remove[key] = true
	}
	for _, f := range t.Fields {
		if remove[f.key()] {
			continue
		}
		if remove[f.Via] || f.Kind == Lookup && remove[f.Target] || slices.ContainsFunc(f.program.fields, func(id string) bool { return remove[id] }) {
			return errors.New(locale.FieldReferenced(f.label()))
		}
	}
	prior, after := t.fieldLayout(), t.fieldLayout()
	after.fields = slices.DeleteFunc(after.fields, func(f Field) bool { return remove[f.key()] })
	match := func(id string) bool { return remove[id] }
	orderMatch := func(o mygo.SortOrder) bool { return match(o.Column) }
	for i := range after.views {
		v := &after.views[i]
		for j, f := range v.ordered(t, true) {
			if j < prior.views[i].Frozen && match(f.key()) {
				v.Frozen--
			}
		}
		v.Hidden = slices.DeleteFunc(v.Hidden, match)
		v.Order = slices.DeleteFunc(v.Order, match)
		v.NoWrap = slices.DeleteFunc(v.NoWrap, match)
		v.Filters = slices.DeleteFunc(v.Filters, func(f Filter) bool { return match(f.Field) })
		v.Colors = slices.DeleteFunc(v.Colors, func(c ColorRule) bool {
			return match(c.Field) || slices.ContainsFunc(c.Additional, func(f Filter) bool { return match(f.Field) })
		})
		v.Sorts = slices.DeleteFunc(v.Sorts, orderMatch)
		if groups := v.groups(); slices.ContainsFunc(groups, orderMatch) {
			v.setGroups(slices.DeleteFunc(groups, orderMatch))
		}
		if match(v.ColorField) {
			v.ColorField = ""
		}
		for _, key := range keys {
			delete(v.Widths, key)
		}
	}
	op := sheetChange{beforeLayout: &prior, afterLayout: &after}
	for _, r := range t.Records {
		for _, key := range keys {
			if prev, exists := r.Values[key]; exists {
				op.cells = append(op.cells, cellChange{r.ID, key, prev, nil})
			}
		}
	}
	t.commitChange(op)
	return nil
}

func (g *gridView) fieldExtras(form *fieldForm) {
	mygo.DynamicOn(form.kind.Get, func(k Kind) {
		switch k {
		case SingleSelect, MultiSelect, Person:
			g.optionRows(form, k == Person)
		case Date, CreatedTime, ModifiedTime:
			panelLabel(locale.DateFormat())
			ui.Select(form.dateFormat, dateExamples(), ui.FieldProps{AriaLabel: locale.DateFormat()})
			ui.Switch(form.showTime, locale.IncludeTime())
		case AutoNumber:
			panelLabel(locale.Prefix())
			ui.Field(form.prefix, ui.FieldProps{AriaLabel: locale.Prefix(), Placeholder: locale.EnterAPrefix()})
		case Currency:
			panelLabel(locale.CurrencySymbol())
			ui.Select(form.currency, []string{"¥", "$", "€", "£", "₩"}, ui.FieldProps{AriaLabel: locale.CurrencySymbol()})
		case Number:
			panelLabel(locale.NumberFormat())
			ui.Select(form.format, []string{"general", "thousands", "percent"}, ui.FieldProps{OptionLabel: func(v string) string {
				switch v {
				case "percent":
					return locale.Percent()
				case "thousands":
					return locale.ThousandsSeparator()
				default:
					return locale.Regular()
				}
			}, AriaLabel: locale.NumberFormat()})
		case Rating:
			ui.Select(form.stars, []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}, ui.FieldProps{AriaLabel: locale.MaximumRating()})
		case Formula:
			ui.Field(form.expression, ui.FieldProps{AriaLabel: locale.FormulaExpression(), Placeholder: locale.QuantityUnitPrice()})
			mygo.Text(locale.FormulaHint())
		case Link:
			mygo.Text(locale.LinkToOtherRecordsInThisTable())
		case Lookup:
			var links []string
			for _, f := range g.t.Fields {
				if f.Kind == Link && f.Relation != nil {
					links = append(links, f.label())
				}
			}
			ui.Select(form.via, links, ui.FieldProps{AriaLabel: locale.LinkField(), Placeholder: locale.ChooseRelation()}).OnChange(func() { form.target.Set("") })
			mygo.DynamicOn(form.via.Get, func(link string) {
				var targets []string
				for _, f := range g.t.Fields {
					if f.label() == link && f.Relation != nil {
						for _, other := range f.Relation.Fields {
							if other.Kind != Lookup {
								targets = append(targets, other.label())
							}
						}
					}
				}
				ui.Select(form.target, targets, ui.FieldProps{AriaLabel: locale.ReferencedField(), Placeholder: locale.ChooseReferencedField()})
			})
		}
		if k == Number || k == Currency || k == Progress {
			panelLabel(locale.DecimalPlaces())
			choices := []string{locale.Automatic(), "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12"}
			if k == Currency {
				choices = slices.Insert(choices[:5], 1, "0")
			} else if k == Progress {
				choices = []string{locale.Automatic(), "0", "1", "2"}
			}
			ui.Select(form.precision, choices, ui.FieldProps{AriaLabel: locale.DecimalPlaces()})
		}
		switch k {
		case Date:
			panelLabel(locale.DefaultValue())
			ui.Switch(form.now, locale.DefaultToTheCreationDate())
			mygo.Show(func() bool { return !form.now.Get() }, func() {
				ui.Field(form.initial, ui.FieldProps{AriaLabel: locale.DefaultValue(), Placeholder: "YYYY-MM-DD"}).OnSubmit(func() { g.saveField(form) })
			})
		case Text, URL, Email, Phone, Location, Barcode, Number, Currency:
			panelLabel(locale.DefaultValue())
			ui.Field(form.initial, ui.FieldProps{AriaLabel: locale.DefaultValue(), Placeholder: locale.DefaultValueHint()}).OnSubmit(func() { g.saveField(form) })
		case Checkbox:
			sig := mygo.NewSignal(checked(form.initial.Peek()))
			ui.Switch(sig, locale.CheckedByDefault()).OnChange(func() { form.initial.Set(strconv.FormatBool(sig.Peek())) })
		}

	})
}
