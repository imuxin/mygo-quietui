package document

import (
	"math"
	"time"
	"unicode/utf8"

	mygostyle "github.com/egoist/mygo/style"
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
	scroll                   *mygo.ScrollState
	view                     mygo.Element
	on                       *mygo.Signal[bool]
	bounds                   mygo.Rect
	reveal, centered         bool
	composing, snap, focused bool
	layoutTries              int
	lastStep                 time.Time
	activeDoc                *richtext.Document
	activeEl                 mygo.Element
	activeMinH               float32
	activeSyncH              func() bool
	loop                     *mygo.FrameLoop
}

// Viewport draws the editable page inside a native scroller. Give it a bounded
// height. Double-click a run, or focus a paragraph and press Enter to edit it.
// Cmd+Shift+T centers the caret line while writing. Cmd+Shift+F toggles the
// independent paragraph fade. With nil preferences the mount owns both flags.
func (p *Page) Viewport(prefs *ReadingPreferences) mygo.Element {
	if p == nil || mygo.Current() == nil {
		return mygo.Element{}
	}
	getTheme := theme.Bound()
	if prefs == nil {
		prefs = &ReadingPreferences{}
	}
	optsSig := mygo.NewSignal(prefs.ViewOptions)
	twSig := mygo.NewSignal(prefs.Typewriter)

	s := &readingViewport{
		scroll: mygo.NewScrollState(),
		on:     twSig,
	}

	view := mygo.ScrollView().Key(p).Style(
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.MinHeight(0),
		mygostyle.Background(func() mygostyle.Color { return theme.Color(getTheme().Colors.Background) }),
	).Label("文档视口").TrackScroll(s.scroll)
	if !view.Valid() {
		return view
	}
	s.view = view

	s.loop = mygo.OnFrame(func(_ mygo.Frame) bool {
		return s.step()
	})
	s.loop.Stop()

	view.OnShortcut(mygo.Cmd|mygo.Shift, mygo.KeyT, func() {
		prefs.Typewriter = !prefs.Typewriter
		twSig.Set(prefs.Typewriter)
		s.stop()
		if prefs.Typewriter {
			s.startReveal()
		}
	})
	view.OnShortcut(mygo.Cmd|mygo.Shift, mygo.KeyF, func() {
		prefs.ParagraphFocus = !prefs.ParagraphFocus
		optsSig.Set(prefs.ViewOptions)
	})
	view.ObserveInput(func(e mygo.InputEvent) {
		if e.Kind == mygo.InputPointerDown {
			s.stop()
		}
	})
	view.OnScroll(func(_ mygo.ScrollEvent) bool {
		s.stop()
		return false
	})

	viewSize := view.Size()
	mygo.Watch(viewSize.Get, func(sz, _ mygo.Size) {
		if sz.Width <= 0 && sz.Height <= 0 {
			return
		}
		if s.centered && (s.bounds.W != sz.Width || s.bounds.H != sz.Height) {
			s.snap = true
			s.startReveal()
		}
		s.bounds.W, s.bounds.H = sz.Width, sz.Height
	})

	view.Children(func() {
		// Keep the original Page identity and model, including nested document
		// embeds. Only editors built inside this viewport report their caret.
		p.view(optsSig, s)
		mygo.Box().Style(
			mygostyle.Height(func() float32 {
				padding := float32(200)
				if twSig.Get() {
					padding = max(padding, 8*float32(math.Ceil(float64(viewSize.Get().Height)/16)))
				}
				return padding
			}),
			mygostyle.NoShrink(true),
		).AccessHidden(true).IgnoreInput(true)
	})
	return view
}

func (s *readingViewport) stop() {
	s.reveal, s.centered, s.snap, s.layoutTries = false, false, false, 0
	s.lastStep = time.Time{}
	if s.loop != nil {
		s.loop.Stop()
	}
}

