package settings

import (
	mygo "github.com/egoist/mygo/ui"
	"slices"
)

// Option connects an existing preference control to a storage-independent
// value. Choices use stable names even when their display order or locale changes.
type Option struct {
	Key      string
	Default  any
	Choices  []string
	Min, Max int
	Get      func() any
	Set      func(any)
}

func simple[T comparable](key string, v *mygo.Signal[T]) Option {
	return Option{Key: key, Default: v.Peek(), Get: func() any { return v.Get() }, Set: func(x any) { v.Set(x.(T)) }}
}

// Options binds the window's initial state. Hosts add their own namespaces.
// Credentials, transient sign-in state and platform actions are never included.
func (st *State) Options(singleDocument bool) []Option {
	var options []Option
	add := func(o Option) { options = append(options, o) }
	enum := func(key string, v *mygo.Signal[int], names ...string) {
		add(Option{Key: key, Default: names[v.Peek()], Choices: names,
			Get: func() any { return names[v.Get()] }, Set: func(x any) { v.Set(slices.Index(names, x.(string))) }})
	}
	number := func(key string, initial, min, max int) {
		v := signal(st.choices, key, initial)
		add(Option{Key: key, Default: float64(initial), Min: min, Max: max, Get: func() any { return float64(v.Get()) }, Set: func(x any) { v.Set(int(x.(float64))) }})
	}
	enum("motion", st.Motion, "reduced", "full")
	enum("outline", st.Outline, "left", "right", "off")
	enum("defaultPageWidth", st.Width, "standard", "wide", "full")
	enum("title", st.Title, "standard", "small", "hidden")
	enum("textSize", st.BodySize, "small", "standard", "large", "extraLarge", "custom")
	enum("lineSpacing", st.LineHeight, "compact", "standard", "relaxed", "custom")
	enum("paragraphSpacing", st.Spacing, "compact", "standard", "relaxed", "custom")
	number("custom.textSize", 16, 10, 40)
	number("custom.lineSpacing", 155, 100, 250)
	number("custom.paragraphSpacing", 8, 0, 40)
	number("versionsKept", 10, 1, 30)
	add(simple("windowBackground", st.Opaque))
	add(simple("outlinePinned", st.OutlinePinned))
	add(simple("lastPage", st.LastPage))
	for _, key := range []string{"documentProperties", "backspaceReturnsToTitle", "markdownShortcuts", "autoPairBracketsAndQuotes", "workOutSums", "removeEmptyNotesOnClose", "wrapCodeBlocks", "pageNumbers", "smoothCaret", "keepVersionsOnThisComputer", "downloadWebImages", "checkForUpdatesAutomatically", "clickingAFolderSNameUnfoldsIt", "myDocuments"} {
		add(simple(key, signal(st.flags, key, true)))
	}
	for _, key := range []string{"firstLineIndent", "documentInfo", "spaceBetweenChineseAndEnglish", "smartPunctuation", "vimMode", "switchInputMethodAutomatically", "typewriterMode", "paragraphFocus", "uploadImagesAutomatically", "checkSpellingWhileTyping", "checkGrammar", "anonymousUsageStatistics", "sendCrashReports", "openQuietAtLogin"} {
		add(simple(key, signal(st.flags, key, false)))
	}
	enum("emojiStyle", signal(st.choices, "emojiStyle", 0), "fluent", "system")
	enum("insertMenuStyle", signal(st.choices, "insertMenuStyle", 0), "list", "tiles")
	enum("pastingFromOtherApps", signal(st.choices, "pastingFromOtherApps", 0), "formatted", "plain")
	enum("alignmentOfNewPictures", signal(st.choices, "alignmentOfNewPictures", 0), "center", "start")
	enum("wherePicturesAreKept", signal(st.choices, "wherePicturesAreKept", 0), "document", "root")
	enum("commentsPanel", signal(st.choices, "commentsPanel", 0), "always", "onDemand")
	enum("onLaunch", signal(st.choices, "onLaunch", 0), "lastDocument", "documentsFolder")
	enum("showOpenedDocumentsOn", signal(st.choices, "showOpenedDocumentsOn", 0), "anotherScreen", "thisScreen", "background")
	for _, key := range []string{"name", "subfolder", "nameFormat", "customDictionary", "uploadURL", "proxy", "repositoryAddress", "branch"} {
		add(simple(key, signal(st.values, key, "")))
	}
	for _, key := range []string{"documentFont", "codeFont", "fallbackFont"} {
		v := signal(st.values, key, "系统默认")
		add(Option{Key: key, Default: "system", Get: func() any {
			if v.Get() == "系统默认" {
				return "system"
			}
			return v.Get()
		}, Set: func(x any) {
			if x == "system" {
				x = "系统默认"
			}
			v.Set(x.(string))
		}})
	}
	for key, choices := range map[string][]string{
		"documentTheme":      {"飞书", "Craft", "Notion", "Obsidian"},
		"quickNewN":          {"lastUsed", "document", "markdown"},
		"quickNotesGoTo":     {"myDocuments", "fieldNotes", "addFolder"},
		"codeIndent":         {"label4Spaces", "label2Spaces", "tab"},
		"widthOfNewPictures": {"originalSize", "label25OfThePage", "label50OfThePage", "label75OfThePage", "label100OfThePage"},
		"language":           {"detectLanguage", "English", "Deutsch", "Français", "Español"},
		"openLink":           {"系统默认", "Safari", "Google Chrome", "Firefox", "Microsoft Edge"},
		"searchTheWeb":       {"Google", "baidu", "Bing", "DuckDuckGo"},
	} {
		v := signal(st.values, key, choices[0])
		names := slices.Clone(choices)
		switch names[0] {
		case "飞书":
			names[0] = "feishu"
		case "系统默认":
			names[0] = "system"
		}
		add(Option{Key: key, Default: names[0], Choices: names,
			Get: func() any { return names[max(0, slices.Index(choices, v.Get()))] }, Set: func(x any) { v.Set(choices[slices.Index(names, x.(string))]) }})
	}
	for _, b := range bindings {
		if singleDocument && tabShortcut(b.label) {
			continue
		}
		key, _ := shortcut(b.shortcut)
		v := signal(st.keys, b.label, key)
		add(Option{Key: "shortcuts." + b.label, Default: b.shortcut, Get: func() any {
			if v.Get() == key {
				return b.shortcut
			}
			return v.Get().Accelerator()
		}, Set: func(x any) {
			if next, err := shortcut(x.(string)); err == nil {
				v.Set(next)
			}
		}})
	}
	return options
}

// ValidShortcut follows the same parser as the recorder, including brackets.
func ValidShortcut(s string) bool { _, err := shortcut(s); return err == nil }
