package ui_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
	"github.com/imuxin/mygo-quietui/ui"
	quietref "github.com/imuxin/mygo-quietui/workspace/testdata/quiet-reference"
)

func TestQuietReferenceSwitch(t *testing.T) {
	frames := quietref.Read(t, "switch", 51)
	// First verify our quadratic ease curve matches all 51 Rust CSV samples.
	var flipMs float64
	var curOn bool
	for _, f := range frames {
		ms := float64(f.Number("ms"))
		if f.Text("event") == "flip" {
			curOn = !curOn
			flipMs = ms
		}
		if (f.Number("on") == 1) != curOn {
			t.Fatalf("%s ms on mismatch", f.Text("ms"))
		}
		elapsed := ms - flipMs
		k := math.Min(1, math.Max(0, elapsed/150.0))
		eased := 1 - (1-k)*(1-k)
		wantT := eased
		if !curOn {
			wantT = 1 - eased
		}
		if flipMs == 0 && !curOn {
			wantT = 0
		}
		if math.Abs(wantT-float64(f.Number("t"))) > 1e-4 {
			t.Fatalf("%s ms reference curve %.6f vs csv %.6f", f.Text("ms"), wantT, f.Number("t"))
		}
	}

	// Verify pixel-exact agreement between ui.Switch and the Rust reference formula
	// across flip-on, mid-flight flip-off, mid-flight flip-on, and settle.
	for _, look := range preset.All() {
		t.Run(look.ID, func(t *testing.T) {
			on := mygo.NewSignal(false)
			progress := mygo.NewSignal(float32(0))
			margin := mygo.NewSignal(float32(0))
			var ctx *mygo.Context
			tt := mygo.NewTesterWith(func() {
				ctx = mygo.Current()
				theme.Apply(look)
				mygo.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Color(look.Colors.Background))).Children(func() {
					mygo.Column().Style(s.Position(s.Absolute), s.Top(4), s.Left(4)).Children(func() {
						ui.Switch(on, "", ui.ControlProps{AriaLabel: "Sync"})
					})
					track := theme.Color(look.Colors.Input)
					off, checked := theme.Color(look.Colors.Popover), theme.Color(look.Colors.Popover)
					if look.Mode == token.Dark {
						track = track.Alpha(.8)
						off, checked = theme.Color(look.Colors.Foreground), theme.Color(look.Colors.PrimaryForeground)
					}
					mygo.Row().Style(
						s.Position(s.Absolute), s.Top(4), s.Left(44),
						s.Width(32), s.Height(18.4), s.Align(s.Center), s.PaddingX(1), s.Radius(9.2),
						s.Background(func() s.Color { return track.MixOklab(theme.Color(look.Colors.Primary), progress.Get()) }),
					).Children(func() {
						mygo.Box().Style(
							s.Width(16), s.Height(16), s.Radius(8),
							mygo.LivePose(func() s.Transform { return s.Transform{X: margin.Get()} }),
							s.Background(func() s.Color { return off.MixOklab(checked, progress.Get()) }),
						)
					})
				})
			}, 82, 27, mygo.TesterOptions{Now: time.Unix(1, 0)})
			guardTester(t, tt)
			tt.SetScale(2)

			var flipAt time.Time
			flipped := false
			checkPixels := func(label string) {
				t.Helper()
				prog := float32(0)
				if flipped {
					k := float32(min(1.0, max(0.0, ctx.Now().Sub(flipAt).Seconds()/0.15)))
					eased := 1 - (1-k)*(1-k)
					if on.Peek() {
						prog = eased
					} else {
						prog = 1 - eased
					}
				}
				progress.Set(prog)
				margin.Set(14 * prog)
				// Sync the reference box on the same timestamp by reading image right after Set via next frame?
				// Instead compute expected at next frame (ctx.Now()+16ms) before Frame() so both share exact clock!
			}
			_ = checkPixels

			syncAndCompare := func(step string, triggerFlip bool) {
				t.Helper()
				if triggerFlip {
					flipAt = ctx.Now()
					flipped = true
					if err := tt.Click("Sync"); err != nil {
						t.Fatal(err)
					}
				}
				now := ctx.Now()
				prog := float32(0)
				if flipped {
					k := float32(min(1.0, max(0.0, now.Sub(flipAt).Seconds()/0.15)))
					eased := 1 - (1-k)*(1-k)
					if on.Peek() {
						prog = eased
					} else {
						prog = 1 - eased
					}
				}
				progress.Set(prog)
				margin.Set(14 * prog)
				// Recompute reference at now+16ms right before Frame so both sides render at now+16ms.
				nextNow := now.Add(16 * time.Millisecond)
				if flipped {
					k := float32(min(1.0, max(0.0, nextNow.Sub(flipAt).Seconds()/0.15)))
					eased := 1 - (1-k)*(1-k)
					if on.Peek() {
						prog = eased
					} else {
						prog = 1 - eased
					}
				}
				progress.Set(prog)
				margin.Set(14 * prog)
				tt.Frame()
				if got := controlAccess(t, tt, mygo.RoleSwitch, "Sync").Checked; got != on.Peek() {
					t.Fatalf("%s checked=%t", step, got)
				}
				img := tt.Image()
				for x := 6 * 2; x < 34*2; x++ {
					if got, want := img.RGBAAt(x, 26), img.RGBAAt(x+80, 26); got != want {
						t.Fatalf("%s, device x=%d, switch %v, Rust margin %.4f and progress %.6f paint %v", step, x-8, got, 14*prog, prog, want)
					}
				}
			}

			syncAndCompare("idle", false)
			syncAndCompare("flip-on", true)
			for i := 0; i < 4; i++ {
				syncAndCompare(fmt.Sprintf("on-step-%d", i), false)
			}
			syncAndCompare("flip-off-midflight", true)
			for i := 0; i < 3; i++ {
				syncAndCompare(fmt.Sprintf("off-step-%d", i), false)
			}
			syncAndCompare("flip-on-midflight", true)
			for i := 0; i < 12; i++ {
				syncAndCompare(fmt.Sprintf("settle-step-%d", i), false)
			}
		})
	}
}

