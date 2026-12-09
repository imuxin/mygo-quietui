package database

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	mygostyle "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

func (g *gridView) toolPanel(anchor mygo.Element, name string, open *mygo.Signal[bool]) {
	winSize := g.c.Size()
	mygo.PopoverBase(anchor, open, func(p mygo.Element) {
		p.Style(
			mygostyle.Direction(mygostyle.Vertical),
			mygostyle.Width(func() mygostyle.Length { return mygostyle.Px(min(float32(300), max(0, winSize.Get().Width-16))) }),
			mygostyle.MaxHeight(func() mygostyle.Length { return mygostyle.Px(max(80, winSize.Get().Height-16)) }),
		).Role(mygo.RoleDialog).Label(name + "设置")
		g.popoverFace(p)
		p.Style(mygostyle.Padding(12), mygostyle.Gap(8))
		anchor.Controls(p)

		mygo.Text(name).Style(mygostyle.FontWeight(600))
		switch name {
		case "搜索记录":
			ui.Field(g.s.search, ui.FieldProps{AriaLabel: "搜索所有单元格", Placeholder: "搜索所有单元格", Size: ui.FieldSM}).AutoFocus()
			mygo.Show(func() bool { return g.s.search.Get() != "" }, func() {
				g.toolButton("清除搜索", "x", "清除搜索", false).OnClick(func() {
					g.s.search.Set("")
				})
			})
		case "筛选":
			g.filterPanel()
		case "排序":
			g.sortPanel()
		case "分组":
			g.fieldChoice("分组字段", func() string {
				g.t.viewVersion()
				return g.viewTracked().Group
			}, "不分组", nil, func(id string) {
				g.view().Group = id
				g.s.folded = map[string]bool{}
				g.s.foldedRev.Set(g.s.foldedRev.Peek() + 1)
				g.t.viewChanged()
			})
		case "填色":
			g.fieldChoice("按字段填色", func() string {
				g.t.viewVersion()
				return g.viewTracked().ColorField
			}, "不填色", func(f *Field) bool {
				return f.Kind == SingleSelect || f.Kind == MultiSelect || f.Kind == Person
			}, func(id string) {
				g.view().ColorField = id
				g.t.viewChanged()
			})
		case "字段配置":
			mygo.ScrollView().Style(mygostyle.MaxHeight(func() mygostyle.Length {
				return mygostyle.Px(min(float32(240), winSize.Get().Height*.48))
			})).Children(func() {
				mygo.DynamicOn(func() string {
					g.t.dataVersion()
					var b strings.Builder
					for i := range g.t.Fields {
						b.WriteString(g.t.Fields[i].key())
						b.WriteByte(':')
						b.WriteString(g.t.Fields[i].label())
						b.WriteByte('\x00')
					}
					return b.String()
				}, func(string) {
					v := g.view()
					for i, f := range g.t.Fields {
						idx := i
						key := f.key()
						visSig := mygo.NewSignal(idx == 0 || !slices.Contains(v.Hidden, key))
						ui.Checkbox(visSig, f.label(), ui.ControlProps{AriaLabel: "显示" + f.label(), Disabled: idx == 0}).
							Style(mygostyle.Height(func() mygostyle.Length { return mygostyle.Px(g.theme().Geo.MenuRow) })).
							OnChange(func() {
								g.view().showField(key, visSig.Peek())
								g.t.viewChanged()
							})
					}
				})
			})
			mygo.Text("冻结列数").Style(mygostyle.FontSize(func() float32 { return g.theme().Geo.Caption }))
			mygo.DynamicOn(func() int {
				g.t.dataVersion()
				g.t.viewVersion()
				return len(g.viewTracked().ordered(g.t, true))
			}, func(n int) {
				labels := make([]string, 0, n+1)
				labels = append(labels, "不冻结")
				for i := range n {
					labels = append(labels, fmt.Sprintf("%d 列", i+1))
				}
				idx := min(max(g.view().Frozen, 0), len(labels)-1)
				choiceSig := mygo.NewSignal(labels[idx])
				ui.Select(choiceSig, labels, ui.FieldProps{AriaLabel: "冻结列数", Size: ui.FieldSM}).OnChange(func() {
					g.view().Frozen = slices.Index(labels, choiceSig.Peek())
					g.t.viewChanged()
				})
			})
		case "行高":
			for _, opt := range []struct {
				name   string
				height float32
			}{{"低", 0}, {"中等", 44}, {"高", 88}, {"超高", 128}} {
				opt := opt
				ui.Button(opt.name, ui.ButtonProps{
					Variant:   ui.ButtonGhost,
					Size:      ui.SizeTool,
					AriaLabel: opt.name,
					SelectedWhen: func() bool {
						g.t.viewVersion()
						h := g.viewTracked().RowHeight
						if opt.height == 0 {
							return h == 0 || h == g.theme().Geo.TableRow
						}
						return h == opt.height
					},
				}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.Justify(mygostyle.Start), mygostyle.AlignSelf(mygostyle.Center)).
					Tooltip(opt.name).
					OnClick(func() {
						if opt.height == 0 {
							g.view().RowHeight = mygo.Untrack(g.theme).Geo.TableRow
						} else {
							g.view().RowHeight = opt.height
						}
						g.t.viewChanged()
					})
			}
		}
	}, mygo.Placement{Side: mygo.SideBottom, Align: mygostyle.End, Offset: 4, EdgeMargin: 8})
}

