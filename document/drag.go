package document

import (
	"maps"
	"slices"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/token"
)

type blockDrag struct {
	handle                    *Block
	local, press, grab, card  mygo.Point
	inclusiveMidpoint         bool // Blocks.View has historically put a center hit before its row.
	extend, started, canceled bool
	ids                       Blocks
	layout                    dragLayout
	cardTop                   map[*Block]float32
	spacerAt                  mygo.Rect
	origin                    mygo.Rect
	from                      blockPlace
	end                       int
	oneFlow                   bool
	pitch                     float32
	drop                      blockDrop
	zone                      mygo.Rect // Slot, or the vertical image insertion line.
}

type rowSpring struct {
	x, y  dragAxis
	glide bool
}

type slotSpring struct {
	axes   [4]dragAxis
	target [4]float32
	fade   dragFade
}

func (sp *slotSpring) bounds() mygo.Rect {
	return mygo.Rect{X: sp.axes[0].position, Y: sp.axes[1].position, W: sp.axes[2].position, H: sp.axes[3].position}
}

type dragLayoutState struct {
	rowZ              map[*Block]int
	rowH              map[*Block]float32
	rowExtra          map[*Block]float32
	sheetW            map[*Block]float32
	sheetIgnore       map[*Block]bool
	contentClipBottom map[*Block]float32
	flowPadBottom     map[*Block]float32
	flowMinH          map[*Block]float32
	paperBlock        *Block
	paperW, paperH    float32
	dropContainer     *Block
	flashVis          bool
	flashed           Blocks
}

func newDragLayoutState() dragLayoutState {
	return dragLayoutState{
		rowZ:              make(map[*Block]int),
		rowH:              make(map[*Block]float32),
		rowExtra:          make(map[*Block]float32),
		sheetW:            make(map[*Block]float32),
		sheetIgnore:       make(map[*Block]bool),
		contentClipBottom: make(map[*Block]float32),
		flowPadBottom:     make(map[*Block]float32),
		flowMinH:          make(map[*Block]float32),
	}
}

func (a *dragLayoutState) reset() {
	clear(a.rowZ)
	clear(a.rowH)
	clear(a.rowExtra)
	clear(a.sheetW)
	clear(a.sheetIgnore)
	clear(a.contentClipBottom)
	clear(a.flowPadBottom)
	clear(a.flowMinH)
	a.paperBlock, a.paperW, a.paperH = nil, 0, 0
	a.dropContainer = nil
	a.flashVis = false
	a.flashed = nil
}

func (a *dragLayoutState) equal(b *dragLayoutState) bool {
	return a.paperBlock == b.paperBlock &&
		a.paperW == b.paperW &&
		a.paperH == b.paperH &&
		a.dropContainer == b.dropContainer &&
		a.flashVis == b.flashVis &&
		slices.Equal(a.flashed, b.flashed) &&
		maps.Equal(a.rowZ, b.rowZ) &&
		maps.Equal(a.rowH, b.rowH) &&
		maps.Equal(a.rowExtra, b.rowExtra) &&
		maps.Equal(a.sheetW, b.sheetW) &&
		maps.Equal(a.sheetIgnore, b.sheetIgnore) &&
		maps.Equal(a.contentClipBottom, b.contentClipBottom) &&
		maps.Equal(a.flowPadBottom, b.flowPadBottom) &&
		maps.Equal(a.flowMinH, b.flowMinH)
}

