package document

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// EmojiPicker anchors to the first line, independent of how many lines wrap.
func EmojiPicker(value *mygo.Signal[string], height float32, choose func(string)) mygo.Element {
	open := mygo.NewSignal(false)
	btn := mygo.ButtonBase().Label(locale.ChangeCalloutIcon()).Style(s.Width(24), s.Height(height), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
	btn.Children(func() { mygo.Text(value).Style(s.FixedLineHeight(height), s.FontSize(17)) })
	ui.Popover(open, btn, func() {
		query := mygo.NewSignal("")
		ui.Field(query, ui.FieldProps{Placeholder: locale.SearchEmoji(), AriaLabel: locale.SearchEmoji()})
		mygo.DynamicOn(query.Get, func(q string) {
			mygo.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(6, s.Fr(1))), s.Gap(4)).Children(func() {
				for _, item := range []struct{ icon, key string }{
					{"💡", "emojiIdea"}, {"📌", "emojiPin"}, {"⚠️", "emojiWarning"}, {"✅", "emojiDone"}, {"📝", "emojiNotes"}, {"🔥", "emojiTrending"}, {"👍", "emojiLike"}, {"🎉", "emojiCelebrate"}, {"😊", "emojiSmile"}, {"🚀", "emojiRocket"}, {"⭐", "emojiStar"}, {"❤️", "emojiHeart"}, {"🔔", "emojiReminder"}, {"💬", "emojiDiscuss"}, {"📖", "emojiRead"}, {"💭", "emojiThought"}, {"🌊", "emojiWave"}, {"🎯", "emojiGoal"},
				} {
					if !locale.Matches(item.key, q) && !strings.Contains(item.icon, q) {
						continue
					}
					ui.Button(item.icon, ui.ButtonProps{Variant: ui.ButtonGhost, AriaLabel: item.icon + locale.Text(item.key)}).Style(s.Padding(0), s.FontSize(17)).OnClick(func() { open.Set(false); choose(item.icon) })
				}
			})
		})
	}, ui.PopoverProps{AriaLabel: locale.Emoji()})
	return btn
}

func EquationEditor(source *mygo.Signal[string], commit func(string)) mygo.Element {
	return inlineEquation(source, 30, commit)
}
func inlineEquation(source *mygo.Signal[string], height float32, commit func(string)) mygo.Element {
	open := mygo.NewSignal(false)
	trigger := mygo.ButtonBase().Label(locale.EditFormula()).Style(s.Height(height), s.AlignSelf(s.Start), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorDefault), s.Radius(4), s.When(open, s.Background(s.Palette.Selection)))
	trigger.Children(func() {
		mygo.DynamicOn(source.Get, func(text string) {
			mygo.Box().IgnoreInput(true).Children(func() { RichText{{Object: Equation(text)}}.View() })
		})
	})
	ui.Popover(open, trigger, func() {
		equationInput(source, func(next string) {
			if next != source.Peek() {
				commit(next)
			}
		})
	}, ui.PopoverProps{Width: 380, AriaLabel: locale.EditFormula()})
	return trigger
}

