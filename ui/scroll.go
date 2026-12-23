package ui

import (
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

// ScrollAreaProps describes the surface containing a vertical scroll area.
// Radius keeps the thumb on the straight part of the edge. Padding is the
// content's inset on all sides. The thumb reserves additional room on overflow.
type ScrollAreaProps struct {
	// ContainScroll keeps the wheel inside a nested list at its limits.
	// A list that fits does not intercept its parent's scroll.
	ContainScroll   bool
	Radius, Padding float32
	RadiusWhen      func() float32
	PaddingWhen     func() float32
	AriaLabel       string
}

// ScrollArea builds a native vertical scroll container. Give the returned
// element a height or Grow it in a bounded parent. A nil state keeps the offset
// with this instance. A supplied state can also scroll the area programmatically.
func ScrollArea(state *mygo.ScrollState, body func(), props ...ScrollAreaProps) mygo.Element {
	area := mygo.ScrollView()
	if !area.Valid() {
		return area
	}
	p := controlOption(props)
	if p.ContainScroll {
		if state == nil {
			state = mygo.NewScrollState()
		}
		area.OnScroll(func(ev mygo.ScrollEvent) bool {
			// Let MyGo handle the motion. Only consume outward deltas at
			// an edge, before they can scroll the surrounding form.
			height := mygo.Untrack(state.MaxY)
			if height <= 1 {
				return false
			}
			y := mygo.Untrack(state.Y)
			return ev.DY < 0 && y <= 0 || ev.DY > 0 && y >= height
		})
	}
	radiusFn := func() float32 {
		if p.RadiusWhen != nil {
			return p.RadiusWhen()
		}
		return p.Radius
	}
	padFn := func() float32 {
		if p.PaddingWhen != nil {
			return p.PaddingWhen()
		}
		return p.Padding
	}
	area.Style(
		s.PaddingTop(padFn), s.PaddingBottom(padFn), s.PaddingStart(padFn),
		s.Radius(radiusFn),
	).Label(p.AriaLabel)
	if body != nil {
		area.Children(body)
	}
	curTheme := theme.Bound()
	quietScrollbarFunc(area, state, mygo.Untrack(curTheme), radiusFn, padFn)
	return area
}

const (
	scrollThumbWidth = 7
	scrollTrackWidth = 10
	scrollSideInset  = 1
	scrollClearance  = 4
)

type scrollThumb struct {
	observed, over, held bool
	offset, grip         float32
	lingerUntil, painted time.Time
	opacity              float32
	bar, grabbed         mygo.Scrollbar
	cancelHold           func()
	pointerOverThumb     bool
}

// quietScrollbar shares the same geometry and fade with native menu panels.
// It returns a reactive function giving the extra width taken by the thumb.
func quietScrollbar(area mygo.Element, offset *mygo.ScrollState, t *token.Theme, radius, rightInset float32) func() float32 {
	return quietScrollbarFunc(area, offset, t, func() float32 { return radius }, func() float32 { return rightInset })
}

func quietScrollbarFunc(area mygo.Element, offset *mygo.ScrollState, t *token.Theme, radius, rightInset func() float32) func() float32 {
	if offset == nil {
		offset = mygo.NewScrollState()
	}
	area.TrackScroll(offset).Scrollbars(false)
	overflow := mygo.NewMemo(func() bool { return offset.MaxY() > 1 })
	extra := func() float32 {
		if !overflow.Get() {
			return 0
		}
		return max(0, scrollSideInset+scrollThumbWidth+scrollClearance-rightInset())
	}
	area.Style(s.PaddingEnd(func() float32 { return rightInset() + extra() }))

	c := mygo.Current()
	getTheme := theme.Bound()
	areaHovered := mygo.NewSignal(false)
	area.OnHover(func(on bool) { areaHovered.Set(on) })

	areaSize := area.Size()
	ends := func() float32 { return max(radius(), 0) + 1 }
	area.Children(func() {
		mygo.Show(overflow, func() {
			rail := mygo.Box().Style(
				s.Position(s.Absolute), s.Right(0),
				s.Top(func() s.Length { return s.Px(ends() + offset.Y()) }),
				s.Height(func() s.Length { return s.Px(max(0, areaSize.Get().Height-2*ends())) }),
				s.Width(scrollTrackWidth), s.ZIndex(1), s.Cursor(s.CursorDefault),
			).Role(mygo.RoleNone).AccessHidden(true).KeepFocus()

			st := &scrollThumb{}
			toneTarget := mygo.NewSignal(float32(0))
			toneAnim := mygo.AnimateTo(toneTarget.Get, mygo.Animation{
				Duration:  t.Motion.ScrollFade,
				Ease:      mygo.Linear,
				NonMotion: true,
			})

			updateTone := func() {
				if st.held {
					toneTarget.Set(1)
				} else if st.pointerOverThumb {
					toneTarget.Set(0.5)
				} else {
					toneTarget.Set(0)
				}
			}

			var loop *mygo.FrameLoop
			scheduleHold := func(now time.Time) {
				if st.cancelHold != nil {
					st.cancelHold()
					st.cancelHold = nil
				}
				if !st.over && !st.held && now.Before(st.lingerUntil) {
					remaining := st.lingerUntil.Sub(now)
					const frame = 16 * time.Millisecond // design/scroll.rs wake interval
					if remaining > frame {
						remaining -= frame
					}
					st.cancelHold = c.After(remaining, func() {
						st.cancelHold = nil
						if loop != nil {
							loop.Start()
						}
						rail.Repaint()
					})
				}
			}

			stepOpacity := func(now time.Time) (done bool) {
				curTheme := mygo.Untrack(getTheme)
				show := float32(0)
				if st.over || st.held || now.Before(st.lingerUntil) {
					show = 1
					scheduleHold(now)
				}
				dur := curTheme.Motion.ScrollFade
				switch {
				case dur <= 0 || c.Instant():
					st.opacity = show
				case !st.painted.IsZero():
					step := float32(now.Sub(st.painted).Seconds()) / float32(dur.Seconds())
					if show > st.opacity {
						st.opacity = min(show, st.opacity+step)
					} else {
						st.opacity = max(show, st.opacity-step)
					}
				}
				st.painted = now
				return st.opacity == show
			}

			loop = mygo.OnFrame(func(f mygo.Frame) bool {
				done := stepOpacity(f.Now)
				rail.Repaint()
				return !done
			})
			mygo.OnCleanup(func() {
				if st.cancelHold != nil {
					st.cancelHold()
					st.cancelHold = nil
				}
			})

			var (
				restCol, heldCol      token.Color
				curTone               float32
				curY, curMaxY, curEnd float32
			)
			mygo.Effect(func() {
				curTheme := getTheme()
				restCol, heldCol = curTheme.Colors.ScrollThumb, curTheme.Colors.ScrollThumbHeld
				curTone = toneAnim.Get()
				curEnd = ends()
				over := areaHovered.Get()
				y := offset.Y()
				curMaxY = offset.MaxY()
				now := c.Now()
				if st.over && !over || st.observed && (y-st.offset >= 0.5 || st.offset-y >= 0.5) {
					st.lingerUntil = now.Add(curTheme.Motion.ScrollHold)
				}
				st.observed, st.over, st.offset = true, over, y
				curY = y
				if !stepOpacity(now) {
					loop.Start()
				}
				rail.Repaint()
			})

			rail.OnHover(func(on bool) {
				if !on {
					st.pointerOverThumb = false
					updateTone()
				}
			})

			rail.OnPointer(func(ev mygo.PointerEvent) {
				localY := ev.Y
				switch ev.Kind {
				case mygo.PointerMove:
					if st.held {
						maxY := mygo.Untrack(offset.MaxY)
						if st.grabbed.Content > st.grabbed.View && maxY > 0 {
							targetY := st.grabbed.OffsetAt(localY-st.grip) / (st.grabbed.Content - st.grabbed.View) * maxY
							offset.ScrollTo(mygo.Untrack(offset.X), max(0, min(maxY, targetY)))
						}
						return
					}
					start, length := st.bar.Thumb()
					overThumb := localY >= start && localY < start+length
					if overThumb != st.pointerOverThumb {
						st.pointerOverThumb = overThumb
						updateTone()
					}
				case mygo.PointerPress:
					if ev.Button != 0 || !st.bar.Scrolls() {
						return
					}
					st.grabbed, st.held = st.bar, true
					y, h := st.bar.Thumb()
					st.grip = localY - y
					if st.grip < 0 || st.grip > h {
						st.grip = h / 2
					}
					updateTone()
					maxY := mygo.Untrack(offset.MaxY)
					if st.grabbed.Content > st.grabbed.View && maxY > 0 {
						targetY := st.grabbed.OffsetAt(localY-st.grip) / (st.grabbed.Content - st.grabbed.View) * maxY
						offset.ScrollTo(mygo.Untrack(offset.X), max(0, min(maxY, targetY)))
					}
					if !stepOpacity(c.Now()) {
						loop.Start()
					}
					rail.Repaint()
				case mygo.PointerRelease:
					if !st.held || ev.Button != 0 {
						return
					}
					st.held = false
					now := c.Now()
					st.lingerUntil = now.Add(mygo.Untrack(getTheme).Motion.ScrollHold)
					updateTone()
					if !stepOpacity(now) {
						loop.Start()
					}
					rail.Repaint()
				}
			})

			rail.Draw(func(p *mygo.Painter, r mygo.Rect) {
				view := r.H + 2*curEnd
				st.bar = mygo.Scrollbar{
					Box:     mygo.Rect{H: r.H},
					View:    view,
					Content: view + curMaxY,
					Offset:  curY,
					Style:   mygo.ScrollbarStyle{Flush: true, MinLength: 24},
				}
				bar := st.bar
				if st.held && curMaxY > 0 {
					bar = st.grabbed
					bar.Offset = curY / curMaxY * (bar.Content - bar.View)
				}
				y, h := bar.Thumb()
				ink := theme.Color(restCol.WithAlpha(1)).MixOklab(theme.Color(heldCol.WithAlpha(1)), curTone).
					Alpha(restCol.A + (heldCol.A-restCol.A)*curTone)
				p.Fill(mygo.Rect{
					X: r.X + r.W - scrollSideInset - scrollThumbWidth,
					Y: r.Y + y,
					W: scrollThumbWidth,
					H: h,
				}, ink.Alpha(st.opacity), scrollThumbWidth/2.0)
			})
		})
	})
	return extra
}
