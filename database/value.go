package database

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
)

func (k Kind) label() string {
	switch k {
	case Number:
		return "数字"
	case Currency:
		return "货币"
	case Progress:
		return "进度"
	case Rating:
		return "评分"
	case Date:
		return "日期"
	case SingleSelect:
		return "单选"
	case MultiSelect:
		return "多选"
	case Person:
		return "人员"
	case Checkbox:
		return "复选框"
	case URL:
		return "超链接"
	case Email:
		return "Email"
	case Phone:
		return "电话号码"
	case Location:
		return "地理位置"
	case Barcode:
		return "条码"
	case Attachment:
		return "附件"
	case Note:
		return "笔记"
	case Link:
		return "关联"
	case Formula:
		return "公式"
	case Lookup:
		return "查找引用"
	case AutoNumber:
		return "自动编号"
	case CreatedTime:
		return "创建时间"
	case ModifiedTime:
		return "最后更新时间"
	default:
		return "文本"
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
		return v == "是" || v == "已勾选" || v == "1" || strings.EqualFold(v, "true")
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
		if x {
			return "已勾选"
		}
		return "未勾选"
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
		return rawText(checked(v))
	case Number, Currency, Progress, Rating, AutoNumber:
		n, ok := number(v)
		if ok {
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
			return nil, fmt.Errorf("请输入有效数字")
		}
		if percent {
			if f.Kind != Progress && f.Style != "percent" {
				return nil, fmt.Errorf("请输入有效数字")
			}
			n /= 100
		}
		if f.Kind == Progress && (n < 0 || n > 1) {
			return nil, fmt.Errorf("进度应在 0%% 到 100%% 之间")
		}
		if f.Kind == Rating && (n < 0 || n > float64(f.stars()) || math.Trunc(n) != n) {
			return nil, fmt.Errorf("评分应为 0 到 %d 的整数", f.stars())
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
		return nil, fmt.Errorf("请输入有效日期（YYYY-MM-DD）")
	case Checkbox:
		switch strings.ToLower(rawText(value)) {
		case "true", "false", "0", "1", "是", "否", "已勾选", "未勾选":
			return checked(value), nil
		}
		return nil, fmt.Errorf("请选择是否勾选")
	case SingleSelect, MultiSelect, Person, Link:
		var selected []string
		for _, s := range names(value) {
			if f.Kind == Link {
				if f.Relation.record(s) == nil {
					return nil, fmt.Errorf("找不到关联记录 %s", s)
				}
			} else if f.optionIndex(s) < 0 {
				return nil, fmt.Errorf("找不到选项 %s", s)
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
				return nil, fmt.Errorf("请选择一个选项")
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
