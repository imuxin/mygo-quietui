// Package workspace composes Quiet's workspace components for MyGo.
package workspace

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	quiet "github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Entry is a sidebar item. IDs are stable, nonempty and unique within a tree.
// A non-nil Children slice denotes a folder, including an empty folder.
// Top-level folders form section headings. Icon defaults to a document or folder.
type Entry struct {
	Emoji     string // Optional document emoji in the leading icon slot.
	ID, Title string
	Icon      icon.Name
	Children  []Entry
	Detail    string // trailing text, replaced by actions on hover
	Marked    bool   // status dot in the leading icon slot
}

// SidebarProps connects a sidebar to the caller's tree. Selected and OnSelect
// control the current page. Omitting both keeps selection local. Expanded, if
// supplied, is read and updated on clicks, keys and drag dwell. Missing keys
// are closed. With a nil map, folders start open and fold locally.
// OnMove synchronously commits a drop, returning true on success. An empty
// parent means the root and an empty before means append among that parent's
// children. With nil OnMove the sidebar is navigation-only.
//
// Menu supplies a row's commands. They open from a "…" button that fades in
// at the row's end under the pointer and from a secondary click on the row.
// New supplies the creation menu of a folder's "+" button, beside its "…".
// An empty result leaves the row without that button.
//
// Renaming turns the matching row's title into an inline text field, focused
// with its text selected. Enter or leaving focus commits (commit == true);
// Escape cancels (commit == false). OnRename runs once when the edit finishes.
type SidebarProps struct {
	Selected string
	OnSelect func(string)
	Expanded map[string]bool
	OnMove   func(id, parent, before string) bool
	Menu     func(Entry) []quiet.MenuItem
	New      func(Entry) []quiet.MenuItem
	Renaming string
	OnRename func(id, title string, commit bool)

	// SelectedWhen tracks selection independently of tree edits. It takes precedence over Selected.
	SelectedWhen func() string
	// ToggleFolders makes the whole folder row a disclosure instead of navigating to it.
	ToggleFolders bool
	// OnExpand notifies the owner after a click, arrow key or drag changes Expanded.
	OnExpand        func(id string, open bool)
	RowHeight       float32 // defaults to 30
	SelectedOpacity float32 // defaults to Quiet's selection wash
	// BindRow can attach a context menu and return custom trailing buttons
	// in place of Menu/New. It runs once per mounted row, keyed by ID.
	BindRow func(id string, row mygo.Element) RowActions
	// Editor supplies a caller-owned full-width input for Renaming, including
	// focus, keyboard handling and commit. The default uses OnRename.
	Editor func(id string, titleInset float32) mygo.Element
}

// RowActions renders up to two buttons. Bind a popup to open so the bar
// remains visible while the pointer moves from the trigger into its menu.
type RowActions func(open *mygo.Signal[bool], size float32)

// Sidebar builds a scrollable tree, filling its parent's height by default.
// Set Height for a fixed viewport or Grow(1) below a header in a bounded
// column. Label names the tree for assistive technology. Tab enters the tree,
// arrows and typeahead move focus, and Enter or Space activates a row. A
// disclosure expands or collapses its folder. A flat list of leaves uses
// Quiet's vertically constrained pinned-row reorder.
func Sidebar(entries []Entry, props ...SidebarProps) mygo.Element {
	var p SidebarProps
	if len(props) > 0 {
		p = props[0]
	}
	return sidebarMount(
		func() []Entry { return entries },
		func() SidebarProps { return p },
		p.SelectedWhen != nil,
		nil,
	)
}

// SidebarFunc builds a scrollable tree whose entries and props follow signals
// read by entriesFn and propsFn without remounting the sidebar.
func SidebarFunc(entriesFn func() []Entry, propsFn func() SidebarProps) mygo.Element {
	return sidebarMount(entriesFn, propsFn, true, nil)
}

func sidebarWithState(entriesFn func() []Entry, propsFn func() SidebarProps, onState func(*sidebarState)) mygo.Element {
	return sidebarMount(entriesFn, propsFn, true, onState)
}

type sidebarSnapshot struct {
	entries []Entry
	props   SidebarProps
}

func assignSig[T comparable](dst **mygo.Signal[T], v T) {
	if *dst == nil {
		*dst = mygo.NewSignal(v)
		return
	}
	(*dst).Set(v)
}

func assignSigFunc[T any](dst **mygo.Signal[T], v T, eq func(T, T) bool) {
	if *dst == nil {
		*dst = mygo.NewSignalFunc(v, eq)
		return
	}
	(*dst).Set(v)
}

func sidebarMount(entriesFn func() []Entry, propsFn func() SidebarProps, reactive bool, onState func(*sidebarState)) mygo.Element {
	if entriesFn == nil {
		entriesFn = func() []Entry { return nil }
	}
	if propsFn == nil {
		propsFn = func() SidebarProps { return SidebarProps{} }
	}
	c := mygo.Current()
	s := newSidebarState(c, entriesFn, propsFn)
	if onState != nil {
		onState(s)
	}

	root := mygo.Column().Style(
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.MinHeight(0),
		style.TextColor(func() style.Color { return theme.Color(s.getTheme().Colors.MutedForeground) }),
	).Role(mygo.RoleTree).Label(locale.SidebarNavigation())
	if !root.Valid() {
		return root
	}
	s.rootEl = root
	s.rootSize = root.Size()
	root.Draw(func(_ *mygo.Painter, r mygo.Rect) {
		s.viewport = r
	})
	root.OnKey(s.onKey)

	if reactive {
		tree := mygo.NewMemo(func() *sidebarSnapshot {
			return &sidebarSnapshot{entries: entriesFn(), props: propsFn()}
		})
		type view struct {
			*sidebarSnapshot
			selected string
		}
		mygo.Watch(func() view {
			v := view{sidebarSnapshot: tree.Get()}
			if v.props.SelectedWhen != nil {
				v.selected = v.props.SelectedWhen()
			}
			return v
		}, func(v, prev view) {
			switch {
			case prev.sidebarSnapshot == nil:
				s.reconcileWith(s.now(), false, v.entries, v.props)
			case v.sidebarSnapshot == prev.sidebarSnapshot:
				s.feedback(v.selected)
			default:
				s.wakeAndReconcileWith(v.entries, v.props)
			}
		})
	} else {
		s.reconcileWith(s.now(), false, s.entriesFn(), s.propsFn())
	}

	root.Children(func() {
		area := quiet.ScrollArea(s.scroll, func() {
			mygo.Column().Style(
				style.Width(style.Fill),
				style.NoShrink(true),
				style.Padding(0, sidebarInset, 8),
			).Children(func() {
				list := mygo.Column().Style(
					style.Width(style.Fill),
					style.NoShrink(true),
					style.Height(s.heightSig),
				)
				s.listEl = list
				s.listSize = list.Size()
				list.Draw(func(p *mygo.Painter, r mygo.Rect) {
					s.bounds = r
					s.paintBackground(p, r)
				})
				list.Children(func() {
					mygo.For(s.rowIDsSig, func(id string) string { return id }, func(id string) {
						s.mountRow(id)
					})
					mygo.For(s.closingIDsSig, func(id string) string { return id }, func(id string) {
						s.mountClosingRow(id)
					})
					mygo.DynamicOn(s.renameActiveSig.Get, func(id string) {
						if id == "" {
							return
						}
						s.mountRenameField(id)
					})
				})
			})
		}).Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0)).Role(mygo.RoleNone)
		_ = area
	})

	mygo.Show(s.ghostActiveSig.Get, func() {
		mygo.Overlay(func() {
			s.mountGhostOverlay()
		})
	})

	s.loop = mygo.OnFrame(s.onFrame)
	if !s.moving {
		s.loop.Stop()
	}
	mygo.OnCleanup(func() {
		s.clearDwellTimer()
	})

	mygo.Watch(func() float32 {
		if w := s.listSize.Get().Width; w > 0 {
			return w
		}
		if w := s.rootSize.Get().Width; w > 0 {
			return max(0, w-2*sidebarInset)
		}
		return 0
	}, func(w, prev float32) {
		if w > 0 && w != prev {
			s.measuredW = w
			if s.bounds.W == 0 {
				s.bounds.W = w
			}
			// Refresh layout for the newly measured width without stepping time.
			s.reconcile(s.now(), true)
			if s.moving {
				s.loop.Start()
			}
		}
	})

	return root
}

