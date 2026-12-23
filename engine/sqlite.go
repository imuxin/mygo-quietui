package engine

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	mygo "github.com/egoist/mygo/ui"
	db "github.com/imuxin/mygo-quietui/database"
	_ "modernc.org/sqlite"
)

// Read a snapshot into a private connection. Never issue SQL from the input,
// create sidecar files or retain a database handle in a mounted view.
func readDatabase(data []byte) ([]*db.Table, error) {
	if len(data) < 100 || !bytes.HasPrefix(data, []byte("SQLite format 3\x00")) {
		return nil, errors.New("invalid SQLite header")
	}
	pool, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	defer pool.Close()
	ctx := context.Background()
	conn, err := pool.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	// sqlite3_deserialize only accepts rollback-journal snapshots.
	if data[18] == 2 || data[19] == 2 {
		data = bytes.Clone(data)
		data[18], data[19] = 1, 1
	}
	err = conn.Raw(func(driver any) error {
		loader, ok := driver.(interface{ Deserialize([]byte) error })
		if !ok {
			return errors.New("SQLite snapshot reader unavailable")
		}
		return loader.Deserialize(data)
	})
	if err != nil {
		return nil, err
	}
	if _, err = conn.ExecContext(ctx, "PRAGMA trusted_schema=OFF; PRAGMA query_only=ON"); err != nil {
		return nil, err
	}
	var names []string
	present := map[string]bool{}
	err = query(conn, "SELECT name FROM sqlite_schema WHERE type='table' AND sql NOT LIKE 'CREATE VIRTUAL%' ORDER BY rowid", func(r *sql.Rows) error {
		var name string
		if err := r.Scan(&name); err != nil {
			return err
		}
		present[name] = true
		if !strings.HasPrefix(name, "sqlite_") {
			names = append(names, name)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	quiet := present["_tables"] && present["_fields"] && present["_views"] && present["_meta"]
	if quiet {
		names = nil
		err = query(conn, "SELECT name FROM _tables ORDER BY position,id", func(r *sql.Rows) error {
			var name string
			if err := r.Scan(&name); err != nil {
				return err
			}
			if present[name] {
				names = append(names, name)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	var tables []*db.Table
	ids := map[int64]*db.Table{}
	links := map[*db.Table]map[int]int64{}
	for _, name := range names {
		table := &db.Table{Name: name}
		if quiet {
			var id int64
			if err := conn.QueryRowContext(ctx, "SELECT id FROM _tables WHERE name=?", name).Scan(&id); err != nil {
				return nil, err
			}
			ids[id] = table
			links[table] = map[int]int64{}
			if err := metadata(conn, table, id, links[table]); err != nil {
				return nil, err
			}
		}
		if err := records(conn, table, quiet); err != nil {
			return nil, err
		}
		tables = append(tables, table)
	}
	for t, fields := range links {
		for i, id := range fields {
			t.Fields[i].Relation = ids[id]
		}
	}
	return tables, nil
}
func query(c *sql.Conn, statement string, each func(*sql.Rows) error, args ...any) error {
	rows, err := c.QueryContext(context.Background(), statement, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := each(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}
func metadata(c *sql.Conn, t *db.Table, id int64, links map[int]int64) error {
	err := query(c, "SELECT id,name,type,coalesce(options,'{}') FROM _fields WHERE table_id=? ORDER BY position,id", func(row *sql.Rows) error {
		var f db.Field
		var raw string
		if err := row.Scan(&f.ID, &f.Name, &f.Kind, &raw); err != nil {
			return err
		}
		var opts struct {
			Options               []db.Option
			Default, Date, Prefix string
			Time                  bool
			Formula               string
			Max                   int
			Via, Target           json.Number
			Style, Currency       string
			Precision, Stars      int
			Link                  int64 `json:"link_table"`
		}
		if json.Unmarshal([]byte(raw), &opts) == nil {
			f.Default, f.DateFormat, f.ShowTime, f.Prefix = opts.Default, opts.Date, opts.Time, opts.Prefix
			f.Options, f.Style, f.Currency, f.Precision, f.Stars = opts.Options, opts.Style, opts.Currency, max(0, min(12, opts.Precision)), opts.Stars
			if opts.Max > 0 {
				f.Stars = opts.Max
			}
			f.Via, f.Target = opts.Via.String(), opts.Target.String()
			// Preserve a cached result when Quiet uses functions not available in
			// PhiloMD; the field retains the expression for inspection.
			f.Expression = opts.Formula
			if opts.Link != 0 {
				links[len(t.Fields)] = opts.Link
			}
		}
		t.Fields = append(t.Fields, f)
		return nil
	}, id)
	if err != nil {
		return err
	}
	return query(c, "SELECT name,coalesce(config,'{}') FROM _views WHERE table_id=? ORDER BY position,id", func(row *sql.Rows) error {
		var v db.View
		var raw string
		if err := row.Scan(&v.Name, &raw); err != nil {
			return err
		}
		type order struct {
			Field json.Number
			Desc  bool
		}
		type filter struct {
			All   *bool
			Conds []struct {
				Field           json.Number
				Op, Value, Date string
			}
		}
		conditions := func(f filter) []db.Filter {
			var out []db.Filter
			for _, c := range f.Conds {
				if op, ok := quietFilterOperator(c.Op); ok {
					out = append(out, db.Filter{Field: c.Field.String(), Op: op, Value: c.Value, Date: c.Date})
				}
			}
			return out
		}
		var cfg struct {
			Order, Hidden, NoWrap []json.Number
			Widths                map[string]float32
			Frozen                int
			Sorts, Groups         []order
			Folded                []string
			RowHeight             string `json:"row_height"`
			Filter                filter
			Colors                []struct {
				Filter filter
				Color  int
			}
		}
		if json.Unmarshal([]byte(raw), &cfg) == nil {
			v.Frozen, v.Widths = max(0, min(cfg.Frozen, len(t.Fields))), cfg.Widths
			for _, n := range cfg.Order {
				v.Order = append(v.Order, n.String())
			}
			for _, n := range cfg.Hidden {
				v.Hidden = append(v.Hidden, n.String())
			}
			for _, o := range cfg.Sorts {
				v.Sorts = append(v.Sorts, mygo.SortOrder{Column: o.Field.String(), Descending: o.Desc})
			}
			v.RowHeight = map[string]float32{"short": 36, "medium": 44, "tall": 88, "extra_tall": 128}[cfg.RowHeight]
			v.MatchAny = cfg.Filter.All != nil && !*cfg.Filter.All
			v.Filters = conditions(cfg.Filter)
			v.FitRows = cfg.RowHeight == "fit"
			for _, n := range cfg.NoWrap {
				v.NoWrap = append(v.NoWrap, n.String())
			}
			for _, o := range cfg.Groups {
				v.Groups = append(v.Groups, mygo.SortOrder{Column: o.Field.String(), Descending: o.Desc})
			}
			if len(v.Groups) > 0 {
				v.Group = v.Groups[0].Column
			}
			if len(cfg.Folded) > 0 {
				v.Folded = make(map[string]bool, len(cfg.Folded))
				for _, key := range cfg.Folded {
					parts := strings.Split(key, "\x1f")
					for i, part := range parts {
						if part == "∅" {
							parts[i] = ""
						}
					}
					v.Folded[db.GroupPath(parts...)] = true
				}
			}
			for _, c := range cfg.Colors {
				if tests := conditions(c.Filter); len(tests) > 0 {
					v.Colors = append(v.Colors, db.ColorRule{Filter: tests[0], Additional: tests[1:], MatchAny: c.Filter.All != nil && !*c.Filter.All, Color: c.Color})
				}
			}
		}
		t.Views = append(t.Views, v)
		return nil
	}, id)
}

func records(c *sql.Conn, t *db.Table, quiet bool) error {
	name := "\"" + strings.ReplaceAll(t.Name, "\"", "\"\"") + "\""
	stmt := "SELECT * FROM " + name
	if quiet {
		stmt += " ORDER BY _order,id"
	}
	rows, err := c.QueryContext(context.Background(), stmt)
	if err != nil {
		return err
	}
	defer rows.Close()
	cols, err := rows.ColumnTypes()
	if err != nil {
		return err
	}
	fields := map[string]db.Field{}
	for _, f := range t.Fields {
		fields[f.Name] = f
	}
	vals := make([]any, len(cols))
	dest := make([]any, len(cols))
	for i, col := range cols {
		dest[i] = &vals[i]
		if quiet {
			continue
		}
		kind := db.Text
		switch strings.ToUpper(col.DatabaseTypeName()) {
		case "INTEGER", "INT", "REAL", "FLOAT", "DOUBLE", "NUMERIC":
			kind = db.Number
		case "BOOLEAN", "BOOL":
			kind = db.Checkbox
		case "DATE", "DATETIME":
			kind = db.Date
		}
		f := db.Field{ID: col.Name(), Name: col.Name(), Kind: kind}
		t.Fields = append(t.Fields, f)
		fields[f.Name] = f
	}
	for rows.Next() {
		if err := rows.Scan(dest...); err != nil {
			return err
		}
		r := db.Record{ID: strconv.Itoa(len(t.Records) + 1), Values: map[string]any{}}
		for i, col := range cols {
			if quiet && col.Name() == "id" {
				r.ID = fmt.Sprint(vals[i])
			}
			if f, ok := fields[col.Name()]; ok && vals[i] != nil {
				r.Values[f.ID] = cellValue(f.Kind, vals[i])
			}
		}
		t.Records = append(t.Records, r)
	}
	return rows.Err()
}

func cellValue(kind db.Kind, value any) any {
	if b, ok := value.([]byte); ok {
		value = string(b)
	}
	text := fmt.Sprint(value)
	switch kind {
	case db.Date, db.CreatedTime, db.ModifiedTime:
		switch v := value.(type) {
		case int64:
			return time.UnixMilli(v).UTC().Format(time.DateTime)
		case float64:
			return time.UnixMilli(int64(v)).UTC().Format(time.DateTime)
		case time.Time:
			return v.Format(time.DateTime)
		}
	case db.Checkbox:
		return text == "1" || strings.EqualFold(text, "true") || strings.EqualFold(text, "yes")
	case db.Number, db.Rating, db.Currency, db.Progress, db.AutoNumber:
		if n, err := strconv.ParseFloat(text, 64); err == nil {
			return n
		}
	case db.MultiSelect, db.Person, db.Link:
		var list []any
		var result []string
		if json.Unmarshal([]byte(text), &list) == nil {
			for _, v := range list {
				result = append(result, fmt.Sprint(v))
			}
		} else {
			for v := range strings.SplitSeq(text, ",") {
				result = append(result, strings.TrimSpace(v))
			}
		}
		return result
	case db.Attachment:
		var files []db.File
		if json.Unmarshal([]byte(text), &files) == nil {
			return files
		}
		return []db.File{{Name: text, Path: text}}
	case db.Note:
		return db.Page{Path: text, Title: text}
	}
	return text
}

func quietFilterOperator(name string) (db.Operator, bool) {
	switch name {
	case "is":
		return db.Equals, true
	case "is_not":
		return db.NotEqual, true
	case "contains":
		return db.Contains, true
	case "not_contains":
		return db.NotContains, true
	case "empty":
		return db.Empty, true
	case "not_empty":
		return db.Filled, true
	case "gt":
		return db.Greater, true
	case "ge":
		return db.GreaterEqual, true
	case "lt":
		return db.Less, true
	case "le":
		return db.LessEqual, true
	case "before":
		return db.Before, true
	case "after":
		return db.After, true
	default:
		return "", false
	}
}
