// Package settings builds Quiet's settings sidebar and scrollable preferences.
// A State belongs to one window. No settings are written to disk.
package settings

import (
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type Page string

const (
	Document   Page = "document"
	Interface  Page = "interface"
	General    Page = "通用"
	Appearance Page = "外观"
	Editing    Page = "编辑"
	Agent      Page = "Agent"
	Shortcuts  Page = "快捷键"
	Sync       Page = "同步"
	Privacy    Page = "网络与隐私"
	Trash      Page = "回收站"
	Changelog  Page = "更新日志"
	About      Page = "关于"
)

func (p Page) Title() string {
	switch p {
	case Document:
		return locale.Document()
	case Interface:
		return locale.InterfaceLabel()
	case General:
		return locale.General()
	case Appearance:
		return locale.Appearance()
	case Editing:
		return locale.EditPage()
	case Shortcuts:
		return locale.KeyboardShortcuts()
	case Sync:
		return locale.Sync()
	case Privacy:
		return locale.NetworkPrivacy()
	case Trash:
		return locale.Trash()
	case Changelog:
		return locale.Changelog()
	case About:
		return locale.About()
	}
	return string(p)
}
func Pages() []Page {
	return []Page{General, Appearance, Editing, Agent, Shortcuts, Sync, Privacy, Trash, Changelog, About}
}

// State holds preferences across page switches and simultaneous comparison panes.
type State struct {
	LastPage                                                     *mygo.Signal[string]
	OutlinePinned                                                *mygo.Signal[bool]
	Page                                                         *mygo.Signal[Page]
	Motion, Outline, Width, Title, BodySize, LineHeight, Spacing *mygo.Signal[int]
	Opaque, NewTab                                               *mygo.Signal[bool]
	keys                                                         map[string]*mygo.Signal[mygo.KeyShortcut]
	flags                                                        map[string]*mygo.Signal[bool]
	choices                                                      map[string]*mygo.Signal[int]
	values                                                       map[string]*mygo.Signal[string]
}

func New() *State {
	return &State{
		LastPage: mygo.NewSignal(""), OutlinePinned: mygo.NewSignal(false),
		Page:       mygo.NewSignal(General),
		Motion:     mygo.NewSignal(0),
		Outline:    mygo.NewSignal(1),
		Width:      mygo.NewSignal(0),
		Title:      mygo.NewSignal(0),
		BodySize:   mygo.NewSignal(1),
		LineHeight: mygo.NewSignal(1),
		Spacing:    mygo.NewSignal(1),
		Opaque:     mygo.NewSignal(false),
		NewTab:     mygo.NewSignal(true),
		keys:       make(map[string]*mygo.Signal[mygo.KeyShortcut]),
		flags:      make(map[string]*mygo.Signal[bool]),
		choices:    make(map[string]*mygo.Signal[int]),
		values:     make(map[string]*mygo.Signal[string]),
	}
}

func signal[T comparable](m map[string]*mygo.Signal[T], key string, initial T) *mygo.Signal[T] {
	if m[key] == nil {
		m[key] = mygo.NewSignal(initial)
	}
	return m[key]
}

// Host lets a window supply its own appearance controls and handle external actions.
type Host struct {
	// RowsOnly is used by cross-section search to omit previews and nested search fields.
	RowsOnly bool
	// Customize lets a host filter rows and add controls such as reset.
	Customize       func(string, []Row) []Row
	OmitLanguage    bool
	NamePlaceholder string

	// Language lets the app own locale selection and persistence.
	Language func()
	// SingleDocument omits document-tab preferences in hosts with one editor.
	SingleDocument                        bool
	Appearance, CodeStyle, InterfaceStyle func()
	Action                                func(string)
}

func (st *State) Navigation() mygo.Element {
	glyphs := []icon.Name{"view-settings", "palette", "pen-line", "code", "keyboard", "cloud", "lock", "trash-2", "catalogue-list", "info"}
	return Navigation(func() {
		Category(locale.Settings())
		for i, page := range Pages() {
			NavItem("settings-"+string(page), page.Title, glyphs[i], func() bool { return st.Page.Get() == page }, func() { st.Page.Set(page) })
		}
	})
}

type form struct {
	*State
	Host
	narrow func() bool
}

// View owns the scroll position. Changing the section returns to its top.
func (st *State) View(host Host) mygo.Element {
	return Body(func(narrow func() bool) {
		mygo.DynamicOn(st.Page.Get, func(page Page) {
			var action func()
			if page == Shortcuts {
				action = func() { button(locale.ResetAll(), func() { st.ResetShortcuts() }) }
			}
			Content(page.Title, action, narrow, func() { st.Section(page, host, narrow) })
		})
	})
}

// Section mounts the original controls in a host-provided settings layout.
func (st *State) Section(page Page, host Host, narrow func() bool) {
	f := form{st, host, narrow}
	switch page {
	case Appearance:
		f.appearance()
	case Document:
		f.document()
	case Interface:
		f.interfaceOptions()
	case Editing:
		f.editing()
	case Agent:
		f.agent()
	case Shortcuts:
		f.shortcuts()
	case Sync:
		f.sync()
	case Privacy:
		f.privacy()
	case Trash:
		f.trash()
	case Changelog:
		f.changelog()
	case About:
		f.about()
	default:
		f.general()
	}
}

type field struct {
	title, description string
	draw               func()
	stack              bool
}

func (f form) group(title string, fields ...field) {
	rows := make([]Row, 0, len(fields))
	for _, r := range fields {
		rows = append(rows, Row{Key: r.title, Label: locale.Text(r.title), Description: r.description, Draw: r.draw, Stack: r.stack})
	}
	if f.Customize != nil {
		rows = f.Customize(title, rows)
	}
	Group(title, nil, f.narrow, rows...)
}
func (f form) toggle(title, desc string, on bool) field {
	return toggle(title, desc, signal(f.flags, title, on))
}
func toggle(title, desc string, v *mygo.Signal[bool]) field {
	return field{title, desc, func() { ui.Switch(v, "", ui.ControlProps{AriaLabel: locale.Text(title)}) }, false}
}
func (f form) choice(title, desc string, index int, labels ...string) field {
	return choice(title, desc, signal(f.choices, title, index), labels...)
}
func choice(title, desc string, index *mygo.Signal[int], labels ...string) field {
	return field{title, desc, func() {
		var parts []ui.Segment
		for _, label := range labels {
			parts = append(parts, ui.Segment{Label: label})
		}
		ui.Segmented(index, parts, ui.ControlProps{AriaLabel: locale.Text(title)})
	}, true}
}
func settingSelectSize() s.Attr { return s.Of(s.Width(s.Auto), s.MinWidth(98), s.MaxWidth(205)) }
func (f form) selectOne(title, desc string, options ...string) field {
	desc = locale.Text(desc)
	return field{title, desc, func() {
		ui.Select(signal(f.values, title, options[0]), options, ui.FieldProps{OptionLabel: optionLabel, Size: ui.FieldSM, AriaLabel: locale.Text(title)}).Style(settingSelectSize())
	}, true}
}
func (f form) input(title, desc, hint string) field {
	return field{title, desc, func() {
		ui.Field(signal(f.values, title, ""), ui.FieldProps{Size: ui.FieldSM, Placeholder: hint, AriaLabel: locale.Text(title)}).Style(s.Width(200))
	}, true}
}
func button(label string, click func()) mygo.Element {
	return ui.Button(label, ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM}).OnClick(click)
}
func (f form) action(title, desc, label string) field {
	return field{title, desc, func() { button(label, func() { f.act(label) }) }, false}
}
func (f form) act(label string) {
	if f.Action != nil {
		f.Action(label)
	}
}

