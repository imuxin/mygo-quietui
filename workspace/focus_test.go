package workspace

import (
	"math"
	"runtime"
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
)

func TestFocusPointerLingerReentryAndKeyboard(t *testing.T) {
	var state FocusState
	var strip mygo.Rect
	var bodyClicks int
	v := mygo.NewTesterWith(func(c *mygo.Context) {
		view := mygo.Column(c).Fill()
		view.Children(func() {
			if state.Update(c, view) {
				FocusHeader(c, &state)
			} else {
				mygo.Box(c).Height(48)
			}
			if ui.Button(c, "正文").Clicked() {
				bodyClicks++
			}
			if !state.Active() {
				on := state.SwitchOn()
				if ui.Switch(c, &on, "专注模式").Changed() && on {
					state.EnterFromSwitch(c)
				}
			}
		})
	}, 280, 160, mygo.TesterOptions{Now: time.Unix(100, 0)})
	if err := v.Click("专注模式"); err != nil {
		t.Fatal(err)
	}
	if !state.SwitchOn() || state.Active() {
		t.Fatal("menu switch must visibly slide before entering")
	}
	v.Advance(149 * time.Millisecond)
	if state.Active() {
		t.Fatal("entry ran before the 150 ms slide ended")
	}
	// An animation refresh just before the deadline can re-arm After with
	// MyGo's 1 ms minimum timer delay. Inspect the first available frame.
	v.Advance(2 * time.Millisecond)
	bar, ok := v.AccessByRole(mygo.RoleGroup, "专注模式顶栏")
	if !state.Active() || !ok || bar.Bounds.H != 48 {
		t.Fatalf("focus strip after entry: %+v, state %+v", bar, state)
	}
	strip = bar.Bounds
	visible := func() bool { _, ok := v.AccessByRole(mygo.RoleButton, "退出专注模式"); return ok }
	checkAlpha := func(want float32) {
		t.Helper()
		v.Frame()
		if got := state.HeaderOpacity(); math.Abs(float64(got-want)) > 0.0001 || visible() != (want > 0) {
			t.Fatalf("at %v alpha %.6f want %.6f, exit accessible %v", v.Now(), got, want, visible())
		}
	}
	checkAlpha(0)
	x, y := strip.X+10, strip.Y+strip.H/2
	v.Move(x, y)
	v.Advance(75 * time.Millisecond)
	checkAlpha(.75)
	v.Move(x, strip.Y+strip.H+10)
	v.Advance(399 * time.Millisecond)
	checkAlpha(.75)
	v.Advance(time.Millisecond)
	checkAlpha(.75)
	v.Advance(75 * time.Millisecond)
	checkAlpha(.1875)
	v.Move(x, y)
	checkAlpha(.1875)
	v.Advance(75 * time.Millisecond)
	checkAlpha(.796875)
	v.Advance(75 * time.Millisecond)
	checkAlpha(1)
	if err := v.Click("退出专注模式"); err != nil {
		t.Fatal(err)
	}
	if state.Active() || state.SwitchOn() || visible() {
		t.Fatal("exit click failed to restore the ordinary workspace")
	}
	if err := v.Click("正文"); err != nil {
		t.Fatal(err)
	}
	mods, key := mygo.Ctrl|mygo.Shift, mygo.KeyEnter
	if runtime.GOOS == "darwin" {
		mods, key = mygo.Super, mygo.KeyPeriod
	}
	v.Key(mods, key)
	if !state.Active() || !v.Focused("正文") {
		t.Fatal("document shortcut did not enter while preserving keyboard focus")
	}
	// The plain document background has no interactive children here.
	v.ClickAt(230, 134)
	v.Key(0, mygo.KeyEscape)
	if state.Active() || bodyClicks != 1 {
		t.Fatalf("Escape left active=%v, body clicks=%d", state.Active(), bodyClicks)
	}
	if err := v.Click("正文"); err != nil {
		t.Fatal(err)
	}
	v.Key(0, mygo.KeyTab)
	if !v.Focused("专注模式") {
		t.Fatal("Tab did not reach the focus switch")
	}
	v.Key(mods, key)
	v.Key(0, mygo.KeyEscape)
	if state.Active() {
		t.Fatal("Escape lost its target when the keyboard-focused entry switch disappeared")
	}
}

func TestFocusReducedStillLingersAndEscapeIsScoped(t *testing.T) {
	var states [2]FocusState
	for i := range states {
		states[i].Enter()
	}
	v := mygo.NewTesterWith(func(c *mygo.Context) {
		mygo.Column(c).Fill().Children(func() {
			for i := range states {
				view := mygo.Column(c.Key(i)).FillWidth().Height(92)
				view.Children(func() {
					if states[i].Update(c, view) {
						FocusHeader(c, &states[i])
					}
					ui.Button(c, []string{"左侧正文", "右侧正文"}[i])
				})
			}
		})
	}, 260, 200, mygo.TesterOptions{Now: time.Unix(300, 0), Preferences: mygo.Preferences{ReduceMotion: true}})
	v.Move(20, 20)
	if states[0].HeaderOpacity() != 1 {
		t.Fatal("a reduced-motion reveal must be immediate")
	}
	v.Move(20, 60)
	v.Advance(399 * time.Millisecond)
	if states[0].HeaderOpacity() != 1 {
		t.Fatal("reduced motion shortened the pointer grace period")
	}
	v.Advance(time.Millisecond)
	if states[0].HeaderOpacity() != 0 {
		t.Fatal("the grace elapsed without hiding the exit")
	}
	if err := v.Click("左侧正文"); err != nil {
		t.Fatal(err)
	}
	v.Key(0, mygo.KeyEscape)
	if states[0].Active() || !states[1].Active() {
		t.Fatal("Escape must exit only the workspace that has focus")
	}
}
