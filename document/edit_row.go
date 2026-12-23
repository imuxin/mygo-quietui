package document

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// LineMetrics is shared by the editable and reading surfaces.
type LineMetrics struct {
	Size, Height, Before, After float32
	Weight                      int
}

func (o ReaderOptions) Metrics(kind string) LineMetrics {
	t := o.Typography
	if t.body == 0 {
		t = FeishuTypography()
	}
	if h, err := strconv.Atoi(strings.TrimPrefix(kind, "h")); strings.HasPrefix(kind, "h") && err == nil && h >= 1 && h <= 9 {
		m := t.headings[h-1]
		return LineMetrics{m.size, m.height, m.above, m.below, m.weight}
	}
	if kind == "title" {
		m := t.title
		if o.SmallTitle {
			return LineMetrics{24, 34, 0, 20, m.weight}
		}
		return LineMetrics{m.size, m.height, 0, 20, m.weight}
	}
	size, height, gap := t.body, t.line, t.gap
	if o.FontSize > 0 {
		size = o.FontSize
		height = size * t.line / t.body
	}
	if o.LineHeight > 0 {
		height = o.LineHeight
	}
	if o.Gap != 0 {
		gap = max(0, o.Gap)
	}
	switch kind {
	case "database":
		height = 40
		gap = 18
	case "table":
		gap = 18
	case "code", "html":
		height = 32
	case "divider":
		height = 24
	}
	return LineMetrics{size, height, gap, gap, 400}
}

// EditRow places controls in the reserved leading margin. Hidden controls are
// unmounted so tab navigation cannot accidentally enter a neighbouring grip.
type EditRow struct {
	ReadOnly                   ui.ReadOnly
	Spacing                    func() float32
	Kind, ID                   string
	Metrics                    LineMetrics
	Empty, Selected, Folded    func() bool
	ToggleFold                 func()
	Menu                       *InsertMenu
	Actions                    func() []ui.MenuItem
	Background                 func() s.Color
	Move                       func(int)
	Drag                       any
	Motion                     *EditMotion
	Block                      *Block
	Compact, Quote, HideHandle bool
	Narrow                     func() bool
	Depth                      int
	Indent                     int
}