type sidebarRowSig struct {
	id             string
	el             mygo.Element
	row            *mygo.Signal[sidebarRow]
	actions        *mygo.Memo[float32]
	hot            *mygo.Signal[float32]
	glow           *mygo.Signal[float32]
	lift           *mygo.Signal[float32]
	pop            *mygo.Signal[float32]
	selected       *mygo.Signal[bool]
	receiving      *mygo.Signal[bool]
	renaming       *mygo.Signal[bool]
	hidden         *mygo.Signal[bool]
	liftedBox      *mygo.Signal[mygo.Rect]
	hasMenu        *mygo.Signal[bool]
	hasCreate      *mygo.Signal[bool]
	moreOpen       *mygo.Signal[bool]
	addingOpen     *mygo.Signal[bool]
	ctxOpen        *mygo.Signal[bool]
	posInSet       int
	setSize        int
	level          int
	appliedPos     int
	appliedSize    int
	appliedLevel   int
	appliedTabInit bool
	appliedTabStop bool
}

func (rs *sidebarRowSig) syncAccess(tabStop bool) {
	if !rs.el.Valid() {
		return
	}
	if rs.appliedLevel != rs.level {
		rs.el.Level(rs.level)
		rs.appliedLevel = rs.level
	}
	if rs.posInSet > 0 && rs.setSize > 0 && (rs.appliedPos != rs.posInSet || rs.appliedSize != rs.setSize) {
		rs.el.PositionInSet(rs.posInSet, rs.setSize)
		rs.appliedPos, rs.appliedSize = rs.posInSet, rs.setSize
	}
	if !rs.appliedTabInit || rs.appliedTabStop != tabStop {
		rs.el.TabStop(tabStop)
		rs.appliedTabInit, rs.appliedTabStop = true, tabStop
	}
}

type sidebarState struct {
	c         *mygo.Context
	getTheme  func() *token.Theme
	entriesFn func() []Entry
	propsFn   func() SidebarProps
	bindRow   func(string, mygo.Element) RowActions
	clockFn   func() time.Time

	rootEl, listEl                        mygo.Element
	rootSize, listSize                    mygo.Reader[mygo.Size]
	measuredW, rowHeight, selectedOpacity float32
	fading                                map[string]bool
	layoutMoving                          bool

	expanded                  map[string]bool
	selected, focus, reopen   string
	pendingReveal             string
	lastFocused, lastSelected string
	followSelection           bool
	scroll                    *mygo.ScrollState
	viewport, bounds          mygo.Rect // window DIPs, refreshed by layout/paint
	last                      time.Time
	rows, closing             []sidebarRow
	index                     map[string]int
	fx                        map[string]*sidebarFX
	drawers                   map[string]*sidebarDrawer
	pill                      sidebarPill
	flat                      bool
	drag                      *sidebarDrag
	slot, zone                *sidebarWash
	renameID, renameDraft     string
	renameFocus               bool
	renameFade                sidebarFade

	hotID, focusedID, pendingClick string
	typeahead                      string
	typeaheadAt                    time.Time
	dwellCancel                    func()
	dwellTarget                    string
	moving                         bool
	loop                           *mygo.FrameLoop

	heightSig        *mygo.Signal[float32]
	rowIDsSig        *mygo.Signal[[]string]
	closingIDsSig    *mygo.Signal[[]string]
	rowSigs          map[string]*sidebarRowSig
	closingSigs      map[string]*mygo.Signal[sidebarRow]
	renameActiveSig  *mygo.Signal[string]
	renameDraftSig   *mygo.Signal[string]
	renameRectSig    *mygo.Signal[mygo.Rect]
	renameHeadingSig *mygo.Signal[bool]
	renameAlphaSig   *mygo.Signal[float32]
	renameLabelSig   *mygo.Signal[string]
	ghostActiveSig   *mygo.Signal[bool]
	ghostRectSig     *mygo.Signal[mygo.Rect]
	ghostLiftSig     *mygo.Signal[float32]
	ghostRowSig      *mygo.Signal[sidebarRow]
}

func newSidebarState(c *mygo.Context, entriesFn func() []Entry, propsFn func() SidebarProps) *sidebarState {
	return &sidebarState{
		c:           c,
		getTheme:    theme.Bound(),
		entriesFn:   entriesFn,
		propsFn:     propsFn,
		expanded:    make(map[string]bool),
		scroll:      mygo.NewScrollState(),
		index:       make(map[string]int),
		fx:          make(map[string]*sidebarFX),
		fading:      make(map[string]bool),
		drawers:     make(map[string]*sidebarDrawer),
		rowSigs:     make(map[string]*sidebarRowSig),
		closingSigs: make(map[string]*mygo.Signal[sidebarRow]),
	}
}

func sameSidebarRow(a, b sidebarRow) bool {
	return a.entry.ID == b.entry.ID &&
		a.entry.Title == b.entry.Title &&
		a.entry.Emoji == b.entry.Emoji && a.entry.Icon == b.entry.Icon && a.entry.Detail == b.entry.Detail && a.entry.Marked == b.entry.Marked &&
		(a.entry.Children != nil) == (b.entry.Children != nil) &&
		a.parent == b.parent &&
		a.depth == b.depth &&
		a.open == b.open &&
		a.box == b.box &&
		a.layoutY == b.layoutY && a.gap == b.gap &&
		a.reveal == b.reveal &&
		a.clipped == b.clipped &&
		a.lo == b.lo &&
		a.hi == b.hi
}

func (s *sidebarState) now() time.Time {
	if s.clockFn != nil {
		return s.clockFn()
	}
	return s.c.Now()
}

func (s *sidebarState) ensureRowSig(r sidebarRow) *sidebarRowSig {
	if rs, ok := s.rowSigs[r.entry.ID]; ok {
		return rs
	}
	rs := &sidebarRowSig{
		id:         r.entry.ID,
		moreOpen:   mygo.NewSignal(false),
		addingOpen: mygo.NewSignal(false),
		ctxOpen:    mygo.NewSignal(false),
	}
	s.rowSigs[r.entry.ID] = rs
	return rs
}

func (s *sidebarState) isOpen(p SidebarProps, id string) bool {
	if p.Expanded != nil {
		return p.Expanded[id]
	}
	open, known := s.expanded[id]
	return !known || open
}

func (s *sidebarState) expand(p SidebarProps, id string, open bool) {
	if p.Expanded != nil {
		p.Expanded[id] = open
	} else {
		s.expanded[id] = open
	}
	if p.OnExpand != nil {
		p.OnExpand(id, open)
	}
}

