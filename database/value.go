package database

import (
	"errors"
	"fmt"
	"github.com/imuxin/mygo-quietui/ui/locale"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

func (k Kind) label() string {
	switch k {
	case Number:
		return locale.Number()
	case Currency:
		return locale.Currency()
	case Progress:
		return locale.Progress()
	case Rating:
		return locale.Rating()
	case Date:
		return locale.FieldDate()
	case SingleSelect:
		return locale.SingleSelect()
	case MultiSelect:
		return locale.MultipleSelect()
	case Person:
		return locale.Person()
	case Checkbox:
		return locale.Checkbox()
	case URL:
		return locale.URL()
	case Email:
		return "Email"
	case Phone:
		return locale.Phone()
	case Location:
		return locale.Location()
	case Barcode:
		return locale.Barcode()
	case Attachment:
		return locale.Attachment()
	case Note:
		return locale.Notes()
	case Link:
		return locale.Link()
	case Formula:
		return locale.Formula()
	case Lookup:
		return locale.Lookup()
	case AutoNumber:
		return locale.AutoNumber()
	case CreatedTime:
		return locale.DateCreated()
	case ModifiedTime:
		return locale.LastModifiedTime()
	default:
		return locale.TextBlock()
	}
}

func number(v any) (float64, bool) {
	if v == nil {
		return 0, false
	}
	s := strings.TrimSpace(strings.ReplaceAll(fmt.Sprint(v), ",", ""))
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
}
func names(v any) []string {
	switch a := v.(type) {
	case []string:
		return a
	case []any:
		var out []string
		for _, v := range a {
			if s := rawText(v); s != "" {
				out = append(out, s)
			}
		}
		return out
	case string:
		if a != "" {
			return []string{a}
		}
	}
	return nil
}
func files(v any) []File {
	switch a := v.(type) {
	case []File:
		return a
	case File:
		return []File{a}
	case string:
		if a != "" {
			return []File{{Path: a}}
		}
	}
	return nil
}
func page(v any) Page {
	switch p := v.(type) {
	case Page:
		return p
	case string:
		return Page{Path: p}
	}
	return Page{}
}
func checked(v any) bool {
	switch v := v.(type) {
	case bool:
		return v
	case string:
		return v == "是" || v == "已勾选" || v == "1" || strings.EqualFold(v, "checked") || strings.EqualFold(v, "true")
	}
	n, ok := number(v)
	return ok && n != 0
}
func rawText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case []string, []any:
		return strings.Join(names(x), "、")
	case []File, File:
		var ss []string
		for _, f := range files(x) {
			ss = append(ss, f.title())
		}
		return strings.Join(ss, "、")
	case Page:
		return x.title()
	case bool:
		return strconv.FormatBool(x)
	case time.Time:
		if x.IsZero() {
			return ""
		}
		return x.Format(time.DateOnly)
	default:
		return fmt.Sprint(x)
	}
}
func (f Field) display(v any) string {
	if v == nil {
		return ""
	}
	switch f.Kind {
	case Link:
		var titles []string
		for _, id := range names(v) {
			title := id
			if r := f.Relation.record(id); r != nil {
				title = f.Relation.title(r)
			}
			titles = append(titles, title)
		}
		return strings.Join(titles, "、")
	case Note:
		return page(v).title()
	case Checkbox:
		if checked(v) {
			return locale.Checked()
		}
		return locale.Unchecked()
	case Number, Currency, Progress, Rating, AutoNumber:
		n, ok := number(v)
		if ok {
			if f.Kind == AutoNumber {
				return f.Prefix + f.formatNumber(n)
			}
			return f.formatNumber(n)
		}
	}
	return rawText(v)
}
func (f Field) formatNumber(n float64) string {
	precision := min(max(f.Precision, 0), 12)
	if f.Kind == Progress || f.Style == "percent" {
		return strconv.FormatFloat(n*100, 'f', precision, 64) + "%"
	}
	if f.Kind == Currency {
		symbol := f.Currency
		if symbol == "" {
			symbol = "¥"
		}
		return symbol + strconv.FormatFloat(n, 'f', precision, 64)
	}
	if precision == 0 {
		precision = -1
	}
	s := strconv.FormatFloat(n, 'f', precision, 64)
	if f.Style == "thousands" {
		whole, frac, dot := strings.Cut(s, ".")
		start := 0
		if strings.HasPrefix(whole, "-") {
			start = 1
		}
		for i := len(whole) - 3; i > start; i -= 3 {
			whole = whole[:i] + "," + whole[i:]
		}
		s = whole
		if dot {
			s += "." + frac
		}
	}
	return s
}
func (f Field) optionIndex(name string) int {
	return slices.IndexFunc(f.Options, func(o Option) bool { return o.Name == name })
}
func (f Field) parse(value any) (any, error) {
	if value == nil || value == "" {
		return nil, nil
	}
	if f.numeric() {
		s := strings.TrimSpace(rawText(value))
		percent := strings.HasSuffix(s, "%")
		s = strings.TrimSuffix(s, "%")
		if f.Kind == Currency {
			s = strings.TrimPrefix(s, f.Currency)
			s = strings.TrimPrefix(s, "¥")
		}
		n, ok := number(s)
		if !ok {
			return nil, errors.New(locale.EnterAValidNumber())
		}
		if percent {
			if f.Kind != Progress && f.Style != "percent" {
				return nil, errors.New(locale.EnterAValidNumber())
			}
			n /= 100
		}
		if f.Kind == Progress && (n < 0 || n > 1) {
			return nil, errors.New(locale.ProgressMustBeBetween0And100())
		}
		if f.Kind == Rating && (n < 0 || n > float64(f.stars()) || math.Trunc(n) != n) {
			return nil, errors.New(locale.InvalidRating(f.stars()))
		}
		return n, nil
	}
	switch f.Kind {
	case Date:
		s := strings.TrimSpace(rawText(value))
		for _, layout := range []string{time.DateOnly, "2006-01-02 15:04", time.DateTime, time.RFC3339} {
			if _, err := time.Parse(layout, s); err == nil {
				return s, nil
			}
		}
		return nil, errors.New(locale.EnterAValidDateYYYYMMDD())
	case Checkbox:
		switch strings.ToLower(rawText(value)) {
		case "true", "false", "checked", "unchecked", "0", "1", "是", "否", "已勾选", "未勾选":
			return checked(value), nil
		}
		return nil, errors.New(locale.ChooseWhetherToCheckTheBox())
	case SingleSelect, MultiSelect, Person, Link:
		var selected []string
		for _, s := range names(value) {
			if f.Kind == Link {
				if f.Relation.record(s) == nil {
					return nil, errors.New(locale.MissingLinkedRecord(s))
				}
			} else if f.optionIndex(s) < 0 {
				return nil, errors.New(locale.MissingOption(s))
			}
			if !slices.Contains(selected, s) {
				selected = append(selected, s)
			}
		}
		if len(selected) == 0 {
			return nil, nil
		}
		if f.Kind == SingleSelect {
			if len(selected) > 1 {
				return nil, errors.New(locale.ChooseAnOption())
			}
			return selected[0], nil
		}
		return selected, nil
	case Note:
		p := page(value)
		if p == (Page{}) {
			return nil, nil
		}
		return p, nil
	case Attachment:
		return slices.Clone(files(value)), nil
	default:
		return rawText(value), nil
	}
}
