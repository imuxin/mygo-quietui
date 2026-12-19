package main

import (
	"fmt"
	"math"
	"time"

	mygostyle "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/document"
	"github.com/imuxin/mygo-quietui/document/sample"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui"
)

type editorScene struct {
	id, title, instruction string
	last, height           int
}

func editorMotionStories() []story {
	var stories []story
	for _, scene := range []editorScene{
		{"block-drag", "内容块拖放", "拖动手柄调整顺序或移入列表和引用。Shift 点击两个手柄可连续选择，⌥↑ / ⌥↓ 可逐块移动。", 198, 330},
		{"block-return", "取消拖放", "拿起一块内容，按 Esc 或在页面外松手。", 115, 330},
		{"fold-focus", "折叠、任务与段落聚焦", "用 Tab 移动焦点，在折叠箭头或任务框上按空格。", 104, 372},
		{"table-pins", "表格选择与插入", "拖选一片单元格，再点击表格边缘的小圆点插入行或列。", 108, 456},
		{"image", "图片选择与缩放", "拖动图片四角调整尺寸。要并排放置，请拖住左侧手柄，将图片移到另一张的左边缘或右边缘。", 92, 348},
	} {
		scene := scene
		stories = append(stories, story{ID: "editor-motion-" + scene.id, Group: "动效", Title: scene.title, Draw: scene.draw})
	}
	return stories
}

func (s editorScene) page() *document.Page {
	switch s.id {
	case "fold-focus":
		return &document.Page{Title: document.Plain("采访手记"), Blocks: document.Blocks{
			document.H(2, "出发以前"), document.Line(&document.Todo{}, "检查录音电平"), document.P("在安静处留一段环境底噪。"),
			document.H(2, "回到岸上"), document.P("把收录的声音按地点归档。"),
		}}
	case "table-pins":
		page := sample.Pages(time.Unix(0, 0), nil, nil)["doc-table"]
		for _, block := range page.Blocks {
			if _, ok := block.Content.(*document.Table); ok {
				page.Title, page.Blocks = document.Plain("项目进度一览"), document.Blocks{block}
				break
			}
		}
		return page
	case "image":
		picture := *sample.Pages(time.Unix(0, 0), nil, nil)["doc-media"].Cover
		picture.Width, picture.Height = 218, 0
		picture.Caption = "北方夜空的第一条光带"
		detail := picture
		detail.Alt, detail.Caption, detail.Width = "极光局部", "", 128
		detail.Crop = [4]float32{.2, .15, .8, .85}
		return &document.Page{Title: document.Plain("极光观测"), Blocks: document.Blocks{document.New(&picture), document.New(&detail)}}
	default:
		return &document.Page{Title: document.Plain("渡口采风"), Blocks: document.Blocks{
			document.Line(document.Bullet{}, "清点录音设备", document.P("备用电池和两张存储卡。")),
			document.P("沿石阶走到老渡口。"), document.P("收录渡船进站的汽笛。"), document.P("在岸边补拍渡船。"),
			document.New(document.Quote{}, document.P("船一靠岸，就能听见缆绳落地。")),
		}}
	}
}

func (s editorScene) mount() func() {
	page := s.page()
	opts := document.ViewOptions{ParagraphFocus: s.id == "fold-focus"}
	return func() { page.ViewWithOptions(opts) }
}

func (s editorScene) draw() {
	root := mygo.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(10))
	if !root.Valid() {
		return
	}
	live := s.mount()
	film := newMotionPlayback(s)
	root.Children(func() {
		ui.Label(s.instruction, ui.LabelProps{Muted: true})
		film.controls(s.last)
		stage := mygo.Column().Style(
			mygostyle.Width(mygostyle.Fill), mygostyle.MaxWidth(640), mygostyle.MinWidth(0),
			mygostyle.Height(float32(s.height)), mygostyle.AlignSelf(mygostyle.Start),
		)
		stage.Children(func() {
			mygo.Show(film.previewing, func() {
				// Keep both cells of the table gesture on screen in a narrow pane.
				film.drawFrame(360, s.title)
			}, func() {
				live()
			})
		})
	})
}

const motionFrameRate = 60

func motionFrameTime(frame int) time.Duration {
	// The first nanosecond in this frame must still select it when playback resumes.
	return (time.Duration(frame)*time.Second + motionFrameRate - 1) / motionFrameRate
}