func (s *sidebarState) current(p SidebarProps) string {
	if p.SelectedWhen != nil {
		return mygo.Untrack(p.SelectedWhen)
	}
	if p.Selected != "" || p.OnSelect != nil {
		return p.Selected
	}
	return s.selected
}

func (s *sidebarState) activate(p SidebarProps, entry Entry) {
	if entry.Children != nil {
		if p.ToggleFolders || s.current(p) == entry.ID {
			s.expand(p, entry.ID, !s.isOpen(p, entry.ID))
		} else {
			s.expand(p, entry.ID, true)
		}
		s.kick(entry.ID, 3.5)
		if p.ToggleFolders {
			s.wakeAndReconcile()
			return
		}
	}
	if p.OnSelect != nil {
		p.OnSelect(entry.ID)
	} else if p.Selected == "" {
		s.selected = entry.ID
	}
	// A reactive selection has its own watcher. Ordinary activation needs no
	// structural pass unless a folder also changed its expansion state.
	if entry.Children != nil || p.SelectedWhen == nil {
		s.wakeAndReconcile()
	}
}

func (s *sidebarState) clearDwellTimer() {
	if s.dwellCancel != nil {
		s.dwellCancel()
		s.dwellCancel = nil
	}
	s.dwellTarget = ""
}

func (s *sidebarState) onFrame(fr mygo.Frame) bool {
	now := fr.Now
	if s.clockFn != nil {
		now = s.clockFn()
	}
	if s.layoutMoving {
		s.reconcile(now, false)
	} else {
		s.stepFeedback(now, s.lastSelected)
	}
	return s.moving
}

func (s *sidebarState) wakeAndReconcile() {
	s.wakeAndReconcileWith(s.entriesFn(), s.propsFn())
}

func (s *sidebarState) wakeAndReconcileWith(entries []Entry, props SidebarProps) {
	now := s.now()
	if s.loop == nil || !s.loop.Running() {
		s.last = now
	}
	s.reconcileWith(now, false, entries, props)
	if s.moving && s.loop != nil {
		s.loop.Start()
	}
}

func (s *sidebarState) currentWidth() float32 {
	if s.bounds.W > 0 {
		return s.bounds.W
	}
	if s.measuredW > 0 {
		return s.measuredW
	}
	if s.listEl.Valid() {
		if w := s.listEl.Bounds().W; w > 0 {
			return w
		}
	}
	if s.viewport.W > 0 {
		return max(0, s.viewport.W-2*sidebarInset)
	}
	if s.rootEl.Valid() {
		if w := s.rootEl.Bounds().W; w > 0 {
			return max(0, w-2*sidebarInset)
		}
	}
	return 0
}

func (s *sidebarState) flattenEntries(entries []Entry, props SidebarProps) (visible []sidebarRow, liftedMeta *sidebarRow, foundDrag bool) {
	lifted := s.lifted()
	var walk func(items []Entry, parent string, depth int)
	walk = func(items []Entry, parent string, depth int) {
		visible = slices.Grow(visible, len(items))
		count := 0
		for _, e := range items {
			if e.ID != "" {
				count++
			}
		}
		pos := 0
		for _, entry := range items {
			if entry.ID == "" {
				continue
			}
			pos++
			if s.drag != nil && s.drag.id == entry.ID {
				foundDrag = true
			}
			open := entry.Children != nil && s.isOpen(props, entry.ID)
			meta := sidebarRow{
				entry: entry, parent: parent, depth: depth, open: open,
				posInSet: pos,
				setSize:  count,
			}
			if lifted != nil && lifted.id == entry.ID {
				liftedMeta = new(meta)
				continue
			}
			visible = append(visible, meta)
			if open && len(entry.Children) > 0 {
				walk(entry.Children, entry.ID, depth+1)
			}
		}
	}
	walk(entries, "", 0)
	return visible, liftedMeta, foundDrag
}

func (s *sidebarState) reconcile(now time.Time, holdClock bool) {
	s.reconcileWith(now, holdClock, s.entriesFn(), s.propsFn())
}

func (s *sidebarState) frame(now time.Time, holdClock bool) sidebarFrame {
	f := sidebarFrame{dt: 1.0 / 120, still: s.c.Instant() || mygo.Untrack(func() bool { return s.c.Preferences().ReduceMotion })}
	if holdClock {
		f.dt = 0
	} else if !s.last.IsZero() {
		f.dt = min(.032, max(0, float32(now.Sub(s.last).Seconds())))
	}
	if !holdClock {
		s.last = now
	}

	return f
}

