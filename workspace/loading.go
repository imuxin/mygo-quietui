package workspace

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/egoist/mygo/style"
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
// Call Complete when the result arrives, then keep LoadingVeil or LoadingRows
// mounted above the real content. The mounted surfaces coordinate the fade
// from the second frame drawn with those results.
type LoadingState struct {
	ver              *mygo.Signal[uint64]
	started, done    time.Time
	firstFrame, fade time.Time
	adding           bool
}

func (s *LoadingState) ensure() {
	if s.ver == nil {
		s.ver = mygo.NewSignal[uint64](0)
	}
}

func (s *LoadingState) bump() {
	s.ensure()
	s.ver.Set(s.ver.Peek() + 1)
}

// Begin starts a new listing. When adding is true the current page and its
// sidebar rows remain visible while a folder is being added.
func (s *LoadingState) Begin(now time.Time, adding bool) {
	if s == nil {
		return
	}
	s.started = now
	s.done = time.Time{}
	s.firstFrame = time.Time{}
	s.fade = time.Time{}
	s.adding = adding
	s.bump()
}

// Active reports whether the host is still listing files, including the
// initial waiting period. Completed results are usable during the exit fade.
func (s *LoadingState) Active() bool { return s != nil && !s.started.IsZero() && s.done.IsZero() }

