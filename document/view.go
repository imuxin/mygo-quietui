package document

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

// editFocus coordinates a one-shot request to focus the first editable block
// or run entering edit mode without writing a signal during view construction.
type editFocus struct {
	sig     *mygo.Signal[bool]
	pending bool
}

func newEditFocus(initial bool) *editFocus {
	return &editFocus{
		sig:     mygo.NewSignal(initial),
		pending: initial,
	}
}

func (f *editFocus) request() {
	if f == nil {
		return
	}
	f.pending = true
	f.sig.Set(true)
}

func (f *editFocus) clear() {
	if f == nil {
		return
	}
	f.pending = false
	f.sig.Set(false)
}

func (f *editFocus) peek() bool {
	return f != nil && f.pending
}

func (f *editFocus) get() bool {
	return f != nil && f.sig.Get() && f.pending
}

func (f *editFocus) claim() bool {
	if f == nil || !f.pending {
		return false
	}
	f.pending = false
	if c := mygo.Current(); c != nil {
		c.Post(func() {
			if !f.pending && f.sig.Peek() {
				f.sig.Set(false)
			}
		})
	}
	return true
}

type renderer struct {
	reader          *catalogue
	getTheme        func() *token.Theme
	page            *Page
	ink             func() style.Color
	depth           int
	compact, cell   bool
	editCell        func() bool
	nested          bool
	paragraphFocus  func() bool
	numbers         func() map[*Block]string
	editFocus       *editFocus
	editTable       *Table
	cellSelection   *tableSelection
	editDrag        func(mygo.PointerEvent)
	editPaneFocused func() bool
	focusGrid       func()
	drag            *blockMotion
	parent          *Block
	treeRev         *mygo.Signal[uint64]
	viewport        *readingViewport
	linkHost        *linkCards
}

type blockView struct {
	renderer
	b      *Block
	number func() string
}

func newRenderer() renderer {
	getTheme := theme.Bound()
	return renderer{
		getTheme: getTheme,
		linkHost: windowLinkCards(),
	}
}

func (r renderer) theme() *token.Theme { return r.getTheme() }

func (r renderer) inkColor() style.Color {
	if r.ink != nil {
		return r.ink()
	}
	return theme.Color(r.getTheme().Colors.PaperInk)
}

func (r renderer) bumpTree() {
	if r.treeRev != nil {
		r.treeRev.Set(r.treeRev.Peek() + 1)
	}
	if r.page != nil && r.page.rev != nil && r.page.rev != r.treeRev {
		r.page.bump()
	}
}

// ViewOptions controls the presentation of a mounted page.
type ViewOptions struct {
	// ParagraphFocus keeps the paragraph containing native keyboard focus lit.
	ParagraphFocus bool
}

// View draws a page in its parent's scrolling flow. Cmd+Shift+F toggles
// paragraph focus while the page or an editor inside it has keyboard focus.
func (p *Page) View() mygo.Element { return p.view(nil, nil) }

// ViewWithOptions draws the same editable page with host-controlled reading preferences.
func (p *Page) ViewWithOptions(options ViewOptions) mygo.Element {
	return p.view(mygo.NewSignal(options), nil)
}

func (p *Page) view(opts *mygo.Signal[ViewOptions], vp *readingViewport) mygo.Element {
	if p == nil || mygo.Current() == nil {
		return mygo.Element{}
	}
	getTheme := theme.Bound()
	page := mygo.Column().Key(p).Role(mygo.RoleArticle).Style(
		style.Width(style.Fill),
		style.Align(style.Center),
		style.Background(func() style.Color { return theme.Color(getTheme().Colors.Background) }),
	)
	if !page.Valid() {
		return page
	}
	if opts == nil {
		opts = mygo.NewSignal(ViewOptions{})
		page.OnShortcut(mygo.Cmd|mygo.Shift, mygo.KeyF, func() {
			cur := opts.Peek()
			cur.ParagraphFocus = !cur.ParagraphFocus
			opts.Set(cur)
		})
	}
	r := newRenderer()
	r.getTheme = getTheme
	r.page = p
	r.viewport = vp
	r.treeRev = p.revision()
	r.paragraphFocus = func() bool {
		return opts.Get().ParagraphFocus && page.FocusWithin()
	}
	page.Children(func() {
		if p.Cover != nil {
			p.Cover.drawImage(true, nil)
		}
		mygo.Column().Style(style.Width(style.Fill), style.MaxWidth(820), style.Padding(24, 18, 32, 8)).Children(func() {
			titleRow := mygo.Row().Style(style.Padding(0, 0, 0, blockGutter), style.Margin(0, 0, 20, 0), style.Gap(10))
			paragraphOpacity(titleRow, r.paragraphFocus)
			titleRow.Children(func() {
				if p.Icon != "" {
					mygo.Text(p.Icon).Style(style.FontSize(32))
				}
				title := r.rich(p.Title, textStyle{size: 34, height: 48, weight: 700})
				title.Role(mygo.RoleHeading).Level(1).Style(style.MinWidth(0))
			})
			r.blocks(&p.Blocks)
		})
	})
	return page
}

