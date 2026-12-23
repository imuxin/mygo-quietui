package document

import (
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
)

// EditMotion shares a single drag session across all editable flows. Snapshot
// provides stable layout identities with private sibling slices. Commit runs
// once, only for a valid structural change. Text remains owned by the editor.
type EditMotion struct {
	*blockMotion
	snapshot func() Blocks
	hovered  map[*Block]int
	hot      *mygo.Signal[*Block]
	current  *mygo.Selector[*Block]
	viewport mygo.Element
	scroll   *mygo.ScrollState
}

func NewEditMotion(snapshot func() Blocks, commit func(Blocks)) *EditMotion {
	cur := theme.Bound()
	var root Blocks
	m := newBlockMotion(&root, false, nil, cur, func() s.Color { return theme.Color(cur().Colors.Foreground) })
	m.commit = commit
	hot := mygo.NewSignal[*Block](nil)
	return &EditMotion{blockMotion: m, snapshot: snapshot, hovered: make(map[*Block]int), hot: hot, current: mygo.NewSelector(hot)}
}

// Mount attaches the animation loop and overlays in document coordinates.
func (m *EditMotion) Mount(list, viewport mygo.Element, scroll *mygo.ScrollState) {
	m.viewport, m.scroll = viewport, scroll
	m.edge = m.autoScroll
	m.attachRoot(list)
	list.Children(m.drawOverlays)
}

// Flow marks the actual interior of a quote, callout, list item or column.
func (m *EditMotion) Flow(parent *Block, flow mygo.Element) {
	m.registerFlow(parent, flow)
	mygo.OnCleanup(func() { m.unregisterFlow(parent, flow) })
	flow.Style(s.Dynamic(func() s.Attr { return m.flowAttr(parent, len(parent.Children) == 0) }))
	if kindForDrag(parent) == dragColumn {
		part := &motionRow{block: parent, row: flow, sheet: flow, content: flow, meta: func() blockFlowMeta { return blockFlowMeta{} }}
		m.registerRow(part)
		mygo.OnCleanup(func() { m.unregisterRow(part) })
	}
}

func (m *EditMotion) autoScroll(dt float32) bool {
	if !m.scrollEdge(m.pointerWin, dt) {
		return false
	}
	m.updateDragPointer(m.drag, m.pointerWin)
	return true
}

func (m *EditMotion) scrollEdge(pointer mygo.Point, dt float32) bool {
	if m == nil || m.scroll == nil || !m.viewport.Valid() {
		return false
	}
	v := m.viewport.Bounds()
	speed := float32(0)
	switch {
	case pointer.Y < v.Y+20:
		speed = -600
	case pointer.Y > v.Y+v.H-20:
		speed = 600
	default:
		return false
	}
	y := mygo.Untrack(m.scroll.Y)
	next := max(0, min(mygo.Untrack(m.scroll.MaxY), y+speed*dt))
	if next == y && dt > 0 {
		return false
	}
	m.scroll.ScrollTo(mygo.Untrack(m.scroll.X), next)
	return true
}

// Pointer also allows a selected picture to be lifted from its surface.
func (m *EditMotion) Pointer(b *Block, grip mygo.Element, ev mygo.PointerEvent) bool {
	if ev.Kind == mygo.PointerPress && ev.Button == 0 {
		*m.rootPtr = m.snapshot()
	}
	m.onGripPointer(b, grip, ev)
	return m.swallow == b
}

func (m *EditMotion) bindGrip(b *Block, grip mygo.Element, open *mygo.Signal[bool]) {
	// Opening on press and retaining capture are independent. Release must
	// never toggle the menu a second time or fire an item under a moving card.
	var pointer bool
	grip.OnPointer(func(ev mygo.PointerEvent) {
		if ev.Kind == mygo.PointerPress && ev.Button == 0 {
			pointer = true
		}
		taken := m.Pointer(b, grip, ev)
		if taken || ev.Kind == mygo.PointerCancel {
			open.Set(false)
		} else if ev.Kind == mygo.PointerPress && ev.Button == 0 {
			open.Set(!open.Peek())
		}
	})
	grip.ObserveInput(func(ev mygo.InputEvent) {
		if ev.Kind == mygo.InputKeyDown {
			pointer = false
		}
		m.observeGrip(b, ev)
	})
	grip.OnClick(func() {
		if !pointer && m.swallow != b {
			open.Set(!open.Peek())
		}
		pointer = false
	})
	grip.Style(mygo.LivePose(m.gripPose(b)), mygo.LiveOpacity(func() float32 {
		if m.isHeld() {
			return 0
		}
		return 1
	}), s.When(m.heldSig, s.Cursor(s.CursorGrabbing)))
	for key, delta := range map[mygo.Key]int{mygo.KeyUp: -1, mygo.KeyDown: 1} {
		grip.OnShortcut(mygo.Shift, key, func() { *m.rootPtr = m.snapshot(); m.extendSelection(b, delta) })
	}
}

// Entering a nested row also enters every ancestor. Prefer the deepest
// mounted hit and restore its parent when crossing the child's trailing edge.
func (m *EditMotion) hover(b *Block, depth int, on bool) {
	if on {
		m.hovered[b] = depth
	} else {
		delete(m.hovered, b)
	}
	var best *Block
	for k, n := range m.hovered {
		if best == nil || n > m.hovered[best] {
			best = k
		}
	}
	m.hot.Set(best)
}

// Dragging suppresses local toolbars while the whole sheet is in motion.
func (m *EditMotion) Dragging() bool { return m.isHeld() }
func (m *EditMotion) JustMoved(b *Block) bool {
	return m != nil && m.swallow == b && mygo.Current().Now().Sub(m.flashAt) < 2*time.Second
}
