package theme_test

import (
	"image/color"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func TestContinuousCornerCoverage(t *testing.T) {
	// 2× reference gray levels at off-diagonal pixel centers from patch 0047.
	// At (48,2) the ordinary circular corner of radius 31 is already opaque.
	type sample struct{ x, y, gray int }
	for _, tc := range []struct {
		name    string
		w, h    int
		radius  float32
		samples []sample
	}{
		{"roomy", 140, 100, 31, []sample{{48, 2, 25}, {44, 3, 39}, {18, 17, 69}}},
		{"one constrained axis", 150, 60, 26, []sample{{41, 1, 104}, {43, 1, 200}, {15, 15, 225}}},
		{"narrow column", 60, 150, 26, []sample{{1, 41, 104}, {1, 43, 200}}},
		{"capsule", 120, 40, 999, []sample{{30, 1, 216}, {11, 11, 50}, {99, 0, 255}}},
		{"circle", 40, 40, 999, []sample{{30, 1, 216}, {11, 11, 50}}},
		{"square", 40, 40, 0, []sample{{0, 0, 255}, {39, 0, 255}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := mygo.NewTester(func() {
				mygo.Current().Root().Style(s.Background(s.RGB(0, 0, 0)))
				theme.Surface(mygo.Box().Style(s.Width(float32(tc.w)), s.Height(float32(tc.h))), s.RGB(255, 255, 255), tc.radius)
			}, float32(tc.w+4), float32(tc.h+4))
			t.Cleanup(func() {
				assertSurfaceTesterClean(t, tt)
				tt.Close()
			})
			tt.SetScale(2)
			im := tt.Image()
			for _, smp := range tc.samples {
				for _, x := range []int{smp.x, 2*tc.w - 1 - smp.x} {
					for _, y := range []int{smp.y, 2*tc.h - 1 - smp.y} {
						c := im.RGBAAt(x, y)
						if math.Abs(float64(c.R)-float64(smp.gray)) > 3 || c.G != c.R || c.B != c.R || c.A != 255 {
							t.Errorf("pixel (%d,%d) = %v, want gray %d", x, y, c, smp.gray)
						}
					}
				}
			}
		})
	}
}

func TestSurfaceCompositionAndClick(t *testing.T) {
	calls := 0
	tt := mygo.NewTester(func() {
		mygo.Column().Style(s.Padding(10)).Children(func() {
			b := mygo.ButtonBase().Label("Target").Style(s.Width(60), s.Height(32)).OnClick(func() { calls++ })
			b.Draw(func(p *mygo.Painter, r mygo.Rect) {
				p.Fill(mygo.Rect{X: r.X + 10, Y: r.Y + 6, W: 4, H: 4}, s.RGB(10, 180, 90), 0)
			})
			b.Style(s.BorderWidth(1), s.BorderColor(s.RGB(20, 30, 40)))
			if theme.Surface(b, s.RGB(180, 200, 210), 12) != b {
				t.Fatal("surface replaced the button")
			}
			b.Children(func() {
				mygo.Box().Style(
					s.Position(s.Absolute), s.Left(50), s.Top(12), s.Width(28), s.Height(8),
					s.Background(s.RGB(220, 40, 60)),
				).IgnoreInput(true)
			})
		})
	}, 110, 65)
	t.Cleanup(func() {
		assertSurfaceTesterClean(t, tt)
		tt.Close()
	})
	for _, smp := range []struct {
		x, y int
		want color.RGBA
	}{{40, 10, color.RGBA{20, 30, 40, 255}}, {21, 17, color.RGBA{10, 180, 90, 255}}, {40, 24, color.RGBA{180, 200, 210, 255}}, {80, 26, color.RGBA{220, 40, 60, 255}}} {
		if got := tt.Image().RGBAAt(smp.x, smp.y); got != smp.want {
			t.Errorf("composited pixel (%d,%d) = %v, want %v", smp.x, smp.y, got, smp.want)
		}
	}
	tt.ClickAt(mygo.Point{X: 40, Y: 26})
	tt.Key(0, mygo.KeySpace)
	if calls != 2 {
		t.Errorf("pointer and keyboard activation fired %d times, want two", calls)
	}
}

func TestSingleElevationEdgeAndCastLayerOrder(t *testing.T) {
	// Vivid test colors make an extra border, repeated alpha, or swapped
	// shadow order independently visible at the exterior of the white box.
	elev := token.Elevation{Ring: token.RGBA(255, 0, 0, .5), RingWidth: .5, Layers: [2]token.Shadow{
		{X: 4, Color: token.RGB(20, 180, 40)}, {X: 6, Color: token.RGB(20, 40, 180)},
	}}
	tt := mygo.NewTester(func() {
		mygo.Current().Root().Style(s.Background(s.RGB(255, 255, 255)))
		b := mygo.Box().Style(
			s.Position(s.Absolute), s.Left(8), s.Top(8), s.Width(24), s.Height(24),
			s.BorderWidth(1), s.BorderColor(s.RGB(0, 0, 0)),
		)
		theme.Surface(b, s.RGB(255, 255, 255), 3)
		theme.ApplyShadow(theme.ApplyShadow(b, elev), elev)
	}, 50, 45)
	t.Cleanup(func() {
		assertSurfaceTesterClean(t, tt)
		tt.Close()
	})
	tt.SetScale(2)
	for _, smp := range []struct {
		x, y int
		want color.RGBA
	}{{35, 15, color.RGBA{255, 127, 127, 255}}, {35, 14, color.RGBA{255, 255, 255, 255}}, {35, 16, color.RGBA{255, 255, 255, 255}}, {67, 36, color.RGBA{20, 180, 40, 255}}, {73, 36, color.RGBA{20, 40, 180, 255}}} {
		if got := tt.Image().RGBAAt(smp.x, smp.y); got != smp.want {
			t.Errorf("elevation pixel (%d,%d) = %v, want %v", smp.x, smp.y, got, smp.want)
		}
	}
}

func TestFocusAndInvalidRecipes(t *testing.T) {
	for _, tc := range []struct {
		t          *token.Theme
		invalid    bool
		edge, halo s.Color
	}{
		{preset.Light(), false, s.Hex("#a1a1a1"), s.Hex("#a1a1a180")},
		{preset.Light(), true, s.Hex("#e7000b"), s.Hex("#e7000b33")},
		{preset.Dark(), true, s.Hex("#ff646780"), s.Hex("#ff646766")},
	} {
		tt := mygo.NewTester(func() {
			mygo.Current().Root().Style(s.Background(s.RGB(0, 0, 0)))
			e := mygo.Box().Style(
				s.Position(s.Absolute), s.Left(10), s.Top(10), s.Width(24), s.Height(24),
				s.BorderWidth(1), s.BorderColor(s.RGB(0, 255, 0)),
			)
			theme.ApplyFocusRing(e, tc.t, tc.invalid)
		}, 45, 45)
		t.Cleanup(func() {
			assertSurfaceTesterClean(t, tt)
			tt.Close()
		})
		for _, smp := range []struct {
			y int
			c s.Color
		}{{6, s.RGB(0, 0, 0)}, {7, tc.halo}, {9, tc.halo}, {10, tc.edge}, {11, s.RGB(0, 0, 0)}} {
			want := smp.c.Over(s.RGB(0, 0, 0))
			got := tt.Image().RGBAAt(20, smp.y)
			if got != (color.RGBA{want.R, want.G, want.B, 255}) {
				t.Errorf("%s invalid=%t y=%d: got %v, want %v", tc.t.Mode, tc.invalid, smp.y, got, want)
			}
		}
	}
}

func assertSurfaceTesterClean(t *testing.T, tt *mygo.Tester) {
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
