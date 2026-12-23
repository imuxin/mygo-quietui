package settings

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// FontOptions keeps storage values separate from the label on the trigger.
// A host supporting fallback fonts may add a second view in the popover.
type FontOptions struct {
	Label, Default, Search, MoreLabel string
	Current                           func() string
	Select                            func(string)
	Monospaced                        bool
	Accept                            func(string) bool
	More                              func([]mygo.FontFamily, func())
}

func (f FontOptions) name(value string) string {
	if value == f.Default {
		if value == "monospace" {
			return locale.Monospace()
		}
		return locale.SystemDefault()
	}
	return value
}

// Enumerate lazily, once, away from the window thread. Each popup owns its
// read of the immutable list and releases the virtual rows when dismissed.
var installedFonts = sync.OnceValue(mygo.FontFamilies)

// FontPicker adapts hosts that store a complete font stack to the same
// Select used by the individual document settings.
func FontPicker(f FontOptions) mygo.Element {
	value := mygo.NewSignal(mygo.Untrack(f.Current)).OwnedWrite()
	mygo.Watch(f.Current, func(next, _ string) { value.Set(next) })
	return ui.Select(value, nil, f.selectProps()).Style(settingSelectSize()).OnChange(func() { f.Select(value.Peek()) })
}

func (f FontOptions) selectProps() ui.FieldProps {
	return ui.FieldProps{Size: ui.FieldSM, AriaLabel: f.Label, OptionLabel: f.name, OptionList: f.options}
}

func (f FontOptions) options(list ui.SelectList) {
	size := mygo.Current().Size()
	cur := theme.Bound()
	list.Panel.Label(f.Label).Style(s.Width(func() float32 { return min(cmp.Or(cur().Geo.Popover.FormWidth, 328), max(1, size.Get().Width-16)) }))
	ui.ScrollArea(nil, func() {
		all := mygo.NewAsync(nil, func(context.Context, struct{}) ([]mygo.FontFamily, error) { return installedFonts(), nil })
		manage := mygo.NewSignal(false)
		mygo.Loading(func() { mygo.Text("…").Role(mygo.RoleStatus) }, func() {
			mygo.Dynamic(func() {
				fonts := all.Get()
				mygo.Show(manage, func() {
					f.More(fonts, func() { manage.Set(false) })
				}, func() {
					f.list(fonts, list.Choose, &list)
					if f.More != nil {
						ui.Separator()
						ui.Button(f.MoreLabel, ui.ButtonProps{Icon: "type", IconEnd: "chevron-right", Size: ui.SizeSM, Variant: ui.ButtonGhost}).Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).OnClick(func() { manage.Set(true) })
					}
				})
			})
		})
	}, ui.ScrollAreaProps{PaddingWhen: func() float32 { return cmp.Or(cur().Geo.Popover.Padding, 8) }, RadiusWhen: func() float32 { return cur().Geo.ResolvedMenu().Radius }, AriaLabel: f.Label}).Style(s.Width(s.Fill), s.MinHeight(0), s.Gap(func() float32 { return cmp.Or(cur().Geo.Popover.Gap, 8) }))
}

// FontList provides the same searchable list for choosing an additional font.
func FontList(fonts []mygo.FontFamily, f FontOptions) { f.list(fonts, f.Select, nil) }

