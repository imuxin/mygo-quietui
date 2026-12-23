package settings

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/document"
)

// Reading returns the document options for the current preferences. Read it
// in a binding, or use mygo.Untrack(st.Reading) when mounting a new file.
func (st *State) Reading() document.ReaderOptions {
	var o document.ReaderOptions
	o.HideProperties = !signal(st.flags, "documentProperties", true).Get()
	switch signal(st.values, "documentTheme", "飞书").Get() {
	case "Craft":
		o.Typography = document.CraftTypography()
	case "Notion":
		o.Typography = document.NotionTypography()
	case "Obsidian":
		o.Typography = document.ObsidianTypography()
	default:
		o.Typography = document.FeishuTypography()
	}
	if family := signal(st.values, "documentFont", "系统默认").Get(); family != "系统默认" {
		o.Font = family
	}
	switch st.Outline.Get() {
	case 0:
		o.Outline = document.OutlineLeft
	case 2:
		o.Outline = document.OutlineOff
	}
	switch st.Width.Get() {
	case 1:
		o.MaxWidth = 1080
	case 2:
		o.MaxWidth = 100000
	}
	o.SmallTitle = st.Title.Get() == 1
	o.HideTitle = st.Title.Get() == 2
	if st.BodySize.Get() != 1 {
		o.FontSize = st.TextSize()
	}
	if st.LineHeight.Get() != 1 {
		o.LineHeight = st.TextSize() * st.Leading()
	}
	if st.Spacing.Get() != 1 {
		o.Gap = st.ParagraphGap()
		if o.Gap == 0 {
			o.Gap = -1
		}
	}
	return o
}

// Font, DocumentTheme and TiledInsert expose persisted choices to notebook hosts.
func (st *State) Font() *mygo.Signal[string] {
	return signal(st.values, "documentFont", "系统默认")
}
func (st *State) DocumentTheme() *mygo.Signal[string] {
	return signal(st.values, "documentTheme", "飞书")
}
func (st *State) TiledInsert() *mygo.Signal[int] { return signal(st.choices, "insertMenuStyle", 0) }

// These preferences are sampled by document commands at invocation time.
func (st *State) ProfileName() string     { return signal(st.values, "name", "").Get() }
func (st *State) MarkdownShortcuts() bool { return signal(st.flags, "markdownShortcuts", true).Peek() }
func (st *State) WrapNewCode() bool       { return signal(st.flags, "wrapCodeBlocks", true).Peek() }
func (st *State) PlainPaste() bool        { return signal(st.choices, "pastingFromOtherApps", 0).Peek() == 1 }
func (st *State) ResumeDocument() bool    { return signal(st.choices, "onLaunch", 0).Peek() == 0 }
