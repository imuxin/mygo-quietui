// Package database renders editable Quiet data tables as native MyGo elements.
// Tables can be shared by document blocks and standalone views on the UI thread.
package database

import (
	"errors"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"weak"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Kind uses the type names stored in Quiet's _fields table.
type Kind string

const (
	Text         Kind = "text"
	Number       Kind = "number"
	Currency     Kind = "currency"
	Progress     Kind = "progress"
	Rating       Kind = "rating"
	Date         Kind = "date"
	SingleSelect Kind = "single_select"
	MultiSelect  Kind = "multi_select"
	Person       Kind = "person"
	Checkbox     Kind = "checkbox"
	URL          Kind = "url"
	Email        Kind = "email"
	Phone        Kind = "phone"
	Location     Kind = "location"
	Barcode      Kind = "barcode"
	Attachment   Kind = "attachment"
	Note         Kind = "note"
	Link         Kind = "link"
	Formula      Kind = "formula"
	Lookup       Kind = "lookup"
	AutoNumber   Kind = "auto_number"
	CreatedTime  Kind = "created_time"
	ModifiedTime Kind = "modified_time"
)

// Option is one named choice in Quiet's 20-slot chip palette.
type Option struct {
	Name  string
	Color int
}

// File is an attachment reference. The host owns its contents.
type File struct{ Name, Path string }

// Page is a note reference with an optional editable in-memory body.
type Page struct{ Title, Path, Body string }

// Field describes a column. ID defaults to Name. Number styles include percent
// and thousands. Progress and percent values range from 0 to 1. A Formula may
// compute a value from the record, or show the result supplied in Values.
// Link targets a Table by record ID. Lookup follows Via (a Link field in this
// table) and reads Target (a field ID in the linked table).
type Field struct {
	Prefix           string `json:",omitempty"`
	DateFormat       string `json:",omitempty"`
	ShowTime         bool   `json:",omitempty"`
	Default          string `json:",omitempty"`
	Expression       string `json:",omitempty"`
	SelfRelation     bool   `json:",omitempty"`
	program          formulaProgram
	ID, Name         string
	Kind             Kind
	Options          []Option
	Style, Currency  string
	Precision, Stars int
	Compute          func(Record) any `json:"-"`
	Relation         *Table           `json:"-"`
	Via, Target      string
}

func (f Field) key() string {
	if f.ID != "" {
		return f.ID
	}
	return f.Name
}
func (f Field) label() string {
	if f.Name != "" {
		return f.Name
	}
	return f.ID
}
func (f Field) readOnly() bool {
	switch f.Kind {
	case Formula, Lookup, AutoNumber, CreatedTime, ModifiedTime:
		return true
	}
	return false
}
func (f Field) numeric() bool {
	switch f.Kind {
	case Number, Currency, Progress, Rating, AutoNumber:
		return true
	}
	return false
}
func (f Field) stars() int {
	if f.Stars < 1 {
		return 5
	}
	return min(f.Stars, 10)
}

// Record values are indexed by field ID. Use strings for text and ISO dates,
// numbers for numeric fields, bool for checkboxes, []string for multiple
// choices, people and linked IDs, []File for attachments, and Page for a note.
// Missing entries are empty cells. An omitted record ID is assigned on display.
type Record struct {
	ID     string
	Values map[string]any
}

// Number reads a numeric cell for a Go formula, treating an empty cell as zero.
func (r Record) Number(field string) float64 { n, _ := number(r.Values[field]); return n }

type blockSlot struct {
	ctx   weak.Pointer[mygo.Context]
	state *blockState
	inUse bool
}

type cellKey struct {
	record, field string
}

// Table owns the shared schema, records and saved grid configurations. Their
// slice order is the initial field, manual record, and view order, respectively.
// The first field is the primary field. OnChange runs after a data mutation.
type Table struct {
	schemaVersion int
	history       sheetHistory
	Name          string
	Fields        []Field
	Records       []Record
	Views         []View
	OnChange      func() `json:"-"`
	OnViewChange  func() `json:"-"`
	nextID        int
	dataRev       *mygo.Signal[int]
	structRev     *mygo.Signal[int]
	viewRev       *mygo.Signal[int]
	cellRevs      map[cellKey]*mygo.Signal[int]
	blocks        []blockSlot
}

func (t *Table) field(key string) *Field {
	if t != nil && key != "" {
		for i := range t.Fields {
			if t.Fields[i].key() == key {
				return &t.Fields[i]
			}
		}
	}
	return nil
}
func (t *Table) record(id string) *Record {
	if t != nil && id != "" {
		for i := range t.Records {
			if t.Records[i].ID == id {
				return &t.Records[i]
			}
		}
	}
	return nil
}
func (t *Table) newID() string {
	for {
		t.nextID++
		id := "record-" + strconv.Itoa(t.nextID)
		if t.record(id) == nil {
			return id
		}
	}
}
func (t *Table) prepare() {
	for i := range t.Fields {
		f := &t.Fields[i]
		if f.SelfRelation {
			f.Relation = t
		}
		if f.Kind == Formula && f.Expression != "" && f.program.eval == nil {
			f.program, _ = t.compileFormula(f.Expression, f.key())
		}
	}
	seen := make(map[string]bool, len(t.Records))
	for i := range t.Records {
		id := t.Records[i].ID
		if id == "" || seen[id] {
			id = t.newID()
			t.Records[i].ID = id
		}
		seen[id] = true
	}
	if len(t.Views) == 0 {
		t.Views = []View{{Name: locale.AllItems()}}
	}
}
func (t *Table) dataSig() *mygo.Signal[int] {
	if t.dataRev == nil {
		t.dataRev = mygo.NewSignal(0).OwnedWrite()
	}
	return t.dataRev
}
func (t *Table) structSig() *mygo.Signal[int] {
	if t.structRev == nil {
		t.structRev = mygo.NewSignal(0).OwnedWrite()
	}
	return t.structRev
}
func (t *Table) viewSig() *mygo.Signal[int] {
	if t.viewRev == nil {
		t.viewRev = mygo.NewSignal(0).OwnedWrite()
	}
	return t.viewRev
}
func (t *Table) cellSig(record, field string) *mygo.Signal[int] {
	if t.cellRevs == nil {
		t.cellRevs = make(map[cellKey]*mygo.Signal[int])
	}
	k := cellKey{record, field}
	sig, ok := t.cellRevs[k]
	if !ok {
		sig = mygo.NewSignal(0).OwnedWrite()
		t.cellRevs[k] = sig
	}
	return sig
}
func (t *Table) cellValueVersion(record string, f *Field) int {
	if t == nil || f == nil {
		return 0
	}
	switch f.Kind {
	case Formula, Lookup:
		return t.dataVersion()
	case Link:
		v := t.cellSig(record, f.key()).Get()
		if f.Relation == t {
			return t.dataVersion()
		}
		if f.Relation != nil && f.Relation != t {
			v += f.Relation.dataVersion()
		}
		return v
	default:
		return t.cellSig(record, f.key()).Get()
	}
}
func (t *Table) bumpCell(record, field string) {
	if t == nil || t.cellRevs == nil {
		return
	}
	if sig := t.cellRevs[cellKey{record, field}]; sig != nil {
		sig.Set(sig.Peek() + 1)
	}
}
func (t *Table) structVersion() int {
	if t == nil {
		return 0
	}
	return t.structSig().Get()
}
func (t *Table) bumpStruct() {
	if t != nil && t.structRev != nil {
		t.structRev.Set(t.structRev.Peek() + 1)
	}
}
func (t *Table) fieldAffectsRows(field string) bool {
	if len(t.Fields) > 0 && field == t.Fields[0].key() {
		return true
	}
	for i := range t.Fields {
		if t.Fields[i].Kind == Formula || t.Fields[i].Kind == Lookup {
			return true
		}
	}
	for i := range t.Views {
		v := &t.Views[i]
		if v.Group == field || v.ColorField == field || v.FitRows || slices.ContainsFunc(v.Groups, func(k mygo.SortOrder) bool { return k.Column == field }) {
			return true
		}
		for _, flt := range v.Filters {
			if flt.Field == field {
				return true
			}
		}
		for _, srt := range v.Sorts {
			if srt.Column == field {
				return true
			}
		}
	}
	return false
}
func (t *Table) dataVersion() int {
	return t.dataVersionSeen(nil)
}
func (t *Table) dataVersionSeen(seen []*Table) int {
	if t == nil || slices.Contains(seen, t) {
		return 0
	}
	seen = append(seen, t)
	v := t.dataSig().Get()
	for i := range t.Fields {
		if rel := t.Fields[i].Relation; rel != nil && rel != t {
			v += rel.dataVersionSeen(seen)
		}
	}
	return v
}
func (t *Table) viewVersion() int {
	if t == nil {
		return 0
	}
	return t.viewSig().Get()
}
func (t *Table) bumpData() {
	if t != nil && t.dataRev != nil {
		t.dataRev.Set(t.dataRev.Peek() + 1)
	}
}
func (t *Table) bumpView() {
	if t != nil && t.viewRev != nil {
		t.viewRev.Set(t.viewRev.Peek() + 1)
	}
}
func (t *Table) changed() {
	t.bumpStruct()
	t.bumpData()
	if t.OnChange != nil {
		t.OnChange()
	}
}
func (t *Table) viewChanged() {
	if t.OnViewChange != nil {
		t.OnViewChange()
	}
	t.bumpView()
}
func (t *Table) acquireState(ctx *mygo.Context, initialView string) *blockState {
	t.pruneBlocks()
	for i := range t.blocks {
		if !t.blocks[i].inUse && t.blocks[i].ctx.Value() == ctx {
			t.blocks[i].inUse = true
			return t.blocks[i].state
		}
	}
	st := newBlockState(t, initialView)
	t.blocks = append(t.blocks, blockSlot{ctx: weak.Make(ctx), state: st, inUse: true})
	return st
}
func (t *Table) releaseState(ctx *mygo.Context, st *blockState) {
	for i := range t.blocks {
		if t.blocks[i].state == st {
			t.blocks[i].inUse = false
			break
		}
	}
	t.pruneBlocks()
}
func (t *Table) pruneBlocks() {
	t.blocks = slices.DeleteFunc(t.blocks, func(b blockSlot) bool {
		return b.ctx.Value() == nil
	})
}
func (t *Table) title(r *Record) string {
	if r != nil && len(t.Fields) != 0 {
		if title := rawText(r.Values[t.Fields[0].key()]); title != "" {
			return title
		}
	}
	return locale.UntitledRecord()
}

// AddRecord appends a blank record and populates its system fields. It returns
// its stable ID, or the empty string for a nil table.
func (t *Table) AddRecord() string { return t.addRecord(nil) }
func (t *Table) addRecord(values map[string]any) string {
	if t == nil {
		return ""
	}
	return t.insertRecord(len(t.Records), values)
}
func (t *Table) insertRecord(at int, values map[string]any) string {
	if t == nil {
		return ""
	}
	r := t.makeRecord(values, 0)
	t.commitChange(sheetChange{added: []recordChange{{at, r}}})
	return r.ID
}

func (t *Table) makeRecord(values map[string]any, offset int) Record {
	if values == nil {
		values = map[string]any{}
	}
	r := Record{ID: t.newID(), Values: values}
	now := time.Now().Format(time.DateTime)
	for _, f := range t.Fields {
		if _, present := values[f.key()]; !present && f.Default != "" && !f.readOnly() {
			if f.Kind == Date && f.Default == "now" {
				values[f.key()] = now[:10]
				if f.ShowTime {
					values[f.key()] = now[:16]
				}
			} else if value, err := f.clipboardValue(f.Default); err == nil {
				values[f.key()] = value
			}
		}
		switch f.Kind {
		case AutoNumber:
			var last float64
			for _, existing := range t.Records {
				last = max(last, existing.Number(f.key()))
			}
			r.Values[f.key()] = last + 1 + float64(offset)
		case CreatedTime, ModifiedTime:
			r.Values[f.key()] = now
		}
	}
	return r
}

// SetCell validates and commits a value, updating the modification timestamp.
// Passing nil clears a writable cell. Failed edits leave the record intact.
func (t *Table) SetCell(record, field string, value any) error {
	r, f := t.record(record), t.field(field)
	if r == nil || f == nil {
		return errors.New(locale.RecordOrFieldNotFound())
	}
	if f.readOnly() {
		return errors.New(locale.ReadOnlyField(f.label()))
	}
	v, err := f.parse(value)
	if err != nil {
		return err
	}
	op := sheetChange{cells: []cellChange{{record, field, r.Values[field], v}}}
	for _, system := range t.Fields {
		if system.Kind == ModifiedTime {
			key := system.key()
			op.cells = append(op.cells, cellChange{record, key, r.Values[key], time.Now().Format(time.DateTime)})
		}
	}
	t.commitChange(op)
	return nil
}

// Cell returns the typed value, resolving a formula or lookup when configured.
// Lookups with no configuration can display a previously supplied result.
func (t *Table) Cell(record, field string) any {
	r, f := t.record(record), t.field(field)
	if r == nil || f == nil {
		return nil
	}
	return t.value(r, f, nil)
}

type reference struct {
	table         *Table
	record, field string
}

func (t *Table) value(r *Record, f *Field, trail []reference) any {
	if f.Kind == Formula && f.Compute != nil {
		return f.Compute(*r)
	}
	if f.Kind == Formula && f.Expression != "" {
		if f.program.eval == nil {
			if cached, ok := r.Values[f.key()]; ok {
				return cached
			}
			return locale.FORMULA()
		}
		value := f.program.eval(*r)
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return locale.ERROR()
		}
		return value
	}
	if f.Kind != Lookup || f.Via == "" {
		return r.Values[f.key()]
	}
	ref := reference{t, r.ID, f.key()}
	if slices.Contains(trail, ref) {
		return locale.CYCLE()
	}
	via := t.field(f.Via)
	if via == nil || via.Relation == nil {
		return nil
	}
	target := via.Relation.field(f.Target)
	if target == nil {
		return nil
	}
	var found []string
	for _, id := range names(r.Values[via.key()]) {
		if row := via.Relation.record(id); row != nil {
			v := via.Relation.value(row, target, append(trail, ref))
			if s := target.display(v); s != "" {
				found = append(found, s)
			}
		}
	}
	return found
}