func (f form) general() {
	name := signal(f.values, "name", "")
	placeholder := f.NamePlaceholder
	if placeholder == "" {
		placeholder = "MyGo"
	}
	f.group(locale.Profile(), field{"picture", locale.ShownOnYourCommentsAndInVersionHistory(), func() {
		mygo.Box().Style(s.Width(40), s.Height(40), s.Radius(20), s.Background(s.Hex("#ead6fc")), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			mygo.Text(func() string {
				for _, ch := range strings.TrimSpace(name.Get()) {
					return strings.ToUpper(string(ch))
				}
				return "M"
			}).Style(s.TextColor(s.Hex("#7528af")))
		})
		button(locale.ChoosePicture(), func() { f.act(locale.ChoosePicture()) })
	}, true}, f.input("name", locale.ProfileNameHint(), placeholder))
	language := field{"interfaceLanguage", "", f.Language, true}
	if language.draw == nil {
		language = f.selectOne("interfaceLanguage", "", "简体中文", "繁體中文", "English", "日本語", "한국어", "Español", "Français", "العربية", "Türkçe")
	}
	basic := []field{language,
		f.choice("onLaunch", locale.TheDocumentReadLastOrTheDocumentsFolder(), 0, locale.LastDocument(), locale.DocumentsFolder()),
		f.toggle("clickingAFolderSNameUnfoldsIt", locale.OffTheNameOnlyOpensTheFolderS(), true),
	}
	if f.OmitLanguage {
		basic = basic[1:]
	}
	if !f.SingleDocument {
		basic = append(basic, toggle("alwaysOpenDocumentsInANewTab", locale.NewTabHint(), f.NewTab))
	}
	basic = append(basic, f.toggle("openQuietAtLogin", locale.ItRunsInTheBackgroundAfterYouLog(), false))
	f.group(locale.Basics(), basic...)
	f.group(locale.LinksAndSearch(), f.selectOne("openLink", "browserHint", "系统默认", "Safari", "Google Chrome", "Firefox", "Microsoft Edge"), f.selectOne("searchTheWeb", "searchEngineHint", "Google", "baidu", "Bing", "DuckDuckGo"))
}

// Keep the legacy preference values independent of their display language.
func optionLabel(value string) string {
	switch value {
	case "系统默认":
		return locale.SystemDefault()
	case "飞书":
		return locale.Feishu()
	}
	return locale.Text(value)
}
