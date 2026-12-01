package folder

import (
	"slices"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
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
}

// Collection draws the root shelf or the children of FolderID. Enter opens
// an item. Space picks it up. Arrows choose a folder, Shift+arrows choose a
// manual gap, Enter or Space commits, and Escape cancels.
func Collection(c *mygo.Context, p CollectionProps) mygo.Element {
	root := mygo.Box(c).WidthPercent(100).MinWidth(0).Shrink(0)
	if !root.Valid() || p.Library == nil {
		return root
	}
	v := mygo.Local(root, p.FolderID, func() deskView { return deskView{} })
	return v.show(c, root, p, nil)
}

func (v *deskView) show(c *mygo.Context, root mygo.Element, props CollectionProps, player *Playback) mygo.Element {
	t := theme.Current(c)
	b := root.Bounds()
	w := b.W
	if w <= 0 {
		w, _ = c.Size()
	}
	tree := props.Library.tree()
	level := tree[props.FolderID]
	grid := layoutIn(mygo.Rect{W: w}, slices.ContainsFunc(level, func(e entry) bool { return e.IsFolder }))
	if props.List {
		grid = layout{box: mygo.Rect{Y: 33, W: w}, w: w, h: 56, cols: 1, list: true}
	}
	if player != nil {
		player.prepare(c, grid)
		// Input can take control on this very frame. Its commits always belong
		// to the study's private library, including the first pickup after Seek.
		props.Library, props.OnMove, props.OnPlace = &player.library, player.library.Move, player.library.Place
		tree = props.Library.tree()
		level = tree[props.FolderID]
	}
	level = props.Order.level(level)
	if d := v.held; d != nil && (d.list != props.List || d.field != props.Order.Field || !slices.ContainsFunc(level, func(e entry) bool { return e.Item == d.Item })) {
		v.held, v.keyboard = nil, false
	}
	root.Height(grid.height(len(level))).Draw(func(p *mygo.Painter, r mygo.Rect) {
		if r.W > 0 && r.W != w {
			c.Invalidate()
		}
		clip := p.Visible()
		x, y := max(r.X, clip.X), max(r.Y, clip.Y)
		// The rest of the pane below the final row is also a valid last gap.
		v.clip = mygo.Rect{X: x - r.X, Y: y - r.Y, W: max(0, min(r.X+r.W, clip.X+clip.W)-x), H: max(0, clip.Y+clip.H-y)}
	})
	dt := v.clock.seconds(c.Now())
	layoutSlots := make([]slot, len(level))
	for i, e := range level {
		layoutSlots[i] = slot{item: e.Item, box: grid.slot(i)}
	}
	boxes, moving := v.advanceSlots(layoutSlots, dt)
	hover := ""
	root.Children(func() {
		if grid.list {
			mygo.Row(c.Key("columns")).Absolute().Left(0).Right(0).Top(0).Height(33).PaddingX(12).Gap(10).AlignItems(mygo.Center).Children(func() {
				ink := theme.Color(t.Colors.MutedForeground)
				mygo.Text(c, "标题").MinWidth(0).Grow(1).SingleLine().FontSize(13).TextColor(ink)
				listDates(c, w, "修改时间", "创建时间", "最近访问", ink)
				mygo.Box(c).Width(actionRoom(props.Actions)).Shrink(0)
			})
		}
		for i, e := range level {
			box := boxes[i]
			el := cardButton(c.Key(e.Item), e.title, box.W).Height(box.H).Absolute().Left(box.X).Top(box.Y)
			holding := v.held != nil && v.held.started
			over := v.held.trackFolder(e.Item, box)
			held := holding && v.held.Item == e.Item
			switch {
			case held:
				radius, top := float32(32), float32(0)
				if grid.list {
					radius = t.Geo.RowRadius
				} else if e.IsFolder {
					top = .06 * box.H
				}
				el.Children(func() {
					theme.Surface(mygo.Box(c).Absolute().Left(0).Right(0).Top(top).Bottom(0).IgnoreInput(true), theme.Color(t.Colors.Muted), radius)
				})
			case grid.list:
				listFace(c, el, e, props, holding, over, w, t)
			case e.IsFolder:
				fx := v.folder(e.ID)
				pages, count := tree.papers(e.ID, fx.front)
				folderFace(c, el, e, pages, count, fx, props.Actions, holding, materialOf(t))
				if hotCard(el) {
					hover = e.ID
				}
			default:
				documentFace(c, el, e, props.Actions, holding, t)
			}
			if v.focus == e.Item {
				el.Focus()
				v.focus = Item{}
			}
			v.bind(el, e, box, layoutSlots, props, player)
		}
	})
	if v.notice != "" {
		c.Announce(v.notice)
		v.notice = ""
	}
	if player == nil || player.live {
		if v.frame(dt, hover, grid.w, grid.h) || moving {
			c.AnimationFrame()
		}
	}
	if d := v.held; d != nil && d.started {
		if i := slices.IndexFunc(level, func(e entry) bool { return e.Item == d.Item }); i >= 0 {
			d.overlay(c, b, level[i])
		}
	}
	return root
}

func (d *drag) overlay(c *mygo.Context, origin mygo.Rect, e entry) {
	r, t := d.rect.rect(), theme.Current(c)
	mygo.Overlay(c, func() {
		ghost := mygo.Box(c).Absolute().Left(origin.X+r.X).Top(origin.Y+r.Y).Size(r.W, r.H).Radius(10).IgnoreInput(true).AccessHidden(true)
		theme.ApplyShadow(ghost, t.Shadows.Toast)
		m := materialOf(t)
		if d.chip() {
			ghost.Row().Clip().AlignItems(mygo.Center).PaddingX(10).Gap(10).Background(m.paper).Children(func() { rowName(c, e, m) })
		} else {
			ghost.Draw(func(p *mygo.Painter, r mygo.Rect) { drawPaper(p, sheetIn(r), d.ID, true, false, m) })
		}
	})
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