func (g *gridView) fieldChoice(label string, currentID func() string, empty string, allow func(*Field) bool, onSelect func(string)) {
	mygo.DynamicOn(func() string {
		g.t.dataVersion()
		var b strings.Builder
		for i := range g.t.Fields {
			f := &g.t.Fields[i]
			if f.key() == "" || allow != nil && !allow(f) {
				continue
			}
			b.WriteString(f.key())
			b.WriteByte(':')
			b.WriteString(f.label())
			b.WriteByte('\x00')
		}
		return b.String()
	}, func(string) {
		var names, ids []string
		if empty != "" {
			names = append(names, empty)
			ids = append(ids, "")
		}
		for i := range g.t.Fields {
			f := &g.t.Fields[i]
			if f.key() == "" || allow != nil && !allow(f) {
				continue
			}
			names = append(names, f.label())
			ids = append(ids, f.key())
		}
		labelFor := func(id string) string {
			if i := slices.Index(ids, id); i >= 0 {
				return names[i]
			}
			return empty
		}
		sig := mygo.NewSignal(labelFor(mygo.Untrack(currentID))).OwnedWrite()
		mygo.Watch(currentID, func(id, _ string) {
			next := labelFor(id)
			if sig.Peek() != next {
				sig.Set(next)
			}
		})
		ui.Select(sig, names, ui.FieldProps{AriaLabel: label, Size: ui.FieldSM}).OnChange(func() {
			if i := slices.Index(names, sig.Peek()); i >= 0 {
				onSelect(ids[i])
			}
		})
	})
}

