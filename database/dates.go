package database

import (
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

func (f Field) dateField() bool {
	return f.Kind == Date || f.Kind == CreatedTime || f.Kind == ModifiedTime
}

var dateFormats = []string{"slash", "dash", "month_day", "us", "eu", "cn", "cn_month_day"}
var dateLayouts = []string{"2006/01/02", time.DateOnly, "01-02", "01/02/2006", "02/01/2006", "2006年1月2日", "1月2日"}

func dateExamples() []string {
	var labels []string
	date := time.Date(2026, 1, 30, 0, 0, 0, 0, time.UTC)
	for _, layout := range dateLayouts {
		labels = append(labels, date.Format(layout))
	}
	return labels
}

func (f Field) formatDate(text string) string {
	if len(text) < 10 {
		return text
	}
	d, err := time.Parse(time.DateOnly, text[:10])
	if err != nil {
		return text
	}
	formatted := d.Format(dateLayouts[max(0, slices.Index(dateFormats, f.DateFormat))])
	if f.ShowTime || f.DateFormat == "" && len(text) >= 16 {
		if len(text) >= 16 {
			formatted += " " + text[11:16]
		} else {
			formatted += " 00:00"
		}
	}
	return formatted
}

// Quiet stores a date condition as a calendar range, with a Monday
// week start. Calendar arithmetic keeps day boundaries across DST.
var dateRefs = []string{"exact", "today", "tomorrow", "yesterday", "this_week", "last_week", "next_week", "this_month", "last_month", "next_month", "past7", "next7", "past30", "next30"}
var dateLabels = []string{"exactDate", "today", "tomorrow", "yesterday", "thisWeek", "lastWeek", "nextWeek", "thisMonth", "lastMonth", "nextMonth", "pastNDays", "nextNDays", "past30Days", "next30Days"}

func (c Filter) dateRange() (time.Time, time.Time) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	span := 1
	switch c.Date {
	case "", "exact":
		start, _ = time.ParseInLocation(time.DateOnly, strings.ReplaceAll(strings.TrimSpace(c.Value), "/", "-"), now.Location())
	case "tomorrow":
		start = start.AddDate(0, 0, 1)
	case "yesterday":
		start = start.AddDate(0, 0, -1)
	case "this_week", "last_week", "next_week":
		shift := boolCount(c.Date == "next_week") - boolCount(c.Date == "last_week")
		start = start.AddDate(0, 0, 7*shift-(int(start.Weekday())+6)%7)
		span = 7
	case "this_month", "last_month", "next_month":
		shift := boolCount(c.Date == "next_month") - boolCount(c.Date == "last_month")
		start = start.AddDate(0, shift, 1-start.Day())
		return start, start.AddDate(0, 1, 0)
	case "past7", "next7", "past30", "next30":
		days := 30
		if strings.HasSuffix(c.Date, "7") {
			days = 7
			if raw := strings.TrimSpace(c.Value); raw != "" && !strings.Contains(raw, "-") {
				n, err := strconv.ParseUint(raw, 10, 16)
				if err != nil {
					return time.Time{}, time.Time{}
				}
				days = int(n)
			}
		}
		if strings.HasPrefix(c.Date, "past") {
			start = start.AddDate(0, 0, -days)
		}
		span = days + 1
	default:
		return time.Time{}, time.Time{}
	}
	return start, start.AddDate(0, 0, span)
}

func (c Filter) matchesDate(value string) bool {
	if len(value) < 10 {
		return c.Op == NotEqual
	}
	start, end := c.dateRange()
	if start.IsZero() {
		return false
	}
	before, after := value[:10] < start.Format(time.DateOnly), value[:10] >= end.Format(time.DateOnly)
	switch c.Op {
	case Before:
		return before
	case After:
		return after
	case NotEqual:
		return before || after
	default:
		return !before && !after
	}
}

func (g *gridView) dateCondition(title string, cur func() *Filter, mutate func(func(*Filter)), focus func(*mygo.TextInputElement)) {
	r := cur()
	if r == nil {
		return
	}
	label := mygo.NewSignal(dateRefs[max(0, slices.Index(dateRefs, r.Date))])
	choice := ui.Select(label, dateRefs, ui.FieldProps{OptionLabel: func(id string) string { return locale.Text(dateLabels[slices.Index(dateRefs, id)]) }, AriaLabel: locale.ConditionDate(title), Size: ui.FieldSM})
	choice.Style(s.Width(112), s.MinWidth(72)).OnChange(func() {
		mutate(func(c *Filter) {
			c.Date = label.Peek()
			c.Value = ""
			if c.Date == "past7" || c.Date == "next7" {
				c.Value = "7"
			}
		})
	})
	mygo.DynamicOn(label.Get, func(name string) {
		r := cur()
		if r == nil {
			return
		}
		hint := "YYYY-MM-DD"
		switch name {
		case "exact":
		case "past7", "next7":
			hint = locale.Days()
		default:
			return
		}
		text := mygo.NewSignal(r.Value)
		in := ui.Field(text, ui.FieldProps{AriaLabel: locale.ConditionValue(title), Size: ui.FieldSM, Placeholder: hint})
		in.Style(s.Grow(1), s.MinWidth(52), s.Basis(0)).OnChange(func() {
			mutate(func(c *Filter) { c.Value = text.Peek() })
		})
		focus(in)
	})
}
