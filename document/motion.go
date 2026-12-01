package document

import (
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

// editor/overlays.rs places the 42 × 26 grip 48pt left of the content,
// another 14pt left for a foldable block. editor/drag.rs extends the chip
// and slot by 4pt per side and clips only the chip at 360pt.
const (
	blockGutter = 62
	chipPad     = 4
	chipMaxH    = 360
)

func cubicOut(t float32) float32 { return 1 - (1-t)*(1-t)*(1-t) }

func paragraphOpacity(row mygo.Element, enabled bool) {
	to := float32(1)
	if enabled && !row.FocusWithin() {
		to = .3
	}
	// editor/render.rs FOCUS_DIM and FOCUS_FADE, driven by native focus.
	row.Opacity(row.AnimateTo("paragraph focus", to, mygo.Animation{Duration: 150 * time.Millisecond, Ease: cubicOut}))
}

func (v blockView) gripGlyph() (icon.Name, int) {
	if h, ok := blockHeading(v.b.Content); ok {
		return [...]icon.Name{"heading-1", "heading-2", "heading-3", "heading-4", "heading-5", "heading-6"}[max(1, min(6, h.Level))-1], 0
	}
	// editor/overlays.rs kind_icon and kind_color, mapped to theme chip inks.
	switch v.b.Content.(type) {
	case Bullet, *Bullet:
		return "list", 6
	case Ordered, *Ordered:
		return "list-ordered", 6
	case *Todo:
		return "todo", 6
	case Quote, *Quote:
		return "quote", 0
	case *Code:
		return "braces", 1
	case Callout, *Callout:
		return "callout", 3
	case Divider, *Divider:
		return "divider", 3
	case *Picture:
		return "image", 2
	case *Table, DataTable, *DataTable:
		return "table", 7
	case Grid, *Grid, Column, *Column:
		return "columns-2", 6
	case *File:
		return "paperclip", 8
	case Board, *Board:
		return "board", 1
	case *Countdown:
		return "timer", 3
	case SubPageList, *SubPageList:
		return "list-tree", 0
	case Raw, *Raw:
		return "doc", 9
	default:
		return "type", 0
	}
}

const gripHint = "拖动调整顺序，Shift 点击手柄连续选择，或用 ⌥↑ / ⌥↓ 移动"

func (v blockView) gutter(row mygo.Element, gutter float32, foldable bool, motion *blockMotion, move func(int)) mygo.Element {
	c := v.c
	label := v.b.Text.String()
	if pic, ok := v.b.Content.(*Picture); ok && label == "" {
		label = pic.Alt
		if label == "" {
			label = pic.Source
		}
	}
	if label == "" {
		label = "内容块"
	}
	firstLine := float32(22)
	if h, ok := blockHeading(v.b.Content); ok {
		firstLine = headingStyle(h.Level).height
	} else if isCode(v.b.Content) {
		firstLine = 32
	}
	left, top := float32(-48), (firstLine-26)/2
	if foldable {
		left -= 14
	}
	if _, table := v.b.Content.(*Table); table {
		// editor/overlays.rs measures 44.5pt left and 29.5pt above the cells.
		// Our scroll reach and header bar occupy the first 26pt on each axis.
		left, top = 26-44.5, 26-29.5
	}
	menu := mygo.Local(row, "block actions", func() bool { return false })
	glyph, family := v.gripGlyph()
	grip := ui.BlockHandle(c, glyph, "移动「"+label+"」", ui.BlockHandleProps{Open: *menu, GlyphColor: theme.Color(v.t.Colors.Chips[family].Ink)}).
		Absolute().Left(gutter + left).Top(top).ZIndex(2)
	b := v.b
	if kindForDrag(b) != dragGrid {
		grip.Drag(b).ObserveInput(func(e mygo.InputEvent) { motion.observeGrip(b, e) })
		grip.Shortcut(mygo.Shift, mygo.KeyUp)
		grip.Shortcut(mygo.Shift, mygo.KeyDown)
	}
	show := row.Hovered() || row.FocusWithin() || *menu
	if !show || motion.held() {
		grip.Opacity(0)
	}
	if grip.Dragging() || motion.held() && motion.drag.handle == b {
		grip.Cursor(mygo.CursorGrabbing).Opacity(0).ClipInset(0, 42, 0, 0, 0)
	} else {
		ui.Tooltip(c, grip, gripHint, ui.TooltipProps{Side: ui.TooltipAbove})
	}
	if grip.Shortcut(mygo.Alt, mygo.KeyUp) {
		move(-1)
	}
	if grip.Shortcut(mygo.Alt, mygo.KeyDown) {
		move(1)
	}
	if motion.swallow == b {
		*menu = false
		grip.HasPopup(mygo.PopupDialog).Expanded(false)
	} else {
		ui.Popover(c, menu, grip, func() {
			for i, name := range []string{"上移一块", "下移一块"} {
				if tool(c, name).Clicked() {
					move(2*i - 1)
					*menu = false
				}
			}
		}, ui.PopoverProps{Width: 136, AriaLabel: "移动内容块"})
	}
	if foldable {
		action := "折叠"
		if v.b.Folded {
			action = "展开"
		}
		fold := mygo.ButtonBase(c).Absolute().Left(gutter-20).Top((firstLine-16)/2).Size(18, 16).PaddingStart(2).
			Cursor(mygo.CursorPointer).Label(action + "「" + label + "」").Expanded(!v.b.Folded)
		if fold.Clicked() {
			v.b.Folded = !v.b.Folded
		}
		turn := float32(0)
		if v.b.Folded {
			turn = -90
		}
		// editor/render.rs fold_button rotates the 16pt triangle 90° in .2s.
		angle := fold.AnimateTo("fold turn", turn, mygo.Animation{Duration: 200 * time.Millisecond, Ease: cubicOut})
		ink := theme.Color(v.t.Colors.MutedForeground)
		if fold.Hovered() || fold.FocusVisible() {
			ink = v.ink
		}
		fold.Children(func() { icon.Glyph(c, "triangle-down", 16, ink).Rotate(angle).AccessHidden(true) })
		if (!show && !v.b.Folded) || motion.held() {
			fold.Opacity(0)
		}
		ui.Tooltip(c, fold, action, ui.TooltipProps{Side: ui.TooltipAbove})
	}
	return grip
}

// The sheet carries the original native subtree while its row stays in layout.
type motionRow struct {
	block                     *Block
	row, sheet, content, grip mygo.Element
	gap, above, below         float32
}

func (row motionRow) cardHandle(r renderer, list mygo.Element, d *blockDrag) {
	glyph, family := (blockView{renderer: r, b: row.block}).gripGlyph()
	list.Children(func() {
		ui.BlockHandle(r.c.Key("carried handle"), glyph, "", ui.BlockHandleProps{GlyphColor: theme.Color(r.t.Colors.Chips[family].Ink)}).
			Absolute().Left(d.card.X + d.grab.X - d.local.X).Top(d.card.Y + d.grab.Y - d.local.Y).
			ZIndex(3).TabStop(false).IgnoreInput(true).AccessHidden(true)
	})
}

func (row motionRow) paper(r renderer, width, height float32) {
	row.sheet.Children(func() {
		paper := mygo.Box(r.c).Key("lifted paper").Absolute().Top(0).Left(-chipPad).Width(width).Height(height).ZIndex(-1).
			IgnoreInput(true).AccessHidden(true)
		theme.Surface(paper, theme.Color(r.t.Colors.Paper), 9)
		theme.ApplyShadow(paper, r.t.Shadows.Toast)
	})
}

func (row motionRow) wash(r renderer, key string, color mygo.Color) {
	row.sheet.Children(func() {
		mygo.Box(r.c).Key(key).Absolute().Top(0).Bottom(0).Left(0).Right(0).Radius(3).
			Background(color).IgnoreInput(true).AccessHidden(true)
	})
}
