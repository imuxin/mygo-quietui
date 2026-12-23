package database

import (
	"cmp"
	"strconv"
	"strings"
	"unicode/utf8"

	"slices"

	mygostyle "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type fieldForm struct {
	dateFormat, prefix, precision                    *mygo.Signal[string]
	showTime, now                                    *mygo.Signal[bool]
	anchor                                           mygo.Element
	place                                            fieldEdit
	initial                                          *mygo.Signal[string]
	currency, format, stars, expression, via, target *mygo.Signal[string]
	id                                               string
	name                                             *mygo.Signal[string]
	options                                          *mygo.Signal[[]*optionDraft]
	err                                              *mygo.Signal[string]
	kind                                             *mygo.Signal[Kind]
	open                                             *mygo.Signal[bool]
}

func (g *gridView) newField() { g.openFieldForm("", "", Text) }

func (g *gridView) openFieldForm(id, name string, kind Kind) {
	anchor := g.s.fieldAnchor[id]
	if !anchor.Valid() {
		anchor = g.s.toolAnchor["fields"]
	}
	g.fieldEditor(id, name, kind, fieldEdit{}, anchor)
}
func (g *gridView) fieldEditor(id, name string, kind Kind, place fieldEdit, anchor mygo.Element) {
	g.s.closeToolsExcept("")
	var current Field
	var options []*optionDraft
	var via, target string
	if existing := g.t.field(id); existing != nil {
		current = *existing
		for _, option := range current.Options {
			options = append(options, newOptionDraft(option))
		}
		if link := g.t.field(current.Via); link != nil && link.Relation != nil {
			via = link.label()
			if f := link.Relation.field(current.Target); f != nil {
				target = f.label()
			}
		}
	}
	format := current.Style
	precision := strconv.Itoa(current.Precision)
	if current.Precision == 0 && current.Kind != Currency {
		precision = locale.Automatic()
	}
	now := current.Kind == Date && current.Default == "now"
	if now {
		current.Default = ""
	}
	g.s.fieldForm.Set(&fieldForm{
		precision: mygo.NewSignal(precision),
		prefix:    mygo.NewSignal(current.Prefix), showTime: mygo.NewSignal(current.ShowTime), now: mygo.NewSignal(now),
		dateFormat: mygo.NewSignal(dateExamples()[max(0, slices.Index(dateFormats, current.DateFormat))]),
		anchor:     anchor, place: place, initial: mygo.NewSignal(current.Default),
		currency:   mygo.NewSignal(cmp.Or(current.Currency, "¥")),
		format:     mygo.NewSignal(cmp.Or(format, "general")),
		stars:      mygo.NewSignal(strconv.Itoa(current.stars())),
		expression: mygo.NewSignal(current.Expression),
		via:        mygo.NewSignal(via), target: mygo.NewSignal(target),
		id:      id,
		name:    mygo.NewSignal(name),
		options: mygo.NewSignalFunc(options, slices.Equal),
		err:     mygo.NewSignal(""),
		kind:    mygo.NewSignal(kind),
		open:    mygo.NewSignal(true),
	})
}

