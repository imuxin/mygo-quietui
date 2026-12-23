package document

import (
	"net/url"
	"strings"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

func (f tableFormat) more() {
	toolMenu("layout-grid", locale.More(), func() []ui.MenuItem {
		q := strings.TrimSpace(RunText(mygo.Untrack(f.text.selected)))
		return []ui.MenuItem{
			{Label: locale.SearchDocuments(), Icon: "search", Disabled: f.t.Tools.Search == nil || q == "", OnSelect: func() { f.t.Tools.Search(q) }},
			{Label: locale.SearchTheWeb(), Icon: "web", Disabled: q == "", OnSelect: func() { mygo.Current().OpenURL("https://www.google.com/search?q=" + url.QueryEscape(q)) }},
		}
	}, nil)
}
func (f tableFormat) linkEditor() {
	open := f.text.link
	b := toolButton("link", locale.LinkType(), "⌘ K", func() bool { return open.Get() || f.sample().Link != "" }, false)
	ui.Popover(open, b, func() {
		value := mygo.NewSignal(mygo.Untrack(f.sample).Link)
		save := func(link string) {
			if !open.Peek() || !b.Valid() {
				return
			}
			f.change(func(r *CellRun) { r.Link = link })
			open.Set(false)
			f.text.focus()
		}
		submit := func() {
			if v := strings.TrimSpace(value.Peek()); v != "" {
				save(v)
			}
		}
		mygo.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			mygo.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center)).Children(func() {
				field := mygo.TextInputBase(value).Placeholder(locale.PasteOrEnterALink()).OnSubmit(submit)
				field.Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Auto), s.AlignSelf(s.Stretch),
					s.PaddingX(8), s.FontSize(13), s.Radius(7), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(locale.LinkAddress())
				field.SetTextSelection(0, utf8.RuneCountInString(value.Peek())).AutoFocus()
				ui.Button(locale.ConfirmAction(), ui.ButtonProps{Size: ui.SizeSM, DisabledWhen: func() bool { return strings.TrimSpace(value.Get()) == "" }}).
					Style(s.MinWidth(72), s.AlignSelf(s.Center)).OnClick(submit)
			})
			mygo.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				choose := f.t.Tools.ChooseFile
				ui.Button(locale.LocalFile(), ui.ButtonProps{Icon: "folder-input", Variant: ui.ButtonGhost, Size: ui.SizeSM, Disabled: choose == nil}).OnClick(func() {
					if choose != nil {
						choose(save)
					}
				})
				if value.Peek() != "" {
					ui.Button(locale.RemoveLink(), ui.ButtonProps{Icon: "unlink", Variant: ui.ButtonGhost, Size: ui.SizeSM}).OnClick(func() { save("") })
				}
			})
		})
	}, ui.PopoverProps{Width: 400, AriaLabel: locale.LinkType()})
}

func (f tableFormat) formulaEditor() {
	open := mygo.NewSignal(false)
	button := toolButton("formula", locale.ConvertToEquation(), locale.FormulaShortcut(), open.Get, false)
	ui.Popover(open, button, func() {
		source := mygo.NewSignal(RunText(mygo.Untrack(f.text.selected)))
		equationInput(source, func(next string) {
			if next != "" {
				f.text.replace([]CellRun{{Kind: "equation", Text: next}}, "")
			}
		})
	}, ui.PopoverProps{Width: 380, AriaLabel: locale.EditFormula()})
}

func (f tableFormat) comment() {
	if f.text.startComment != nil {
		CommentAction(f.text.startComment)
		return
	}
	open := f.text.comment
	b := toolButton("comment", locale.Comment(), "⌘ Option M", func() bool { return open.Get() || f.sample().Comment != "" }, false)
	ui.Popover(open, b, func() {
		value := mygo.NewSignal(mygo.Untrack(f.sample).Comment)
		save := func(note string) {
			f.change(func(r *CellRun) { r.Comment = note })
			open.Set(false)
			f.text.focus()
		}
		field := mygo.TextAreaBase(value).Lines(2, 6)
		field.Style(s.Width(s.Fill), s.MinHeight(56), s.Padding(8), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6)).Label(locale.CommentText()).AutoFocus()
		mygo.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(6)).Children(func() {
			if value.Peek() != "" {
				ui.Button(locale.DeleteComment(), ui.ButtonProps{Icon: "bin", Variant: ui.ButtonGhost}).OnClick(func() { save("") })
			}
			ui.Button(locale.SaveComment(), ui.ButtonProps{Icon: "check", DisabledWhen: func() bool { return strings.TrimSpace(value.Get()) == "" }}).OnClick(func() { save(strings.TrimSpace(value.Peek())) })
		})
	}, ui.PopoverProps{Width: 302, AriaLabel: locale.Comment()})
}