type motionPlayback struct {
	previewSig *mygo.Signal[bool]
	playingSig *mygo.Signal[bool]
	frameSig   *mygo.Signal[int]
	sliderSig  *mygo.Signal[float64]
	replayRev  *mygo.Signal[int]
	started    time.Time
	recording  motionRecording
}

func newMotionPlayback(scene motionScene) *motionPlayback {
	return &motionPlayback{
		previewSig: mygo.NewSignal(false),
		playingSig: mygo.NewSignal(false),
		frameSig:   mygo.NewSignal(0),
		sliderSig:  mygo.NewSignal(0.0),
		replayRev:  mygo.NewSignal(0),
		recording:  motionRecording{scene: scene},
	}
}

func (s *motionPlayback) previewing() bool { return s.previewSig.Get() }

func (s *motionPlayback) controls(last int) {
	c := mygo.Current()
	seek := func(n int) {
		clamped := max(0, min(n, last))
		s.frameSig.Set(clamped)
		s.sliderSig.Set(float64(clamped))
		s.previewSig.Set(true)
		s.playingSig.Set(false)
	}
	loop := mygo.OnFrame(func(fr mygo.Frame) bool {
		if !s.playingSig.Peek() {
			return false
		}
		elapsed := max(0, fr.Now.Sub(s.started))
		f := min(last, int(elapsed*motionFrameRate/time.Second))
		s.frameSig.Set(f)
		s.sliderSig.Set(float64(f))
		if f >= last {
			s.playingSig.Set(false)
			return false
		}
		return true
	})
	if !s.playingSig.Peek() {
		loop.Stop()
	}
	mygo.Watch(s.playingSig.Get, func(playing, _ bool) {
		if playing {
			loop.Start()
		} else {
			loop.Stop()
		}
	})
	mygo.OnCleanup(loop.Stop)

	mygo.Row().Style(mygostyle.Wrap(true), mygostyle.Width(mygostyle.Fill), mygostyle.Gap(6), mygostyle.Align(mygostyle.Center)).Children(func() {
		ui.Button("重播", ui.ButtonProps{Icon: "play", Variant: ui.ButtonOutline, Size: ui.SizeSM}).OnClick(func() {
			s.frameSig.Set(0)
			s.sliderSig.Set(0)
			s.started = c.Now()
			s.replayRev.Set(s.replayRev.Peek() + 1)
			s.previewSig.Set(true)
			s.playingSig.Set(true)
		})
		mygo.Show(s.playingSig, func() {
			ui.Button("暂停", ui.ButtonProps{
				Variant:      ui.ButtonGhost,
				Size:         ui.SizeSM,
				DisabledWhen: func() bool { return !s.previewSig.Get() || s.frameSig.Get() == last },
			}).OnClick(func() {
				s.playingSig.Set(false)
				s.started = c.Now().Add(-motionFrameTime(s.frameSig.Peek()))
			})
		}, func() {
			ui.Button("继续", ui.ButtonProps{
				Variant:      ui.ButtonGhost,
				Size:         ui.SizeSM,
				DisabledWhen: func() bool { return !s.previewSig.Get() || s.frameSig.Get() == last },
			}).OnClick(func() {
				s.started = c.Now().Add(-motionFrameTime(s.frameSig.Peek()))
				s.playingSig.Set(true)
			})
		})
		ui.IconButton("chevron-left", "上一帧", ui.ButtonProps{
			Variant:      ui.ButtonGhost,
			Size:         ui.SizeSM,
			DisabledWhen: func() bool { return s.frameSig.Get() <= 0 },
		}).OnClick(func() {
			seek(s.frameSig.Peek() - 1)
		})
		ui.IconButton("chevron-right", "下一帧", ui.ButtonProps{
			Variant:      ui.ButtonGhost,
			Size:         ui.SizeSM,
			DisabledWhen: func() bool { return s.frameSig.Get() == last },
		}).OnClick(func() {
			seek(s.frameSig.Peek() + 1)
		})
		mygo.StepSlider(s.sliderSig, 0, float64(last), 1).Style(mygostyle.Width(118)).Label("动效帧").OnChange(func() {
			seek(int(s.sliderSig.Peek()))
		})
		getTheme := theme.Bound()
		mygo.Text(func() string {
			return fmt.Sprintf("%d / %d 帧", s.frameSig.Get(), last)
		}).Style(
			mygostyle.SingleLine(true),
			mygostyle.FontSize(func() float32 { return getTheme().Geo.Body }),
			mygostyle.TextColor(func() mygostyle.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
		)
		ui.Button("实操", ui.ButtonProps{
			Variant:      ui.ButtonOutline,
			Size:         ui.SizeSM,
			DisabledWhen: func() bool { return !s.previewSig.Get() },
		}).OnClick(func() {
			s.previewSig.Set(false)
			s.playingSig.Set(false)
			s.frameSig.Set(0)
			s.sliderSig.Set(0)
			s.replayRev.Set(s.replayRev.Peek() + 1)
		})
	})
}

func (s *motionPlayback) drawFrame(minWidth int, title string) {
	c := mygo.Current()
	getTheme := theme.Bound()
	errSig := mygo.NewSignal("")
	var canvas mygo.Element
	var targetFrame, targetRev int
	var targetStyle *token.Theme
	var targetPrefs mygo.Preferences

	type drawKey struct {
		frame int
		rev   int
		style *token.Theme
		prefs mygo.Preferences
	}
	mygo.Watch(func() drawKey {
		return drawKey{
			frame: s.frameSig.Get(),
			rev:   s.replayRev.Get(),
			style: getTheme(),
			prefs: c.Preferences(),
		}
	}, func(k, _ drawKey) {
		targetFrame, targetRev, targetStyle, targetPrefs = k.frame, k.rev, k.style, k.prefs
		if errSig.Peek() != "" && (k.frame < s.recording.frame || k.rev != s.recording.rev || k.style != s.recording.format.style || k.prefs != s.recording.format.prefs) {
			errSig.Set("")
		}
		if canvas.Valid() {
			canvas.Repaint()
		}
	})

	mygo.Show(func() bool { return errSig.Get() != "" }, func() {
		mygo.Text(errSig).Role(mygo.RoleAlert)
	}, func() {
		canvas = mygo.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill)).
			Role(mygo.RoleImage).Label(title + "回放")
		mygo.OnCleanup(func() {
			canvas = mygo.Element{}
			s.recording.close()
		})
		canvas.Draw(func(p *mygo.Painter, r mygo.Rect) {
			width, height := int(math.Round(float64(r.W))), int(math.Round(float64(r.H)))
			if width < 1 || height < 1 || targetStyle == nil {
				return
			}
			format := recordingFormat{width: max(width, minWidth), height: height, style: targetStyle, prefs: targetPrefs}
			// Drive the offscreen Tester during paint, outside any reactive Watch or
			// Handle batch, so the inner engine gets its own root owner and flushes
			// every reactive effect synchronously between scripted frames.
			pixels, err := s.recording.seek(targetFrame, targetRev, format)
			if err != nil {
				msg := err.Error()
				c.Post(func() {
					s.playingSig.Set(false)
					errSig.Set(msg)
				})
				return
			}
			p.Image(pixels, r, mygo.Contain)
		})
	})
}

