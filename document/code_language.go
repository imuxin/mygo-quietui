package document

import (
	"cmp"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type codeLanguage struct{ name, aliases string }

type languageCatalog struct {
	ordered []codeLanguage
	names   map[string]string
}

// Quiet's lang.rs supplies the menu order, display names, XML tokens and aliases.
// A display name already covers its case, whitespace, hyphen and underscore variants.
var documentLanguages = sync.OnceValue(func() languageCatalog {
	ordered := []codeLanguage{
		{"Plain Text", "plain text txt"},
		{"ABAP", ""}, {"Ada", ""}, {"Apache", ""}, {"Apex", ""},
		{"Assembly language", "assembly asm"}, {"Bash", "ash csh sh tcsh zsh"},
		{"C#", "csharp cs"}, {"C++", "cpp cc hh"}, {"C", "h"}, {"CMake", ""},
		{"COBOL", ""}, {"CSS", ""}, {"CoffeeScript", "coffee"}, {"D", ""}, {"Dart", ""},
		{"Delphi", "dfm dpr pas pascal"}, {"Diff", "patch"}, {"Django", "jinja"},
		{"Dockerfile", "docker"}, {"Erlang", "erl"}, {"Fortran", "f90 f95"},
		{"Gherkin", ""}, {"Go", "golang"}, {"GraphQL", ""}, {"Groovy", ""}, {"HTML", ""},
		{"HTMLBars", ""}, {"HTTP", "https"}, {"Haskell", "hs"}, {"JSON", ""}, {"Java", "jsp"},
		{"JavaScript", "js jsx"}, {"Julia", ""}, {"Kotlin", "kt"}, {"LaTeX", "math tex"},
		{"Lisp", ""}, {"Lua", ""}, {"MATLAB", ""}, {"Makefile", "mak mk make"},
		{"Markdown", "md"}, {"Mermaid", "mmd"}, {"Nginx", ""}, {"Objective-C", "oc objc mm"},
		{"OpenGL Shading Language", "glsl"}, {"PHP", ""}, {"Perl", "pl pm"},
		{"PowerShell", "ps ps1"}, {"Prolog", ""}, {"Properties", ""}, {"ProtoBuf", "proto"},
		{"Python", "py"}, {"R", ""}, {"Ruby", "rb"}, {"Rust", "rs"}, {"SAS", ""},
		{"SCSS", ""}, {"SQL", ""}, {"Scala", ""}, {"Scheme", ""}, {"Shell", ""},
		{"Solidity", "sol"}, {"Swift", ""}, {"TOML", "ini"}, {"Thrift", ""},
		{"TypeScript", "ts tsx"}, {"VBScript", "vbs"}, {"VHDL", ""}, {"Verilog", "v"},
		{"Visual Basic", "vb"}, {"XML", "svg"}, {"YAML", "yml"},
	}
	names := make(map[string]string, len(ordered))
	for _, lang := range ordered {
		names[codeLanguageKey(lang.name)] = lang.name
	}
	quietCount := len(ordered)
	for _, lang := range editor.Languages() {
		key := codeLanguageKey(lang.Name)
		if _, exists := names[key]; exists {
			continue
		}
		names[key] = lang.Name
		var extensions []string
		for _, ext := range lang.Extensions {
			extensions = append(extensions, strings.TrimPrefix(ext, "."))
		}
		ordered = append(ordered, codeLanguage{lang.Name, strings.Join(extensions, " ")})
	}
	slices.SortFunc(ordered[quietCount:], func(a, b codeLanguage) int { return strings.Compare(a.name, b.name) })
	for _, lang := range ordered {
		for alias := range strings.FieldsSeq(lang.aliases) {
			// Jinja is both a MyGo language and a Quiet alias for Django.
			if _, named := names[alias]; !named {
				names[alias] = lang.name
			}
		}
	}
	return languageCatalog{ordered, names}
})

func codeLanguageKey(value string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || r == '_' || unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, value)
}

func codeLanguageName(value string) string {
	if strings.TrimSpace(value) == "" {
		return "Plain Text"
	}
	if name, ok := documentLanguages().names[codeLanguageKey(value)]; ok {
		return name
	}
	return value
}

func (catalog languageCatalog) matches(query, current string) []string {
	q := strings.ToLower(strings.TrimSpace(query))
	key := codeLanguageKey(q)
	currentKey := codeLanguageKey(current)
	resolved := catalog.names[key]
	if key != "" && key == currentKey {
		resolved = current
	}
	var exact, prefix, contains, aliases []string
	add := func(lang codeLanguage) {
		name := strings.ToLower(lang.name)
		switch {
		case strings.HasPrefix(name, q):
			prefix = append(prefix, lang.name)
		case lang.name == resolved:
			// An exact alias such as js takes Enter before an unrelated prefix such as JSON.
			exact = append(exact, lang.name)
		case strings.Contains(name, q):
			contains = append(contains, lang.name)
		case key != "" && strings.Contains(lang.aliases, key):
			aliases = append(aliases, lang.name)
		}
	}
	for _, lang := range catalog.ordered {
		add(lang)
	}
	if _, known := catalog.names[currentKey]; !known && current != "" {
		add(codeLanguage{name: current})
	}
	return slices.Concat(exact, prefix, contains, aliases)
}