type blockMotion struct {
	commit    func(Blocks)
	edge      func(float32) bool
	rootPtr   *Blocks
	fixedRoot bool
	treeRev   *mygo.Signal[uint64]
	getTheme  func() *token.Theme
	inkColor  func() s.Color

	list  mygo.Element
	rows  map[*Block]*motionRow
	flows map[*Block]mygo.Element
	loop  *mygo.FrameLoop

	drag    *blockDrag
	moves   map[*Block]*rowSpring
	slot    *slotSpring
	spacer  *dragFade
	last    time.Time
	flashed Blocks
	flashAt time.Time

	anchor, head, swallow *Block
	selected              Blocks
	bodyPress             bool
	pointerWin            mygo.Point
	pointerDown           bool

	// Reactive visual state: layoutRev only bumps when structural/layout drag
	// maps change; 60Hz spring and fade frames drive LivePose/LiveOpacity directly.
	layoutRev        *mygo.Signal[uint64]
	heldSig          *mygo.Signal[bool]
	selRev           *mygo.Signal[uint64]
	cancelFlashTimer func()

	curLayout  dragLayoutState
	prevLayout dragLayoutState

	rowShift   map[*Block]mygo.Point
	gripShift  map[*Block]mygo.Point
	sheetPoses map[*Block]*mygo.Signal[s.Transform]
	gripPoses  map[*Block]*mygo.Signal[s.Transform]

	flashAlpha    float32
	flashAlphaSig *mygo.Signal[float32]

	slotVis      bool
	slotRect     mygo.Rect
	slotAlpha    float32
	slotVisSig   *mygo.Signal[bool]
	slotPoseSig  *mygo.Signal[s.Transform]
	slotSizeSig  *mygo.Signal[mygo.Size]
	slotAlphaSig *mygo.Signal[float32]

	spacerVis      bool
	spacerRect     mygo.Rect
	spacerAlpha    float32
	spacerVisSig   *mygo.Signal[bool]
	spacerPoseSig  *mygo.Signal[s.Transform]
	spacerSizeSig  *mygo.Signal[mygo.Size]
	spacerAlphaSig *mygo.Signal[float32]

	imgLineVis     bool
	imgLineRect    mygo.Rect
	imgLineVisSig  *mygo.Signal[bool]
	imgLineRectSig *mygo.Signal[mygo.Rect]

	carriedVis      bool
	carriedBlock    *Block
	carriedPos      mygo.Point
	carriedBlockSig *mygo.Signal[*Block]
	carriedPoseSig  *mygo.Signal[s.Transform]
}

func newBlockMotion(rootPtr *Blocks, fixedRoot bool, treeRev *mygo.Signal[uint64], getTheme func() *token.Theme, inkColor func() s.Color) *blockMotion {
	return &blockMotion{
		rootPtr:         rootPtr,
		fixedRoot:       fixedRoot,
		treeRev:         treeRev,
		getTheme:        getTheme,
		inkColor:        inkColor,
		rows:            make(map[*Block]*motionRow),
		flows:           make(map[*Block]mygo.Element),
		layoutRev:       mygo.NewSignal[uint64](0),
		heldSig:         mygo.NewSignal(false),
		selRev:          mygo.NewSignal[uint64](0),
		curLayout:       newDragLayoutState(),
		prevLayout:      newDragLayoutState(),
		rowShift:        make(map[*Block]mygo.Point),
		gripShift:       make(map[*Block]mygo.Point),
		sheetPoses:      make(map[*Block]*mygo.Signal[s.Transform]),
		gripPoses:       make(map[*Block]*mygo.Signal[s.Transform]),
		flashAlphaSig:   mygo.NewSignal[float32](0),
		slotVisSig:      mygo.NewSignal(false),
		slotPoseSig:     mygo.NewSignal(s.Transform{}),
		slotSizeSig:     mygo.NewSignal(mygo.Size{}),
		slotAlphaSig:    mygo.NewSignal[float32](0),
		spacerVisSig:    mygo.NewSignal(false),
		spacerPoseSig:   mygo.NewSignal(s.Transform{}),
		spacerSizeSig:   mygo.NewSignal(mygo.Size{}),
		spacerAlphaSig:  mygo.NewSignal[float32](0),
		imgLineVisSig:   mygo.NewSignal(false),
		imgLineRectSig:  mygo.NewSignal(mygo.Rect{}),
		carriedBlockSig: mygo.NewSignal[*Block](nil),
		carriedPoseSig:  mygo.NewSignal(s.Transform{}),
	}
}

func (m *blockMotion) attachRoot(list mygo.Element) {
	m.list = list
	list.ObserveInput(m.observePage)
	list.Style(s.Cursor(func() s.CursorShape {
		if m.heldSig.Get() {
			return s.CursorGrabbing
		}
		return s.CursorDefault
	}))

	m.loop = mygo.OnFrame(func(_ mygo.Frame) bool {
		return m.stepFrame()
	})
	m.loop.Stop()

	// Cancel an active drag if the window loses focus (blur).
	winActive := mygo.Current().WindowActive()
	mygo.Watch(winActive.Get, func(active, _ bool) {
		if !active && m.drag != nil {
			m.finishDrag(m.pointerWin, true)
		}
	})

	mygo.OnCleanup(func() {
		if m.loop != nil {
			m.loop.Stop()
		}
		if m.cancelFlashTimer != nil {
			m.cancelFlashTimer()
			m.cancelFlashTimer = nil
		}
	})
}

