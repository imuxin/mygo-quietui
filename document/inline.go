package document

import (
	"strings"
	"time"
	"unicode/utf8"

	mygostyle "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type textStyle struct {
	size, height float32
	weight       int
	align        mygostyle.Alignment
	strike       func() bool
	prefix       func() string
}

type inlineState struct {
	editing  *mygo.Signal[bool]
	focus    bool
	run      *mygo.Signal[int]
	reminder *mygo.Signal[*Reminder]
	file     *mygo.Signal[*File]
	rev      *mygo.Signal[uint64]
}

type inlineView struct {
	renderer
	state  *inlineState
	curObj InlineObject
	at     int
	size   float32
	height float32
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
func (rich RichText) View() mygo.Element {
	if mygo.Current() == nil {
		return mygo.Element{}
	}
	return newRenderer().rich(rich, textStyle{size: 15, height: 22})
}

func (r renderer) rich(runs RichText, st textStyle) mygo.Element {
	root := mygo.Column().Style(mygostyle.MinWidth(0), mygostyle.Width(mygostyle.Fill))
	initialEdit := !r.cell && r.editFocus.peek()
	state := &inlineState{
		editing:  mygo.NewSignal(initialEdit),
		focus:    initialEdit,
		run:      mygo.NewSignal(0),
		reminder: mygo.NewSignal[*Reminder](nil),
		file:     mygo.NewSignal[*File](nil),
		rev:      mygo.NewSignal[uint64](0),
	}
	reader := r.viewport
	isEditCell := func() bool { return r.editCell != nil && r.editCell() }
	isEditing := func() bool { return isEditCell() || state.editing.Get() }
	plain := len(runs) == 1 && runs[0].Object == nil && runs[0].Marks.Link == ""

	root.Children(func() {
		v := inlineView{renderer: r, state: state, size: st.size, height: st.height}
		paraAttrs := []mygostyle.Attr{
			mygostyle.Width(mygostyle.Fill),
			mygostyle.MinWidth(0),
			mygostyle.TextAlign(st.align),
			mygostyle.FontSize(st.size),
			mygostyle.FixedLineHeight(st.height),
			mygostyle.TextColor(r.inkColor),
			mygostyle.MinHeight(st.height),
		}
		if st.weight != 0 {
			paraAttrs = append(paraAttrs, mygostyle.FontWeight(st.weight))
		}
		if st.strike != nil {
			paraAttrs = append(paraAttrs, mygostyle.Strikethrough(st.strike))
		}

		type editableRun struct {
			idx int
			el  mygo.Element
		}
		var editableRuns []editableRun
		var para mygo.Element
		var spacing func() []float32
		if st.align == Justified {
			spacing = paragraphSpacing(root, func() RichText { state.rev.Get(); return runs }, LineMetrics{Size: st.size, Height: st.height, Weight: max(400, st.weight)})
		}
		para = mygo.RichText(func() {
			if st.prefix != nil {
				mygo.Text(st.prefix)
			}
			for i := 0; i < len(runs); i++ {
				run := &runs[i]
				if eq, ok := run.Object.(Equation); ok && r.cell && r.editTable != nil {
					source := mygo.NewSignal(string(eq))
					inlineEquation(source, st.height, func(next string) {
						r.editTable.checkpoint()
						run.Object = Equation(next)
						source.Set(next)
						r.editTable.bump()
					})
					v.at += utf8.RuneCountInString(string(eq))
					continue
				}
				if run.Object != nil {
					v.curObj = run.Object
					run.Object.inline(&v)
					v.curObj = nil
					continue
				}
				if url := run.Marks.Link; url != "" {
					start := i
					end := i + 1
					for end < len(runs) && runs[end].Object == nil && runs[end].Marks.Link == url {
						end++
					}
					group := runs[start:end]
					groupIdx := start
					mygo.Show(func() bool {
						state.rev.Get()
						return len(group) > 0 && group[0].Marks.Link != ""
					}, func() {
						v.link(group, groupIdx, func() bool { return !isEditing() })
					}, func() {
						for j := range group {
							idx := start + j
							mygo.Text(func() string {
								state.rev.Get()
								return runs[idx].Text
							}).Style(markedRunAttr(r, &runs[idx], st.size, state.rev))
						}
					})
					v.at += utf8.RuneCountInString(group.String())
					i = end - 1
					continue
				}
				idx := i
				var part mygo.Element
				if spacing != nil {
					start := v.at
					part = mygo.Spans(func() []mygo.Span { state.rev.Get(); return spacedRun(runs[idx].Text, start, spacing()) })
				} else {
					part = mygo.Text(func() string { state.rev.Get(); return runs[idx].Text })
				}
				part.Style(markedRunAttr(r, &runs[idx], st.size, state.rev))
				v.at += utf8.RuneCountInString(run.Text)
				if run.Marks.Comment != "" {
					ui.Tooltip(part, run.Marks.Comment)
				}
				if !r.cell {
					editableRuns = append(editableRuns, editableRun{idx: idx, el: part})
				}
			}
		}).Style(paraAttrs...).Hidden(func() bool { return isEditing() && plain })

		if !r.cell {
			para.Selectable()
			var lastClickAt time.Time
			var lastClickPt mygo.Point
			para.OnPointer(func(e mygo.PointerEvent) {
				if e.Kind != mygo.PointerPress || e.Button != 0 {
					return
				}
				now := mygo.Current().Now()
				double := e.Clicks >= 2
				if !double && !lastClickAt.IsZero() && now.Sub(lastClickAt) <= 400*time.Millisecond {
					dx, dy := e.Window.X-lastClickPt.X, e.Window.Y-lastClickPt.Y
					if dx*dx+dy*dy <= 16 {
						double = true
					}
				}
				if double {
					lastClickAt = time.Time{}
				} else {
					lastClickAt = now
					lastClickPt = e.Window
					return
				}
				idx := -1
				if plain {
					idx = 0
				} else {
					for _, er := range editableRuns {
						if er.el.Bounds().Contains(e.Window) {
							idx = er.idx
							break
						}
					}
				}
				if idx >= 0 {
					state.focus = true
					state.run.Set(idx)
					state.editing.Set(true)
				}
			})
			if plain && (reader != nil || runs[0].Text == "") {
				para.Focusable()
				if runs[0].Text == "" {
					para.Label(locale.EmptyParagraph())
				}
				para.OnShortcut(0, mygo.KeyEnter, func() {
					if para.Focused() {
						state.focus = true
						state.run.Set(0)
						state.editing.Set(true)
					}
				})
			}
		} else if !hasInlineRunInteractive(runs) {
			para.PassThrough(true)
		}

		mygo.Show(isEditing, func() {
			mygo.DynamicOn(func() int {
				active := state.run.Get()
				if isEditCell() {
					return -1
				}
				return active
			}, func(activeRun int) {
				for i := range runs {
					if runs[i].Object != nil || (activeRun >= 0 && i != activeRun) {
						continue
					}
					idx := i
					wantFocus := state.focus
					if !wantFocus && r.editFocus.peek() && (r.editPaneFocused == nil || r.editPaneFocused()) {
						wantFocus = true
					}
					weight := st.weight
					if weight == 0 && runs[idx].Marks.Bold {
						weight = 700
					}
					runStyle := st
					runStyle.weight = weight
					var input mygo.Element
					if reader != nil {
						input = r.editRun(reader, idx, &runs[idx], runStyle, wantFocus, state.rev)
						if wantFocus {
							state.focus = false
							r.editFocus.claim()
						}
					} else {
						// Seamless in-place text editor matching Quiet's document/cell
						// prose: no box, border or focus halo, exact same line metrics.
						textSig := mygo.NewSignal(runs[idx].Text)
						ta := mygo.TextAreaBase(textSig).Lines(1, 32).OnChange(func() {
							if r.editTable != nil {
								r.editTable.beforeTyping()
							}
							runs[idx].Text = textSig.Peek()
							if r.editTable != nil {
								r.editTable.notifyChange()
							}
							if r.reader != nil && r.parent != nil {
								if _, ok := blockHeading(r.parent.Content); ok {
									r.parent.bump()
									r.page.bump()
								}
							}
							state.rev.Set(state.rev.Peek() + 1)
						})
						if r.editCell != nil && r.editTable != nil {
							table := r.editTable
							ta.ObserveInput(func(ev mygo.InputEvent) {
								if ev.Kind != mygo.InputCommand || ev.Text != "selectAll" {
									return
								}
								lo, hi := ta.TextSelection()
								if lo == 0 && hi == utf8.RuneCountInString(textSig.Peek()) {
									mygo.Current().Post(func() {
										if ta.Valid() {
											table.Select(0, 0, table.Rows()-1, table.Columns()-1)
											if r.focusGrid != nil {
												r.focusGrid()
											}
										}
									})
								}
							})
							ta.OnTextKey(func(k mygo.TextKey) bool {
								if k.Key == mygo.KeyA && k.Mods == mygo.Cmd {
									lo, hi := ta.TextSelection()
									if lo == 0 && hi == utf8.RuneCountInString(textSig.Peek()) {
										table.Select(0, 0, table.Rows()-1, table.Columns()-1)
										if r.focusGrid != nil {
											r.focusGrid()
										}
										return true
									}
								}
								if k.Key == mygo.KeyTab {
									table.stepCell(k.Mods&mygo.Shift == 0)
									return true
								}
								return false
							})
						}
						attrs := []mygostyle.Attr{
							mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0),
							mygostyle.FontSize(runStyle.size), mygostyle.FixedLineHeight(runStyle.height),
							mygostyle.TextAlign(runStyle.align),
							mygostyle.TextColor(r.inkColor), mygostyle.CaretColor(r.inkColor),
							mygostyle.SelectionColor(func() mygostyle.Color { return theme.Color(r.theme().Colors.Selection) }),
							mygostyle.Background(mygostyle.Transparent), mygostyle.Padding(0), mygostyle.BorderWidth(0),
						}
						if runStyle.weight != 0 {
							attrs = append(attrs, mygostyle.FontWeight(runStyle.weight))
						}
						input = ta.Style(attrs...).FocusRing(false).Label(locale.EditText())
						if r.editDrag != nil {
							input.OnPointer(r.editDrag)
						}
						if wantFocus {
							end := utf8.RuneCountInString(runs[idx].Text)
							ta.SetTextSelection(end, end)
							ta.AutoFocus()
							state.focus = false
							r.editFocus.claim()
						}
					}
					if r.editCell == nil {
						finish := func() {
							state.editing.Set(false)
							para.Focus(mygo.FocusOptions{PreventScroll: reader != nil})
						}
						input.OnShortcut(0, mygo.KeyEscape, finish)
						input.OnShortcut(mygo.Cmd, mygo.KeyEnter, finish)
						input.OnPressOutside(func() {
							state.editing.Set(false)
						})
					}
				}
			})
		})

		mygo.DynamicOn(state.reminder.Get, func(rem *Reminder) {
			if rem == nil {
				return
			}
			atSig := mygo.NewSignal(rem.At)
			wholeSig := mygo.NewSignal(rem.WholeDay)
			mygo.Watch(atSig.Get, func(t, _ time.Time) {
				rem.At = t
				state.rev.Set(state.rev.Peek() + 1)
			})
			mygo.Watch(wholeSig.Get, func(w, _ bool) {
				rem.WholeDay = w
				state.rev.Set(state.rev.Peek() + 1)
			})
			mygo.Row().Style(mygostyle.Wrap(true), mygostyle.Gap(6)).Children(func() {
				mygo.DateInput(atSig).Label(locale.ReminderDate())
				mygo.Show(func() bool { return !wholeSig.Get() }, func() {
					mygo.TimeInput(atSig).Label(locale.ReminderTime())
				})
				ui.Checkbox(wholeSig, locale.AllDay())
				tool(locale.Done()).OnClick(func() {
					state.reminder.Set(nil)
				})
			})
		})

		mygo.DynamicOn(state.file.Get, func(file *File) {
			if file != nil {
				file.preview(r)
			}
		})
	})
	return root
}

