package folder

import (
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// TrackPage binds the padded page inside its scroll area. Each pane starts at
// the top when shown or when a field or direction is chosen.
func (o *Order) TrackPage(page mygo.Element) {
	if o == nil || !page.Valid() {
		return
	}
	if o.scrollSig == nil {
		o.scrollSig = mygo.NewSignal(o.scrollRequest)
	}
	mygo.Watch(o.scrollSig.Get, func(int, int) {
		page.ScrollIntoView(mygo.ScrollIntoViewOptions{Align: s.Start})
	})
	mygo.OnCleanup(o.RefreshVisits)
}

// MenuItems builds Quiet's sort choices for a page's display menu.
func (o *Order) MenuItems() []ui.MenuItem {
	var rows []ui.MenuItem
	for _, option := range [...]struct {
		label string
		field SortField
	}{
		{locale.SortManual(), SortManual}, {locale.Title(), SortTitle}, {locale.DateCreated(), SortCreated}, {locale.SortModified(), SortModified},
		{locale.LastVisited(), SortVisited}, {locale.Kind(), SortType},
	} {
		rows = append(rows, ui.MenuItem{Label: option.label, Kind: ui.MenuRadio, Checked: option.field == o.Field,
			OnSelect: func() { o.SortBy(option.field) }})
	}
	manual := o.Field == SortManual
	if !manual {
		rows = append(rows, ui.MenuItem{Kind: ui.MenuSeparator},
			ui.MenuItem{Label: locale.AscendingOrder(), Kind: ui.MenuRadio, Checked: !o.Descending, OnSelect: func() { o.setDirection(false) }},
			ui.MenuItem{Label: locale.DescendingOrder(), Kind: ui.MenuRadio, Checked: o.Descending, OnSelect: func() { o.setDirection(true) }})
	}
	return append(rows, ui.MenuItem{Kind: ui.MenuSeparator}, ui.MenuItem{Label: locale.FoldersFirst(), Kind: ui.MenuCheck,
		Disabled: manual, Checked: !manual && o.FoldersFirst, OnSelect: func() { o.FoldersFirst = !o.FoldersFirst }})
}

// CardActions supplies the optional actions on cards and rows. NewDocument
// receives the destination folder. Menu supplies the actions available on
// each item. An empty result omits that item's More button.
type CardActions struct {
	NewDocument func(folderID string)
	Menu        func(Item) []MenuAction
}

type MenuAction struct {
	Label string
	Run   func()
}

// FolderProps describes a standalone glass folder. Documents supplies descendant
// preview candidates. Equal timestamps keep their supplied order. Width defaults
// to 200 DIPs.
type FolderProps struct {
	Folder    Folder
	Documents []Document
	// ItemCount is the number of direct documents and subfolders. Supply it
	// for nested folders or partial previews. A nil count treats Documents as
	// the complete contents of a flat folder.
	ItemCount *int
	Width     float32
	OnOpen    func(string)
	Actions   CardActions
}

type DocumentProps struct {
	Document Document
	Width    float32
	OnOpen   func(string)
	Actions  CardActions
}

func cardButton(title string, w float32) mygo.Element {
	if w <= 0 {
		w = 200
	}
	return mygo.ButtonBase().Style(s.Width(w), s.Height(w*6/5), s.MinWidth(0), s.Padding(0), s.NoShrink(true), s.Radius(18), s.Cursor(s.CursorPointer)).Label(title).FocusRing(true)
}

// FolderCard exposes the same live hover, press and front-page rendering as Collection.
func FolderCard(p FolderProps) mygo.Element {
	c := mygo.Current()
	th := theme.Bound()
	el := cardButton(p.Folder.Title, p.Width)
	if !el.Valid() {
		return el
	}
	f := newMotion()
	timer := clock{last: c.Now()}
	w := p.Width
	if w <= 0 {
		w = 200
	}
	hovered := mygo.NewSignal(false)
	el.OnHover(hovered.Set)
	lift := mygo.NewSignal[float32](0)
	reveal := mygo.NewSignal[float32](0)
	hotNow := false
	hot := func() bool {
		return hovered.Get() || el.FocusVisible() || (el.FocusWithin() && !el.Focused())
	}
	loop := mygo.OnFrame(func(fr mygo.Frame) bool {
		moving := f.step(timer.seconds(fr.Now), hotNow, false, w, w*1.2)
		lift.Set(f.lift())
		reveal.Set(unit(f.open.p - f.mouth.p))
		el.Repaint()
		return moving
	})
	loop.Stop()
	mygo.Watch(hot, func(v, prev bool) {
		hotNow = v
		if v != prev {
			loop.Start()
		}
	})
	el.OnPointer(func(e mygo.PointerEvent) {
		if e.Kind == mygo.PointerPress && e.Button == 0 {
			f.press()
			loop.Start()
		}
	})
	var pages []Document
	for _, doc := range p.Documents {
		pages = insertPaper(pages, doc, f.front)
	}
	itemCount := len(p.Documents)
	if p.ItemCount != nil {
		itemCount = max(0, *p.ItemCount)
	}
	caption := locale.ItemCount(itemCount)
	el.Description(locale.FolderItems(itemCount)).Draw(func(pr *mygo.Painter, r mygo.Rect) {
		f.draw(pr, r, pages, materialOf(mygo.Untrack(th)))
	})
	el.Children(func() {
		folderFaceControls(
			Item{ID: p.Folder.ID, IsFolder: true},
			func() string { return p.Folder.Title },
			func() string { return caption },
			lift.Get,
			reveal.Get,
			p.Actions,
			func() bool { return false },
			th,
			nil,
		)
	})
	if p.OnOpen != nil {
		el.OnClick(func() { p.OnOpen(p.Folder.ID) })
	}
	return el
}

func (cs *cardState) renderFolderFace(actions CardActions, dragging func() bool, th func() *token.Theme, onMutate func()) {
	folderFaceControls(
		cs.item,
		cs.title.Get,
		func() string { return locale.ItemCount(cs.itemCount.Get()) },
		cs.lift.Get,
		cs.reveal.Get,
		actions,
		dragging,
		th,
		onMutate,
	)
}

func folderFaceControls(item Item, title, caption func() string, lift, reveal func() float32, actions CardActions, dragging func() bool, th func() *token.Theme, onMutate func()) {
	liftPose := func() s.Transform { return s.Transform{Y: lift()} }
	tools := mygo.Row().Style(
		s.Position(s.Absolute), s.Right(14), s.Bottom(14),
		s.Gap(8), s.Align(s.Center),
		mygo.LivePose(liftPose),
	)
	widthFn := actionButtons(tools, item, title, actions, reveal, dragging, onMutate)
	mygo.Column().Style(
		s.Position(s.Absolute),
		s.Left(16),
		s.Right(func() float32 { return 14 + widthFn() }),
		s.Bottom(14),
		s.MinWidth(0),
		mygo.LivePose(liftPose),
	).IgnoreInput(true).Children(func() {
		mygo.Text(title).Style(s.SingleLine(true), s.FontSize(15), s.FixedLineHeight(22), s.FontWeight(600), s.TextColor(func() s.Color { return materialOf(th()).ink }))
		mygo.Text(caption).Style(s.SingleLine(true), s.FontSize(12), s.FixedLineHeight(18), s.TextColor(func() s.Color { return materialOf(th()).caption }))
	})
}

// DocumentCard opens with a pointer, keyboard or assistive technology.
func DocumentCard(p DocumentProps) mygo.Element {
	th := theme.Bound()
	el := cardButton(p.Document.Title, p.Width)
	if !el.Valid() {
		return el
	}
	hovered := mygo.NewSignal(false)
	el.OnHover(hovered.Set)
	hot := func() bool {
		return hovered.Get() || el.FocusVisible() || (el.FocusWithin() && !el.Focused())
	}
	doc := p.Document
	el.Children(func() {
		documentFaceControls(
			Item{ID: doc.ID},
			func() string { return doc.Title },
			func() *Document { return &doc },
			nil,
			hot,
			p.Actions,
			func() bool { return false },
			th,
			nil,
		)
	})
	if p.OnOpen != nil {
		el.OnClick(func() { p.OnOpen(p.Document.ID) })
	}
	return el
}

func (cs *cardState) renderDocumentFace(actions CardActions, dragging func() bool, th func() *token.Theme, onMutate func()) {
	documentFaceControls(
		cs.item,
		cs.title.Get,
		func() *Document { return cs.doc },
		&cs.faceEl,
		cs.isHot,
		actions,
		dragging,
		th,
		onMutate,
	)
}

func documentFaceControls(item Item, title func() string, docFn func() *Document, faceRef *mygo.Element, hot func() bool, actions CardActions, dragging func() bool, th func() *token.Theme, onMutate func()) {
	mygo.Box().Style(
		s.Position(s.Absolute), s.Left(6), s.Right(6), s.Top(10), s.Bottom(0), s.Radius(19.2),
		s.Dynamic(func() s.Attr { return theme.ShadowAttr(th().Shadows.Sheet) }),
	).IgnoreInput(true)
	face := mygo.Box().Style(
		s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0),
		s.BorderWidth(.5), s.BorderColor(func() s.Color { return materialOf(th()).tint.Alpha(.14) }),
	).IgnoreInput(true)
	theme.SurfaceFunc(face, func() s.Color { return materialOf(th()).base }, func() float32 { return 32 })
	face.Draw(func(p *mygo.Painter, r mygo.Rect) {
		if doc := docFn(); doc != nil {
			drawPreview(p, r, *doc, 18, 32, materialOf(mygo.Untrack(th)))
		}
	})
	if faceRef != nil {
		*faceRef = face
	}
	tools := mygo.Row().Style(s.Position(s.Absolute), s.Top(8), s.Right(8))
	widthFn := actionButtons(tools, item, title, actions, func() float32 { return visible(hot()) }, dragging, onMutate)
	mygo.Show(func() bool { return widthFn() > 0 || hot() }, func() {
		mygo.Box().Style(
			s.Position(s.Absolute), s.Left(-3), s.Right(-3), s.Top(-3), s.Bottom(-3), s.Radius(35),
			s.BorderWidth(3), s.BorderColor(func() s.Color { return materialOf(th()).tint.Alpha(.07) }),
		).IgnoreInput(true)
	})
}

