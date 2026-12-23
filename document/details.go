package document

import (
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Property retains the field order from DocxXML or Markdown front matter.
type Property struct{ Name, Kind, Value string }

// Comment is one thread from a Quiet document. Reply text can contain
// rich links and marks just like the main page.
type Comment struct {
	ID, Quote string
	Resolved  bool
	Replies   []Reply
}
type Reply struct {
	ID         string
	Edited     bool
	Reactions  []string
	Author, At string
	Text       RichText
}

func (r renderer) details() {
	p := r.page
	if len(p.Properties) > 0 && !r.reader.HideProperties {
		mygo.Column().Style(s.Width(s.Fill), s.Gap(6), s.MarginBottom(18)).Role(mygo.RoleGroup).Label(locale.DocumentProperties()).Children(func() {
			for _, prop := range p.Properties {
				mygo.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
					mygo.Text(prop.Name).Style(s.Width(124), s.SingleLine(true), s.FontSize(14), s.TextColor(func() s.Color { return theme.Color(r.theme().Colors.MutedForeground) }))
					mygo.Text(prop.Value).Selectable().Style(s.MinWidth(0), s.FontSize(14), s.Grow(1))
				})
			}
		})
	}
	if len(p.Comments) > 0 {
		open := mygo.NewSignal(false)
		trigger := ui.Button(locale.DocumentCommentsCount(len(p.Comments)), ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM}).Style(s.AlignSelf(s.Start), s.MarginBottom(12))
		ui.Popover(open, trigger, func() {
			filter := mygo.NewSignal(0)
			ui.Segmented(filter, []ui.Segment{{Label: locale.Unresolved()}, {Label: locale.Resolved()}}, ui.ControlProps{AriaLabel: locale.CommentStatus()})
			ui.ScrollArea(nil, func() {
				mygo.DynamicOn(filter.Get, func(idx int) {
					anyShown := false
					for _, thread := range p.Comments {
						if thread.Resolved != (idx == 1) {
							continue
						}
						anyShown = true
						mygo.Column().Style(s.Width(s.Fill), s.PaddingY(10), s.Gap(6)).Children(func() {
							if thread.Quote != "" {
								mygo.Text("“"+thread.Quote+"”").Style(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
							}
							for _, reply := range thread.Replies {
								day, _, _ := strings.Cut(reply.At, "T")
								mygo.Text(reply.Author+"  "+day).Style(s.FontWeight(600), s.FontSize(13))
								r.rich(reply.Text, textStyle{size: 14, height: 21})
							}
						})
						ui.Separator()
					}
					if !anyShown {
						mygo.Text(locale.NoCommentsYet()).Style(s.PaddingY(12), s.TextColor(s.Palette.TextMuted))
					}
				})
			}, ui.ScrollAreaProps{AriaLabel: locale.DocumentComments()}).Style(s.Width(s.Fill), s.Height(248))
		}, ui.PopoverProps{AriaLabel: locale.Comment(), Width: 340})
	}
}