func (g *gridView) fieldDialog() {
	mygo.DynamicOn(g.s.fieldForm.Get, func(form *fieldForm) {
		if form == nil || !form.anchor.Valid() {
			return
		}
		title := locale.AddField()
		if form.id != "" {
			title = locale.EditColumn()
		}
		size := g.c.Size()
		mygo.PopoverBase(form.anchor, form.open, func(panel mygo.Element) {
			g.popoverFace(panel)
			panel.Label(title).Role(mygo.RoleDialog).Style(mygostyle.Padding(0), mygostyle.Direction(mygostyle.Vertical), mygostyle.Width(func() float32 { return min(cmp.Or(g.theme().Geo.Popover.FormWidth, 340), max(0, size.Get().Width-16)) }), mygostyle.MaxHeight(func() float32 { return max(120, size.Get().Height-20) }))
			inset := func() float32 { return cmp.Or(g.theme().Geo.Popover.Padding, 16) }
			ui.PopoverContent(func() {
				ui.ScrollArea(nil, nil, ui.ScrollAreaProps{AriaLabel: locale.FieldSettings(), PaddingWhen: inset, RadiusWhen: func() float32 { return g.theme().Geo.ResolvedMenu().Radius }}).Style(
					mygostyle.Width(mygostyle.Fill), mygostyle.PaddingBottom(4), panelGap(), mygostyle.MinHeight(0),
					mygostyle.MaxHeight(func() float32 { return max(65, size.Get().Height-80) })).Children(func() {
					panelLabel(locale.Title())
					input := ui.Field(form.name, ui.FieldProps{AriaLabel: locale.FieldName(), Placeholder: locale.FieldNameHint(), InvalidWhen: func() bool { return form.err.Get() != "" }})
					input.AutoFocus()
					input.OnSubmit(func() { g.saveField(form) })
					g.c.Post(func() {
						if input.Valid() && form.open.Peek() {
							input.Focus()
							input.SetTextSelection(0, utf8.RuneCountInString(form.name.Peek()))
						}
					})
					panelLabel(locale.FieldType())
					g.typeChooser(form)
					g.fieldExtras(form)
					mygo.Show(func() bool { return form.err.Get() != "" }, func() {
						mygo.Text(form.err).Role(mygo.RoleAlert).Style(mygostyle.FontSize(func() float32 { return g.theme().Geo.ResolvedMenu().ShortcutSize }), mygostyle.TextColor(func() mygostyle.Color { return theme.Color(g.theme().Colors.Destructive) }))
					})
				})
				mygo.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.NoShrink(true), mygostyle.Padding(func() mygostyle.Edges { return mygostyle.Pad(0, inset(), inset()) }), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.End), panelGap()).Children(func() {
					ui.Button(locale.Cancel(), ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM}).OnClick(func() { form.open.Set(false) })
					ui.Button(locale.Confirm(), ui.ButtonProps{Size: ui.SizeSM, DisabledWhen: func() bool { return form.kind.Get() == Formula && strings.TrimSpace(form.expression.Get()) == "" }}).OnClick(func() { g.saveField(form) })
				})
			}).Style(panelGap())
		}, mygo.Placement{Side: mygo.SideBottom, Align: mygostyle.Start, Offset: 3, EdgeMargin: 8})
	})
}

var typeGroups = []struct {
	name  string
	types []Kind
}{
	{"regular", []Kind{Text, SingleSelect, MultiSelect, Person, Date, Attachment, Number, Checkbox, URL, Formula, Lookup}},
	{"business", []Kind{AutoNumber, Phone, Email, Location, Barcode, Progress, Currency, Rating}},
	{"advanced", []Kind{Link, CreatedTime, ModifiedTime, Note}},
}