// Complete freezes the content fade-in at the moment the work finished.
func (s *LoadingState) Complete(now time.Time) {
	if s.Active() {
		s.done = now
		s.bump()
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

func driveLoading(c *mygo.Context, s *LoadingState, opt MotionOptions, skipAdding bool, apply func(loadPhase, bool)) {
	s.ensure()
	var cancelWait func()
	clearWait := func() {
		if cancelWait != nil {
			cancelWait()
			cancelWait = nil
		}
	}
	var loop *mygo.FrameLoop
	var step func(now time.Time, draw bool) bool
	step = func(now time.Time, draw bool) bool {
		if skipAdding && s.adding {
			clearWait()
			apply(loadPhase{}, false)
			return false
		}
		if draw {
			s.Drawn(now)
		}
		p := s.phase(now)
		apply(p, s.Active())
		if !opt.At.IsZero() {
			return false
		}
		if s.Active() {
			elapsed := now.Sub(s.started)
			if elapsed < loadShowAfter {
				clearWait()
				wait := loadShowAfter - elapsed
				cancelWait = c.After(wait, func() {
					cancelWait = nil
					if step(opt.now(), true) && loop != nil {
						loop.Start()
					}
				})
				return false
			}
			clearWait()
			return elapsed < loadShowAfter+loadFadeIn
		}
		clearWait()
		return p.cover > 0
	}

	loop = mygo.OnFrame(func(f mygo.Frame) bool {
		return step(f.Now, true)
	})
	first := true
	mygo.Watch(s.ver.Get, func(v, prev uint64) {
		if first {
			first = false
			if !step(opt.now(), true) {
				loop.Stop()
			}
			return
		}
		if v == prev {
			return
		}
		if !opt.At.IsZero() {
			step(opt.At, false)
			return
		}
		// Never advance Drawn synchronously inside Complete; let the next
		// frame record firstFrame/fade once real content has been committed.
		if step(opt.now(), false) {
			loop.Start()
		} else {
			loop.Stop()
		}
	})
	mygo.OnCleanup(func() {
		clearWait()
		loop.Stop()
	})
}

func isBrightSurface(c style.Color) bool {
	return 299*int(c.R)+587*int(c.G)+114*int(c.B) >= 128000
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
func LoadingVeil(s *LoadingState, props LoadingProps) mygo.Element {
	c := mygo.Current()
	if c == nil || s == nil {
		return mygo.Element{}
	}
	phaseSig := mygo.NewSignal(loadPhase{})
	busySig := mygo.NewSignal(s.Active())
	driveLoading(c, s, props.Motion, false, func(p loadPhase, active bool) {
		phaseSig.Set(p)
		busySig.Set(active)
	})
	coverVisible := mygo.NewMemo(func() bool { return phaseSig.Get().cover > 0 })
	contentVisible := mygo.NewMemo(func() bool { return phaseSig.Get().content > 0 })
	getTheme := theme.Bound()

	host := mygo.Box().Style(
		style.Position(style.Absolute),
		style.Left(0),
		style.Right(0),
		style.Top(0),
		style.Bottom(0),
	).PassThrough(func() bool { return !coverVisible.Get() }).IgnoreInput(func() bool { return !coverVisible.Get() })

	return host.Children(func() {
		mygo.Show(coverVisible, func() {
			veil := mygo.Box().Style(
				style.Position(style.Absolute),
				style.Left(0),
				style.Right(0),
				style.Top(0),
				style.Bottom(0),
				style.Overflow(style.Clip),
				style.Background(func() style.Color { return theme.Color(getTheme().Colors.Background) }),
				mygo.LiveOpacity(func() float32 { return phaseSig.Get().cover }),
			).KeepFocus().Role(mygo.RoleGroup).Label("文档库载入层").Busy(busySig)

			veil.Children(func() {
				mygo.Show(contentVisible, func() {
					grain := sharedLoadingGrain()
					started := s.started
					body := mygo.Column().Style(
						style.Width(style.Fill),
						style.Height(style.Fill),
						style.Gap(14),
						style.Align(style.Center),
						style.Justify(style.Center),
						style.Background(func() style.Color {
							t := getTheme()
							base := theme.Color(t.Colors.Background)
							if isBrightSurface(base) {
								// Quiet's bright artwork uses a near-white #fdfdfd ground.
								base = base.MixOklab(theme.Color(t.Colors.Foreground), .008)
							}
							return base
						}),
						mygo.LiveOpacity(func() float32 { return phaseSig.Get().content }),
					).Draw(func(p *mygo.Painter, r mygo.Rect) {
						paintLoadBackdrop(p, r, props.Motion.seconds(p, started), mygo.Untrack(getTheme), grain)
					})
					body.Children(func() {
						Spinner(started, props.Motion).AccessHidden(true)
						mygo.Text("正在载入文档库").Style(
							style.SingleLine(true),
							style.FontWeight(500),
							style.FixedLineHeight(22),
							style.Dynamic(func() style.Attr {
								t := getTheme()
								return style.Of(
									style.FontSize(t.Geo.Body+1),
									style.TextColor(theme.Color(t.Colors.Foreground)),
								)
							}),
						)
						mygo.Text(loadProgress(props.Read, props.Total)).Role(mygo.RoleStatus).Style(
							style.SingleLine(true),
							style.FixedLineHeight(18),
							style.Dynamic(func() style.Attr {
								t := getTheme()
								return style.Of(
									style.FontSize(t.Geo.Caption),
									style.TextColor(theme.Color(t.Colors.MutedForeground)),
								)
							}),
						)
						if props.Total > 0 {
							read := max(0, min(props.Read, props.Total))
							mygo.Box().Style(
								style.Width(220),
								style.MaxWidth(style.Percent(100)),
								style.Height(3),
								style.NoShrink(true),
								style.Radius(2),
								style.Overflow(style.Clip),
								style.Background(func() style.Color { return theme.Color(getTheme().Colors.Muted) }),
							).Role(mygo.RoleProgress).Label("文档载入进度").Range(0, float64(props.Total), float64(read)).Children(func() {
								mygo.Box().Style(
									style.Height(3),
									style.Width(style.Percent(100*float32(read)/float32(props.Total))),
									style.Radius(2),
									style.Background(func() style.Color { return theme.Color(getTheme().Colors.Primary) }),
								)
							})
						}
					})
				})
			})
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
func LoadingRows(s *LoadingState, options ...MotionOptions) mygo.Element {
	c := mygo.Current()
	if c == nil || s == nil {
		return mygo.Element{}
	}
	var opt MotionOptions
	if len(options) > 0 {
		opt = options[0]
	}
	phaseSig := mygo.NewSignal(loadPhase{})
	driveLoading(c, s, opt, true, func(p loadPhase, _ bool) {
		phaseSig.Set(p)
	})
	coverVisible := mygo.NewMemo(func() bool { return phaseSig.Get().cover > 0 })
	getTheme := theme.Bound()

	host := mygo.Box().Style(
		style.Position(style.Absolute),
		style.Left(0),
		style.Right(0),
		style.Top(0),
		style.Bottom(0),
	).PassThrough(true).IgnoreInput(true).AccessHidden(true)

	return host.Children(func() {
		mygo.Show(coverVisible, func() {
			var contentAlpha float32
			rows := mygo.Box().Style(
				style.Position(style.Absolute),
				style.Left(0),
				style.Right(0),
				style.Top(0),
				style.Bottom(0),
				style.Overflow(style.Clip),
				style.Background(func() style.Color { return theme.Color(getTheme().Colors.Sidebar) }),
				mygo.LiveOpacity(func() float32 { return phaseSig.Get().cover }),
			).AccessHidden(true)
			mygo.Effect(func() {
				contentAlpha = phaseSig.Get().content
				rows.Repaint()
			})
			rows.Draw(func(p *mygo.Painter, r mygo.Rect) {
				if contentAlpha <= 0 {
					return
				}
				ink := theme.Color(mygo.Untrack(getTheme).Colors.Foreground).Alpha(.045)
				sec := opt.seconds(p, s.started)
				p.Fill(mygo.Rect{X: r.X + 10, Y: r.Y + 16, W: 56, H: 8}, ink.Alpha(1.8*contentAlpha), 4)
				for i, width := range [...]float32{.62, .48, .74, .55, .68, .41, .58, .71, .46, .64, .52, .38} {
					y := r.Y + 36 + float32(i)*36
					if y >= r.Y+r.H {
						break
					}
					lit := float32(.5 + .5*math.Cos(2*math.Pi*(sec*.6-float64(i)*.07)))
					fill := ink.Alpha((1.4 + .9*lit) * contentAlpha)
					p.Fill(mygo.Rect{X: r.X + 10, Y: y + 9, W: 16, H: 16}, fill, 4)
					p.Fill(mygo.Rect{X: r.X + 36, Y: y + 12.5, W: max(0, r.W-52) * width, H: 9}, fill, 4.5)
				}
			})
		})
	})
}

// seconds drives painted loops independently of layout. Reducing motion still
// shows counts, handoff and opacity transitions, with the decorative loops at rest.
func (o MotionOptions) seconds(p *mygo.Painter, started time.Time) float64 {
	if o.ReducedMotion || p.ReduceMotion() {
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
func Spinner(started time.Time, options ...MotionOptions) mygo.Element {
	c := mygo.Current()
	if c == nil {
		return mygo.Element{}
	}
	var opt MotionOptions
	if len(options) > 0 {
		opt = options[0]
	}
	if started.IsZero() {
		started = opt.now()
	}
	return mygo.Box().Style(style.Width(15), style.Height(14), style.NoShrink(true)).
		Role(mygo.RoleStatus).Label("正在载入").Draw(func(p *mygo.Painter, r mygo.Rect) {
		sec := opt.seconds(p, started)
		for i := range 3 {
			wave := float32(.5 + .5*math.Sin(2*math.Pi*(sec*1.25-float64(i)*.18)))
			h := 5 + 9*wave
			p.Fill(mygo.Rect{X: r.X + float32(i*6), Y: r.Y + (14-h)/2, W: 3, H: h}, style.Palette.Text.Alpha(.55+.45*wave), 1.5)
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
	brightGround := isBrightSurface(theme.Color(t.Colors.Background))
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
		if !brightGround {
			strength = .16
		}
		ink := style.RGB(uint8(patch.rgb>>16), uint8(patch.rgb>>8), uint8(patch.rgb))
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

var sharedLoadingGrain = sync.OnceValue(loadingGrain)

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

// UpdatePill returns a button for 更新 and 重启更新. Attach OnClick to the
// returned element to react to activation in those two stages. Downloading
// exposes a fixed-width progress meter, and installing a status, until the
// host changes Stage.
func UpdatePill(props UpdatePillProps) mygo.Element {
	c := mygo.Current()
	if c == nil || props.Stage < UpdateAvailable || props.Stage > UpdateInstalling {
		return mygo.Element{}
	}
	curTheme := theme.Bound()
	var pill mygo.Element
	var label string
	accentPill := props.Stage == UpdateAvailable || props.Stage == UpdateReady
	inkFn := func() style.Color {
		t := curTheme()
		if accentPill {
			return theme.Color(t.Colors.PrimaryForeground)
		}
		return theme.Color(t.Colors.MutedForeground)
	}
	fillFn := func() style.Color {
		t := curTheme()
		if accentPill {
			return theme.Color(t.Colors.Primary)
		}
		return theme.Color(t.Colors.Foreground).Alpha(.045)
	}
	var extra []style.Attr
	switch props.Stage {
	case UpdateAvailable, UpdateReady:
		label = "更新"
		if props.Stage == UpdateReady {
			label = "重启更新"
		}
		pill = mygo.ButtonBase().Label(label)
		extra = append(extra, style.Cursor(style.CursorPointer), style.Hover(style.Opacity(.9)))
	case UpdateDownloading:
		fraction := max(0, min(1, props.Progress))
		if math.IsNaN(fraction) {
			fraction = 0
		}
		label = fmt.Sprintf("%.0f%%", 100*fraction)
		pill = mygo.Box().Role(mygo.RoleProgress).Label("更新下载进度").Range(0, 100, 100*fraction).Disabled(true).DimDisabled(false)
		extra = append(extra, style.Width(56))
		started := props.Started
		if started.IsZero() {
			started = props.Motion.now()
		}
		pill.Draw(func(p *mygo.Painter, r mygo.Rect) {
			sec := float64(0)
			if fraction > 0 && fraction < 1 {
				sec = props.Motion.seconds(p, started)
			}
			paintWave(p, r, fraction, sec, style.Palette.Accent.Alpha(.18))
		})
	case UpdateInstalling:
		label = "即将更新"
		pill = mygo.Box().Role(mygo.RoleStatus).Label(label).Disabled(true).DimDisabled(false)
	}
	attrs := append([]style.Attr{
		style.Height(24),
		style.MinWidth(0),
		style.AlignSelf(style.Start),
		style.PaddingX(10),
		style.Justify(style.Center),
		style.Align(style.Center),
		style.Radius(12),
		style.Background(fillFn),
		style.Overflow(style.Clip),
	}, extra...)
	return pill.Style(attrs...).Children(func() {
		mygo.Text(label).Style(
			style.SingleLine(true),
			style.FontSize(func() float32 { return curTheme().Geo.Caption }),
			style.FontWeight(500),
			style.TextColor(inkFn),
		)
	})
}

func paintWave(p *mygo.Painter, r mygo.Rect, fraction, sec float64, ink style.Color) {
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
