package database

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

func (g *gridView) toolPanel(anchor mygo.Element, name string) {
	c := g.c
	panel := mygo.PopoverBase(c, anchor, &g.s.toolOpen, func(p mygo.Element) {
		w, h := c.Size()
		p.Column().Width(min(float32(300), max(0, w-16))).MaxHeight(max(80, h-16)).MarginY(4).AttachTo(anchor, mygo.AnchorBottomEnd, mygo.AnchorTopEnd).AttachEdgeMargin(8).Role(mygo.RoleDialog).Label(name + "设置")
		g.popoverFace(p)
		p.Padding(12).Gap(8)
		mygo.Text(c, name).FontWeight(600)
		switch name {
		case "搜索记录":
			ui.Field(c, &g.s.search, ui.FieldProps{AriaLabel: "搜索所有单元格", Placeholder: "搜索所有单元格", Size: ui.FieldSM}).AutoFocus()
			if g.s.search != "" && g.toolButton("清除搜索", "x", "清除搜索", false).Clicked() {
				g.s.search = ""
			}
		case "筛选":
			g.filterPanel()
		case "排序":
			g.sortPanel()
		case "分组":
			if id, changed := g.fieldChoice("分组字段", g.v.Group, "不分组", nil); changed {
				g.v.Group = id
				g.s.folded = map[string]bool{}
			}
		case "填色":
			if id, changed := g.fieldChoice("按字段填色", g.v.ColorField, "不填色", func(f *Field) bool { return f.Kind == SingleSelect || f.Kind == MultiSelect || f.Kind == Person }); changed {
				g.v.ColorField = id
			}
		case "字段配置":
			mygo.Scroll(c).MaxHeight(min(float32(240), h*.48)).Children(func() {
				for i, f := range g.t.Fields {
					visible := i == 0 || !slices.Contains(g.v.Hidden, f.key())
					if ui.Checkbox(c, &visible, f.label(), ui.ControlProps{AriaLabel: "显示" + f.label(), Disabled: i == 0}).Height(g.style.Geo.MenuRow).Changed() {
						g.v.showField(f.key(), visible)
					}
				}
			})
			mygo.Text(c, "冻结列数").FontSize(g.style.Geo.Caption)
			labels := []string{"不冻结"}
			for i := range len(g.fields) {
				labels = append(labels, fmt.Sprintf("%d 列", i+1))
			}
			idx := min(max(g.v.Frozen, 0), len(labels)-1)
			choice := labels[idx]
			if ui.Select(c, &choice, labels, ui.FieldProps{AriaLabel: "冻结列数", Size: ui.FieldSM}).Changed() {
				g.v.Frozen = slices.Index(labels, choice)
			}
		case "行高":
			for _, opt := range []struct {
				name   string
				height float32
			}{{"低", g.style.Geo.TableRow}, {"中等", 44}, {"高", 88}, {"超高", 128}} {
				on := g.v.RowHeight == opt.height || g.v.RowHeight == 0 && opt.name == "低"
				if g.toolButton(opt.name, "", opt.name, on).FillWidth().Justify(mygo.Start).Clicked() {
					g.v.RowHeight = opt.height
				}
			}
		}
	})
	if panel.Valid() {
		anchor.Controls(panel)
	}
}
func (g *gridView) fieldChoice(label, id, empty string, allow func(*Field) bool) (string, bool) {
	names := []string{}
	ids := []string{}
	if empty != "" {
		names = append(names, empty)
		ids = append(ids, "")
	}
	current := empty
	for i := range g.t.Fields {
		f := &g.t.Fields[i]
		if f.key() == "" || allow != nil && !allow(f) {
			continue
		}
		names = append(names, f.label())
		ids = append(ids, f.key())
		if id == f.key() {
			current = f.label()
		}
	}
	if ui.Select(g.c, &current, names, ui.FieldProps{AriaLabel: label, Size: ui.FieldSM}).Changed() {
		if i := slices.Index(names, current); i >= 0 {
			return ids[i], true
		}
	}
	return id, false
}
func (g *gridView) filterPanel() {
	c := g.c
	remove := -1
	mygo.Scroll(c).MaxHeight(300).Children(func() {
		for i := range g.v.Filters {
			condition := &g.v.Filters[i]
			mygo.Column(c).Gap(4).PaddingY(4).Children(func() {
				if key, ok := g.fieldChoice("筛选字段", condition.Field, "全部字段", nil); ok {
					condition.Field = key
				}
				ops := []string{string(Contains), string(Equals), string(NotEqual), string(Greater), string(Less), string(Empty), string(Filled)}
				op := string(condition.Op)
				if op == "" {
					op = string(Contains)
				}
				if ui.Select(c, &op, ops, ui.FieldProps{AriaLabel: "筛选运算符", Size: ui.FieldSM}).Changed() {
					condition.Op = Operator(op)
				}
				if condition.Op != Empty && condition.Op != Filled {
					ui.Field(c, &condition.Value, ui.FieldProps{AriaLabel: "筛选值", Placeholder: "输入筛选值", Size: ui.FieldSM})
				}
				if g.toolButton("移除筛选条件 "+strconv.Itoa(i+1), "x", "移除条件", false).Clicked() {
					remove = i
				}
			})
		}
	})
	if remove >= 0 {
		g.v.Filters = slices.Delete(g.v.Filters, remove, remove+1)
	}
	if g.toolButton("添加筛选条件", "plus", "添加筛选条件", false).Clicked() {
		g.v.Filters = append(g.v.Filters, Filter{Op: Contains})
	}
	if len(g.v.Filters) > 0 && g.toolButton("清除筛选", "x", "清除筛选", false).Clicked() {
		g.v.Filters = nil
	}
}
func (g *gridView) sortPanel() {
	c := g.c
	remove := -1
	for i := range g.v.Sorts {
		s := &g.v.Sorts[i]
		if id, ok := g.fieldChoice("排序字段", s.Column, "", nil); ok {
			s.Column = id
		}
		label := "升序"
		if s.Descending {
			label = "降序"
		}
		if ui.Select(c, &label, []string{"升序", "降序"}, ui.FieldProps{AriaLabel: "排序方向", Size: ui.FieldSM}).Changed() {
			s.Descending = label == "降序"
		}
		if g.toolButton("移除排序 "+strconv.Itoa(i+1), "x", "移除排序", false).Clicked() {
			remove = i
		}
	}
	if remove >= 0 {
		g.v.Sorts = slices.Delete(g.v.Sorts, remove, remove+1)
	}
	for _, f := range g.t.Fields {
		if !slices.ContainsFunc(g.v.Sorts, func(o mygo.SortOrder) bool { return o.Column == f.key() }) {
			if g.toolButton("添加排序", "plus", "添加排序", false).Clicked() {
				g.v.Sorts = append(g.v.Sorts, mygo.SortOrder{Column: f.key()})
			}
			break
		}
	}
}