type motionScene interface {
	mount() func()
	input(*motionInput, int) error
}

type recordingFormat struct {
	width, height int
	style         *token.Theme
	prefs         mygo.Preferences
}

// Each mount owns a fresh page, pointer gesture and clock. Replaying from
// zero reconstructs the document's edits, focus, layout and spring velocities.
type motionRecording struct {
	scene  motionScene
	format recordingFormat
	rev    int
	window *motionInput
	frame  int
	pixels *mygo.Bitmap
	err    error
}

func (r *motionRecording) close() {
	if r.window != nil {
		r.window.Close()
		r.window = nil
	}
}

func (r *motionRecording) seek(frame, rev int, format recordingFormat) (*mygo.Bitmap, error) {
	if r.window == nil || r.format != format || r.rev != rev || frame < r.frame {
		r.close()
		view := r.scene.mount()
		t := mygo.NewTesterWith(func() {
			theme.Apply(format.style)
			mygo.Column().Style(
				mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
				mygostyle.Background(theme.Color(format.style.Colors.Background)),
			).Children(func() { view() })
		}, float32(format.width), float32(format.height), mygo.TesterOptions{
			Now:          time.Unix(946684800, 0),
			ReduceMotion: format.prefs.ReduceMotion,
			Preferences:  format.prefs,
		})
		r.window = &motionInput{Tester: t}
		r.format, r.rev, r.frame, r.pixels, r.err = format, rev, 0, nil, nil
	}
	if r.err != nil {
		return nil, r.err
	}
	if frame == r.frame && r.pixels != nil {
		return r.pixels, nil
	}
	for r.frame < frame {
		r.frame++
		r.window.Advance(motionFrameTime(r.frame) - motionFrameTime(r.frame-1))
		if err := r.scene.input(r.window, r.frame); err != nil {
			r.err = fmt.Errorf("第 %d 帧回放失败 · %w", r.frame, err)
			return nil, r.err
		}
	}
	if r.pixels == nil {
		r.pixels = mygo.NewBitmap(r.window.Image())
	} else {
		r.pixels.Update(r.window.Image())
	}
	return r.pixels, nil
}