func hasInlineRunInteractive(runs RichText) bool {
	for _, run := range runs {
		switch run.Object.(type) {
		case Button, *Button, DocLink, *Reminder, OtherInline:
			return true
		}
	}
	return false
}

func markedRunAttr(r renderer, run *Run, size float32, rev *mygo.Signal[uint64]) mygostyle.Attr {
	return mygostyle.Dynamic(func() mygostyle.Attr {
		if rev != nil {
			rev.Get()
		}
		m := run.Marks
		attrs := []mygostyle.Attr{
			mygostyle.Italic(m.Italic),
			mygostyle.Underline(m.Underline || m.Comment != ""),
			mygostyle.Strikethrough(m.Strike),
		}
		if m.Color.A > 0 {
			attrs = append(attrs, mygostyle.TextColor(m.Color))
		} else if m.Link != "" {
			attrs = append(attrs, mygostyle.TextColor(theme.Color(r.theme().Colors.Link)))
		}
		if m.Bold {
			attrs = append(attrs, mygostyle.FontWeight(700))
		}
		if m.Code {
			bg := m.Background
			if bg.A == 0 {
				bg = theme.Color(r.theme().Colors.Code)
			}
			attrs = append(attrs,
				mygostyle.Font("monospace"),
				mygostyle.FontSize(size*.92),
				mygostyle.Radius(3),
				mygostyle.PaddingX(4),
				mygostyle.Background(bg),
			)
		} else if m.Background.A > 0 {
			attrs = append(attrs, mygostyle.Background(m.Background))
		}
		return mygostyle.Of(attrs...)
	})
}

