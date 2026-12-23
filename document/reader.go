package document

import (
	"cmp"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// OutlineSide places the catalogue in the page margin. Narrow panes use a floating list.
type OutlineSide uint8

const (
	OutlineRight OutlineSide = iota
	OutlineLeft
	OutlineOff
)

// ReaderOptions overrides Quiet's Feishu page metrics in points. A negative gap
// means no paragraph gap. Scroll may be retained by the host across mounts.
type ReaderOptions struct {
	// Fullscreen confines picture previews to their host pane.
	Fullscreen *ui.FullscreenHost
	// Virtualize keeps a bounded number of native rows for growing documents.
	// Readers with 512 or more top-level blocks enable it automatically.
	Virtualize                            bool
	HideProperties                        bool
	Typography                            Typography
	Font                                  string
	Outline                               OutlineSide
	StartCollapsed, HideTitle, SmallTitle bool
	MaxWidth, FontSize, LineHeight, Gap   float32
	Scroll                                *mygo.ScrollState
	OnLink                                func(string)
	OnPin                                 func(bool)
}

// Entry references the actual heading, so repeated titles retain distinct targets.
type Entry struct {
	Title, Anchor string
	Level         int
	Block         *Block
}

func (p *Page) Headings() []Entry {
	if p == nil {
		return nil
	}
	var entries []Entry
	used := map[string]bool{}
	next := map[string]int{}
	var walk func(Blocks)
	walk = func(bs Blocks) {
		for _, b := range bs {
			if b == nil {
				continue
			}
			if h, ok := blockHeading(b.Content); ok {
				title := strings.TrimSpace(b.Text.String())
				base := strings.Map(func(r rune) rune {
					if unicode.IsSpace(r) {
						return '-'
					}
					if unicode.IsLetter(r) || unicode.IsNumber(r) || r == '-' || r == '_' {
						return unicode.ToLower(r)
					}
					return -1
				}, title)
				anchor := base
				for used[anchor] {
					next[base]++
					anchor = base + "-" + strconv.Itoa(next[base])
				}
				used[anchor] = true
				entries = append(entries, Entry{title, anchor, min(9, max(1, h.Level)), b})
			}
			switch b.Content.(type) {
			case Callout, *Callout:
			default:
				walk(b.Children)
			}
		}
	}
	walk(p.Blocks)
	return entries
}

// OutlineSource connects a host editor to Quiet's native catalogue.
// Entry.Block identifies the heading across edits. A nil Jump target
// represents the document title. Row may return an unmounted element.
type OutlineSource struct {
	ReadOnly ui.ReadOnly
	Title    func() string
	Entries  func() []Entry
	Row      func(Entry) mygo.Element
	Jump     func(*Block)
	Move     func(from, to Entry, place SectionPlace)
}

// WithOutline uses the same responsive margins, pin control, floating panel
// and heading tracking as Page.Reader, with a host-supplied editing surface.
func WithOutline(o ReaderOptions, source OutlineSource, body func()) mygo.Element {
	if source.Entries == nil || body == nil {
		return mygo.Element{}
	}
	if o.MaxWidth <= 0 {
		o.MaxWidth = 820
	}
	if o.Scroll == nil {
		o.Scroll = mygo.NewScrollState()
	}
	c := &catalogue{ReaderOptions: o, source: source, pinned: mygo.NewSignal(!o.StartCollapsed), floating: mygo.NewSignal(false)}
	c.entries = mygo.NewMemoFunc(source.Entries, slices.Equal[[]Entry])
	return c.frame(newRenderer(), body)
}

type catalogue struct {
	source    OutlineSource
	viewport  *mygo.ListElement[*Block, *Block]
	positions func() map[*Block]int
	header    func()
	narrow    func() bool
	ReaderOptions
	page             *Page
	entries          *mygo.Memo[[]Entry]
	rows             map[*Block]mygo.Element
	root             mygo.Element
	pinned, floating *mygo.Signal[bool]
}

func (p *Page) Reader(options ...ReaderOptions) mygo.Element {
	if p == nil || mygo.Current() == nil {
		return mygo.Element{}
	}
	var o ReaderOptions
	if len(options) > 0 {
		o = options[0]
	}
	o.Virtualize = o.Virtualize || len(p.Blocks) >= 512
	if o.Scroll == nil {
		o.Scroll = mygo.NewScrollState()
	}
	if o.Typography.body == 0 {
		o.Typography = FeishuTypography()
	}
	o.FontSize = cmp.Or(o.FontSize, o.Typography.body)
	o.LineHeight = cmp.Or(o.LineHeight, o.FontSize*o.Typography.line/o.Typography.body)
	o.Gap = max(0, cmp.Or(o.Gap, o.Typography.gap))
	o.MaxWidth = cmp.Or(o.MaxWidth, o.Typography.width)
	r := newRenderer()
	r.page = p
	r.treeRev = p.revision()
	cat := &catalogue{ReaderOptions: o, page: p, rows: map[*Block]mygo.Element{}, pinned: mygo.NewSignal(!o.StartCollapsed), floating: mygo.NewSignal(false)}
	cat.entries = mygo.NewMemoFunc(func() []Entry { r.treeRev.Get(); return p.outline() }, slices.Equal[[]Entry])
	r.reader = cat
	return cat.frame(r, func() {
		cat.header = func() {
			if p.Cover != nil {
				p.Cover.drawImage(true, nil)
			}
			if !o.HideTitle && (len(p.Title) > 0 || p.Icon != "") {
				mygo.Row().Style(s.Width(s.Fill), s.MarginBottom(20), s.Gap(10)).Children(func() {
					if p.Icon != "" {
						mygo.Text(p.Icon).Style(s.FontSize(32))
					}
					title := o.Typography.title
					if o.SmallTitle {
						title.size, title.height = 24, 34
					}
					r.rich(p.Title, textStyle{size: title.size, height: title.height, weight: title.weight}).Role(mygo.RoleHeading).Label(p.Title.String()).Level(1).Style(s.MinWidth(0))
				})
			}
			r.details()

		}
		if o.Virtualize {
			r.blocks(&p.Blocks).Role(mygo.RoleArticle).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.Height(s.Fill))
		} else {
			ui.ScrollArea(o.Scroll, func() {
				cat.column(func() {
					mygo.Column().Style(s.Width(s.Fill), s.Padding(48, 0, 120)).Children(func() {
						cat.header()
						r.blocks(&p.Blocks)
					})
				})
			}, ui.ScrollAreaProps{AriaLabel: locale.CurrentPage()}).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(s.Fill))
		}
	})
}

