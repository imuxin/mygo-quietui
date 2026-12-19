package workspace

import (
	"bytes"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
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
	props := mygo.NewSignal(LoadingProps{Read: 3214, Total: 15000})
	var ctx *mygo.Context
	v := mygo.NewTesterWith(func() {
		ctx = mygo.Current()
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(120, 16, 70))).Children(func() {
			ui.Button("打开文档").OnClick(func() {
				clicks++
			})
			mygo.Dynamic(func() {
				LoadingVeil(&load, props.Get())
			})
		})
	}, 270, 170, mygo.TesterOptions{Now: start})
	guardTester(t, v)
	covered := func() bool { _, ok := v.AccessByRole(mygo.RoleGroup, "文档库载入层"); return ok }
	clickDoc := func() {
		t.Helper()
		r, ok := v.Find("打开文档")
		if !ok {
			t.Fatal("underlying document is missing")
		}
		v.ClickAt(mygo.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	}
	if !covered() || v.HasText("正在载入文档库") || v.Image().RGBAAt(260, 160) != (color.RGBA{255, 255, 255, 255}) {
		t.Fatal("startup must show only the page-colored cover")
	}
	clickDoc()
	if clicks != 0 {
		t.Fatal("covered page took a pointer click")
	}
	advanceTo(v, ctx, start.Add(299*time.Millisecond))
	load.Complete(ctx.Now())
	v.Frame()
	if covered() || v.HasText("正在载入文档库") {
		t.Fatal("a quick listing flashed its indicator or faded out")
	}
	clickDoc()
	if clicks != 1 {
		t.Fatal("completed page still occludes the pointer")
	}

	start = ctx.Now()
	load.Begin(start, true)
	v.Frame()
	advanceTo(v, ctx, start.Add(283*time.Millisecond))
	clickDoc() // advances 16 ms -> start + 299ms
	if covered() || clicks != 2 {
		t.Fatal("adding a folder hid the existing page before the show threshold")
	}
	advanceTo(v, ctx, start.Add(410*time.Millisecond)) // 300ms threshold + 110ms (halfway of 220ms fade-in)
	p := load.phase(ctx.Now())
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
	completeAt := start.Add(410 * time.Millisecond)
	load.Complete(completeAt)
	if load.Active() {
		t.Fatal("results remained busy while fading")
	}
	at := completeAt.Add(600 * time.Millisecond)
	setProps := func(read int, sample time.Time) {
		props.Set(LoadingProps{Read: read, Total: 15000, Motion: MotionOptions{At: sample}})
		v.Frame()
	}
	setProps(15000, at)
	if !v.HasText("马上就好…") || load.firstFrame != at || !load.fade.IsZero() || load.phase(at) != p {
		t.Fatalf("first committed frame consumed the fade: %+v, phase %+v", load, load.phase(at))
	}
	at = at.Add(17 * time.Millisecond)
	setProps(15000, at)
	if load.fade != at || load.phase(at) != p {
		t.Fatal("the fade must start on the second result frame")
	}
	setProps(15000, at.Add(210*time.Millisecond))
	if got := load.phase(at.Add(210 * time.Millisecond)); got.cover != .25 || got.content != .5 || !covered() {
		t.Fatalf("halfway out: %+v", got)
	}
	setProps(15000, at.Add(420*time.Millisecond))
	if covered() || v.HasText("马上就好…") || v.Image().RGBAAt(260, 160) != (color.RGBA{120, 16, 70, 255}) {
		t.Fatal("420 ms exit did not uncover the page")
	}
	// A folder returned just after the threshold can be below the painter's
	// opacity cutoff. It still has to give the pointer back after handoff.
	start = at.Add(420 * time.Millisecond)
	load.Begin(start, true)
	t1 := start.Add(301 * time.Millisecond)
	load.Complete(t1)
	setProps(15000, t1)
	t2 := t1.Add(17 * time.Millisecond)
	setProps(15000, t2)
	setProps(15000, t2.Add(420*time.Millisecond))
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
	sample := mygo.NewSignal(MotionOptions{At: start.Add(time.Second)})
	v := mygo.NewTesterWith(func() {
		theme.Apply(look)
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255))).Children(func() {
			mygo.Dynamic(func() {
				Spinner(start, sample.Get())
			})
			mygo.Column().Style(s.Width(s.Fill), s.Height(120)).Children(func() {
				mygo.Dynamic(func() {
					LoadingRows(&load, sample.Get())
				})
			})
		})
	}, 165, 150, mygo.TesterOptions{Now: start})
	guardTester(t, v)
	setSample := func(o MotionOptions) {
		sample.Set(o)
		v.Frame()
	}
	setSample(MotionOptions{At: start.Add(800 * time.Millisecond)})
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
	setSample(MotionOptions{At: start.Add(time.Second)})
	checkBars(time.Second)
	setSample(MotionOptions{At: start.Add(1633 * time.Millisecond)})
	if next := v.Image().RGBAAt(18, 68); next == firstRow {
		t.Fatalf("skeleton sweep never changed at its first document glyph (%+v)", next)
	}
	setSample(MotionOptions{At: start.Add(1633 * time.Millisecond), ReducedMotion: true})
	checkBars(0)
	still := bytes.Clone(v.Image().Pix)
	setSample(MotionOptions{At: start.Add(3633 * time.Millisecond), ReducedMotion: true})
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
	props := mygo.NewSignal(UpdatePillProps{Stage: UpdateAvailable, Started: start, Progress: .5, Motion: MotionOptions{At: start}})
	var actions int
	v := mygo.NewTesterWith(func() {
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255)), s.Padding(4)).Children(func() {
			mygo.Dynamic(func() {
				UpdatePill(props.Get()).OnClick(func() {
					actions++
				})
			})
		})
	}, 120, 40, mygo.TesterOptions{Now: start})
	guardTester(t, v)
	if err := v.Click("更新"); err != nil {
		t.Fatal(err)
	}
	cur := props.Peek()
	cur.Stage = UpdateDownloading
	props.Set(cur)
	v.Frame()
	n, ok := v.AccessByRole(mygo.RoleProgress, "更新下载进度")
	if !ok || n.Bounds.W != 56 || n.Bounds.H != 24 || n.Now != 50 || !v.HasText("50%") {
		t.Fatalf("downloading pill %+v", n)
	}
	v.ClickAt(mygo.Point{X: n.Bounds.X + 12, Y: n.Bounds.Y + 12})
	if actions != 1 {
		t.Fatal("download in progress started another action")
	}
	first := bytes.Clone(v.Image().Pix)
	cur.Motion.At = start.Add(628 * time.Millisecond)
	props.Set(cur)
	v.Frame()
	if bytes.Equal(first, v.Image().Pix) {
		t.Fatal("the 2 point wave at fixed progress did not drift down the edge")
	}
	v.SetPreferences(mygo.Preferences{ReduceMotion: true})
	if !bytes.Equal(first, v.Image().Pix) {
		t.Fatal("the reduced-motion wave did not return to its resting pose")
	}
	cur.Progress = 1
	props.Set(cur)
	v.Frame()
	if !v.HasText("100%") {
		t.Fatal("download did not reach its full capsule")
	}
	cur.Stage = UpdateReady
	props.Set(cur)
	v.Frame()
	if err := v.Click("重启更新"); err != nil {
		t.Fatal(err)
	}
	v.Key(0, mygo.KeyEnter)
	if actions != 3 {
		t.Fatalf("pointer and keyboard restart activations, actions=%d", actions)
	}
	cur.Stage = UpdateInstalling
	props.Set(cur)
	v.Frame()
	if _, ok := v.AccessByRole(mygo.RoleStatus, "即将更新"); !ok {
		t.Fatal("installation status missing")
	}
	v.ClickAt(mygo.Point{X: n.Bounds.X + 12, Y: n.Bounds.Y + 12})
	if actions != 3 {
		t.Fatal("installation accepted a second request")
	}
}