func (m *blockMotion) bumpLayout() { m.layoutRev.Set(m.layoutRev.Peek() + 1) }
func (m *blockMotion) bumpSel()    { m.selRev.Set(m.selRev.Peek() + 1) }
func (m *blockMotion) bumpTree() {
	if m.commit != nil {
		m.commit(*m.rootPtr)
	}
	if m.treeRev != nil {
		m.treeRev.Set(m.treeRev.Peek() + 1)
	}
}

func (m *blockMotion) held() bool   { return m.drag != nil && m.drag.started }
func (m *blockMotion) isHeld() bool { return m.heldSig.Get() }
func (m *blockMotion) isHeldHandle(b *Block) bool {
	return m.heldSig.Get() && m.drag != nil && m.drag.handle == b
}
func (m *blockMotion) isSelected(b *Block) bool {
	m.selRev.Get()
	return !m.heldSig.Get() && slices.Contains(m.selected, b)
}

func (m *blockMotion) registerRow(part *motionRow) {
	m.rows[part.block] = part
}

func (m *blockMotion) unregisterRow(part *motionRow) {
	if m.rows[part.block] == part {
		delete(m.rows, part.block)
		delete(m.sheetPoses, part.block)
		delete(m.gripPoses, part.block)
	}
}

func (m *blockMotion) registerFlow(b *Block, list mygo.Element) {
	m.flows[b] = list
}

func (m *blockMotion) unregisterFlow(b *Block, list mygo.Element) {
	if m.flows[b] == list {
		delete(m.flows, b)
	}
}

func (m *blockMotion) newTree() dragTree {
	return dragTree{root: m.rootPtr, fixedRoot: m.fixedRoot}
}

func (m *blockMotion) visibleOrder() Blocks {
	var order Blocks
	var walk func(Blocks)
	walk = func(bs Blocks) {
		for _, b := range bs {
			if b == nil {
				continue
			}
			_, mounted := m.rows[b]
			if mounted && kindForDrag(b) != dragColumn {
				order = append(order, b)
			}
			if mounted || kindForDrag(b) == dragColumn {
				walk(b.Children)
			}
		}
	}
	walk(*m.rootPtr)
	return order
}

func (m *blockMotion) observePage(e mygo.InputEvent) {
	switch {
	case e.Kind == mygo.InputPointerDown && e.Button == 0:
		m.bodyPress = true // A grip further down the capture chain claims its press.
		c := mygo.Current()
		c.Post(func() {
			if m.bodyPress {
				m.bodyPress = false
				if len(m.selected) > 0 || m.anchor != nil || m.head != nil {
					m.anchor, m.head, m.selected = nil, nil, nil
					m.bumpSel()
				}
			}
		})
	case e.Kind == mygo.InputKeyDown && e.Key == mygo.KeyEscape && e.Mods == 0:
		if m.drag != nil {
			m.finishDrag(m.pointerWin, true)
		} else if len(m.selected) > 0 || m.anchor != nil || m.head != nil {
			m.anchor, m.head, m.selected = nil, nil, nil
			m.bumpSel()
		}
	}
}

func (m *blockMotion) observeGrip(b *Block, e mygo.InputEvent) {
	if e.Kind == mygo.InputKeyDown && (e.Key == mygo.KeySpace || e.Key == mygo.KeyEnter) {
		m.swallow = nil
	}
}

func (m *blockMotion) extendSelection(b *Block, delta int) {
	m.swallow = b
	if m.anchor == nil {
		m.anchor, m.head = b, b
	}
	order := m.visibleOrder()
	tree := m.newTree()
	if i := slices.Index(order, m.head); i >= 0 {
		m.head = order[max(0, min(len(order)-1, i+delta))]
		m.selected = tree.selection(order, m.anchor, m.head)
		m.bumpSel()
	}
}

func (m *blockMotion) moveByKey(b *Block, drop blockDrop) {
	tree := m.newTree()
	tree.index()
	p := tree.places[b]
	bs := *tree.children(p.parent)
	if tree.move(bs[p.index:bs.sectionEnd(p.index)], drop) {
		m.bumpTree()
	}
}

