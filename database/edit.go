package database

import (
	"cmp"
	"slices"
	"strings"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type cellEdit struct {
	record, field string
	initialText   string
	text          *mygo.Signal[string]
	search        *mygo.Signal[string]
	err           *mygo.Signal[string]
	date          *mygo.Signal[time.Time]
	draft         *mygo.TextBuffer
	inDetail      bool
	open          *mygo.Signal[bool]
	focus         bool
	typed         bool
}

func (g *gridView) startEdit(r *Record, f *Field, detail bool) {
	g.startEditMode(r, f, detail, false)
}

func (g *gridView) startEditMode(r *Record, f *Field, detail bool, replace bool) {
	if r == nil || f == nil || f.readOnly() || f.Kind == Rating {
		return
	}
	v := r.Values[f.key()]
	if f.Kind == Checkbox {
		_ = g.t.SetCell(r.ID, f.key(), !checked(v))
		return
	}
	if f.Kind == Note && page(v) != (Page{}) {
		g.s.detail.Set(r.ID)
		detail = true
	}
	display := f.display(v)
	initText := display
	if replace {
		initText = ""
	}
	ed := &cellEdit{
		record:      r.ID,
		field:       f.key(),
		initialText: display,
		text:        mygo.NewSignal(initText),
		search:      mygo.NewSignal(""),
		err:         mygo.NewSignal("").OwnedWrite(),
		inDetail:    detail,
		open:        mygo.NewSignal(true).OwnedWrite(),
		focus:       true,
		typed:       replace,
	}
	switch f.Kind {
	case Date:
		d, err := time.Parse(time.DateOnly, display[:min(len(display), 10)])
		if err != nil {
			d = g.c.Now()
		}
		ed.date = mygo.NewSignal(d)
	case Note, SingleSelect, MultiSelect, Person, Link, Attachment:
		// These editors commit explicit choices or edit the note body directly.
	default:
		// A buffer holds native input even before the editor finishes mounting.
		ed.draft = mygo.NewTextBuffer(initText)
	}
	if !detail && g.s.table != nil {
		if idx, _ := g.currentRowIndex(); idx >= 0 {
			g.s.table.Rows.ScrollTo(idx, 0)
		}
	}
	g.s.edit.Set(ed)
	mygo.Flush()
}

func (g *gridView) writeEdit(ed *cellEdit, value any) bool {
	if err := g.t.SetCell(ed.record, ed.field, value); err != nil {
		ed.err.Set(err.Error())
		return false
	}
	ed.err.Set("")
	return true
}

func (g *gridView) endEdit(ed *cellEdit, refocus bool) {
	ed.open.Set(false)
	if g.s.edit.Peek() == ed {
		g.s.edit.Set(nil)
		if refocus && !ed.inDetail {
			g.focusGrid()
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
	if !ed.open.Peek() { // Enter, Tab, Escape, or an earlier blur settled this edit.
		return
	}
	value := ed.draft.String()
	if !unmounted || value != ed.initialText {
		if !g.writeEdit(ed, value) {
			return
		}
	}
	g.endEdit(ed, false)
}

func (g *gridView) editCell(anchor mygo.Element, recordID string, f *Field, ed *cellEdit) {
	if ed.draft != nil {
		// Match Quiet's cell editor: borderless text directly inside the cell's
		// single 2pt blue frame (or the detail drawer's 1pt value box), with
		// caret at the end and numeric columns right-aligned.
		onTextKey := func(k mygo.TextKey) bool {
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
		}

		commonStyle := []mygostyle.Attr{
			mygostyle.Grow(1), mygostyle.MinWidth(0),
			mygostyle.Dynamic(func() mygostyle.Attr {
				th := g.theme()
				attrs := []mygostyle.Attr{
					mygostyle.FontSize(th.Geo.Body),
					mygostyle.TextColor(theme.Color(th.Colors.Foreground)),
					mygostyle.CaretColor(theme.Color(th.Colors.Foreground)),
					mygostyle.SelectionColor(theme.Color(th.Colors.Selection)),
				}
				if f.numeric() {
					attrs = append(attrs, mygostyle.TextAlign(mygostyle.End))
				}
				return mygostyle.Of(attrs...)
			}),
		}

		var el mygo.Element
		if !ed.inDetail && f.Kind == Text && g.view().wraps(f.key()) && (g.view().FitRows || g.view().RowHeight > 44) {
			ta := mygo.TextAreaBufferBase(ed.draft)
			ta.Style(append(commonStyle, mygostyle.Height(mygostyle.Fill), mygostyle.Padding(6, 0, 6, 0))...)
			ta.OnTextKey(onTextKey)
			el = ta.Element
			if ed.focus {
				el.Focus()
				end := ed.draft.Len()
				ta.SetTextSelection(end, end)
				ed.focus = false
			}
		} else {
			ti := mygo.TextInputBufferBase(ed.draft)
			if ed.inDetail {
				ti.Style(append(commonStyle, mygostyle.Height(34))...)
			} else {
				ti.Style(append(commonStyle, mygostyle.Height(mygostyle.Fill))...)
			}
			ti.OnTextKey(onTextKey)
			el = ti.Element
			if ed.focus {
				el.Focus()
				end := ed.draft.Len()
				ti.SetTextSelection(end, end)
				ed.focus = false
			}
		}
		el.Label(locale.EditCellNamed(f.label())).
			Invalid(func() bool { return ed.err.Get() != "" }).
			Tooltip(ed.err).
			FocusRing(false).
			OnFocusLeave(func() {
				if g.s.edit.Peek() == ed {
					g.leaveText(ed, false)
				}
			})
		mygo.OnCleanup(func() { g.leaveText(ed, true) })
		return
	}

	r := g.t.record(recordID)
	if r == nil {
		return
	}
	if f.Kind == Note && ed.inDetail && page(r.Values[f.key()]) != (Page{}) {
		g.noteEditor(recordID, f)
		return
	}
	g.cellContent(recordID, f, false)

	winSize := g.c.Size()
	anchor.HasPopup(mygo.PopupDialog).Expanded(ed.open)
	mygo.PopoverBase(anchor, ed.open, func(p mygo.Element) {
		p.Style(
			mygostyle.Direction(mygostyle.Vertical),
			mygostyle.Width(func() mygostyle.Length {
				return mygostyle.Px(min(cmp.Or(g.theme().Geo.Popover.FormWidth, 292), max(0, winSize.Get().Width-16)))
			}),
			mygostyle.MaxHeight(func() mygostyle.Length { return mygostyle.Px(max(80, winSize.Get().Height-24)) }),
		).Role(mygo.RoleDialog).Label(locale.EditCellNamed(f.label()))
		g.popoverFace(p)
		p.Style(mygostyle.Padding(func() mygostyle.Edges { return mygostyle.Pad(cmp.Or(g.theme().Geo.Popover.Padding, 10)) }))
		anchor.Controls(p)
		ui.PopoverContent(func() {
			switch f.Kind {
			case SingleSelect, MultiSelect, Person, Link:
				g.optionEditor(recordID, f, ed)
			case Date:
				in := ui.Field(ed.text, ui.FieldProps{
					AriaLabel:   locale.EnterDate(),
					Placeholder: "YYYY-MM-DD",
					InvalidWhen: func() bool { return ed.err.Get() != "" },
				})
				if ed.focus {
					in.Focus()
					ed.focus = false
				}
				in.OnSubmit(func() {
					g.finish(ed, ed.text.Peek())
				})
				cal := mygo.Calendar(ed.date).OnChoose(func(day time.Time) {
					result := day.Format(time.DateOnly)
					if old := ed.text.Peek(); f.ShowTime && len(old) >= 16 {
						result += " " + old[11:16]
					}
					g.finish(ed, result)
				})
				cal.Label(locale.ChooseDate())
				g.toolButton(locale.ClearDate(), "x", locale.ClearDate(), false).OnClick(func() {
					g.finish(ed, nil)
				})
			case Attachment:
				g.fileEditor(recordID, f, ed)
			case Note:
				g.notePicker(recordID, f, ed)
			}
			mygo.Show(func() bool { return ed.err.Get() != "" }, func() {
				mygo.Text(ed.err).Role(mygo.RoleAlert).Style(mygostyle.TextColor(func() mygostyle.Color {
					return theme.Color(g.theme().Colors.Destructive)
				}))
			})
		}).Style(panelGap())
	}, mygo.Placement{Side: mygo.SideBottom, Align: mygostyle.Start, Offset: 3, EdgeMargin: 8})

	mygo.Watch(ed.open.Get, func(open, _ bool) {
		if !open && g.s.edit.Peek() == ed {
			g.s.edit.Set(nil)
		}
	})
}

func (g *gridView) optionEditor(recordID string, f *Field, ed *cellEdit) {
	prompt := locale.FindOrCreateAnOption()
	if f.Kind == Link {
		prompt = locale.SearchRecords()
	}
	search := ui.Field(ed.search, ui.FieldProps{AriaLabel: prompt, Placeholder: prompt, Size: ui.FieldSM})
	if ed.focus {
		search.Focus()
		ed.focus = false
	}
	createAndPick := func() {
		typed := strings.TrimSpace(ed.search.Peek())
		if typed == "" || f.Kind == Link {
			return
		}
		if f.optionIndex(typed) < 0 {
			f.Options = append(f.Options, Option{Name: typed, Color: len(f.Options) % 10})
		}
		g.pick(recordID, f, ed, typed)
		ed.search.Set("")
	}
	search.OnSubmit(createAndPick)

	list := mygo.ScrollView().Style(mygostyle.MaxHeight(200), mygostyle.MinHeight(0))
	list.Children(func() {
		mygo.Dynamic(func() {
			g.t.dataVersion()
			typed := strings.TrimSpace(ed.search.Get())
			r := g.t.record(recordID)
			if r == nil {
				return
			}
			choice := func(id, label string) {
				if !strings.Contains(strings.ToLower(label), strings.ToLower(typed)) {
					return
				}
				selected := names(r.Values[f.key()])
				on := slices.Contains(selected, id)
				b := mygo.ButtonBase().Label(label).Style(
					mygostyle.Direction(mygostyle.Horizontal),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Width(mygostyle.Fill), mygostyle.Justify(mygostyle.Start),
					mygostyle.Gap(6), mygostyle.Padding(0, 6, 0, 6),
					mygostyle.Dynamic(func() mygostyle.Attr {
						th := g.theme()
						accent := mygostyle.Background(theme.Color(th.Colors.Accent))
						return mygostyle.Of(
							mygostyle.Height(th.Geo.MenuRow),
							mygostyle.Radius(th.Geo.RowRadius),
							mygostyle.Hover(accent),
							mygostyle.FocusVisible(accent),
						)
					}),
				)
				b.Children(func() {
					if f.Kind == Link {
						ui.Badge(label).Style(mygostyle.AlignSelf(mygostyle.Center))
					} else {
						g.chip(f, label)
					}
					mygo.Box().Style(mygostyle.Grow(1))
					if on {
						mygo.Text("✓").AccessHidden(true)
					}
				})
				b.OnClick(func() {
					g.pick(recordID, f, ed, id)
				})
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
	})

	if f.Kind != Link {
		mygo.DynamicOn(func() string {
			g.t.dataVersion()
			typed := strings.TrimSpace(ed.search.Get())
			if typed == "" || f.optionIndex(typed) >= 0 {
				return ""
			}
			return typed
		}, func(typed string) {
			if typed == "" {
				return
			}
			g.toolButton(locale.CreateOption()+typed, "plus", locale.CreateNamedOption(typed), false).OnClick(createAndPick)
		})
	}
	if f.Kind != SingleSelect {
		g.toolButton(locale.DoneSelecting(), "check", locale.Done(), false).OnClick(func() {
			g.endEdit(ed, true)
		})
	} else {
		mygo.Show(func() bool {
			g.t.dataVersion()
			r := g.t.record(recordID)
			return r != nil && r.Values[f.key()] != nil
		}, func() {
			g.toolButton(locale.ClearOption(), "x", locale.ClearOption(), false).OnClick(func() {
				g.finish(ed, nil)
			})
		})
	}
}

func (g *gridView) pick(recordID string, f *Field, ed *cellEdit, id string) {
	if f.Kind == SingleSelect {
		g.finish(ed, id)
		return
	}
	r := g.t.record(recordID)
	if r == nil {
		return
	}
	selected := slices.Clone(names(r.Values[f.key()]))
	if i := slices.Index(selected, id); i >= 0 {
		selected = slices.Delete(selected, i, i+1)
	} else {
		selected = append(selected, id)
	}
	if err := g.t.SetCell(r.ID, f.key(), selected); err != nil {
		ed.err.Set(err.Error())
	} else {
		ed.err.Set("")
	}
}

func (g *gridView) fileEditor(recordID string, f *Field, ed *cellEdit) {
	mygo.Dynamic(func() {
		g.t.dataVersion()
		r := g.t.record(recordID)
		if r == nil {
			return
		}
		items := files(r.Values[f.key()])
		for i, a := range items {
			idx, att := i, a
			mygo.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(4), mygostyle.Align(mygostyle.Center)).Children(func() {
				if g.props.OpenFile != nil {
					g.toolButton(locale.OpenAttachment()+att.title(), "paperclip", att.title(), false).OnClick(func() {
						g.props.OpenFile(att)
					})
				} else {
					mygo.Text(att.title()).Style(mygostyle.SingleLine(true), mygostyle.MinWidth(0), mygostyle.Grow(1)).Tooltip(att.Path)
				}
				g.toolButton(locale.RemoveAttachment()+att.title(), "x", "", false).OnClick(func() {
					if cur := g.t.record(recordID); cur != nil {
						curItems := files(cur.Values[f.key()])
						if idx < len(curItems) {
							_ = g.t.SetCell(recordID, f.key(), slices.Delete(slices.Clone(curItems), idx, idx+1))
						}
					}
				})
			})
		}
	})
	addFile := func() {
		path := strings.TrimSpace(ed.search.Peek())
		if path == "" {
			return
		}
		cur := g.t.record(recordID)
		if cur == nil {
			return
		}
		a := File{Path: path}
		a.Name = a.title()
		items := files(cur.Values[f.key()])
		_ = g.t.SetCell(recordID, f.key(), append(slices.Clone(items), a))
		ed.search.Set("")
	}
	in := ui.Field(ed.search, ui.FieldProps{AriaLabel: locale.AttachmentPath(), Placeholder: locale.FilePath(), Size: ui.FieldSM})
	in.OnSubmit(addFile)
	g.toolButton(locale.AddAttachment(), "plus", locale.AddAttachment(), false).OnClick(addFile)
}

func (g *gridView) notePicker(recordID string, f *Field, ed *cellEdit) {
	field := ui.Field(ed.search, ui.FieldProps{AriaLabel: locale.SearchNotes(), Placeholder: locale.SearchNotes(), Size: ui.FieldSM})
	if ed.focus {
		field.Focus()
		ed.focus = false
	}
	choose := func(p Page) {
		if g.finish(ed, p) {
			g.s.detail.Set(recordID)
			g.startEdit(g.t.record(recordID), f, true)
			g.s.focusGridNext = false
		}
	}
	g.toolButton(locale.NewNote(), "plus", locale.NewNote(), false).OnClick(func() {
		choose(Page{Title: g.t.title(g.t.record(recordID))})
	})
	mygo.Dynamic(func() {
		query := strings.ToLower(ed.search.Get())
		for _, p := range g.props.Pages {
			pg := p
			if strings.Contains(strings.ToLower(pg.title()), query) {
				g.toolButton(locale.LinkedNote()+pg.title(), "doc", pg.title(), false).OnClick(func() {
					choose(pg)
				})
			}
		}
	})
}

func (g *gridView) noteEditor(recordID string, f *Field) {
	r := g.t.record(recordID)
	if r == nil {
		return
	}
	p := page(r.Values[f.key()])
	bodySig := mygo.NewSignal(p.Body)
	mygo.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(6)).Children(func() {
		mygo.Text(p.title()).Style(mygostyle.FontWeight(500))
		if g.props.OpenPage != nil {
			g.toolButton(locale.OpenAsAPage(), "maximize", locale.OpenAsAPage(), false).OnClick(func() {
				cur := p
				cur.Body = bodySig.Peek()
				g.props.OpenPage(cur)
			})
		}
		area := ui.Textarea(bodySig, ui.FieldProps{AriaLabel: locale.NoteText(), Placeholder: locale.WriteANote()})
		area.Style(mygostyle.Height(108))
		area.OnChange(func() {
			cur := p
			cur.Body = bodySig.Peek()
			_ = g.t.SetCell(recordID, f.key(), cur)
		})
	})
}

func (g *gridView) drawer(recordID string, bodySize mygo.Reader[mygo.Size]) {
	winSize := g.c.Size()
	drawerWidth := func() float32 {
		w := bodySize.Get().Width
		if w <= 0 {
			w = winSize.Get().Width
		}
		dw := min(float32(560), w*.68)
		if w < 600 {
			dw = w
		}
		return dw
	}
	p := mygo.Column().Key("record panel").Style(
		mygostyle.Position(mygostyle.Absolute), mygostyle.Top(0), mygostyle.Right(0), mygostyle.Bottom(0),
		mygostyle.Width(func() mygostyle.Length { return mygostyle.Px(drawerWidth()) }),
		mygostyle.MinWidth(0), mygostyle.Overflow(mygostyle.Clip),
		mygostyle.Dynamic(func() mygostyle.Attr { return theme.ShadowAttr(g.theme().Shadows.Sheet) }),
	).Role(mygo.RoleRegion).Label(locale.RecordDetails())
	theme.SurfaceFunc(p, func() mygostyle.Color { return theme.Color(g.theme().Colors.Popover) }, func() float32 { return 0 })

	closeDrawer := func() {
		g.s.detail.Set("")
		g.s.edit.Set(nil)
		g.focusGrid()
	}
	p.OnShortcut(0, mygo.KeyEscape, func() {
		if g.s.edit.Peek() == nil {
			closeDrawer()
		}
	})
	p.Children(func() {
		mygo.Row().Style(
			mygostyle.Height(44), mygostyle.Padding(0, 12, 0, 12), mygostyle.Gap(6),
			mygostyle.Align(mygostyle.Center), mygostyle.NoShrink(true),
		).Children(func() {
			mygo.Text(locale.RecordDetails()).Style(
				mygostyle.Grow(1),
				mygostyle.Dynamic(func() mygostyle.Attr {
					th := g.theme()
					return mygostyle.Of(mygostyle.FontSize(th.Geo.Caption), mygostyle.TextColor(theme.Color(th.Colors.MutedForeground)))
				}),
			)
			g.toolButton(locale.CloseRecordDetails(), "x", "", false).OnClick(closeDrawer)
		})
		mygo.ScrollView().Style(mygostyle.Grow(1), mygostyle.MinHeight(0), mygostyle.Padding(4, 16, 16, 16)).Children(func() {
			mygo.Text(func() string {
				g.t.dataVersion()
				return g.t.title(g.t.record(recordID))
			}).Role(mygo.RoleHeading).Level(2).Style(
				mygostyle.FontSize(20), mygostyle.FontWeight(600), mygostyle.Margin(8, 0, 8, 0),
			)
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
				for i := range g.t.Fields {
					f := &g.t.Fields[i]
					fieldKey := f.key()
					mygo.Row().Key(fieldKey).Style(
						mygostyle.MinHeight(40), mygostyle.Padding(4, 0, 4, 0),
						mygostyle.Gap(8), mygostyle.Align(mygostyle.Center),
					).Children(func() {
						mygo.Text(f.label()).Style(
							mygostyle.Width(func() mygostyle.Length { return mygostyle.Px(min(108, drawerWidth()*.28)) }),
							mygostyle.SingleLine(true),
							mygostyle.TextColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.MutedForeground) }),
						)
						mygo.DynamicOn(func() *cellEdit {
							ed := g.s.edit.Get()
							if ed != nil && ed.inDetail && ed.record == recordID && ed.field == fieldKey {
								return ed
							}
							return nil
						}, func(ed *cellEdit) {
							if ed != nil {
								container := mygo.Row().Style(
									mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.MinHeight(36),
									mygostyle.Padding(0, 8, 0, 8), mygostyle.Align(mygostyle.Center),
									mygostyle.Gap(4), mygostyle.BorderWidth(1),
									mygostyle.Dynamic(func() mygostyle.Attr {
										th := g.theme()
										border := theme.Color(th.Colors.Link)
										if ed.err.Get() != "" {
											border = theme.Color(th.Colors.Destructive)
										}
										return mygostyle.Of(mygostyle.Radius(th.Geo.RowRadius), mygostyle.BorderColor(border))
									}),
								)
								container.Children(func() { g.editCell(container, recordID, f, ed) })
								return
							}
							if f.readOnly() {
								mygo.Row().Style(mygostyle.Grow(1), mygostyle.Gap(4)).Children(func() {
									g.cellContent(recordID, f, false)
								})
								return
							}
							if f.Kind == Checkbox || f.Kind == Rating {
								mygo.Row().Style(mygostyle.Grow(1), mygostyle.Gap(4), mygostyle.Align(mygostyle.Center)).Children(func() {
									g.cellContent(recordID, f, true)
								})
								return
							}
							b := mygo.ButtonBase().Style(
								mygostyle.Direction(mygostyle.Horizontal),
								mygostyle.Align(mygostyle.Center),
								mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.MinHeight(32),
								mygostyle.Padding(0, 6, 0, 6), mygostyle.Gap(4), mygostyle.Justify(mygostyle.Start),
								mygostyle.Dynamic(func() mygostyle.Attr {
									th := g.theme()
									return mygostyle.Hover(mygostyle.Background(theme.Color(th.Colors.Accent)), mygostyle.Radius(4))
								}),
							).Label(locale.EditDetails() + f.label())
							b.Children(func() {
								mygo.Show(func() bool {
									g.t.cellValueVersion(recordID, f)
									r := g.t.record(recordID)
									return r != nil && r.Values[fieldKey] == nil && f.Kind != Note
								}, func() {
									mygo.Text("—").Style(mygostyle.TextColor(func() mygostyle.Color {
										return theme.Color(g.theme().Colors.MutedForeground)
									}))
								}, func() {
									g.cellContent(recordID, f, false)
								})
							})
							b.OnClick(func() {
								if r := g.t.record(recordID); r != nil {
									g.startEdit(r, f, true)
								}
							})
							mygo.DynamicOn(func() string {
								g.t.dataVersion()
								r := g.t.record(recordID)
								if r == nil {
									return ""
								}
								return href(f, f.display(r.Values[fieldKey]))
							}, func(link string) {
								if link == "" {
									return
								}
								btn := g.toolButton(locale.OpenFieldNamed(f.label()), "ft-link", "", false).Role(mygo.RoleLink)
								btn.OnClick(func() {
									g.c.OpenURL(link)
								})
							})
						})
					})
				}
			})
		})
	})
}