// MoveBefore moves a record in manual order. An empty before appends it.
func (t *Table) MoveBefore(record, before string) bool {
	return t.moveRecords([]string{record}, before)
}

// Keep the original positions for undo, including gaps between nonadjacent
// selected records. Filtered-out rows never become part of the selection.
func (t *Table) moveRecords(ids []string, before string) bool {
	if t == nil || len(ids) == 0 {
		return false
	}
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	if selected[before] {
		return false
	}
	var op sheetChange
	at := -1
	for i, r := range t.Records {
		if r.ID == before {
			at = i - len(op.removed)
		}
		if selected[r.ID] {
			op.removed = append(op.removed, recordChange{i, r})
		}
	}
	if before == "" {
		at = len(t.Records) - len(op.removed)
	}
	if at < 0 || len(op.removed) != len(ids) {
		return false
	}
	changed := false
	for i, r := range op.removed {
		op.added = append(op.added, recordChange{at + i, r.record})
		changed = changed || r.at != at+i
	}
	if changed {
		t.commitChange(op)
	}
	return changed
}

func (p Page) title() string {
	if p.Title != "" {
		return p.Title
	}
	if p.Path == "" {
		return ""
	}
	b := filepath.Base(p.Path)
	return strings.TrimSuffix(b, filepath.Ext(b))
}
func (f File) title() string {
	if f.Name != "" {
		return f.Name
	}
	if f.Path == "" {
		return ""
	}
	return filepath.Base(f.Path)
}
