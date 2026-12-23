package database

import (
	"fmt"
	"github.com/imuxin/mygo-quietui/ui/locale"
	"maps"
	"slices"
	"strconv"
	"time"
)

// A cell change stores only touched values, not the entire sheet. Record
// insertion and removal also preserve the original manual position.
type cellChange struct {
	row, field    string
	before, after any
}
type recordChange struct {
	at     int
	record Record
}
type sheetChange struct {
	beforeLayout, afterLayout *fieldLayout
	cells                     []cellChange
	added, removed            []recordChange
}
type sheetHistory struct{ past, future []sheetChange }

func (t *Table) remember(change sheetChange) {
	t.history.future = nil
	if len(t.history.past) >= 100 {
		t.history.past = slices.Delete(t.history.past, 0, 1)
	}
	t.history.past = append(t.history.past, change)
}

// Undo and Redo replay committed data edits. A rectangular paste, deletion
// or fill has a single history entry even when it also added records.
func (t *Table) Undo() bool { return t.replay(false) }
func (t *Table) Redo() bool { return t.replay(true) }
func (t *Table) replay(redo bool) bool {
	from, to := &t.history.past, &t.history.future
	if redo {
		from, to = to, from
	}
	if len(*from) == 0 {
		return false
	}
	i := len(*from) - 1
	op := (*from)[i]
	*from = slices.Delete(*from, i, i+1)
	*to = append(*to, op)
	t.applyChange(op, redo)
	return true
}

func (t *Table) commitChange(op sheetChange) {
	if op.beforeLayout == nil && len(op.cells)+len(op.added)+len(op.removed) == 0 {
		return
	}
	t.remember(op)
	t.applyChange(op, true)
}
func (t *Table) applyChange(op sheetChange, forward bool) {
	if op.beforeLayout != nil {
		if forward {
			t.applyLayout(*op.afterLayout)
		} else {
			t.applyLayout(*op.beforeLayout)
		}
	}
	removed, added := op.removed, op.added
	if !forward {
		removed, added = added, removed
	}
	if len(removed) > 0 {
		ids := make(map[string]bool, len(removed))
		for _, r := range removed {
			ids[r.record.ID] = true
		}
		t.Records = slices.DeleteFunc(t.Records, func(r Record) bool { return ids[r.ID] })
	}
	for _, r := range added {
		t.Records = slices.Insert(t.Records, min(r.at, len(t.Records)), r.record)
	}
	schema := op.beforeLayout != nil || len(added)+len(removed) > 0
	var index map[string]*Record
	if len(op.cells) > 4 {
		index = make(map[string]*Record, len(t.Records))
		for i := range t.Records {
			index[t.Records[i].ID] = &t.Records[i]
		}
	}
	for _, cell := range op.cells {
		r := index[cell.row]
		if index == nil {
			r = t.record(cell.row)
		}
		if r == nil {
			continue
		}
		if r.Values == nil {
			r.Values = make(map[string]any)
		}
		value := cell.before
		if forward {
			value = cell.after
		}
		if value == nil {
			delete(r.Values, cell.field)
		} else {
			r.Values[cell.field] = value
		}
		t.bumpCell(cell.row, cell.field)
		schema = schema || t.fieldAffectsRows(cell.field)
	}
	if schema {
		t.bumpStruct()
	}
	t.bumpData()
	if t.OnChange != nil {
		t.OnChange()
	}
}

func (t *Table) editRecords(records []*Record, fields []*Field, rows [][]string) error {
	if len(rows) == 0 || len(fields) == 0 {
		return nil
	}
	op := sheetChange{}
	now := time.Now().Format(time.DateTime)
	// Validation happens before mutating any row, even across sorted views.
	next := make(map[string]float64)
	var ids map[string]bool
	if len(rows) > len(records) {
		ids = make(map[string]bool, len(t.Records))
		for _, r := range t.Records {
			ids[r.ID] = true
		}
		for _, f := range t.Fields {
			if f.Kind == AutoNumber {
				for _, r := range t.Records {
					next[f.key()] = max(next[f.key()], r.Number(f.key()))
				}
			}
		}
	}
	for i, line := range rows {
		var r *Record
		if i < len(records) {
			r = records[i]
		} else {
			var id string
			for {
				t.nextID++
				id = "record-" + strconv.Itoa(t.nextID)
				if !ids[id] {
					break
				}
			}
			r = &Record{ID: id, Values: map[string]any{}}
			for _, f := range t.Fields {
				switch f.Kind {
				case AutoNumber:
					next[f.key()]++
					r.Values[f.key()] = next[f.key()]
				case CreatedTime, ModifiedTime:
					r.Values[f.key()] = now
				}
			}
			op.added = append(op.added, recordChange{len(t.Records) + len(op.added), *r})
		}
		count := len(op.cells)
		for j, raw := range line {
			if j >= len(fields) {
				break
			}
			f := fields[j]
			if f.readOnly() {
				continue
			}
			value, err := f.clipboardValue(raw)
			if err != nil {
				return fmt.Errorf("%s: %w", locale.RowField(i+1, f.label()), err)
			}
			op.cells = append(op.cells, cellChange{r.ID, f.key(), r.Values[f.key()], value})
		}
		if len(op.cells) != count {
			for _, f := range t.Fields {
				if f.Kind == ModifiedTime {
					op.cells = append(op.cells, cellChange{r.ID, f.key(), r.Values[f.key()], now})
				}
			}
		}
	}
	t.commitChange(op)
	return nil
}

// RemoveRecords keeps all other records in their original manual order.
func (t *Table) RemoveRecords(ids ...string) {
	pick := make(map[string]bool, len(ids))
	for _, id := range ids {
		pick[id] = true
	}
	var op sheetChange
	for i, r := range t.Records {
		if pick[r.ID] {
			op.removed = append(op.removed, recordChange{i, r})
		}
	}
	t.commitChange(op)
}

// DuplicateRecord copies writable values and issues fresh system fields.
func (t *Table) DuplicateRecord(id string) string {
	return t.duplicateRecords([]string{id})
}
func (t *Table) duplicateRecords(ids []string) string {
	pick := make(map[string]bool, len(ids))
	for _, id := range ids {
		pick[id] = true
	}
	var op sheetChange
	for i, r := range t.Records {
		if !pick[r.ID] {
			continue
		}
		values := maps.Clone(r.Values)
		for _, f := range t.Fields {
			if f.readOnly() {
				delete(values, f.key())
			}
		}
		offset := len(op.added)
		op.added = append(op.added, recordChange{i + 1 + offset, t.makeRecord(values, offset)})
	}
	if len(op.added) == 0 {
		return ""
	}
	t.commitChange(op)
	return op.added[0].record.ID
}