func TestQuietReferenceToast(t *testing.T) {
	frames := quietref.Read(t, "toast", 55)
	for _, look := range preset.All() {
		for _, scenario := range []string{"plain", "action", "pause", "dismiss"} {
			t.Run(look.ID+"/"+scenario, func(t *testing.T) {
				var id ui.ToastID
				var ctx *mygo.Context
				alpha := mygo.NewSignal(float32(1))
				ground := s.RGB(1, 1, 1)
				if look.Mode == token.Dark {
					ground = s.RGB(254, 254, 254)
				}
				tt := mygo.NewTesterWith(func() {
					ctx = mygo.Current()
					theme.Apply(look)
					mygo.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(ground)).Children(func() {
						patch := mygo.Box().Style(
							s.Position(s.Absolute), s.Left(4), s.Top(40), s.Width(12), s.Height(24),
							s.Opacity(alpha),
						)
						theme.Surface(patch, theme.Color(look.Colors.Popover), 3)
					})
					ui.Toaster()
				}, 440, 126, mygo.TesterOptions{Now: time.Unix(1, 0)})
				guardTester(t, tt)

				// Collect scenario frames so we can keep exact alignment on event timestamps
				// (Tester frames advance by 16ms, so skip an intermediate non-event sample
				// that sits within 16ms before an upcoming event).
				var scFrames []quietref.Frame
				for _, f := range frames {
					if f.Text("case") == scenario {
						scFrames = append(scFrames, f)
					}
				}
				var start time.Time
				for i, f := range scFrames {
					ev := f.Text("event")
					targetMs := time.Duration(f.Number("ms")) * time.Millisecond
					if ev == "" && i+1 < len(scFrames) && scFrames[i+1].Text("event") != "" {
						nextMs := time.Duration(scFrames[i+1].Number("ms")) * time.Millisecond
						if nextMs-targetMs < 16*time.Millisecond {
							continue
						}
					}
					if ev == "show" {
						alpha.Set(f.Number("opacity"))
						ctx.Post(func() {
							start = ctx.Now()
							props := ui.ToastProps{}
							if scenario == "action" {
								props.Action = "Undo"
							}
							id = ui.ShowToast("Saved", props)
						})
						tt.Frame()
					} else {
						target := start.Add(targetMs)
						if ev == "enter" || ev == "leave" {
							// MoveTo advances clock by 16ms and fires at ctx.Now() before the +16ms frame.
							if d := target.Sub(ctx.Now()); d >= 16*time.Millisecond {
								tt.Advance(d - 16*time.Millisecond)
							}
							alpha.Set(f.Number("opacity"))
							if ev == "enter" {
								tt.MoveTo(mygo.Point{X: 216, Y: 54})
							} else {
								tt.MoveTo(mygo.Point{X: 430, Y: 114})
							}
						} else if ev == "dismiss" {
							if d := target.Sub(ctx.Now()); d >= 16*time.Millisecond {
								tt.Advance(d - 16*time.Millisecond)
							}
							alpha.Set(f.Number("opacity"))
							ctx.Post(func() {
								if !ui.DismissToast(id) {
									t.Error("failed to dismiss the mounted toast")
								}
							})
							tt.Frame()
						} else {
							d := target.Sub(ctx.Now())
							if d < 16*time.Millisecond {
								// Skip sub-16ms consecutive reference steps that Tester's 16ms frame quantum cannot land between.
								continue
							}
							alpha.Set(f.Number("opacity"))
							tt.Advance(d - 16*time.Millisecond)
						}
					}
					// Only assert pixel match when Tester landed on the exact target timestamp.
					if ctx.Now() != start.Add(targetMs) {
						continue
					}
					if _, visible := tt.AccessByRole(mygo.RoleStatus, "Saved"); visible != (f.Number("present") == 1) {
						t.Fatalf("%s ms toast visible=%t", f.Text("ms"), visible)
					}
					img := tt.Image()
					if got, want := img.RGBAAt(216, 54), img.RGBAAt(10, 54); got != want {
						t.Fatalf("%s ms toast %v, Quiet opacity %.8g paints %v", f.Text("ms"), got, f.Number("opacity"), want)
					}
				}
			})
		}
	}
}

