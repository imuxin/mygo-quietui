package document

import (
	"embed"
	"math/rand/v2"
	"slices"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

//go:embed pageart/covers pageart/emoji.tsv pageart/*.svg
var pageArt embed.FS

var coverGroups = []struct {
	name, prefix string
	count        int
}{
	{"gradients", "gradient", 8}, {"aurora", "aurora", 6}, {"mountains", "landscape", 6}, {"geometry", "geometry", 6},
}

// Full-size images are owned by the open page. Only the small thumbnails
// are shared between pickers.
func PresetCover(name string) *mygo.Bitmap {
	if !strings.HasPrefix(name, "covers/") || strings.Contains(name, "..") {
		return nil
	}
	b, err := pageArt.ReadFile("pageart/" + name)
	if err != nil {
		return nil
	}
	image, _ := mygo.DecodeBitmap(b)
	return image
}

func artPopover(anchor mygo.Element, open *mygo.Signal[bool], title string, w, h float32, align s.Alignment, draw func()) {
	cur := theme.Bound()
	win := mygo.Current().Size()
	mygo.PopoverBase(anchor, open, func(panel mygo.Element) {
		panel.Role(mygo.RoleDialog).Label(title).Style(s.Direction(s.Vertical), s.Padding(0), s.Overflow(s.Clip),
			s.Width(func() float32 { return min(w, max(1, win.Get().Width-16)) }), s.Height(func() float32 { return min(h, max(1, win.Get().Height-16)) }),
			s.Dynamic(func() s.Attr { return theme.ShadowAttr(cur().Shadows.Popover) }))
		theme.SurfaceFunc(panel, func() s.Color { return theme.Color(cur().Colors.Popover) }, func() float32 { return cur().Geo.ControlRadius })
		ui.PopoverContent(draw).Style(s.Height(s.Fill))
	}, mygo.Placement{Side: mygo.SideBottom, Align: align, Offset: 5, EdgeMargin: 8})
}

type emojiItem struct{ glyph, name, english, search string }

var emojiGroups = []string{"recent", "emojiGroup", "animals", "food", "activities", "places", "objects", "symbols"}
var emojiIndex = sync.OnceValue(func() [][]emojiItem {
	data, _ := pageArt.ReadFile("pageart/emoji.tsv")
	groups := make([][]emojiItem, len(emojiGroups))
	for line := range strings.SplitSeq(string(data), "\n") {
		part := strings.SplitN(line, "\t", 6)
		if len(part) < 5 || len(part[0]) != 1 {
			continue
		}
		i := int(part[0][0]-'0') + 1
		if i < len(groups) {
			groups[i] = append(groups[i], emojiItem{part[2], part[3], part[4], strings.ToLower(line)})
		}
	}
	return groups
})

func RandomTitleIcon() string {
	groups := emojiIndex()
	group := groups[1+rand.IntN(len(groups)-1)]
	return group[rand.IntN(len(group))].glyph
}

type emojiRow struct {
	title string
	items []emojiItem
}

func emojiRows(q string, recent []string) (rows []*emojiRow) {
	q = strings.ToLower(strings.TrimSpace(q))
	for i, group := range emojiIndex() {
		if i == 0 {
			if q != "" {
				continue
			}
			for _, ch := range append(slices.Clone(recent), "👍", "😀", "😘", "😍", "😆", "😜", "😅", "😂", "😱", "😞", "📌") {
				if len(group) < 11 && !slices.ContainsFunc(group, func(e emojiItem) bool { return e.glyph == ch }) {
					group = append(group, emojiItem{ch, ch, ch, ch})
				}
			}
		}
		var result []emojiItem
		for _, e := range group {
			if strings.Contains(e.search, q) {
				result = append(result, e)
			}
		}
		if len(result) == 0 {
			continue
		}
		rows = append(rows, &emojiRow{title: emojiGroups[i]})
		for chunk := range slices.Chunk(result, 11) {
			rows = append(rows, &emojiRow{items: chunk})
		}
	}
	return
}

// TitleIcon renders a title-sized emoji and a searchable virtualized picker.
func TitleIcon(current *mygo.Signal[string], open *mygo.Signal[bool], recent func() []string, choose func(string), font float32) mygo.Element {
	button := mygo.ButtonBase().Label(locale.ChangeIcon()).Style(s.Width(40), s.Height(40), s.Align(s.Center), s.Justify(s.Center), s.AlignSelf(s.Center), s.NoShrink(true), s.Radius(6), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)), s.When(open, s.Background(s.Palette.SurfaceHover)))
	button.Children(func() { mygo.Text(current).Style(s.FontSize(min(34, font)), s.FixedLineHeight(40), s.SingleLine(true)) })
	button.Tooltip(locale.ChangeIcon()).OnClick(func() { open.Set(!open.Peek()) })
	artPopover(button, open, locale.PageIcon(), 456, 436, s.Start, func() {
		q := mygo.NewSignal("")
		pick := func(v string) { open.Set(false); choose(v) }
		mygo.Row().Style(s.Width(s.Fill), s.Padding(12, 20, 6), s.Align(s.Center), s.NoShrink(true)).Children(func() {
			mygo.Text(locale.EmojiGroup()).Style(s.Grow(1), s.FontSize(13), s.FontWeight(600))
			ui.Button(locale.Remove(), ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM, AriaLabel: locale.RemoveIcon()}).OnClick(func() { pick("") })
		})
		mygo.Row().Style(s.Width(s.Fill), s.Padding(6, 23, 4), s.Align(s.Center), s.Gap(8), s.NoShrink(true)).Children(func() {
			input := ui.Field(q, ui.FieldProps{Placeholder: locale.Search(), AriaLabel: locale.SearchEmoji()})
			input.Style(s.Grow(1), s.Basis(0), s.MinWidth(0)).AutoFocus()
			ui.IconButton("shuffle", locale.RandomIcon()).Style(s.Width(36), s.Height(36), s.AlignSelf(s.Center)).OnClick(func() { pick(RandomTitleIcon()) })
		})
		rows := mygo.NewMemoFunc(func() []*emojiRow { return emojiRows(q.Get(), recent()) }, slices.Equal)
		mygo.Show(func() bool { return len(rows.Get()) == 0 }, func() {
			mygo.Text(locale.NoMatchingEmoji()).Style(s.Padding(12, 23), s.TextColor(s.Palette.TextMuted))
		})
		list := mygo.List(rows.Get, func(r *emojiRow) *emojiRow { return r }, func(r *emojiRow, _ mygo.ListRow) {
			if r.title != "" {
				mygo.Text(locale.Text(r.title)).Style(s.FontWeight(600), s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.AlignSelf(s.Center))
				return
			}
			mygo.Row().Style(s.Width(s.Fill), s.Height(36), s.Align(s.Center)).Children(func() {
				for _, e := range r.items {
					name := locale.Bilingual(e.english, e.name)
					cell := mygo.ButtonBase().Label(name).Tooltip(name).Style(s.Width(36), s.Height(36), s.Cursor(s.CursorPointer), s.Align(s.Center), s.Justify(s.Center), s.Radius(7), s.Hover(s.Background(s.Palette.SurfaceHover)))
					cell.Children(func() { mygo.Text(e.glyph).Style(s.FontSize(21), s.FixedLineHeight(32), s.SingleLine(true)) })
					cell.OnClick(func() { pick(e.glyph) })
				}
			})
		})
		list.RowHeight(36).RowStyle(s.Of(s.Padding(0, 23), s.Direction(s.Horizontal), s.Align(s.Center))).Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0)).SelectionColor(s.Transparent).Label(locale.EmojiList())
		mygo.Watch(q.Get, func(_, _ string) { list.ScrollTo(0, s.Start) })
		ui.Separator()
		mygo.Row().Style(s.Width(s.Fill), s.Height(52), s.PaddingX(18), s.Align(s.Center), s.Justify(s.SpaceBetween), s.NoShrink(true)).Children(func() {
			for i, mark := range []string{"frequent", "people", "nature", "foods", "activity", "places", "objects", "symbols"} {
				tab := mygo.ButtonBase().Label(locale.Text(emojiGroups[i])).Tooltip(locale.Text(emojiGroups[i])).Style(s.Width(32), s.Height(32), s.Align(s.Center), s.Justify(s.Center), s.Radius(8), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))
				tab.Children(func() { pageGlyph("emoji-"+mark, 18) })
				tab.OnClick(func() {
					q.Set("")
					mygo.Flush()
					at := slices.IndexFunc(rows.Peek(), func(r *emojiRow) bool { return r.title == emojiGroups[i] })
					if at >= 0 {
						list.ScrollTo(at, s.Start)
					}
				})
			}
		})
	})
	return button
}