func (m *blockMotion) onGripPointer(b *Block, grip mygo.Element, e mygo.PointerEvent) {
	switch e.Kind {
	case mygo.PointerPress:
		if e.Button != 0 {
			return
		}
		m.bodyPress, m.swallow = false, nil
		d := &blockDrag{
			handle: b,
			local:  mygo.Point{X: e.X, Y: e.Y},
			press:  e.Window,
			extend: e.Mods&mygo.Shift != 0,
		}
		if d.extend {
			m.swallow = b
		}
		m.drag = d
		m.pointerWin = e.Window
		m.pointerDown = true
		m.prepare(d, grip)
		// Align the right edge of narrow grips with the carried full handle.
		// Image surface presses have no grip under the pointer.
		w := grip.Bounds().W
		if w < 42 {
			d.local.X += 42 - w
		} else if w > 42 && kindForDrag(b) == dragImage {
			d.local.X += 48
		}
		if d.extend {
			m.bumpSel()
		}
	case mygo.PointerMove:
		d := m.drag
		if d == nil || d.handle != b || !m.pointerDown {
			return
		}
		m.pointerWin = e.Window
		m.updateDragPointer(d, e.Window)
	case mygo.PointerRelease:
		if e.Button != 0 {
			return
		}
		d := m.drag
		if d == nil || d.handle != b {
			return
		}
		m.pointerWin = e.Window
		m.finishDrag(e.Window, d.canceled)
	case mygo.PointerCancel:
		d := m.drag
		if d == nil || d.handle != b {
			return
		}
		m.finishDrag(m.pointerWin, true)
	}
}

func (m *blockMotion) prepare(d *blockDrag, grip mygo.Element) {
	order := m.visibleOrder()
	tree := m.newTree()
	if d.extend {
		if m.anchor == nil {
			m.anchor = d.handle
		}
		m.head = d.handle
		m.selected = tree.selection(order, m.anchor, m.head)
	} else if !slices.Contains(m.selected, d.handle) {
		m.anchor, m.head, m.selected = d.handle, d.handle, nil
		m.bumpSel()
	}
	d.ids = m.selected
	if len(d.ids) == 0 {
		d.ids = tree.selection(order, d.handle, d.handle)
	}
	d.inclusiveMidpoint = tree.fixedRoot
	d.layout = m.measureLayout(order)
	var found bool
	var cardBottom, below float32
	d.cardTop = make(map[*Block]float32, len(d.ids))
	for _, b := range d.ids {
		r, ok := d.layout.boxes[b]
		if !ok {
			continue
		} // A folded section carries its hidden blocks in the model.
		row := m.rows[b]
		meta := row.meta()
		if found {
			cardBottom += max(below, meta.above)
		}
		d.cardTop[b] = cardBottom
		cardBottom += r.span.H
		below = meta.below
		if !found {
			d.origin, found = r.span, true
			continue
		}
		left, top := min(d.origin.X, r.span.X), min(d.origin.Y, r.span.Y)
		d.origin = mygo.Rect{
			X: left,
			Y: top,
			W: max(d.origin.X+d.origin.W, r.span.X+r.span.W) - left,
			H: max(d.origin.Y+d.origin.H, r.span.Y+r.span.H) - top,
		}
	}
	wx, wy := grip.LocalToWindow(d.local.X, d.local.Y)
	d.press = mygo.Point{X: wx, Y: wy}
	x, y, _ := m.list.WindowToLocal(wx, wy)
	d.grab = mygo.Point{X: x - d.origin.X + chipPad, Y: y - d.origin.Y}
	d.pitch = d.origin.H
	if len(d.ids) == 0 {
		return
	}
	tree.index()
	d.from = tree.places[d.ids[0]]
	d.oneFlow = true
	for _, b := range d.ids {
		p := tree.places[b]
		d.oneFlow = d.oneFlow && p.parent == d.from.parent
		d.end = max(d.end, p.index+1)
	}
	if d.oneFlow {
		gap := d.layout.boxes[d.ids[0]].gap
		for _, b := range (*tree.children(d.from.parent))[d.end:] {
			if box, ok := d.layout.boxes[b]; ok {
				gap = box.gap
				break
			}
		}
		d.pitch += gap
	}
}

