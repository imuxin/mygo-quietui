package database

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// One coordinate system for the last record, the append button, both
// pinned edges and the native scroll thumbs. The append line consumes
// scrollable space but never acquires a record index or a selection.
func (g *gridView) sheetViewport(table *mygo.TableElement[sheetRow, string], host mygo.Element) {
	size := host.Size()
	vertical := mygo.NewScrollState()
	if !g.props.Standalone && !g.full.Peek() {
		if g.inlineScroll == nil {
			g.inlineScroll = vertical
		} else {
			vertical = g.inlineScroll
		}
	}
	horizontal := mygo.NewScrollState()
	table.Rows.TrackScroll(vertical)
	if key := g.s.pendingField; key != "" {
		g.s.pendingField = ""
		// Reveal the right edge through the virtual list. Its header and body
		// then move together, even if the new field had no visible cells yet.
		table.Rows.Children(func() {
			offset := float32(numberWidth)
			fields := g.visibleFields()
			for i, f := range fields {
				w := g.view().Widths[f.key()]
				if w <= 0 {
					w = defaultFieldWidth(i)
				}
				offset += max(60, w)
				if f.key() == key {
					if i == len(fields)-1 {
						offset += addFieldWidth
					}
					break
				}
			}
			pending := mygo.NewSignal(true)
			mygo.Show(pending, func() {
				edge := mygo.Box().Style(s.Position(s.Absolute), s.Left(offset-1), s.Top(0), s.Width(1), s.Height(1)).IgnoreInput(true).AccessHidden(true)

				mygo.AfterFrame(func() {
					if edge.Valid() && table.Bounds().W > 0 {
						pending.Set(false)
						edge.ScrollIntoView(mygo.ScrollIntoViewOptions{NearestContainer: true})
					}
				})
			})
		})
	}
	header := func() float32 { return g.theme().Geo.TableHeader }
	records := g.contentHeight
	room := mygo.NewMemo(func() float32 {
		frame := size.Get()
		width := frame.Width
		if header()+records()+addHeight > frame.Height {
			width -= scrollRoom
		}
		if g.columns.Get().total > width {
			return scrollRoom
		}
		return 0
	})
	scrollHeader := func() bool { g.t.viewVersion(); return g.viewTracked().ScrollHeader }
	shift := func() float32 {
		if !scrollHeader() {
			return 0
		}
		return min(header(), max(0, vertical.Y()))
	}

	// With a scrolling header the sheet grows upwards by exactly the space
	// added back to the row viewport. Its scroll range stays constant.
	table.Style(s.Background(g.headerColor), s.MarginTop(func() float32 { return -shift() }), s.Height(func() s.Length {
		if dy := shift(); dy > 0 {
			return s.Px(size.Get().Height + dy)
		}
		return s.Fill
	}), s.NoShrink(true))
	table.Rows.Style(s.Background(func() s.Color { return theme.Color(g.theme().Colors.Background) }), s.PaddingTop(shift), s.PaddingBottom(func() float32 { return addHeight + room.Get() }))
	// Paint into the built-in divider's existing, single point of space.
	// Leaving the palette alone also keeps field edges and rows at N200.
	line := mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(func() float32 { return header() - shift() - 1 }), s.Height(1),
		s.Background(func() s.Color { fill, rule := theme.DatabaseHeader(g.theme()); return theme.Color(rule).Over(fill) })).IgnoreInput(true)
	line.AccessHidden(true)
	tall := mygo.NewMemo(func() bool { return records()+addHeight+header()+room.Get() > size.Get().Height+.5 })
	g.scrollLanes(table, host, size, room, tall)
	// Attach the add-field button to the horizontal scroll itself. It covers
	// all trailing header space, including the native vertical bar allowance.
	tail := mygo.Box().Style(s.Position(s.Absolute), s.Left(func() float32 { return g.columns.Get().frozen }), s.Top(func() float32 { return -shift() }), s.Right(0), s.Height(func() float32 { return header() - 1 }), s.Overflow(s.Clip)).PassThrough(true)
	g.props.ReadOnly.Lock(tail)
	tail.TrackScroll(horizontal)
	table.Rows.ScrollWith(tail)
	tail.Children(func() {
		button := mygo.ButtonBase().Label(locale.AddField()).Style(s.Position(s.Absolute), s.Left(func() float32 { c := g.columns.Get(); return c.fields - c.frozen }), s.Top(0), s.Bottom(0), s.Width(func() float32 { return max(addFieldWidth, size.Get().Width-g.columns.Get().fields) }), s.Background(g.headerColor), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr { return s.Hover(s.Background(theme.Color(g.theme().Colors.Accent))) }))
		button.Children(func() { icon.Glyph("plus", 15, s.Palette.Text).AccessHidden(true) })
		button.OnClick(g.addTextField)
	})

	// Respect the actual viewport even when a group is collapsed or the
	// table is explicitly taller than its contents.
	first := func() float32 { return header() + records() - vertical.Y() }
	area := mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(func() float32 {
		if tall.Get() {
			return thumbTrack
		}
		return 0
	}), s.Top(func() float32 { return header() - shift() }), s.Bottom(room), s.Overflow(s.Clip), s.ZIndex(2)).PassThrough(true)
	g.props.ReadOnly.Lock(area)
	area.Children(func() {
		line := mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(func() float32 { return first() - header() + shift() }), s.Height(addHeight))
		line.Children(func() {
			// The final field divider ends at the foot of the append line.
			mygo.Box().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Width(1), s.Left(func() float32 { return g.columns.Get().fields - horizontal.X() - 1 }), s.Background(func() s.Color { return theme.Color(g.theme().Colors.Border) })).IgnoreInput(true)
			g.appendLine(g.rowsSig)
			line.OnScroll(func(ev mygo.ScrollEvent) bool { return ev.DY != 0 && table.Rows.ScrollBy(ev.DY) })
		})
	})
	// Clip the two shadows to their trailing sides so neither darkens the
	// pinned content. The vertical caster reaches through the bottom lane.
	mygo.Show(func() bool { return horizontal.X() > .5 }, func() {
		frozenShadow(false, func() float32 { return g.columns.Get().frozen })
	})
	mygo.Show(func() bool { return !scrollHeader() && vertical.Y() > .5 }, func() {
		frozenShadow(true, header)
	})
}

