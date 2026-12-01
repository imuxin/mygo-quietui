package main

import (
	"fmt"
	"math"
	"time"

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

func (s editorScene) mount() func(*mygo.Context) {
	page := s.page()
	opts := document.ViewOptions{ParagraphFocus: s.id == "fold-focus"}
	return func(c *mygo.Context) { page.ViewWithOptions(c, opts) }
}

func (s editorScene) draw(c *mygo.Context) {
	root := mygo.Column(c).FillWidth().Gap(10)
	if !root.Valid() {
		return
	}
	type study struct {
		live func(*mygo.Context)
		film motionPlayback
	}
	state := mygo.Local(root, s.id, func() study { return study{live: s.mount(), film: newMotionPlayback(s)} })
	root.Children(func() {
		ui.Label(c, s.instruction, ui.LabelProps{Muted: true})
		preview := state.film.controls(c, s.last)
		stage := mygo.Column(c).FillWidth().MaxWidth(640).MinWidth(0).Height(float32(s.height)).AlignSelf(mygo.Start)
		stage.Children(func() {
			if preview {
				// Keep both cells of the table gesture on screen in a narrow pane.
				state.film.drawFrame(c, stage, 360, s.title)
				return
			}
			state.live(c)
		})
	})
}

const motionFrameRate = 60

func motionFrameTime(frame int) time.Duration {
	// The first nanosecond in this frame must still select it when playback resumes.
	return (time.Duration(frame)*time.Second + motionFrameRate - 1) / motionFrameRate
}

type motionPlayback struct {
	preview, playing bool
	frame            int
	started          time.Time
	recording        motionRecording
}

func newMotionPlayback(scene motionScene) motionPlayback {
	return motionPlayback{recording: motionRecording{scene: scene}}
}

func (s *motionPlayback) controls(c *mygo.Context, last int) bool {
	if s.playing {
		s.frame = min(last, int(c.Now().Sub(s.started)*motionFrameRate/time.Second))
		s.playing = s.frame < last
	}
	seek := func(n int) { s.frame, s.preview, s.playing = max(0, min(n, last)), true, false }
	mygo.Row(c).Wrap().FillWidth().Gap(6).AlignItems(mygo.Center).Children(func() {
		if ui.Button(c, "重播", ui.ButtonProps{Icon: "play", Variant: ui.ButtonOutline, Size: ui.SizeSM}).Clicked() {
			s.frame, s.started, s.preview, s.playing = 0, c.Now(), true, true
		}
		toggle := "继续"
		if s.playing {
			toggle = "暂停"
		}
		if ui.Button(c, toggle, ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM, Disabled: !s.preview || s.frame == last}).Clicked() {
			s.playing = !s.playing
			s.started = c.Now().Add(-motionFrameTime(s.frame))
		}
		if ui.IconButton(c, "chevron-left", "上一帧", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM, Disabled: s.frame <= 0}).Clicked() {
			seek(s.frame - 1)
		}
		if ui.IconButton(c, "chevron-right", "下一帧", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM, Disabled: s.frame == last}).Clicked() {
			seek(s.frame + 1)
		}
		value := float64(s.frame)
		if mygo.Slider(c, &value, 0, float64(last)).Step(1).Width(118).Label("动效帧").Changed() {
			seek(int(value))
		}
		ui.Label(c, fmt.Sprintf("%d / %d 帧", s.frame, last), ui.LabelProps{Muted: true})
		if ui.Button(c, "实操", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM, Disabled: !s.preview}).Clicked() {
			s.preview, s.playing, s.frame = false, false, 0
		}
	})
	if s.playing {
		c.AnimationFrame()
	}
	return s.preview
}

func (s *motionPlayback) drawFrame(c *mygo.Context, stage mygo.Element, minWidth int, title string) {
	bounds := stage.Bounds()
	width, height := int(math.Round(float64(bounds.W))), int(math.Round(float64(bounds.H)))
	if width < 1 || height < 1 {
		c.Invalidate()
		return
	}
	format := recordingFormat{width: max(width, minWidth), height: height, style: theme.Current(c), prefs: c.Preferences()}
	pixels, err := s.recording.seek(s.frame, format)
	if err != nil {
		s.playing = false
		mygo.Text(c, err.Error()).Role(mygo.RoleAlert)
		return
	}
	mygo.Image(c, pixels).Fill().Fit(mygo.Contain).Label(title + "回放")
}

type motionScene interface {
	mount() func(*mygo.Context)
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
	window *motionInput
	frame  int
	pixels *mygo.Bitmap
	err    error
}

func (r *motionRecording) seek(frame int, format recordingFormat) (*mygo.Bitmap, error) {
	if r.window == nil || r.format != format || frame < r.frame {
		view := r.scene.mount()
		t := mygo.NewTesterWith(func(c *mygo.Context) {
			theme.Apply(c, format.style)
			mygo.Column(c).Fill().Background(theme.Color(format.style.Colors.Background)).Children(func() { view(c) })
		}, format.width, format.height, mygo.TesterOptions{Now: time.Unix(946684800, 0), Preferences: format.prefs})
		r.window = &motionInput{Tester: t}
		r.format, r.frame, r.pixels, r.err = format, 0, nil, nil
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
		r.Move(p.X, p.Y)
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
			r.Move(r.from.X+2, r.from.Y)
		case n == 44:
			r.Move(r.from.X+2.25, r.from.Y)
		case n > 44 && n <= 60:
			r.moveAlong(float32(n-44) / 16)
		case s.id == "block-return" && n > 60 && n <= 67:
			r.moveAlong(1 - float32(n-60)/14)
		case n == 74:
			if s.id == "block-return" {
				r.Key(0, mygo.KeyEscape)
			}
			r.Release(r.to.X, r.to.Y)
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
			r.Release(r.to.X, r.to.Y)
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
			r.Press(corner.X, corner.Y)
		case n > 38 && n <= 60:
			r.moveAlong(float32(n-38) / 22)
		case n == 64:
			r.Release(r.to.X, r.to.Y)
		case n == 78:
			r.Move(4, 4)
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
	r.Press(from.X, from.Y)
	return nil
}

func (r *motionInput) moveAlong(k float32) {
	r.Move(r.from.X+(r.to.X-r.from.X)*k, r.from.Y+(r.to.Y-r.from.Y)*k)
}