func visible(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// The menu owns its open flag. Its trigger and the neighbouring plus stay
// visible while the pointer is in the popup. At rest a press passes through.
func actionButtons(row mygo.Element, item Item, title func() string, actions CardActions, reveal func() float32, dragging func() bool, onMutate func()) func() float32 {
	c := mygo.Current()
	th := theme.Bound()
	newDoc := item.IsFolder && actions.NewDocument != nil
	var commands []MenuAction
	if actions.Menu != nil {
		commands = actions.Menu(item)
	}
	if !newDoc && len(commands) == 0 {
		return func() float32 { return 0 }
	}
	open := mygo.NewSignal(false)
	effReveal := func() float32 {
		if open.Get() {
			return 1
		}
		return reveal()
	}
	count := 0
	button := func(el mygo.Element, glyph icon.Name, label func() string) {
		count++
		el.Label(label).Tooltip(label).FocusRing(true).IgnoreInput(func() bool {
			return dragging() || effReveal() <= 0
		}).Style(
			s.Width(26), s.Height(26), s.Padding(0), s.Align(s.Center), s.Justify(s.Center), s.Radius(13),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				t := th()
				bg := theme.Color(t.Colors.Background)
				muted := theme.Color(t.Colors.Muted)
				if glyph == "ellipsis" && open.Get() {
					bg = muted
				}
				return s.Of(
					s.BorderColor(theme.Color(t.Colors.Border)),
					s.Background(bg),
					s.Hover(s.Background(muted)),
					s.TextColor(theme.Color(t.Colors.MutedForeground)),
				)
			}),
			s.Cursor(s.CursorPointer),
			mygo.LiveOpacity(effReveal),
		)
		el.Children(func() {
			icon.Glyph(glyph, 16, s.Color{}).Style(
				mygo.LivePose(func() s.Transform {
					return s.Transform{Scale: .7 + .3*effReveal()}
				}),
			).IgnoreInput(true)
		})
	}
	winSize := c.Size()
	row.Children(func() {
		if newDoc {
			b := mygo.ButtonBase().Key("new")
			button(b, "plus", func() string { return locale.NewInFolder(title()) })
			b.OnClick(func() {
				actions.NewDocument(item.ID)
				if onMutate != nil {
					onMutate()
				}
			})
		}
		if len(commands) == 0 {
			return
		}
		menu := mygo.MenuBase(open)
		menu.Trigger.Key("more")
		button(menu.Trigger, "ellipsis", func() string { return locale.MoreFolderActions(title()) })
		menu.Popup(func(panel mygo.Element) {
			panel.Style(
				s.Direction(s.Vertical),
				s.Width(func() float32 { return min(184, max(1, winSize.Get().Width-16)) }),
				s.Dynamic(func() s.Attr {
					t := th()
					return s.Of(
						s.Padding(t.Geo.ResolvedMenu().Padding),
						theme.ShadowAttr(t.Shadows.Popover),
					)
				}),
			)
			theme.SurfaceFunc(
				panel,
				func() s.Color { return theme.Color(th().Colors.Popover) },
				func() float32 { return th().Geo.ResolvedMenu().Radius },
			)
			cmds := commands
			if actions.Menu != nil {
				cmds = actions.Menu(item)
			}
			for _, action := range cmds {
				b := menu.Item().Label(action.Label).Disabled(action.Run == nil).Style(
					s.Align(s.Center),
					s.Dynamic(func() s.Attr {
						t := th()
						mg := t.Geo.ResolvedMenu()
						return s.Of(
							s.Height(mg.RowHeight),
							s.PaddingX(mg.PaddingX),
							s.Radius(mg.RowRadius),
							s.Focused(s.Background(theme.Color(t.Colors.Accent))),
						)
					}),
				)
				b.Children(func() {
					mygo.Text(action.Label).Style(
						s.SingleLine(true),
						s.Dynamic(func() s.Attr {
							t := th()
							mg := t.Geo.ResolvedMenu()
							return s.Of(
								s.FontSize(mg.FontSize),
								s.FixedLineHeight(mg.LineHeight),
								s.TextColor(theme.Color(t.Colors.Foreground)),
							)
						}),
					)
				})
				if action.Run != nil {
					run := action.Run
					b.OnClick(func() {
						run()
						if onMutate != nil {
							onMutate()
						}
					})
				}
			}
		}, mygo.Placement{Side: mygo.SideBottom, Align: s.End, Offset: 4, EdgeMargin: 8})
	})
	return func() float32 { return float32(count) * 34 * effReveal() }
}