// The caller toggles open and keeps the trigger mounted while the popover is open.
func codeLanguagePicker(block, trigger mygo.Element, open *mygo.Signal[bool], value *string, onChange ...func()) {
	if !trigger.Valid() || open == nil || value == nil {
		return
	}
	getTheme := theme.Bound()
	winSize := mygo.Current().Size()

	trigger.HasPopup(mygo.PopupDialog).Expanded(open)
	trigger.OnFocusLeave(func() {
		if open.Peek() {
			open.Set(false)
		}
	})

	mygo.PopoverBase(trigger, open, func(panel mygo.Element) {
		mg := func() token.MenuGeometry { return getTheme().Geo.ResolvedMenu() }
		panel.Style(
			style.Direction(style.Vertical),
			style.Width(func() float32 { return min(cmp.Or(getTheme().Geo.Popover.Width, 240), max(0, winSize.Get().Width-16)) }),
			style.PaddingY(func() float32 { return mg().Padding }),
			style.Gap(6),
			style.Dynamic(func() style.Attr { return ui.MenuText(mg()) }),
			style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.Foreground) }),
			style.Dynamic(func() style.Attr { return theme.ShadowAttr(getTheme().Shadows.Popover) }),
		).Role(mygo.RoleDialog).Label(locale.CodeLanguage())
		theme.SurfaceFunc(panel,
			func() style.Color { return theme.Color(getTheme().Colors.Popover) },
			func() float32 { return getTheme().Geo.ResolvedMenu().Radius },
		)
		trigger.Controls(panel)

		// Closing the panel drops its query, keyboard selection and scroll position together.
		query := mygo.NewSignal("")
		selected := mygo.NewSignal(0)
		pointing := mygo.NewSignal(false)
		hoveredName := mygo.NewSignal("")
		revealRev := mygo.NewSignal[uint64](0)
		current := codeLanguageName(*value)

		matches := mygo.NewMemoFunc(func() []string {
			return documentLanguages().matches(query.Get(), current)
		}, slices.Equal)
		activeName := mygo.NewMemo(func() string {
			if pointing.Get() {
				return hoveredName.Get()
			}
			ms := matches.Get()
			if len(ms) == 0 {
				return ""
			}
			return ms[min(selected.Get(), len(ms)-1)]
		})
		activeSel := mygo.NewSelector[string](activeName)

		choose := func(name string) {
			if name == "" {
				return
			}
			*value = name
			for _, fn := range onChange {
				if fn != nil {
					fn()
				}
			}
			open.Set(false)
			trigger.Focus(mygo.FocusOptions{PreventScroll: true})
		}

		var field *mygo.TextInputElement
		mygo.Box().Style(
			style.Margin(func() style.Edges { p := mg().Padding; return style.Edges{Right: p, Left: p} }),
			style.NoShrink(true),
		).Children(func() {
			ui.PopoverContent(func() {
				field = ui.Field(query, ui.FieldProps{Size: ui.FieldSM, AriaLabel: locale.SearchLanguages(), Placeholder: locale.Search()}).
					Search().AutoComplete(mygo.AutoCompleteList)
				field.Style(style.PaddingStart(30)).Role(mygo.RoleComboBox).HasPopup(mygo.PopupListBox).Expanded(true)
				if trigger.Focused() || block.FocusWithin() {
					field.AutoFocus(mygo.FocusOptions{PreventScroll: true})
				}
				field.OnChange(func() {
					selected.Set(0)
					pointing.Set(false)
					revealRev.Set(revealRev.Peek() + 1)
				})
				field.OnShortcut(0, mygo.KeyUp, func() {
					ms := matches.Peek()
					if n := len(ms); n > 0 {
						selected.Set((min(selected.Peek(), n-1) + n - 1) % n)
						pointing.Set(false)
						revealRev.Set(revealRev.Peek() + 1)
					}
				})
				field.OnShortcut(0, mygo.KeyDown, func() {
					ms := matches.Peek()
					if n := len(ms); n > 0 {
						selected.Set((min(selected.Peek(), n-1) + 1) % n)
						pointing.Set(false)
						revealRev.Set(revealRev.Peek() + 1)
					}
				})
				field.OnSubmit(func() {
					ms := matches.Peek()
					if n := len(ms); n > 0 {
						choose(ms[min(selected.Peek(), n-1)])
					}
				})
				icon.Glyph("search", 14, style.Transparent).Style(
					style.Position(style.Absolute),
					style.InsetStart(10),
					style.Top(func() float32 {
						geo := getTheme().Geo
						return (cmp.Or(geo.Popover.SmallHeight, geo.SmallHeight) - 14) / 2
					}),
					style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
				).IgnoreInput(true).AccessHidden(true)
			})
		})

		rowEls := make(map[string]mygo.Element)
		list := ui.ScrollArea(nil, func() {
			mygo.Show(func() bool { return len(matches.Get()) == 0 }, func() {
				mygo.Text(locale.NoMatches()).Role(mygo.RoleStatus).Style(
					style.Height(func() float32 { return mg().RowHeight }),
					style.Padding(func() style.Edges { px := mg().PaddingX; return style.Edges{Right: px, Left: px} }),
					style.FixedLineHeight(func() float32 { return mg().RowHeight }),
					style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
				)
			})
			mygo.For(matches.Get, func(name string) string { return name }, func(name string) {
				isActive := func() bool { return activeSel.Is(name) }
				inkFn := func() style.Color {
					if isActive() {
						return theme.Color(getTheme().Colors.AccentForeground)
					}
					return theme.Color(getTheme().Colors.Foreground)
				}
				row := mygo.Row().Key(name).Style(
					style.Height(func() float32 { return mg().RowHeight }),
					style.NoShrink(true),
					style.Padding(func() style.Edges { px := mg().PaddingX; return style.Edges{Right: px, Left: px} }),
					style.Gap(func() float32 { return mg().Gap }),
					style.Cursor(style.CursorPointer),
					style.TextColor(inkFn),
				).Role(mygo.RoleOption).Label(name).Checked(name == current)
				theme.SurfaceFunc(row, func() style.Color {
					if isActive() {
						return theme.Color(getTheme().Colors.Accent)
					}
					return style.Transparent
				}, func() float32 { return mg().RowRadius })
				row.OnHover(func(in bool) {
					if in {
						hoveredName.Set(name)
					} else if hoveredName.Peek() == name {
						hoveredName.Set("")
					}
				}).OnClick(func() {
					choose(name)
				})
				rowEls[name] = row
				mygo.OnCleanup(func() {
					if rowEls[name] == row {
						delete(rowEls, name)
					}
				})
				ms := matches.Peek()
				if pos := slices.Index(ms, name); pos >= 0 {
					row.PositionInSet(pos+1, len(ms))
				}
				row.Children(func() {
					mygo.Text(name).Style(
						style.SingleLine(true), style.MinWidth(0), style.Grow(1),
						style.FixedLineHeight(func() float32 { return mg().LineHeight }),
					)
					if name == current {
						iconSize := func() float32 { return mg().IconSize }
						icon.Glyph("check", 14, style.Color{}).Style(
							style.Width(iconSize), style.Height(iconSize),
							style.Shrink(0),
						).AccessHidden(true)
					}
				})
			})
		}, ui.ScrollAreaProps{
			AriaLabel:   locale.LanguageList(),
			PaddingWhen: func() float32 { return mg().Padding },
			RadiusWhen:  func() float32 { return mg().Radius },
		})

		firstMatches := true
		mygo.WatchFunc(matches.Get, func(ms, _ []string) {
			if firstMatches {
				firstMatches = false
				return
			}
			for i, name := range ms {
				if row, ok := rowEls[name]; ok && row.Valid() {
					row.PositionInSet(i+1, len(ms))
				}
			}
		}, slices.Equal)

		// Keep ActiveDescendant and ScrollIntoView synced with keyboard selection.
		mygo.Watch(func() struct {
			name string
			rev  uint64
		} {
			ms := matches.Get()
			rev := revealRev.Get()
			if len(ms) == 0 {
				return struct {
					name string
					rev  uint64
				}{"", rev}
			}
			idx := min(selected.Get(), len(ms)-1)
			return struct {
				name string
				rev  uint64
			}{ms[idx], rev}
		}, func(cur, prev struct {
			name string
			rev  uint64
		}) {
			if cur.name == "" {
				return
			}
			if row, ok := rowEls[cur.name]; ok && row.Valid() {
				field.ActiveDescendant(row)
				if cur.rev != prev.rev {
					row.ScrollIntoView(mygo.ScrollIntoViewOptions{})
				}
			}
		})

		list.Role(mygo.RoleListBox).Style(
			style.Height(func() float32 { return min(288, float32(max(1, len(matches.Get())))*mg().RowHeight) }),
			style.PaddingY(0), style.MinHeight(0), style.Shrink(1),
		).KeepFocus().OnPointerMove(func(_, _ float32) {
			if !pointing.Peek() {
				pointing.Set(true)
			}
		})
		field.Controls(list)
	}, mygo.Placement{Side: mygo.SideBottom, Align: style.Start, Offset: 4, EdgeMargin: 8})
}