func DateEditor(at time.Time, commit func(time.Time)) {
	ReminderEditor(Reminder{At: at}, func(r Reminder) { commit(r.At) })
}
func relativeDate(t, now time.Time) string {
	y, m, d := t.Date()
	y0, m0, d0 := now.In(t.Location()).Date()
	diff := int(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Sub(time.Date(y0, m0, d0, 0, 0, 0, 0, time.UTC)).Hours() / 24)
	switch diff {
	case -1:
		return locale.Yesterday()
	case 0:
		return locale.Today()
	case 1:
		return locale.Tomorrow()
	case 2:
		return locale.DayAfterTomorrow()
	}
	week := (int(now.In(t.Location()).Weekday())+6)%7 + diff
	if week >= 0 && week < 14 {
		return locale.RelativeWeekday([]string{locale.ThisWeek(), locale.NextWeek()}[week/7], t)
	}
	if y == y0 {
		return locale.DateWithoutYear(t)
	}
	return locale.DateFull(t)
}
func ReminderEditor(initial Reminder, commit func(Reminder)) mygo.Element {
	cur := theme.Bound()
	value := mygo.NewSignal(initial.At)
	dayOnly := initial.WholeDay
	notify := initial.NotifyAt
	open := mygo.NewSignal(false)
	trigger := mygo.ButtonBase().Label(locale.ChangeReminderDate()).Style(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Height(26), s.Align(s.Center), s.Justify(s.Center), s.Gap(4), s.Cursor(s.CursorPointer))
	trigger.Children(func() {
		ink := func() s.Color {
			if value.Get().Before(mygo.Current().Now()) {
				return theme.Color(cur().Colors.Destructive)
			}
			return theme.Color(cur().Colors.Link)
		}
		icon.Glyph("alarm-clock", 15, s.Transparent).Style(s.TextColor(ink))
		mygo.Text(func() string { return relativeDate(value.Get(), mygo.Current().Now()) }).Style(s.FontSize(15), s.TextColor(ink))
	})
	ui.Popover(open, trigger, func() {
		day := mygo.NewSignal(value.Peek())
		clock := mygo.NewSignal(day.Peek().Format("15:04"))
		whole := mygo.NewSignal(dayOnly)
		options := []string{locale.NoReminder(), locale.AtEventTime(), locale.Label5MinutesBefore(), locale.Label15MinutesBefore(), locale.Label1HourBefore(), locale.Label1DayBefore()}
		offsets := []time.Duration{0, 0, 5 * time.Minute, 15 * time.Minute, time.Hour, 24 * time.Hour}
		idx := 0
		if !notify.IsZero() {
			delta := value.Peek().Sub(notify)
			if dayOnly {
				delta += 9 * time.Hour
			}
			idx = 1 + slices.Index(offsets[1:], delta)
			if idx == 0 {
				idx = len(offsets)
				options = append(options, locale.KeepCurrentLeadTime())
				offsets = append(offsets, delta)
			}
		}
		lead := mygo.NewSignal(options[idx])
		issue := mygo.NewSignal("")
		mygo.Calendar(day)
		save := func() {
			tm, err := time.Parse("15:04", clock.Peek())
			if whole.Peek() {
				tm = time.Time{}
			} else if err != nil {
				issue.Set(locale.UseHHMmForTheTime())
				return
			}
			d := day.Peek()
			at := time.Date(d.Year(), d.Month(), d.Day(), tm.Hour(), tm.Minute(), 0, 0, d.Location())
			dayOnly = whole.Peek()
			notify = time.Time{}
			if i := slices.Index(options, lead.Peek()); i > 0 {
				notify = at.Add(-offsets[i])
				if dayOnly {
					notify = notify.Add(9 * time.Hour)
				}
			}
			value.Set(at)
			open.Set(false)
			commit(Reminder{At: at, NotifyAt: notify, WholeDay: dayOnly})
		}
		ui.Checkbox(whole, locale.AllDay())
		mygo.Show(func() bool { return !whole.Get() }, func() {
			mygo.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				mygo.Text(locale.SetTime())
				ui.Field(clock, ui.FieldProps{AriaLabel: locale.Time()}).OnSubmit(save).Style(s.Grow(1), s.MinWidth(0), s.Basis(0))
			})
		})
		ui.Select(lead, options, ui.FieldProps{AriaLabel: locale.ReminderTime()})
		mygo.Text(issue).Style(s.TextColor(s.Palette.TextMuted))
		mygo.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Button(locale.Cancel(), ui.ButtonProps{Variant: ui.ButtonGhost}).OnClick(func() { open.Set(false) })
			ui.Button(locale.Confirm(), ui.ButtonProps{Size: ui.SizeSM}).OnClick(save)
		})
	}, ui.PopoverProps{Width: 312, AriaLabel: locale.Reminder()})
	return trigger
}

