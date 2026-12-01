package workspace

import (
	"bytes"
	"image/color"
	"math"
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
	"github.com/imuxin/mygo-quietui/ui"
)

func TestLoadingWaitCoverProgressAndHandoff(t *testing.T) {
	start := time.Unix(100, 0)
	var load LoadingState
	var clicks int
	load.Begin(start, false)
	props := LoadingProps{Read: 3214, Total: 15000}
	v := mygo.NewTesterWith(func(c *mygo.Context) {
		mygo.Column(c).Fill().Background(mygo.RGB(120, 16, 70)).Children(func() {
			if ui.Button(c, "打开文档").Clicked() {
				clicks++
			}
			LoadingVeil(c, &load, props)
		})
	}, 270, 170, mygo.TesterOptions{Now: start})
	covered := func() bool { _, ok := v.AccessByRole(mygo.RoleGroup, "文档库载入层"); return ok }
	clickDoc := func() {
		t.Helper()
		r, ok := v.Find("打开文档")
		if !ok {
			t.Fatal("underlying document is missing")
		}
		v.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	}
	if !covered() || v.HasText("正在载入文档库") || v.Image().RGBAAt(260, 160) != (color.RGBA{255, 255, 255, 255}) {
		t.Fatal("startup must show only the page-colored cover")
	}
	clickDoc()
	if clicks != 0 {
		t.Fatal("covered page took a pointer click")
	}
	v.Advance(299 * time.Millisecond)
	load.Complete(v.Now())
	v.Frame()
	if covered() || v.HasText("正在载入文档库") {
		t.Fatal("a quick listing flashed its indicator or faded out")
	}
	clickDoc()
	if clicks != 1 {
		t.Fatal("completed page still occludes the pointer")
	}

	start = v.Now()
	load.Begin(start, true)
	v.Frame()
	v.Advance(299 * time.Millisecond)
	clickDoc()
	if covered() || clicks != 2 {
		t.Fatal("adding a folder hid the existing page before the show threshold")
	}
	v.Advance(111 * time.Millisecond)
	v.Frame()
	p := load.phase(v.Now())
	if !covered() || p.cover != .5 || p.content != .5 || !v.HasText("正在载入 3,214 / 15,000 篇") {
		t.Fatalf("halfway into added-folder veil: %+v, texts %q", p, v.Texts())
	}
	bar, ok := v.AccessByRole(mygo.RoleProgress, "文档载入进度")
	if !ok || bar.Now != 3214 || bar.Max != 15000 || bar.Bounds.W != 220 || bar.Bounds.H != 3 {
		t.Fatalf("progress bar %+v", bar)
	}
	clickDoc()
	if clicks != 2 {
		t.Fatal("a visible added-folder veil let a document click through")
	}
	// Finishing freezes the partially shown content. The second actual
	// draw with the result starts the exit, even if commit/layout took 600 ms.
	load.Complete(v.Now())
	if load.Active() {
		t.Fatal("results remained busy while fading")
	}
	at := v.Now().Add(600 * time.Millisecond)
	props.Motion.At = at
	props.Read = 15000
	v.Frame()
	if !v.HasText("马上就好…") || load.firstFrame != at || !load.fade.IsZero() || load.phase(at) != p {
		t.Fatalf("first committed frame consumed the fade: %+v, phase %+v", load, load.phase(at))
	}
	at = at.Add(17 * time.Millisecond)
	props.Motion.At = at
	v.Frame()
	if load.fade != at || load.phase(at) != p {
		t.Fatal("the fade must start on the second result frame")
	}
	props.Motion.At = at.Add(210 * time.Millisecond)
	v.Frame()
	if got := load.phase(props.Motion.At); got.cover != .25 || got.content != .5 || !covered() {
		t.Fatalf("halfway out: %+v", got)
	}
	props.Motion.At = at.Add(420 * time.Millisecond)
	v.Frame()
	if covered() || v.HasText("马上就好…") || v.Image().RGBAAt(260, 160) != (color.RGBA{120, 16, 70, 255}) {
		t.Fatal("420 ms exit did not uncover the page")
	}
	// A folder returned just after the threshold can be below the painter's
	// opacity cutoff. It still has to give the pointer back after handoff.
	start = props.Motion.At
	load.Begin(start, true)
	props.Motion.At = start.Add(301 * time.Millisecond)
	load.Complete(props.Motion.At)
	v.Frame()
	props.Motion.At = props.Motion.At.Add(17 * time.Millisecond)
	v.Frame()
	props.Motion.At = props.Motion.At.Add(420 * time.Millisecond)
	v.Frame()
	if covered() {
		t.Fatal("nearly transparent veil kept the page covered")
	}
}

