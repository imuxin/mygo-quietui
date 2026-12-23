package folder

import (
	"slices"
	"time"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// CollectionProps binds one level of the caller's library. OnPlace enables
// nesting for folders and documents, and manual reordering under SortManual.
// It can be Library.Place. OnMove retains the original document-only drop mode when
// OnPlace is nil. Actions with neither callback leave the collection readable.
type CollectionProps struct {
	Library                      *Library
	FolderID                     string
	List                         bool
	Order                        Order
	Width                        float32
	OnOpenFolder, OnOpenDocument func(string)
	OnPlace                      func(item Item, parent string, before Item) bool
	OnMove                       func(documentID, folderID string) bool
	CanMove                      func(documentID, folderID string) bool
	Actions                      CardActions
}

func (p CollectionProps) canReorder() bool { return p.OnPlace != nil && p.Order.Field == SortManual }

func (p CollectionProps) takes(item Item, folder string) bool {
	if folder == "" || !p.Library.CanPlace(item, folder) {
		return false
	}
	if item.IsFolder {
		return p.OnPlace != nil
	}
	return (p.OnPlace != nil || p.OnMove != nil) && (p.CanMove == nil || p.CanMove(item.ID, folder))
}

func (p CollectionProps) open(item Item) {
	if item.IsFolder {
		if p.OnOpenFolder != nil {
			p.OnOpenFolder(item.ID)
		}
	} else if p.OnOpenDocument != nil {
		p.OnOpenDocument(item.ID)
	}
}

type ghostState struct {
	active bool
	rect   mygo.Rect
	origin mygo.Rect
	chip   bool
	entry  entry
}

type ghostKey struct {
	active, chip bool
	item         Item
}

type cardDates struct {
	modified, created, visited time.Time
}

type cardState struct {
	item      Item
	el        mygo.Element
	faceEl    mygo.Element
	hovered   *mygo.Signal[bool]
	box       *mygo.Signal[mygo.Rect]
	slotBox   *mygo.Signal[mygo.Rect]
	poseOff   *mygo.Signal[style.Transform]
	title     *mygo.Signal[string]
	itemCount *mygo.Signal[int]
	lift      *mygo.Signal[float32]
	reveal    *mygo.Signal[float32]
	dates     *mygo.Signal[cardDates]
	pages     []Document
	doc       *Document
	hotNow    bool
}

func newCardState(e entry, box, slotBox mygo.Rect, order Order, tree tree, fx *folderMotion) *cardState {
	cs := &cardState{
		item:    e.Item,
		hovered: mygo.NewSignal(false),
		box:     mygo.NewSignal(box),
		slotBox: mygo.NewSignal(slotBox),
		poseOff: mygo.NewSignal(style.Transform{X: box.X - slotBox.X, Y: box.Y - slotBox.Y}),
		title:   mygo.NewSignal(e.title),
		dates: mygo.NewSignal(cardDates{
			modified: e.dates.modified,
			created:  e.dates.created,
			visited:  order.visited(e),
		}),
		doc: e.doc,
	}
	if e.IsFolder && fx != nil {
		pages, count := tree.papers(e.ID, fx.front)
		cs.pages = pages
		cs.itemCount = mygo.NewSignal(count)
		cs.lift = mygo.NewSignal(fx.lift())
		cs.reveal = mygo.NewSignal(unit(fx.open.p - fx.mouth.p))
	} else {
		cs.itemCount = mygo.NewSignal(0)
		cs.lift = mygo.NewSignal[float32](0)
		cs.reveal = mygo.NewSignal[float32](0)
	}
	return cs
}

func (cs *cardState) isHot() bool {
	return cs.hovered.Get() || cs.el.FocusVisible() || (cs.el.FocusWithin() && !cs.el.Focused())
}

func (cs *cardState) isHotNow() bool { return cs.hotNow }

func (cs *cardState) peekBoxTitle() (mygo.Rect, string) { return cs.box.Peek(), cs.title.Peek() }

func (cs *cardState) repaint() {
	if cs.el.Valid() {
		cs.el.Repaint()
	}
}

func (cs *cardState) focus() bool {
	if !cs.el.Valid() {
		return false
	}
	cs.el.Focus()
	return true
}

func (cs *cardState) sync(e entry, box, slotBox mygo.Rect, order Order, tree tree, fx *folderMotion, stepPhysics bool) {
	cs.box.Set(box)
	cs.slotBox.Set(slotBox)
	cs.poseOff.Set(style.Transform{X: box.X - slotBox.X, Y: box.Y - slotBox.Y})
	cs.title.Set(e.title)
	cs.doc = e.doc
	cs.dates.Set(cardDates{
		modified: e.dates.modified,
		created:  e.dates.created,
		visited:  order.visited(e),
	})
	if e.IsFolder && fx != nil {
		pages, count := tree.papers(e.ID, fx.front)
		cs.pages = pages
		cs.itemCount.Set(count)
		cs.lift.Set(fx.lift())
		cs.reveal.Set(unit(fx.open.p - fx.mouth.p))
		cs.repaint()
	} else if !stepPhysics && cs.faceEl.Valid() {
		cs.faceEl.Repaint()
	}
}

func (cs *cardState) mount(
	props CollectionProps,
	th func() *token.Theme,
	isHeld, isHeldPeek, isOver, isOverPeek func() bool,
	dragging func() bool,
	width mygo.Reader[float32],
	fxFn func() *folderMotion,
	onHotChange func(),
	onMutate func(),
	onDispose func(),
) mygo.Element {
	item := cs.item
	el := mygo.ButtonBase().Key(item).Style(
		style.MinWidth(0), style.Padding(0), style.NoShrink(true), style.Radius(18), style.Cursor(style.CursorPointer),
		style.Position(style.Absolute),
		style.Left(func() float32 { return cs.slotBox.Get().X }),
		style.Top(func() float32 { return cs.slotBox.Get().Y }),
		style.Width(func() float32 { return cs.slotBox.Get().W }),
		style.Height(func() float32 { return cs.slotBox.Get().H }),
		mygo.LivePose(cs.poseOff),
	).Label(cs.title).FocusRing(true)
	cs.el = el
	el.OnHover(cs.hovered.Set)

	mygo.OnCleanup(func() {
		cs.el = mygo.Element{}
		cs.faceEl = mygo.Element{}
		onDispose()
	})

	mygo.Watch(cs.isHot, func(hot, prev bool) {
		cs.hotNow = hot
		if hot != prev {
			if item.IsFolder {
				onHotChange()
			}
			if props.List {
				cs.repaint()
			}
		}
	})

	if props.List {
		el.Style(
			style.Direction(style.Horizontal),
			style.Align(style.Center),
			style.Justify(style.Start),
			style.Gap(10),
			style.PaddingX(12),
			style.Radius(func() float32 { return th().Geo.RowRadius }),
			style.Background(func() style.Color {
				if isHeld() {
					return style.Transparent
				}
				t := th()
				if isOver() {
					return theme.Color(t.Colors.Accent)
				}
				if cs.isHot() {
					return materialOf(t).muted
				}
				return style.Transparent
			}),
		).Draw(func(p *mygo.Painter, r mygo.Rect) {
			if isHeldPeek() || isOverPeek() || cs.hotNow {
				return
			}
			m := materialOf(mygo.Untrack(th))
			p.Line(r.X, r.Y+r.H-.5, r.X+r.W, r.Y+r.H-.5, .5, m.tint.Alpha(.12))
		})
	} else if item.IsFolder {
		el.Description(func() string {
			return locale.FolderItems(cs.itemCount.Get())
		}).Draw(func(p *mygo.Painter, r mygo.Rect) {
			if isHeldPeek() {
				return
			}
			fxFn().draw(p, r, cs.pages, materialOf(mygo.Untrack(th)))
		})
	}

	el.Children(func() {
		mygo.Show(isHeld, func() {
			topFn := func() float32 {
				if !props.List && item.IsFolder {
					return .06 * cs.box.Get().H
				}
				return 0
			}
			radiusFn := func() float32 {
				if props.List {
					return th().Geo.RowRadius
				}
				return 32
			}
			placeholder := mygo.Box().Style(
				style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(topFn), style.Bottom(0),
			).IgnoreInput(true)
			theme.SurfaceFunc(placeholder, func() style.Color { return theme.Color(th().Colors.Muted) }, radiusFn)
		}, func() {
			switch {
			case props.List:
				cs.renderListFace(props, dragging, width, th, onMutate)
			case item.IsFolder:
				cs.renderFolderFace(props.Actions, dragging, th, onMutate)
			default:
				cs.renderDocumentFace(props.Actions, dragging, th, onMutate)
			}
		})
	})

	return el
}

type deskView struct {
	folders   map[string]*folderMotion
	held      *drag
	clock     clock
	clip      mygo.Rect
	keyboard  bool
	suppress  Item
	focus     Item
	notice    string
	positions map[Item]*spring

	props       CollectionProps
	player      *Playback
	root        mygo.Element
	rootSize    mygo.Reader[mygo.Size]
	winSize     mygo.Reader[mygo.Size]
	loop        *mygo.FrameLoop
	tree        tree
	level       []entry
	grid        layout
	layoutSlots []slot
	boxes       []mygo.Rect

	itemsSig    *mygo.Signal[[]Item]
	heightSig   *mygo.Signal[float32]
	widthSig    *mygo.Signal[float32]
	draggingSig *mygo.Signal[bool]
	heldItemSig *mygo.Signal[Item]
	overIDSig   *mygo.Signal[string]
	ghostSig    *mygo.Signal[ghostState]

	cards map[Item]*cardState
}

func (v *deskView) resetPhysics() {
	v.folders = nil
	v.held = nil
	v.clock = clock{}
	v.keyboard = false
	v.suppress = Item{}
	v.focus = Item{}
	v.notice = ""
	v.positions = nil
}

// Collection draws the root shelf or the children of FolderID. Enter opens
// an item. Space picks it up. Arrows choose a folder, Shift+arrows choose a
// manual gap, Enter or Space commits, and Escape cancels.
func Collection(p CollectionProps) mygo.Element {
	el, _ := mountCollection(p)
	return el
}

func mountCollection(p CollectionProps) (mygo.Element, *deskView) {
	root := mygo.Box().Style(style.Width(style.Percent(100)), style.MinWidth(0), style.NoShrink(true))
	if !root.Valid() || p.Library == nil {
		return root, nil
	}
	v := &deskView{}
	return v.mount(root, p, nil), v
}

func (v *deskView) activeProps() CollectionProps {
	p := v.props
	if v.player != nil {
		p.Library = &v.player.library
		p.OnMove = v.player.library.Move
		p.OnPlace = v.player.library.Place
	}
	return p
}

func (v *deskView) currentWidth(tracked bool) float32 {
	var w float32
	if tracked {
		w = v.rootSize.Get().Width
		if w <= 0 {
			if v.props.Width > 0 {
				return v.props.Width
			}
			w = v.winSize.Get().Width
		}
		return w
	}
	w = v.rootSize.Peek().Width
	if w <= 0 {
		if v.props.Width > 0 {
			return v.props.Width
		}
		w = v.winSize.Peek().Width
	}
	return w
}

func (v *deskView) currentHoverID() string {
	for _, e := range v.level {
		if !e.IsFolder {
			continue
		}
		if cs := v.cards[e.Item]; cs != nil && cs.isHotNow() {
			return e.ID
		}
	}
	return ""
}

type deskSnapshot struct {
	w        float32
	height   float32
	items    []Item
	holding  bool
	heldItem Item
	overID   string
	ghost    ghostState
	moving   bool
}

func (v *deskView) computeSnapshot(now time.Time, stepPhysics bool) deskSnapshot {
	w := v.currentWidth(false)
	props := v.props
	tree := props.Library.tree()
	level := tree[props.FolderID]
	grid := layoutIn(mygo.Rect{W: w}, slices.ContainsFunc(level, func(e entry) bool { return e.IsFolder }))
	if props.List {
		grid = layout{box: mygo.Rect{Y: 33, W: w}, w: w, h: 56, cols: 1, list: true}
	}
	if v.player != nil {
		v.player.prepare(grid, now)
		// Input can take control on this very frame. Its commits always belong
		// to the study's private library, including the first pickup after Seek.
		props.Library, props.OnMove, props.OnPlace = &v.player.library, v.player.library.Move, v.player.library.Place
		tree = props.Library.tree()
		level = tree[props.FolderID]
	}
	level = props.Order.level(level)
	if d := v.held; d != nil && (d.list != props.List || d.field != props.Order.Field || !slices.ContainsFunc(level, func(e entry) bool { return e.Item == d.Item })) {
		v.held, v.keyboard = nil, false
	}
	v.tree, v.level, v.grid = tree, level, grid

	var dt float32
	if stepPhysics {
		dt = v.clock.seconds(now)
	}
	layoutSlots := make([]slot, len(level))
	for i, e := range level {
		layoutSlots[i] = slot{item: e.Item, box: grid.slot(i)}
	}
	v.layoutSlots = layoutSlots
	boxes, moving := v.advanceSlots(layoutSlots, dt)
	v.boxes = boxes

	for i, e := range level {
		v.held.trackFolder(e.Item, boxes[i])
	}
	if stepPhysics && (v.player == nil || v.player.live) {
		moving = v.frame(dt, v.currentHoverID(), grid.w, grid.h) || moving
	}

	items := make([]Item, len(level))
	for i, e := range level {
		items[i] = e.Item
	}
	holding := v.held != nil && v.held.started
	var heldItem Item
	var overID string
	var ghost ghostState
	if holding {
		heldItem = v.held.Item
		overID = v.held.over.id
		if i := slices.IndexFunc(level, func(e entry) bool { return e.Item == heldItem }); i >= 0 {
			ghost = v.held.ghost(v.root.Bounds(), level[i])
		}
	}
	return deskSnapshot{
		w:        w,
		height:   grid.height(len(level)),
		items:    items,
		holding:  holding,
		heldItem: heldItem,
		overID:   overID,
		ghost:    ghost,
		moving:   moving,
	}
}

func (v *deskView) makeCardState(e entry, box, slotBox mygo.Rect) *cardState {
	var fx *folderMotion
	if e.IsFolder {
		fx = v.folder(e.ID)
	}
	cs := newCardState(e, box, slotBox, v.props.Order, v.tree, fx)
	v.cards[e.Item] = cs
	return cs
}

func (v *deskView) reconcile(now time.Time, stepPhysics bool) bool {
	prevHeld := v.heldItemSig.Peek()
	prevOver := v.overIDSig.Peek()
	snap := v.computeSnapshot(now, stepPhysics)

	v.heightSig.Set(snap.height)
	v.widthSig.Set(snap.w)
	v.draggingSig.Set(snap.holding)
	v.heldItemSig.Set(snap.heldItem)
	v.overIDSig.Set(snap.overID)

	for i, e := range v.level {
		box := v.boxes[i]
		slotBox := v.layoutSlots[i].box
		cs := v.cards[e.Item]
		if cs == nil {
			v.makeCardState(e, box, slotBox)
			continue
		}
		var fx *folderMotion
		if e.IsFolder {
			fx = v.folder(e.ID)
		}
		cs.sync(e, box, slotBox, v.props.Order, v.tree, fx, stepPhysics)
		if v.focus == e.Item && cs.focus() {
			v.focus = Item{}
		}
	}

	if prevHeld != snap.heldItem {
		for _, item := range [...]Item{prevHeld, snap.heldItem} {
			if cs := v.cards[item]; cs != nil {
				cs.repaint()
			}
		}
	}
	if v.props.List && prevOver != snap.overID {
		for _, id := range [...]string{prevOver, snap.overID} {
			if id == "" {
				continue
			}
			if cs := v.cards[Item{ID: id, IsFolder: true}]; cs != nil {
				cs.repaint()
			}
		}
	}

	v.itemsSig.Set(snap.items)
	v.ghostSig.Set(snap.ghost)

	if v.notice != "" {
		mygo.Current().Announce(v.notice)
		v.notice = ""
	}
	return snap.moving
}

func (v *deskView) startLoop() {
	if v.loop != nil {
		v.loop.Start()
	}
}

func (v *deskView) onFrame(fr mygo.Frame) bool {
	if v.player != nil && !v.player.live {
		if !v.player.playing {
			return false
		}
		v.reconcile(fr.Now, false)
		v.player.notifyState()
		return v.player.playing
	}
	return v.reconcile(fr.Now, true)
}

func (v *deskView) syncAfterInput(wantLoop bool) {
	v.reconcile(mygo.Current().Now(), false)
	if wantLoop {
		v.startLoop()
	}
}

func (v *deskView) onMutate() {
	v.reconcile(mygo.Current().Now(), false)
}

func (v *deskView) mount(root mygo.Element, props CollectionProps, player *Playback) mygo.Element {
	c := mygo.Current()
	th := theme.Bound()

	v.props = props
	v.player = player
	v.root = root
	v.rootSize = root.Size()
	v.winSize = c.Size()
	v.cards = make(map[Item]*cardState)
	v.clock.last = c.Now()

	snap := v.computeSnapshot(c.Now(), false)
	v.itemsSig = mygo.NewSignalFunc(snap.items, slices.Equal)
	v.heightSig = mygo.NewSignal(snap.height)
	v.widthSig = mygo.NewSignal(snap.w)
	v.draggingSig = mygo.NewSignal(snap.holding)
	v.heldItemSig = mygo.NewSignal(snap.heldItem)
	v.overIDSig = mygo.NewSignal(snap.overID)
	v.ghostSig = mygo.NewSignal(snap.ghost)
	for i, e := range v.level {
		v.makeCardState(e, v.boxes[i], v.layoutSlots[i].box)
	}

	v.loop = mygo.OnFrame(v.onFrame)
	if !snap.moving && (player == nil || !player.playing) {
		v.loop.Stop()
	}

	mygo.Watch(func() float32 { return v.currentWidth(true) }, func(w, prev float32) {
		if prev != 0 && w != prev {
			v.reconcile(mygo.Current().Now(), false)
		}
	})
	if player != nil {
		mygo.Watch(player.cmdRev.Get, func(n, prev int) {
			if n != prev {
				v.reconcile(mygo.Current().Now(), false)
				if player.playing {
					v.startLoop()
				}
			}
		})
	}

	root.Style(style.Height(v.heightSig)).Draw(func(p *mygo.Painter, r mygo.Rect) {
		clip := p.Visible()
		x, y := max(r.X, clip.X), max(r.Y, clip.Y)
		// The rest of the pane below the final row is also a valid last gap.
		v.clip = mygo.Rect{X: x - r.X, Y: y - r.Y, W: max(0, min(r.X+r.W, clip.X+clip.W)-x), H: max(0, clip.Y+clip.H-y)}
	})

	root.Children(func() {
		if props.List {
			mygo.Row().Key("columns").Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(0), style.Height(33), style.Padding(0, 12, 0, 12), style.Gap(10), style.Align(style.Center)).Children(func() {
				ink := func() style.Color { return theme.Color(th().Colors.MutedForeground) }
				mygo.Text(locale.Title()).Style(style.MinWidth(0), style.Grow(1), style.SingleLine(true), style.FontSize(13), style.TextColor(ink))
				listDates(v.widthSig, func() string { return locale.DateModified() }, func() string { return locale.DateCreated() }, func() string { return locale.RecentlyVisited() }, ink)
				mygo.Box().Style(style.Width(actionRoom(props.Actions)), style.NoShrink(true))
			})
		}
		mygo.For(v.itemsSig, func(item Item) Item { return item }, func(item Item) {
			v.renderCard(item, th)
		})
	})

	mygo.DynamicOn(func() ghostKey {
		g := v.ghostSig.Get()
		return ghostKey{active: g.active, chip: g.chip, item: g.entry.Item}
	}, func(k ghostKey) {
		if !k.active {
			return
		}
		g0 := v.ghostSig.Peek()
		mygo.Overlay(func() {
			ghostW := mygo.NewMemo(func() float32 { return v.ghostSig.Get().rect.W })
			ghostH := mygo.NewMemo(func() float32 { return v.ghostSig.Get().rect.H })
			ghost := mygo.Box().Style(
				style.Position(style.Absolute),
				style.Left(func() float32 { g := v.ghostSig.Get(); return g.origin.X + g.rect.X }),
				style.Top(func() float32 { g := v.ghostSig.Get(); return g.origin.Y + g.rect.Y }),
				style.Width(ghostW),
				style.Height(ghostH),
				style.Radius(10),
				style.Dynamic(func() style.Attr { return theme.ShadowAttr(th().Shadows.Toast) }),
			).IgnoreInput(true).AccessHidden(true)
			if k.chip {
				ghost.Style(
					style.Direction(style.Horizontal),
					style.Overflow(style.Clip),
					style.Align(style.Center),
					style.PaddingX(10),
					style.Gap(10),
					style.Background(func() style.Color { return materialOf(th()).paper }),
				).Children(func() {
					rowName(g0.entry.glyph(), func() string { return g0.entry.title }, th)
				})
			} else {
				ghost.Draw(func(p *mygo.Painter, r mygo.Rect) {
					drawPaper(p, sheetIn(r), k.item.ID, true, false, materialOf(mygo.Untrack(th)))
				})
			}
		})
	})

	return root
}