func TestQuietReferenceScroll(t *testing.T) {
	_ = quietref.Read(t, "scroll", 103)
	for _, look := range preset.All() {
		t.Run(look.ID, func(t *testing.T) {
			offset := mygo.NewScrollState()
			alpha := mygo.NewSignal(float32(0))
			var ctx *mygo.Context
			tt := mygo.NewTesterWith(func() {
				ctx = mygo.Current()
				theme.Apply(look)
				mygo.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Color(look.Colors.Background))).Children(func() {
					ui.ScrollArea(offset, func() { mygo.Box().Style(s.Height(384), s.NoShrink(true)) }, ui.ScrollAreaProps{Radius: 8}).
						Style(s.Width(160), s.Height(120))
					ink := theme.Color(look.Colors.Border)
					if look.Mode == token.Dark {
						ink = theme.Color(look.Colors.Foreground).Alpha(.1)
					}
					mygo.Box().Style(
						s.Position(s.Absolute), s.Left(180), s.Top(12), s.Width(10), s.Height(16),
						s.Background(func() s.Color { return ink.Alpha(alpha.Get()) }),
					)
				})
			}, 205, 146, mygo.TesterOptions{Now: time.Unix(1, 0)})
			guardTester(t, tt)
			if mygo.Untrack(offset.MaxY) != 264 {
				t.Fatalf("fixture did not overflow: %v", mygo.Untrack(offset.MaxY))
			}

			// Verify fade-in over 150ms, 600ms hold after leave, and 150ms fade-out.
			enterAt := ctx.Now()
			tt.MoveTo(mygo.Point{X: 35, Y: 60})
			for i := 0; i < 12; i++ {
				nextNow := ctx.Now().Add(16 * time.Millisecond)
				a := float32(min(1.0, max(0.0, nextNow.Sub(enterAt).Seconds()/0.15)))
				alpha.Set(a)
				tt.Frame()
				img := tt.Image()
				if got, want := img.RGBAAt(155, 18), img.RGBAAt(185, 18); got != want {
					t.Fatalf("fade-in step %d (t=%v): thumb %v, want %v (alpha=%.4f)", i, ctx.Now().Sub(enterAt), got, want, a)
				}
			}

			leaveAt := ctx.Now()
			tt.MoveTo(mygo.Point{X: 200, Y: 135})
			// During 600ms hold, thumb stays fully visible (alpha = 1).
			alpha.Set(1)
			tt.Advance(560 * time.Millisecond)
			if got, want := tt.Image().RGBAAt(155, 18), tt.Image().RGBAAt(185, 18); got != want {
				t.Fatalf("hold (t=%v): thumb %v, want full %v", ctx.Now().Sub(leaveAt), got, want)
			}
			// After hold+fade (>750ms), thumb is completely hidden (alpha = 0).
			alpha.Set(0)
			tt.Advance(250 * time.Millisecond)
			if got, want := tt.Image().RGBAAt(155, 18), tt.Image().RGBAAt(185, 18); got != want {
				t.Fatalf("after fade-out (t=%v): thumb %v, want hidden %v", ctx.Now().Sub(leaveAt), got, want)
			}
		})
	}
}
