package theme

import (
	"image/color"
	"runtime"
	"sync"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func TestCurrentAcrossMixedScopes(t *testing.T) {
	window, panel, nested := preset.Light().Clone(), preset.Dark().Clone(), preset.Light().Clone()
	window.Colors.Background = token.RGB(18, 34, 48)
	panel.Colors.Background = token.RGB(50, 56, 68)
	nested.Colors.Background = token.RGB(220, 240, 250)
	var overlayTheme *token.Theme
	tt := mygo.NewTester(func() {
		check := func(want *token.Theme) {
			t.Helper()
			if got := mygo.Untrack(Current); got != want {
				t.Fatalf("active tokens %p (%v), want %p (%v)", got, got.ID, want, want.ID)
			}
		}
		Apply(window)
		check(window)
		Scoped(panel).Style(s.Width(70), s.Height(60), s.Padding(5)).Children(func() {
			check(panel)
			mygo.Themed(mygo.DarkTheme()).Style(s.Width(15), s.Height(8)).Children(func() { check(preset.Dark()) })
			check(panel)
			Scoped(nested).Style(s.Width(40), s.Height(20)).Children(func() {
				check(nested)
				Scoped(nil).Children(func() { check(nested) })
				mygo.Overlay(func() { overlayTheme = mygo.Untrack(Current) })
			})
			check(panel)
		})
		check(window)
	}, 100, 80)
	t.Cleanup(func() {
		assertThemeTesterClean(t, tt)
		tt.Close()
	})
	if overlayTheme != nested {
		t.Fatal("overlay did not inherit the nested theme")
	}
	im := tt.Image()
	for _, sample := range []struct {
		x, y int
		want color.RGBA
	}{{80, 70, color.RGBA{18, 34, 48, 255}}, {2, 2, color.RGBA{50, 56, 68, 255}}, {10, 20, color.RGBA{220, 240, 250, 255}}} {
		if got := im.RGBAAt(sample.x, sample.y); got != sample.want {
			t.Errorf("pixel (%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
		}
	}
	var active *token.Theme
	plain := mygo.NewTester(func() {
		mygo.Effect(func() { active = Current() })
	}, 20, 20)
	t.Cleanup(func() {
		assertThemeTesterClean(t, plain)
		plain.Close()
	})
	if active != preset.Light() {
		t.Fatal("plain light fallback failed")
	}
	plain.SetDark(true)
	if active != preset.Dark() {
		t.Fatal("plain dark fallback failed")
	}
	if Project(nil) != Project(preset.Light()) {
		t.Fatal("unexpected nil fallback")
	}
}

func TestApplyThemesAndScopedFunc(t *testing.T) {
	light, dark := preset.Light().Clone(), preset.Dark().Clone()
	alt := preset.Light().Clone()
	alt.Colors.Primary = token.RGB(10, 120, 220)

	override := mygo.NewSignal(false)
	showDeferred := mygo.NewSignal(false)
	dialogOpen := mygo.NewSignal(false)
	var outerBound, scopedBound, pinnedBound, deferredBound, dialogBound func() *token.Theme
	tt := mygo.NewTester(func() {
		ApplyThemes(light, dark)
		outerBound = Bound()
		ScopedFunc(func() *token.Theme {
			if override.Get() {
				return alt
			}
			return dark
		}, func() {
			scopedBound = Bound()
			Scoped(light).Children(func() {
				pinnedBound = Bound()
			})
			mygo.Show(showDeferred, func() {
				deferredBound = Bound()
			})
			mygo.DialogBase(dialogOpen, func(_, _ mygo.Element) {
				dialogBound = Bound()
			})
		})
	}, 60, 40)
	t.Cleanup(func() {
		assertThemeTesterClean(t, tt)
		tt.Close()
	})
	if outerBound() != light || scopedBound() != dark || pinnedBound() != light {
		t.Fatalf("initial themes = (%p, %p, %p), want (light, dark, light)", outerBound(), scopedBound(), pinnedBound())
	}
	// Mount deferred Show and DialogBase while window is OS Light and ScopedFunc is Dark
	// (which is also one of the window's ApplyThemes entries).
	showDeferred.Set(true)
	dialogOpen.Set(true)
	tt.Frame()
	if deferredBound == nil || dialogBound == nil || mygo.Untrack(deferredBound) != dark || mygo.Untrack(dialogBound) != dark {
		t.Fatalf("deferred/dialog bound did not inherit ScopedFunc dark theme")
	}
	tt.SetDark(true)
	if outerBound() != dark || scopedBound() != dark || pinnedBound() != light {
		t.Fatalf("after SetDark(true) = (%p, %p, %p)", outerBound(), scopedBound(), pinnedBound())
	}
	override.Set(true)
	tt.Frame()
	if outerBound() != dark || scopedBound() != alt || pinnedBound() != light || mygo.Untrack(deferredBound) != alt || mygo.Untrack(dialogBound) != alt {
		t.Fatalf("after ScopedFunc override: outer=%p scoped=%p pinned=%p deferred=%p dialog=%p", outerBound(), scopedBound(), pinnedBound(), mygo.Untrack(deferredBound), mygo.Untrack(dialogBound))
	}
}

func TestWideColorAndLocalMetrics(t *testing.T) {
	wide := token.OKLCHA(.7, .22, 150, .625)
	want := s.Oklch(.7, .22, 150).Alpha(.625)
	if Color(wide) != want || want == want.SRGB() {
		t.Fatal("wide color lost its native components")
	}
	source := preset.Dark().Clone()
	source.Colors.Primary = wide
	source.Motion.TooltipDelay = 85 * time.Millisecond
	source.Geo.ControlRadius, source.Geo.Spacing, source.Geo.Body = 17, 8, 19
	native := Project(source)
	if native.TooltipDelay != 85*time.Millisecond || Project(preset.Light()).TooltipDelay >= 0 || Project(preset.Dark()).TooltipDelay >= 0 {
		t.Fatalf("native tooltip delay for custom, light, dark = %v, %v, %v", native.TooltipDelay, Project(preset.Light()).TooltipDelay, Project(preset.Dark()).TooltipDelay)
	}
	if native.Accent != want || !native.Dark || native.Radius != 17 || native.Spacing != 8 || native.FontSize != 19 || native.FocusRingWidth != 3 || native.FocusRingOffset != 0 {
		t.Fatalf("unexpected projection %+v", native)
	}
}

func TestProjectionPublicationAndLifetime(t *testing.T) {
	tokens := preset.Light().Clone()
	const count = 24
	var results [count]*mygo.Theme
	var work sync.WaitGroup
	start := make(chan struct{})
	for i := range results {
		work.Go(func() {
			<-start
			results[i] = Project(tokens)
			for range 16 {
				if Project(tokens) != results[i] || source(results[i]) != tokens {
					t.Error("projection lost its live identity")
					return
				}
				fresh := preset.Dark().Clone()
				if source(Project(fresh)) != fresh {
					t.Error("projection lost its source")
					return
				}
			}
		})
	}
	work.Go(func() {
		<-start
		for range 3 {
			runtime.GC()
		}
	})
	close(start)
	work.Wait()
	for _, native := range results {
		if native != results[0] {
			t.Fatal("multiple simultaneous projections for one token pointer")
		}
	}

	// An ephemeral source must stay reachable through its mounted native theme.
	cleaned := make(chan struct{}, 8)
	projections.Lock()
	forgetHook = func() {
		select {
		case cleaned <- struct{}{}:
		default:
		}
	}
	projections.Unlock()
	t.Cleanup(func() {
		projections.Lock()
		forgetHook = nil
		projections.Unlock()
	})

	native := Project(preset.Dark().Clone())
	key := projectionKey{tokens: weak.Make(source(native)), native: weak.Make(native)}
	runtime.GC()
	if key.tokens.Value() == nil || key.tokens.Value() != source(native) {
		t.Fatal("mounted projection lost its source")
	}
	runtime.KeepAlive(native)
	isGone := func() bool {
		projections.RLock()
		defer projections.RUnlock()
		_, forward := projections.forward[key.tokens]
		_, reverse := projections.reverse[key.native]
		return key.tokens.Value() == nil && key.native.Value() == nil && !forward && !reverse
	}
	for !isGone() {
		runtime.GC()
		if isGone() {
			break
		}
		select {
		case <-cleaned:
		case <-time.After(30 * time.Second):
			t.Fatal("temporary projection or a weak index entry survived garbage collection")
		}
	}
}

func TestDelayedProjectionCleanup(t *testing.T) {
	tokens := preset.Light().Clone()
	old := projectionKey{tokens: weak.Make(tokens), native: weak.Make(Project(tokens))}
	for range 4 {
		runtime.GC()
		if old.native.Value() == nil {
			break
		}
		runtime.Gosched()
	}
	if old.native.Value() != nil {
		t.Fatal("weak projection pointer survived garbage collection")
	}
	next := Project(tokens)
	forget(old)
	if Project(tokens) != next || source(next) != tokens {
		t.Fatal("old cleanup evicted a replacement projection")
	}
}

func TestWithPreferences(t *testing.T) {
	base := preset.Light()
	if WithPreferences(base, mygo.Preferences{}) != base {
		t.Fatal("default preferences unexpectedly cloned theme")
	}
	scaled := WithPreferences(base, mygo.Preferences{HighContrast: true, TextScale: 1.25})
	if scaled == base || scaled.Geo.Body != base.Geo.Body*1.25 || scaled.Colors.Border == base.Colors.Border {
		t.Fatalf("preferences did not adapt theme: %+v", scaled.Geo)
	}
}

func assertThemeTesterClean(t *testing.T, tt *mygo.Tester) {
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
