package workspace

import (
	"math"
	"runtime"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
)

// advanceTo advances a Tester's clock to the exact target timestamp, accounting
// for Tester.Advance's trailing 16 ms Frame().
func advanceTo(v *mygo.Tester, ctx *mygo.Context, target time.Time) {
	const refresh = 16 * time.Millisecond
	wait := target.Sub(ctx.Now()) - refresh
	if wait < 0 {
		wait = 0
	}
	v.Advance(wait)
}

func TestFocusPointerLingerReentryAndKeyboard(t *testing.T) {
	var state FocusState
	var strip mygo.Rect
	var bodyClicks int
	var ctx *mygo.Context
	v := mygo.NewTesterWith(func() {
		ctx = mygo.Current()
		view := mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill))
		view.Children(func() {
			mygo.Show(func() bool { return state.Update(view) }, func() {
				FocusHeader(&state)
			}, func() {
				mygo.Box().Style(s.Height(48))
			})
			ui.Button("正文").OnClick(func() {
				bodyClicks++
			})
			mygo.Show(func() bool { return !state.Active() }, func() {
				on := mygo.NewSignal(mygo.Untrack(state.SwitchOn))
				mygo.Watch(state.SwitchOn, func(v, _ bool) { on.Set(v) })
				ui.Switch(on, "专注模式").OnChange(func() {
					if on.Peek() {
						state.EnterFromSwitch()
					}
				})
			})
		})
	}, 280, 160, mygo.TesterOptions{Now: time.Unix(100, 0)})
	guardTester(t, v)

	clickAt := ctx.Now()
	if err := v.Click("专注模式"); err != nil {
		t.Fatal(err)
	}
	if !state.SwitchOn() || state.Active() {
		t.Fatal("menu switch must visibly slide before entering")
	}
	advanceTo(v, ctx, clickAt.Add(149*time.Millisecond))
	if state.Active() {
		t.Fatal("entry ran before the 150 ms slide ended")
	}
	v.Advance(0)
	bar, ok := v.AccessByRole(mygo.RoleGroup, "专注模式顶栏")
	if !state.Active() || !ok || bar.Bounds.H != 48 {
		t.Fatalf("focus strip after entry: %+v, state %+v", bar, state)
	}
	strip = bar.Bounds
	visible := func() bool { _, ok := v.AccessByRole(mygo.RoleButton, "退出专注模式"); return ok }
	checkAlpha := func(want float32) {
		t.Helper()
		if got := state.HeaderOpacity(); math.Abs(float64(got-want)) > 0.0001 || !visible() {
			t.Fatalf("at %v alpha %.6f want %.6f, exit accessible %v", ctx.Now(), got, want, visible())
		}
	}
	checkAlpha(0)
	x, y := strip.X+10, strip.Y+strip.H/2
	enterAt := ctx.Now()
	v.MoveTo(mygo.Point{X: x, Y: y})
	advanceTo(v, ctx, enterAt.Add(75*time.Millisecond))
	checkAlpha(.75)
	leaveAt := ctx.Now()
	v.MoveTo(mygo.Point{X: x, Y: strip.Y + strip.H + 10})
	advanceTo(v, ctx, leaveAt.Add(399*time.Millisecond))
	checkAlpha(.75)
	advanceTo(v, ctx, leaveAt.Add(475*time.Millisecond))
	checkAlpha(.1875)
	reenterAt := ctx.Now()
	v.MoveTo(mygo.Point{X: x, Y: y})
	if math.Abs(float64(state.from-.1875)) > 0.0001 {
		t.Fatalf("reentry snapped from %.6f, want 0.1875", state.from)
	}
	advanceTo(v, ctx, reenterAt.Add(75*time.Millisecond))
	checkAlpha(.796875)
	advanceTo(v, ctx, reenterAt.Add(150*time.Millisecond))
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
	v.ClickAt(mygo.Point{X: 230, Y: 134})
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
	if !state.Active() {
		t.Fatal("shortcut did not re-enter focus mode")
	}
	// Keyboard Tab must reach the exit button even while hidden and reveal the strip.
	v.Key(0, mygo.KeyTab)
	if !v.Focused("退出专注模式") {
		t.Fatal("Tab did not reach the always-mounted focus exit button")
	}
	v.Advance(150 * time.Millisecond)
	if state.HeaderOpacity() != 1 {
		t.Fatalf("focusing exit button did not reveal strip: opacity=%v", state.HeaderOpacity())
	}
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
	var ctx *mygo.Context
	v := mygo.NewTesterWith(func() {
		ctx = mygo.Current()
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			for i := range states {
				st := &states[i]
				view := mygo.Column().Key(i).Style(s.Width(s.Fill), s.Height(92))
				view.Children(func() {
					mygo.Show(func() bool { return st.Update(view) }, func() {
						FocusHeader(st)
					})
					ui.Button([]string{"左侧正文", "右侧正文"}[i])
				})
			}
		})
	}, 260, 200, mygo.TesterOptions{Now: time.Unix(300, 0), ReduceMotion: true})
	guardTester(t, v)
	v.MoveTo(mygo.Point{X: 20, Y: 20})
	if states[0].HeaderOpacity() != 1 {
		t.Fatal("a reduced-motion reveal must be immediate")
	}
	leaveAt := ctx.Now()
	v.MoveTo(mygo.Point{X: 20, Y: 60})
	advanceTo(v, ctx, leaveAt.Add(399*time.Millisecond))
	if states[0].HeaderOpacity() != 1 {
		t.Fatal("reduced motion shortened the pointer grace period")
	}
	v.Advance(0)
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

func guardTester(t *testing.T, tt *mygo.Tester) {
	t.Helper()
	t.Cleanup(func() {
		assertWorkspaceTesterClean(t, tt)
		tt.Close()
	})
}

func assertWorkspaceTesterClean(t *testing.T, tt *mygo.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) != 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) != 0 {
		t.Errorf("owned writes: %v", w)
	}
	if se := tt.StaticEffects(); len(se) != 0 {
		t.Errorf("static effects: %v", se)
	}
	if sw := tt.StoreWrites(); len(sw) != 0 {
		t.Errorf("store writes: %v", sw)
	}
	if dm := tt.DisposedMemos(); len(dm) != 0 {
		t.Errorf("disposed memos: %v", dm)
	}
}