func (m *blockMotion) updateDragPointer(d *blockDrag, win mygo.Point) {
	dx, dy := win.X-d.press.X, win.Y-d.press.Y
	distance2 := dx*dx + dy*dy
	const liftDistance = 2
	if !d.started && !d.canceled && distance2 > liftDistance*liftDistance {
		d.started, m.swallow = true, d.handle
		m.moves, m.slot, m.spacer = nil, nil, nil
		m.last = mygo.Current().Now()
		m.heldSig.Set(true)
	}
	if !d.started || d.canceled {
		return
	}
	m.positionCard(d, win)
	// Apply card position and target immediately with dt=0 so the carried chip tracks
	// the pointer synchronously without stepping neighbor springs prematurely.
	m.applyFrame(dragTick{seconds: 0, reduced: mygo.Current().Preferences().ReduceMotion})
	if m.loop != nil {
		if !m.loop.Running() {
			m.last = mygo.Current().Now()
		}
		m.loop.Start()
	}
}

func (m *blockMotion) finishDrag(win mygo.Point, canceled bool) {
	d := m.drag
	if d == nil {
		return
	}
	m.pointerDown = false
	d.canceled = d.canceled || canceled
	c := mygo.Current()

	dx, dy := win.X-d.press.X, win.Y-d.press.Y
	distance2 := dx*dx + dy*dy
	const commitDistance = 10
	if d.started {
		inside := !d.canceled && m.positionCard(d, win)
		tree := m.newTree()
		committed := inside && !d.canceled && distance2 > commitDistance*commitDistance && tree.move(d.ids, d.drop)
		var by mygo.Point
		if committed {
			m.moves = nil
			slot := d.zone
			if m.spacer != nil && d.spacerAt.W > 0 {
				slot = d.spacerAt
			} else if m.slot != nil {
				slot = m.slot.bounds()
			}
			by = mygo.Point{X: d.card.X - slot.X, Y: d.card.Y - slot.Y}
			m.slot, m.flashed, m.flashAt = nil, d.ids, c.Now()
			m.selected, m.anchor, m.head = nil, nil, nil
			m.bumpSel()
			m.bumpTree()
		}
		if !committed || !d.drop.side() {
			for _, b := range d.ids {
				if box, visible := d.layout.boxes[b]; visible {
					if !committed {
						by = mygo.Point{X: d.card.X + chipPad - box.span.X, Y: d.card.Y + d.cardTop[b] - box.span.Y}
					}
					sp := m.spring(b)
					*sp = rowSpring{x: dragAxis{position: by.X}, y: dragAxis{position: by.Y}, glide: true}
				}
			}
		}
		m.drag = nil
		m.heldSig.Set(false)
		m.last = c.Now()
		m.applyFrame(dragTick{seconds: 0, reduced: c.Preferences().ReduceMotion})
		if m.loop != nil {
			m.loop.Start()
		}
	} else {
		if !d.extend && !d.canceled {
			m.anchor, m.head, m.selected = d.handle, d.handle, nil
			m.bumpSel()
		}
		m.drag = nil
		m.heldSig.Set(false)
	}
}

func (m *blockMotion) spring(b *Block) *rowSpring {
	if m.moves == nil {
		m.moves = make(map[*Block]*rowSpring)
	}
	sp := m.moves[b]
	if sp == nil {
		sp = &rowSpring{}
		m.moves[b] = sp
	}
	return sp
}

func (m *blockMotion) stepFrame() bool {
	c := mygo.Current()
	now := c.Now()
	tick := dragTick{seconds: dragFrameSeconds(m.last, now), reduced: c.Preferences().ReduceMotion}
	scrolling := m.held() && m.edge != nil && m.edge(tick.seconds)
	moving := m.applyFrame(tick) || scrolling
	if m.held() || moving {
		m.last = now
	} else {
		m.last = time.Time{}
	}
	return moving
}

func (m *blockMotion) clearVisualMaps() {
	m.prevLayout, m.curLayout = m.curLayout, m.prevLayout
	m.curLayout.reset()
	clear(m.rowShift)
	clear(m.gripShift)
	m.slotVis, m.spacerVis, m.imgLineVis, m.carriedVis = false, false, false, false
	m.carriedBlock = nil
	m.flashAlpha = 0
}

