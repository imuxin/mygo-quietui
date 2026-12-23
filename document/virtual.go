package document

import (
	"slices"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Append extends a mounted page on the UI thread, retaining existing edits,
// selections and block identity. Only newly visible rows need to be created.
func (p *Page) Append(blocks ...*Block) {
	if p != nil && len(blocks) > 0 {
		p.Blocks = append(p.Blocks, blocks...)
		p.bump()
	}
}

func (c *catalogue) column(draw func()) {
	mygo.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.PaddingX(66), s.When(c.narrow, s.PaddingX(20))).Children(func() {
		mygo.Column().Style(s.Width(s.Fill), s.MaxWidth(c.MaxWidth)).Children(draw)
	})
}

// A virtualized reader shares the normal flow's numbering, gap and fold
// rules. The two sentinels keep the cover and bottom padding in the same list.
func (r renderer) virtualRows(flow *mygo.Memo[flowSnapshot], draw func(*Block)) {
	c := r.reader
	first, last := &Block{}, &Block{}
	items := mygo.NewMemoFunc(func() Blocks {
		visible := flow.Get().visible
		rows := make(Blocks, 0, len(visible)+2)
		rows = append(rows, first)
		rows = append(rows, visible...)
		return append(rows, last)
	}, slices.Equal[Blocks])
	positions := mygo.NewMemoFunc(func() map[*Block]int {
		index := map[*Block]int{}
		var visit func(Blocks, int)
		visit = func(children Blocks, i int) {
			for _, child := range children {
				if child != nil {
					if _, ok := blockHeading(child.Content); ok {
						index[child] = i
					}
					visit(child.Children, i)
				}
			}
		}
		for i, b := range items.Get() {
			if _, ok := blockHeading(b.Content); ok {
				index[b] = i
			}
			visit(b.Children, i)
		}
		return index
	}, nil)
	c.positions = positions.Get
	list := mygo.List(func() []*Block { return items.Get() }, func(b *Block) *Block { return b }, func(b *Block, _ mygo.ListRow) {
		theme.WithScope(r.getTheme, func() {
			c.column(func() {
				switch b {
				case first:
					mygo.Column().Style(s.Width(s.Fill), s.PaddingTop(48)).Children(c.header)
				case last:
					mygo.Box().Style(s.Height(120))
				default:
					draw(b)
				}
			})
		})
	})
	c.viewport = list
	list.Label(locale.CurrentPage()).RowStyle(s.Of(s.Padding(0), s.MinHeight(0))).SelectionColor(s.Transparent).EstimatedRowHeight(c.LineHeight+c.Gap).Overscan(4).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0))
	list.TrackScroll(c.Scroll)
}