func (p EditRow) View(draw func()) mygo.Element {
	cur := theme.Bound()
	dragging := mygo.NewSignal(false)
	hover, open := mygo.NewSignal(false), mygo.NewSignal(false)
	m, b := p.Motion, p.Block
	gutter := float32(58 + 25*p.Indent)
	if p.Compact {
		if p.Quote {
			gutter += 14
		}
	}
	active := func() bool {
		if p.HideHandle {
			return false
		}
		if m != nil && m.isHeld() {
			return m.isHeldHandle(b)
		}
		over := hover.Get()
		if m != nil {
			over = m.current.Is(b)
		}
		return dragging.Get() || open.Get() || over && !p.Menu.Open() && (p.Selected == nil || !p.Selected())
	}
	gap := func() float32 {
		if p.Spacing != nil {
			return p.Spacing()
		}
		return p.Metrics.Before
	}
	row := mygo.Column().Key(p.ID).Style(s.Width(s.Fill), s.MinWidth(0), s.MarginTop(func() float32 {
		v := gap()
		if m != nil {
			v += m.rowExtraGap(b)
		}
		return v
	}), s.PaddingStart(gutter))
	if m != nil {
		row.Style(s.Dynamic(func() s.Attr { return m.rowAttr(b) }))
	} else {
		row.Style(mygo.Animate(&mygo.Transition{Animation: mygo.Snappy, Position: true}))
	}
	if p.Compact {
		// Do not cover the parent emoji or steal the column seam. The narrow
		// hit area only extends across the gap when approached from its own text.
		row.Style(s.Width(s.Auto), s.AlignSelf(s.Stretch), s.Dynamic(func() s.Attr {
			margin := gutter - 25*float32(p.Indent)
			if p.HideHandle || p.Narrow != nil && p.Narrow() && !active() {
				margin = 0
			}
			return s.Of(s.PaddingStart(margin+25*float32(p.Indent)), s.MarginStart(-margin))
		}))
	}
	if m != nil && !p.HideHandle {
		row.OnHover(func(on bool) { m.hover(b, p.Depth, on) })
		mygo.OnCleanup(func() { delete(m.hovered, b) })
	} else {
		row.OnHover(hover.Set)
	}
	row.Children(func() {
		sheet := mygo.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Radius(5))
		if p.Background != nil {
			sheet.Style(s.Background(p.Background))
		} else if p.Kind != "table" {
			sheet.Style(s.When(open, s.Background(s.Palette.Selection)))
		}
		sheet.Children(func() {
			content := mygo.Column().Style(s.Width(s.Fill), s.MinWidth(0))
			if m != nil {
				part := &motionRow{block: b, row: row, sheet: sheet, content: content, meta: func() blockFlowMeta {
					return blockFlowMeta{gap: mygo.Untrack(gap), above: p.Metrics.Before, below: p.Metrics.After}
				}}
				m.registerRow(part)
				mygo.OnCleanup(func() { m.unregisterRow(part) })
				sheet.Style(s.Dynamic(func() s.Attr { return m.sheetAttr(b) }), mygo.LivePose(m.sheetPose(b))).IgnoreInput(func() bool { return m.sheetIgnoresInput(b) })
				content.Style(s.ClipInset(m.contentClip(b)))
			}
			content.Children(draw)
			if p.Selected != nil {
				content.Children(func() {
					mygo.Show(func() bool { return p.Selected() || (p.Kind == "table" || p.Background != nil) && open.Get() }, func() {
						mygo.Box().Style(s.Position(s.Absolute), s.Left(-2), s.Top(0), s.Bottom(0), s.Right(0), s.ZIndex(5), s.Radius(5), s.Background(func() s.Color { return theme.Color(cur().Colors.Selection) }), s.Dynamic(func() s.Attr {
							if p.Kind == "callout" || p.Kind == "divider" {
								return s.Of(s.BorderWidth(1), s.BorderColor(theme.Color(cur().Colors.Link)))
							}
							return s.Attr{}
						})).IgnoreInput(true)
					})
				})
			}
			p.Menu.Mount(content)
			if m != nil {
				m.drawSheetOverlays(b)
			}
		})
		mygo.Show(func() bool { return active() && !p.ReadOnly.Active() }, func() {
			theme.WithScope(cur, func() {
				mygo.DynamicOn(func() [2]bool { return [2]bool{p.Empty(), p.Narrow != nil && p.Narrow()} }, func(state [2]bool) {
					add, narrow := state[0], state[1]
					left, top := float32(10), (p.Metrics.Height-26)/2
					if add {
						left = 24
					}
					if p.ToggleFold != nil {
						left -= 14
					}
					if p.Kind == "table" {
						left, top = 13.5, 26-29.5
					}
					left += gutter - 58
					if p.Quote {
						left -= 14
					}
					if narrow {
						left = gutter - 22
						if p.ToggleFold != nil {
							left -= 18
						}
					}
					glyph := commandIcon(p.Kind)
					label := locale.BlockMenu()
					if add {
						glyph = ""
						label = locale.InsertContent()
					}
					trigger := ui.BlockHandle(glyph, label, ui.BlockHandleProps{Narrow: narrow, OpenWhen: open.Get, GlyphColorWhen: func() s.Color { return theme.Color(cur().Colors.Link) }}).Style(s.Position(s.Absolute), s.Left(left), s.Top(top), s.ZIndex(3))
					if b != nil {
						if t, ok := b.Content.(*Table); ok {
							trigger.Style(s.Top(func() float32 { return top + t.captionOffset() }))
						}
					}
					if add {
						trigger.Style(s.Cursor(s.CursorPointer)).OnClick(p.Menu.Add)
						return
					}
					if p.Move != nil {
						trigger.OnShortcut(mygo.Alt, mygo.KeyUp, func() { p.Move(-1) })
						trigger.OnShortcut(mygo.Alt, mygo.KeyDown, func() { p.Move(1) })
					}
					if m == nil {
						ui.MenuOn(trigger, open, label, p.Actions)
					}
					if m != nil {
						// MenuBase claims the press immediately. Anchor it separately so the
						// handle retains pointer capture until we know whether this was a click.
						trigger.Children(func() {
							anchor := mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).IgnoreInput(true).AccessHidden(true)
							ui.MenuOn(anchor, open, label, p.Actions)
							anchor.TabStop(false)
						})
						m.bindGrip(b, trigger, open)
					} else if p.Drag != nil {
						trigger.Drag(p.Drag).DragStartDistance(2).OnDragging(func(on bool) {
							dragging.Set(on)
							if on {
								open.Set(false)
							}
						}).Style(s.When(dragging, s.Cursor(s.CursorGrabbing)))
					}
				})
			})
		})
		if p.ToggleFold != nil {
			mygo.Show(func() bool { return active() || p.Folded() }, func() {
				btn := mygo.ButtonBase().Label(func() string {
					if p.Folded() {
						return locale.ExpandSection()
					}
					return locale.CollapseSection()
				}).Style(s.Position(s.Absolute), s.Left(gutter-20), s.Top((p.Metrics.Height-16)/2), s.Width(18), s.Height(16), s.Align(s.Center), s.Justify(s.Center), s.ZIndex(2), s.Cursor(s.CursorPointer))
				btn.Children(func() {
					mygo.Show(p.Folded, func() { icon.Glyph("chevron-right", 12, s.Palette.TextMuted) }, func() { icon.Glyph("chevron-down", 12, s.Palette.TextMuted) })
				})
				btn.OnClick(p.ToggleFold)
			})
		}
	})
	return row
}
