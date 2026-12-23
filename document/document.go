// Package document draws Quiet document pages and individual blocks with native MyGo elements.
// Keep a Page or Blocks in the caller's state. Editing, folding and dragging update that model.
package document

import (
	"time"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

// Page includes the optional file-level decoration and services shared by its blocks.
type Page struct {
	CommentLayer *CommentLayer
	Properties   []Property
	Comments     []Comment
	Title        RichText
	Icon         string
	Cover        *Picture
	Blocks       Blocks
	Embeds       *EmbedViews
	// OpenDocument receives the stable ID of a mention or child page.
	OpenDocument func(string)
	rev          *mygo.Signal[uint64]
}

func (p *Page) revision() *mygo.Signal[uint64] {
	if p == nil {
		return nil
	}
	if p.rev == nil {
		p.rev = mygo.NewSignal[uint64](0)
	}
	return p.rev
}

func (p *Page) bump() {
	if p != nil && p.rev != nil {
		p.rev.Set(p.rev.Peek() + 1)
	}
}

// Embed is the reference carried by a board or database block. The host owns the scene or records.
type Embed struct {
	// Snapshot contains a portable model when decoded from an embedded file.
	// It is optional and never consulted to resolve arbitrary paths.
	Snapshot           string
	Source, Name, View string
	Width, Height      float32
}

// EmbedViews lets a host build its own native board and database components inside a page.
type EmbedViews struct {
	Board, Database func(Embed)
}

// Blocks is an ordered sequence. Each block pointer identifies one place in the document tree.
type Blocks []*Block

// Content selects how a block presents its text, children, or structured content.
type Content interface{ draw(blockView) }

type Block struct {
	ThreadIDs  string
	Content    Content
	Text       RichText
	Children   Blocks
	Align      style.Alignment
	Background style.Color
	Folded     bool
	rev        *mygo.Signal[uint64]
}

func (b *Block) revision() *mygo.Signal[uint64] {
	if b == nil {
		return nil
	}
	if b.rev == nil {
		b.rev = mygo.NewSignal[uint64](0)
	}
	return b.rev
}

func (b *Block) bump() {
	if b != nil && b.rev != nil {
		b.rev.Set(b.rev.Peek() + 1)
	}
}

// New makes a block with the supplied content and optional nested blocks.
func New(content Content, children ...*Block) *Block {
	return &Block{Content: content, Children: children}
}

// P is a plain paragraph. Rich and Line accept styled runs and inline objects.
func P(text string) *Block             { return Line(Text{}, text) }
func H(level int, title string) *Block { return Line(Heading{Level: level}, title) }
func Line(content Content, text string, children ...*Block) *Block {
	return &Block{Content: content, Text: Plain(text), Children: children}
}
func Rich(runs ...Run) *Block { return &Block{Content: Text{}, Text: runs} }

type Text struct{}
type Heading struct {
	Level      int
	AutoNumber bool
}
type Bullet struct{}
type Ordered struct{ Start int }
type Todo struct{ Done bool }
type Quote struct{}
type Callout struct {
	Emoji             string
	Fill, Border, Ink style.Color
}
type Divider struct{}

// Grid arranges its Column children side by side at widths of 578 points or more.
// ReadOnly hides the author's insertion and resize controls.
type Grid struct {
	ReadOnly bool
	Editor   *GridEditor
}

// GridEditor lets an editable document supply its own children. Changes are
// committed only when a resize finishes or a new column is inserted.
type GridEditor struct {
	ReadOnly   func() bool
	DrawColumn func(*Block, func() bool)
	Draw       func(*Block)
	Commit     func(Blocks)
}
type Column struct{ Ratio float32 }
type Board Embed
type DataTable Embed
type Raw struct{ Tag, XML string }

type ChildPage struct{ ID, Title, Icon string }
type SubPageList struct {
	Title string
	Pages []ChildPage
	rev   *mygo.Signal[uint64]
}

func (s *SubPageList) revision() *mygo.Signal[uint64] {
	if s == nil {
		return nil
	}
	if s.rev == nil {
		s.rev = mygo.NewSignal[uint64](0)
	}
	return s.rev
}

// Append adds page to Pages and notifies any mounted document view.
func (s *SubPageList) Append(page ChildPage) {
	if s == nil {
		return
	}
	s.Pages = append(s.Pages, page)
	s.Notify()
}

// Notify publishes in-place changes to Pages to any mounted document view.
func (s *SubPageList) Notify() {
	if s != nil && s.rev != nil {
		s.rev.Set(s.rev.Peek() + 1)
	}
}

type Countdown struct {
	ByDate, Notify bool
	Restart        func(time.Time)
	// End may be an absolute deadline. Duration is the length used by Restart.
	End      time.Time
	Duration time.Duration
	Color    style.Color
}

// RichText wraps and shapes its runs as one paragraph, including interactive objects.
type RichText []Run

type Run struct {
	Text   string
	Marks  Marks
	Object InlineObject
}

type Marks struct {
	Bold, Italic, Underline, Strike, Code bool
	Link, Comment, Threads                string
	Color, Background                     style.Color
}

func Plain(s string) RichText { return RichText{{Text: s}} }

// InlineObject is an object embedded at a text position. Objects keep their source and actions.
type InlineObject interface {
	String() string
	inline(*inlineView)
}

type Equation string

type ButtonAction string

const (
	OpenLink      ButtonAction = "OpenLink"
	DuplicatePage ButtonAction = "DuplicatePage"
	FollowPage    ButtonAction = "FollowPage"
)

type Button struct {
	Label, Source string
	Action        ButtonAction
	Fill, Ink     style.Color
	// Activate handles document actions or overrides opening Source.
	Activate func()
}

type Reminder struct {
	At, NotifyAt time.Time
	WholeDay     bool
	Edit         func()
}

type DocLink struct{ ID, Title string }

// OtherInline retains unrecognized inline markup. Label supplies its readable text when known.
type OtherInline struct{ Tag, XML, Label string }
