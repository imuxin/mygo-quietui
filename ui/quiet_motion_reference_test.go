package ui_test

import (
	"fmt"
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
	"github.com/imuxin/mygo-quietui/ui"
	quietref "github.com/imuxin/mygo-quietui/workspace/testdata/quiet-reference"
)

// Tick at the requested instant even when neither the app nor the host has
// requested a refresh. Inputs at that instant have zero elapsed time.
func motionAt(tt *mygo.Tester, start time.Time, f quietref.Frame) {
	at := start.Add(time.Duration(f.Number("ms")) * time.Millisecond)
	tt.Advance(at.Sub(tt.Now()))
	tt.Frame()
}

func TestQuietReferenceSwitch(t *testing.T) {
	for _, look := range preset.All() {
		t.Run(look.ID, func(t *testing.T) {
			var on bool
			var progress, margin float32
			tt := mygo.NewTesterWith(func(c *mygo.Context) {
				theme.Apply(c, look)
				mygo.Box(c).Fill().Background(theme.Color(look.Colors.Background)).Children(func() {
					mygo.Column(c).Absolute().Top(4).Left(4).Children(func() {
						ui.Switch(c, &on, "", ui.ControlProps{AriaLabel: "Sync"})
					})
					// A second thumb uses Rust's margin and interpolation parameter.
					// Both are rasterized on the same pixel grid and theme surface.
					track := theme.Color(look.Colors.Input)
					off, checked := theme.Color(look.Colors.Popover), theme.Color(look.Colors.Popover)
					if look.Mode == token.Dark {
						track = track.Alpha(.8)
						off, checked = theme.Color(look.Colors.Foreground), theme.Color(look.Colors.PrimaryForeground)
					}
					mygo.Row(c).Absolute().Top(4).Left(44).Size(32, 18.4).AlignItems(mygo.Center).PaddingX(1).Radius(9.2).
						Background(track.Mix(theme.Color(look.Colors.Primary), progress)).Children(func() {
						mygo.Box(c).Size(16, 16).Radius(8).MarginStart(margin).Background(off.Mix(checked, progress))
					})
				})
			}, 82, 27, mygo.TesterOptions{Now: time.Unix(1, 0)})
			tt.SetScale(2)
			start := tt.Now()
			for _, f := range quietref.Read(t, "switch", 51) {
				progress, margin = f.Number("t"), f.Number("margin")
				motionAt(tt, start, f)
				if f.Text("event") == "flip" {
					if err := tt.Click("Sync"); err != nil {
						t.Fatal(err)
					}
				}
				if got := controlAccess(t, tt, mygo.RoleSwitch, "Sync").Checked; got != (f.Number("on") == 1) {
					t.Fatalf("%s ms checked=%t", f.Text("ms"), got)
				}
				img := tt.Image()
				for x := 6 * 2; x < 34*2; x++ {
					if got, want := img.RGBAAt(x, 26), img.RGBAAt(x+80, 26); got != want {
						t.Fatalf("%s ms, device x=%d, switch %v, Rust margin %.4f and progress %.6f paint %v", f.Text("ms"), x-8, got, margin, progress, want)
					}
				}
			}
		})
	}
}

func TestQuietReferenceToast(t *testing.T) {
	frames := quietref.Read(t, "toast", 55)
	for _, look := range preset.All() {
		for _, scenario := range []string{"plain", "action", "pause", "dismiss"} {
			t.Run(look.ID+"/"+scenario, func(t *testing.T) {
				var show, dismiss bool
				var id ui.ToastID
				var alpha float32
				// The opposite neutral keeps the full fade visible in either look.
				ground := mygo.RGB(1, 1, 1)
				if look.Mode == token.Dark {
					ground = mygo.RGB(254, 254, 254)
				}
				tt := mygo.NewTesterWith(func(c *mygo.Context) {
					theme.Apply(c, look)
					mygo.Box(c).Fill().Background(ground).Children(func() {
						if show {
							props := ui.ToastProps{}
							if scenario == "action" {
								props.Action = "Undo"
							}
							id = ui.ShowToast(c, "Saved", props)
							show = false
						}
						if dismiss {
							if !ui.DismissToast(c, id) {
								t.Fatal("failed to dismiss the mounted toast")
							}
							dismiss = false
						}
						patch := mygo.Box(c).Absolute().Left(4).Top(40).Size(12, 24).Opacity(alpha)
						theme.Surface(patch, theme.Color(look.Colors.Popover), 3)
					})
					ui.Toaster(c)
				}, 440, 126, mygo.TesterOptions{Now: time.Unix(1, 0)})
				start := tt.Now()
				for _, f := range frames {
					if f.Text("case") != scenario {
						continue
					}
					alpha = f.Number("opacity")
					motionAt(tt, start, f)
					switch f.Text("event") {
					case "show":
						show = true
						tt.Frame()
					case "enter":
						tt.Move(216, 54)
					case "leave":
						tt.Move(430, 114)
					case "dismiss":
						dismiss = true
						tt.Frame()
					}
					if _, visible := tt.AccessByRole(mygo.RoleStatus, "Saved"); visible != (f.Number("present") == 1) {
						t.Fatalf("%s ms toast visible=%t", f.Text("ms"), visible)
					}
					img := tt.Image()
					if got, want := img.RGBAAt(216, 54), img.RGBAAt(10, 54); got != want {
						t.Fatalf("%s ms toast %v, Quiet opacity %.8g paints %v", f.Text("ms"), got, alpha, want)
					}
				}
			})
		}
	}
}

func TestQuietReferenceScroll(t *testing.T) {
	for _, look := range preset.All() {
		t.Run(look.ID, func(t *testing.T) {
			var offset mygo.ScrollState
			var alpha float32
			tt := mygo.NewTesterWith(func(c *mygo.Context) {
				theme.Apply(c, look)
				mygo.Box(c).Fill().Background(theme.Color(look.Colors.Background)).Children(func() {
					ui.ScrollArea(c, &offset, func() { mygo.Box(c).Height(384).Shrink(0) }, ui.ScrollAreaProps{Radius: 8}).Size(160, 120)
					ink := theme.Color(look.Colors.Border)
					if look.Mode == token.Dark {
						ink = theme.Color(look.Colors.Foreground).Alpha(.1)
					}
					mygo.Box(c).Absolute().Left(180).Top(12).Size(10, 16).Background(ink.Alpha(alpha))
				})
			}, 205, 146, mygo.TesterOptions{Now: time.Unix(1, 0)})
			if offset.MaxY != 264 {
				t.Fatalf("fixture did not overflow: %+v", offset)
			}
			start := tt.Now()
			var mismatches int
			var first, last string
			for _, f := range quietref.Read(t, "scroll", 103) {
				alpha = f.Number("opacity")
				motionAt(tt, start, f)
				switch f.Text("event") {
				case "enter":
					tt.Move(35, 60)
				case "leave":
					tt.Move(200, 135)
				}
				img := tt.Image()
				if got, want := img.RGBAAt(155, 18), img.RGBAAt(185, 18); got != want {
					if mismatches == 0 {
						first = fmt.Sprintf("%s ms (thumb %v, Rust opacity %.8g paints %v)", f.Text("ms"), got, alpha, want)
					}
					mismatches++
					last = f.Text("ms")
				}
			}
			if mismatches > 0 {
				t.Fatalf("%d of 103 scroll frames differ, first at %s, last at %s ms", mismatches, first, last)
			}
		})
	}
}
