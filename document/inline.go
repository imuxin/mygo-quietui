package document

import (
	"strings"
	"time"
	"unicode/utf8"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

type textStyle struct {
	size, height float32
	weight       int
	align        mygo.Align
	strike       bool
	prefix       string
}

type inlineState struct {
	editing, focus bool
	run            int
	reminder       *Reminder
	file           *File
}

type inlineView struct {
	renderer
	state   *inlineState
	at      int
	objects map[int]mathBox
	size    float32
}

// String returns readable text including the original TeX and the names of inline objects.
func (rich RichText) String() string {
	var s strings.Builder
	for _, run := range rich {
		if run.Object != nil {
			s.WriteString(run.Object.String())
		} else {
			s.WriteString(run.Text)
		}
	}
	return s.String()
}

// View draws a standalone native paragraph. Text runs can be edited independently.
func (rich RichText) View(c *mygo.Context) mygo.Element {
	return newRenderer(c).rich(rich, textStyle{size: 15, height: 22})
}

func (r renderer) rich(runs RichText, style textStyle) mygo.Element {
	root := mygo.Column(r.c).MinWidth(0).FillWidth()
	state := mygo.Local(root, "inline", func() inlineState { return inlineState{} })
	reader := r.readingViewport()
	root.Children(func() {
		v := inlineView{renderer: r, state: state, size: style.size}
		if !r.editCell && r.editFocus != nil && *r.editFocus {
			state.editing, state.focus, state.run = true, true, 0
		}
		para := mygo.RichText(r.c).FillWidth().MinWidth(0).TextAlign(style.align).FontSize(style.size).
			FixedLineHeight(style.height).TextColor(r.ink).MinHeight(style.height)
		if style.weight != 0 {
			para.FontWeight(style.weight)
		}
		if style.strike {
			para.Strikethrough()
		}
		if !r.cell {
			para.Selectable()
			if len(runs) == 1 && runs[0].Object == nil && runs[0].Marks.Link == "" && (reader != nil || runs[0].Text == "") {
				para.Focusable()
				if runs[0].Text == "" {
					para.Label("空段落")
				}
				if para.DoubleClicked() || para.Focused() && para.Shortcut(0, mygo.KeyEnter) {
					state.editing, state.focus, state.run = true, true, 0
				}
			}
		}
		para.Children(func() {
			if style.prefix != "" {
				mygo.Text(r.c, style.prefix)
				v.at += utf8.RuneCountInString(style.prefix)
			}
			for i := 0; i < len(runs); i++ {
				run := &runs[i]
				if run.Object != nil {
					run.Object.inline(&v)
					continue
				}
				if url := run.Marks.Link; url != "" {
					end := i + 1
					for end < len(runs) && runs[end].Object == nil && runs[end].Marks.Link == url {
						end++
					}
					v.link(runs[i:end], !r.editCell && !state.editing)
					i = end - 1
					continue
				}
				part := mygo.RichText(r.c, markedSpan(r, *run, style.size))
				v.at += utf8.RuneCountInString(run.Text)
				if !r.cell && part.DoubleClicked() {
					state.editing, state.focus, state.run = true, true, i
				}
			}
		})
		if len(v.objects) > 0 {
			para.DrawObjects(func(p *mygo.Painter, at int, box mygo.Rect) {
				if eq, ok := v.objects[at]; ok {
					eq.paint(p, box, r.ink)
				}
			})
		}
		plain := len(runs) == 1 && runs[0].Object == nil && runs[0].Marks.Link == ""
		if (r.editCell || state.editing) && plain {
			para.Hidden(true)
		}
		if r.editCell || state.editing {
			for i := range runs {
				if runs[i].Object != nil || (!r.editCell && i != state.run) {
					continue
				}
				takeFocus := state.focus || (r.editFocus != nil && *r.editFocus)
				weight := style.weight
				if weight == 0 && runs[i].Marks.Bold {
					weight = 700
				}
				runStyle := style
				runStyle.weight = weight
				var input mygo.Element
				if reader != nil {
					input = r.editRun(reader, root, i, &runs[i], runStyle, takeFocus)
				} else {
					// Seamless in-place text editor matching Quiet's document/cell
					// prose: no box, border or focus halo, exact same line metrics.
					input = mygo.TextAreaBase(r.c, &runs[i].Text).FillWidth().MinWidth(0).Lines(1, 32).
						FontSize(runStyle.size).FixedLineHeight(runStyle.height).TextAlign(runStyle.align).
						TextColor(r.ink).CaretColor(r.ink).SelectionColor(theme.Color(r.t.Colors.Selection)).
						Background(mygo.Transparent).Padding(0).BorderWidth(0).FocusRing(false).Label("编辑文字")
					if runStyle.weight != 0 {
						input.FontWeight(runStyle.weight)
					}
					if r.editCell && r.editTable != nil {
						table := r.editTable
						input.OnTextKey(func(k mygo.TextKey) bool {
							if k.Key == mygo.KeyTab {
								table.stepCell(k.Mods&mygo.Shift == 0)
								return true
							}
							return false
						})
					}
				}
				if takeFocus {
					input.Focus(mygo.FocusOptions{PreventScroll: reader != nil})
					if reader == nil {
						end := utf8.RuneCountInString(runs[i].Text)
						input.SetTextSelection(end, end)
					}
					state.focus = false
					if r.editFocus != nil {
						*r.editFocus = false
					}
				}
				if !r.editCell {
					finish := input.Shortcut(0, mygo.KeyEscape) || input.Shortcut(mygo.Cmd, mygo.KeyEnter)
					if finish || input.PressedOutside() {
						state.editing = false
						if finish {
							para.Hidden(false).Focus(mygo.FocusOptions{PreventScroll: reader != nil})
						}
					}
				}
			}
		}
		if rem := state.reminder; rem != nil {
			mygo.Row(r.c).Wrap().Gap(6).Children(func() {
				mygo.DateInput(r.c, &rem.At).Label("提醒日期")
				if !rem.WholeDay {
					mygo.TimeInput(r.c, &rem.At).Label("提醒时间")
				}
				ui.Checkbox(r.c, &rem.WholeDay, "全天")
				if tool(r.c, "完成").Clicked() {
					state.reminder = nil
				}
			})
		}
		if file := state.file; file != nil {
			file.preview(r)
		}
	})
	return root
}

func markedSpan(r renderer, run Run, size float32) mygo.Span {
	m := run.Marks
	s := mygo.Span{Text: run.Text, Color: m.Color, Background: m.Background, Italic: m.Italic, Underline: m.Underline, Strikethrough: m.Strike}
	if m.Link != "" && s.Color.A == 0 {
		s.Color = theme.Color(r.t.Colors.Link)
	}
	if m.Bold {
		s.Weight = 700
	}
	if m.Code {
		s.Font, s.Size, s.Radius, s.PaddingX = "monospace", size*.92, 3, 4
		if s.Background.A == 0 {
			s.Background = theme.Color(r.t.Colors.Code)
		}
	}
	return s
}

func activated(el mygo.Element, role mygo.Role, hint string) bool {
	el.Focusable().Role(role).Cursor(mygo.CursorPointer)
	if hint != "" {
		el.Tooltip(hint)
	}
	return el.Clicked() || el.Shortcut(0, mygo.KeyEnter) || (role == mygo.RoleButton && el.Shortcut(0, mygo.KeySpace))
}

func tool(c *mygo.Context, label string) mygo.Element {
	return ui.Button(c, label, ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS})
}

