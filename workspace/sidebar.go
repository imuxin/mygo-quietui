// Package workspace composes Quiet's workspace components for MyGo.
package workspace

import (
	"slices"
	"time"
	"unicode/utf8"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	quiet "github.com/imuxin/mygo-quietui/ui"
)

// Entry is a sidebar item. IDs are stable, nonempty and unique within a tree.
// A non-nil Children slice denotes a folder, including an empty folder.
// Top-level folders form section headings. Icon defaults to a document or folder.
type Entry struct {
	ID, Title string
	Icon      icon.Name
	Children  []Entry
}

// SidebarProps connects a sidebar to the caller's tree. Selected and OnSelect
// control the current page. Omitting both keeps selection local. Expanded, if
// supplied, is read each frame and updated on clicks, keys and drag dwell.
// Missing keys are closed. With a nil map, folders start open and fold locally.
// OnMove synchronously commits a drop, returning true on success. An empty
// parent means the root and an empty before means append among that parent's
// children. With nil OnMove the sidebar is navigation-only.
//
// Menu supplies a row's commands. They open from a "…" button that fades in
// at the row's end under the pointer and from a secondary click on the row.
// New supplies the creation menu of a folder's "+" button, beside its "…".
// Both are called for every visible row each frame; an empty result leaves
// the row without that button.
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
}

// Sidebar builds a scrollable tree, filling its parent's height by default.
// Set Height for a fixed viewport or Grow(1) below a header in a bounded
// column. Label names the tree for assistive technology. Tab enters the tree,
// arrows and typeahead move focus, and Enter or Space activates a row. A
// disclosure expands or collapses its folder. A flat list of leaves uses
// Quiet's vertically constrained pinned-row reorder.
func Sidebar(c *mygo.Context, entries []Entry, props ...SidebarProps) mygo.Element {
	tree := mygo.TreeBase(c)
	root := tree.Root.FillWidth().FillHeight().MinHeight(0).Label("侧栏导航")
	if !root.Valid() {
		return root
	}
	var p SidebarProps
	if len(props) > 0 {
		p = props[0]
	}
	s := mygo.Local(root, sidebarKey{}, newSidebarState)
	root.Draw(func(_ *mygo.Painter, r mygo.Rect) { s.viewport = r })
	if p.OnMove != nil || s.drag != nil {
		root.HandleInput(func(ev mygo.InputEvent) bool { return s.input(ev, p) })
	}
	root.Children(func() {
		quiet.ScrollArea(c, &s.scroll, func() {
			mygo.Column(c).FillWidth().Padding(0, sidebarInset, 8).Shrink(0).Children(func() {
				v := sidebarView{c: c, tree: tree, state: s, props: p, theme: theme.Current(c)}
				v.build(entries)
			})
		}).FillWidth().Grow(1).MinHeight(0).Role(mygo.RoleNone)
	})
	return root
}

type sidebarKey struct{}
type closingSidebarRow string

type sidebarState struct {
	expanded                       map[string]bool
	selected, click, focus, reopen string
	lastFocused, lastSelected      string
	followSelection                bool
	scroll                         mygo.ScrollState
	viewport, bounds               mygo.Rect // window DIPs, refreshed by layout/paint
	last                           time.Time
	rows, closing                  []sidebarRow
	index                          map[string]int
	fx                             map[string]*sidebarFX
	drawers                        map[string]*sidebarDrawer
	pill                           sidebarPill
	flat                           bool
	drag                           *sidebarDrag
	slot, zone                     *sidebarWash
	renameID, renameDraft          string
	renameFocus                    bool
	renameFade                     sidebarFade
}

func newSidebarState() sidebarState {
	return sidebarState{expanded: make(map[string]bool), fx: make(map[string]*sidebarFX), drawers: make(map[string]*sidebarDrawer)}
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
}