func markedSpan(r renderer, run Run, size float32) mygo.Span {
	m := run.Marks
	attrs := []mygostyle.Attr{
		mygostyle.Italic(m.Italic),
		mygostyle.Underline(m.Underline),
		mygostyle.Strikethrough(m.Strike),
	}
	if m.Color.A > 0 {
		attrs = append(attrs, mygostyle.TextColor(m.Color))
	} else if m.Link != "" {
		attrs = append(attrs, mygostyle.TextColor(theme.Color(r.theme().Colors.Link)))
	}
	if m.Bold {
		attrs = append(attrs, mygostyle.FontWeight(700))
	}
	if m.Code {
		bg := m.Background
		if bg.A == 0 {
			bg = theme.Color(r.theme().Colors.Code)
		}
		attrs = append(attrs,
			mygostyle.Font("monospace"),
			mygostyle.FontSize(size*.92),
			mygostyle.Radius(3),
			mygostyle.PaddingX(4),
			mygostyle.Background(bg),
		)
	} else if m.Background.A > 0 {
		attrs = append(attrs, mygostyle.Background(m.Background))
	}
	return mygo.Span{Text: run.Text, Style: mygostyle.Of(attrs...)}
}

func activateElement(el mygo.Element, role mygo.AccessRole, hint string, fn func()) mygo.Element {
	el.Focusable().Role(role).Style(mygostyle.Cursor(mygostyle.CursorPointer)).OnClick(fn)
	if hint != "" {
		el.Tooltip(hint)
	}
	return el
}