func (s *readingViewport) startReveal() {
	if !s.on.Peek() {
		return
	}
	s.reveal = true
	if s.loop != nil {
		s.loop.Start()
	}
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
			s.startReveal()
		}
	case mygo.InputCommand:
		switch e.Text {
		case "paste", "pasteAndMatchStyle", "undo", "redo", "cut", "delete":
			s.startReveal()
		}
	}
}

func toRichAlign(a mygostyle.Alignment) richtext.Alignment {
	switch a {
	case mygostyle.Center:
		return richtext.AlignCenter
	case mygostyle.End:
		return richtext.AlignEnd
	default:
		return richtext.AlignStart
	}
}

func (r renderer) editRun(s *readingViewport, i int, run *Run, st textStyle, focus bool, rev *mygo.Signal[uint64]) mygo.Element {
	doc := richtext.NewDocument(richtext.NewText(run.Text))
	if st.align != 0 {
		doc.SetAlign(toRichAlign(st.align))
	}
	if focus {
		end := utf8.RuneCountInString(run.Text)
		doc.SetSelection(end, end)
	}
	heightSig := mygo.NewSignal(st.height)
	var input mygo.Element
	var fitLoop *mygo.FrameLoop
	var fitPending int
	syncHeight := func() bool {
		h, ok := doc.ContentHeight()
		if !ok {
			return false
		}
		want := max(st.height, h)
		if math.Abs(float64(heightSig.Peek()-want)) >= .5 {
			heightSig.Set(want)
			return true
		}
		return false
	}
	scheduleFit := func() {
		fitPending = max(fitPending, 2)
		if fitLoop != nil {
			fitLoop.Start()
		}
	}

	opts := richtext.EditorOptions{
		Label:       "编辑文字",
		NoMarkdown:  true,
		NoScrollbar: true,
		FontSize:    st.size,
		LineHeight:  st.height / st.size,
		OnChange: func() {
			run.Text = doc.Text().String()
			rev.Set(rev.Peek() + 1)
			scheduleFit()
			s.committed()
		},
	}
	if r.editCell != nil && r.editTable != nil {
		table := r.editTable
		opts.OnKey = func(key mygo.Key, mods mygo.Modifiers) bool {
			if key == mygo.KeyTab {
				table.stepCell(mods&mygo.Shift == 0)
				return true
			}
			return false
		}
	}
	attrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.MinWidth(0),
		mygostyle.MinHeight(st.height),
		mygostyle.Grow(0),
		mygostyle.Height(heightSig.Get),
	}
	if st.weight != 0 {
		attrs = append(attrs, mygostyle.FontWeight(st.weight))
	}
	edScroll := mygo.NewScrollState()
	mountEditor := func() {
		input = richtext.EditorBase(doc, opts).Key(struct{ run int }{i}).Style(attrs...).FocusRing(false).TrackScroll(edScroll).ObserveInput(func(e mygo.InputEvent) {
			if e.Kind == mygo.InputCompose || e.Kind == mygo.InputText || e.Kind == mygo.InputCommand {
				scheduleFit()
			}
			s.input(e)
		})
	}
	if r.ink != nil {
		// Override only the native Palette Text color when inside a custom-ink
		// block (such as Callout or Quote) so theme switches repaint in place
		// without unmounting the editor.
		mygo.Themed(func() *mygo.Theme {
			base := *theme.Project(r.theme())
			base.Text = r.inkColor()
			return &base
		}).Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinWidth(0)).Children(mountEditor)
	} else {
		mountEditor()
	}
	fitLoop = mygo.OnFrame(func(_ mygo.Frame) bool {
		if !input.Valid() {
			return false
		}
		if syncHeight() {
			fitPending = max(fitPending, 2)
			return true
		}
		if fitPending > 0 {
			fitPending--
		}
		return fitPending > 0
	})
	fitPending = 2
	mygo.Watch(edScroll.MaxY, func(_, _ float32) {
		if syncHeight() {
			scheduleFit()
		}
	})
	inputSize := input.Size()
	mygo.Watch(inputSize.Get, func(sz, prev mygo.Size) {
		if sz.Width != prev.Width {
			if syncHeight() {
				scheduleFit()
			} else if sz.Width > 0 {
				scheduleFit()
			}
		}
	})
	if focus {
		input.AutoFocus(mygo.FocusOptions{PreventScroll: true})
		s.activeDoc = doc
		s.activeEl = input
		s.activeMinH = st.height
		s.activeSyncH = syncHeight
		s.focused = true
	}
	input.OnFocus(func(in bool) {
		if in {
			syncHeight()
			s.activeDoc = doc
			s.activeEl = input
			s.activeMinH = st.height
			s.activeSyncH = syncHeight
			s.focused = true
		} else if s.activeEl == input {
			s.activeDoc = nil
			s.activeEl = mygo.Element{}
			s.activeSyncH = nil
			s.focused = false
			s.stop()
		}
	})
	mygo.OnCleanup(func() {
		if s.activeEl == input {
			s.activeDoc = nil
			s.activeEl = mygo.Element{}
			s.activeSyncH = nil
			s.focused = false
			s.stop()
		}
	})
	return input
}

