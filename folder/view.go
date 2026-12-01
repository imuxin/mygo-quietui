package folder

import (
	"fmt"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui"
)

// TrackPage binds the padded page inside its scroll area. Each pane starts at
// the top when shown or when a field or direction is chosen.
func (o *Order) TrackPage(page mygo.Element) {
	if !page.Valid() {
		return
	}
	seen := mygo.Local(page, "folder sort scroll", func() int { return -1 })
	if *seen != o.scrollRequest {
		page.ScrollIntoView(mygo.ScrollIntoViewOptions{Block: mygo.ScrollStart})
		*seen = o.scrollRequest
	}
	page.OnUnmount(o.RefreshVisits)
}

// MenuItems builds Quiet's sort choices for a page's display menu.
func (o *Order) MenuItems() []ui.MenuItem {
	var rows []ui.MenuItem
	for _, option := range [...]struct {
		label string
		field SortField
	}{
		{"手动排序", SortManual}, {"最近访问时间", SortVisited}, {"最近修改时间", SortModified},
		{"创建时间", SortCreated}, {"标题", SortTitle},
	} {
		rows = append(rows, ui.MenuItem{Label: option.label, Kind: ui.MenuRadio, Checked: option.field == o.Field,
			OnSelect: func() { o.SortBy(option.field) }})
	}
	manual := o.Field == SortManual
	if !manual {
		rows = append(rows, ui.MenuItem{Kind: ui.MenuSeparator},
			ui.MenuItem{Label: "升序", Kind: ui.MenuRadio, Checked: !o.Descending, OnSelect: func() { o.setDirection(false) }},
			ui.MenuItem{Label: "降序", Kind: ui.MenuRadio, Checked: o.Descending, OnSelect: func() { o.setDirection(true) }})
	}
	return append(rows, ui.MenuItem{Kind: ui.MenuSeparator}, ui.MenuItem{Label: "文件夹优先", Kind: ui.MenuCheck,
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

func cardButton(c *mygo.Context, title string, w float32) mygo.Element {
	if w <= 0 {
		w = 200
	}
	return mygo.ButtonBase(c).Size(w, w*(6.0/5)).MinWidth(0).Padding(0).Shrink(0).Radius(18).Label(title).Cursor(mygo.CursorPointer).FocusRing(true)
}

func hotCard(el mygo.Element) bool {
	return el.Hovered() || el.FocusVisible() || (el.FocusWithin() && !el.Focused())
}

// FolderCard exposes the same live hover, press and front-page rendering as Collection.
func FolderCard(c *mygo.Context, p FolderProps) mygo.Element {
	el := cardButton(c, p.Folder.Title, p.Width)
	if !el.Valid() {
		return el
	}
	f := mygo.Local(el, "folder motion", newMotion)
	timer := mygo.Local(el, "clock", func() clock { return clock{} })
	w := p.Width
	if w <= 0 {
		w = 200
	}
	if f.step(timer.seconds(c.Now()), hotCard(el), false, w, w*1.2) {
		c.AnimationFrame()
	}
	el.HandleInput(func(e mygo.InputEvent) bool {
		if e.Kind == mygo.InputPointerDown && e.Button == 0 {
			f.press()
			return true
		}
		return false
	})
	e := entry{Item: Item{ID: p.Folder.ID, IsFolder: true}, title: p.Folder.Title}
	var pages []Document
	for _, doc := range p.Documents {
		pages = insertPaper(pages, doc, f.front)
	}
	itemCount := len(p.Documents)
	if p.ItemCount != nil {
		itemCount = max(0, *p.ItemCount)
	}
	folderFace(c, el, e, pages, itemCount, f, p.Actions, false, materialOf(theme.Current(c)))
	if el.Clicked() && p.OnOpen != nil {
		p.OnOpen(p.Folder.ID)
	}
	return el
}

func folderFace(c *mygo.Context, el mygo.Element, e entry, pages []Document, itemCount int, f *folderMotion, actions CardActions, dragging bool, m material) {
	caption := fmt.Sprintf("%d 项", itemCount)
	el.Description("文件夹，" + caption).Draw(func(p *mygo.Painter, r mygo.Rect) { drawFolder(p, r, f, pages, m) })
	el.Children(func() {
		bottom := 14 - f.lift()
		tools := mygo.Row(c).Absolute().Right(14).Bottom(bottom).Gap(8).AlignItems(mygo.Center)
		width := actionButtons(c, tools, e, actions, unit(f.open.p-f.mouth.p), dragging)
		mygo.Column(c).Absolute().Left(16).Right(14 + width).Bottom(bottom).MinWidth(0).IgnoreInput(true).Children(func() {
			mygo.Text(c, e.title).SingleLine().FontSize(15).FixedLineHeight(22).FontWeight(600).TextColor(m.ink)
			mygo.Text(c, caption).SingleLine().FontSize(12).FixedLineHeight(18).TextColor(m.caption)
		})
	})
}

// DocumentCard opens with a pointer, keyboard or assistive technology.
func DocumentCard(c *mygo.Context, p DocumentProps) mygo.Element {
	el := cardButton(c, p.Document.Title, p.Width)
	if !el.Valid() {
		return el
	}
	e := entry{Item: Item{ID: p.Document.ID}, title: p.Document.Title, doc: &p.Document}
	documentFace(c, el, e, p.Actions, false, theme.Current(c))
	if el.Clicked() && p.OnOpen != nil {
		p.OnOpen(p.Document.ID)
	}
	return el
}

func documentFace(c *mygo.Context, el mygo.Element, e entry, actions CardActions, dragging bool, t *token.Theme) {
	m := materialOf(t)
	hot := hotCard(el)
	el.Children(func() {
		shadow := mygo.Box(c).Absolute().Left(6).Right(6).Top(10).Bottom(0).Radius(19.2).IgnoreInput(true)
		theme.ApplyShadow(shadow, t.Shadows.Sheet)
		face := mygo.Box(c).Absolute().Left(0).Right(0).Top(0).Bottom(0).IgnoreInput(true)
		theme.Surface(face, m.base, 32).Border(.5, m.tint.Alpha(.14)).Draw(func(p *mygo.Painter, r mygo.Rect) { drawPreview(p, r, *e.doc, 18, 32, m) })
		tools := mygo.Row(c).Absolute().Top(8).Right(8)
		if actionButtons(c, tools, e, actions, visible(hot), dragging) > 0 || hot {
			mygo.Box(c).Absolute().Left(-3).Right(-3).Top(-3).Bottom(-3).Radius(35).Border(3, m.tint.Alpha(.07)).IgnoreInput(true)
		}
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
func actionButtons(c *mygo.Context, row mygo.Element, e entry, actions CardActions, reveal float32, dragging bool) float32 {
	newDoc := e.IsFolder && actions.NewDocument != nil
	var commands []MenuAction
	if actions.Menu != nil {
		commands = actions.Menu(e.Item)
	}
	if !newDoc && len(commands) == 0 {
		return 0
	}
	open := mygo.Local(row, "more", func() bool { return false })
	if *open {
		reveal = 1
	}
	t := theme.Current(c)
	var width float32
	button := func(el mygo.Element, glyph icon.Name, label string) {
		el.Label(label).Tooltip(label).Size(26, 26).Padding(0).AlignItems(mygo.Center).Justify(mygo.Center).Radius(13).
			Border(1, theme.Color(t.Colors.Border)).Background(theme.Color(t.Colors.Background)).FocusRing(true).
			Cursor(mygo.CursorPointer).IgnoreInput(dragging || reveal <= 0).Opacity(reveal)
		if el.Hovered() || *open && glyph == "ellipsis" {
			el.Background(theme.Color(t.Colors.Muted))
		}
		// The inner control receives its press ahead of the draggable card.
		el.HandleInput(func(mygo.InputEvent) bool { return false })
		el.Children(func() {
			icon.Glyph(c, glyph, 16*(.7+.3*reveal), theme.Color(t.Colors.MutedForeground)).IgnoreInput(true)
		})
		width += 34 * reveal
	}
	row.Children(func() {
		if newDoc {
			b := mygo.ButtonBase(c.Key("new"))
			button(b, "plus", "在“"+e.title+"”中新建文档")
			if b.Clicked() {
				actions.NewDocument(e.ID)
			}
		}
		if len(commands) == 0 {
			return
		}
		menu := mygo.MenuBase(c.Key("more"), open)
		button(menu.Trigger, "ellipsis", "“"+e.title+"”的更多操作")
		menu.Popup(func(panel mygo.Element) {
			w, _ := c.Size()
			panel.Column().Width(min(184, max(1, w-16))).Padding(4).Margin(4, 0, 0, 0).AttachEdgeMargin(8).
				AttachTo(menu.Trigger, mygo.AnchorBottomEnd, mygo.AnchorTopEnd)
			theme.Surface(panel, theme.Color(t.Colors.Popover), t.Geo.ControlRadius)
			theme.ApplyShadow(panel, t.Shadows.Popover)
			for _, action := range commands {
				b := menu.Item().Label(action.Label).Disabled(action.Run == nil).Height(t.Geo.MenuRow).PaddingX(8).AlignItems(mygo.Center)
				if b.Highlighted() {
					theme.Surface(b, theme.Color(t.Colors.Accent), t.Geo.RowRadius)
				}
				b.Children(func() {
					mygo.Text(c, action.Label).SingleLine().FontSize(t.Geo.Body).TextColor(theme.Color(t.Colors.Foreground))
				})
				if b.Clicked() && action.Run != nil {
					action.Run()
				}
			}
		})
	})
	return width
}

func (e entry) glyph() icon.Name {
	switch {
	case e.IsFolder:
		return "folder"
	case e.doc.Kind == Database:
		return "doc-table"
	case e.doc.Kind == Board:
		return "board"
	default:
		return "doc"
	}
}

func rowName(c *mygo.Context, e entry, m material) {
	icon.Glyph(c, e.glyph(), 20, m.caption).Shrink(0).IgnoreInput(true)
	mygo.Text(c, e.title).MinWidth(0).Grow(1).SingleLine().FontSize(15).TextColor(m.ink).IgnoreInput(true)
}

func listFace(c *mygo.Context, el mygo.Element, e entry, props CollectionProps, dragging, over bool, width float32, t *token.Theme) {
	m := materialOf(t)
	hot := hotCard(el)
	el.Row().AlignItems(mygo.Center).Gap(10).PaddingX(12).Radius(t.Geo.RowRadius)
	if over {
		el.Background(theme.Color(t.Colors.Accent))
	} else if hot {
		el.Background(m.muted)
	} else {
		el.Draw(func(p *mygo.Painter, r mygo.Rect) {
			p.Line(r.X, r.Y+r.H-.5, r.X+r.W, r.Y+r.H-.5, .5, m.tint.Alpha(.12))
		})
	}
	el.Children(func() {
		rowName(c, e, m)
		date := func(at time.Time) string {
			if at.IsZero() {
				return "—"
			}
			return at.Format("2006-01-02")
		}
		listDates(c, width, date(e.dates.modified), date(e.dates.created), date(props.Order.visited(e)), m.caption)
		tools := mygo.Row(c).Width(actionRoom(props.Actions)).Justify(mygo.End).Gap(8).Shrink(0)
		actionButtons(c, tools, e, props.Actions, visible(hot), dragging)
	})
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

func listDates(c *mygo.Context, width float32, modified, created, visited string, color mygo.Color) {
	for _, column := range [...]struct {
		text     string
		minWidth float32
	}{{modified, 440}, {created, 760}, {visited, 600}} {
		if width >= column.minWidth {
			mygo.Text(c, column.text).Width(100).Shrink(0).SingleLine().FontSize(13).TextColor(color).IgnoreInput(true)
		}
	}
}