func (g *gridView) typeChooser(form *fieldForm) {
	expanded := mygo.NewSignal(false)
	primary := len(g.t.Fields) == 0 || form.id == g.t.Fields[0].key()
	original := g.t.field(form.id)
	toggle := mygo.ButtonBase().Label(locale.FieldType()).Expanded(expanded).Style(pickerStyle(), mygostyle.Width(mygostyle.Fill))
	toggle.OnClick(func() { expanded.Set(!expanded.Peek()) }).Children(func() {
		mygo.DynamicOn(form.kind.Get, func(k Kind) {
			panelIcon(fieldGlyph(k), mygostyle.Palette.TextMuted)
			mygo.Text(k.label()).Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.SingleLine(true))
		})
		mygo.DynamicOn(expanded.Get, func(on bool) {
			glyph := icon.Name("chevron-down")
			if on {
				glyph = "chevron-up"
			}
			panelIcon(glyph, mygostyle.Palette.TextMuted)
		})
	})
	mygo.Show(expanded, func() {
		ui.ScrollArea(nil, nil, ui.ScrollAreaProps{AriaLabel: locale.FieldTypeOptions(), ContainScroll: true, Padding: 4, Radius: 8}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxHeight(300), mygostyle.NoShrink(true), mygostyle.BorderWidth(1), mygostyle.BorderColor(mygostyle.Palette.Border)).Children(func() {
			for _, group := range typeGroups {
				panelLabel(locale.Text(group.name))
				for _, k := range group.types {
					if (k == Link || k == Lookup) && (original == nil || original.Kind != k) {
						continue
					}
					disabled := original != nil && original.readOnly() && k != original.Kind
					if primary {
						switch k {
						case Text, Number, Date, Formula, AutoNumber, Currency, Phone, Email, Location, URL, Barcode:
						default:
							disabled = true
						}
					}
					if k == Note && !g.props.Standalone {
						disabled = true
					}
					b := mygo.ButtonBase().Label(k.label()).Disabled(disabled).Style(menuLine())
					if disabled {
						b.Style(mygostyle.Opacity(.4))
					}
					b.Children(func() {
						panelIcon(fieldGlyph(k), mygostyle.Palette.TextMuted)
						mygo.Text(k.label()).Style(mygostyle.Grow(1))
						mygo.Show(func() bool { return form.kind.Get() == k }, func() { icon.Glyph("check", 14, mygostyle.Palette.Text) })
					})
					if k == Note && disabled {
						b.Tooltip(locale.OnlyADatabaseOfItsOwnCanHave())
					}
					b.OnClick(func() {
						if form.kind.Peek() != k {
							form.initial.Set("")
							form.now.Set(false)
							form.kind.Set(k)
							form.err.Set("")
						}
						expanded.Set(false)
					})
				}
			}
		})
	})
}

func (g *gridView) saveField(form *fieldForm) {
	field := Field{Kind: form.kind.Peek()}
	if original := g.t.field(form.id); original != nil && original.Kind == field.Kind {
		field = *original
	}
	field.Name = strings.TrimSpace(form.name.Peek())
	if field.Name == "" {
		field.Name = g.t.freeFieldName(field.Kind.label())
	}
	switch field.Kind {
	case Currency:
		field.Currency = form.currency.Peek()
		field.Precision = 2
		if n, err := strconv.Atoi(form.precision.Peek()); err == nil {
			field.Precision = n
		}
	case Date, CreatedTime, ModifiedTime:
		field.DateFormat = dateFormats[max(0, slices.Index(dateExamples(), form.dateFormat.Peek()))]
		field.ShowTime = form.showTime.Peek()
	case AutoNumber:
		field.Prefix = form.prefix.Peek()
	case Number:
		field.Precision, _ = strconv.Atoi(form.precision.Peek())
		field.Style = form.format.Peek()
		if field.Style == "general" {
			field.Style = ""
		}
	case Progress:
		field.Precision, _ = strconv.Atoi(form.precision.Peek())
	case Rating:
		field.Stars, _ = strconv.Atoi(form.stars.Peek())
	case Formula:
		field.Expression = form.expression.Peek()
	case Lookup:
		for i := range g.t.Fields {
			via := &g.t.Fields[i]
			if via.label() != form.via.Peek() || via.Relation == nil {
				continue
			}
			field.Via = via.key()
			for _, ref := range via.Relation.Fields {
				if ref.label() == form.target.Peek() {
					field.Target = ref.key()
				}
			}
		}
	case SingleSelect, MultiSelect, Person:
		if err := form.applyOptions(&field); err != nil {
			form.err.Set(err.Error())
			return
		}
	}
	field.Default = form.initial.Peek()
	if name := form.place.renames[field.Default]; name != "" {
		field.Default = name
	}
	if field.Kind == Date && form.now.Peek() {
		field.Default = "now"
	}
	if err := g.t.editFieldAt(form.id, field, "", form.place); err != nil {
		form.err.Set(err.Error())
		return
	}
	form.err.Set("")
	form.open.Set(false)
	if form.id == "" {
		for _, f := range g.t.Fields {
			if f.Name == field.Name {
				g.s.pendingField = f.key()
				break
			}
		}
	}
}