func (cat *catalogue) frame(r renderer, body func()) mygo.Element {
	o := cat.ReaderOptions
	root := mygo.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Align(s.Stretch), s.Overflow(s.Clip), s.Background(func() s.Color { return theme.Color(r.theme().Colors.Background) }))
	if o.Font != "" {
		root.Style(s.Font(o.Font))
	}
	cat.root = root
	size := root.Size()
	width := mygo.NewMemo(func() float32 {
		if o.Outline == OutlineOff || len(cat.entries.Get()) == 0 {
			return 0
		}
		var w float32
		for _, e := range cat.entries.Get() {
			x := float32(52+14*(e.Level-1)) + mygo.ShapeText(e.Title, s.Of(s.FontSize(13), s.FontWeight(600)), 0).Width
			w = max(w, x)
		}
		return min(236.5, max(88, float32(math.Ceil(float64(w/20)))*20))
	})
	fits := func() bool { return size.Get().Width >= width.Get()+132+min(520, o.MaxWidth) }
	docked := func() bool { return fits() && cat.pinned.Get() }
	root.Children(func() {
		renderSide := func() {
			mygo.Show(func() bool { return width.Get() > 0 && docked() }, func() { theme.WithScope(r.getTheme, func() { cat.panel(false, width.Get) }) })
		}
		if o.Outline == OutlineLeft {
			renderSide()
		}
		cat.narrow = func() bool { return size.Get().Width < 652 }
		mygo.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MinHeight(0), s.Height(s.Fill)).Children(body)
		if o.Outline == OutlineRight {
			renderSide()
		}
		mygo.Show(func() bool { return width.Get() > 0 && !docked() }, func() {
			theme.WithScope(r.getTheme, func() {
				place := s.Left(8)
				if o.Outline == OutlineRight {
					place = s.Right(12)
				}
				mygo.Box().Style(s.Position(s.Absolute), place, s.Top(65), s.ZIndex(2)).Children(func() {
					trigger := ui.IconButton("catalogue-list", locale.ShowTableOfContents()).Style(s.Width(32), s.Height(24), s.Cursor(s.CursorPointer))
					trigger.OnClick(func() {
						if fits() {
							cat.pin(true)
						} else {
							cat.floating.Set(true)
						}
					})
					ui.Tooltip(trigger, locale.ShowTableOfContents())
				})
				mygo.Show(func() bool { return cat.floating.Get() || o.OnPin != nil && cat.pinned.Get() && !fits() }, func() {
					mygo.Shortcut(0, mygo.KeyEscape, cat.closeFloating)
					theme.WithScope(r.getTheme, func() {
						mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Right(0), s.ZIndex(3)).OnClick(cat.closeFloating)
						cat.panel(true, width.Get).Style(s.Position(s.Absolute), place, s.Top(54), s.MaxHeight(s.Percent(80)), s.ZIndex(4), s.Radius(12), s.Dynamic(func() s.Attr {
							return s.Of(s.Background(theme.Color(r.theme().Colors.Popover)), theme.ShadowAttr(r.theme().Shadows.Popover))
						}), mygo.Animate(&mygo.Transition{Animation: mygo.Snappy, Opacity: true}), s.Enter(s.Opacity(0)))
					})
				})
			})
		})
	})
	return root
}