func (v *inlineView) chip(label string, ink, fill mygo.Color) mygo.Element {
	el := mygo.RichText(v.c, mygo.Span{Text: label, Color: ink, Background: fill, PaddingX: 5, PaddingY: 1, Radius: 4, Weight: 500})
	v.at += utf8.RuneCountInString(label)
	return el
}

func (b Button) String() string {
	if b.Label != "" {
		return b.Label
	}
	switch b.Action {
	case DuplicatePage:
		return "创建副本"
	case FollowPage:
		return "关注文档更新"
	default:
		return "打开链接"
	}
}
func (b Button) inline(v *inlineView) {
	ink, fill := b.Ink, b.Fill
	if ink.A == 0 {
		ink = theme.Color(v.t.Colors.Link)
	}
	if fill.A == 0 {
		fill = ink.Alpha(.12)
	}
	el := v.chip(b.String(), ink, fill)
	if b.Activate == nil && (b.Action != OpenLink || b.Source == "") {
		return
	}
	if activated(el, mygo.RoleButton, b.Source) {
		if b.Activate != nil {
			b.Activate()
		} else {
			v.c.OpenURL(b.Source)
		}
	}
}

func (l DocLink) String() string { return "@" + l.Title }
func (l DocLink) inline(v *inlineView) {
	ink := theme.Color(v.t.Colors.Link)
	el := v.chip(l.String(), ink, ink.Alpha(.09))
	if v.page != nil && v.page.OpenDocument != nil && activated(el, mygo.RoleLink, l.Title) {
		v.page.OpenDocument(l.ID)
	}
}

func (d *Reminder) String() string {
	if d.WholeDay {
		return d.At.Format("2006年1月2日")
	}
	return d.At.Format("2006年1月2日 15:04")
}
func (d *Reminder) inline(v *inlineView) {
	color := v.t.Colors.Link
	remaining := d.At.Sub(v.c.Now())
	if remaining < 0 {
		color = v.t.Colors.Destructive
	} else if remaining < 7*24*time.Hour {
		color = v.t.Colors.Warning
	}
	ink := theme.Color(color)
	if activated(v.chip(d.String(), ink, ink.Alpha(.11)), mygo.RoleButton, "修改提醒日期") {
		if d.Edit != nil {
			d.Edit()
		} else if v.state.reminder == d {
			v.state.reminder = nil
		} else {
			v.state.reminder = d
		}
	}
}

func (o OtherInline) String() string {
	if o.Label != "" {
		return o.Label
	}
	if o.XML != "" {
		return o.XML
	}
	return "<" + o.Tag + ">"
}
func (o OtherInline) inline(v *inlineView) {
	v.chip(o.String(), theme.Color(v.t.Colors.MutedForeground), theme.Color(v.t.Colors.Muted)).Tooltip(o.XML)
}

func (e Equation) String() string { return string(e) }
func (e Equation) inline(v *inlineView) {
	// Cache the measured expression on its native inline element, including the font and size.
	el := mygo.RichText(v.c)
	type cached struct {
		source, font string
		size         float32
		box          mathBox
		valid        bool
	}
	cache := mygo.Local(el, "formula", func() cached { return cached{} })
	font := v.c.Theme().Font
	if cache.source != string(e) || cache.font != font || cache.size != v.size {
		cache.source, cache.font, cache.size = string(e), font, v.size
		cache.box, cache.valid = layoutMath(v.c, string(e), v.size*1.08)
	}
	el.Tooltip(string(e)).Label(string(e))
	if !cache.valid {
		el.Children(func() { mygo.Text(v.c, string(e)).Font("monospace") })
		v.at += utf8.RuneCountInString(string(e))
		return
	}
	box := cache.box
	el.Children(func() {
		mygo.RichText(v.c, mygo.Span{Text: "\uFFFC", ObjectWidth: box.width, ObjectHeight: box.up, ObjectDescent: box.down})
	})
	if v.objects == nil {
		v.objects = make(map[int]mathBox)
	}
	v.objects[v.at] = box
	v.at++
}
