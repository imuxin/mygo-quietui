package document

import (
	"slices"
	"strings"
	"sync"
	"unicode"

	mygo "github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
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
func codeLanguagePicker(c *mygo.Context, block, trigger mygo.Element, open *bool, value *string) {
	if !trigger.Valid() || open == nil || value == nil {
		return
	}
	if trigger.IsDisabled() || *open && trigger.FocusLeft() {
		*open = false
	}
	trigger.HasPopup(mygo.PopupDialog).Expanded(*open)
	if !*open {
		return
	}

	t := theme.Current(c)
	width, _ := c.Size()
	panel := mygo.PopoverBase(c.Key(open), trigger, open, func(panel mygo.Element) {
		panel.Column().Width(min(240, max(0, width-16))).PaddingY(t.Geo.MenuPadding).Gap(6).
			AttachEdgeMargin(8).Margin(4, 0, 0, 0).Role(mygo.RoleDialog).Label("代码语言").
			FontSize(t.Geo.Body).TextColor(theme.Color(t.Colors.Foreground))
		theme.Surface(panel, theme.Color(t.Colors.Popover), t.Geo.ControlRadius)
		theme.ApplyShadow(panel, t.Shadows.Popover)

		// Closing the panel drops its query, keyboard selection and scroll position together.
		search := mygo.Local(panel, "search", func() codeLanguageSearch { return codeLanguageSearch{} })
		var field mygo.Element
		mygo.Box(c).MarginX(t.Geo.MenuPadding).Shrink(0).Children(func() {
			field = ui.Field(c, &search.query, ui.FieldProps{Size: ui.FieldSM, AriaLabel: "搜索语言", Placeholder: "搜索"}).
				PaddingStart(30).Search().Role(mygo.RoleComboBox).AutoComplete(mygo.AutoCompleteList).HasPopup(mygo.PopupListBox).Expanded(true)
			if trigger.Clicked() || block.FocusWithin() {
				field.AutoFocus(mygo.FocusOptions{PreventScroll: true})
			}
			icon.Glyph(c, "search", 14, theme.Color(t.Colors.MutedForeground)).Absolute().Start(10).
				Top((t.Geo.SmallHeight - 14) / 2).IgnoreInput(true).AccessHidden(true)
		})
		if chosen := search.options(c, field, codeLanguageName(*value)); chosen != "" {
			*value, *open = chosen, false
		}
	})
	trigger.Expanded(*open).Controls(panel)
}

type codeLanguageSearch struct {
	query    string
	selected int
	pointing bool
}

func (s *codeLanguageSearch) options(c *mygo.Context, field mygo.Element, current string) string {
	reveal := field.Changed()
	if reveal {
		s.selected = 0
	}
	matches := documentLanguages().matches(s.query, current)
	var chosen string
	if n := len(matches); n > 0 {
		s.selected = min(s.selected, n-1)
		switch {
		case field.Shortcut(0, mygo.KeyUp):
			s.selected, reveal = (s.selected+n-1)%n, true
		case field.Shortcut(0, mygo.KeyDown):
			s.selected, reveal = (s.selected+1)%n, true
		case field.Submitted():
			chosen = matches[s.selected]
		}
	}
	if reveal {
		s.pointing = false
	}
	t := theme.Current(c)
	list := ui.ScrollArea(c, nil, func() {
		if len(matches) == 0 {
			mygo.Text(c, "无匹配结果").Role(mygo.RoleStatus).Height(t.Geo.MenuRow).PaddingX(8).
				FixedLineHeight(t.Geo.MenuRow).TextColor(theme.Color(t.Colors.MutedForeground))
		}
		for i, name := range matches {
			row := mygo.Row(c.Key(name)).Height(t.Geo.MenuRow).Shrink(0).PaddingX(8).Gap(8).
				Role(mygo.RoleOption).Label(name).PositionInSet(i+1, len(matches)).Checked(name == current).Cursor(mygo.CursorPointer)
			active := i == s.selected
			if active {
				field.ActiveDescendant(row)
				if reveal {
					row.ScrollIntoView()
				}
			}
			if s.pointing {
				active = row.Hovered()
			}
			ink := theme.Color(t.Colors.Foreground)
			if active {
				theme.Surface(row, theme.Color(t.Colors.Accent), t.Geo.RowRadius)
				ink = theme.Color(t.Colors.AccentForeground)
			}
			row.TextColor(ink).Children(func() {
				mygo.Text(c, name).SingleLine().MinWidth(0).Grow(1).FixedLineHeight(20)
				if name == current {
					icon.Glyph(c, "check", 16, ink).Shrink(0).AccessHidden(true)
				}
			})
			if row.Clicked() {
				chosen = name
			}
		}
	}, ui.ScrollAreaProps{AriaLabel: "语言列表", Padding: t.Geo.MenuPadding, Radius: t.Geo.ControlRadius})
	list.Role(mygo.RoleListBox).Height(min(288, float32(max(1, len(matches)))*t.Geo.MenuRow)).PaddingY(0).MinHeight(0).Shrink(1).KeepFocus()
	list.HandleInput(func(e mygo.InputEvent) bool {
		if e.Kind == mygo.InputPointerMove && e.Button < 0 && !s.pointing {
			s.pointing = true
			return true
		}
		return false
	})
	field.Controls(list)
	return chosen
}