func (s *sidebarState) reconcileWith(now time.Time, holdClock bool, entries []Entry, props SidebarProps) {
	f := s.frame(now, holdClock)
	s.bindRow = props.BindRow
	s.rowHeight = props.RowHeight
	if s.rowHeight <= 0 {
		s.rowHeight = sidebarRowHeight
	}
	s.selectedOpacity = props.SelectedOpacity
	if s.selectedOpacity <= 0 {
		s.selectedOpacity = .072
	}
	s.flat = !slices.ContainsFunc(entries, func(e Entry) bool { return e.Children != nil })
	if s.drag != nil && props.OnMove == nil {
		s.release(props, true)
	}

	rows, liftedMeta, foundDrag := s.flattenEntries(entries, props)
	if s.drag != nil && !foundDrag {
		s.release(props, true)
		rows, liftedMeta, _ = s.flattenEntries(entries, props)
	}
	if s.project(rows, props, now) {
		// Dwell opened a folder; show its children in the same frame.
		rows, liftedMeta, _ = s.flattenEntries(entries, props)
	}

	selected := s.current(props)
	width := s.currentWidth()
	previousFocus := s.lastFocused
	if s.focusedID != "" {
		s.lastFocused = s.focusedID
	}
	wasFolding := len(s.drawers) != 0
	revealSelection := selected != "" && (selected != s.lastSelected || s.followSelection && s.lastFocused == previousFocus)
	s.lastSelected = selected

	hot := s.hotID
	height := s.layout(&f, rows, width, selected, hot)
	s.syncRename(&f, props)
	folding := len(s.drawers) != 0
	s.followSelection = revealSelection && folding

	assignSig(&s.heightSig, height)

	// Build ordered ID list for live rows (keeping lifted row mounted hidden for pointer capture & Escape focus).
	ids := make([]string, 0, len(s.rows)+1)
	if liftedMeta != nil {
		ids = append(ids, liftedMeta.entry.ID)
	}
	// Keep rows in normal flow so MyGo can spatially index large trees. The
	// gap can be negative while drawers and springs overlap their neighbours.
	var bottom float32
	for i := range s.rows {
		ids = append(ids, s.rows[i].entry.ID)
		b := s.rows[i].faceBox()
		s.rows[i].gap = b.Y - bottom
		bottom = b.Y + b.H
	}

	// Update per-row reactive signals.
	d := s.lifted()
	if liftedMeta != nil && d != nil {
		rs := s.ensureRowSig(*liftedMeta)
		rs.posInSet, rs.setSize, rs.level = liftedMeta.posInSet, liftedMeta.setSize, liftedMeta.depth+1
		assignSigFunc(&rs.row, *liftedMeta, sameSidebarRow)
		assignSig(&rs.hidden, true)
		assignSig(&rs.liftedBox, d.original.box)
		assignSig(&rs.selected, selected == liftedMeta.entry.ID)
		assignSig(&rs.receiving, false)
		assignSig(&rs.renaming, false)
		assignSig(&rs.hot, float32(0))
		assignSig(&rs.glow, float32(0))
		assignSig(&rs.lift, float32(0))
		assignSig(&rs.pop, float32(1))
		assignSig(&rs.hasMenu, false)
		assignSig(&rs.hasCreate, false)
	}

	tab := s.lastFocused
	if _, ok := s.index[tab]; !ok {
		tab = selected
	}
	_, hasTab := s.index[tab]

	for i := range s.rows {
		r := s.rows[i]
		rs := s.ensureRowSig(r)
		rs.posInSet, rs.setSize, rs.level = r.posInSet, r.setSize, r.depth+1
		assignSig(&rs.hidden, false)
		assignSigFunc(&rs.row, r, sameSidebarRow)

		var rowHot, glow, lift float32
		pop := float32(1)
		if fx := s.fx[r.entry.ID]; fx != nil {
			rowHot = sidebarUnit(fx.hover.p)
			glow = sidebarUnit(fx.glow.p)
			lift = sidebarUnit(fx.lift.p)
			pop = max(.5, fx.pop.p)
		}
		isSel := s.pill.id == r.entry.ID
		isRecv := d != nil && s.inside(d.at) && d.parent == r.entry.ID
		isRen := s.renameID == r.entry.ID

		var prevHot, prevGlow float32
		var prevSel, prevRecv bool
		if rs.hot != nil {
			prevHot, prevGlow, prevSel, prevRecv = rs.hot.Peek(), rs.glow.Peek(), rs.selected.Peek(), rs.receiving.Peek()
		}
		assignSig(&rs.hot, rowHot)
		assignSig(&rs.glow, glow)
		assignSig(&rs.lift, lift)
		assignSig(&rs.pop, pop)
		assignSig(&rs.selected, isSel)
		assignSig(&rs.receiving, isRecv)
		assignSig(&rs.renaming, isRen)
		if rs.liftedBox == nil {
			rs.liftedBox = mygo.NewSignal(mygo.Rect{})
		}

		hasMenu := props.BindRow == nil && props.Menu != nil && len(props.Menu(r.entry)) > 0
		hasCreate := props.BindRow == nil && props.New != nil && r.entry.Children != nil && len(props.New(r.entry)) > 0
		assignSig(&rs.hasMenu, hasMenu)
		assignSig(&rs.hasCreate, hasCreate)

		if rs.el.Valid() {
			if prevHot != rowHot || prevGlow != glow || prevSel != isSel || prevRecv != isRecv {
				rs.el.Repaint()
			}
		}
	}

	// The lifted row stays mounted for pointer capture, outside the layout index.
	for id := range s.rowSigs {
		if _, visible := s.index[id]; !visible && (liftedMeta == nil || id != liftedMeta.entry.ID) {
			delete(s.rowSigs, id)
		}
	}
	assignSigFunc(&s.rowIDsSig, ids, slices.Equal)

	// Re-apply focus / tabstop / scrollIntoView after rowIDsSig updates (so newly mounted rows have el).
	for i := range s.rows {
		r := s.rows[i]
		rs := s.rowSigs[r.entry.ID]
		if rs == nil {
			continue
		}
		revealRename := s.renameID == r.entry.ID && s.renameFocus
		reveal := revealRename || (wasFolding || folding) && rs.el.Valid() && rs.el.FocusVisible()
		if revealSelection {
			reveal = reveal || r.entry.ID == selected
		}
		if !rs.el.Valid() {
			if reveal && d == nil {
				s.pendingReveal = r.entry.ID
			}
			continue
		}
		rs.syncAccess(!hasTab || r.entry.ID == tab)
		if s.focus == r.entry.ID {
			rs.el.Focus()
			s.focus = ""
		}
		if reveal && d == nil {
			rs.el.ScrollIntoView(mygo.ScrollIntoViewOptions{})
		}
	}

	// Closing drawer rows.
	closingIDs := make([]string, len(s.closing))
	closingSet := make(map[string]struct{}, len(s.closing))
	for i := range s.closing {
		r := s.closing[i]
		id := r.entry.ID
		closingIDs[i] = id
		closingSet[id] = struct{}{}
		sig, ok := s.closingSigs[id]
		if !ok {
			sig = mygo.NewSignalFunc(r, sameSidebarRow)
			s.closingSigs[id] = sig
		} else {
			sig.Set(r)
		}
	}
	for id := range s.closingSigs {
		if _, ok := closingSet[id]; !ok {
			delete(s.closingSigs, id)
		}
	}
	assignSigFunc(&s.closingIDsSig, closingIDs, slices.Equal)

	// Inline rename signals.
	if s.renameID != "" {
		if i, ok := s.index[s.renameID]; ok {
			r := s.rows[i]
			assignSig(&s.renameRectSig, r.faceBox())
			assignSig(&s.renameHeadingSig, r.heading())
			assignSig(&s.renameAlphaSig, sidebarUnit(s.renameFade.p))
			assignSig(&s.renameLabelSig, r.entry.label())
			assignSig(&s.renameActiveSig, s.renameID)
		} else {
			assignSig(&s.renameRectSig, mygo.Rect{})
			assignSig(&s.renameHeadingSig, false)
			assignSig(&s.renameAlphaSig, float32(0))
			assignSig(&s.renameLabelSig, "")
			assignSig(&s.renameActiveSig, "")
		}
	} else {
		assignSig(&s.renameRectSig, mygo.Rect{})
		assignSig(&s.renameHeadingSig, false)
		assignSig(&s.renameAlphaSig, float32(0))
		assignSig(&s.renameLabelSig, "")
		assignSig(&s.renameActiveSig, "")
	}
	if s.renameDraftSig == nil {
		s.renameDraftSig = mygo.NewSignal("")
	}

	// Ghost overlay & dwell timer.
	if d != nil {
		assignSig(&s.ghostRectSig, s.ghost())
		assignSig(&s.ghostLiftSig, d.lift.p)
		assignSigFunc(&s.ghostRowSig, d.original, sameSidebarRow)
		assignSig(&s.ghostActiveSig, true)
		if d.hover != "" && !s.isOpen(props, d.hover) {
			f.moving = true
			if s.dwellTarget != d.hover {
				s.clearDwellTimer()
				s.dwellTarget = d.hover
				wait := max(0, sidebarDwell-now.Sub(d.hoverSince))
				s.dwellCancel = s.c.After(wait, func() {
					s.dwellCancel = nil
					s.dwellTarget = ""
					s.reconcile(s.now(), false)
					if s.moving && s.loop != nil {
						s.loop.Start()
					}
				})
			}
		} else {
			s.clearDwellTimer()
		}
	} else {
		assignSig(&s.ghostRectSig, mygo.Rect{})
		assignSig(&s.ghostLiftSig, float32(0))
		assignSigFunc(&s.ghostRowSig, sidebarRow{}, sameSidebarRow)
		assignSig(&s.ghostActiveSig, false)
		s.clearDwellTimer()
	}

	if s.listEl.Valid() {
		s.listEl.Repaint()
	}
	s.layoutMoving = f.moving || d != nil
	s.moving = f.moving
}

