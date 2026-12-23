package document

import (
	"fmt"

	s "github.com/egoist/mygo/style"
)

// CellRun is the serializable portion of a rich-text run. Kind is empty
// for text. Inline object callbacks belong to the window, not the snapshot.
type CellRun struct {
	Action, NotifyAt                          string `json:",omitempty"`
	WholeDay                                  bool   `json:",omitempty"`
	Text                                      string
	Kind, Target                              string `json:",omitempty"`
	Bold, Italic, Strike, Underline, Code     bool   `json:",omitempty"`
	Link, Comment, Threads, Color, Background string `json:",omitempty"`
}

func storedColor(c s.Color) string {
	if !c.IsSet() {
		return ""
	}
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}
func savedLine(b *Block) CellLine {
	line := CellLine{Text: b.Text.String(), Align: b.Align}
	switch v := b.Content.(type) {
	case Heading:
		line.Kind = "heading"
		line.Level = v.Level
		line.AutoNumber = v.AutoNumber
	case *Heading:
		line.Kind = "heading"
		line.Level = v.Level
		line.AutoNumber = v.AutoNumber
	case Bullet, *Bullet:
		line.Kind = "bullet"
	case Ordered:
		line.Kind = "ordered"
		line.Start = v.Start
	case *Ordered:
		line.Kind = "ordered"
		line.Start = v.Start
	case *Todo:
		line.Kind = "todo"
		line.Done = v.Done
	case Quote, *Quote:
		line.Kind = "quote"
	case Callout:
		line.Kind, line.Emoji = "callout", v.Emoji
	case *Callout:
		line.Kind, line.Emoji = "callout", v.Emoji
	case *Code:
		line.Kind = "code"
		line.Text = v.Source
		line.Language = v.Language
		line.Caption = v.Caption
		line.Wrap = v.Wrap
	}
	if len(b.Text) > 0 {
		m := b.Text[0].Marks
		line.Bold, line.Italic, line.Strike, line.Underline = m.Bold, m.Italic, m.Strike, m.Underline
	}
	for _, r := range b.Text {
		m := r.Marks
		if len(b.Text) == 1 && r.Object == nil && !m.Code && m.Link == "" && m.Comment == "" && m.Threads == "" && !m.Color.IsSet() && !m.Background.IsSet() {
			break
		}
		run := markRun(r)
		switch obj := r.Object.(type) {
		case *Reminder:
			run = ReminderRun(*obj)
		case Button:
			run.Kind, run.Text, run.Target, run.Action = "button", obj.Label, obj.Source, string(obj.Action)
			run.Color, run.Background = storedColor(obj.Ink), storedColor(obj.Fill)
		case OtherInline:
			run.Kind, run.Text, run.Target, run.Action = "raw", obj.String(), obj.XML, obj.Tag
		case Equation:
			run.Kind = "equation"
			run.Text = string(obj)
		case DocLink:
			run.Kind = "document"
			run.Text = obj.Title
			run.Target = obj.ID
		case *File:
			run.Kind = "file"
			run.Text = obj.Name
			run.Target = obj.Source
		default:
			if obj != nil {
				run.Text = obj.String()
			}
		}
		line.Runs = append(line.Runs, run)
	}
	for _, nested := range b.Children {
		if nested != nil {
			line.Children = append(line.Children, savedLine(nested))
		}
	}
	return line
}
func (line CellLine) block() *Block {
	b := P(line.Text)
	b.Align = line.Align
	switch line.Kind {
	case "heading":
		b.Content = Heading{Level: line.Level, AutoNumber: line.AutoNumber}
	case "bullet":
		b.Content = Bullet{}
	case "ordered":
		b.Content = Ordered{Start: line.Start}
	case "todo":
		b.Content = &Todo{Done: line.Done}
	case "quote":
		b.Content = Quote{}
	case "callout":
		b.Content = Callout{Emoji: line.Emoji}
	case "code":
		b.Content = &Code{Source: line.Text, Language: line.Language, Caption: line.Caption, Wrap: line.Wrap}
		b.Text = nil
	}
	if len(line.Runs) > 0 {
		b.Text = nil
	} else if len(b.Text) > 0 {
		b.Text[0].Marks = Marks{Bold: line.Bold, Italic: line.Italic, Strike: line.Strike, Underline: line.Underline}
	}
	for _, run := range line.Runs {
		text := Run{Text: run.Text, Marks: run.marks()}
		switch run.Kind {
		case "reminder":
			value := run.reminder()
			text.Object = &value
		case "button":
			text.Object = Button{Label: run.Text, Source: run.Target, Action: ButtonAction(run.Action), Fill: text.Marks.Background, Ink: text.Marks.Color}
		case "raw":
			text.Object = OtherInline{Label: run.Text, XML: run.Target, Tag: run.Action}
		case "equation":
			text.Object = Equation(run.Text)
		case "document":
			text.Object = DocLink{Title: run.Text, ID: run.Target}
		case "file":
			text.Object = &File{Name: run.Text, Source: run.Target}
		}
		b.Text = append(b.Text, text)
	}
	for _, child := range line.Children {
		b.Children = append(b.Children, child.block())
	}
	return b
}

func markRun(r Run) CellRun {
	m := r.Marks
	return CellRun{Text: r.Text, Bold: m.Bold, Italic: m.Italic, Underline: m.Underline, Strike: m.Strike, Code: m.Code, Link: m.Link, Comment: m.Comment, Threads: m.Threads, Color: storedColor(m.Color), Background: storedColor(m.Background)}
}
func (run CellRun) marks() Marks {
	m := Marks{Bold: run.Bold, Italic: run.Italic, Underline: run.Underline, Strike: run.Strike, Code: run.Code, Link: run.Link, Comment: run.Comment, Threads: run.Threads}
	m.Color, _ = s.ParseHex(run.Color)
	m.Background, _ = s.ParseHex(run.Background)
	return m
}
