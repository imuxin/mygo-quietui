package document

import (
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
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

func paragraphOpacity(row mygo.Element, enabled func() bool) {
	if enabled == nil {
		return
	}
	// editor/render.rs FOCUS_DIM and FOCUS_FADE, driven by native focus.
	alpha := mygo.AnimateTo(func() float32 {
		if enabled() && !row.FocusWithin() {
			return .3
		}
		return 1
	}, mygo.Animation{Duration: 150 * time.Millisecond, Ease: cubicOut})
	row.Style(mygo.LiveOpacity(alpha))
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

var gripHint = locale.In("zh-Hans").BlockDragHint()

func (v blockView) gutter(row mygo.Element, rowHovered *mygo.Signal[bool], gutter float32, foldable func() bool, motion *blockMotion, move func(int)) mygo.Element {
	b := v.b
	bRev := b.revision()
	blockLabel := func() string {
		bRev.Get()
		label := b.Text.String()
		if pic, ok := b.Content.(*Picture); ok && label == "" {
			label = pic.Alt
			if label == "" {
				label = pic.Source
			}
		}
		if label == "" {
			label = locale.Blocks()
		}
		return label
	}
	firstLine := float32(22)
	if h, ok := blockHeading(b.Content); ok {
		firstLine = headingStyle(h.Level).height
	} else if isCode(b.Content) {
		firstLine = 32
	}
	table, isTable := b.Content.(*Table)
	gripPos := func() (left, top float32) {
		if isTable {
			// editor/overlays.rs measures 44.5pt left and 29.5pt above the cells.
			// Our scroll reach and header bar occupy the first 26pt on each axis.
			return 26 - 44.5, 26 - 29.5 + table.captionOffset()
		}
		l := float32(-48)
		if foldable() {
			l -= 14
		}
		return l, (firstLine - 26) / 2
	}

	menu := mygo.NewSignal(false)
	// Suppress the popover when a grip press turned into a drag or Shift range select.
	mygo.Watch(menu.Get, func(open, _ bool) {
		if open && motion.swallow == b {
			menu.Set(false)
		}
	})

	showControls := func() bool {
		return rowHovered.Get() || row.FocusWithin() || menu.Get()
	}

	glyph, family := v.gripGlyph()
	var grip mygo.Element
	grip = ui.BlockHandle(glyph, "", ui.BlockHandleProps{
		OpenWhen:       menu.Get,
		GlyphColorWhen: func() s.Color { return theme.Color(v.theme().Colors.Chips[family].Ink) },
	}).Label(func() string {
		return locale.MoveBlock(blockLabel())
	}).AccessSelected(func() bool {
		return motion.isSelected(b)
	}).Style(
		s.Position(s.Absolute),
		s.Left(func() float32 {
			left, _ := gripPos()
			return gutter + left
		}),
		s.Top(func() float32 {
			_, top := gripPos()
			return top
		}),
		s.ZIndex(2),
		s.Cursor(func() s.CursorShape {
			if motion.isHeldHandle(b) {
				return s.CursorGrabbing
			}
			return s.CursorGrab
		}),
		s.ClipInset(func() s.Inset {
			if motion.isHeldHandle(b) {
				return s.Inset{Right: 42}
			}
			return s.Inset{}
		}),
		mygo.LiveOpacity(func() float32 {
			if !showControls() || motion.isHeld() || motion.isHeldHandle(b) {
				return 0
			}
			return 1
		}),
		mygo.LivePose(motion.gripPose(b)),
	)

	if kindForDrag(b) != dragGrid {
		grip.OnPointer(func(e mygo.PointerEvent) {
			motion.onGripPointer(b, grip, e)
		})
		grip.ObserveInput(func(e mygo.InputEvent) {
			motion.observeGrip(b, e)
		})
		grip.OnShortcut(mygo.Shift, mygo.KeyUp, func() {
			motion.extendSelection(b, -1)
		})
		grip.OnShortcut(mygo.Shift, mygo.KeyDown, func() {
			motion.extendSelection(b, 1)
		})
	}
	grip.OnShortcut(mygo.Alt, mygo.KeyUp, func() {
		move(-1)
	})
	grip.OnShortcut(mygo.Alt, mygo.KeyDown, func() {
		move(1)
	})

	ui.Tooltip(grip, locale.BlockDragHint(), ui.TooltipProps{Side: ui.TooltipAbove})

	if isTable {
		grip.OnClick(func() { menu.Set(!menu.Peek()) })
		grip.Children(func() {
			anchor := mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).IgnoreInput(true).AccessHidden(true)
			ui.MenuOn(anchor, menu, locale.TableOptions(), func() []ui.MenuItem {
				return append(table.layoutMenu(), ui.MenuItem{Kind: ui.MenuSeparator},
					ui.MenuItem{Icon: "chevron-up", Label: locale.MoveBlockUp(), OnSelect: func() { move(-1) }},
					ui.MenuItem{Icon: "chevron-down", Label: locale.MoveBlockDown(), OnSelect: func() { move(1) }})
			})
			anchor.TabStop(false)
		})
	} else {
		ui.Popover(menu, grip, func() {
			for i, name := range []string{locale.MoveBlockUp(), locale.MoveBlockDown()} {
				delta := 2*i - 1
				tool(name).OnClick(func() {
					move(delta)
					menu.Set(false)
				})
			}
		}, ui.PopoverProps{Width: 136, AriaLabel: locale.MoveBlockMenu()})
	}

	v.foldControl(gutter, firstLine, foldable, showControls, blockLabel, motion)
	return grip
}
func (v blockView) foldControl(gutter, firstLine float32, foldable, showControls func() bool, blockLabel func() string, motion *blockMotion) {
	b := v.b
	bRev := b.revision()
	mygo.Show(foldable, func() {
		isFolded := func() bool {
			bRev.Get()
			return b.Folded
		}
		actionLabel := func() string {
			if isFolded() {
				return locale.Expand()
			}
			return locale.Collapse()
		}
		// editor/render.rs fold_button rotates the 16pt triangle 90° in .2s.
		angle := mygo.AnimateTo(func() float32 {
			if isFolded() {
				return -90
			}
			return 0
		}, mygo.Animation{Duration: 200 * time.Millisecond, Ease: cubicOut})

		fold := mygo.ButtonBase().Style(
			s.Position(s.Absolute), s.Left(gutter-20), s.Top((firstLine-16)/2),
			s.Width(18), s.Height(16), s.PaddingStart(2), s.Cursor(s.CursorPointer),
			s.TextColor(func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }),
			s.Dynamic(func() s.Attr {
				ink := v.inkColor()
				return s.Of(
					s.Hover(s.TextColor(ink)),
					s.FocusVisible(s.TextColor(ink)),
				)
			}),
			mygo.LiveOpacity(func() float32 {
				if (!showControls() && !isFolded()) || (motion != nil && motion.isHeld()) {
					return 0
				}
				return 1
			}),
		).Label(func() string {
			return locale.FoldBlock(actionLabel(), blockLabel())
		}).Expanded(func() bool {
			return !isFolded()
		}).OnClick(func() {
			b.Folded = !b.Folded
			b.bump()
			v.bumpTree()
		})

		fold.Children(func() {
			icon.Glyph("triangle-down", 16, s.Color{}).Style(
				mygo.LivePose(mygo.AnimatedPose{Rotate: angle}),
			).AccessHidden(true)
		})
		ui.TooltipFunc(fold, actionLabel, ui.TooltipProps{Side: ui.TooltipAbove})
	})

}

// The sheet carries the original native subtree while its row stays in layout.
type motionRow struct {
	block                     *Block
	row, sheet, content, grip mygo.Element
	meta                      func() blockFlowMeta
}
