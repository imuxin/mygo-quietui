package folder

import (
	"slices"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

func (v *deskView) bind(el mygo.Element, item Item, peek func() (mygo.Rect, string)) {
	canDrag := func() bool {
		p := v.activeProps()
		return p.OnPlace != nil || (!item.IsFolder && p.OnMove != nil && slices.ContainsFunc(v.layoutSlots, func(s slot) bool { return s.item.IsFolder }))
	}
	if canDrag() {
		el.KeyShortcuts(0, mygo.KeySpace)
		if !item.IsFolder {
			help := locale.EnterToOpenSpaceToPickUpUse()
			if v.activeProps().canReorder() {
				help += locale.ShiftArrowsToReorder()
			}
			el.Description(help + locale.EnterToDropEscToCancel())
		}
	}
	if item.IsFolder || v.props.OnPlace != nil || v.props.OnMove != nil || v.player != nil {
		el.OnKey(func(ev mygo.KeyEvent) bool {
			if !canDrag() {
				return false
			}
			box, title := peek()
			return v.key(ev, item, box, title)
		})
		el.OnPointer(func(ev mygo.PointerEvent) {
			if ev.Button != 0 {
				return
			}
			p := v.activeProps()
			box, _ := peek()
			at := mygo.Point{X: box.X + ev.X, Y: box.Y + ev.Y}
			switch ev.Kind {
			case mygo.PointerPress:
				v.player.takeControl()
				p = v.activeProps()
				v.keyboard, v.suppress = false, Item{}
				if item.IsFolder && !p.List {
					v.folder(item.ID).press()
				}
				if canDrag() {
					v.arm(item, box, at, v.layoutSlots, p)
				}
				v.syncAfterInput(item.IsFolder && !p.List)
			case mygo.PointerCancel:
				d := v.held
				if v.keyboard || d == nil || d.Item != item || d.returning {
					return
				}
				v.cancel()
				v.syncAfterInput(true)
			case mygo.PointerMove, mygo.PointerRelease:
				d := v.held
				if v.keyboard || d == nil || d.Item != item || d.returning {
					return
				}
				inside := v.clip.Contains(at)
				var to target
				if inside {
					to = v.targetAt(at, v.layoutSlots, p)
				}
				v.aim(at, to)
				if ev.Kind == mygo.PointerRelease {
					if d.started {
						v.suppress = item
					}
					if inside {
						v.release(p)
					} else {
						v.cancel()
					}
				}
				v.syncAfterInput(true)
			}
		})
	}
	el.OnClick(func() {
		if v.suppress == item {
			v.suppress = Item{}
			return
		}
		v.player.takeControl()
		v.activeProps().open(item)
	})
}

func (v *deskView) targetAt(at mygo.Point, slots []slot, p CollectionProps) target {
	d := v.held
	if d.source >= 0 {
		to := d.aimSlot(at, func(item Item) bool { return p.takes(d.Item, item.ID) })
		if s := v.positions[Item{ID: to.id, IsFolder: true}]; s != nil {
			to.box.X, to.box.Y = s.p[0], s.p[1]
		}
		return to
	}
	for _, s := range slots {
		if s.item.IsFolder && s.box.Contains(at) && p.takes(d.Item, s.item.ID) {
			return target{id: s.item.ID, box: s.box}
		}
	}
	return target{}
}

func (v *deskView) release(p CollectionProps) {
	d := v.held
	if d == nil || d.returning {
		return
	}
	if !d.commit(p) {
		v.cancel()
		return
	}
	if d.source >= 0 {
		if v.positions == nil {
			v.positions = make(map[Item]*spring)
		}
		d.land(v.positions)
	}
	if d.over.id != "" {
		d.arrive(v.folder(d.over.id))
	}
	v.held = nil
}

func (d *drag) commit(p CollectionProps) bool {
	parent, exists := p.Library.parent(d.Item)
	if !d.started || !exists || parent != p.FolderID {
		return false
	}
	if id := d.over.id; id != "" {
		destinationParent, shown := p.Library.parent(Item{ID: id, IsFolder: true})
		if !shown || destinationParent != p.FolderID || !p.takes(d.Item, id) {
			return false
		}
		if p.OnPlace != nil {
			return p.OnPlace(d.Item, id, Item{})
		}
		return p.OnMove(d.ID, id)
	}
	if d.gap == d.source || !p.canReorder() {
		return false
	}
	var before Item
	if d.gap+1 < len(d.slots) {
		before = d.occupant(d.gap + 1)
	}
	return p.OnPlace(d.Item, parent, before)
}

func (d *drag) land(positions map[Item]*spring) {
	for _, s := range d.slots {
		if s.item != d.Item && positions[s.item] == nil {
			from := springAt(mygo.Rect{X: s.box.X, Y: s.box.Y})
			positions[s.item] = &from
		}
	}
	delete(positions, d.Item)
	if d.over.id == "" {
		r := d.rect.rect()
		from := springAt(mygo.Rect{X: r.X, Y: r.Y})
		positions[d.Item] = &from
	}
}

func (v *deskView) key(ev mygo.KeyEvent, item Item, box mygo.Rect, title string) bool {
	p := v.activeProps()
	slots := v.layoutSlots
	d := v.held
	if ev.Key == mygo.KeyEscape && d != nil {
		if d.started {
			v.suppress = d.Item
		}
		v.cancel()
		v.keyboard = false
		v.syncAfterInput(true)
		return true
	}
	if !v.keyboard {
		if ev.Key == mygo.KeyEnter {
			v.suppress = Item{}
		}
		if ev.Key != mygo.KeySpace || ev.Mods != 0 {
			return false
		}
		if !ev.Repeat {
			v.player.takeControl()
			p = v.activeProps()
			v.keyboard = true
			v.arm(item, box, pointOn(box, .5, .5), slots, p)
			v.notice = locale.PickedUp() + title
			v.syncAfterInput(true)
		}
		return true
	}
	if d == nil || d.Item != item {
		return false
	}
	switch ev.Key {
	case mygo.KeyLeft, mygo.KeyRight, mygo.KeyUp, mygo.KeyDown:
		step := 1
		if ev.Key == mygo.KeyLeft || ev.Key == mygo.KeyUp {
			step = -1
		}
		if ev.Mods == mygo.Shift && d.source >= 0 {
			v.aim(d.shiftGap(step), target{})
			v.notice = locale.PositionUpdated()
			v.syncAfterInput(true)
			return true
		}
		if ev.Mods != 0 {
			return false
		}
		start := slices.IndexFunc(slots, func(s slot) bool { return s.item.IsFolder && s.item.ID == d.over.id })
		if start < 0 && step < 0 {
			start = 0
		}
		for n := 1; n <= len(slots); n++ {
			s := slots[(start+step*n+len(slots))%len(slots)]
			if s.item.IsFolder && p.takes(d.Item, s.item.ID) {
				if pos := v.positions[s.item]; pos != nil {
					s.box.X, s.box.Y = pos.p[0], pos.p[1]
				}
				v.aim(pointOn(s.box, .5, .5), target{id: s.item.ID, box: s.box})
				folder, _ := p.Library.LookupFolder(s.item.ID)
				v.notice = folder.Title
				v.syncAfterInput(true)
				break
			}
		}
		return true
	case mygo.KeySpace, mygo.KeyEnter:
		if !ev.Repeat {
			v.release(p)
			if v.held == nil {
				v.focus, v.notice = item, locale.OrderUpdated()
				if d.over.id != "" {
					v.focus, v.notice = Item{ID: d.over.id, IsFolder: true}, locale.MovedToFolder()
				}
			}
			v.keyboard = false
			v.syncAfterInput(true)
		}
		return true
	case mygo.KeyTab:
		v.cancel()
		v.keyboard = false
		v.syncAfterInput(true)
	}
	return false
}
