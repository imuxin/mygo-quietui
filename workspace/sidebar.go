// Package workspace composes Quiet's workspace components for MyGo.
package workspace

import (
	"slices"
	"time"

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
type SidebarProps struct {
	Selected string
	OnSelect func(string)
	Expanded map[string]bool
	OnMove   func(id, parent, before string) bool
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
		v.row(item, r, s.fx[r.entry.ID], true)
		// A search can select a row without moving keyboard focus. Follow it
		// through the opening drawer, then let the user scroll freely again.
		reveal := (wasFolding || folding) && item.FocusVisible()
		if revealSelection {
			reveal = r.entry.ID == selected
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
		if row.Clicked() || s.click == entry.ID {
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
	v.face(el, r, r.appearance(live, receiving), hot, pop, selected || receiving)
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

func (v *sidebarView) face(el mygo.Element, r *sidebarRow, face sidebarFace, hot, pop float32, selected bool) {
	c := v.c
	ink := theme.Color(v.theme.Colors.Foreground)
	glyph := theme.Color(v.theme.Colors.MutedForeground)
	el.AlignItems(mygo.Center).Padding(0, 6).Children(func() {
		if face.glyph != "" {
			box := mygo.Box(c).Size(20, 20).Shrink(0).Center()
			chevron := float32(0)
			if face.arrow != "" {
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
		v.face(el, &d.original, d.original.appearance(false, false), 0, 1, true)
		el.PaddingStart(6 + 3*max(0, d.lift.p))
	})
}