func (s *sidebarState) current(p SidebarProps) string {
	if p.Selected != "" || p.OnSelect != nil {
		return p.Selected
	}
	return s.selected
}

func (s *sidebarState) activate(p SidebarProps, entry Entry) {
	if entry.Children != nil {
		if s.current(p) == entry.ID {
			s.expand(p, entry.ID, !s.isOpen(p, entry.ID))
		} else {
			s.expand(p, entry.ID, true)
		}
		s.kick(entry.ID, 3.5)
	}
	if p.OnSelect != nil {
		p.OnSelect(entry.ID)
	} else if p.Selected == "" {
		s.selected = entry.ID
	}
}

type sidebarView struct {
	c         *mygo.Context
	tree      mygo.TreeParts
	state     *sidebarState
	props     SidebarProps
	theme     *token.Theme
	rows      []sidebarRow
	items     []mygo.Element
	hot       string
	foundDrag bool
}

func (v *sidebarView) build(entries []Entry) {
	s, c := v.state, v.c
	now := c.Now()
	f := sidebarFrame{dt: 1.0 / 120, still: c.Instant() || c.Preferences().ReduceMotion}
	if !s.last.IsZero() {
		f.dt = min(.032, max(0, float32(now.Sub(s.last).Seconds())))
	}
	s.last = now
	s.flat = !slices.ContainsFunc(entries, func(e Entry) bool { return e.Children != nil })
	if s.drag != nil && v.props.OnMove == nil {
		s.release(v.props, true)
	}
	root := mygo.Column(c).FillWidth().Shrink(0)
	previousFocus := s.lastFocused
	root.Children(func() { v.itemsIn(entries, "") })
	s.click = ""
	if s.drag != nil && !v.foundDrag {
		s.release(v.props, true)
	}
	if s.project(v.rows, v.props, now) {
		c.Invalidate() // Dwell opened a folder after its native items were built.
	}
	selected := s.current(v.props)
	width := s.bounds.W
	if width == 0 {
		width = max(0, s.viewport.W-2*sidebarInset)
	}
	wasFolding := len(s.drawers) != 0
	revealSelection := selected != "" && (selected != s.lastSelected || s.followSelection && s.lastFocused == previousFocus)
	s.lastSelected = selected
	height := s.layout(&f, v.rows, width, selected, v.hot)
	v.syncRename(&f)
	folding := len(s.drawers) != 0
	s.followSelection = revealSelection && folding
	root.Height(height).Draw(func(p *mygo.Painter, r mygo.Rect) {
		if r.W != width {
			c.Invalidate()
		}
		s.bounds = r
		v.background(p, r, now)
	})
	tab := s.lastFocused
	if _, ok := s.index[tab]; !ok {
		tab = selected
	}
	_, hasTab := s.index[tab]
	for i, item := range v.items {
		r := &s.rows[i]
		item.TabStop(!hasTab || r.entry.ID == tab)
		revealRename := s.renameID == r.entry.ID && s.renameFocus
		v.row(item, r, s.fx[r.entry.ID], true)
		// A search can select a row without moving keyboard focus. Follow it
		// through the opening drawer, then let the user scroll freely again.
		reveal := revealRename || (wasFolding || folding) && item.FocusVisible()
		if revealSelection {
			reveal = reveal || r.entry.ID == selected
		}
		if reveal && s.lifted() == nil {
			item.ScrollIntoView()
		}
	}
	root.Children(func() {
		for i := range s.closing {
			r := &s.closing[i]
			v.row(mygo.Row(c.Key(closingSidebarRow(r.entry.ID))).AccessHidden(true).IgnoreInput(true), r, nil, false)
		}
		if s.renameID != "" {
			if i, ok := s.index[s.renameID]; ok {
				v.renameField(&s.rows[i])
			}
		}
	})
	if d := s.lifted(); d != nil {
		if d.hover != "" && !s.isOpen(v.props, d.hover) {
			f.moving = true
			c.After(max(0, sidebarDwell-now.Sub(d.hoverSince)))
		}
		v.overlay(d)
	}
	if f.moving {
		c.AnimationFrame()
	}
}