func (s *sidebarState) syncRename(f *sidebarFrame, props SidebarProps) {
	want := props.Renaming
	switch {
	case want == "":
		s.renameID, s.renameDraft, s.renameFocus = "", "", false
		return
	case want != s.renameID:
		i, ok := s.index[want]
		if !ok {
			return
		}
		s.renameID = want
		s.renameDraft = s.rows[i].entry.label()
		s.renameDraftSig.Set(s.renameDraft)
		s.renameFocus = true
		s.renameFade = sidebarFade{}
	default:
		if _, ok := s.index[s.renameID]; !ok {
			s.finishRename(false, false)
			return
		}
	}
	if props.Editor == nil {
		f.fade(&s.renameFade, 1, 900, 60)
	}
}

func (s *sidebarState) finishRename(commit, focusRow bool) {
	id := s.renameID
	if id == "" {
		return
	}
	draft := s.renameDraftSig.Peek()
	s.renameDraft = draft
	s.renameID, s.renameFocus = "", false
	s.renameActiveSig.Set("")
	if focusRow {
		s.focus = id
	}
	props := s.propsFn()
	if props.OnRename != nil {
		props.OnRename(id, draft, commit)
	}
	s.wakeAndReconcile()
}

func (s *sidebarState) onKey(ev mygo.KeyEvent) bool {
	if s.renameID != "" {
		return false
	}
	props := s.propsFn()
	if ev.Key == mygo.KeyEscape && s.drag != nil {
		s.release(props, true)
		s.wakeAndReconcile()
		return true
	}
	if len(s.rows) == 0 {
		return false
	}
	curID := s.focusedID
	if _, ok := s.index[curID]; !ok {
		curID = s.lastFocused
	}
	curIdx, ok := s.index[curID]
	if !ok {
		curIdx = 0
		curID = s.rows[0].entry.ID
	}
	focusAt := func(idx int) bool {
		if idx < 0 || idx >= len(s.rows) {
			return false
		}
		id := s.rows[idx].entry.ID
		if rs := s.rowSigs[id]; rs != nil && rs.el.Valid() {
			rs.el.Focus(mygo.FocusOptions{FocusVisible: true})
			rs.el.ScrollIntoView(mygo.ScrollIntoViewOptions{})
			s.focusedID = id
			s.lastFocused = id
			s.wakeAndReconcile()
			return true
		}
		return false
	}

	switch ev.Key {
	case mygo.KeyDown:
		if curIdx+1 < len(s.rows) {
			return focusAt(curIdx + 1)
		}
		return true
	case mygo.KeyUp:
		if curIdx > 0 {
			return focusAt(curIdx - 1)
		}
		return true
	case mygo.KeyHome:
		return focusAt(0)
	case mygo.KeyEnd:
		return focusAt(len(s.rows) - 1)
	case mygo.KeyRight:
		r := s.rows[curIdx]
		if r.entry.Children != nil {
			if !s.isOpen(props, r.entry.ID) {
				s.expand(props, r.entry.ID, true)
				s.kick(r.entry.ID, 3.5)
				s.wakeAndReconcile()
				return true
			}
			if curIdx+1 < len(s.rows) && s.rows[curIdx+1].depth > r.depth {
				return focusAt(curIdx + 1)
			}
		}
		return true
	case mygo.KeyLeft:
		r := s.rows[curIdx]
		if r.entry.Children != nil && s.isOpen(props, r.entry.ID) {
			s.expand(props, r.entry.ID, false)
			s.kick(r.entry.ID, 3.5)
			s.wakeAndReconcile()
			return true
		}
		if r.parent != "" {
			if pi, ok := s.index[r.parent]; ok {
				return focusAt(pi)
			}
		}
		return true
	case mygo.KeyEnter, mygo.KeySpace:
		r := s.rows[curIdx]
		if s.renameID != r.entry.ID {
			s.activate(props, r.entry)
		}
		return true
	}

	// Typeahead matching by prefix (case-insensitive).
	if ev.Mods&(mygo.Cmd|mygo.Ctrl|mygo.Alt) == 0 {
		ch := keyTypeaheadRune(ev)
		if ch != "" {
			now := s.now()
			if now.Sub(s.typeaheadAt) > 700*time.Millisecond {
				s.typeahead = ""
			}
			s.typeaheadAt = now
			start := curIdx
			if s.typeahead == ch {
				// Pressing the same letter cycles to the next match.
				start = (curIdx + 1) % len(s.rows)
			} else {
				s.typeahead += ch
			}
			prefix := strings.ToLower(s.typeahead)
			for off := range len(s.rows) {
				idx := (start + off) % len(s.rows)
				if strings.HasPrefix(strings.ToLower(s.rows[idx].entry.label()), prefix) {
					return focusAt(idx)
				}
			}
		}
	}
	return false
}

func keyTypeaheadRune(ev mygo.KeyEvent) string {
	if ev.Key >= mygo.KeyA && ev.Key <= mygo.KeyZ {
		return string(rune('a' + (ev.Key - mygo.KeyA)))
	}
	if ev.Key >= mygo.Key0 && ev.Key <= mygo.Key9 {
		return string(rune('0' + (ev.Key - mygo.Key0)))
	}
	return ""
}

func (e Entry) label() string {
	if e.Title != "" {
		return e.Title
	}
	return e.ID
}

func (s *sidebarState) paintBackground(p *mygo.Painter, origin mygo.Rect) {
	now := s.now()
	ink := theme.Color(s.getTheme().Colors.Foreground)
	fill := func(r mygo.Rect, alpha, radius float32) {
		r.X += origin.X
		r.Y += origin.Y
		p.Fill(r, ink.Alpha(alpha), radius)
	}
	if z := s.zone; z != nil {
		fill(z.pos.rect(), .05*sidebarUnit(z.alpha.p), sidebarRadius+3)
	}
	props := s.propsFn()
	if d := s.lifted(); d != nil && d.hover != "" && !s.isOpen(props, d.hover) {
		if i, ok := s.index[d.hover]; ok {
			b := s.rows[i].box
			left := 1 - sidebarUnit(float32(now.Sub(d.hoverSince))/float32(sidebarDwell))
			b.W *= 1 - left*left
			fill(b, .08, sidebarRadius)
		}
	}
	if i, ok := s.index[s.pill.id]; ok {
		r := s.rows[i]
		paint := func() { fill(s.pill.pos.rect(), s.selectedOpacity*r.reveal, sidebarRadius) }
		if r.clipped && !s.pill.travel {
			p.Clip(mygo.Rect{X: origin.X, Y: origin.Y + r.lo, W: origin.W, H: max(0, r.hi-r.lo)}, 0, paint)
		} else {
			paint()
		}
	}
	if z := s.slot; z != nil {
		fill(z.pos.rect(), .08*sidebarUnit(z.alpha.p), sidebarRadius)
	}
}

func (s *sidebarState) actionWidth(rs *sidebarRowSig) float32 {
	var w float32
	hm, hc := rs.hasMenu.Get(), rs.hasCreate.Get()
	if hm {
		w += 28
	}
	if hc {
		w += 24
		if !hm {
			w += 4
		}
	}
	return w
}

func (s *sidebarState) raisedShadow(shadowAlpha float32) token.Elevation {
	shadow := s.getTheme().Shadows.Toast
	shadow.Ring = shadow.Ring.Alpha(shadowAlpha)
	for i := range shadow.Layers {
		shadow.Layers[i].Color = shadow.Layers[i].Color.Alpha(shadowAlpha)
	}
	return shadow
}