type motionInput struct {
	*mygo.Tester
	from, to mygo.Point
}

func (r *motionInput) point(label string, x, y float32) (mygo.Point, error) {
	b, ok := r.Find(label)
	if !ok || b.W <= 0 || b.H <= 0 {
		return mygo.Point{}, fmt.Errorf("没有找到「%s」", label)
	}
	return mygo.Point{X: b.X + x*b.W, Y: b.Y + y*b.H}, nil
}

func (r *motionInput) hover(label string) error {
	p, err := r.point(label, .5, .5)
	if err == nil {
		r.MoveTo(p)
	}
	return err
}

func (s editorScene) input(r *motionInput, n int) error {
	switch s.id {
	case "block-drag", "block-return":
		const grip = "移动「清点录音设备」"
		switch {
		case n == 2:
			return r.hover(grip)
		case n == 42:
			return r.pressToward(grip, .3, .65, "在岸边补拍渡船。", .35, .75)
		case n == 43:
			r.MoveTo(mygo.Point{X: r.from.X + 2, Y: r.from.Y})
		case n == 44:
			r.MoveTo(mygo.Point{X: r.from.X + 2.25, Y: r.from.Y})
		case n > 44 && n <= 60:
			r.moveAlong(float32(n-44) / 16)
		case s.id == "block-return" && n > 60 && n <= 67:
			r.moveAlong(1 - float32(n-60)/14)
		case n == 74:
			if s.id == "block-return" {
				r.Key(0, mygo.KeyEscape)
			}
			r.Release(r.to)
		}
	case "fold-focus":
		switch n {
		case 4:
			return r.hover("折叠「出发以前」")
		case 18:
			return r.Click("折叠「出发以前」")
		case 42:
			r.Key(0, mygo.KeySpace)
		case 60:
			return r.Click("任务「检查录音电平」")
		case 84:
			r.Key(0, mygo.KeyTab)
		}
	case "table-pins":
		switch {
		case n == 5:
			return r.pressToward("第 2 行，第 1 列", .35, .5, "第 3 行，第 2 列", .4, .5)
		case n > 5 && n <= 15:
			r.moveAlong(float32(n-5) / 10)
		case n == 18:
			r.Release(r.to)
		case n == 30:
			return r.hover("在第 2 列前插入列")
		case n == 49:
			return r.Click("在第 2 列前插入列")
		case n == 65:
			return r.hover("在第 3 行前插入行")
		case n == 82:
			return r.Click("在第 3 行前插入行")
		}
	case "image":
		const label = "选择图片「蓝紫色极光封面」"
		switch {
		case n == 5:
			return r.hover(label)
		case n == 22:
			return r.Click(label)
		case n == 38:
			corner, err := r.point(label, 1, 1)
			if err != nil {
				return err
			}
			r.from, r.to = corner, mygo.Point{X: corner.X + 54, Y: corner.Y + 20}
			r.Press(corner, 0)
		case n > 38 && n <= 60:
			r.moveAlong(float32(n-38) / 22)
		case n == 64:
			r.Release(r.to)
		case n == 78:
			r.MoveTo(mygo.Point{X: 4, Y: 4})
		}
	}
	return nil
}

func (r *motionInput) pressToward(label string, x, y float32, target string, tx, ty float32) error {
	from, err := r.point(label, x, y)
	if err != nil {
		return err
	}
	to, err := r.point(target, tx, ty)
	if err != nil {
		return err
	}
	r.from, r.to = from, to
	r.Press(from, 0)
	return nil
}

func (r *motionInput) moveAlong(k float32) {
	r.MoveTo(mygo.Point{X: r.from.X + (r.to.X-r.from.X)*k, Y: r.from.Y + (r.to.Y-r.from.Y)*k})
}