func (v *deskView) renderCard(item Item, th func() *token.Theme) {
	cs := v.cards[item]
	if cs == nil {
		cs = v.makeCardState(entry{Item: item}, mygo.Rect{}, mygo.Rect{})
	}
	isHeld := func() bool { return v.draggingSig.Get() && v.heldItemSig.Get() == item }
	isHeldPeek := func() bool { return v.draggingSig.Peek() && v.heldItemSig.Peek() == item }
	isOver := func() bool { return v.draggingSig.Get() && item.IsFolder && v.overIDSig.Get() == item.ID }
	isOverPeek := func() bool { return v.draggingSig.Peek() && item.IsFolder && v.overIDSig.Peek() == item.ID }

	el := cs.mount(
		v.props,
		th,
		isHeld, isHeldPeek, isOver, isOverPeek,
		v.draggingSig.Get,
		v.widthSig,
		func() *folderMotion { return v.folder(item.ID) },
		v.startLoop,
		v.onMutate,
		func() {
			if v.cards[item] == cs {
				delete(v.cards, item)
			}
		},
	)
	if v.focus == item {
		el.AutoFocus()
		v.focus = Item{}
	}
	v.bind(el, item, cs.peekBoxTitle)
}

// Springs hold drawn coordinates. After a commit their targets become the
// caller's new layout. This keeps the neighbours where the last frame drew
// them even when a drop removes a tile or changes the grid's column count.
func (v *deskView) advanceSlots(slots []slot, dt float32) ([]mygo.Rect, bool) {
	wanted := v.held.slotTargets()
	boxes := make([]mygo.Rect, len(slots))
	moving := false
	for i, s := range slots {
		to, ok := wanted[s.item]
		if !ok {
			to = s.box
		}
		pos := v.positions[s.item]
		if pos == nil && to != s.box {
			pos = v.track(s.item, s.box)
		}
		boxes[i] = s.box
		if pos != nil {
			pos.aim(mygo.Rect{X: to.X, Y: to.Y})
			if pos.step(dt) {
				moving = true
			} else if to == s.box {
				delete(v.positions, s.item)
			}
			boxes[i].X, boxes[i].Y = pos.p[0], pos.p[1]
		}
	}
	return boxes, moving
}

func (v *deskView) track(item Item, r mygo.Rect) *spring {
	if v.positions == nil {
		v.positions = make(map[Item]*spring)
	}
	s := springAt(mygo.Rect{X: r.X, Y: r.Y})
	v.positions[item] = &s
	return &s
}