func (s *sidebarState) mountRow(id string) {
	rs := s.rowSigs[id]
	if rs == nil {
		return
	}
	initial := rs.row.Peek()

	level := rs.level
	if level <= 0 {
		level = initial.depth + 1
	}
	// Tree items are accessibility leaves. Keep their buttons as siblings
	// in the same hover and clipping region.
	wrap := mygo.Row().Key(id).PassThrough(rs.hidden).
		Style(
			style.NoShrink(true),
			style.Align(style.Center),
			style.Radius(sidebarRadius),
			style.Cursor(style.CursorPointer),
			style.Dynamic(func() style.Attr {
				if rs.hidden.Get() {
					b := rs.liftedBox.Get()
					return style.Of(style.Position(style.Absolute),
						style.Left(b.X),
						style.Top(b.Y),
						style.Width(b.W),
						style.Height(b.H),
						style.Opacity(0),
					)
				}
				r := rs.row.Get()
				b := r.faceBox()
				lift := rs.lift.Get()
				var attrs []style.Attr
				attrs = append(attrs,
					style.Margin(r.gap, 0, 0, b.X),
					style.Height(b.H),
					style.Opacity(r.reveal),
				)
				if b.W > 0 {
					attrs = append(attrs, style.Width(b.W))
				} else {
					attrs = append(attrs, style.Width(style.Fill))
				}
				if r.clipped && lift < .005 {
					attrs = append(attrs, style.ClipInset(style.Inset{
						Top:    max(0, r.lo-b.Y),
						Bottom: max(0, b.Y+b.H-r.hi),
					}))
				}
				if lift > .005 {
					attrs = append(attrs,
						style.ZIndex(1),
						theme.ShadowAttr(s.raisedShadow(lift)),
					)
				}
				return style.Of(attrs...)
			}),
		)

	wrap.OnHover(func(in bool) {
		if in {
			s.hotID = id
		} else if s.hotID == id {
			s.hotID = ""
		}
		s.fading[id] = true
		s.feedback(s.lastSelected)
	})
	wrap.Children(func() {
		s.mountItem(wrap, rs, initial, level)
	})
}

func (s *sidebarState) mountItem(wrap mygo.Element, rs *sidebarRowSig, initial sidebarRow, level int) {
	id := rs.id
	el := mygo.Row().
		Role(mygo.RoleTreeItem).
		Focusable().
		FocusRing(true).
		Level(level).
		Label(func() string { return rs.row.Get().entry.label() }).
		AccessSelected(rs.selected).
		AccessHidden(rs.hidden).
		PassThrough(rs.hidden).
		Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Radius(sidebarRadius))
	var actions RowActions
	if s.bindRow != nil {
		actions = s.bindRow(id, el)
	}
	rs.actions = mygo.NewMemo(func() float32 {
		if actions == nil && !rs.hasMenu.Get() && !rs.hasCreate.Get() {
			return 0
		}
		if rs.moreOpen.Get() || rs.addingOpen.Get() {
			return 1
		}
		if actions != nil && (el.FocusVisible() || (!el.Focused() && wrap.FocusWithin())) {
			return 1
		}
		return rs.hot.Get()
	})
	el.Style(style.Padding(func() style.Edges {
		endPad := float32(6)
		if rs.renaming.Get() {
			endPad = 4
		} else if rs.lift.Get() < .005 {
			if actions != nil {
				endPad += 52 * rs.actions.Get()
			} else if rs.hasMenu.Get() || rs.hasCreate.Get() {
				endPad += s.actionWidth(rs) * rs.actions.Get()
			}
		}
		return style.Pad(0, endPad, 0, 6)
	}))

	if initial.entry.Children != nil {
		el.Expanded(func() bool { return rs.row.Get().open })
	}

	rs.el = el
	rs.appliedLevel = level
	if rs.posInSet > 0 && rs.setSize > 0 {
		el.PositionInSet(rs.posInSet, rs.setSize)
		rs.appliedPos, rs.appliedSize = rs.posInSet, rs.setSize
	} else {
		rs.appliedPos, rs.appliedSize = 0, 0
	}
	rs.appliedTabInit = false
	if s.focus == id {
		el.Focus()
		s.focus = ""
	}
	if s.pendingReveal == id {
		s.pendingReveal = ""
		el.ScrollIntoView(mygo.ScrollIntoViewOptions{})
	}

	// Paint lifted card surface when landing, plus hover/glow wash.
	theme.SurfaceFunc(el, func() style.Color {
		lift := rs.lift.Get()
		if lift <= .005 {
			return style.Transparent
		}
		return theme.Color(s.getTheme().Colors.Popover).Alpha(lift)
	}, func() float32 { return sidebarRadius })

	el.Draw(func(p *mygo.Painter, box mygo.Rect) {
		if rs.hidden.Peek() {
			return
		}
		ink := theme.Color(s.getTheme().Colors.Foreground)
		glow := rs.glow.Peek()
		hot := rs.hot.Peek()
		selected := rs.selected.Peek()
		receiving := rs.receiving.Peek()
		if glow > .005 {
			p.Fill(box, ink.Alpha(.07*glow), sidebarRadius)
		}
		if hot > .005 && !selected && !receiving {
			p.Fill(box, ink.Alpha(.045*hot), sidebarRadius)
		}
	})

	el.OnFocus(func(in bool) {
		if in {
			s.focusedID = id
			s.lastFocused = id
		} else if s.focusedID == id {
			s.focusedID = ""
		}
	})

	el.OnPointer(func(ev mygo.PointerEvent) {
		if ev.Button != 0 {
			return
		}
		props := s.propsFn()
		if props.OnMove != nil || s.drag != nil {
			if s.pointer(id, ev, s.now(), props) {
				s.wakeAndReconcile()
			}
			return
		}
		switch ev.Kind {
		case mygo.PointerPress:
			if s.renameID != id {
				s.pendingClick = id
			}
		case mygo.PointerRelease:
			if s.pendingClick == id {
				s.pendingClick = ""
				if s.renameID != id {
					if s.rootEl.Valid() {
						if b := s.rootEl.Bounds(); b.W > 0 || b.H > 0 {
							s.viewport = b
						}
					}
					if s.listEl.Valid() {
						if b := s.listEl.Bounds(); b.W > 0 || b.H > 0 {
							s.bounds = b
						}
					}
					at := mygo.Point{X: ev.Window.X - s.viewport.X, Y: ev.Window.Y - s.viewport.Y}
					r := rs.row.Peek()
					if s.inside(at) && r.contains(s.local(at)) {
						s.activate(props, r.entry)
					}
				}
			}
		case mygo.PointerCancel:
			if s.pendingClick == id {
				s.pendingClick = ""
			}
		}
	})

	if s.bindRow == nil {
		// Secondary-click context menu.
		quiet.ContextMenuFunc(el, rs.ctxOpen, initial.entry.label(), func() []quiet.MenuItem {
			props := s.propsFn()
			if props.Menu == nil {
				return nil
			}
			return props.Menu(rs.row.Peek().entry)
		})
	}

	// Return focus to the row when a row menu closes (unless rename started).
	refocusOnClose := func(open, prev bool) {
		if prev && !open && s.renameID == "" && rs.el.Valid() {
			rs.el.Focus(mygo.FocusOptions{PreventScroll: true})
			s.focusedID = id
			s.lastFocused = id
			s.wakeAndReconcile()
		}
	}
	if actions != nil || s.bindRow == nil {
		mygo.Watch(rs.moreOpen.Get, refocusOnClose)
		if actions == nil {
			mygo.Watch(rs.addingOpen.Get, refocusOnClose)
		}
	}
	el.Children(func() { s.mountLiveFace(rs) })
	mygo.Show(func() bool {
		if rs.hidden.Get() || rs.renaming.Get() || rs.lift.Get() >= .005 {
			return false
		}
		if actions != nil {
			return initial.entry.Children != nil || rs.actions.Get() > 0
		}
		return rs.hasMenu.Get() || rs.hasCreate.Get()
	}, func() { s.mountRowActions(rs, actions) })
}