func (c *catalogue) jump(target *Block) {
	c.floating.Set(false)
	if c.source.Jump != nil {
		c.source.Jump(target)
		return
	}
	if target == nil {
		c.Scroll.ScrollTo(0, 0, mygo.Snappy)
		return
	}
	if !c.rows[target].Valid() {
		// Reveal a heading hidden by a folded ancestor before asking for its bounds.
		var ancestors []Entry
		for _, entry := range c.entries.Peek() {
			for len(ancestors) > 0 {
				if ancestors[len(ancestors)-1].Level < entry.Level {
					break
				}
				ancestors = ancestors[:len(ancestors)-1]
			}
			if entry.Block == target {
				break
			}
			ancestors = append(ancestors, entry)
		}
		for _, a := range ancestors {
			b := a.Block
			if b.Folded {
				b.Folded = false
				b.bump()
			}
		}
		mygo.Flush()
	}
	if c.viewport != nil {
		if index, ok := c.positions()[target]; ok {
			c.viewport.ScrollTo(index, s.Start)
		}
		return
	}
	if row := c.rows[target]; row.Valid() {
		row.ScrollIntoView(mygo.ScrollIntoViewOptions{NearestContainer: true, Align: s.Start, Animation: &mygo.Snappy})
	}
}
func (c *catalogue) follow(href string) bool {
	if strings.HasPrefix(href, "#") {
		id, _ := url.PathUnescape(href[1:])
		for _, e := range c.entries.Peek() {
			if e.Anchor == id || e.Title == id {
				c.jump(e.Block)
				return true
			}
		}
	}
	if c.OnLink != nil {
		c.OnLink(href)
		return true
	}
	return false
}

