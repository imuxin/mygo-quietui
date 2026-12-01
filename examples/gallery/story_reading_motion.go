package main

import (
	"time"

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

func (s *readingSample) show(c *mygo.Context, scene readingScene) {
	if scene.id == "typewriter" {
		s.page.Viewport(c, &s.prefs).Fill()
	} else {
		s.page.View(c)
	}
}

func (scene readingScene) mount() func(*mygo.Context) {
	s := scene.sample()
	return func(c *mygo.Context) { s.show(c, scene) }
}

func (scene readingScene) draw(c *mygo.Context) {
	type study struct {
		live readingSample
		film motionPlayback
	}
	root := mygo.Column(c).FillWidth().MinWidth(0).Gap(8)
	s := mygo.Local(root, scene.id, func() study { return study{live: scene.sample(), film: newMotionPlayback(scene)} })
	root.Children(func() {
		ui.Label(c, scene.help, ui.LabelProps{Muted: true})
		preview := s.film.controls(c, scene.last)
		if !preview {
			mygo.Row(c).Wrap().Gap(8).AlignItems(mygo.Center).Children(func() {
				if scene.id == "typewriter" {
					ui.Checkbox(c, &s.live.prefs.Typewriter, "打字机模式")
					ui.Checkbox(c, &s.live.prefs.ParagraphFocus, "段落聚焦")
				}
				if ui.Button(c, "重置样例", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS}).Clicked() {
					s.live = scene.sample()
				}
			})
		}
		stage := mygo.Column(c).FillWidth().MaxWidth(820).MinWidth(0).Height(320).AlignSelf(mygo.Start)
		stage.Children(func() {
			if !preview {
				s.live.show(c, scene)
				return
			}
			minWidth := 0
			if scene.id == "columns" {
				minWidth = 720
			}
			s.film.drawFrame(c, stage, minWidth, scene.title)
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
			t.Move(2, 2)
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
			t.Scroll(80, 80, 0, 46)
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
			t.Pinch(120, 90, 2)
		case 46:
			t.Scroll(120, 90, 36, 22)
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
