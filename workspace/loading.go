package workspace

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

const (
	loadShowAfter = 300 * time.Millisecond
	loadFadeIn    = 220 * time.Millisecond
	loadFadeOut   = 420 * time.Millisecond
)

// LoadingState tracks one listing on the UI thread. The zero value is idle.
// Begin when the work starts, even if the host waits for a quick result
// before opening its window (Quiet's first-window wait budget is 150 ms).
// Call Complete when the result arrives, then keep building LoadingVeil or
// LoadingRows while drawing the real content beneath it. The mounted surfaces
// coordinate the fade from the second frame built with those results.
type LoadingState struct {
	started, done    time.Time
	firstFrame, fade time.Time
	adding           bool
}

// Begin starts a new listing. When adding is true the current page and its
// sidebar rows remain visible while a folder is being added.
func (s *LoadingState) Begin(now time.Time, adding bool) {
	*s = LoadingState{started: now, adding: adding}
}

// Active reports whether the host is still listing files, including the
// initial waiting period. Completed results are usable during the exit fade.
func (s *LoadingState) Active() bool { return s != nil && !s.started.IsZero() && s.done.IsZero() }

// Complete freezes the content fade-in at the moment the work finished.
func (s *LoadingState) Complete(now time.Time) {
	if s.Active() {
		s.done = now
	}
}

type loadPhase struct {
	cover, content float32
}

// The startup page is covered immediately. Over an existing folder the cover
// itself enters with the content, and both opacities apply to its children.
func (s *LoadingState) phase(now time.Time) loadPhase {
	if s == nil || s.started.IsZero() {
		return loadPhase{}
	}
	until := now
	if !s.done.IsZero() {
		until = s.done
		if until.Sub(s.started) < loadShowAfter {
			return loadPhase{}
		}
	}
	p := loadPhase{cover: 1, content: loadEase(until.Sub(s.started)-loadShowAfter, loadFadeIn)}
	if !s.fade.IsZero() {
		p.cover -= loadEase(now.Sub(s.fade), loadFadeOut)
	}
	if s.adding {
		p.cover *= p.content
	}
	return p
}

func loadEase(elapsed, duration time.Duration) float32 {
	t := min(1, max(0, float32(elapsed)/float32(duration)))
	return t * t * (3 - 2*t)
}

// Drawn records a workspace frame containing the committed results. The
// mounted loading surfaces call this automatically. A host that draws its own
// list, or replays recorded frames, can supply the same timestamps here.
func (s *LoadingState) Drawn(now time.Time) {
	if s == nil || s.done.IsZero() || !s.fade.IsZero() {
		return
	}
	// Both surfaces and multiple layout passes can share a timestamp. The
	// first result layout must finish before the fade starts, even when the
	// veil's own contribution was too faint to paint.
	if s.firstFrame.IsZero() {
		s.firstFrame = now
	} else if now.After(s.firstFrame) {
		s.fade = now
	}
}

func (s *LoadingState) frame(c *mygo.Context, opt MotionOptions) loadPhase {
	now := opt.now(c)
	s.Drawn(now)
	p := s.phase(now)
	if s.Active() {
		elapsed := now.Sub(s.started)
		if elapsed < loadShowAfter+loadFadeIn {
			opt.redraw(c, max(0, loadShowAfter-elapsed))
		}
	} else if p.cover > 0 {
		opt.redraw(c, 0)
	}
	return p
}

// LoadingProps supplies progress from the listing. A zero Total means the
// folders are still being scanned. Read reaching Total leaves the final
// bookkeeping visible until Complete is called.
type LoadingProps struct {
	Read, Total int
	Motion      MotionOptions
}