func (s *readingViewport) trackElement(el mygo.Element, minH float32, focus bool) {
	if focus {
		s.activeDoc = nil
		s.activeEl = el
		s.activeMinH = minH
		s.activeSyncH = nil
		s.focused = true
	}
	el.OnFocus(func(in bool) {
		if in {
			s.activeDoc = nil
			s.activeEl = el
			s.activeMinH = minH
			s.activeSyncH = nil
			s.focused = true
		} else if s.activeEl == el {
			s.activeDoc = nil
			s.activeEl = mygo.Element{}
			s.activeSyncH = nil
			s.focused = false
			s.stop()
		}
	})
	mygo.OnCleanup(func() {
		if s.activeEl == el {
			s.activeDoc = nil
			s.activeEl = mygo.Element{}
			s.activeSyncH = nil
			s.focused = false
			s.stop()
		}
	})
}

func (s *readingViewport) committed() {
	s.composing = false
	s.startReveal()
}

// editor/render.rs apply_reveal re-aims at the caret's actual shaped line
// each frame, taking 1-exp(-dt/60ms) of the remaining distance. A long jump,
// resize or reduced motion lands immediately. The first line stays at the top.
func (s *readingViewport) step() bool {
	c := mygo.Current()
	if !s.on.Peek() || !s.reveal {
		s.stop()
		return false
	}
	if !s.activeEl.Valid() || !s.activeEl.Focused() {
		s.stop()
		return false
	}
	view := s.view.Bounds()
	s.bounds = view
	field := s.activeEl.Bounds()
	var line mygo.Rect
	if s.activeDoc != nil {
		start, end := s.activeDoc.Selection()
		if start != end || s.composing {
			s.stop()
			return false
		}
		if s.activeSyncH != nil {
			s.activeSyncH()
		}
		height, measured := s.activeDoc.ContentHeight()
		l, ok := s.activeDoc.CaretRect()
		layoutReady := measured && ok && math.Abs(float64(field.H-max(s.activeMinH, height))) < .5
		if !layoutReady || l.H <= 0 {
			if s.layoutTries < 5 {
				s.layoutTries++
				return true
			}
			s.stop()
			return false
		}
		line = l
	} else {
		if s.composing || field.H <= 0 {
			s.stop()
			return false
		}
		line = mygo.Rect{H: field.H}
	}
	line.Y += field.Y
	if line.H > view.H-80 {
		s.stop()
		return false
	}
	s.layoutTries = 0
	curY := s.scroll.Y()
	d := line.Y + line.H/2 - (view.Y + view.H/2)
	d = max(-curY, min(s.scroll.MaxY()-curY, d))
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
		} else {
			step = d
		}
	}
	if !s.reveal {
		s.lastStep = time.Time{}
	}
	s.snap = false
	s.scroll.ScrollTo(s.scroll.X(), curY+step)
	return s.reveal
}
