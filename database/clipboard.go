package database

import (
	"errors"
	"slices"
	"strings"

	"github.com/imuxin/mygo-quietui/ui"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

func (f Field) clipboardValue(text string) (any, error) {
	if text == "" {
		return nil, nil
	}
	switch f.Kind {
	case MultiSelect, Person, Link:
		names := strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune("、,，", r) })
		for i, name := range names {
			names[i] = strings.TrimSpace(name)
			if f.Kind == Link && f.Relation != nil {
				for _, r := range f.Relation.Records {
					if f.Relation.title(&r) == names[i] {
						names[i] = r.ID
						break
					}
				}
			}
		}
		return f.parse(names)
	}
	return f.parse(text)
}

// PasteTSV takes visible record and field IDs starting at the destination,
// in display order. It never writes hidden fields or a group header.
func (t *Table) PasteTSV(recordIDs, fieldIDs []string, text string) error {
	var records []*Record
	index := map[string]*Record{}
	for i := range t.Records {
		index[t.Records[i].ID] = &t.Records[i]
	}
	for _, id := range recordIDs {
		if index[id] == nil {
			return errors.New(locale.MissingRecord(id))
		}
		records = append(records, index[id])
	}
	var fields []*Field
	for _, id := range fieldIDs {
		f := t.field(id)
		if f == nil {
			return errors.New(locale.MissingField(id))
		}
		fields = append(fields, f)
	}
	rows, err := ui.ParseGridText(text)
	if err != nil {
		return err
	}
	return t.editRecords(records, fields, rows)
}
func (t *Table) fillValue(records []*Record, fields []*Field, value string) error {
	line := make([]string, len(fields))
	for i := range line {
		line[i] = value
	}
	rows := make([][]string, len(records))
	for i := range rows {
		rows[i] = line
	}
	return t.editRecords(records, fields, rows)
}

func (g *gridView) paste(table *mygo.TableElement[sheetRow, string]) {
	selected, fields := g.selectedRecordsAndFields(table)
	if len(selected) == 0 || len(fields) == 0 {
		return
	}
	source := g.c.Clipboard().Text()
	values, err := ui.ParseGridText(source)
	if err != nil {
		g.c.Toast(err.Error())
		return
	}
	if len(values) == 0 {
		return
	}
	if len(values) == 1 && len(values[0]) == 1 {
		err = g.t.fillValue(selected, fields, values[0][0])
	} else {
		visible := g.visibleFields()
		start := slices.Index(visible, fields[0])
		if start < 0 {
			return
		}
		rows, _ := g.currentRows()
		index := make(map[string]*Record, len(g.t.Records))
		for i := range g.t.Records {
			index[g.t.Records[i].ID] = &g.t.Records[i]
		}
		var dest []*Record
		for _, row := range rows {
			if row.record.ID == "" {
				continue
			}
			if len(dest) > 0 || row.record.ID == selected[0].ID {
				dest = append(dest, index[row.record.ID])
			}
			if len(dest) == len(values) {
				break
			}
		}
		err = g.t.editRecords(dest, visible[start:], values)
	}
	if err != nil {
		g.c.Toast(err.Error())
	}
}
func (g *gridView) selectAll() {
	rows, _ := g.currentRows()
	var ids []string
	for _, row := range rows {
		if row.record.ID != "" {
			ids = append(ids, row.key())
		}
	}
	if len(ids) == 0 {
		return
	}
	g.s.selection.Replace(ids...)
	g.s.cursor.Set(ids[0])
	g.s.cells.Set(mygo.ColumnRange{All: true})
}