// View draws a sequence without page decoration.
func (blocks Blocks) View() mygo.Element {
	if mygo.Current() == nil {
		return mygo.Element{}
	}
	bs := blocks
	return newRenderer().blocks(&bs)
}

// View draws a single reusable block without a page or a gutter.
func (b *Block) View() mygo.Element {
	if mygo.Current() == nil {
		return mygo.Element{}
	}
	r := newRenderer()
	r.compact = true
	bs := Blocks{b}
	return r.blocks(&bs)
}

// Craft uses the same weight and size for headings five through nine.
type headingMetrics struct {
	size, height, above, below float32
	weight                     int
}

func headingStyle(level int) headingMetrics {
	switch level {
	case 1:
		return headingMetrics{21, 27, 48, 16, 700}
	case 2:
		return headingMetrics{19, 25, 36, 16, 700}
	case 3:
		return headingMetrics{18, 24, 28, 12, 600}
	case 4:
		return headingMetrics{16, 25, 16, 16, 600}
	default:
		return headingMetrics{15, 22, 13, 13, 600}
	}
}

type blockFlowMeta struct {
	index     int
	prevIndex int
	gap       float32
	above     float32
	below     float32
	number    string
	isHeading bool
}

type flowSnapshot struct {
	visible Blocks
	meta    map[*Block]blockFlowMeta
}

