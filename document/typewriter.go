package document

import (
	"math"
	"time"
	"unicode/utf8"

	mygo "github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
	"github.com/imuxin/mygo-quietui/theme"
)

// ReadingPreferences can be shared by several pages. Each mounted Viewport
// keeps its own scroll position and caret glide.
type ReadingPreferences struct {
	ViewOptions
	Typewriter bool
}

type readingViewport struct {
	scroll                   mygo.ScrollState
	bounds, caret            mygo.Rect
	on, reveal, centered     bool
	composing, snap, focused bool
	layoutTries              int
	lastStep                 time.Time
}

type readingScope struct {
	page     *Page
	viewport *readingViewport
}

// Viewport draws the editable page inside a native scroller. Give it a bounded
// height. Double-click a run, or focus a paragraph and press Enter to edit it.
// Cmd+Shift+T centers the caret line while writing. Cmd+Shift+F toggles the
// independent paragraph fade. With nil preferences the mount owns both flags.
func (p *Page) Viewport(c *mygo.Context, prefs *ReadingPreferences) mygo.Element {
	view := mygo.Scroll(c).FillWidth().MinWidth(0).MinHeight(0).Label("文档视口")
	if p == nil || !view.Valid() {
		return view
	}
	view.Key(p)
	s := mygo.Local(view, "typewriter", func() readingViewport { return readingViewport{} })
	if prefs == nil {
		prefs = mygo.Local(view, "reading options", func() ReadingPreferences { return ReadingPreferences{} })
	}
	if view.Shortcut(mygo.Cmd|mygo.Shift, mygo.KeyT) {
		prefs.Typewriter = !prefs.Typewriter
	}
	if view.Shortcut(mygo.Cmd|mygo.Shift, mygo.KeyF) {
		prefs.ParagraphFocus = !prefs.ParagraphFocus
	}
	if prefs.Typewriter != s.on {
		s.stop()
		s.on, s.reveal = prefs.Typewriter, prefs.Typewriter
	}
	b := view.Bounds()
	if s.centered && (s.bounds.W != b.W || s.bounds.H != b.H) {
		s.snap, s.reveal = true, true
	}
	s.bounds, s.caret, s.focused = b, mygo.Rect{}, false
	view.TrackScroll(&s.scroll).Background(theme.Color(theme.Current(c).Colors.Background)).ObserveInput(func(e mygo.InputEvent) {
		if e.Kind == mygo.InputPointerDown {
			s.stop()
		}
	}).HandleInput(func(e mygo.InputEvent) bool {
		if e.Kind == mygo.InputScroll {
			s.stop()
		}
		return false
	})
	view.Children(func() {
		// Keep the original Page identity and model, including nested document
		// embeds. Only editors built inside this viewport report their caret.
		scope := mygo.Local(c.Root(), readingScope{}, func() readingScope { return readingScope{} })
		previous := *scope
		*scope = readingScope{page: p, viewport: s}
		defer func() { *scope = previous }()
		p.ViewWithOptions(c, prefs.ViewOptions)
		padding := float32(200)
		if s.on {
			padding = max(padding, 8*float32(math.Ceil(float64(b.H)/16)))
		}
		mygo.Box(c).Height(padding).Shrink(0).AccessHidden(true).IgnoreInput(true)
	})
	s.step(c)
	view.DrawOver(func(_ *mygo.Painter, actual mygo.Rect) {
		if actual.W != b.W || actual.H != b.H {
			c.Invalidate()
		}
	})
	return view
}

func (r renderer) readingViewport() *readingViewport {
	if r.page != nil {
		scope := mygo.Local(r.c.Root(), readingScope{}, func() readingScope { return readingScope{} })
		if scope.page == r.page {
			return scope.viewport
		}
	}
	return nil
}

func (s *readingViewport) stop() {
	s.reveal, s.centered, s.snap, s.layoutTries = false, false, false, 0
	s.lastStep = time.Time{}
}

func (s *readingViewport) input(e mygo.InputEvent) {
	switch e.Kind {
	case mygo.InputCompose:
		s.composing = e.Text != ""
		s.stop()
	case mygo.InputText:
		s.committed()
	case mygo.InputKeyDown:
		switch e.Key {
		case mygo.KeyLeft, mygo.KeyRight, mygo.KeyUp, mygo.KeyDown, mygo.KeyHome, mygo.KeyEnd,
			mygo.KeyPageUp, mygo.KeyPageDown, mygo.KeyEnter, mygo.KeyBackspace, mygo.KeyDelete:
			s.reveal = true
		}
	case mygo.InputCommand:
		switch e.Text {
		case "paste", "pasteAndMatchStyle", "undo", "redo", "cut", "delete":
			s.reveal = true
		}
	}
}