func TestLoadingSpinnerAndRowsUseTheFrameClock(t *testing.T) {
	start := time.Unix(100, 0)
	look := preset.Light().Clone()
	look.Colors.Foreground = token.RGB(0, 0, 0)
	var load LoadingState
	load.Begin(start, false)
	sample := MotionOptions{At: start.Add(time.Second)}
	v := mygo.NewTesterWith(func(c *mygo.Context) {
		theme.Apply(c, look)
		mygo.Column(c).Fill().Background(mygo.RGB(255, 255, 255)).Children(func() {
			Spinner(c, start, sample)
			mygo.Column(c).FillWidth().Height(120).Children(func() { LoadingRows(c, &load, sample) })
		})
	}, 165, 150, mygo.TesterOptions{Now: start})
	sample.At = start.Add(800 * time.Millisecond)
	v.Frame()
	r, ok := v.Find("正在载入")
	if !ok || r.W != 15 || r.H != 14 {
		t.Fatalf("spinner %+v", r)
	}
	barPixel := func(i int) color.RGBA { return v.Image().RGBAAt(int(r.X)+1+i*6, int(r.Y)+7) }
	checkBars := func(elapsed time.Duration) {
		t.Helper()
		for i := range 3 {
			wave := .5 + .5*math.Sin(2*math.Pi*(elapsed.Seconds()*1.25-float64(i)*.18))
			want := 255 * (1 - (.55 + .45*wave))
			if pixel := barPixel(i); math.Abs(float64(pixel.R)-want) > 3 {
				t.Fatalf("%s bar %d, center %v want gray %.0f", elapsed, i, pixel, want)
			}
		}
	}
	checkBars(800 * time.Millisecond)
	firstRow := v.Image().RGBAAt(18, 68)
	sample.At = start.Add(time.Second)
	v.Frame()
	checkBars(time.Second)
	sample.At = sample.At.Add(633 * time.Millisecond)
	v.Frame()
	if next := v.Image().RGBAAt(18, 68); next == firstRow {
		t.Fatalf("skeleton sweep never changed at its first document glyph (%+v)", next)
	}
	sample.ReducedMotion = true
	v.Frame()
	checkBars(0)
	still := bytes.Clone(v.Image().Pix)
	sample.At = sample.At.Add(2 * time.Second)
	v.Frame()
	if !bytes.Equal(still, v.Image().Pix) {
		t.Fatal("reduced motion kept the skeleton or spinner moving")
	}
	load.Begin(start, true)
	v.Frame()
	if got := v.Image().RGBAAt(18, 68); got != (color.RGBA{255, 255, 255, 255}) {
		t.Fatalf("folder addition rendered startup skeleton: %v", got)
	}
}

func TestUpdatePillDownloadWaveAndActivation(t *testing.T) {
	start := time.Unix(100, 0)
	props := UpdatePillProps{Stage: UpdateAvailable, Started: start, Progress: .5, Motion: MotionOptions{At: start}}
	var actions int
	v := mygo.NewTesterWith(func(c *mygo.Context) {
		mygo.Column(c).Fill().Background(mygo.RGB(255, 255, 255)).Padding(4).Children(func() {
			if UpdatePill(c, props).Clicked() {
				actions++
			}
		})
	}, 120, 40, mygo.TesterOptions{Now: start})
	if err := v.Click("更新"); err != nil {
		t.Fatal(err)
	}
	props.Stage = UpdateDownloading
	v.Frame()
	n, ok := v.AccessByRole(mygo.RoleProgress, "更新下载进度")
	if !ok || n.Bounds.W != 56 || n.Bounds.H != 24 || n.Now != 50 || !v.HasText("50%") {
		t.Fatalf("downloading pill %+v", n)
	}
	v.ClickAt(n.Bounds.X+12, n.Bounds.Y+12)
	if actions != 1 {
		t.Fatal("download in progress started another action")
	}
	first := bytes.Clone(v.Image().Pix)
	props.Motion.At = start.Add(628 * time.Millisecond)
	v.Frame()
	if bytes.Equal(first, v.Image().Pix) {
		t.Fatal("the 2 point wave at fixed progress did not drift down the edge")
	}
	v.SetPreferences(mygo.Preferences{ReduceMotion: true})
	if !bytes.Equal(first, v.Image().Pix) {
		t.Fatal("the reduced-motion wave did not return to its resting pose")
	}
	props.Progress = 1
	v.Frame()
	if !v.HasText("100%") {
		t.Fatal("download did not reach its full capsule")
	}
	props.Stage = UpdateReady
	v.Frame()
	if err := v.Click("重启更新"); err != nil {
		t.Fatal(err)
	}
	v.Key(0, mygo.KeyEnter)
	if actions != 3 {
		t.Fatalf("pointer and keyboard restart activations, actions=%d", actions)
	}
	props.Stage = UpdateInstalling
	v.Frame()
	if _, ok := v.AccessByRole(mygo.RoleStatus, "即将更新"); !ok {
		t.Fatal("installation status missing")
	}
	v.ClickAt(n.Bounds.X+12, n.Bounds.Y+12)
	if actions != 3 {
		t.Fatal("installation accepted a second request")
	}
}
