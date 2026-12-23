package document

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// TableTools belongs to a window. Tables can share swatches and a format
// painter without sharing a selection or writing transient state to the page.
type TableTools struct {
	Colors         *mygo.Signal[TableColors]
	OnColorsChange func()
	Search         func(string)
	ChooseFile     func(func(string))
	brush          *mygo.Signal[paintSample]
	copied         paintSample
}

func NewTableTools() *TableTools {
	return &TableTools{Colors: mygo.NewSignal(TableColors{}), brush: mygo.NewSignal(paintSample{})}
}

// Both toolbars use the same commands. A text selection supplies its own
// range and mutation hooks. A grid selection visits each merged origin once.
type tableFormat struct {
	t    *Table
	text *textTarget
}

type textTarget struct {
	startComment  func()
	block         *Block
	selected      func() []CellRun
	replace       func([]CellRun, string)
	changeBlock   func(func(*Block))
	full          func() bool
	focus         func()
	link, comment *mygo.Signal[bool]
}

func (f tableFormat) firstBlock() *Block {
	if f.text != nil {
		return f.text.block
	}
	r := f.t.selectionRegion().Get()
	f.t.revision().Get()
	if c := f.t.At(r.Top, r.Left); c != nil && len(c.Blocks) > 0 {
		return c.Blocks[0]
	}
	return nil
}
func (f tableFormat) sample() CellRun {
	if f.text != nil {
		if rs := f.text.selected(); len(rs) > 0 {
			return rs[0]
		}
	} else if b := f.firstBlock(); b != nil {
		for len(b.Text) == 0 && len(b.Children) > 0 {
			b = b.Children[0]
		}
		if len(b.Text) > 0 {
			return markRun(b.Text[0])
		}
	}
	return CellRun{}
}

func (t *Table) formatCells(fn func(*Block)) {
	t.transform(func(c *Cell) {
		c.Blocks = copyCellBlocks(c.Blocks)
		if len(c.Blocks) == 0 {
			c.Blocks = Blocks{P("")}
		}
		for _, b := range c.Blocks {
			fn(b)
		}
	})
}

func (f tableFormat) change(fn func(*CellRun)) {
	if f.text != nil {
		rs := f.text.selected()
		for i := range rs {
			fn(&rs[i])
		}
		f.text.replace(rs, "")
		return
	}
	var apply func(*Block)
	apply = func(b *Block) {
		for i, r := range b.Text {
			if r.Object != nil {
				continue
			}
			run := markRun(r)
			fn(&run)
			b.Text[i].Marks = run.marks()
		}
		for _, child := range b.Children {
			apply(child)
		}
	}
	f.t.formatCells(apply)
}
func markPtr(r *CellRun, g icon.Name) *bool {
	switch g {
	case "bold":
		return &r.Bold
	case "strikethrough":
		return &r.Strike
	case "italic":
		return &r.Italic
	case "underline":
		return &r.Underline
	default:
		return &r.Code
	}
}
func (f tableFormat) marked(g icon.Name) bool { r := f.sample(); return *markPtr(&r, g) }
func (f tableFormat) toggle(g icon.Name) {
	next := !f.marked(g)
	f.change(func(r *CellRun) { *markPtr(r, g) = next })
	if f.text != nil {
		f.text.focus()
	}
}

func blockType(b *Block) string {
	if b == nil {
		return ""
	}
	switch c := b.Content.(type) {
	case Text, *Text:
		return "text"
	case Heading:
		return "h" + strconv.Itoa(c.Level)
	case *Heading:
		return "h" + strconv.Itoa(c.Level)
	case Ordered, *Ordered:
		return "ordered"
	case Bullet, *Bullet:
		return "bullet"
	case *Todo:
		return "todo"
	case *Code:
		return "code"
	case Quote, *Quote:
		return "quote"
	case Callout, *Callout:
		return "callout"
	}
	return ""
}

func turnCellBlock(b *Block, kind string) {
	old := blockType(b)
	if kind == "" || old == "" || old == kind {
		return
	}
	if old == "quote" || old == "callout" {
		if len(b.Children) == 0 {
			*b = *P("")
		} else {
			first := *b.Children[0]
			first.Children = append(slices.Clone(first.Children), b.Children[1:]...)
			*b = first
		}
	}
	if c, ok := b.Content.(*Code); ok {
		b.Text = Plain(c.Source)
	}
	switch kind {
	case "text":
		b.Content = Text{}
	case "h1", "h2", "h3", "h4", "h5":
		b.Content = Heading{Level: int(kind[1] - '0')}
	case "ordered":
		b.Content = Ordered{}
	case "bullet":
		b.Content = Bullet{}
	case "todo":
		b.Content = &Todo{}
	case "code":
		b.Content = &Code{Source: b.Text.String(), Language: "Plain Text"}
		b.Text = nil
	case "quote", "callout":
		inner := *b
		inner.Content = Text{}
		b.Children = Blocks{&inner}
		b.Text = nil
		b.Content = Quote{}
		if kind == "callout" {
			b.Content = Callout{Emoji: "💡"}
		}
	}
}

func (f tableFormat) changeBlock(fn func(*Block)) {
	if f.text != nil {
		f.text.changeBlock(fn)
	} else {
		f.t.formatCells(fn)
	}
}
func (f tableFormat) turns() []ui.MenuItem {
	var out []ui.MenuItem
	current := blockType(f.firstBlock())
	for _, c := range commands {
		c.Label = locale.Text(c.Label)
		if c.Kind == "divider" || c.Kind == "callout" && f.text == nil {
			break
		}
		if c.Kind == "text" {
			c.Label = locale.Body()
		}
		if c.Kind == "ordered" || c.Kind == "code" {
			out = append(out, ui.MenuItem{Kind: ui.MenuSeparator})
		}
		out = append(out, ui.MenuItem{Label: c.Label, Icon: c.Glyph, Kind: ui.MenuRadio, Checked: current == c.Kind, OnSelect: func() { f.changeBlock(func(b *Block) { turnCellBlock(b, c.Kind) }) }})
	}
	return out
}

func (f tableFormat) alignments() []ui.MenuItem {
	if f.text == nil {
		return f.t.alignmentMenu()
	}
	return AlignmentMenu(f.text.block.Align, false, func(a s.Alignment) { f.changeBlock(func(b *Block) { b.Align = a }) })
}

func (f tableFormat) equation() {
	if f.text != nil {
		return
	}
	f.t.formatCells(func(b *Block) {
		if text := strings.TrimSpace(b.Text.String()); text != "" {
			b.Text = RichText{{Object: Equation(text)}}
		}
	})
}

// Replace just the affected paragraph so the renderer can rebuild its
// marker, geometry and native field together, including inside a quote.
func (t *Table) changeParagraph(target *Block, edit func(*Block)) {
	var replace func(Blocks) bool
	replace = func(bs Blocks) bool {
		for i, b := range bs {
			if b == target {
				t.checkpoint()
				next := *target
				next.rev = nil
				edit(&next)
				bs[i] = &next
				return true
			}
			if replace(b.Children) {
				return true
			}
		}
		return false
	}
	if c := t.At(t.cursor.row, t.cursor.col); c != nil && replace(c.Blocks) {
		t.ClearSelection()
		t.bump()
	}
}