func tool(label string) mygo.Element {
	return ui.Button(label, ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS})
}

func toolFunc(label func() string) mygo.Element {
	b := ui.Button("", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS}).Label(label)
	b.Style(mygostyle.Width(mygostyle.Auto), mygostyle.PaddingX(8))
	b.Children(func() {
		mygo.Text(label).Style(mygostyle.SingleLine(true))
	})
	return b
}

func (v *inlineView) chip(label func() string, ink, fill func() mygostyle.Color) mygo.Element {
	el := mygo.Text(label).Style(
		mygostyle.TextColor(ink),
		mygostyle.Background(fill),
		mygostyle.Radius(4),
		mygostyle.FontWeight(500),
		mygostyle.Padding(1, 5),
	)
	v.at += utf8.RuneCountInString(mygo.Untrack(label))
	return el
}

func (b Button) String() string {
	if b.Label != "" {
		return b.Label
	}
	switch b.Action {
	case DuplicatePage:
		return locale.Duplicate()
	case FollowPage:
		return locale.FollowDocument()
	default:
		return locale.OpenLink()
	}
}

func (b Button) inline(v *inlineView) {
	live, isPtr := v.curObj.(*Button)
	rev := v.state.rev
	current := func() Button {
		if isPtr {
			rev.Get()
			return *live
		}
		return b
	}
	inkFn := func() mygostyle.Color {
		cur := current()
		if cur.Ink.A > 0 {
			return cur.Ink
		}
		return theme.Color(v.theme().Colors.Link)
	}
	fillFn := func() mygostyle.Color {
		cur := current()
		if cur.Fill.A > 0 {
			return cur.Fill
		}
		return inkFn().Alpha(.12)
	}
	el := v.chip(func() string { return current().String() }, inkFn, fillFn)
	cur := b
	if isPtr {
		cur = *live
	}
	if cur.Activate == nil && (cur.Action != OpenLink || cur.Source == "") {
		return
	}
	activateElement(el, mygo.RoleButton, cur.Source, func() {
		btn := b
		if isPtr {
			btn = *live
		}
		if btn.Activate != nil {
			btn.Activate()
		} else {
			mygo.Current().OpenURL(btn.Source)
		}
		rev.Set(rev.Peek() + 1)
	})
}