// FormatToolbar is positioned on the selected text, rather than the field.
func FormatToolbar(mark func(string), turn, align []ui.MenuItem) {
	if len(turn) > 0 {
		ui.Menu(nil, locale.TurnInto(), turn, ui.MenuProps{Icon: "type", IconOnly: true})
	}
	if len(align) > 0 {
		ui.Menu(nil, locale.Alignment(), align, ui.MenuProps{Icon: "align-left", IconOnly: true})
	}
	for _, action := range []struct {
		name  string
		glyph icon.Name
		mark  string
	}{
		{locale.BoldStyle(), "bold", "**"}, {locale.Strikethrough(), "strikethrough", "~~"}, {locale.Italic(), "italic", "*"}, {locale.Underline(), "underline", "_"}, {locale.InsertLink(), "link", "link"}, {locale.InlineCode(), "code", "\x60"}, {locale.Formula(), "formula", "$"}, {locale.HighlightText(), "baseline", "=="},
	} {
		if action.mark == "link" && len(turn) == 0 {
			continue
		}
		b := ui.IconButton(action.glyph, action.name).Style(s.Width(28), s.Height(28), s.AlignSelf(s.Center), s.Cursor(s.CursorPointer)).OnClick(func() { mark(action.mark) })
		ui.Tooltip(b, action.name, ui.TooltipProps{Side: ui.TooltipAbove})
	}
}

// TaskMarker keeps the checkbox centred on the first line even when a task wraps.
func TaskMarker(done *mygo.Signal[bool], height float32, toggle func()) mygo.Element {
	cur := theme.Bound()
	btn := mygo.ButtonBase().Role(mygo.RoleCheckBox).Checked(done).Label(locale.CompleteTask()).Style(s.Height(height), s.Width(18), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
	btn.Children(func() {
		mygo.Box().Style(s.Width(16), s.Height(16), s.Radius(4), s.BorderWidth(1), s.BorderColor(func() s.Color {
			if done.Get() {
				return theme.Color(cur().Colors.Link)
			}
			return s.Palette.Text
		}), s.Align(s.Center), s.Justify(s.Center)).IgnoreInput(true).Children(func() {
			mygo.Show(done, func() {
				icon.Glyph("check", 13, s.Color{}).Style(s.TextColor(func() s.Color { return theme.Color(cur().Colors.Link) }))
			})
		})
	})
	btn.OnClick(toggle)
	return btn
}

func ColorActions(choose func(string)) []ui.MenuItem {
	var items []ui.MenuItem
	for _, c := range []struct{ name, value string }{{locale.DefaultLabel(), ""}, {locale.Gray(), "#8f959e"}, {locale.ColorRed(), "#d83931"}, {locale.ColorOrange(), "#de7802"}, {locale.ColorGreen(), "#2ea121"}, {locale.ColorBlue(), "#245bdb"}, {locale.Purple(), "#6425d0"}} {
		items = append(items, ui.MenuItem{Label: c.name, OnSelect: func() { choose(c.value) }})
	}
	return items
}

// HostedContent mounts a host-resolved attachment or linked page in a normal
// document row without coupling the renderer to a storage implementation.
type HostedContent struct{ Mount func() }

func (c HostedContent) draw(v blockView) {
	if c.Mount != nil {
		c.Mount()
	}
}

// CountdownCard keeps actions out of the width calculation of the digits.
func CountdownCard(count *Countdown, edit func(), color func(string)) mygo.Element {
	return mygo.Box().Group().Style(s.Width(s.Fill)).Children(func() {
		New(count).View()
		mygo.Row().Style(s.Position(s.Absolute), s.Top(6), s.Right(6), s.Align(s.Center), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1))).Children(func() {
			ui.IconButton("pen-line", locale.EditCountdown()).OnClick(edit)
			var colors []ui.MenuItem
			for _, c := range []struct{ name, hex string }{{locale.Red(), "#F76964"}, {locale.Orange(), "#FF8800"}, {locale.Yellow(), "#FFC60A"}, {locale.Green(), "#62D256"}, {locale.Blue(), "#4E83FD"}, {locale.ColorPurple(), "#935AF6"}, {locale.ColorGray(), "#BBBFC4"}} {
				colors = append(colors, ui.MenuItem{Label: c.name, OnSelect: func() { color(c.hex) }})
			}
			ui.Menu(nil, locale.ColorMenu(), colors, ui.MenuProps{Icon: "palette", IconOnly: true})
		})
	})
}

// SelectionToolbar positions the popup from the first line of the actual
// selection, keeping the anchor alive while using nested format menus.
func SelectionToolbar(field *mygo.TextAreaElement, value *mygo.Signal[string], met LineMetrics, visible func() bool, extent func() (int, int), dismiss, controls func()) {
	AlignedSelectionToolbar(field, value, met, s.Start, visible, extent, dismiss, controls)
}

