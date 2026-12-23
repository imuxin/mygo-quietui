package document

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// BlockActions wires the same command groups to text, tables and attachments.
// Omit an unavailable indentation action to show its disabled row.
type BlockActions struct {
	Indent, Outdent, Cut, Copy, Clone, Delete, Comment func()
	Below                                              []ui.MenuItem
}

type BlockMenuOptions struct {
	Kind     string
	Markdown bool
	Turn     func(string)
	Align    s.Alignment
	SetAlign func(s.Alignment)
	Colors   *BlockColors
	Extra    []ui.MenuItem
}

// Justified is a paragraph alignment. MyGo's text shaper expands the gaps
// between words or Han characters, leaving the last line untouched.
const Justified s.Alignment = s.SpaceBetween

func CanJustify(kind string) bool {
	switch kind {
	case "text", "ordered", "bullet", "todo":
		return true
	}
	return false
}

var paragraphAlignments = [...]struct {
	align  s.Alignment
	glyph  icon.Name
	name   string
	key    mygo.Key
	letter string
}{
	{s.Start, "align-left", "alignLeft", mygo.KeyL, "L"},
	{s.Center, "align-center", "alignCenter", mygo.KeyE, "E"},
	{s.End, "align-right", "alignRight", mygo.KeyR, "R"},
	{Justified, "align-justify", "justify", mygo.KeyJ, "J"},
}

func AlignmentKey(mods mygo.Modifiers, key mygo.Key, justify bool) (s.Alignment, bool) {
	if mods == mygo.Cmd|mygo.Shift {
		for _, opt := range paragraphAlignments {
			if key == opt.key && (justify || opt.align != Justified) {
				return opt.align, true
			}
		}
	}
	return 0, false
}

func AlignmentMenu(current s.Alignment, justify bool, set func(s.Alignment)) []ui.MenuItem {
	if current == 0 {
		current = s.Start
	}
	var items []ui.MenuItem
	for _, opt := range paragraphAlignments {
		if opt.align == Justified && !justify {
			continue
		}
		row := ui.MenuItem{Label: locale.Text(opt.name), Icon: opt.glyph, Kind: ui.MenuRadio, Checked: current == opt.align, Shortcut: "⌘ + Shift + " + opt.letter}
		if set != nil {
			row.OnSelect = func() { set(opt.align) }
		}
		items = append(items, row)
	}
	return items
}

func (a BlockActions) Menu(o BlockMenuOptions) []ui.MenuItem {
	return a.menu(o, nil)
}

func (a BlockActions) menu(o BlockMenuOptions, layout []ui.MenuItem) []ui.MenuItem {
	var grid, format []ui.MenuItem
	if o.Turn != nil {
		for _, c := range commands {
			if c.Kind == "divider" {
				break
			}
			if o.Markdown && !MarkdownAllowed(c.Kind) || o.Kind == "code" && c.Kind == "callout" || o.Kind == "callout" && (c.Kind == "code" || c.Kind == "quote") {
				continue
			}
			grid = append(grid, ui.MenuItem{Label: locale.Text(c.Label), Icon: c.Glyph, Checked: o.Kind == c.Kind, OnSelect: func() {
				if o.Kind != c.Kind {
					o.Turn(c.Kind)
				}
			}})
		}
	}
	if !o.Markdown && o.SetAlign != nil {
		format = AlignmentMenu(o.Align, CanJustify(o.Kind), o.SetAlign)
	}
	extra := o.Extra
	if !o.Markdown && o.Colors != nil {
		extra = append([]ui.MenuItem{o.Colors.MenuItem()}, extra...)
	}
	sep := ui.MenuItem{Kind: ui.MenuSeparator}
	var out []ui.MenuItem
	if len(grid) > 0 {
		out = append(out, ui.MenuItem{Kind: ui.MenuGrid, Children: grid}, sep)
	}
	indent := ui.MenuItem{Label: locale.Indent(), Icon: "indent-align"}
	if len(format) > 0 {
		indent.Label = locale.IndentAndAlignment()
		indent.Children = append(format, sep)
	}
	less := ui.MenuItem{Label: locale.DecreaseIndent(), Icon: "indent-decrease", Disabled: a.Outdent == nil, OnSelect: a.Outdent}
	if a.Outdent != nil {
		less.Shortcut = "Shift + Tab"
	}
	indent.Children = append(indent.Children, ui.MenuItem{Label: locale.IncreaseIndent(), Icon: "indent-increase", Disabled: a.Indent == nil, OnSelect: a.Indent}, less)
	out = append(out, indent)
	out = append(out, extra...)
	out = append(out, sep,
		ui.MenuItem{Label: locale.Cut(), Icon: "scissors", OnSelect: a.Cut, Disabled: a.Cut == nil},
		ui.MenuItem{Label: locale.Copy(), Icon: "copy", OnSelect: a.Copy, Disabled: a.Copy == nil})
	if a.Clone != nil {
		out = append(out, ui.MenuItem{Label: "clone", Icon: "copy", OnSelect: a.Clone})
	}
	if a.Comment != nil {
		out = append(out, ui.MenuItem{Label: locale.Comment(), Icon: "comment", OnSelect: a.Comment})
	}
	out = append(out, ui.MenuItem{Label: locale.Delete(), Icon: "trash-2", Destructive: true, Disabled: a.Delete == nil, OnSelect: a.Delete})
	if len(layout) > 0 {
		out = append(out, sep)
		out = append(out, layout...)
	}
	if len(a.Below) > 0 {
		out = append(out, sep, ui.MenuItem{Label: locale.AddBelow(), Icon: "square-plus", Children: a.Below})
	}
	return out
}
