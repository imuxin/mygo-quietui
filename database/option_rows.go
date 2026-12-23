package database

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Keep drafts independent of the live field until the whole change can
// be applied, including the record values that use a renamed option.
type optionDraft struct {
	old   string
	text  *mygo.Signal[string]
	color *mygo.Signal[int]
}

func newOptionDraft(o Option) *optionDraft {
	return &optionDraft{o.Name, mygo.NewSignal(o.Name), mygo.NewSignal(o.Color)}
}

func (g *gridView) optionRows(form *fieldForm, person bool) {
	title, noun := locale.OptionsLabel(), locale.Option()
	if person {
		title, noun = locale.Members(), locale.Members()
	}
	panelLabel(title)
	palette := mygo.NewSignal[*optionDraft](nil)
	add := func() {
		d := newOptionDraft(Option{Color: len(form.options.Peek()) % 10})
		palette.Set(nil)
		form.options.Set(append(slices.Clone(form.options.Peek()), d))
	}
	ui.ScrollArea(nil, nil, ui.ScrollAreaProps{AriaLabel: title, Padding: 6, ContainScroll: true}).Style(s.Margin(-6), s.AlignSelf(s.Stretch), s.MaxHeight(240), s.NoShrink(true), s.Gap(6)).Children(func() {
		mygo.For(form.options, func(d *optionDraft) *optionDraft { return d }, func(d *optionDraft) {
			number := slices.Index(form.options.Peek(), d) + 1
			label := fmt.Sprintf("%s %d", noun, number)
			panelRow(func() {
				if !person {
					mygo.ButtonBase().Label(locale.OptionColor(label)).Style(s.Width(20), s.Height(20), s.Radius(10), s.Justify(s.Center), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Background(func() s.Color { return g.swatch(d.color.Get()) })).OnClick(func() {
						if palette.Peek() == d {
							palette.Set(nil)
						} else {
							palette.Set(d)
						}
					}).Children(func() { icon.Glyph("triangle-down", 9, s.Palette.Text) })
				}
				field := ui.Field(d.text, ui.FieldProps{Size: ui.FieldSM, Placeholder: locale.OptionNameHint(noun), AriaLabel: label})
				field.Style(s.Grow(1), s.MinWidth(0), s.Basis(0))
				field.OnSubmit(add)
				if d.old == "" && d.text.Peek() == "" {
					field.AutoFocus()
				}
				ui.IconButton("x", locale.RemoveItemByName(label)).Style(s.Width(24), s.Height(24), s.AlignSelf(s.Center)).OnClick(func() {
					palette.Set(nil)
					form.options.Set(slices.DeleteFunc(slices.Clone(form.options.Peek()), func(o *optionDraft) bool { return d == o }))
				})
			})
			mygo.Show(func() bool { return palette.Get() == d }, func() {
				for row := range 2 {
					mygo.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(5)).Children(func() {
						for col := range 10 {
							slot := row*10 + col
							ui.Swatch(d.color, slot, mygo.Untrack(func() s.Color { return g.swatch(slot) }), locale.PaletteSlot(slot+1)).OnChange(func() { palette.Set(nil) })
						}
					})
				}
			})
		})
	})
	g.toolButton(locale.NewItemByName(noun), "plus", locale.NewItemByName(noun), false).OnClick(add)
}

func (form *fieldForm) applyOptions(f *Field) error {
	f.Options = nil
	form.place.renames = map[string]string{}
	for _, d := range form.options.Peek() {
		name := strings.TrimSpace(d.text.Peek())
		if name == "" {
			continue
		}
		if f.optionIndex(name) >= 0 {
			return errors.New(locale.DuplicateOption(name))
		}
		if d.old != "" && d.old != name {
			form.place.renames[d.old] = name
		}
		f.Options = append(f.Options, Option{Name: name, Color: d.color.Peek()})
	}
	return nil
}

func (edit fieldEdit) replaceOptions(v any) (any, bool) {
	if len(edit.renames) == 0 {
		return v, false
	}
	list := names(v)
	var next []string
	for i, old := range list {
		if newName, ok := edit.renames[old]; ok {
			if next == nil {
				next = slices.Clone(list)
			}
			next[i] = newName
		}
	}
	if next == nil {
		return v, false
	}
	if _, ok := v.(string); ok {
		return next[0], true
	}
	return next, true
}
