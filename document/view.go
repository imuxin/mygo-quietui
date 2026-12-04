package document

import (
	"fmt"
	"strings"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

type renderer struct {
	c                       *mygo.Context
	t                       *token.Theme
	page                    *Page
	ink                     mygo.Color
	depth                   int
	compact, cell, editCell bool
	nested, paragraphFocus  bool
	numbers                 map[*Block]string
	editFocus               *bool
	editTable               *Table
	drag                    *dragFrame
	parent                  *Block
}

type blockView struct {
	renderer
	b      *Block
	number string
}

func newRenderer(c *mygo.Context) renderer {
	t := theme.Current(c)
	return renderer{c: c, t: t, ink: theme.Color(t.Colors.PaperInk)}
}

// ViewOptions controls the presentation of a mounted page.
type ViewOptions struct {
	// ParagraphFocus keeps the paragraph containing native keyboard focus lit.
	ParagraphFocus bool
}

// View draws a page in its parent's scrolling flow. Cmd+Shift+F toggles
// paragraph focus while the page or an editor inside it has keyboard focus.
func (p *Page) View(c *mygo.Context) mygo.Element { return p.view(c, nil) }

// ViewWithOptions draws the same editable page with host-controlled reading preferences.
func (p *Page) ViewWithOptions(c *mygo.Context, options ViewOptions) mygo.Element {
	return p.view(c, &options)
}

func (p *Page) view(c *mygo.Context, options *ViewOptions) mygo.Element {
	page := mygo.Column(c).Role(mygo.RoleArticle).FillWidth().AlignItems(mygo.Center)
	if p == nil || !page.Valid() {
		return page
	}
	page.Key(p)
	if options == nil {
		options = mygo.Local(page, "reading preferences", func() ViewOptions { return ViewOptions{} })
		if page.Shortcut(mygo.Cmd|mygo.Shift, mygo.KeyF) {
			options.ParagraphFocus = !options.ParagraphFocus
		}
	}
	r := newRenderer(c)
	r.page = p
	r.paragraphFocus = options.ParagraphFocus && page.FocusWithin()
	page.Background(theme.Color(r.t.Colors.Background))
	page.Children(func() {
		if p.Cover != nil {
			p.Cover.drawImage(c, true)
		}
		mygo.Column(c).FillWidth().MaxWidth(820).Padding(24, 18, 32, 8).Children(func() {
			titleRow := mygo.Row(c).Padding(0, 0, 0, blockGutter).Margin(0, 0, 20, 0).Gap(10)
			paragraphOpacity(titleRow, r.paragraphFocus)
			titleRow.Children(func() {
				if p.Icon != "" {
					mygo.Text(c, p.Icon).FontSize(32)
				}
				title := r.rich(p.Title, textStyle{size: 34, height: 48, weight: 700})
				title.Role(mygo.RoleHeading).Level(1).MinWidth(0)
			})
			r.blocks(p.Blocks)
		})
	})
	return page
}

// View draws a sequence without page decoration.
func (blocks Blocks) View(c *mygo.Context) mygo.Element { return newRenderer(c).blocks(blocks) }

// View draws a single reusable block without a page or a gutter.
func (b *Block) View(c *mygo.Context) mygo.Element {
	r := newRenderer(c)
	r.compact = true
	return r.blocks(Blocks{b})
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

func (r renderer) blocks(blocks Blocks) mygo.Element {
	if r.numbers == nil {
		r.numbers = headingNumbers(blocks)
	}
	list := mygo.Column(r.c)
	if r.drag != nil && r.parent != nil {
		list.Key("document child flow")
	}
	list.FillWidth().MinWidth(0)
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
	root := r.drag == nil && !r.compact && !r.cell
	if root {
		motion := mygo.Local(list, "block motion", func() blockMotion { return blockMotion{} })
		r.drag = &dragFrame{motion: motion, tree: dragTree{root: &blocks, fixedRoot: r.page == nil}}
		if r.page != nil {
			r.drag.tree.root = &r.page.Blocks
		}
		list.ObserveInput(motion.observePage)
	}
	if r.compact {
		gutter = 0
	}
	if r.drag != nil && r.parent != nil && kindForDrag(r.parent) != dragGrid {
		if len(blocks) == 0 {
			list.MinHeight(22)
		}
		if r.drag.motion.live() {
			r.drag.addFlow(r.parent, list)
		}
	}
	list.Children(func() {
		var hideBelow, item int
		lastVisible := -1
		var previous float32
		for i, b := range blocks {
			if b == nil {
				continue
			}
			number := r.numbers[b]
			above, below := float32(13), float32(13)
			heading, isHeading := blockHeading(b.Content)
			if isHeading {
				level := max(1, min(9, heading.Level))
				if level <= hideBelow {
					hideBelow = 0
				}
				m := headingStyle(level)
				above, below = m.above, m.below
			}
			if order, ok := b.Content.(interface{ sequenceStart() int }); ok {
				item++
				if start := order.sequenceStart(); start > 0 {
					item = start
				}
				number = orderedMarker(item, r.depth)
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
			if r.compact {
				gap = 6
			}
			if r.cell {
				gap = 3
			}
			if i == 0 {
				gap = 0
			}
			previous = below
			v := blockView{renderer: r, b: b, number: number}
			v.parent = b
			row := mygo.Column(r.c).Key(b).FillWidth().MinWidth(0).Margin(gap, 0, 0, 0)
			paragraphOpacity(row, r.paragraphFocus)
			v.paragraphFocus = r.paragraphFocus && row.FocusWithin()
			if r.drag == nil {
				row.Children(func() { v.drawBody() })
				continue
			}
			row.Padding(0, 0, 0, gutter)
			previousIndex := lastVisible
			lastVisible = i
			part := motionRow{block: b, row: row, gap: gap, above: above, below: below}
			if r.compact {
				part.above, part.below = 6, 6
			}
			// Record reading order before descending into nested blocks.
			if r.drag.motion.live() && kindForDrag(b) != dragColumn {
				r.drag.order = append(r.drag.order, b)
			}
			row.Children(func() {
				part.sheet = mygo.Column(r.c).FillWidth().MinWidth(0)
				if len(b.Children) > 0 {
					// Compact child grips share the parent gutter. Their native hit areas
					// take precedence where a grid grip or disclosure overlaps them.
					part.sheet.ZIndex(3)
				}
				part.sheet.Children(func() { part.content = v.drawBody() })
				if kindForDrag(b) == dragColumn {
					return
				}
				part.grip = v.gutter(row, gutter, isHeading || len(b.Children) > 0, r.drag.motion, func(delta int) {
					j, place := previousIndex, dropBefore
					if delta > 0 {
						j, place = blocks.sectionEnd(i), dropAfter
						for j < len(blocks) && blocks[j] == nil {
							j++
						}
					}
					if j >= 0 && j < len(blocks) {
						r.drag.keySource, r.drag.keyDrop = b, blockDrop{blocks[j], place}
					}
				})
			})
			if r.drag.motion.live() {
				r.drag.addRow(part)
			}
		}
		if root {
			r.drag.finish(r, list)
		}
	})
	return list
}

func (bs Blocks) sectionEnd(i int) int {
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
	body := mygo.Column(v.c).Key("block content").FillWidth().MinWidth(0)
	if v.b.Background.A > 0 {
		body.Background(v.b.Background).Radius(3).Padding(3, 6)
	}
	return body.Children(func() {
		if v.b.Content == nil {
			Text{}.draw(v)
		} else {
			v.b.Content.draw(v)
		}
		if _, task := v.b.Content.(*Todo); task && (body.Hovered() || body.FocusWithin()) {
			// editor/render.rs wraps only the task line in a 3% wash, 3pt past the text.
			wash := mygo.Box(v.c).Absolute().Left(-3).Right(-3).Top(0).Bottom(0).Radius(6).
				Background(v.ink.Alpha(.03)).ZIndex(-1).IgnoreInput(true).AccessHidden(true)
			if len(v.b.Children) > 0 && !v.b.Folded {
				wash.Height(22)
			}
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