func (s *sidebarState) mountRowActions(rs *sidebarRowSig, actions RowActions) {
	bar := mygo.Row().Key("actions").Style(
		style.Position(style.Absolute),
		style.Top(func() float32 { return (rs.row.Get().box.H - 24) / 2 }),
		style.Right(4),
		style.Gap(2), style.Align(style.Center),
		style.Opacity(rs.actions),
	).IgnoreInput(func() bool { return rs.actions.Get() <= 0 })
	if actions != nil {
		bar.Hidden(func() bool { return rs.actions.Get() == 0 })
	}
	bar.OnPointer(func(ev mygo.PointerEvent) {})
	bar.Children(func() {
		if actions != nil {
			actions(rs.moreOpen, 24)
			return
		}
		mygo.Show(rs.hasMenu.Get, func() {
			title := rs.row.Peek().entry.label()
			b := quiet.MenuFunc(rs.moreOpen, locale.FileActions(title), func() []quiet.MenuItem {
				props := s.propsFn()
				if props.Menu == nil {
					return nil
				}
				return props.Menu(rs.row.Peek().entry)
			}, quiet.MenuProps{Icon: "ellipsis", IconOnly: true}).Key("more")
			b.Style(
				style.Width(24),
				style.Height(24),
			).TabStop(false)
		})
		mygo.Show(rs.hasCreate.Get, func() {
			title := rs.row.Peek().entry.label()
			b := quiet.MenuFunc(rs.addingOpen, locale.CreateHere(title), func() []quiet.MenuItem {
				props := s.propsFn()
				if props.New == nil {
					return nil
				}
				return props.New(rs.row.Peek().entry)
			}, quiet.MenuProps{Icon: "plus", IconOnly: true}).Key("new")
			b.Style(
				style.Width(24),
				style.Height(24),
			).TabStop(false)
			quiet.Tooltip(b, locale.NewItem())
		})
	})
}

// Section headings carry their disclosure after the title. On ordinary
// folders the disclosure replaces the icon as the pointer comes over it.
// A closing or lifted face shows only the item's title and glyph.
type sidebarFace struct {
	emoji         string
	title, detail string
	marked        bool
	glyph, arrow  icon.Name
}

func (face sidebarFace) leading(color style.Color) mygo.Element {
	if face.emoji != "" && face.arrow == "" {
		// Emoji fonts can advance wider than the icon slot. Center the
		// natural glyph instead of letting title ellipsis replace it.
		return mygo.Box().Style(style.Width(18), style.Height(20), style.Align(style.Center), style.Justify(style.Center), style.Overflow(style.Clip)).Children(func() {
			mygo.Text(face.emoji).Style(style.FontSize(14), style.FixedLineHeight(20), style.NoWrap(true), style.NoShrink(true))
		})
	}
	return icon.Glyph(face.glyph, 18, color)
}
func (r sidebarRow) appearance(live, receiving bool) sidebarFace {
	face := sidebarFace{emoji: r.entry.Emoji, title: r.entry.label(), detail: r.entry.Detail, marked: r.entry.Marked && r.entry.Children == nil}
	if live && r.entry.Children != nil {
		face.arrow = "chevron-right"
		if r.open {
			face.arrow = "chevron-down"
		}
		if r.heading() {
			return face
		}
	}
	face.glyph = r.entry.Icon
	if face.glyph == "" {
		switch {
		case r.entry.Children == nil:
			face.glyph = "doc"
		case receiving:
			face.glyph = "folder-input"
		default:
			face.glyph = "folder"
		}
	}
	return face
}

func (r sidebarRow) disclosureLabel() string {
	if r.open {
		return locale.CollapsePrefix() + r.entry.label()
	}
	return locale.ExpandPrefix() + r.entry.label()
}

func (s *sidebarState) bindDisclosure(el mygo.Element, rs *sidebarRowSig) {
	el.Role(mygo.RoleNone).Label(func() string {
		return rs.row.Get().disclosureLabel()
	}).Style(style.Radius(5), style.Cursor(style.CursorPointer))
	el.OnClick(func() {
		props := s.propsFn()
		id := rs.id
		s.expand(props, id, !s.isOpen(props, id))
		s.kick(id, 3.5)
		s.wakeAndReconcile()
	})
}

func (s *sidebarState) mountLiveFace(rs *sidebarRowSig) {
	// Resolve the small content tree as one unit. Position, hover, selection
	// and theme changes update existing elements without rebuilding the face.
	mygo.DynamicOn(func() sidebarFace {
		return rs.row.Get().appearance(true, rs.receiving.Get())
	}, func(face sidebarFace) {
		switch {
		case face.marked:
			s.mountMark().Style(style.Margin(0, 7))
		case face.arrow == "":
			// A leaf needs no disclosure hit box. Keep its 20-point slot.
			face.leading(style.Color{}).Style(style.Margin(0, 1), style.NoShrink(true)).IgnoreInput(true)
		case face.glyph != "":
			box := mygo.Box().Style(style.Width(20), style.Height(20), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center))
			s.bindDisclosure(box, rs)
			box.Children(func() {
				glyph := face.leading(style.Color{}).IgnoreInput(true)
				chevron := func() float32 {
					if rs.renaming.Get() {
						return 0
					}
					return rs.hot.Get()
				}
				glyph.Style(style.Opacity(func() float32 { return 1 - chevron() }), style.Dynamic(func() style.Attr {
					// An identity transform still marks the row as overflowing,
					// disabling MyGo's spatial index for the entire list.
					if scale := rs.pop.Get(); scale != 1 {
						return style.Scale(scale)
					}
					return style.Attr{}
				}))
				icon.Glyph(face.arrow, 16, style.Color{}).Style(style.Position(style.Absolute), style.Left(2), style.Top(2), style.Opacity(chevron)).IgnoreInput(true)
			})
		}
		title := mygo.Text(face.title).Hidden(rs.renaming).Style(style.SingleLine(true), style.MinWidth(0), style.FontSize(13))
		if face.glyph == "" {
			title.Style(style.MarginStart(2), style.FontWeight(style.Weight(600)), style.TextColor(func() style.Color { return theme.Color(s.getTheme().Colors.Foreground) }))
			box := mygo.Box().Hidden(rs.renaming).Style(style.MarginStart(2), style.Width(18), style.Height(18), style.Align(style.Center), style.Justify(style.Center), style.NoShrink(true))
			s.bindDisclosure(box, rs)
			box.Children(func() { icon.Glyph(face.arrow, 12, style.Color{}).IgnoreInput(true) })
		} else {
			title.Style(style.MarginStart(9), style.Grow(1), style.TextColor(func() style.Color {
				ink := theme.Color(s.getTheme().Colors.Foreground)
				if rs.selected.Get() || rs.receiving.Get() {
					return ink
				}
				return ink.Alpha(.85)
			}))
		}
		if face.detail != "" {
			mygo.Text(face.detail).Hidden(func() bool { return rs.renaming.Get() || rs.actions.Get() > 0 }).
				Style(style.FontSize(11), style.SingleLine(true), style.NoShrink(true), style.MarginStart(4))
		}
	})
}