// LoadingVeil draws the absolute, pointer-occluding layer over its parent
// page. Build it after the page's content. In Quiet, the default and folder
// pages mount it. A document opened while waiting stays available.
func LoadingVeil(c *mygo.Context, s *LoadingState, props LoadingProps) mygo.Element {
	if !c.Valid() || s == nil {
		return mygo.Element{}
	}
	p := s.frame(c, props.Motion)
	if p.cover <= 0 {
		return mygo.Element{}
	}
	t := theme.Current(c)
	veil := mygo.Box(c).Absolute().Left(0).Right(0).Top(0).Bottom(0).Clip().KeepFocus().
		Background(theme.Color(t.Colors.Background)).Opacity(p.cover).Role(mygo.RoleGroup).Label("文档库载入层").Busy(s.Active())
	if p.content <= 0 {
		return veil
	}
	return veil.Children(func() {
		body := mygo.Column(c).Fill().Gap(14).AlignItems(mygo.Center).Justify(mygo.Center).Opacity(p.content)
		base := theme.Color(t.Colors.Background)
		if t.Mode == token.Light {
			// Quiet's light artwork uses a near-white #fdfdfd ground.
			base = base.Mix(theme.Color(t.Colors.Foreground), .008)
		}
		body.Background(base)
		grain := mygo.Local(body, "loading grain", loadingGrain)
		started := s.started
		body.Draw(func(p *mygo.Painter, r mygo.Rect) {
			paintLoadBackdrop(p, r, props.Motion.seconds(p, started), t, *grain)
		}).Children(func() {
			Spinner(c, started, props.Motion).AccessHidden(true)
			mygo.Text(c, "正在载入文档库").SingleLine().FontSize(t.Geo.Body + 1).FontWeight(500).FixedLineHeight(22).TextColor(theme.Color(t.Colors.Foreground))
			mygo.Text(c, loadProgress(props.Read, props.Total)).Role(mygo.RoleStatus).SingleLine().FontSize(t.Geo.Caption).FixedLineHeight(18).TextColor(theme.Color(t.Colors.MutedForeground))
			if props.Total > 0 {
				read := max(0, min(props.Read, props.Total))
				mygo.Box(c).Width(220).MaxWidthPercent(100).Height(3).Shrink(0).Radius(2).Clip().Background(theme.Color(t.Colors.Muted)).
					Role(mygo.RoleProgress).Label("文档载入进度").Range(0, float64(props.Total), float64(read)).Children(func() {
					mygo.Box(c).Height(3).WidthPercent(100 * float32(read) / float32(props.Total)).Radius(2).Background(theme.Color(t.Colors.Primary))
				})
			}
		})
	})
}

func loadProgress(read, total int) string {
	read = max(0, read)
	if total <= 0 {
		return "已读取 " + groupedCount(read) + " 篇"
	}
	if read >= total {
		return "马上就好…"
	}
	return "正在载入 " + groupedCount(read) + " / " + groupedCount(total) + " 篇"
}

