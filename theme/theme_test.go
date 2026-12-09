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
			if got := Current(); got != want {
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
				mygo.Overlay(func() { overlayTheme = Current() })
			})
			check(panel)
		})
		check(window)
	}, 100, 80)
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
	var outerBound, scopedBound func() *token.Theme
	tt := mygo.NewTester(func() {
		ApplyThemes(light, dark)
		outerBound = Bound()
		ScopedFunc(func() *token.Theme {
			if override.Get() {
				return alt
			}
			return outerBound()
		}, func() {
			scopedBound = Bound()
		})
	}, 60, 40)
	if outerBound() != light || scopedBound() != light {
		t.Fatalf("initial themes = (%p, %p), want light %p", outerBound(), scopedBound(), light)
	}
	tt.SetDark(true)
	if outerBound() != dark || scopedBound() != dark {
		t.Fatalf("after SetDark(true) = (%p, %p), want dark %p", outerBound(), scopedBound(), dark)
	}
	override.Set(true)
	tt.Frame()
	if outerBound() != dark || scopedBound() != alt {
		t.Fatalf("after ScopedFunc override = (%p, %p), want (dark, alt)", outerBound(), scopedBound())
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
	native := Project(preset.Dark().Clone())
	key := projectionKey{tokens: weak.Make(source(native)), native: weak.Make(native)}
	runtime.GC()
	if key.tokens.Value() == nil || key.tokens.Value() != source(native) {
		t.Fatal("mounted projection lost its source")
	}
	runtime.KeepAlive(native)
	collect(t, func() bool {
		projections.RLock()
		defer projections.RUnlock()
		_, forward := projections.forward[key.tokens]
		_, reverse := projections.reverse[key.native]
		return key.tokens.Value() == nil && key.native.Value() == nil && !forward && !reverse
	})
}

func TestDelayedProjectionCleanup(t *testing.T) {
	tokens := preset.Light().Clone()
	old := projectionKey{tokens: weak.Make(tokens), native: weak.Make(Project(tokens))}
	collect(t, func() bool { return old.native.Value() == nil })
	next := Project(tokens)
	forget(old)
	if Project(tokens) != next || source(next) != tokens {
		t.Fatal("old cleanup evicted a replacement projection")
	}
}

func collect(t *testing.T, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		runtime.GC()
		if done() {
			return
		}
		runtime.Gosched()
		time.Sleep(time.Millisecond)
	}
	t.Fatal("temporary projection or a weak index entry survived garbage collection")
}
