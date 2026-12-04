package database

import (
	"slices"
	"strings"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

type cellEdit struct {
	record, field, text, search, err string
	date                             time.Time
	draft                            *mygo.TextBuffer
	inDetail, open, focus, typed     bool
}

func (g *gridView) startEdit(r *Record, f *Field, detail bool) {
	if f.readOnly() || f.Kind == Rating {
		return
	}
	v := r.Values[f.key()]
	if f.Kind == Checkbox {
		_ = g.t.SetCell(r.ID, f.key(), !checked(v))
		return
	}
	if f.Kind == Note && page(v) != (Page{}) {
		g.s.detail = r.ID
		detail = true
	}
	ed := &cellEdit{record: r.ID, field: f.key(), text: f.display(v), inDetail: detail, open: true, focus: true}
	switch f.Kind {
	case Date:
		d, err := time.Parse(time.DateOnly, ed.text)
		if err != nil {
			d = time.Now()
		}
		ed.date = d
	case Note, SingleSelect, MultiSelect, Person, Link, Attachment:
		// These editors commit explicit choices or edit the note body directly.
	default:
		// A buffer holds native input even before the next frame builds the field.
		ed.draft = mygo.NewTextBuffer(ed.text)
	}
	g.s.edit = ed
}
func (g *gridView) writeEdit(ed *cellEdit, value any) bool {
	if err := g.t.SetCell(ed.record, ed.field, value); err != nil {
		ed.err = err.Error()
		return false
	}
	return true
}
func (g *gridView) endEdit(ed *cellEdit, refocus bool) {
	ed.open = false
	if g.s.edit == ed {
		g.s.edit = nil
		if refocus {
			g.s.focusGrid = !ed.inDetail
		}
	}
}
func (g *gridView) finish(ed *cellEdit, value any) bool {
	if !g.writeEdit(ed, value) {
		return false
	}
	g.endEdit(ed, true)
	return true
}
func (g *gridView) leaveText(ed *cellEdit, unmounted bool) {
	if !ed.open { // Enter, Tab, Escape, or an earlier blur settled this edit.
		return
	}
	if unmounted {
		// Other blocks may already have drawn the old value in this frame.
		defer g.c.Invalidate()
	}
	value := ed.draft.String()
	if !unmounted || value != ed.text {
		if !g.writeEdit(ed, value) {
			return
		}
	}
	g.endEdit(ed, false)
}
func (g *gridView) editCell(anchor mygo.Element, r *Record, f *Field, ed *cellEdit) {
	c := g.c
	if ed.draft != nil {
		// Match Quiet's cell editor: borderless text directly inside the cell's
		// single 2pt blue frame (or the detail drawer's 1pt value box), with
		// caret at the end and numeric columns right-aligned.
		var in mygo.Element
		if !ed.inDetail && f.Kind == Text && g.v.RowHeight > 44 {
			in = mygo.TextAreaBufferBase(c.Key(ed), ed.draft).Grow(1).MinWidth(0).FillHeight().PaddingY(6)
		} else {
			in = mygo.TextInputBufferBase(c.Key(ed), ed.draft).Grow(1).MinWidth(0)
			if ed.inDetail {
				in.Height(34)
			} else {
				in.FillHeight()
			}
		}
		if f.numeric() {
			in.TextAlign(mygo.End)
		}
		in.FontSize(g.style.Geo.Body).TextColor(theme.Color(g.style.Colors.Foreground)).
			Label("编辑" + f.label()).Invalid(ed.err != "").Tooltip(ed.err).FocusRing(false).
			CaretColor(theme.Color(g.style.Colors.Foreground)).SelectionColor(theme.Color(g.style.Colors.Selection))
		if ed.focus {
			in.Focus()
			end := ed.draft.Len()
			in.SetTextSelection(end, end)
			ed.focus = false
		}
		in.OnTextKey(func(k mygo.TextKey) bool {
			switch k.Key {
			case mygo.KeyEscape:
				g.endEdit(ed, true)
				return true
			case mygo.KeyEnter:
				if f.Kind == Text && k.Mods&mygo.Shift != 0 {
					return false
				}
				if g.finish(ed, k.Text()) && !ed.inDetail {
					g.stepRow(1)
				}
				return true
			case mygo.KeyTab:
				if g.finish(ed, k.Text()) && !ed.inDetail {
					d := 1
					if k.Mods&mygo.Shift != 0 {
						d = -1
					}
					g.step(d)
				}
				return true
			}
			return false
		})
		if in.FocusLeft() && g.s.edit == ed {
			g.leaveText(ed, false)
		}
		in.OnUnmount(func() { g.leaveText(ed, true) })
		return
	}
	if f.Kind == Note && ed.inDetail && page(r.Values[f.key()]) != (Page{}) {
		g.noteEditor(r, f)
		return
	}
	g.valueView(r, f, false)
	panel := mygo.PopoverBase(c, anchor, &ed.open, func(p mygo.Element) {
		w, h := c.Size()
		p.Column().Width(min(292, max(0, w-16))).MaxHeight(max(80, h-24)).AttachEdgeMargin(8).MarginY(3).Gap(8).Role(mygo.RoleDialog).Label("编辑" + f.label())
		g.popoverFace(p)
		p.Padding(10)
		switch f.Kind {
		case SingleSelect, MultiSelect, Person, Link:
			g.optionEditor(r, f, ed)
		case Date:
			in := ui.Field(c, &ed.text, ui.FieldProps{AriaLabel: "输入日期", Placeholder: "YYYY-MM-DD", Invalid: ed.err != ""})
			if in.Submitted() {
				g.finish(ed, ed.text)
			}
			if mygo.Calendar(c, &ed.date).Label("选择日期").Changed() {
				g.finish(ed, ed.date.Format(time.DateOnly))
			}
			if g.toolButton("清除日期", "x", "清除日期", false).Clicked() {
				g.finish(ed, nil)
			}
		case Attachment:
			g.fileEditor(r, f, ed)
		case Note:
			g.notePicker(r, f, ed)
		}
		if ed.err != "" {
			mygo.Text(c, ed.err).Role(mygo.RoleAlert).TextColor(theme.Color(g.style.Colors.Destructive))
		}
	})
	anchor.HasPopup(mygo.PopupDialog).Expanded(ed.open)
	if panel.Valid() {
		anchor.Controls(panel)
	}
	if !ed.open && g.s.edit == ed {
		g.s.edit = nil
	}
}
func (g *gridView) optionEditor(r *Record, f *Field, ed *cellEdit) {
	c := g.c
	prompt := "查找或创建选项"
	if f.Kind == Link {
		prompt = "搜索记录"
	}
	search := ui.Field(c, &ed.search, ui.FieldProps{AriaLabel: prompt, Placeholder: prompt, Size: ui.FieldSM})
	if ed.focus {
		search.Focus()
		ed.focus = false
	}
	typed := strings.TrimSpace(ed.search)
	list := mygo.Scroll(c).MaxHeight(200).MinHeight(0)
	list.Children(func() {
		choice := func(id, label string) {
			if !strings.Contains(strings.ToLower(label), strings.ToLower(typed)) {
				return
			}
			s := names(r.Values[f.key()])
			on := slices.Contains(s, id)
			b := mygo.ButtonBase(c).Label(label).Height(g.style.Geo.MenuRow).FillWidth().Justify(mygo.Start).Gap(6).PaddingX(6).Radius(g.style.Geo.RowRadius)
			if b.Hovered() || b.FocusVisible() {
				b.Background(theme.Color(g.style.Colors.Accent))
			}
			b.Children(func() {
				if f.Kind == Link {
					ui.Badge(c, label).AlignSelf(mygo.Center)
				} else {
					g.chip(f, label)
				}
				mygo.Box(c).Grow(1)
				if on {
					mygo.Text(c, "✓").AccessHidden(true)
				}
			})
			if b.Clicked() {
				g.pick(r, f, ed, id)
			}
		}
		if f.Kind == Link {
			if f.Relation != nil {
				for i := range f.Relation.Records {
					other := &f.Relation.Records[i]
					choice(other.ID, f.Relation.title(other))
				}
			}
		} else {
			for _, o := range f.Options {
				choice(o.Name, o.Name)
			}
		}
	})
	if typed != "" && f.Kind != Link {
		create := f.optionIndex(typed) < 0
		activate := false
		if create {
			activate = g.toolButton("创建选项 "+typed, "plus", "创建 “"+typed+"”", false).Clicked()
		}
		if activate || search.Submitted() {
			if create {
				f.Options = append(f.Options, Option{Name: typed, Color: len(f.Options) % 10})
			}
			g.pick(r, f, ed, typed)
			ed.search = ""
		}
	}
	if f.Kind != SingleSelect {
		if g.toolButton("完成选择", "check", "完成", false).Clicked() {
			g.endEdit(ed, true)
		}
	} else if r.Values[f.key()] != nil && g.toolButton("清除选项", "x", "清除选项", false).Clicked() {
		g.finish(ed, nil)
	}
}
func (g *gridView) pick(r *Record, f *Field, ed *cellEdit, id string) {
	if f.Kind == SingleSelect {
		g.finish(ed, id)
		return
	}
	selected := slices.Clone(names(r.Values[f.key()]))
	if i := slices.Index(selected, id); i >= 0 {
		selected = slices.Delete(selected, i, i+1)
	} else {
		selected = append(selected, id)
	}
	if err := g.t.SetCell(r.ID, f.key(), selected); err != nil {
		ed.err = err.Error()
	}
}
func (g *gridView) fileEditor(r *Record, f *Field, ed *cellEdit) {
	c := g.c
	items := files(r.Values[f.key()])
	for i, a := range items {
		mygo.Row(c).FillWidth().Gap(4).AlignItems(mygo.Center).Children(func() {
			if g.props.OpenFile != nil {
				if g.toolButton("打开附件 "+a.title(), "paperclip", a.title(), false).Clicked() {
					g.props.OpenFile(a)
				}
			} else {
				mygo.Text(c, a.title()).SingleLine().MinWidth(0).Grow(1).Tooltip(a.Path)
			}
			if g.toolButton("移除附件 "+a.title(), "x", "", false).Clicked() {
				_ = g.t.SetCell(r.ID, f.key(), slices.Delete(slices.Clone(items), i, i+1))
			}
		})
	}
	in := ui.Field(c, &ed.search, ui.FieldProps{AriaLabel: "附件路径", Placeholder: "文件路径", Size: ui.FieldSM})
	add := g.toolButton("添加附件", "plus", "添加附件", false)
	if (add.Clicked() || in.Submitted()) && strings.TrimSpace(ed.search) != "" {
		a := File{Path: strings.TrimSpace(ed.search)}
		a.Name = a.title()
		_ = g.t.SetCell(r.ID, f.key(), append(slices.Clone(items), a))
		ed.search = ""
	}
}
func (g *gridView) notePicker(r *Record, f *Field, ed *cellEdit) {
	c := g.c
	field := ui.Field(c, &ed.search, ui.FieldProps{AriaLabel: "搜索笔记", Placeholder: "搜索笔记", Size: ui.FieldSM})
	if ed.focus {
		field.Focus()
		ed.focus = false
	}
	choose := func(p Page) {
		if g.finish(ed, p) {
			g.s.detail = r.ID
			g.startEdit(g.t.record(r.ID), f, true)
			g.s.focusGrid = false
		}
	}
	if g.toolButton("新建笔记", "plus", "新建笔记", false).Clicked() {
		choose(Page{Title: g.t.title(r)})
		return
	}
	for _, p := range g.props.Pages {
		if strings.Contains(strings.ToLower(p.title()), strings.ToLower(ed.search)) && g.toolButton("关联笔记 "+p.title(), "doc", p.title(), false).Clicked() {
			choose(p)
			return
		}
	}
}
func (g *gridView) noteEditor(r *Record, f *Field) {
	p := page(r.Values[f.key()])
	mygo.Column(g.c).Grow(1).MinWidth(0).Gap(6).Children(func() {
		mygo.Text(g.c, p.title()).FontWeight(500)
		if g.props.OpenPage != nil {
			if g.toolButton("整页打开", "maximize", "整页打开", false).Clicked() {
				g.props.OpenPage(p)
			}
		}
		if ui.Textarea(g.c, &p.Body, ui.FieldProps{AriaLabel: "笔记正文", Placeholder: "写下笔记…"}).Height(108).Changed() {
			_ = g.t.SetCell(r.ID, f.key(), p)
		}
	})
}
func (g *gridView) drawer(width float32) {
	c := g.c
	r := g.t.record(g.s.detail)
	if r == nil {
		return
	}
	if width <= 0 {
		width, _ = c.Size()
	}
	drawerWidth := min(float32(560), width*.68)
	if width < 600 {
		drawerWidth = width
	}
	p := mygo.Column(c).Key("record panel").Absolute().Top(0).Right(0).Bottom(0).Width(drawerWidth).MinWidth(0).Role(mygo.RoleRegion).Label("记录详情")
	theme.Surface(p, theme.Color(g.style.Colors.Popover), 0)
	theme.ApplyShadow(p, g.style.Shadows.Sheet)
	close := func() { g.s.detail = ""; g.s.edit = nil; g.s.focusGrid = true }
	p.Children(func() {
		mygo.Row(c).Height(44).PaddingX(12).Gap(6).AlignItems(mygo.Center).Shrink(0).Children(func() {
			mygo.Text(c, "记录详情").FontSize(g.style.Geo.Caption).TextColor(theme.Color(g.style.Colors.MutedForeground)).Grow(1)
			if g.toolButton("关闭记录详情", "x", "", false).Clicked() {
				close()
			}
		})
		mygo.Scroll(c).Grow(1).MinHeight(0).Padding(4, 16, 16, 16).Children(func() {
			mygo.Text(c, g.t.title(r)).Role(mygo.RoleHeading).Level(2).FontSize(20).FontWeight(600).MarginY(8)
			for i := range g.t.Fields {
				f := &g.t.Fields[i]
				mygo.Row(c).Key(f.key()).MinHeight(40).PaddingY(4).Gap(8).AlignItems(mygo.Center).Children(func() {
					mygo.Text(c, f.label()).Width(min(108, drawerWidth*.28)).SingleLine().TextColor(theme.Color(g.style.Colors.MutedForeground))
					ed := g.s.edit
					if ed != nil && ed.inDetail && ed.record == r.ID && ed.field == f.key() {
						border := theme.Color(g.style.Colors.Link)
						if ed.err != "" {
							border = theme.Color(g.style.Colors.Destructive)
						}
						container := mygo.Row(c).Grow(1).MinWidth(0).MinHeight(36).PaddingX(8).AlignItems(mygo.Center).Gap(4).
							Radius(g.style.Geo.RowRadius).Border(1, border)
						container.Children(func() { g.editCell(container, r, f, ed) })
						return
					}
					if f.readOnly() {
						mygo.Row(c).Grow(1).Gap(4).Children(func() { g.valueView(r, f, false) })
						return
					}
					if f.Kind == Checkbox || f.Kind == Rating {
						g.valueView(r, f, true)
						return
					}
					b := mygo.ButtonBase(c).Grow(1).MinWidth(0).MinHeight(32).PaddingX(6).Gap(4).Justify(mygo.Start).Label("编辑详情 " + f.label())
					if b.Hovered() {
						b.Background(theme.Color(g.style.Colors.Accent)).Radius(4)
					}
					b.Children(func() {
						if r.Values[f.key()] == nil && f.Kind != Note {
							mygo.Text(c, "—").TextColor(theme.Color(g.style.Colors.MutedForeground))
						} else {
							g.valueView(r, f, false)
						}
					})
					if b.Clicked() {
						g.startEdit(r, f, true)
					}
					if link := href(f, f.display(r.Values[f.key()])); link != "" {
						btn := g.toolButton("打开"+f.label(), "ft-link", "", false).Role(mygo.RoleLink)
						if btn.Clicked() {
							c.OpenURL(link)
						}
					}
				})
			}
		})
	})
	if p.Shortcut(0, mygo.KeyEscape) && g.s.edit == nil {
		close()
	}
}