func (r renderer) editRun(s *readingViewport, root mygo.Element, i int, run *Run, style textStyle, focus bool) mygo.Element {
	type editor struct {
		doc   *richtext.Document
		saved string
	}
	key := struct{ run int }{i}
	text := mygo.Local(root, key, func() editor {
		return editor{doc: richtext.NewDocument(richtext.NewText(run.Text)), saved: run.Text}
	})
	if run.Text != text.saved {
		text.doc.SetText(richtext.NewText(run.Text))
		text.saved = run.Text
	}
	if style.align != 0 {
		text.doc.SetAlign(style.align)
	}
	if focus {
		end := utf8.RuneCountInString(run.Text)
		text.doc.SetSelection(end, end)
	}
	opts := richtext.EditorOptions{
		Label: "编辑文字", NoMarkdown: true, NoScrollbar: true,
		Font:  mygo.Font{Size: style.size, Weight: style.weight, LineHeight: style.height / style.size},
		Theme: &richtext.Theme{Text: r.ink, Caret: r.ink, Selection: theme.Color(r.t.Colors.Selection)},
	}
	if r.editCell && r.editTable != nil {
		table := r.editTable
		opts.OnKey = func(key mygo.Key, mods mygo.Modifiers) bool {
			if key == mygo.KeyTab {
				table.stepCell(mods&mygo.Shift == 0)
				return true
			}
			return false
		}
	}
	input := richtext.EditorBase(r.c, text.doc, opts).FillWidth().MinWidth(0).FocusRing(false).ObserveInput(s.input)
	height, measured := text.doc.ContentHeight()
	input.Height(max(style.height, height))
	if !measured {
		r.c.AnimationFrame()
	}
	if input.Changed() {
		text.saved = text.doc.Text().String()
		run.Text = text.saved
		s.committed()
	}
	if input.Focused() {
		start, end := text.doc.Selection()
		line, ok := text.doc.CaretRect()
		field := input.Bounds()
		layoutReady := measured && math.Abs(float64(field.H-max(style.height, height))) < .5
		s.focusLine(start == end, field, line, layoutReady && ok)
	}
	return input
}

func (s *readingViewport) committed() { s.composing, s.reveal = false, true }

func (s *readingViewport) focusLine(collapsed bool, field, line mygo.Rect, measured bool) {
	s.focused = true
	if !collapsed || s.composing {
		s.stop()
	} else if measured {
		line.Y += field.Y
		s.caret = line
	}
}

// editor/render.rs apply_reveal re-aims at the caret's actual shaped line
// each frame, taking 1-exp(-dt/60ms) of the remaining distance. A long jump,
// resize or reduced motion lands immediately. The first line stays at the top.
func (s *readingViewport) step(c *mygo.Context) {
	view, line := s.bounds, s.caret
	if !s.on || !s.focused || line.H > view.H-80 {
		s.stop()
		return
	}
	if !s.reveal {
		return
	}
	if line.H <= 0 {
		if s.layoutTries < 3 {
			s.layoutTries++
			c.AnimationFrame()
		} else {
			s.stop()
		}
		return
	}
	s.layoutTries = 0
	d := line.Y + line.H/2 - (view.Y + view.H/2)
	d = max(-s.scroll.Y, min(s.scroll.MaxY-s.scroll.Y, d))
	s.centered, s.reveal = true, false
	now := c.Now()
	step := d
	if !s.snap && !c.Preferences().ReduceMotion && !c.Instant() && math.Abs(float64(d)) <= float64(view.H) && math.Abs(float64(d)) >= 1 {
		dt := 1.0 / 60
		if !s.lastStep.IsZero() {
			dt = min(.05, now.Sub(s.lastStep).Seconds())
		}
		step = d * float32(1-math.Exp(-dt/.06))
		if dt == 0 || math.Abs(float64(step)) >= 1 {
			s.reveal, s.lastStep = true, now
			c.AnimationFrame()
		} else {
			step = d
		}
	}
	if !s.reveal {
		s.lastStep = time.Time{}
	}
	s.snap = false
	s.scroll.Y += step
}