func AlignedSelectionToolbar(field *mygo.TextAreaElement, value *mygo.Signal[string], met LineMetrics, align s.Alignment, visible func() bool, extent func() (int, int), dismiss, controls func()) {
	cur := theme.Bound()
	mygo.Show(visible, func() {
		start, finish := extent()
		layout := ParagraphLayout(value.Peek(), met, align, field.Bounds().W)
		x, y, h := layout.Caret(start)
		end, ey, _ := layout.Caret(finish)
		if ey != y {
			end = field.Bounds().W
		}
		anchor := mygo.Box().Style(s.Position(s.Absolute), s.Left(x), s.Top(y), s.Width(max(1, end-x)), s.Height(h)).IgnoreInput(true)
		mygo.AttachTo(anchor, mygo.Placement{Side: mygo.SideTop, Align: s.Center, Offset: 4, EdgeMargin: 10}, func(panel mygo.Element) {
			panel.Role(mygo.RoleToolbar).Label(locale.TextFormatting()).Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(4), s.Gap(2), s.Radius(12),
				s.Dynamic(func() s.Attr {
					return s.Of(s.Background(theme.Color(cur().Colors.Popover)), theme.ShadowAttr(cur().Shadows.Popover))
				}),
				mygo.Animate(&mygo.Transition{Opacity: true, Animation: mygo.Snappy}), s.Enter(s.Opacity(0))).OnPressOutside(dismiss)
			panel.Children(func() { theme.WithScope(cur, controls) })
		})
	})
}

// BulletMarker aligns the painted dot to the first line box, independent
// of the chosen font's bullet glyph and baseline.
func BulletMarker(height float32, depth int) {
	cur := theme.Bound()
	ink := func() s.Color { return theme.Color(cur().Colors.Link) }
	mygo.Box().Style(s.Width(18), s.Height(height), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
		mark := mygo.Box().Style(s.Width(5), s.Height(5), s.Radius(3))
		switch depth % 3 {
		case 1:
			mark.Style(s.BorderWidth(1), s.BorderColor(ink))
		case 2:
			mark.Style(s.Radius(0), s.Background(ink))
		default:
			mark.Style(s.Background(ink))
		}
	})
}
func NumberMarker(m LineMetrics, depth int, numberOf func() int, set func(int)) mygo.Element {
	open := mygo.NewSignal(false)
	number := mygo.NewSignal("")
	button := mygo.ButtonBase().Label(locale.ChangeNumbering()).Style(s.Height(m.Height), s.MinWidth(18), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
	button.Children(func() {
		mygo.Text(func() string { return orderedMarker(numberOf(), depth) }).Style(s.FontSize(m.Size), s.FixedLineHeight(m.Height), s.TextColor(s.Hex("#245bdb")))
	})
	mygo.Watch(open.Get, func(on, _ bool) {
		if on {
			number.Set(strconv.Itoa(mygo.Untrack(numberOf)))
		}
	})
	ui.Popover(open, button, func() {
		ui.Button(locale.ContinueNumbering(), ui.ButtonProps{Variant: ui.ButtonGhost}).OnClick(func() { set(0) })
		ui.Button(locale.StartNewList(), ui.ButtonProps{Variant: ui.ButtonGhost}).OnClick(func() { set(1) })
		ui.Field(number, ui.FieldProps{AriaLabel: locale.ChangeListNumber()}).OnSubmit(func() {
			if v, err := strconv.Atoi(number.Peek()); err == nil && v > 0 {
				set(v)
			}
		})
	}, ui.PopoverProps{Width: 200, AriaLabel: locale.SequenceNumber()})
	return button
}

func equationInput(source *mygo.Signal[string], commit func(string)) {
	v := mygo.NewSignal(source.Peek())
	field := mygo.TextAreaBase(v).Lines(2, 8)
	field.Style(s.Width(s.Fill), s.Padding(8), s.MinHeight(56), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6)).Label(locale.Latex()).AutoFocus()
	field.SetTextSelection(0, utf8.RuneCountInString(v.Peek()))
	mygo.DynamicOn(v.Get, func(s string) { RichText{{Object: Equation(s)}}.View() })
	mygo.Text(locale.PressEscToFinish()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	mygo.OnCleanup(func() {
		if next := v.Peek(); next != "" {
			commit(next)
		}
	})
}
