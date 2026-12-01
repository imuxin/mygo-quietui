package ui

import (
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

// ScrollAreaProps describes the surface containing a vertical scroll area.
// Radius keeps the thumb on the straight part of the edge. Padding is the
// content's inset on all sides. The thumb reserves additional room on overflow.
type ScrollAreaProps struct {
	Radius, Padding float32
	AriaLabel       string
}

// ScrollArea builds a native vertical scroll container. Give the returned
// element a height or Grow it in a bounded parent. A nil state keeps the offset
// with this instance. A supplied state can also scroll the area programmatically.
func ScrollArea(c *mygo.Context, state *mygo.ScrollState, body func(), props ...ScrollAreaProps) mygo.Element {
	area := mygo.Scroll(c)
	if !area.Valid() {
		return area
	}
	p := controlOption(props)
	area.Padding(p.Padding).Radius(p.Radius).Label(p.AriaLabel).Children(body)
	quietScrollbar(c, area, state, theme.Current(c), p.Radius, p.Padding)
	return area
}

const (
	scrollThumbWidth = 7
	scrollTrackWidth = 10
	scrollSideInset  = 1
	scrollClearance  = 4
)

type scrollbarKey struct{}
type scrollOffsetKey struct{}

type scrollThumb struct {
	observed, over, held bool
	offset, grip         float32
	lingerUntil, painted time.Time
	opacity              float32
	bar, grabbed         mygo.Scrollbar
}

// quietScrollbar shares the same geometry and fade with native menu panels.
// It returns the extra width taken by the thumb. Absolute children of a native
// scroller stay in its viewport, so the rail also stays put during a drag.
func quietScrollbar(c *mygo.Context, area mygo.Element, offset *mygo.ScrollState, t *token.Theme, radius, rightInset float32) float32 {
	if offset == nil {
		offset = mygo.Local(area, scrollOffsetKey{}, func() mygo.ScrollState { return mygo.ScrollState{} })
	}
	area.TrackScroll(offset).Scrollbars(false)
	overflow := offset.MaxY > 1
	// TrackScroll publishes the extent during layout. A content/size change
	// can add or remove the gutter while the pointer is completely still.
	area.DrawOver(func(_ *mygo.Painter, _ mygo.Rect) {
		if (offset.MaxY > 1) != overflow {
			c.Invalidate()
		}
	})
	if !overflow {
		return 0
	}
	extra := max(0, scrollSideInset+scrollThumbWidth+scrollClearance-rightInset)
	area.PaddingEnd(rightInset + extra)
	ends := max(radius, 0) + 1
	area.Children(func() {
		rail := mygo.Box(c.Key(scrollbarKey{})).Absolute().Right(0).Top(ends).Bottom(ends).Width(scrollTrackWidth).
			ZIndex(1).Role(mygo.RoleNone).AccessHidden(true).KeepFocus().Cursor(mygo.CursorDefault)
		s := mygo.Local(rail, scrollbarKey{}, func() scrollThumb { return scrollThumb{} })
		now := c.Now()
		over := area.Hovered()
		if s.over && !over || s.observed && (offset.Y-s.offset >= .5 || s.offset-offset.Y >= .5) {
			s.lingerUntil = now.Add(t.Motion.ScrollHold)
		}
		s.observed, s.over, s.offset = true, over, offset.Y
		show := float32(0)
		if over || s.held || now.Before(s.lingerUntil) {
			show = 1
			if !over && !s.held {
				remaining := s.lingerUntil.Sub(now)
				// Sample the last visible frame before the hold ends, even in an idle window.
				const frame = 16 * time.Millisecond // design/scroll.rs wake interval
				if remaining > frame {
					remaining -= frame
				}
				c.After(remaining)
			}
		}
		fade := mygo.Animation{Duration: t.Motion.ScrollFade, Ease: mygo.Linear, NonMotion: true}
		opacity := s.fade(c, show, t.Motion.ScrollFade)
		_, py, _ := rail.PointerPosition()
		start, length := s.bar.Thumb()
		tone := float32(0)
		if s.held {
			tone = 1
		} else if rail.Hovered() && py >= start && py < start+length {
			tone = .5
		}
		tone = rail.AnimateTo("tone", tone, fade)
		rest, held := t.Colors.ScrollThumb, t.Colors.ScrollThumbHeld
		ink := theme.Color(rest.WithAlpha(1)).Mix(theme.Color(held.WithAlpha(1)), tone).
			Alpha(rest.A + (held.A-rest.A)*tone)
		rail.Draw(func(p *mygo.Painter, r mygo.Rect) {
			view := r.H + 2*ends
			s.bar = mygo.Scrollbar{Box: mygo.Rect{H: r.H}, View: view, Content: view + offset.MaxY, Offset: offset.Y,
				Style: mygo.ScrollbarStyle{Flush: true, MinLength: 24}}
			bar := s.bar
			if s.held && offset.MaxY > 0 {
				bar = s.grabbed
				bar.Offset = offset.Y / offset.MaxY * (bar.Content - bar.View)
			}
			y, h := bar.Thumb()
			p.Fill(mygo.Rect{X: r.X + r.W - scrollSideInset - scrollThumbWidth, Y: r.Y + y, W: scrollThumbWidth, H: h}, ink.Alpha(opacity), scrollThumbWidth/2.0)
		})
		rail.HandleInput(func(ev mygo.InputEvent) bool { return s.input(ev, offset, t.Motion.ScrollHold) })
	})
	return extra
}

// Quiet's fade steps by time since the preceding paint, including the first
// paint whose target changes. A partially visible thumb can reverse immediately.
func (s *scrollThumb) fade(c *mygo.Context, target float32, duration time.Duration) float32 {
	now := c.Now()
	switch {
	case duration <= 0 || c.Instant():
		s.opacity = target
	case !s.painted.IsZero():
		step := float32(now.Sub(s.painted).Seconds()) / float32(duration.Seconds())
		if target > s.opacity {
			s.opacity = min(target, s.opacity+step)
		} else {
			s.opacity = max(target, s.opacity-step)
		}
	}
	s.painted = now
	if s.opacity != target {
		c.AnimationFrame()
	}
	return s.opacity
}

func (s *scrollThumb) input(ev mygo.InputEvent, offset *mygo.ScrollState, hold time.Duration) bool {
	switch ev.Kind {
	case mygo.InputPointerDown:
		if ev.Button != 0 || !s.bar.Scrolls() {
			return false
		}
		s.grabbed, s.held = s.bar, true
		y, h := s.bar.Thumb()
		s.grip = ev.Y - y
		if s.grip < 0 || s.grip > h {
			s.grip = h / 2
		}
	case mygo.InputPointerMove:
		if !s.held {
			return false
		}
	case mygo.InputPointerUp:
		if !s.held || ev.Button != 0 {
			return false
		}
		s.held, s.lingerUntil = false, ev.Time.Add(hold)
		return true
	default:
		return false
	}
	// Keep the grab's thumb length even if rows change while held. Either end
	// still maps to the current content's actual extent.
	offset.Y = s.grabbed.OffsetAt(ev.Y-s.grip) / (s.grabbed.Content - s.grabbed.View) * offset.MaxY
	return true
}