func (s *sidebarState) mountMark() mygo.Element {
	return mygo.Box().Style(style.NoShrink(true), style.Width(6), style.Height(6), style.Radius(3), style.Background(func() style.Color { return theme.Color(s.getTheme().Colors.Primary) }))
}

func (s *sidebarState) mountClosingRow(id string) {
	sig := s.closingSigs[id]
	if sig == nil {
		return
	}
	r0 := sig.Peek()
	face := r0.appearance(false, false)
	glyphColor := func() style.Color { return theme.Color(s.getTheme().Colors.MutedForeground) }
	selected := s.pill.id == r0.entry.ID

	el := mygo.Row().Key("closing:"+id).AccessHidden(true).IgnoreInput(true).Style(
		style.Position(style.Absolute),
		style.Align(style.Center),
		style.Radius(sidebarRadius),
		style.Padding(0, 6, 0, 6),
		style.Dynamic(func() style.Attr {
			r := sig.Get()
			b := r.faceBox()
			var attrs []style.Attr
			attrs = append(attrs,
				style.Left(b.X),
				style.Top(b.Y),
				style.Width(max(0, b.W)),
				style.Height(b.H),
				style.Opacity(r.reveal),
			)
			if r.clipped {
				attrs = append(attrs, style.ClipInset(style.Inset{
					Top:    max(0, r.lo-b.Y),
					Bottom: max(0, b.Y+b.H-r.hi),
				}))
			}
			return style.Of(attrs...)
		}),
	)
	el.Children(func() {
		if face.glyph != "" {
			mygo.Box().Style(
				style.Width(20),
				style.Height(20),
				style.NoShrink(true),
				style.Align(style.Center),
				style.Justify(style.Center),
			).Children(func() {
				if face.marked {
					s.mountMark()
					return
				}
				face.leading(style.Transparent).Style(
					style.TextColor(glyphColor),
				).IgnoreInput(true)
			})
		}
		mygo.Text(face.title).Style(
			style.SingleLine(true),
			style.MinWidth(0),
			style.FontSize(13),
			style.Dynamic(func() style.Attr {
				ink := theme.Color(s.getTheme().Colors.Foreground)
				if face.glyph == "" {
					return style.Of(style.MarginStart(2), style.FontWeight(style.Weight(600)), style.TextColor(ink))
				}
				color := ink
				if !selected {
					color = ink.Alpha(.85)
				}
				return style.Of(style.MarginStart(9), style.TextColor(color))
			}),
		)
	})
}

// mountRenameField floats the inline rename input over the row's title slot as
// a sibling of the tree items so assistive technology sees RoleTextField (not
// hidden under leaf RoleTreeItem) and tree key handling stays isolated.
func (s *sidebarState) mountRenameField(id string) {
	if editor := mygo.Untrack(s.propsFn).Editor; editor != nil {
		inset := float32(8)
		if !s.renameHeadingSig.Peek() {
			inset = s.renameRectSig.Peek().X + 6 + 20 + 9
		}
		editor(id, inset).Style(style.Position(style.Absolute), style.Left(0), style.Right(0),
			style.Top(func() float32 { return s.renameRectSig.Get().Y }),
			style.Height(func() float32 { return s.renameRectSig.Get().H }))
		s.renameFocus = false
		return
	}
	in := mygo.TextInputBase(s.renameDraftSig)
	in.Key("rename").
		Label(func() string { return locale.Rename() + s.renameLabelSig.Get() }).
		FocusRing(false).
		Style(
			style.Position(style.Absolute),
			style.Padding(0, 6, 0, 6),
			style.FontSize(13),
			style.Height(24),
			style.BorderWidth(1),
			style.Dynamic(func() style.Attr {
				t := s.getTheme()
				b := s.renameRectSig.Get()
				a := s.renameAlphaSig.Get()
				start := float32(28)
				if s.renameHeadingSig.Get() {
					start = 2
				}
				w := max(0, b.W-start-4)
				ink := theme.Color(t.Colors.Foreground)
				return style.Of(
					style.Left(b.X+start),
					style.Top(b.Y+(b.H-24)/2),
					style.Width(w),
					style.TextColor(ink),
					style.CaretColor(ink),
					style.SelectionColor(theme.Color(t.Colors.Selection)),
					style.BorderColor(theme.Color(t.Colors.Ring).Alpha(a)),
					style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 3, Color: theme.Color(t.Colors.Ring.Alpha(0.35)).Alpha(a)}),
				)
			}),
		)
	theme.SurfaceFunc(in.Element, func() style.Color {
		return theme.Color(s.getTheme().Colors.Control).Alpha(s.renameAlphaSig.Get())
	}, func() float32 { return sidebarRadius - 2 })

	if s.renameFocus {
		in.AutoFocus()
		in.SetTextSelection(0, utf8.RuneCountInString(s.renameDraftSig.Peek()))
		s.renameFocus = false
	}

	in.OnKey(func(ev mygo.KeyEvent) bool {
		switch ev.Key {
		case mygo.KeyUp, mygo.KeyDown:
			return true
		case mygo.KeyEscape:
			s.finishRename(false, true)
			return true
		}
		return false
	})
	in.OnSubmit(func() {
		s.finishRename(true, true)
	})
	in.OnFocusLeave(func() {
		s.finishRename(true, false)
	})
}

func (s *sidebarState) mountGhostOverlay() {
	glyphColor := func() style.Color { return theme.Color(s.getTheme().Colors.MutedForeground) }

	el := mygo.Row().IgnoreInput(true).AccessHidden(true).Style(
		style.Position(style.Absolute),
		style.Align(style.Center),
		style.Radius(sidebarRadius),
		style.Dynamic(func() style.Attr {
			b := s.ghostRectSig.Get()
			lift := s.ghostLiftSig.Get()
			return style.Of(
				style.Left(s.bounds.X+b.X),
				style.Top(s.bounds.Y+b.Y),
				style.Width(b.W),
				style.Height(b.H),
				style.Padding(0, 6, 0, 6+3*max(0, lift)),
				theme.ShadowAttr(s.raisedShadow(sidebarUnit(lift))),
			)
		}),
	)
	theme.SurfaceFunc(el, func() style.Color {
		return theme.Color(s.getTheme().Colors.Popover)
	}, func() float32 { return sidebarRadius })

	el.Children(func() {
		mygo.DynamicOn(func() sidebarFace {
			return s.ghostRowSig.Get().appearance(false, false)
		}, func(face sidebarFace) {
			if face.glyph != "" {
				mygo.Box().Style(
					style.Width(20),
					style.Height(20),
					style.NoShrink(true),
					style.Align(style.Center),
					style.Justify(style.Center),
				).Children(func() {
					if face.marked {
						s.mountMark()
						return
					}
					face.leading(style.Transparent).Style(
						style.TextColor(glyphColor),
					).IgnoreInput(true)
				})
			}
			mygo.Text(face.title).Style(
				style.SingleLine(true),
				style.MinWidth(0),
				style.FontSize(13),
				style.Dynamic(func() style.Attr {
					ink := theme.Color(s.getTheme().Colors.Foreground)
					if face.glyph == "" {
						return style.Of(style.MarginStart(2), style.FontWeight(style.Weight(600)), style.TextColor(ink))
					}
					return style.Of(style.MarginStart(9), style.TextColor(ink))
				}),
			)
		})
	})
}
