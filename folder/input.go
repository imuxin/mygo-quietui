package folder

import (
	"slices"

	mygo "github.com/egoist/mygo/ui"
)

func (v *deskView) bind(el mygo.Element, e entry, box mygo.Rect, slots []slot, p CollectionProps, player *Playback) {
	canDrag := p.OnPlace != nil || (!e.IsFolder && p.OnMove != nil && slices.ContainsFunc(slots, func(s slot) bool { return s.item.IsFolder }))
	if canDrag {
		el.KeyShortcuts(0, mygo.KeySpace)
		if !e.IsFolder {
			help := "回车打开。空格拿起，方向键选择文件夹，"
			if p.canReorder() {
				help += "Shift 加方向键调整顺序，"
			}
			el.Description(help + "回车放下，Esc 取消。")
		}
	}
	if e.IsFolder || canDrag {
		el.HandleInput(func(ev mygo.InputEvent) bool {
			if ev.Kind == mygo.InputKeyDown && canDrag {
				return v.key(ev, e, box, slots, p, player)
			}
			if ev.Button != 0 {
				return false
			}
			at := mygo.Point{X: box.X + ev.X, Y: box.Y + ev.Y}
			switch ev.Kind {
			case mygo.InputPointerDown:
				player.takeControl()
				v.keyboard, v.suppress = false, Item{}
				if e.IsFolder && !p.List {
					v.folder(e.ID).press()
				}
				if canDrag {
					v.arm(e.Item, box, at, slots, p)
				}
				return true
			case mygo.InputPointerMove, mygo.InputPointerUp:
				d := v.held
				if v.keyboard || d == nil || d.Item != e.Item || d.returning {
					return false
				}
				if ev.Canceled {
					v.cancel()
					return true
				}
				inside := v.clip.Contains(at.X, at.Y)
				var to target
				if inside {
					to = v.targetAt(at, slots, p)
				}
				v.aim(at, to)
				if ev.Kind == mygo.InputPointerUp {
					if d.started {
						v.suppress = e.Item
					}
					if inside {
						v.release(p)
					} else {
						v.cancel()
					}
				}
				return true
			}
			return false
		})
	}
	if el.Clicked() {
		if v.suppress == e.Item {
			v.suppress = Item{}
		} else {
			player.takeControl()
			p.open(e.Item)
		}
	}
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
		if s.item.IsFolder && s.box.Contains(at.X, at.Y) && p.takes(d.Item, s.item.ID) {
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

func (v *deskView) key(ev mygo.InputEvent, e entry, box mygo.Rect, slots []slot, p CollectionProps, player *Playback) bool {
	d := v.held
	if ev.Key == mygo.KeyEscape && d != nil {
		if d.started {
			v.suppress = d.Item
		}
		v.cancel()
		v.keyboard = false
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
			player.takeControl()
			v.keyboard = true
			v.arm(e.Item, box, pointOn(box, .5, .5), slots, p)
			v.notice = "已拿起" + e.title
		}
		return true
	}
	if d == nil || d.Item != e.Item {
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
			v.notice = "已调整位置"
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
				break
			}
		}
		return true
	case mygo.KeySpace, mygo.KeyEnter:
		if !ev.Repeat {
			v.release(p)
			if v.held == nil {
				v.focus, v.notice = e.Item, "已调整顺序"
				if d.over.id != "" {
					v.focus, v.notice = Item{ID: d.over.id, IsFolder: true}, "已移入文件夹"
				}
			}
			v.keyboard = false
		}
		return true
	case mygo.KeyTab:
		v.cancel()
		v.keyboard = false
	}
	return false
}