func (g *gridView) filterPanel() {
	mygo.ScrollView().Style(mygostyle.MaxHeight(300)).Children(func() {
		mygo.DynamicOn(func() int {
			g.s.active.Get()
			return g.s.filterStruct.Get()
		}, func(int) {
			v := g.view()
			ops := []string{string(Contains), string(Equals), string(NotEqual), string(Greater), string(Less), string(Empty), string(Filled)}
			for i := range v.Filters {
				idx := i
				cond := v.Filters[idx]
				opStr := string(cond.Op)
				if opStr == "" {
					opStr = string(Contains)
				}
				opSig := mygo.NewSignal(opStr)
				valSig := mygo.NewSignal(cond.Value)

				mygo.Column().Style(mygostyle.Gap(4), mygostyle.Padding(4, 0, 4, 0)).Children(func() {
					g.fieldChoice("筛选字段", func() string {
						g.t.viewVersion()
						cur := g.viewTracked()
						if idx < len(cur.Filters) {
							return cur.Filters[idx].Field
						}
						return ""
					}, "全部字段", nil, func(key string) {
						cur := g.view()
						if idx < len(cur.Filters) {
							cur.Filters[idx].Field = key
							g.t.viewChanged()
						}
					})
					ui.Select(opSig, ops, ui.FieldProps{AriaLabel: "筛选运算符", Size: ui.FieldSM}).OnChange(func() {
						cur := g.view()
						if idx < len(cur.Filters) {
							cur.Filters[idx].Op = Operator(opSig.Peek())
							g.t.viewChanged()
						}
					})
					mygo.Show(func() bool {
						op := Operator(opSig.Get())
						return op != Empty && op != Filled
					}, func() {
						in := ui.Field(valSig, ui.FieldProps{AriaLabel: "筛选值", Placeholder: "输入筛选值", Size: ui.FieldSM})
						in.OnChange(func() {
							cur := g.view()
							if idx < len(cur.Filters) {
								cur.Filters[idx].Value = valSig.Peek()
								g.t.viewChanged()
							}
						})
					})
					g.toolButton("移除筛选条件 "+strconv.Itoa(idx+1), "x", "移除条件", false).OnClick(func() {
						cur := g.view()
						if idx < len(cur.Filters) {
							cur.Filters = slices.Delete(cur.Filters, idx, idx+1)
							g.s.filterStruct.Set(g.s.filterStruct.Peek() + 1)
							g.t.viewChanged()
						}
					})
				})
			}
		})
	})
	g.toolButton("添加筛选条件", "plus", "添加筛选条件", false).OnClick(func() {
		v := g.view()
		v.Filters = append(v.Filters, Filter{Op: Contains})
		g.s.filterStruct.Set(g.s.filterStruct.Peek() + 1)
		g.t.viewChanged()
	})
	mygo.Show(func() bool {
		g.t.viewVersion()
		return len(g.viewTracked().Filters) > 0
	}, func() {
		g.toolButton("清除筛选", "x", "清除筛选", false).OnClick(func() {
			g.view().Filters = nil
			g.s.filterStruct.Set(g.s.filterStruct.Peek() + 1)
			g.t.viewChanged()
		})
	})
}

func (g *gridView) sortPanel() {
	mygo.DynamicOn(func() int {
		g.s.active.Get()
		g.t.viewVersion()
		return g.s.sortStruct.Get() + len(g.viewTracked().Sorts)*10000
	}, func(int) {
		v := g.view()
		for i := range v.Sorts {
			idx := i
			s := v.Sorts[idx]
			g.fieldChoice("排序字段", func() string {
				g.t.viewVersion()
				cur := g.viewTracked()
				if idx < len(cur.Sorts) {
					return cur.Sorts[idx].Column
				}
				return ""
			}, "", nil, func(id string) {
				cur := g.view()
				if idx < len(cur.Sorts) {
					cur.Sorts[idx].Column = id
					g.s.sorts.Set(slices.Clone(cur.Sorts))
					g.t.viewChanged()
				}
			})
			label := "升序"
			if s.Descending {
				label = "降序"
			}
			dirSig := mygo.NewSignal(label)
			ui.Select(dirSig, []string{"升序", "降序"}, ui.FieldProps{AriaLabel: "排序方向", Size: ui.FieldSM}).OnChange(func() {
				cur := g.view()
				if idx < len(cur.Sorts) {
					cur.Sorts[idx].Descending = dirSig.Peek() == "降序"
					g.s.sorts.Set(slices.Clone(cur.Sorts))
					g.t.viewChanged()
				}
			})
			g.toolButton("移除排序 "+strconv.Itoa(idx+1), "x", "移除排序", false).OnClick(func() {
				cur := g.view()
				if idx < len(cur.Sorts) {
					cur.Sorts = slices.Delete(cur.Sorts, idx, idx+1)
					g.s.sorts.Set(slices.Clone(cur.Sorts))
					g.s.sortStruct.Set(g.s.sortStruct.Peek() + 1)
					g.t.viewChanged()
				}
			})
		}
		for _, f := range g.t.Fields {
			key := f.key()
			if !slices.ContainsFunc(v.Sorts, func(o mygo.SortOrder) bool { return o.Column == key }) {
				g.toolButton("添加排序", "plus", "添加排序", false).OnClick(func() {
					cur := g.view()
					cur.Sorts = append(cur.Sorts, mygo.SortOrder{Column: key})
					g.s.sorts.Set(slices.Clone(cur.Sorts))
					g.s.sortStruct.Set(g.s.sortStruct.Peek() + 1)
					g.t.viewChanged()
				})
				break
			}
		}
	})
}

