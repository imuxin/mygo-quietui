package ui

import (
	"math"
	"runtime"
	"slices"
	"sync"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui/locale"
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

type toastStack struct {
	live    []*liveToast // newest first, including cards waiting behind the visible three
	next    ToastID
	over    bool
	mounted bool
	rev     *mygo.Signal[uint64]
	tick    *mygo.Signal[uint64]
	shown   *mygo.Signal[[]*liveToast]
	overSig *mygo.Signal[bool]
	loop    *mygo.FrameLoop
	cancels []func()
}

var (
	toastStacksMu sync.Mutex
	toastStacks   = make(map[weak.Pointer[mygo.Context]]*toastStack)
)

func windowToasts(c *mygo.Context) *toastStack {
	key := weak.Make(c)
	toastStacksMu.Lock()
	defer toastStacksMu.Unlock()
	st := toastStacks[key]
	if st == nil {
		st = mygo.Untrack(func() *toastStack {
			return &toastStack{
				rev:     mygo.NewSignal[uint64](0),
				tick:    mygo.NewSignal[uint64](0),
				shown:   mygo.NewSignalFunc([]*liveToast(nil), nil),
				overSig: mygo.NewSignal(false),
			}
		})
		toastStacks[key] = st
		runtime.AddCleanup(c, func(k weak.Pointer[mygo.Context]) {
			toastStacksMu.Lock()
			delete(toastStacks, k)
			toastStacksMu.Unlock()
		}, key)
	}
	return st
}

func (st *toastStack) clearTimers() {
	for _, cancel := range st.cancels {
		cancel()
	}
	st.cancels = st.cancels[:0]
}

func (st *toastStack) expire(now time.Time) bool {
	before := len(st.live)
	st.live = slices.DeleteFunc(st.live, func(l *liveToast) bool { return l.left(now) == 0 })
	if len(st.live) == 0 {
		st.over = false
		st.overSig.Set(false)
	}
	return len(st.live) != before
}

func (st *toastStack) publish(c *mygo.Context, now time.Time) {
	st.expire(now)
	n := min(toastShown, len(st.live))
	vis := make([]*liveToast, n)
	copy(vis, st.live[:n])
	st.shown.Set(vis)
	st.rev.Set(st.rev.Peek() + 1)
	st.schedule(c, now)
}

func (st *toastStack) schedule(c *mygo.Context, now time.Time) {
	st.clearTimers()
	fade := mygo.Untrack(theme.Current).Motion.ToastFade
	needFrames := false
	for i, l := range st.live {
		left := l.left(now)
		if left < 0 || l.since.IsZero() {
			continue
		}
		wait := left
		if i < toastShown {
			if left > fade {
				wait -= fade
			} else {
				needFrames = true
			}
		}
		if wait > 0 {
			st.cancels = append(st.cancels, c.After(wait, func() {
				st.publish(c, c.Now())
			}))
		}
	}
	if needFrames && st.loop != nil {
		st.loop.Start()
	}
}

func (st *toastStack) setHover(c *mygo.Context, now time.Time, over bool) {
	if over == st.over {
		return
	}
	st.over = over
	st.overSig.Set(over)
	for _, l := range st.live {
		if l.closing {
			continue
		}
		if over {
			l.remaining, l.since = l.left(now), time.Time{}
		} else {
			l.since = now
		}
	}
	st.publish(c, now)
}

// ShowToast puts title in front of the current window's stack. The same tone,
// title, description and action label renew the existing toast and its ID.
// Build Toaster once near the end of the window view to display notifications.
func ShowToast(title string, props ...ToastProps) ToastID {
	if title == "" {
		return 0
	}
	c := mygo.Current()
	st, p, now := windowToasts(c), controlOption(props), c.Now()
	st.expire(now)
	l := &liveToast{title: title, props: p, remaining: p.lifetime()}
	if !st.over {
		l.since = now
	}
	for i, old := range st.live {
		q := old.props
		if !old.closing && old.title == title && q.Tone == p.Tone && q.Description == p.Description && q.Action == p.Action {
			l.id = old.id
			st.live = slices.Delete(st.live, i, i+1)
			break
		}
	}
	if l.id == 0 {
		st.next++
		l.id = st.next
	}
	st.live = slices.Insert(st.live, 0, l)
	if len(st.live) > toastKept {
		st.live = slices.Delete(st.live, toastKept, len(st.live))
	}
	c.Announce(title)
	if p.Description != "" {
		c.Announce(p.Description)
	}
	st.publish(c, now)
	return l.id
}

// DismissToast fades out id even while the stack is hovered. It returns true
// on the first dismissal of a live toast. IDs belong to the window that issued them.
func DismissToast(id ToastID) bool {
	if id == 0 {
		return false
	}
	c := mygo.Current()
	st := windowToasts(c)
	now := c.Now()
	for _, l := range st.live {
		if l.id == id && !l.closing && l.left(now) != 0 {
			l.close(now, mygo.Untrack(theme.Current).Motion.ToastFade)
			st.publish(c, now)
			return true
		}
	}
	return false
}

// Toaster shows up to three cards centered 32 points from the top of the
// window. Hovering anywhere on the stack, including a gap between cards,
// expands it and pauses every live clock. Escape dismisses the newest toast
// while focus is in the stack. The native overlay restores focus when it leaves.
func Toaster() {
	c := mygo.Current()
	curTheme := theme.Bound()
	st := windowToasts(c)
	if st.mounted {
		return
	}
	st.mounted = true
	mygo.OnCleanup(func() {
		st.mounted = false
		st.clearTimers()
		st.loop = nil
	})

	st.loop = mygo.OnFrame(func(f mygo.Frame) bool {
		if st.expire(f.Now) {
			st.publish(c, f.Now)
		} else {
			st.tick.Set(st.tick.Peek() + 1)
		}
		fade := mygo.Untrack(curTheme).Motion.ToastFade
		for i, l := range st.live {
			if i >= toastShown {
				break
			}
			left := l.left(f.Now)
			if left >= 0 && !l.since.IsZero() && left <= fade {
				return true
			}
		}
		return false
	})
	st.schedule(c, c.Now())
	if len(st.live) == 0 {
		st.loop.Stop()
	}

	winSize := c.Size()
	mygo.Show(func() bool { return len(st.shown.Get()) > 0 }, func() {
		mygo.Overlay(func() {
			area := mygo.Column().Style(
				s.Position(s.Absolute),
				s.Top(32),
				s.ZIndex(20),
				s.Dynamic(func() s.Attr {
					vw := winSize.Get().Width
					width := min(356, max(0, vw-16))
					n := len(st.shown.Get())
					peek := float32(toastPeek * max(0, n-1))
					attrs := []s.Attr{s.Left((vw - width) / 2), s.Width(width)}
					if st.overSig.Get() {
						attrs = append(attrs, s.Gap(14), s.Padding(0))
					} else {
						attrs = append(attrs, s.Gap(0), s.Padding(0, 0, peek, 0))
					}
					return s.Of(attrs...)
				}),
			).Focusable().FocusRing(false).Role(mygo.RoleGroup).Label(locale.Notification())

			area.OnHover(func(on bool) {
				st.setHover(c, c.Now(), on)
			})
			area.OnKey(func(k mygo.KeyEvent) bool {
				if k.Mods != 0 || k.Key != mygo.KeyEscape {
					return false
				}
				now := c.Now()
				for _, l := range st.live {
					if !l.closing {
						l.close(now, mygo.Untrack(curTheme).Motion.ToastFade)
						st.publish(c, now)
						return true
					}
				}
				return false
			})

			area.Children(func() {
				mygo.For(st.shown, func(l *liveToast) ToastID { return l.id }, func(l *liveToast) {
					indexOf := func() int {
						list := st.shown.Get()
						for i, item := range list {
							if item.id == l.id {
								return i
							}
						}
						return 0
					}
					card := mygo.Row().Style(
						mygo.Animate(&mygo.Transition{Position: true, Size: true, Animation: mygo.Snappy}),
						mygo.LiveOpacity(func() float32 {
							_ = st.rev.Get()
							_ = st.tick.Get()
							left := l.left(c.Now())
							if fade := curTheme().Motion.ToastFade; fade > 0 && left >= 0 && left < fade {
								return l.fadeOpacity(left, fade)
							}
							return 1
						}),
						s.Dynamic(func() s.Attr {
							_ = st.rev.Get()
							t := curTheme()
							list := st.shown.Get()
							idx := indexOf()
							over := st.overSig.Get()
							peek := float32(toastPeek * max(0, len(list)-1))
							attrs := []s.Attr{
								s.ZIndex(toastShown - idx),
								theme.ShadowAttr(t.Shadows.Toast),
							}
							if idx > 0 && !over {
								dy, dx := float32(toastPeek*idx), float32(toastInset*idx)
								attrs = append(attrs,
									s.Position(s.Absolute),
									s.Top(dy), s.Bottom(peek-dy), s.Left(dx), s.Right(dx),
								)
							} else {
								attrs = append(attrs, s.Position(s.Relative))
							}
							return s.Of(attrs...)
						}),
					)
					theme.SurfaceFunc(card,
						func() s.Color { return theme.Color(curTheme().Colors.Popover) },
						func() float32 { return curTheme().Geo.ToastRadius },
					)
					collapsedBack := func() bool { return indexOf() > 0 && !st.overSig.Get() }
					card.IgnoreInput(collapsedBack).AccessHidden(collapsedBack)
					mygo.Show(func() bool { return !collapsedBack() }, func() {
						l.card(card, st, curTheme)
					})
				})
			})
		})
	})
}

func (l *liveToast) card(card mygo.Element, st *toastStack, curTheme func() *token.Theme) {
	mark := icon.Name("info")
	switch l.props.Tone {
	case ToastSuccess:
		mark = "circle-check"
	case ToastError:
		mark = "octagon-x"
	}
	inkFn := func() s.Color { return theme.Color(curTheme().Colors.Foreground) }
	card.Style(
		s.Width(s.Fill), s.NoShrink(true), s.Align(s.Center), s.Gap(6), s.Padding(16),
		s.TextColor(inkFn),
	).Role(mygo.RoleStatus).Label(l.title).Description(l.props.Description)

	isClosing := func() bool {
		_ = st.rev.Get()
		return l.closing
	}

	card.Children(func() {
		icon.Glyph(mark, 16, s.Color{}).Style(s.NoShrink(true)).AccessHidden(true)
		mygo.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2), s.FontSize(13), s.FixedLineHeight(20)).Children(func() {
			mygo.Text(l.title).Style(s.MaxLines(3))
			if l.props.Description != "" {
				mygo.Text(l.props.Description).Style(
					s.MaxLines(3),
					s.TextColor(func() s.Color { return theme.Color(curTheme().Colors.MutedForeground) }),
				)
			}
		})
		if l.props.Action != "" {
			Button(l.props.Action, ButtonProps{
				Size:         SizeXS,
				DisabledWhen: isClosing,
			}).Style(s.AlignSelf(s.Center), s.MaxWidth(s.Percent(45))).OnClick(func() {
				if DismissToast(l.id) && l.props.OnAction != nil {
					l.props.OnAction()
				}
			})
		}
		if l.props.CloseButton {
			closeBtn := mygo.ButtonBase().Style(
				s.Position(s.Absolute), s.Top(-6), s.Left(-6),
				s.Width(20), s.Height(20), s.Align(s.Center), s.Justify(s.Center),
				s.BorderWidth(1),
				s.BorderColor(func() s.Color { return theme.Color(curTheme().Colors.Border) }),
				s.Cursor(s.CursorPointer),
			).Label(controlName(l.props.CloseLabel, locale.DismissNotification())).
				Disabled(isClosing).DimDisabled(false).
				OnClick(func() { DismissToast(l.id) })
			theme.SurfaceHoverFunc(closeBtn,
				func() s.Color { return theme.Color(curTheme().Colors.Popover) },
				func() s.Color { return theme.Color(curTheme().Colors.Muted) },
				func() float32 { return 10 },
			)
			controlFocus(closeBtn, false)
			closeBtn.Children(func() {
				icon.Glyph("x", 12, s.Color{}).AccessHidden(true)
			})
		}
	})
}