func (f FontOptions) list(fonts []mygo.FontFamily, selectFont func(string), options *ui.SelectList) {
	if f.Search == "" {
		f.Search = locale.SearchFonts()
	}
	query := mygo.NewSignal("")
	candidates := make([]string, 0, len(fonts)+1)
	if f.Default != "" {
		candidates = append(candidates, f.Default)
	}
	var other []string
	for _, family := range fonts {
		if family.Name == f.Default || f.Accept != nil && !f.Accept(family.Name) {
			continue
		}
		if f.Monospaced && !family.Monospaced {
			other = append(other, family.Name)
		} else {
			candidates = append(candidates, family.Name)
		}
	}
	candidates = append(candidates, other...)
	names := mygo.NewMemoFunc(func() []string {
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		if q == "" {
			return candidates
		}
		var found []string
		var exact string
		for _, name := range candidates {
			if strings.EqualFold(f.name(name), q) || strings.EqualFold(name, q) {
				exact = name
			} else if strings.Contains(strings.ToLower(f.name(name)), q) || strings.Contains(strings.ToLower(name), q) {
				found = append(found, name)
			}
		}
		if exact != "" {
			found = slices.Insert(found, 0, exact)
		}
		return found
	}, slices.Equal)
	field := ui.Field(query, ui.FieldProps{Size: ui.FieldSM, Placeholder: f.Search, AriaLabel: f.Search})
	field.AutoFocus()
	initial := -1
	if f.Current != nil {
		initial = slices.Index(candidates, mygo.Untrack(f.Current))
	}
	cursor := mygo.NewSignal(initial)
	field.OnSubmit(func() {
		if matches := names.Peek(); len(matches) > 0 {
			selectFont(matches[max(0, min(cursor.Peek(), len(matches)-1))])
		}
	})
	menu := mygo.Untrack(theme.Bound()).Geo.ResolvedMenu()
	rowHeight := menu.RowHeight
	const visibleRows = 6
	list := mygo.List(names.Get, func(name string) string { return name }, func(name string, rowInfo mygo.ListRow) {
		highlighted := func() bool { return field.Focused() && cursor.Get() == rowInfo.Index() }
		sample := func() {
			text := mygo.Text("山川湖海 Aa").Style(s.NoShrink(true), s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
			if name != f.Default || name == "monospace" {
				text.Style(s.Font(name))
			}
		}
		if options != nil {
			options.Item(name, highlighted, sample).Style(s.Width(s.Fill))
			return
		}
		// A standalone FontList in the stack manager adds an entry.
		// It has no parent Select, so rows there remain ordinary actions.
		selected := func() bool { return f.Current != nil && f.Current() == name }
		row := mygo.ButtonBase().Label(f.name(name)).AccessSelected(selected).Style(
			s.Width(s.Fill), s.Height(rowHeight), s.Direction(s.Horizontal), s.Align(s.Center),
			ui.MenuText(menu), s.Gap(menu.Gap), s.PaddingX(menu.PaddingX), s.Radius(menu.RowRadius), s.Cursor(s.CursorPointer),
			s.When(selected, s.Background(s.Palette.Surface)),
			s.When(highlighted, s.Background(s.Palette.SurfaceHover)),
			s.Hover(s.Background(s.Palette.SurfaceHover)))
		row.Children(func() {
			mygo.Text(f.name(name)).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.When(selected, s.FontWeight(600)))
			sample()
		})
		row.OnClick(func() { selectFont(name) })
	})
	list.RowHeight(rowHeight).RowStyle(s.Padding(0)).Style(s.Width(s.Fill), s.Height(func() float32 { return rowHeight * float32(min(visibleRows, len(names.Get()))) })).Label(f.Label).OnActivate(selectFont)
	mygo.Watch(query.Get, func(q, _ string) {
		if q == "" && initial >= 0 {
			cursor.Set(initial)
			list.ScrollTo(max(0, initial-visibleRows/2), s.Start)
		} else {
			cursor.Set(-1)
			list.ScrollTo(0, s.Start)
		}
	})
	field.OnTextKey(func(k mygo.TextKey) bool {
		if k.Mods != 0 || field.Composing() || k.Key != mygo.KeyDown && k.Key != mygo.KeyUp {
			return false
		}
		n := len(names.Peek())
		if n == 0 {
			return false
		}
		delta := 1
		if k.Key == mygo.KeyUp {
			delta = -1
		}
		i := min(n-1, max(0, cursor.Peek()+delta))
		cursor.Set(i)
		list.Reveal(i, 0, rowHeight)
		return true
	})
	mygo.Show(func() bool { return len(names.Get()) == 0 }, func() { mygo.Text(locale.NoMatchingFont()).Style(s.TextColor(s.Palette.TextMuted)) })
}