func (m *blockMotion) applyFrame(tick dragTick) bool {
	m.clearVisualMaps()
	var moving bool
	if m.held() {
		moving = m.preview(tick)
	} else {
		m.spacer = nil
		moving = m.stepShifts(nil, tick)
		if m.slot != nil {
			if m.slot.fade.step(0, tick) {
				moving = true
				m.slotVis = true
				m.slotRect = m.slot.bounds()
				m.slotAlpha = m.slot.fade.position
			} else {
				m.slot = nil
			}
		}
	}
	if m.updateFlash() {
		moving = true
	}
	if m.flashAlpha > 0 && len(m.flashed) > 0 {
		m.curLayout.flashVis = true
		m.curLayout.flashed = m.flashed
	}
	m.syncVisualSignals()
	return moving
}

func (m *blockMotion) syncVisualSignals() {
	for b, sig := range m.sheetPoses {
		p := m.rowShift[b]
		sig.Set(s.Transform{X: p.X, Y: p.Y})
	}
	for b, sig := range m.gripPoses {
		p := m.gripShift[b]
		sig.Set(s.Transform{X: p.X, Y: p.Y})
	}
	m.flashAlphaSig.Set(max(0, min(1, m.flashAlpha)))

	m.slotVisSig.Set(m.slotVis)
	if m.slotVis {
		m.slotPoseSig.Set(s.Transform{X: m.slotRect.X, Y: m.slotRect.Y})
		m.slotSizeSig.Set(mygo.Size{Width: m.slotRect.W, Height: m.slotRect.H})
		m.slotAlphaSig.Set(max(0, min(1, m.slotAlpha)))
	}

	m.spacerVisSig.Set(m.spacerVis)
	if m.spacerVis {
		m.spacerPoseSig.Set(s.Transform{X: m.spacerRect.X, Y: m.spacerRect.Y})
		m.spacerSizeSig.Set(mygo.Size{Width: m.spacerRect.W, Height: m.spacerRect.H})
		m.spacerAlphaSig.Set(max(0, min(1, m.spacerAlpha)))
	}

	m.imgLineVisSig.Set(m.imgLineVis)
	if m.imgLineVis {
		m.imgLineRectSig.Set(m.imgLineRect)
	}

	if m.carriedVis {
		m.carriedBlockSig.Set(m.carriedBlock)
		m.carriedPoseSig.Set(s.Transform{X: m.carriedPos.X, Y: m.carriedPos.Y})
	} else {
		m.carriedBlockSig.Set(nil)
	}

	if !m.curLayout.equal(&m.prevLayout) {
		m.bumpLayout()
	}
}

func (m *blockMotion) updateFlash() bool {
	if len(m.flashed) == 0 {
		return false
	}
	c := mygo.Current()
	elapsed := c.Now().Sub(m.flashAt)
	const duration = 2 * time.Second
	if elapsed >= duration {
		m.flashed = nil
		m.flashAlpha = 0
		if m.cancelFlashTimer != nil {
			m.cancelFlashTimer()
			m.cancelFlashTimer = nil
		}
		return false
	}
	a := min(1, float32(elapsed)/float32(duration/5), float32(duration-elapsed)/float32(duration/5))
	m.flashAlpha = a
	if elapsed >= duration/5 && elapsed < 4*duration/5 {
		if m.cancelFlashTimer == nil {
			m.cancelFlashTimer = c.After(4*duration/5-elapsed, func() {
				m.cancelFlashTimer = nil
				if m.loop != nil {
					m.loop.Start()
				}
			})
		}
		return false
	}
	return true
}

func (m *blockMotion) positionCard(d *blockDrag, win mygo.Point) bool {
	x, y, _ := m.list.WindowToLocal(win.X, win.Y)
	lb := m.list.LayoutBounds()
	inside := x >= 0 && y >= 0 && x <= lb.W && y <= lb.H
	d.card = mygo.Point{X: x - d.grab.X, Y: y - d.grab.Y}
	probe := mygo.Point{X: d.card.X + chipPad, Y: d.card.Y + min(d.origin.H, chipMaxH)/2}
	sticky := d.zone
	if m.spacer != nil && d.spacerAt.W > 0 {
		sticky = d.spacerAt
	}
	tree := m.newTree()
	if hit, line := d.sideDrop(&tree, mygo.Point{X: x, Y: y}); hit.target != nil {
		d.drop, d.zone = hit, line
		inside = true
	} else if !inside {
		d.drop, d.zone = blockDrop{}, mygo.Rect{}
	} else if d.drop.target == nil || d.drop.side() || !sticky.Contains(probe) || !tree.accepts(d.ids, d.drop) {
		d.drop, d.zone = d.findDrop(&tree, probe)
	}
	return inside
}
