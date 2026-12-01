package workspace

import (
	"runtime"
	"time"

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

func (o MotionOptions) now(c *mygo.Context) time.Time {
	if !o.At.IsZero() {
		return o.At
	}
	return c.Now()
}

func (o MotionOptions) reduced(c *mygo.Context) bool {
	return o.ReducedMotion || c.Preferences().ReduceMotion
}

func (o MotionOptions) redraw(c *mygo.Context, after time.Duration) {
	if !o.At.IsZero() {
		return
	}
	if after > 0 {
		c.After(after)
	} else {
		c.AnimationFrame()
	}
}

// FocusState belongs to one document workspace. Its zero value shows the
// normal UI. Call Update on the document's stable container on each build and
// use its result to choose FocusHeader in place of the ordinary header and to
// omit the sidebar. The host keeps its existing sidebar/outline preferences,
// so leaving restores the layout it already owned. Call Leave on navigation
// away from the document. Keep the state with mygo.Local or in the window.
type FocusState struct {
	active, takeFocus, hadFocus bool
	enterAt                     time.Time
	reveal                      bool
	from, opacity               float32
	since                       time.Time
}

// Active reports whether the document is in focus mode.
func (s *FocusState) Active() bool { return s != nil && s.active }

// SwitchOn is the value for the menu's switch, including its entry animation.
func (s *FocusState) SwitchOn() bool { return s != nil && (s.active || !s.enterAt.IsZero()) }

// Enter opens focus mode immediately. A menu switch can use EnterFromSwitch.
func (s *FocusState) Enter() {
	if s != nil && !s.active {
		*s = FocusState{active: true, takeFocus: true}
	}
}

// EnterFromSwitch keeps the menu visible for the switch's slide (150 ms in
// Quiet). Update completes the entry, including when the pointer has left.
func (s *FocusState) EnterFromSwitch(c *mygo.Context) {
	if s == nil || s.SwitchOn() || !c.Valid() {
		return
	}
	delay := theme.Current(c).Motion.Switch
	if delay <= 0 {
		s.Enter()
		return
	}
	s.enterAt = c.Now().Add(delay)
	c.After(delay)
}

// Leave restores ordinary workspace chrome and cancels a pending switch.
func (s *FocusState) Leave() {
	if s != nil {
		*s = FocusState{}
	}
}

// Update handles Escape and the platform's focus-mode shortcut within scope.
// Mount scope across both layouts so removing the switch or exit button leaves
// a keyboard target. A focused child or overlay gets first use of its keys.
func (s *FocusState) Update(c *mygo.Context, scope mygo.Element) bool {
	if s == nil || !scope.Valid() || !c.Valid() {
		return false
	}
	if !s.enterAt.IsZero() {
		if wait := s.enterAt.Sub(c.Now()); wait > 0 {
			c.After(wait)
		} else {
			s.Enter()
		}
	}
	mods, key := mygo.Ctrl|mygo.Shift, mygo.KeyEnter
	if runtime.GOOS == "darwin" {
		mods, key = mygo.Super, mygo.KeyPeriod
	}
	if scope.Shortcut(mods, key) && !c.ShortcutRepeated() {
		if s.SwitchOn() {
			s.Leave()
		} else {
			s.Enter()
			// A shortcut in the document keeps its caret there.
			s.takeFocus = false
		}
	}
	if s.active && scope.Shortcut(0, mygo.KeyEscape) {
		s.Leave()
	}
	if s.active {
		scope.Focusable().TabStop(false)
		// A shortcut can remove the focused menu trigger. Keep the keys in
		// its old scope when nothing took them, including across build passes.
		if s.takeFocus || (s.hadFocus && !c.Root().FocusWithin()) {
			scope.Focus(mygo.FocusOptions{PreventScroll: true})
			s.takeFocus = false
		}
		s.hadFocus = scope.FocusWithin()
	}
	return s.active
}

// HeaderOpacity returns the last built frame's control alpha. A host that
// draws window buttons can keep them in sync and remove their hits at zero.
func (s *FocusState) HeaderOpacity() float32 {
	if !s.Active() {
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
func FocusHeader(c *mygo.Context, s *FocusState, props ...FocusHeaderProps) mygo.Element {
	if !c.Valid() || !s.Active() {
		return mygo.Element{}
	}
	var opt FocusHeaderProps
	if len(props) > 0 {
		opt = props[0]
	}
	t := theme.Current(c)
	h := mygo.Row(c).FillWidth().Height(48).Shrink(0).Justify(mygo.End).AlignItems(mygo.Center).
		PaddingEnd(2 * t.Geo.Spacing).Role(mygo.RoleGroup).Label("专注模式顶栏").KeepFocus()
	if opt.WindowTitleBar {
		bar := c.TitleBar()
		h.Height(max(48, bar.Height)).PaddingEnd(max(2*t.Geo.Spacing, bar.Right)).DragWindow()
	}
	duration := t.Motion.Hover
	if opt.Motion.reduced(c) {
		duration = 0
	}
	now := opt.Motion.now(c)
	hovered := h.Hovered()
	if opt.Hovered != nil {
		hovered = *opt.Hovered
	}
	if hovered != s.reveal {
		s.from = s.alpha(now, duration)
		s.reveal, s.since = hovered, now
		if !hovered {
			s.since = now.Add(400 * time.Millisecond)
		}
	}
	s.opacity = s.alpha(now, duration)
	if now.Before(s.since) {
		opt.Motion.redraw(c, s.since.Sub(now))
	} else if now.Before(s.since.Add(duration)) {
		opt.Motion.redraw(c, 0)
	}
	if s.opacity > 0 {
		h.Children(func() {
			b := ui.Button(c, "退出", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM, Icon: "x", AriaLabel: "退出专注模式"}).AlignSelf(mygo.Center).Opacity(s.opacity)
			b.Tooltip("退出专注模式（Esc）")
			if b.Clicked() {
				s.Leave()
			}
		})
	}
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