func (c *catalogue) panel(floating bool, width func() float32) mygo.Element {
	cur := theme.Bound()
	top := float32(54)
	if floating {
		top = 4
	}
	el := mygo.Column().Role(mygo.RoleGroup).Label(locale.Outline()).Style(s.Width(func() s.Length { return s.Px(width()) }), s.NoShrink(true), s.Padding(top, 4, 12, 8), s.MinHeight(0))
	folded := mygo.NewSet[*Block]()
	active := mygo.NewMemo(func() *Block {
		y := c.Scroll.Y()
		end := c.Scroll.MaxY()
		var current *Block
		if c.viewport != nil {
			first, _ := c.viewport.Visible()
			for _, e := range c.entries.Get() {
				i, ok := c.positions()[e.Block]
				if !ok {
					continue
				}
				if i >= first {
					row := c.rows[e.Block]
					if !row.Valid() || row.Bounds().Y > c.root.Bounds().Y+90 {
						break
					}
				}
				current = e.Block
			}
			return current
		}
		for _, e := range c.entries.Get() {
			row := c.rows[e.Block]
			if c.source.Row != nil {
				row = c.source.Row(e)
			}
			if row.Valid() {
				if row.Bounds().Y > c.root.Bounds().Y+90 && (y < end || end == 0) {
					break
				}
				current = e.Block
			}
		}
		return current
	})
	el.Children(func() {
		mygo.Row().Style(s.Height(40), s.Align(s.Center)).Children(func() {
			ui.IconButton("catalogue-collapse", locale.HideTableOfContents()).Style(s.AlignSelf(s.Center), s.Width(32), s.Height(24), s.MarginTop(6), s.Cursor(s.CursorPointer)).OnClick(func() {
				c.floating.Set(false)
				if !floating || c.pinned.Peek() {
					c.pin(false)
				}
			})

		})

		title := func() string {
			if c.source.Title != nil {
				return c.source.Title()
			}
			if c.page != nil {
				return strings.TrimSpace(c.page.Title.String())
			}
			return ""
		}
		mygo.Show(func() bool { return !c.HideTitle && title() != "" }, func() {
			mygo.ButtonBase().Role(mygo.RoleLink).Style(s.Cursor(s.CursorPointer)).Label(func() string { return locale.BackToTop() + title() }).Style(s.Width(s.Fill), s.Height(30), s.PaddingStart(16), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
				mygo.Text(title).Style(s.SingleLine(true), s.MinWidth(0), s.FontSize(14), s.FontWeight(500), s.TextColor(func() s.Color {
					if active.Get() == nil {
						return theme.Color(cur().Colors.Foreground)
					}
					return theme.Color(cur().Colors.Foreground)
				}))
			}).OnClick(func() { c.jump(nil) })
		})
		type item struct {
			Entry
			parent bool
		}
		visible := func() []item {
			entries := c.entries.Get()
			var out []item
			hide := 10
			for i, e := range entries {
				if e.Level > hide {
					continue
				}
				hide = 10
				if folded.Has(e.Block) {
					hide = e.Level
				}
				out = append(out, item{e, i+1 < len(entries) && entries[i+1].Level > e.Level})
			}
			return out
		}
		draw := func(v item) {
			selected := func() bool { return active.Get() == v.Block }
			mygo.Row().Group().Style(s.Height(30), s.Width(s.Fill), s.Align(s.Center), s.PaddingStart(float32(14*(v.Level-1))), s.Radius(6), s.Hover(s.Background(s.Palette.SurfaceHover))).Children(func() {
				if v.parent {
					closed := func() bool { return folded.Has(v.Block) }
					mygo.ButtonBase().Label(func() string {
						if closed() {
							return locale.ExpandPrefix() + v.Title
						}
						return locale.CollapsePrefix() + v.Title
					}).Style(s.Cursor(s.CursorPointer), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.When(closed, s.Opacity(1)), s.Width(16), s.Height(22), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						mygo.Show(closed, func() { icon.Glyph("chevron-right", 12, s.Palette.TextMuted) }, func() { icon.Glyph("chevron-down", 12, s.Palette.TextMuted) })
					}).OnClick(func() { folded.Toggle(v.Block) })
				} else {
					mygo.Box().Style(s.Width(16))
				}
				link := mygo.ButtonBase().Role(mygo.RoleLink).Style(s.Cursor(s.CursorPointer)).Label(v.Title).AccessSelected(selected).Style(s.Grow(1), s.MinWidth(0), s.Height(28), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start))
				link.Children(func() {
					mygo.Text(v.Title).Style(s.MinWidth(0), s.FontSize(13), s.FontWeight(func() s.Weight {
						if selected() || v.Level == 1 {
							return 600
						}
						return 400
					}), s.SingleLine(true), s.TextColor(func() s.Color {
						if selected() {
							return theme.Color(cur().Colors.Foreground)
						}
						return theme.Color(cur().Colors.MutedForeground)
					}))
				})
				link.OnClick(func() { c.jump(v.Block) })
				if c.source.Move != nil {
					drop := mygo.NewSignal(SectionPlace(0))
					pos := func(pt mygo.Point) SectionPlace {
						r := link.Bounds()
						y := pt.Y - r.Y
						if y < .3*r.H {
							return SectionBefore
						}
						if y > .7*r.H {
							return SectionAfter
						}
						return SectionInside
					}
					link.DragFrom(func() any {
						if c.source.ReadOnly.Active() {
							return nil
						}
						return v.Entry
					}).DragStartDistance(4).OnDragOver(func(src Entry, in bool) {
						if !in {
							drop.Set(0)
						}
					}).OnDragMove(func(src Entry, pt mygo.Point) {
						if src.Block != v.Block {
							drop.Set(pos(pt))
						}
					}).Style(s.Dynamic(func() s.Attr {
						color := theme.Color(cur().Colors.Link)
						switch drop.Get() {
						case SectionInside:
							return s.Of(s.Background(color.Alpha(.12)))
						case SectionAfter:
							return s.Of(s.BorderWidth(0, 0, 2, 0), s.BorderColor(color))
						case SectionBefore:
							return s.Of(s.BorderWidth(2, 0, 0, 0), s.BorderColor(color))
						}
						return s.Attr{}
					})).OnDrop(func(src Entry, pt mygo.Point) {
						drop.Set(0)
						place := pos(pt)
						c.source.Move(src, v.Entry, place)
					})
				}
				mygo.Watch(selected, func(on, _ bool) {
					if on {
						link.ScrollIntoView(mygo.ScrollIntoViewOptions{NearestContainer: true})
					}
				})
			})
		}
		if c.Virtualize {
			visibleItems := mygo.NewMemoFunc(visible, slices.Equal[[]item])
			list := mygo.List(visibleItems.Get, func(v item) item { return v }, func(v item, _ mygo.ListRow) { theme.WithScope(cur, func() { draw(v) }) })
			list.Label(locale.OutlineMenu()).RowHeight(30).RowStyle(s.Padding(0)).SelectionColor(s.Transparent).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
			mygo.Watch(active.Get, func(b, _ *Block) {
				if b == nil {
					return
				}
				index := slices.IndexFunc(visibleItems.Peek(), func(v item) bool { return v.Block == b })
				if index >= 0 {
					first, last := list.Visible()
					if index < first || index >= last {
						list.ScrollTo(index, s.Center)
					}
				}
			})
		} else {
			ui.ScrollArea(nil, func() { mygo.For(visible, func(v item) item { return v }, draw) }, ui.ScrollAreaProps{AriaLabel: locale.OutlineMenu()}).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		}
	})
	return el
}

