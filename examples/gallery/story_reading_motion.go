package main

import (
	"time"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/document"
	"github.com/imuxin/mygo-quietui/document/sample"
	"github.com/imuxin/mygo-quietui/ui"
)

type readingScene struct {
	id, title, help string
	last            int
}

func readingMotionStories() []story {
	scenes := []readingScene{
		{"link", "链接悬浮卡", "指向预报链接停留一秒。移入卡片可以编辑、移除或复制地址。", 180},
		{"columns", "分栏插入与宽度", "沿栏间的线移到上方圆点，点击加栏后直接输入。窄窗中各栏上下排列。", 90},
		{"typewriter", "打字机与段落聚焦", "双击段落编辑。输入或按方向键时，光标行移到中间。滚轮可打断移动。", 120},
		{"viewer", "图片查看器", "选中图片后再次点击或按回车。捏合、按 ↑↓ 缩放，滚动或拖动查看细节，空格适应窗口。", 104},
	}
	stories := make([]story, 0, len(scenes))
	for _, scene := range scenes {
		scene := scene
		stories = append(stories, story{ID: "reading-motion-" + scene.id, Group: "动效", Title: scene.title, Draw: scene.draw})
	}
	return stories
}

type readingSample struct {
	page  *document.Page
	prefs document.ReadingPreferences
}

func (scene readingScene) sample() readingSample {
	page := &document.Page{Title: document.Plain("海岸踏查")}
	switch scene.id {
	case "link":
		page.Blocks = document.Blocks{document.P("出发前先核对当天的涨潮时间。"), document.Rich(
			document.Run{Text: "打开"}, document.Run{Text: "潮汐预报", Marks: document.Marks{Link: "https://tidesandcurrents.noaa.gov/"}}, document.Run{Text: "，记录下一次低潮。"}),
			document.Line(&document.Todo{}, "将预报存入考察笔记"),
		}
	case "columns":
		page.Blocks = document.Blocks{document.P("在天气与潮汐之间加一栏，记下当天的风向。"), document.New(document.Grid{},
			document.New(document.Column{Ratio: .5}, document.H(3, "天气"), document.P("高云，能见度良好。")),
			document.New(document.Column{Ratio: .5}, document.H(3, "潮汐"), document.P("傍晚六点前退至浅滩。")),
		)}
	case "typewriter":
		page.Blocks = document.Blocks{
			document.P("七点二十分抵达渡口。"), document.P("船工把缆绳绕了两圈，潮水还在涨。"),
			document.P("把听到的第一种声音记在这里。"), document.P("岸上的白鹭忽然成群飞起。"),
			document.P("退潮后，沿堤岸继续向东。"), document.P("石阶间的小水洼映出午后的云。"),
			document.P("黄昏以前回到渡口，清点记录。"),
		}
	case "viewer":
		picture := *sample.Pages(time.Unix(0, 0), nil, nil)["doc-media"].Cover
		picture.Alt, picture.Caption, picture.Width, picture.Height = "极光观测底片", "沿着地平线查看极光的细节", 258, 0
		page.Blocks = document.Blocks{document.New(&picture)}
	}
	return readingSample{page: page, prefs: document.ReadingPreferences{Typewriter: true, ViewOptions: document.ViewOptions{ParagraphFocus: true}}}
}

func (s *readingSample) show(scene readingScene) {
	if scene.id == "typewriter" {
		s.page.Viewport(&s.prefs).Style(style.Width(style.Fill), style.Height(style.Fill))
	} else {
		s.page.View()
	}
}

func (scene readingScene) mount() func() {
	s := scene.sample()
	return func() { s.show(scene) }
}

func (scene readingScene) draw() {
	root := mygo.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8))
	live := scene.sample()
	liveRev := mygo.NewSignal[uint64](0)
	typewriterSig := mygo.NewSignal(live.prefs.Typewriter)
	paragraphFocusSig := mygo.NewSignal(live.prefs.ParagraphFocus)
	film := newMotionPlayback(scene)
	root.Children(func() {
		ui.Label(scene.help, ui.LabelProps{Muted: true})
		film.controls(scene.last)
		mygo.Show(func() bool { return !film.previewing() }, func() {
			mygo.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(func() {
				if scene.id == "typewriter" {
					ui.Checkbox(typewriterSig, "打字机模式").OnChange(func() {
						live.prefs.Typewriter = typewriterSig.Peek()
						liveRev.Set(liveRev.Peek() + 1)
					})
					ui.Checkbox(paragraphFocusSig, "段落聚焦").OnChange(func() {
						live.prefs.ParagraphFocus = paragraphFocusSig.Peek()
						liveRev.Set(liveRev.Peek() + 1)
					})
				}
				ui.Button("重置样例", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS}).OnClick(func() {
					live = scene.sample()
					typewriterSig.Set(live.prefs.Typewriter)
					paragraphFocusSig.Set(live.prefs.ParagraphFocus)
					liveRev.Set(liveRev.Peek() + 1)
				})
			})
		})
		stage := mygo.Column().Style(style.Width(style.Fill), style.MaxWidth(820), style.MinWidth(0), style.Height(320), style.AlignSelf(style.Start))
		stage.Children(func() {
			mygo.Show(film.previewing, func() {
				minWidth := 0
				if scene.id == "columns" {
					minWidth = 720
				}
				film.drawFrame(minWidth, scene.title)
			}, func() {
				mygo.DynamicOn(liveRev.Get, func(_ uint64) {
					live.show(scene)
				})
			})
		})
	})
}

func (scene readingScene) input(t *motionInput, n int) error {
	switch scene.id {
	case "link":
		switch n {
		case 2, 18:
			return t.hover("潮汐预报")
		case 12, 115:
			t.MoveTo(mygo.Point{X: 2, Y: 2})
		case 92:
			return t.hover("更多链接操作")
		case 104:
			return t.Click("复制原始网页链接")
		}
	case "columns":
		switch n {
		case 3:
			return t.hover("调整第 1 栏宽度")
		case 12:
			return t.hover("在第 1 栏后新增分栏")
		case 30:
			return t.Click("在第 1 栏后新增分栏")
		case 54:
			t.Type("东南风，三级。")
		case 68:
			t.Key(0, mygo.KeyEscape)
		}
	case "typewriter":
		switch n {
		case 6, 7:
			return t.Click("把听到的第一种声音记在这里。")
		case 18:
			t.Key(0, mygo.KeyEnd)
		case 24:
			t.Key(0, mygo.KeyEnter)
			t.Type("是远处渡船的汽笛。")
		case 50:
			t.Scroll(mygo.Point{X: 80, Y: 80}, 0, 46)
		case 66:
			t.Key(0, mygo.KeyUp)
		case 90:
			t.Key(mygo.Cmd|mygo.Shift, mygo.KeyF)
		}
	case "viewer":
		switch n {
		case 4, 18:
			return t.Click("选择图片「极光观测底片」")
		case 35:
			t.Pinch(mygo.Point{X: 120, Y: 90}, 2)
		case 46:
			t.Scroll(mygo.Point{X: 120, Y: 90}, 36, 22)
		case 58:
			t.Key(0, mygo.KeyUp)
		case 72:
			t.Key(0, mygo.KeySpace)
		case 86:
			t.Key(0, mygo.KeyEscape)
		}
	}
	return nil
}