func (v *sidebarView) itemsIn(entries []Entry, parent string) {
	s, c := v.state, v.c
	for _, entry := range entries {
		if entry.ID == "" {
			continue
		}
		open := entry.Children != nil && s.isOpen(v.props, entry.ID)
		var branch *bool
		if entry.Children != nil {
			branch = &open
		}
		c.Key(entry.ID)
		item := v.tree.Item(branch)
		if branch != nil && open != s.isOpen(v.props, entry.ID) {
			s.expand(v.props, entry.ID, open)
		}
		row := item.Row.Label(entry.label()).Radius(sidebarRadius).FocusRing(true).Cursor(mygo.CursorPointer)
		if s.focus == entry.ID {
			row.Focus()
			s.focus = ""
		}
		if d := s.drag; d != nil && d.id == entry.ID {
			v.foundDrag = true
			if row.Shortcut(0, mygo.KeyEscape) {
				s.release(v.props, true)
			}
		}
		if (row.Clicked() && s.renameID != entry.ID) || s.click == entry.ID {
			s.click = ""
			s.activate(v.props, entry)
			if branch != nil {
				open = s.isOpen(v.props, entry.ID)
			}
		}
		row.AccessSelected(s.current(v.props) == entry.ID)
		if d := s.lifted(); d != nil && d.id == entry.ID {
			// The press keeps a keyboard focus for Escape. The only visible
			// face is the overlay; its subtree makes no drop targets.
			b := d.original.box
			row.Absolute().Left(b.X).Top(b.Y).Size(b.W, b.H).Opacity(0).AccessHidden(true).PassThrough()
			continue
		}
		if row.Focused() {
			s.lastFocused = entry.ID
		}
		if row.Hovered() {
			v.hot = entry.ID
		}
		v.rows = append(v.rows, sidebarRow{entry: entry, parent: parent, depth: item.Depth(), open: open})
		v.items = append(v.items, row)
		// TreeBase owns the hierarchy, disclosure actions and roving focus.
		// Its transparent groups share the root coordinate space so a row can
		// travel across parents, including a landing while its drawer opens.
		item.Group(func() { v.itemsIn(entry.Children, entry.ID) }).Absolute().Top(0).Bottom(0).Left(0).Right(0).PassThrough()
	}
}

func (e Entry) label() string {
	if e.Title != "" {
		return e.Title
	}
	return e.ID
}