func (l DocLink) String() string { return "@" + l.Title }

func (l DocLink) inline(v *inlineView) {
	inkFn := func() mygostyle.Color { return theme.Color(v.theme().Colors.Link) }
	fillFn := func() mygostyle.Color { return inkFn().Alpha(.09) }
	el := v.chip(func() string { return l.String() }, inkFn, fillFn)
	if v.page != nil && v.page.OpenDocument != nil {
		openDoc := v.page.OpenDocument
		id := l.ID
		activateElement(el, mygo.RoleLink, l.Title, func() { openDoc(id) })
	}
}

// String is also stored in CellRun.Text and determines text offsets. Keep
// the original format across locale changes and localize only the chip.
func (d *Reminder) String() string {
	if d.WholeDay {
		return d.At.Format("2006年1月2日")
	}
	return d.At.Format("2006年1月2日 15:04")
}

func (d *Reminder) inline(v *inlineView) {
	rev := v.state.rev
	inkFn := func() mygostyle.Color {
		rev.Get()
		t := v.theme()
		color := t.Colors.Link
		remaining := d.At.Sub(mygo.Current().Now())
		if remaining < 0 {
			color = t.Colors.Destructive
		} else if remaining < 7*24*time.Hour {
			color = t.Colors.Warning
		}
		return theme.Color(color)
	}
	fillFn := func() mygostyle.Color { return inkFn().Alpha(.11) }
	el := v.chip(func() string {
		rev.Get()
		if d.WholeDay {
			return locale.DateFull(d.At)
		}
		return locale.DateWithTime(d.At)
	}, inkFn, fillFn)
	activateElement(el, mygo.RoleButton, locale.ChangeReminderDate(), func() {
		if d.Edit != nil {
			d.Edit()
		} else if v.state.reminder.Peek() == d {
			v.state.reminder.Set(nil)
		} else {
			v.state.reminder.Set(d)
		}
	})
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
	inkFn := func() mygostyle.Color { return theme.Color(v.theme().Colors.MutedForeground) }
	fillFn := func() mygostyle.Color { return theme.Color(v.theme().Colors.Muted) }
	v.chip(func() string { return o.String() }, inkFn, fillFn).Tooltip(o.XML)
}

func (e Equation) String() string { return string(e) }

func (e Equation) inline(v *inlineView) {
	box, valid := layoutMath(string(e), v.size*1.08)
	if !valid {
		mygo.Text(string(e)).Style(mygostyle.Font("monospace")).Tooltip(string(e)).Label(string(e))
		v.at += utf8.RuneCountInString(string(e))
		return
	}
	var ink mygostyle.Color
	el := mygo.Box().Style(
		mygostyle.Width(box.width),
		mygostyle.Height(box.up+box.down),
		mygostyle.BaselineShift(-box.down),
		mygostyle.TextColor(func() mygostyle.Color {
			ink = v.inkColor()
			return ink
		}),
	).Tooltip(string(e)).Label(string(e))
	el.Draw(func(p *mygo.Painter, r mygo.Rect) {
		box.paint(p, r, ink)
	})
	v.at++
}