func (e entry) glyph() icon.Name {
	return glyphFor(e.Item, e.doc)
}

func glyphFor(item Item, doc *Document) icon.Name {
	switch {
	case item.IsFolder:
		return "folder"
	case doc != nil && doc.Kind == Database:
		return "doc-table"
	case doc != nil && doc.Kind == Board:
		return "board"
	default:
		return "doc"
	}
}

func rowName(glyph icon.Name, title func() string, th func() *token.Theme) {
	icon.Glyph(glyph, 20, s.Color{}).Style(
		s.TextColor(func() s.Color { return materialOf(th()).caption }),
		s.NoShrink(true),
	).IgnoreInput(true)
	mygo.Text(title).Style(s.MinWidth(0), s.Grow(1), s.SingleLine(true), s.FontSize(15), s.TextColor(func() s.Color { return materialOf(th()).ink })).IgnoreInput(true)
}

func formatDate(at time.Time) string {
	if at.IsZero() {
		return "—"
	}
	return at.Format("2006-01-02")
}

func (cs *cardState) renderListFace(props CollectionProps, dragging func() bool, width mygo.Reader[float32], th func() *token.Theme, onMutate func()) {
	rowName(glyphFor(cs.item, cs.doc), cs.title.Get, th)
	listDates(
		width,
		func() string { return formatDate(cs.dates.Get().modified) },
		func() string { return formatDate(cs.dates.Get().created) },
		func() string { return formatDate(cs.dates.Get().visited) },
		func() s.Color { return materialOf(th()).caption },
	)
	tools := mygo.Row().Style(s.Width(actionRoom(props.Actions)), s.Justify(s.End), s.Gap(8), s.NoShrink(true))
	actionButtons(tools, cs.item, cs.title.Get, props.Actions, func() float32 { return visible(cs.isHot()) }, dragging, onMutate)
}

func actionRoom(actions CardActions) float32 {
	var room float32
	if actions.Menu != nil {
		room += 26
	}
	if actions.NewDocument != nil {
		room += 34
	}
	return room
}

func listDates(width mygo.Reader[float32], modified, created, visited func() string, color func() s.Color) {
	for _, column := range [...]struct {
		text     func() string
		minWidth float32
	}{{modified, 440}, {created, 760}, {visited, 600}} {
		col := column
		mygo.Show(func() bool { return width.Get() >= col.minWidth }, func() {
			mygo.Text(col.text).Style(s.Width(100), s.NoShrink(true), s.SingleLine(true), s.FontSize(13), s.TextColor(color)).IgnoreInput(true)
		})
	}
}