// A catalogue ranks the levels present rather than reserving empty levels.
// Keep Headings unmodified for callers that need the original h1...h9.
func (p *Page) outline() []Entry {
	entries := p.Headings()
	nums := headingNumbers(p.Blocks)
	var ranks [10]int
	for _, e := range entries {
		ranks[e.Level] = 1
	}
	for i := 1; i < len(ranks); i++ {
		ranks[i] += ranks[i-1]
	}
	for i, e := range entries {
		entries[i].Level = ranks[e.Level]
		entries[i].Title = nums[e.Block] + e.Title
	}
	return entries
}

func (b *Block) isTOC() bool {
	if len(b.Children) != 0 || len(b.Text) == 0 {
		return false
	}
	if len(b.Text) == 1 {
		return b.Text[0].Object == nil && b.Text[0].Marks == (Marks{}) && strings.EqualFold(strings.TrimSpace(b.Text[0].Text), "[toc]")
	}
	if !strings.EqualFold(strings.TrimSpace(b.Text.String()), "[toc]") {
		return false
	}
	for _, run := range b.Text {
		if run.Marks != (Marks{}) || run.Object != nil {
			return false
		}
	}
	return true
}
func (c *catalogue) inlineTOC(v blockView) {
	mygo.Column().Role(mygo.RoleGroup).Label(locale.BodyOutline()).Style(s.Width(s.Fill)).Children(func() {
		mygo.For(c.entries.Get, func(e Entry) Entry { return e }, func(e Entry) {
			mygo.ButtonBase().Role(mygo.RoleLink).Label(e.Title).Style(s.MarginStart(float32(e.Level-1)*1.5*c.FontSize), s.AlignSelf(s.Start), s.Align(s.Start), s.Justify(s.Start), s.Cursor(s.CursorPointer)).Children(func() {
				mygo.Text(e.Title).Style(s.FontSize(c.FontSize), s.FixedLineHeight(c.LineHeight), s.TextColor(func() s.Color { return theme.Color(v.theme().Colors.Link) }), s.Hover(s.Underline(true)))
			}).OnClick(func() { c.jump(e.Block) })
		})
	})
}

type SectionPlace uint8

const (
	SectionBefore SectionPlace = iota + 1
	SectionInside
	SectionAfter
)

func (c *catalogue) pin(open bool) {
	c.pinned.Set(open)
	if c.OnPin != nil {
		c.OnPin(open)
	}
}
func (c *catalogue) closeFloating() {
	c.floating.Set(false)
	if c.pinned.Peek() {
		c.pin(false)
	}
}