type fieldForm struct {
	id      string
	name    *mygo.Signal[string]
	options *mygo.Signal[string]
	err     *mygo.Signal[string]
	kind    *mygo.Signal[Kind]
	open    *mygo.Signal[bool]
}

func (g *gridView) newField() { g.openFieldForm("", "", Text) }

func (g *gridView) openFieldForm(id, name string, kind Kind) {
	g.s.fieldForm.Set(&fieldForm{
		id:      id,
		name:    mygo.NewSignal(name),
		options: mygo.NewSignal(""),
		err:     mygo.NewSignal(""),
		kind:    mygo.NewSignal(kind),
		open:    mygo.NewSignal(true),
	})
}

func (g *gridView) fieldDialog() {
	types := []Kind{Text, Number, SingleSelect, MultiSelect, Person, Checkbox, Date, Rating, Progress, Currency, URL, Email, Phone, Location, Barcode, Attachment, Note}
	labels := make([]string, len(types))
	for i, k := range types {
		labels[i] = k.label()
	}

	mygo.DynamicOn(g.s.fieldForm.Get, func(form *fieldForm) {
		if form == nil {
			return
		}
		title := "新增字段"
		if form.id != "" {
			title = "修改字段/列"
		}
		kindLabelSig := mygo.NewSignal(form.kind.Peek().label())
		ui.Dialog(form.open, title, ui.DialogProps{Width: 360, Body: func() {
			ui.Field(form.name, ui.FieldProps{
				AriaLabel:   "字段名称",
				Placeholder: "字段名称",
				InvalidWhen: func() bool { return form.err.Get() != "" },
			}).AutoFocus()
			if form.id == "" {
				ui.Select(kindLabelSig, labels, ui.FieldProps{AriaLabel: "字段类型"}).OnChange(func() {
					if idx := slices.Index(labels, kindLabelSig.Peek()); idx >= 0 {
						form.kind.Set(types[idx])
					}
				})
				mygo.Show(func() bool {
					k := form.kind.Get()
					return k == SingleSelect || k == MultiSelect || k == Person
				}, func() {
					ui.Field(form.options, ui.FieldProps{AriaLabel: "可选项", Placeholder: "用顿号分隔选项"})
				})
			} else {
				mygo.Text(form.kind.Peek().label()).Style(mygostyle.Dynamic(func() mygostyle.Attr {
					th := g.theme()
					return mygostyle.Of(mygostyle.FontSize(th.Geo.Caption), mygostyle.TextColor(theme.Color(th.Colors.MutedForeground)))
				}))
			}
			mygo.Show(func() bool { return form.err.Get() != "" }, func() {
				mygo.Text(form.err).Role(mygo.RoleAlert).Style(mygostyle.TextColor(func() mygostyle.Color {
					return theme.Color(g.theme().Colors.Destructive)
				}))
			})
		}, Footer: func() {
			ui.Button("取消", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM}).OnClick(func() {
				form.open.Set(false)
			})
			ui.Button("确定", ui.ButtonProps{Size: ui.SizeSM}).OnClick(func() {
				g.saveField(form)
			})
		}})
	})
}

func (g *gridView) saveField(form *fieldForm) {
	name := strings.TrimSpace(form.name.Peek())
	if name == "" {
		form.err.Set("请输入字段名称")
		return
	}
	for _, f := range g.t.Fields {
		if f.key() != form.id && (strings.EqualFold(f.label(), name) || f.key() == name) {
			form.err.Set("已有同名字段")
			return
		}
	}
	if original := g.t.field(form.id); original != nil {
		original.ID = original.key()
		original.Name = name
	} else {
		field := Field{Name: name, Kind: form.kind.Peek()}
		if field.Kind == Currency {
			field.Precision = 2
		}
		for _, s := range strings.FieldsFunc(form.options.Peek(), func(r rune) bool { return r == '、' || r == ',' || r == '，' || r == '\n' }) {
			s = strings.TrimSpace(s)
			if s != "" && field.optionIndex(s) < 0 {
				field.Options = append(field.Options, Option{Name: s, Color: len(field.Options) % 10})
			}
		}
		g.t.Fields = append(g.t.Fields, field)
	}
	form.err.Set("")
	form.open.Set(false)
	g.t.changed()
}