func (r renderer) blocks(listPtr *Blocks) mygo.Element {
	if r.treeRev == nil {
		r.treeRev = mygo.NewSignal[uint64](0)
	}
	if r.numbers == nil {
		rootList := listPtr
		treeRev := r.treeRev
		nums := mygo.NewMemoFunc(func() map[*Block]string {
			treeRev.Get()
			return headingNumbers(*rootList)
		}, maps.Equal)
		r.numbers = nums.Get
	}
	list := mygo.Column()
	if r.drag != nil && r.parent != nil {
		list.Key("document child flow")
	}
	list.Style(style.Width(style.Fill), style.MinWidth(0))
	if !list.Valid() {
		return list
	}
	gutter := float32(blockGutter)
	if r.nested {
		gutter = dragIndent
	}
	if r.cell {
		r.drag = nil // Table cells have their own native range gesture.
	}
	root := r.reader == nil && r.drag == nil && !r.compact && !r.cell
	if root {
		rootPtr := listPtr
		if r.page != nil {
			rootPtr = &r.page.Blocks
		}
		motion := newBlockMotion(rootPtr, r.page == nil, r.treeRev, r.getTheme, r.inkColor)
		r.drag = motion
		motion.attachRoot(list)
	}
	if r.compact {
		gutter = 0
	}
	if r.drag != nil && r.parent != nil && kindForDrag(r.parent) != dragGrid {
		parentBlock := r.parent
		motion := r.drag
		treeRev := r.treeRev
		parentRev := parentBlock.revision()
		motion.registerFlow(parentBlock, list)
		mygo.OnCleanup(func() { motion.unregisterFlow(parentBlock, list) })
		list.Style(style.Dynamic(func() style.Attr {
			treeRev.Get()
			parentRev.Get()
			empty := len(*listPtr) == 0
			return motion.flowAttr(parentBlock, empty)
		}))
	}

	treeRev := r.treeRev
	parentBlock := r.parent
	compact := r.compact
	cell := r.cell
	depth := r.depth
	numbers := r.numbers
	flow := mygo.NewMemoFunc(func() flowSnapshot {
		treeRev.Get()
		if parentBlock != nil {
			parentBlock.revision().Get()
		}
		blocks := *listPtr
		nums := numbers()
		snap := flowSnapshot{
			visible: make(Blocks, 0, len(blocks)),
			meta:    make(map[*Block]blockFlowMeta, len(blocks)),
		}
		var hideBelow, item int
		lastVisible := -1
		var previous float32
		for i, b := range blocks {
			if b == nil {
				continue
			}
			number := nums[b]
			above, below := float32(13), float32(13)
			if r.reader != nil {
				above, below = r.reader.Gap, r.reader.Gap
			}
			heading, isHeading := blockHeading(b.Content)
			if isHeading {
				b.revision().Get()
				level := max(1, min(9, heading.Level))
				if level <= hideBelow {
					hideBelow = 0
				}
				m := r.heading(level)
				above, below = m.above, m.below
			}
			if order, ok := b.Content.(interface{ sequenceStart() int }); ok {
				item++
				if start := order.sequenceStart(); start > 0 {
					item = start
				}
				number = orderedMarker(item, depth)
			} else {
				item = 0
			}
			if hideBelow > 0 {
				continue
			}
			if isHeading && b.Folded {
				hideBelow = max(1, min(9, heading.Level))
			}
			gap := max(previous, above)
			if compact {
				gap = 6
			}
			if cell {
				gap = 3
			}
			if i == 0 {
				gap = 0
			}
			previous = below
			meta := blockFlowMeta{
				index:     i,
				prevIndex: lastVisible,
				gap:       gap,
				above:     above,
				below:     below,
				number:    number,
				isHeading: isHeading,
			}
			if compact {
				meta.above, meta.below = 6, 6
			}
			lastVisible = i
			snap.visible = append(snap.visible, b)
			snap.meta[b] = meta
		}
		return snap
	}, func(a, b flowSnapshot) bool {
		return slices.Equal(a.visible, b.visible) && maps.Equal(a.meta, b.meta)
	})
	metaOf := func(b *Block) blockFlowMeta {
		return flow.Get().meta[b]
	}

	list.Children(func() {
		draw := func(b *Block) {
			v := blockView{
				renderer: r,
				b:        b,
				number:   func() string { return metaOf(b).number },
			}
			v.parent = b

			rowAttrs := []style.Attr{
				style.Width(style.Fill),
				style.MinWidth(0),
				style.MarginTop(func() float32 {
					gap := metaOf(b).gap
					if r.drag != nil {
						gap += r.drag.rowExtraGap(b)
					}
					return gap
				}),
			}
			if r.drag != nil {
				rowAttrs = append(rowAttrs,
					style.Padding(0, 0, 0, gutter),
					style.Dynamic(func() style.Attr { return r.drag.rowAttr(b) }),
				)
			}
			row := mygo.Column().Key(b).Style(rowAttrs...)
			if r.reader != nil {
				if _, ok := blockHeading(b.Content); ok {
					r.reader.rows[b] = row
					mygo.OnCleanup(func() {
						if r.reader.rows[b] == row {
							delete(r.reader.rows, b)
						}
					})
				}
			}
			paragraphOpacity(row, r.paragraphFocus)
			if r.paragraphFocus != nil {
				parentPF := r.paragraphFocus
				v.paragraphFocus = func() bool { return parentPF() && row.FocusWithin() }
			}
			if r.drag == nil {
				row.Children(func() {
					v.drawBody()
					if r.reader != nil {
						h, heading := blockHeading(b.Content)
						if heading || len(b.Children) > 0 && kindForDrag(b) != dragGrid && kindForDrag(b) != dragColumn {
							hover := mygo.NewSignal(false)
							row.OnHover(hover.Set)
							height := r.reader.LineHeight
							if heading {
								height = r.heading(h.Level).height
							}
							v.foldControl(0, height, func() bool { return true }, hover.Get, func() string { b.revision().Get(); return b.Text.String() }, nil)
						}
					}
				})
				return
			}

			rowHovered := mygo.NewSignal(false)
			row.OnHover(rowHovered.Set)
			motion := r.drag
			part := &motionRow{
				block: b,
				row:   row,
				meta:  func() blockFlowMeta { return flow.Peek().meta[b] },
			}
			row.Children(func() {
				bRev := b.revision()
				sheet := mygo.Column().Style(
					style.Width(style.Fill),
					style.MinWidth(0),
					style.Dynamic(func() style.Attr {
						bRev.Get()
						treeRev.Get()
						var attrs []style.Attr
						if len(b.Children) > 0 {
							// Compact child grips share the parent gutter. Their native hit areas
							// take precedence where a grid grip or disclosure overlaps them.
							attrs = append(attrs, style.ZIndex(3))
						}
						if a := motion.sheetAttr(b); a != (style.Attr{}) {
							attrs = append(attrs, a)
						}
						if len(attrs) == 0 {
							return style.Attr{}
						}
						return style.Of(attrs...)
					}),
					mygo.LivePose(motion.sheetPose(b)),
				).IgnoreInput(func() bool { return motion.sheetIgnoresInput(b) })
				part.sheet = sheet
				sheet.Children(func() {
					content := v.drawBody()
					content.Style(style.ClipInset(motion.contentClip(b)))
					part.content = content
					motion.drawSheetOverlays(b)
				})
				if kindForDrag(b) == dragColumn {
					return
				}
				foldable := func() bool {
					bRev.Get()
					treeRev.Get()
					_, isH := blockHeading(b.Content)
					return isH || len(b.Children) > 0
				}
				part.grip = v.gutter(row, rowHovered, gutter, foldable, motion, func(delta int) {
					blocks := *listPtr
					m := flow.Peek().meta[b]
					j, place := m.prevIndex, dropBefore
					if delta > 0 {
						j, place = blocks.sectionEnd(m.index), dropAfter
						for j < len(blocks) && blocks[j] == nil {
							j++
						}
					}
					if j >= 0 && j < len(blocks) {
						motion.moveByKey(b, blockDrop{blocks[j], place})
					}
				})
			})
			motion.registerRow(part)
			mygo.OnCleanup(func() { motion.unregisterRow(part) })
		}
		if r.reader != nil && r.reader.Virtualize && r.parent == nil && !r.cell && !r.compact {
			r.virtualRows(flow, draw)
		} else {
			mygo.For(func() []*Block { return flow.Get().visible }, func(b *Block) *Block { return b }, draw)
		}
		if root {
			r.drag.drawOverlays()
		}
	})
	return list
}