type fieldForm struct {
	id, name, options, err string
	kind                   Kind
	open                   bool
}

func (g *gridView) newField() { g.s.fieldForm = &fieldForm{open: true, kind: Text} }
func (g *gridView) fieldDialog() {
	form := g.s.fieldForm
	if form == nil || !form.open {
		return
	}
	c := g.c
	title := "新增字段"
	if form.id != "" {
		title = "修改字段/列"
	}
	types := []Kind{Text, Number, SingleSelect, MultiSelect, Person, Checkbox, Date, Rating, Progress, Currency, URL, Email, Phone, Location, Barcode, Attachment, Note}
	labels := make([]string, len(types))
	for i, k := range types {
		labels[i] = k.label()
	}
	ui.Dialog(c, &form.open, title, ui.DialogProps{Width: 360, Body: func() {
		ui.Field(c, &form.name, ui.FieldProps{AriaLabel: "字段名称", Placeholder: "字段名称", Invalid: form.err != ""}).AutoFocus()
		kind := form.kind.label()
		if form.id == "" {
			if ui.Select(c, &kind, labels, ui.FieldProps{AriaLabel: "字段类型"}).Changed() {
				form.kind = types[slices.Index(labels, kind)]
			}
			if form.kind == SingleSelect || form.kind == MultiSelect || form.kind == Person {
				ui.Field(c, &form.options, ui.FieldProps{AriaLabel: "可选项", Placeholder: "用顿号分隔选项"})
			}
		} else {
			mygo.Text(c, kind).FontSize(g.style.Geo.Caption).TextColor(theme.Color(g.style.Colors.MutedForeground))
		}
		if form.err != "" {
			mygo.Text(c, form.err).Role(mygo.RoleAlert).TextColor(theme.Color(g.style.Colors.Destructive))
		}
	}, Footer: func() {
		if ui.Button(c, "取消", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM}).Clicked() {
			form.open = false
		}
		if ui.Button(c, "确定", ui.ButtonProps{Size: ui.SizeSM}).Clicked() {
			g.saveField(form)
		}
	}})
}
func (g *gridView) saveField(form *fieldForm) {
	name := strings.TrimSpace(form.name)
	if name == "" {
		form.err = "请输入字段名称"
		return
	}
	for _, f := range g.t.Fields {
		if f.key() != form.id && (strings.EqualFold(f.label(), name) || f.key() == name) {
			form.err = "已有同名字段"
			return
		}
	}
	if original := g.t.field(form.id); original != nil {
		original.ID = original.key()
		original.Name = name
	} else {
		field := Field{Name: name, Kind: form.kind}
		if field.Kind == Currency {
			field.Precision = 2
		}
		for _, s := range strings.FieldsFunc(form.options, func(r rune) bool { return r == '、' || r == ',' || r == '，' || r == '\n' }) {
			s = strings.TrimSpace(s)
			if s != "" && field.optionIndex(s) < 0 {
				field.Options = append(field.Options, Option{Name: s, Color: len(field.Options) % 10})
			}
		}
		g.t.Fields = append(g.t.Fields, field)
	}
	form.open = false
	g.t.changed()
}