func (v *sidebarView) background(p *mygo.Painter, origin mygo.Rect, now time.Time) {
	s := v.state
	ink := theme.Color(v.theme.Colors.Foreground)
	fill := func(r mygo.Rect, alpha, radius float32) {
		r.X += origin.X
		r.Y += origin.Y
		p.Fill(r, ink.Alpha(alpha), radius)
	}
	if z := s.zone; z != nil {
		fill(z.pos.rect(), .05*sidebarUnit(z.alpha.p), sidebarRadius+3)
	}
	if d := s.lifted(); d != nil && d.hover != "" && !s.isOpen(v.props, d.hover) {
		if i, ok := s.index[d.hover]; ok {
			b := s.rows[i].box
			left := 1 - sidebarUnit(float32(now.Sub(d.hoverSince))/float32(sidebarDwell))
			b.W *= 1 - left*left
			fill(b, .08, sidebarRadius)
		}
	}
	if i, ok := s.index[s.pill.id]; ok {
		r := s.rows[i]
		paint := func() { fill(s.pill.pos.rect(), .072*r.reveal, sidebarRadius) }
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

func (v *sidebarView) row(el mygo.Element, r *sidebarRow, fx *sidebarFX, live bool) {
	b := r.faceBox()
	el.Absolute().Left(b.X).Top(b.Y).Size(max(0, b.W), b.H).Radius(sidebarRadius).Opacity(r.reveal)
	var hot, glow, lift float32
	pop := float32(1)
	if fx != nil {
		hot, glow, lift, pop = sidebarUnit(fx.hover.p), sidebarUnit(fx.glow.p), sidebarUnit(fx.lift.p), max(.5, fx.pop.p)
	}
	if r.clipped && lift < .005 {
		el.ClipInset(max(0, r.lo-b.Y), 0, max(0, b.Y+b.H-r.hi), 0, 0)
	}
	s := v.state
	selected := s.pill.id == r.entry.ID
	receiving := s.lifted() != nil && s.inside(s.drag.at) && s.drag.parent == r.entry.ID
	ink := theme.Color(v.theme.Colors.Foreground)
	if lift > .005 {
		el.ZIndex(1)
		v.raised(el, lift, lift)
	}
	el.Draw(func(p *mygo.Painter, box mygo.Rect) {
		if glow > .005 {
			p.Fill(box, ink.Alpha(.07*glow), sidebarRadius)
		}
		if hot > .005 && !selected && !receiving {
			p.Fill(box, ink.Alpha(.045*hot), sidebarRadius)
		}
	})
	renaming := live && s.renameID == r.entry.ID
	var acts sidebarActions
	if live && lift < .005 && !renaming {
		acts = v.rowActions(el, r.entry)
	}
	reveal := acts.reveal(hot)
	v.face(el, r, r.appearance(live, receiving), hot, pop, selected || receiving, acts.width()*reveal, renaming)
	if acts.any() {
		v.actions(el, r.entry, acts, reveal)
	}
}

func (v *sidebarView) syncRename(f *sidebarFrame) {
	s := v.state
	want := v.props.Renaming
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
		s.renameFocus = true
		s.renameFade = sidebarFade{}
	default:
		if _, ok := s.index[s.renameID]; !ok {
			v.finishRename(false, false)
			return
		}
	}
	f.fade(&s.renameFade, 1, 900, 60)
}

func (v *sidebarView) finishRename(commit, focusRow bool) {
	s := v.state
	id, draft := s.renameID, s.renameDraft
	if id == "" {
		return
	}
	s.renameID, s.renameFocus = "", false
	if focusRow {
		s.focus = id
	}
	if v.props.OnRename != nil {
		v.props.OnRename(id, draft, commit)
	}
}

// sidebarActions holds one row's commands and the open flags of their menus,
// which live with the row so a menu survives the row moving.
type sidebarActions struct {
	menu, create          []quiet.MenuItem
	more, adding, context *bool
}

type sidebarMenusKey struct{}

type sidebarMenus struct{ more, adding, context bool }

func (v *sidebarView) rowActions(el mygo.Element, e Entry) sidebarActions {
	var a sidebarActions
	if v.props.Menu != nil {
		a.menu = v.props.Menu(e)
	}
	if v.props.New != nil && e.Children != nil {
		a.create = v.props.New(e)
	}
	if !a.any() {
		return a
	}
	open := mygo.Local(el, sidebarMenusKey{}, func() sidebarMenus { return sidebarMenus{} })
	a.more, a.adding, a.context = &open.more, &open.adding, &open.context
	return a
}

func (a sidebarActions) any() bool { return len(a.menu) != 0 || len(a.create) != 0 }

// width is the room the title gives up at full reveal: one 24-point button
// and its 4-point end margin, plus 24 for "+" and its 2-point gap.
func (a sidebarActions) width() float32 {
	var w float32
	if len(a.menu) != 0 {
		w += 28
	}
	if len(a.create) != 0 {
		w += 24
		if len(a.menu) == 0 {
			w += 4
		}
	}
	return w
}

// reveal follows the row's hover wash and holds while one of its menus shows.
func (a sidebarActions) reveal(hot float32) float32 {
	if !a.any() {
		return 0
	}
	if *a.more || *a.adding {
		return 1
	}
	return hot
}

// actions floats the row's buttons over its right end. They leave the tree's
// roving focus alone: the row's own context menu (menu key or Shift+F10)
// reaches the same commands from the keyboard.
func (v *sidebarView) actions(el mygo.Element, e Entry, a sidebarActions, reveal float32) {
	c := v.c
	title := e.label()
	quiet.ContextMenu(c, el, a.context, title, a.menu)
	el.Children(func() {
		bar := mygo.Row(c.Key("actions")).Absolute().Top((sidebarRowHeight - 24) / 2).Right(4).Gap(2)
		bar.HandleInput(func(ev mygo.InputEvent) bool {
			return ev.Kind == mygo.InputPointerDown && ev.Button == 0
		})
		bar.Children(func() {
			button := func(key string, open *bool, label string, glyph icon.Name, items []quiet.MenuItem) mygo.Element {
				b := quiet.Menu(c.Key(key), open, label, items, quiet.MenuProps{Icon: glyph, IconOnly: true})
				b.Size(24, 24).TabStop(false).Opacity(reveal).HandleInput(func(mygo.InputEvent) bool { return false })
				return b
			}
			if len(a.menu) != 0 {
				button("more", a.more, "“"+title+"”的菜单", "ellipsis", a.menu)
			}
			if len(a.create) != 0 {
				quiet.Tooltip(c, button("new", a.adding, "在“"+title+"”中新建", "plus", a.create), "新建")
			}
		})
	})
}

// Section headings carry their disclosure after the title. On ordinary
// folders the disclosure replaces the icon as the pointer comes over it.
// A closing or lifted face shows only the item's title and glyph.
type sidebarFace struct {
	title        string
	glyph, arrow icon.Name
}

func (r sidebarRow) appearance(live, receiving bool) sidebarFace {
	face := sidebarFace{title: r.entry.label()}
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

// give is the room at the row's end the title leaves to floating buttons.
func (v *sidebarView) face(el mygo.Element, r *sidebarRow, face sidebarFace, hot, pop float32, selected bool, give float32, renaming bool) {
	c := v.c
	ink := theme.Color(v.theme.Colors.Foreground)
	glyph := theme.Color(v.theme.Colors.MutedForeground)
	endPad := 6 + give
	if renaming {
		endPad = 4
	}
	el.AlignItems(mygo.Center).Padding(0, endPad, 0, 6).Children(func() {
		if face.glyph != "" {
			box := mygo.Box(c).Size(20, 20).Shrink(0).Center()
			chevron := float32(0)
			if face.arrow != "" && !renaming {
				v.disclosure(box, r)
				chevron = hot
			}
			box.Children(func() {
				icon.Glyph(c, face.glyph, 18, glyph).Scale(pop, pop).Opacity(1 - chevron).IgnoreInput(true)
				if chevron > 0 {
					icon.Glyph(c, face.arrow, 16, glyph).Absolute().Left(2).Top(2).Opacity(chevron).IgnoreInput(true)
				}
			})
		}
		if renaming {
			return
		}
		text := mygo.Text(c, face.title).SingleLine().MinWidth(0).FontSize(13).TextColor(ink)
		if face.glyph == "" {
			text.MarginStart(2).FontWeight(600)
			box := mygo.Box(c).MarginStart(2).Size(18, 18).Center().Shrink(0)
			v.disclosure(box, r)
			box.Children(func() { icon.Glyph(c, face.arrow, 12, glyph).IgnoreInput(true) })
		} else {
			text.MarginStart(9)
			if !selected {
				text.TextColor(ink.Alpha(.85))
			}
		}
	})
}

// renameField floats the inline rename input over the row's title slot as a
// sibling of the tree items so assistive technology sees RoleTextField (not
// hidden under leaf RoleTreeItem) and TreeBase shortcuts stay isolated.
func (v *sidebarView) renameField(r *sidebarRow) {
	c, s, t := v.c, v.state, v.theme
	b := r.faceBox()
	a := sidebarUnit(s.renameFade.p)
	ink := theme.Color(t.Colors.Foreground)
	// Row padding (6) + icon (20) + gap (2) + border (1) + input pad (6) = 35,
	// matching the resting title's 6 + 20 + 9 = 35 with zero horizontal shift.
	start := float32(28)
	if r.heading() {
		start = 2
	}
	w := max(0, b.W-start-4)
	in := mygo.TextInputBase(c.Key("rename"), &s.renameDraft).
		Absolute().Left(b.X+start).Top(b.Y+(b.H-24)/2).Size(w, 24).PaddingX(6).
		FontSize(13).TextColor(ink).CaretColor(ink).
		SelectionColor(theme.Color(t.Colors.Selection)).
		Label("重命名 "+r.entry.label()).FocusRing(false).
		Border(1, theme.Color(t.Colors.Ring).Alpha(a)).
		Shadow(0, 0, 0, 3, theme.Color(t.Colors.Ring.Alpha(0.35)).Alpha(a)).
		HandleInput(func(mygo.InputEvent) bool { return false })
	theme.Surface(in, theme.Color(t.Colors.Control).Alpha(a), sidebarRadius-2)
	if s.renameFocus {
		in.Focus()
		in.SetTextSelection(0, utf8.RuneCountInString(s.renameDraft))
		s.renameFocus = false
	}
	// Keep Up/Down inside the field so TreeBase's FocusGroup does not move focus away.
	in.Shortcut(0, mygo.KeyUp)
	in.Shortcut(0, mygo.KeyDown)
	switch {
	case in.Shortcut(0, mygo.KeyEscape):
		v.finishRename(false, true)
	case in.Submitted():
		v.finishRename(true, true)
	case in.FocusLeft():
		v.finishRename(true, false)
	}
}

func (r sidebarRow) disclosureLabel() string {
	if r.open {
		return "折叠 " + r.entry.label()
	}
	return "展开 " + r.entry.label()
}

func (v *sidebarView) disclosure(el mygo.Element, r *sidebarRow) {
	s := v.state
	el.Label(r.disclosureLabel()).Role(mygo.RoleNone).Radius(5)
	// The disclosure takes its own press. MyGo's native release-inside
	// click toggles it, and the enclosing drag capture never arms a row.
	el.HandleInput(func(ev mygo.InputEvent) bool {
		return ev.Kind == mygo.InputPointerDown && ev.Button == 0
	})
	if el.Clicked() {
		s.expand(v.props, r.entry.ID, !s.isOpen(v.props, r.entry.ID))
		s.kick(r.entry.ID, 3.5)
		v.c.Invalidate()
	}
}

func (v *sidebarView) raised(el mygo.Element, faceAlpha, shadowAlpha float32) {
	shadow := v.theme.Shadows.Toast
	shadow.Ring = shadow.Ring.Alpha(shadowAlpha)
	for i := range shadow.Layers {
		shadow.Layers[i].Color = shadow.Layers[i].Color.Alpha(shadowAlpha)
	}
	theme.ApplyShadow(el, shadow)
	theme.Surface(el, theme.Color(v.theme.Colors.Popover).Alpha(faceAlpha), sidebarRadius)
}

func (v *sidebarView) overlay(d *sidebarDrag) {
	s := v.state
	b := s.ghost()
	mygo.Overlay(v.c, func() {
		el := mygo.Row(v.c).Absolute().Left(s.bounds.X+b.X).Top(s.bounds.Y+b.Y).Size(b.W, b.H).IgnoreInput(true).AccessHidden(true)
		v.raised(el, 1, sidebarUnit(d.lift.p))
		v.face(el, &d.original, d.original.appearance(false, false), 0, 1, true, 0, false)
		el.PaddingStart(6 + 3*max(0, d.lift.p))
	})
}
