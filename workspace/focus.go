package workspace

import (
	"runtime"
	"time"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

// MotionOptions follows the window's frame clock and desktop motion preference
// by default. ReducedMotion also allows an individual preview to request less
// motion. Set At to a time on the same clock as the interaction to inspect a
// frame. In that case the caller advances the clock and requests redraws.
type MotionOptions struct {
	At            time.Time
	ReducedMotion bool
}

func (o MotionOptions) now() time.Time {
	if !o.At.IsZero() {
		return o.At
	}
	if c := mygo.Current(); c != nil {
		return c.Now()
	}
	return time.Time{}
}

func (o MotionOptions) reduced() bool {
	if o.ReducedMotion {
		return true
	}
	if c := mygo.Current(); c != nil {
		return c.Preferences().ReduceMotion
	}
	return false
}

// FocusState belongs to one document workspace. Its zero value shows the
// normal UI. Bind it to the document's stable container with Update (for
// example inside mygo.Show) and use its result to choose FocusHeader in place
// of the ordinary header and to omit the sidebar. The host keeps its existing
// sidebar/outline preferences, so leaving restores the layout it already owned.
// Call Leave on navigation away from the document.
type FocusState struct {
	activeSig, switchOnSig *mygo.Signal[bool]
	opacitySig             *mygo.Signal[float32]

	active, takeFocus bool
	enterAt           time.Time
	cancelEnter       func()
	boundScope        mygo.Element

	reveal        bool
	from, opacity float32
	since         time.Time
}

func (s *FocusState) ensure() {
	if s.activeSig == nil {
		s.activeSig = mygo.NewSignal(s.active)
		s.switchOnSig = mygo.NewSignal(s.active || !s.enterAt.IsZero())
		s.opacitySig = mygo.NewSignal(s.opacity)
	}
}

// Active reports whether the document is in focus mode.
func (s *FocusState) Active() bool {
	if s == nil {
		return false
	}
	s.ensure()
	return s.activeSig.Get()
}

// SwitchOn is the value for the menu's switch, including its entry animation.
func (s *FocusState) SwitchOn() bool {
	if s == nil {
		return false
	}
	s.ensure()
	return s.switchOnSig.Get()
}

// Enter opens focus mode immediately. A menu switch can use EnterFromSwitch.
func (s *FocusState) Enter() {
	s.enter(true)
}

func (s *FocusState) enter(takeFocus bool) {
	if s == nil || s.active {
		return
	}
	s.ensure()
	if s.cancelEnter != nil {
		s.cancelEnter()
		s.cancelEnter = nil
	}
	s.active = true
	s.takeFocus = takeFocus
	s.enterAt = time.Time{}
	s.reveal = false
	s.from = 0
	s.opacity = 0
	s.since = time.Time{}
	s.activeSig.Set(true)
	s.switchOnSig.Set(true)
	s.opacitySig.Set(0)
	if takeFocus && s.boundScope.Valid() {
		s.boundScope.Focus(mygo.FocusOptions{PreventScroll: true})
		s.takeFocus = false
	}
}

// EnterFromSwitch keeps the menu visible for the switch's slide (150 ms in
// Quiet). A timer completes the entry, including when the pointer has left.
func (s *FocusState) EnterFromSwitch() {
	c := mygo.Current()
	if s == nil || c == nil || s.active || !s.enterAt.IsZero() {
		return
	}
	s.ensure()
	delay := theme.Current().Motion.Switch
	if delay <= 0 {
		s.Enter()
		return
	}
	s.enterAt = c.Now().Add(delay)
	s.switchOnSig.Set(true)
	if s.cancelEnter != nil {
		s.cancelEnter()
	}
	s.cancelEnter = c.After(delay, func() {
		s.cancelEnter = nil
		if !s.enterAt.IsZero() && !s.active {
			s.Enter()
		}
	})
}

// Leave restores ordinary workspace chrome and cancels a pending switch.
func (s *FocusState) Leave() {
	if s == nil {
		return
	}
	s.ensure()
	if s.cancelEnter != nil {
		s.cancelEnter()
		s.cancelEnter = nil
	}
	s.active = false
	s.takeFocus = false
	s.enterAt = time.Time{}
	s.reveal = false
	s.from = 0
	s.opacity = 0
	s.since = time.Time{}
	s.activeSig.Set(false)
	s.switchOnSig.Set(false)
	s.opacitySig.Set(0)
}

// Update binds Escape and the platform's focus-mode shortcut within scope and
// reactively reports whether focus mode is active. Mount scope across both
// layouts so removing the switch or exit button leaves a keyboard target. A
// focused child or overlay gets first use of its keys.
func (s *FocusState) Update(scope mygo.Element) bool {
	c := mygo.Current()
	if s == nil || c == nil || !scope.Valid() {
		return false
	}
	s.ensure()
	if s.boundScope != scope {
		s.boundScope = scope
		scope.Focusable().TabStop(false)
		mods, key := mygo.Ctrl|mygo.Shift, mygo.KeyEnter
		if runtime.GOOS == "darwin" {
			mods, key = mygo.Super, mygo.KeyPeriod
		}
		scope.OnKey(func(ev mygo.KeyEvent) bool {
			if ev.Mods == mods && ev.Key == key {
				if ev.Repeat {
					return true
				}
				if s.active || !s.enterAt.IsZero() {
					s.Leave()
					return true
				}
				hadFocus := scope.FocusWithin()
				// A shortcut in the document keeps its caret there.
				s.enter(false)
				if hadFocus {
					// A shortcut can remove the focused menu trigger. Keep the
					// keys in its old scope when nothing took them.
					c.Post(func() {
						if s.active && scope.Valid() && !c.Root().FocusWithin() {
							scope.Focus(mygo.FocusOptions{PreventScroll: true})
						}
					})
				}
				return true
			}
			if s.active && ev.Mods == 0 && ev.Key == mygo.KeyEscape {
				s.Leave()
				return true
			}
			return false
		})
	}
	if s.active && s.takeFocus {
		scope.Focus(mygo.FocusOptions{PreventScroll: true})
		s.takeFocus = false
	}
	return s.activeSig.Get()
}

// HeaderOpacity returns the last built frame's control alpha. A host that
// draws window buttons can keep them in sync and remove their hits at zero.
func (s *FocusState) HeaderOpacity() float32 {
	if s == nil || !s.active {
		return 1
	}
	return s.opacity
}

// FocusHeaderProps optionally makes the strip a native window drag region.
// Its default layout also fits embedded previews and uses the Quiet spacing.
type FocusHeaderProps struct {
	WindowTitleBar bool
	Motion         MotionOptions
	// Hovered optionally supplies the strip's hover, including a host's native
	// caption controls or a recorded pointer trace. Nil uses MyGo hit testing.
	Hovered *bool
}

// FocusHeader draws the 48-point strip and its live exit button in an active
// workspace. It returns an absent element while the normal header is in use.
func FocusHeader(s *FocusState, props ...FocusHeaderProps) mygo.Element {
	c := mygo.Current()
	if c == nil || s == nil || !s.active {
		return mygo.Element{}
	}
	s.ensure()
	var opt FocusHeaderProps
	if len(props) > 0 {
		opt = props[0]
	}
	getTheme := theme.Bound()
	titleBar := c.TitleBar()
	attrs := []style.Attr{
		style.Width(style.Fill),
		style.NoShrink(true),
		style.Justify(style.End),
		style.Align(style.Center),
	}
	if opt.WindowTitleBar {
		attrs = append(attrs,
			style.Height(func() style.Length { return style.Px(max(48, titleBar.Get().Height)) }),
			style.PaddingEnd(func() float32 { return max(2*getTheme().Geo.Spacing, titleBar.Get().Right) }),
		)
	} else {
		attrs = append(attrs,
			style.Height(48),
			style.PaddingEnd(func() float32 { return 2 * getTheme().Geo.Spacing }),
		)
	}
	h := mygo.Row().Style(attrs...).Role(mygo.RoleGroup).Label("专注模式顶栏").KeepFocus()
	if opt.WindowTitleBar {
		h.DragWindow()
	}

	reduceMotion := opt.Motion.ReducedMotion
	if !reduceMotion {
		reduceMotion = mygo.Untrack(func() bool { return c.Preferences().ReduceMotion })
	}
	fadeDuration := func() time.Duration {
		if reduceMotion {
			return 0
		}
		return mygo.Untrack(getTheme).Motion.Hover
	}
	hovered := false
	isHovered := func() bool {
		if opt.Hovered != nil {
			return *opt.Hovered
		}
		return hovered
	}
	isRevealed := func() bool {
		return isHovered() || mygo.Untrack(h.FocusWithin)
	}

	var cancelWait func()
	clearWait := func() {
		if cancelWait != nil {
			cancelWait()
			cancelWait = nil
		}
	}
	advance := func(now time.Time, over bool) (duration time.Duration) {
		duration = fadeDuration()
		if over != s.reveal {
			s.from = s.alpha(now, duration)
			s.reveal, s.since = over, now
			if !over {
				s.since = now.Add(400 * time.Millisecond)
			}
		}
		s.opacity = s.alpha(now, duration)
		return duration
	}
	initNow := opt.Motion.now()
	initDur := advance(initNow, isRevealed())
	opacitySig := mygo.NewSignal(s.opacity)

	var loop *mygo.FrameLoop
	var step func(now time.Time, over bool) bool
	schedule := func(now time.Time, duration time.Duration) bool {
		if !opt.Motion.At.IsZero() {
			return false
		}
		if now.Before(s.since) {
			clearWait()
			wait := s.since.Sub(now)
			cancelWait = c.After(wait, func() {
				cancelWait = nil
				if step(opt.Motion.now(), isRevealed()) && loop != nil {
					loop.Start()
				}
			})
			return false
		}
		clearWait()
		return now.Before(s.since.Add(duration))
	}
	step = func(now time.Time, over bool) bool {
		duration := advance(now, over)
		opacitySig.Set(s.opacity)
		return schedule(now, duration)
	}

	loop = mygo.OnFrame(func(f mygo.Frame) bool {
		return step(f.Now, isRevealed())
	})
	if !schedule(initNow, initDur) {
		loop.Stop()
	}
	if !opt.Motion.ReducedMotion {
		firstPref := true
		mygo.Watch(func() bool { return c.Preferences().ReduceMotion }, func(reduced, _ bool) {
			reduceMotion = reduced
			if firstPref {
				firstPref = false
				return
			}
			if step(opt.Motion.now(), isRevealed()) {
				loop.Start()
			} else {
				loop.Stop()
			}
		})
	}
	if opt.Hovered == nil {
		h.OnHover(func(in bool) {
			hovered = in
			if step(opt.Motion.now(), isRevealed()) {
				loop.Start()
			} else {
				loop.Stop()
			}
		})
		firstFocus := true
		mygo.Watch(h.FocusWithin, func(_, _ bool) {
			if firstFocus {
				firstFocus = false
				return
			}
			if step(opt.Motion.now(), isRevealed()) {
				loop.Start()
			} else {
				loop.Stop()
			}
		})
	}
	mygo.OnCleanup(func() {
		clearWait()
		loop.Stop()
	})

	h.Children(func() {
		b := ui.Button("退出", ui.ButtonProps{
			Variant:   ui.ButtonGhost,
			Size:      ui.SizeSM,
			Icon:      "x",
			AriaLabel: "退出专注模式",
		}).Style(style.AlignSelf(style.Center), mygo.LiveOpacity(opacitySig)).OnClick(func() {
			s.Leave()
		})
		b.Tooltip("退出专注模式（Esc）")
	})
	return h
}

func (s *FocusState) alpha(now time.Time, fade time.Duration) float32 {
	if now.Before(s.since) {
		return s.from
	}
	target := float32(0)
	if s.reveal {
		target = 1
	}
	if fade <= 0 || !now.Before(s.since.Add(fade)) {
		return target
	}
	left := 1 - float32(now.Sub(s.since))/float32(fade)
	return target + (s.from-target)*left*left
}