// Native scroll bars retain wheel, keyboard and drag behaviour. Inset the
// horizontal track past the frozen run, and reserve an opaque lane to keep
// cell ink off the track as partially visible rows scroll underneath.
func (g *gridView) scrollLanes(table *mygo.TableElement[sheetRow, string], host mygo.Element, size mygo.Reader[mygo.Size], room *mygo.Memo[float32], tall *mygo.Memo[bool]) {
	over := mygo.NewSignal(false)
	host.OnPointerMove(func(x, y float32) {
		r := host.Bounds()
		over.Set(y > r.H-thumbTrack || x > r.W-thumbTrack)
	}).OnHover(func(on bool) {
		if !on {
			over.Set(false)
		}
	})
	tone := mygo.AnimateTo(func() float32 {
		if over.Get() {
			return .5
		}
		return 0
	}, mygo.Animation{Duration: mygo.Untrack(g.theme).Motion.ScrollFade, Ease: mygo.Linear})
	table.KeepScrollbars(true)
	left := func() float32 { return g.columns.Get().frozen + 1 }
	right := func() float32 {
		if tall.Get() {
			return thumbTrack - 3
		}
		return g.theme().Geo.CardRadius + 1
	}
	mygo.Effect(func() {
		th := g.theme()
		w := size.Get().Width
		track := max(1, w-left()-right())
		ratio := track / (track + max(0, g.columns.Get().total-w))
		rest, held := theme.Color(th.Colors.ScrollThumb), theme.Color(th.Colors.ScrollThumbHeld)
		inset := right()
		if tall.Get() {
			inset = 0
		}
		table.ScrollbarStyle(mygo.ScrollbarStyle{TrackWidth: thumbTrack, ThumbWidth: 7, Radius: 3.5, Flush: true, MinLength: 24,
			Track: theme.Color(th.Colors.Background), MaxLengthRatio: ratio, Thumb: rest, Hover: rest.MixOklab(held, tone.Get()), Active: held})
		table.ScrollbarInsets(s.Pad(1, inset, 0, left()))
	})
	mygo.Show(func() bool { return room.Get() > 0 }, func() {
		// The thumb track itself covers the middle. Fill its two ends and
		// the air gap between the track and the last visible row.
		cover := func() mygo.Element {
			return mygo.Box().Style(s.Position(s.Absolute), s.ZIndex(2), s.Background(func() s.Color { return theme.Color(g.theme().Colors.Background) })).IgnoreInput(true).AccessHidden(true)
		}
		cover().Style(s.Bottom(thumbTrack), s.Height(scrollRoom-thumbTrack), s.Left(0), s.Right(0))
		cover().Style(s.Left(0), s.Bottom(0), s.Width(left), s.Height(thumbTrack))
		cover().Style(s.Right(0), s.Bottom(0), s.Width(right), s.Height(thumbTrack))
	})
}

func (g *gridView) headerColor() s.Color { fill, _ := theme.DatabaseHeader(g.theme()); return fill }

func frozenShadow(down bool, edge func() float32) {
	clip := mygo.Box().Style(s.Position(s.Absolute), s.ZIndex(4), s.Overflow(s.Clip)).IgnoreInput(true).AccessHidden(true)
	if down {
		clip.Style(s.Left(0), s.Right(0), s.Top(edge), s.Height(8))
	} else {
		clip.Style(s.Top(0), s.Bottom(0), s.Left(edge), s.Width(8))
	}
	clip.Children(func() {
		shadows := []s.BoxShadow{{Blur: 3}, {Blur: 2, Spread: -1}}
		for i := range shadows {
			shadows[i].Color = s.RGB(0, 0, 0).Alpha(.1)
			if down {
				shadows[i].Y = 1
			} else {
				shadows[i].X = 1
			}
		}
		caster := mygo.Box().Style(s.Position(s.Absolute), s.Shadow(shadows), s.Background(s.Palette.Background))
		if down {
			caster.Style(s.Left(0), s.Right(0), s.Top(-24), s.Height(24))
		} else {
			caster.Style(s.Top(0), s.Bottom(0), s.Left(-24), s.Width(24))
		}
	})
}