func groupedCount(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// LoadingRows paints just the skeleton of Quiet's initial library list.
// Mount it in the list's viewport above the real rows. The initial load
// covers those rows while waiting. Adding a folder keeps its existing list.
func LoadingRows(c *mygo.Context, s *LoadingState, options ...MotionOptions) mygo.Element {
	if !c.Valid() || s == nil || s.adding {
		return mygo.Element{}
	}
	var opt MotionOptions
	if len(options) > 0 {
		opt = options[0]
	}
	phase := s.frame(c, opt)
	if phase.cover <= 0 {
		return mygo.Element{}
	}
	t := theme.Current(c)
	rows := mygo.Box(c).Absolute().Left(0).Right(0).Top(0).Bottom(0).Clip().AccessHidden(true).
		Background(theme.Color(t.Colors.Sidebar)).Opacity(phase.cover)
	if phase.content > 0 {
		started := s.started
		ink := theme.Color(t.Colors.Foreground).Alpha(.045)
		rows.Draw(func(p *mygo.Painter, r mygo.Rect) {
			sec := opt.seconds(p, started)
			p.Fill(mygo.Rect{X: r.X + 10, Y: r.Y + 16, W: 56, H: 8}, ink.Alpha(1.8*phase.content), 4)
			for i, width := range [...]float32{.62, .48, .74, .55, .68, .41, .58, .71, .46, .64, .52, .38} {
				y := r.Y + 36 + float32(i)*36
				if y >= r.Y+r.H {
					break
				}
				lit := float32(.5 + .5*math.Cos(2*math.Pi*(sec*.6-float64(i)*.07)))
				fill := ink.Alpha((1.4 + .9*lit) * phase.content)
				p.Fill(mygo.Rect{X: r.X + 10, Y: y + 9, W: 16, H: 16}, fill, 4)
				p.Fill(mygo.Rect{X: r.X + 36, Y: y + 12.5, W: max(0, r.W-52) * width, H: 9}, fill, 4.5)
			}
		})
	}
	return rows
}

// seconds drives painted loops independently of layout. Reducing motion still
// shows counts, handoff and opacity transitions, with the decorative loops at rest.
func (o MotionOptions) seconds(p *mygo.Painter, started time.Time) float64 {
	if o.ReducedMotion || p.Preferences().ReduceMotion {
		return 0
	}
	at := o.At
	if at.IsZero() {
		at = p.Now()
		p.AnimationFrame()
	}
	return max(0, at.Sub(started).Seconds())
}

// Spinner draws Quiet's three 3-point bars, staggered by 0.18 of their 800 ms
// cycle. Pass a zero start to measure from this element's first frame.
func Spinner(c *mygo.Context, started time.Time, options ...MotionOptions) mygo.Element {
	bars := mygo.Box(c).Size(15, 14).Shrink(0)
	if !bars.Valid() {
		return bars
	}
	var opt MotionOptions
	if len(options) > 0 {
		opt = options[0]
	}
	if started.IsZero() {
		started = *mygo.Local(bars, "spinner start", func() time.Time { return opt.now(c) })
	}
	ink := theme.Color(theme.Current(c).Colors.Foreground)
	return bars.Role(mygo.RoleStatus).Label("正在载入").Draw(func(p *mygo.Painter, r mygo.Rect) {
		sec := opt.seconds(p, started)
		for i := range 3 {
			wave := float32(.5 + .5*math.Sin(2*math.Pi*(sec*1.25-float64(i)*.18)))
			h := 5 + 9*wave
			p.Fill(mygo.Rect{X: r.X + float32(i*6), Y: r.Y + (14-h)/2, W: 3, H: h}, ink.Alpha(.55+.45*wave), 1.5)
		}
	})
}

// The seven patches and their independent loops are the measured hillside
// artwork from loading.rs. All are circular shadows with sigma 0.45 diameters.
func paintLoadBackdrop(p *mygo.Painter, r mygo.Rect, sec float64, t *token.Theme, grain *mygo.Bitmap) {
	// The normalized circular case of GPUI's blurred_rounded_rect (erf7),
	// sampled from the center to the outer radius plus three sigmas.
	profile := [...]float32{.43677, .41733, .36356, .28781, .20600, .13262, .07653, .03936, .01788, .00716, .00258, .00087}
	var stops [len(profile)]mygo.GradientStop
	for i, patch := range [...]struct {
		x, y, diameter, strength, xPeriod, yPeriod float64
		rgb                                        uint32
	}{
		{.12, .08, .48, .50, 23, 31, 0x4f97ea}, {.50, .02, .46, .42, 37, 27, 0x4793e6},
		{.86, .10, .46, .50, 33, 25, 0x4f97ea}, {.16, .60, .30, .80, 41, 29, 0xc5dabd},
		{.10, .98, .50, .70, 29, 19, 0xb1c78d}, {.52, 1.04, .50, .62, 31, 23, 0xb1c78d},
		{.92, .96, .50, .55, 27, 35, 0x95b676},
	} {
		phase := float64(i) * 1.7
		x := r.X + r.W*float32(patch.x+.08*math.Sin(2*math.Pi*sec/patch.xPeriod+phase))
		y := r.Y + r.H*float32(patch.y+.05*math.Cos(2*math.Pi*sec/patch.yPeriod+phase))
		d := r.W * float32(patch.diameter*(1+.10*math.Sin(2*math.Pi*sec/(patch.xPeriod+patch.yPeriod)+phase)))
		strength := float32(patch.strength)
		if t.Mode == token.Dark {
			strength = .16
		}
		ink := mygo.RGB(uint8(patch.rgb>>16), uint8(patch.rgb>>8), uint8(patch.rgb))
		for j, alpha := range profile {
			stops[j] = mygo.GradientStop{At: float32(j) / float32(len(profile)-1), Color: ink.Alpha(strength * alpha)}
		}
		extent := d * (.5 + 3*.45)
		p.FillRadialGradient(mygo.Rect{X: x - extent, Y: y - extent, W: 2 * extent, H: 2 * extent}, mygo.RadialGradient{Radius: extent, Stops: stops[:]}, 0)
	}
	for y := r.Y; y < r.Y+r.H; y += grainTile {
		for x := r.X; x < r.X+r.W; x += grainTile {
			p.Image(grain, mygo.Rect{X: x, Y: y, W: grainTile, H: grainTile}, mygo.Contain)
		}
	}
}

const grainTile = 320

func loadingGrain() *mygo.Bitmap {
	img := image.NewNRGBA(image.Rect(0, 0, grainTile, grainTile))
	seed := uint32(0x9e3779b9)
	for i := 0; i < len(img.Pix); i += 4 {
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		v := float32(seed>>24)/255*2 - 1
		if v < 0 {
			img.Pix[i+3] = uint8(-v * 9)
		} else {
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 255, 255, 255, uint8(v*70)
		}
	}
	return mygo.NewBitmap(img)
}

// UpdateStage selects the visible operation in Quiet's update pill.
type UpdateStage uint8

const (
	UpdateHidden UpdateStage = iota
	UpdateAvailable
	UpdateDownloading
	UpdateReady
	UpdateInstalling
)

// UpdatePillProps is supplied by the updater. Progress is a fraction [0,1].
// Started is optional and can share a clock with other download feedback.
type UpdatePillProps struct {
	Stage    UpdateStage
	Progress float64
	Started  time.Time
	Motion   MotionOptions
}

// UpdatePill returns a button for 更新 and 重启更新. Its Clicked method reports
// activation only in those two stages. Downloading exposes a fixed-width
// progress meter, and installing a status, until the host changes Stage.
func UpdatePill(c *mygo.Context, props UpdatePillProps) mygo.Element {
	if !c.Valid() || props.Stage < UpdateAvailable || props.Stage > UpdateInstalling {
		return mygo.Element{}
	}
	t := theme.Current(c)
	var pill mygo.Element
	var label string
	ink := theme.Color(t.Colors.MutedForeground)
	fill := theme.Color(t.Colors.Foreground).Alpha(.045)
	switch props.Stage {
	case UpdateAvailable, UpdateReady:
		label = "更新"
		if props.Stage == UpdateReady {
			label = "重启更新"
		}
		pill = mygo.ButtonBase(c).Label(label).Cursor(mygo.CursorPointer)
		fill, ink = theme.Color(t.Colors.Primary), theme.Color(t.Colors.PrimaryForeground)
		if pill.Hovered() {
			pill.Opacity(.9)
		}
	case UpdateDownloading:
		fraction := max(0, min(1, props.Progress))
		if math.IsNaN(fraction) {
			fraction = 0
		}
		label = fmt.Sprintf("%.0f%%", 100*fraction)
		pill = mygo.Box(c).Width(56).Role(mygo.RoleProgress).Label("更新下载进度").Range(0, 100, 100*fraction).Disabled(true).DimDisabled(false)
		started := props.Started
		if started.IsZero() {
			started = *mygo.Local(pill, "wave start", func() time.Time { return props.Motion.now(c) })
		}
		waveInk := theme.Color(t.Colors.Primary).Alpha(.18)
		pill.Draw(func(p *mygo.Painter, r mygo.Rect) {
			sec := float64(0)
			if fraction > 0 && fraction < 1 {
				sec = props.Motion.seconds(p, started)
			}
			paintWave(p, r, fraction, sec, waveInk)
		})
	case UpdateInstalling:
		label = "即将更新"
		pill = mygo.Box(c).Role(mygo.RoleStatus).Label(label).Disabled(true).DimDisabled(false)
	}
	return pill.Height(24).MinWidth(0).AlignSelf(mygo.Start).PaddingX(10).Justify(mygo.Center).AlignItems(mygo.Center).
		Radius(12).Background(fill).Clip().Children(func() {
		mygo.Text(c, label).SingleLine().FontSize(t.Geo.Caption).FontWeight(500).TextColor(ink)
	})
}

func paintWave(p *mygo.Painter, r mygo.Rect, fraction, sec float64, ink mygo.Color) {
	if fraction <= 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	if fraction >= 1 {
		p.Fill(r, ink, r.H/2)
		return
	}
	const steps = 24
	radius := float64(r.H) / 2
	var path mygo.Path
	for i := 0; i <= steps; i++ {
		v := float64(r.H) * float64(i) / steps
		wall := math.Sqrt(max(0, radius*radius-(v-radius)*(v-radius)))
		edge := float64(r.W)*fraction + 2*math.Sin(2*math.Pi*v/float64(r.H)-sec*5)
		x := r.X + float32(max(radius-wall, min(float64(r.W)-radius+wall, edge)))
		if i == 0 {
			path.MoveTo(x, r.Y)
		} else {
			path.LineTo(x, r.Y+float32(v))
		}
	}
	for i := steps; i >= 0; i-- {
		v := float64(r.H) * float64(i) / steps
		wall := math.Sqrt(max(0, radius*radius-(v-radius)*(v-radius)))
		path.LineTo(r.X+float32(radius-wall), r.Y+float32(v))
	}
	p.FillPath(path.Close(), ink)
}