func (bs Blocks) sectionEnd(i int) int {
	if i < 0 || i >= len(bs) || bs[i] == nil {
		return i + 1
	}
	heading, ok := blockHeading(bs[i].Content)
	if !ok || !bs[i].Folded {
		return i + 1
	}
	level := max(1, min(9, heading.Level))
	for j := i + 1; j < len(bs); j++ {
		if b := bs[j]; b != nil {
			if h, ok := blockHeading(b.Content); ok && max(1, min(9, h.Level)) <= level {
				return j
			}
		}
	}
	return len(bs)
}

func isCode(body Content) bool { _, ok := body.(*Code); return ok }

func (v blockView) drawBody() mygo.Element {
	attrs := []style.Attr{style.Width(style.Fill), style.MinWidth(0)}
	if v.b.Background.A > 0 {
		attrs = append(attrs, style.Background(v.b.Background), style.Radius(3), style.Padding(3, 6))
	}
	body := mygo.Column().Key("block content").Style(attrs...)
	_, isTask := v.b.Content.(*Todo)
	if isTask {
		body.Group()
	}
	return body.Children(func() {
		if v.b.Content == nil {
			Text{}.draw(v)
		} else {
			v.b.Content.draw(v)
		}
		if isTask {
			b := v.b
			bRev := b.revision()
			// editor/render.rs wraps only the task line in a 3% wash, 3pt past the text.
			mygo.Box().Style(
				style.Position(style.Absolute), style.Left(-3), style.Right(-3), style.Top(0), style.Bottom(0),
				style.Radius(6),
				style.Background(func() style.Color { return v.inkColor().Alpha(.03) }),
				style.ZIndex(-1),
				style.Opacity(0),
				style.GroupHover(style.Opacity(1)),
				style.GroupFocusWithin(style.Opacity(1)),
				style.Dynamic(func() style.Attr {
					bRev.Get()
					if len(b.Children) > 0 && !b.Folded {
						return style.Height(22)
					}
					return style.Attr{}
				}),
			).IgnoreInput(true).AccessHidden(true)
		}
	})
}

func orderedMarker(n, depth int) string {
	switch depth % 3 {
	case 1:
		s := ""
		for n > 0 {
			n--
			s = string(rune('a'+n%26)) + s
			n /= 26
		}
		return s + "."
	case 2:
		if n <= 3999 {
			var s strings.Builder
			for _, part := range []struct {
				n int
				s string
			}{{1000, "m"}, {900, "cm"}, {500, "d"}, {400, "cd"}, {100, "c"}, {90, "xc"}, {50, "l"}, {40, "xl"}, {10, "x"}, {9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"}} {
				for n >= part.n {
					s.WriteString(part.s)
					n -= part.n
				}
			}
			return s.String() + "."
		}
	}
	return fmt.Sprintf("%d.", n)
}
