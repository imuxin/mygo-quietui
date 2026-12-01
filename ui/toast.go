package ui

import (
	"math"
	"slices"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

// ToastTone selects the leading glyph. Quiet uses foreground ink for all three.
type ToastTone uint8

const (
	ToastInfo ToastTone = iota
	ToastSuccess
	ToastError
)

// ToastID identifies a live toast in its window. Zero is absent.
type ToastID uint64

// ToastProps configures a notification. An action closes the toast and runs
// OnAction once. Duration defaults to four seconds, or six with an action. A
// negative duration keeps the toast until dismissal.
type ToastProps struct {
	Tone                ToastTone
	Description, Action string
	OnAction            func()
	CloseButton         bool
	CloseLabel          string
	Duration            time.Duration
}

func (p ToastProps) lifetime() time.Duration {
	if p.Duration != 0 {
		return p.Duration
	}
	if p.Action != "" {
		return 6 * time.Second
	}
	return 4 * time.Second
}

const (
	toastShown = 3
	toastKept  = 10
	toastPeek  = 10
	toastInset = 9
)

type liveToast struct {
	id    ToastID
	title string
	props ToastProps
	// remaining is the lifetime when the clock last started, or the time
	// left while paused. A negative lifetime is persistent until dismissed.
	remaining time.Duration
	since     time.Time
	closing   bool
}

func (l *liveToast) left(now time.Time) time.Duration {
	if l.remaining < 0 || l.since.IsZero() {
		return l.remaining
	}
	return max(0, l.remaining-now.Sub(l.since))
}

// Rust's Duration::as_secs_f32 converts whole and fractional seconds separately.
func toastSeconds(d time.Duration) float32 {
	return float32(d/time.Second) + float32(d%time.Second)/float32(time.Second)
}

func (l *liveToast) fadeOpacity(left, fade time.Duration) float32 {
	if l.props.Duration != 0 {
		return float32(left) / float32(fade)
	}
	// Clock::opacity subtracts elapsed f32 seconds from the 4s or 6s life.
	// Casting the remaining nanoseconds instead changes a painted channel
	// at intermediate frames. Custom lifetimes keep their duration precision.
	life := l.props.lifetime()
	return (toastSeconds(life) - toastSeconds(life-left)) / toastSeconds(fade)
}

func (l *liveToast) close(now time.Time, fade time.Duration) {
	if l.closing {
		return
	}
	remaining := l.left(now)
	fade = max(0, fade)
	if l.props.Duration == 0 {
		// Clock::close records the elapsed time at which the fade starts.
		life := l.props.lifetime()
		ran := max(toastSeconds(life)-toastSeconds(fade), toastSeconds(life-remaining))
		remaining = life - time.Duration(math.RoundToEven(float64(ran)*float64(time.Second)))
	} else if remaining < 0 || remaining > fade {
		remaining = fade
	}
	l.remaining, l.since, l.closing = max(0, remaining), now, true
}

type toastStackKey struct{}

type toastStack struct {
	live []*liveToast // newest first, including cards waiting behind the visible three
	next ToastID
	over bool
	area mygo.Handle
}

func windowToasts(c *mygo.Context) *toastStack {
	return mygo.Local(c.Root(), toastStackKey{}, func() toastStack { return toastStack{} })
}

func (s *toastStack) expire(now time.Time) {
	s.live = slices.DeleteFunc(s.live, func(l *liveToast) bool { return l.left(now) == 0 })
	if len(s.live) == 0 {
		s.over = false
	}
}

func (s *toastStack) hover(now time.Time, over bool) {
	if over == s.over {
		return
	}
	s.over = over
	for _, l := range s.live {
		if l.closing {
			continue
		}
		if over {
			l.remaining, l.since = l.left(now), time.Time{}
		} else {
			l.since = now
		}
	}
}

// ShowToast puts title in front of the current window's stack. The same tone,
// title, description and action label renew the existing toast and its ID.
// Build Toaster once near the end of the window view to display notifications.
func ShowToast(c *mygo.Context, title string, props ...ToastProps) ToastID {
	if !c.Valid() || title == "" {
		return 0
	}
	s, p, now := windowToasts(c), controlOption(props), c.Now()
	s.expire(now)
	l := &liveToast{title: title, props: p, remaining: p.lifetime()}
	if !s.over {
		l.since = now
	}
	for i, old := range s.live {
		q := old.props
		if !old.closing && old.title == title && q.Tone == p.Tone && q.Description == p.Description && q.Action == p.Action {
			l.id = old.id
			s.live = slices.Delete(s.live, i, i+1)
			break
		}
	}
	if l.id == 0 {
		s.next++
		l.id = s.next
	}
	s.live = slices.Insert(s.live, 0, l)
	if len(s.live) > toastKept {
		s.live = slices.Delete(s.live, toastKept, len(s.live))
	}
	c.Announce(title)
	if p.Description != "" {
		c.Announce(p.Description)
	}
	c.AnimationFrame()
	return l.id
}

// DismissToast fades out id even while the stack is hovered. It returns true
// on the first dismissal of a live toast. IDs belong to the window that issued them.
func DismissToast(c *mygo.Context, id ToastID) bool {
	if !c.Valid() || id == 0 {
		return false
	}
	now := c.Now()
	for _, l := range windowToasts(c).live {
		if l.id == id && !l.closing && l.left(now) != 0 {
			l.close(now, theme.Current(c).Motion.ToastFade)
			c.AnimationFrame()
			return true
		}
	}
	return false
}

// Toaster shows up to three cards centered 32 points from the top of the
// window. Hovering anywhere on the stack, including a gap between cards,
// expands it and pauses every live clock. Escape dismisses the newest toast
// while focus is in the stack. The native overlay restores focus when it leaves.
func Toaster(c *mygo.Context) mygo.Element {
	if !c.Valid() {
		return mygo.Element{}
	}
	s, now := windowToasts(c), c.Now()
	if built := c.Resolve(s.area); built.Valid() {
		return built
	}
	s.expire(now)
	if len(s.live) == 0 {
		return mygo.Element{}
	}
	t := theme.Current(c)
	var area mygo.Element
	mygo.Overlay(c, func() {
		vw, _ := c.Size()
		width := min(356, max(0, vw-16))
		area = mygo.Column(c.Key(toastStackKey{})).Absolute().Left((vw - width) / 2).Top(32).Width(width).
			ZIndex(20).Focusable().FocusRing(false).Role(mygo.RoleGroup).Label("通知").Bind(&s.area)
		s.hover(now, area.Hovered())
		if area.Shortcut(0, mygo.KeyEscape) {
			for _, l := range s.live {
				if !l.closing {
					l.close(now, t.Motion.ToastFade)
					break
				}
			}
		}
		var shown [toastShown]*liveToast
		n := copy(shown[:], s.live)
		peek := float32(toastPeek * (n - 1))
		if s.over {
			area.Gap(14)
		} else {
			area.Padding(0, 0, peek, 0)
		}
		area.Children(func() {
			for i, l := range shown[:n] {
				card := mygo.Row(c.Key(l.id)).ZIndex(toastShown - i)
				theme.Surface(card, theme.Color(t.Colors.Popover), t.Geo.ToastRadius)
				theme.ApplyShadow(card, t.Shadows.Toast)
				// Retarget from the current position and velocity if the pointer
				// changes direction halfway through expansion or a toast is renewed.
				card.Transition(mygo.ElementTransition{Position: true, Size: true, Animation: &mygo.Snappy})
				left := l.left(now)
				if fade := t.Motion.ToastFade; fade > 0 && left >= 0 && left < fade {
					card.Opacity(l.fadeOpacity(left, fade))
				}
				if i > 0 && !s.over {
					dy, dx := float32(toastPeek*i), float32(toastInset*i)
					card.Absolute().Top(dy).Bottom(peek - dy).Left(dx).Right(dx).IgnoreInput(true).AccessHidden(true)
					continue
				}
				l.card(c, card, t)
			}
		})
	})
	// Hidden toasts keep their own deadline. Only a visible fading card needs
	// successive frames. Closing cards keep running when the pointer comes back.
	for i, l := range s.live {
		left := l.left(now)
		if left < 0 || l.since.IsZero() {
			continue
		}
		wait := left
		if i < toastShown {
			if left > t.Motion.ToastFade {
				wait -= t.Motion.ToastFade
			} else {
				c.AnimationFrame()
			}
		}
		c.After(wait)
	}
	return area
}

func (l *liveToast) card(c *mygo.Context, card mygo.Element, t *token.Theme) {
	ink := theme.Color(t.Colors.Foreground)
	mark := icon.Name("info")
	switch l.props.Tone {
	case ToastSuccess:
		mark = "circle-check"
	case ToastError:
		mark = "octagon-x"
	}
	card.FillWidth().Shrink(0).AlignItems(mygo.Center).Gap(6).Padding(16).TextColor(ink).
		Role(mygo.RoleStatus).Label(l.title).Description(l.props.Description)
	card.Children(func() {
		icon.Glyph(c, mark, 16, ink).Shrink(0).AccessHidden(true)
		mygo.Column(c).Grow(1).MinWidth(0).Gap(2).FontSize(13).FixedLineHeight(20).Children(func() {
			mygo.Text(c, l.title).MaxLines(3)
			if l.props.Description != "" {
				mygo.Text(c, l.props.Description).MaxLines(3).TextColor(theme.Color(t.Colors.MutedForeground))
			}
		})
		if l.props.Action != "" {
			action := Button(c, l.props.Action, ButtonProps{Size: SizeXS, Disabled: l.closing}).AlignSelf(mygo.Center).MaxWidthPercent(45)
			if action.Clicked() && DismissToast(c, l.id) && l.props.OnAction != nil {
				l.props.OnAction()
			}
		}
		if l.props.CloseButton {
			close := mygo.ButtonBase(c).Absolute().Top(-6).Left(-6).Size(20, 20).Label(controlName(l.props.CloseLabel, "关闭通知")).
				Disabled(l.closing).DimDisabled(false).Cursor(mygo.CursorPointer)
			fill := t.Colors.Popover
			if close.Hovered() {
				fill = t.Colors.Muted
			}
			theme.Surface(close, theme.Color(fill), 10).Border(1, theme.Color(t.Colors.Border))
			controlFocus(close, t)
			close.Children(func() { icon.Glyph(c, "x", 12, ink).AccessHidden(true) })
			if close.Clicked() {
				DismissToast(c, l.id)
			}
		}
	})
}
