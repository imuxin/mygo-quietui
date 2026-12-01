package main

import (
	"fmt"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/workspace"
)

func workspaceMotionStories() []story {
	return []story{
		{ID: "motion-focus-header", Group: "动效", Title: "专注模式顶栏", Draw: focusHeaderStory},
		{ID: "motion-library-loading", Group: "动效", Title: "文档库载入", Draw: libraryLoadingStory},
		{ID: "motion-update-pill", Group: "动效", Title: "更新下载进度", Draw: updatePillStory},
	}
}

// The controls advance the same event clock that the live components sample.
// Keeping it on the story element lets each preview be inspected independently.
type workspacePlayback struct {
	origin, runFrom     time.Time
	frame, runFromFrame int
	playing             bool
}

func (p *workspacePlayback) replay(now time.Time) {
	*p = workspacePlayback{origin: now, runFrom: now, playing: true}
}

func (p *workspacePlayback) elapsed() time.Duration { return time.Duration(p.frame) * time.Second / 60 }
func (p *workspacePlayback) at() time.Time          { return p.origin.Add(p.elapsed()) }

func (p *workspacePlayback) controls(c *mygo.Context, last int, restart func()) {
	now := c.Now()
	if p.playing {
		p.frame = min(last, p.runFromFrame+int(now.Sub(p.runFrom)*60/time.Second))
		p.playing = p.frame < last
	}
	mygo.Row(c).FillWidth().Wrap().AlignItems(mygo.Center).Gap(6).Children(func() {
		if ui.Button(c, "重播", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM, Icon: "play"}).Clicked() {
			p.replay(now)
			restart()
		}
		toggle := "继续"
		if p.playing {
			toggle = "暂停"
		}
		if ui.Button(c, toggle, ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM, Disabled: p.origin.IsZero() || p.frame == last}).Clicked() {
			p.playing = !p.playing
			p.runFrom, p.runFromFrame = now, p.frame
		}
		if ui.IconButton(c, "chevron-right", "下一帧", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM, Disabled: p.frame == last}).Clicked() {
			if p.origin.IsZero() {
				p.replay(now)
				restart()
			}
			p.playing = false
			p.frame++
		}
		if !p.origin.IsZero() {
			ui.Label(c, fmt.Sprintf("第 %d 帧 · %d 毫秒", p.frame, p.elapsed().Milliseconds()), ui.LabelProps{Muted: true})
		}
	})
	if p.playing {
		c.AnimationFrame()
	}
}

func focusHeaderStory(c *mygo.Context) {
	type sample struct {
		focus   workspace.FocusState
		player  workspacePlayback
		reduced bool
	}
	view := mygo.Column(c).FillWidth().Gap(10)
	s := mygo.Local(view, "focus", func() sample { return sample{} })
	t := theme.Current(c)
	view.Children(func() {
		ui.Checkbox(c, &s.reduced, "克制动效")
		restart := func() {
			s.focus.Leave()
			s.focus.Enter()
		}
		s.player.controls(c, 66, restart)
		mygo.Row(c).AlignItems(mygo.Center).Gap(8).Children(func() {
			if !s.player.origin.IsZero() && ui.Button(c, "用鼠标操作", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM}).Clicked() {
				s.player = workspacePlayback{}
				restart()
			}
			ui.Label(c, "移到预览上沿可见「退出」，按 Esc 也可返回。", ui.LabelProps{Muted: true})
		})
		active := s.focus.Update(c, view)
		page := mygo.Column(c).FillWidth().MaxWidth(520).Background(theme.Color(t.Colors.Background)).Radius(t.Geo.CardRadius).Clip()
		theme.ApplyShadow(page, t.Shadows.Frame).Children(func() {
			if active {
				opt := workspace.FocusHeaderProps{Motion: workspace.MotionOptions{ReducedMotion: s.reduced}}
				if !s.player.origin.IsZero() {
					// Pointer enters at 100 ms and leaves at 400 ms. The
					// grace period and fades are rendered by FocusHeader.
					hover := s.player.frame >= 6 && s.player.frame < 24
					opt.Hovered, opt.Motion.At = &hover, s.player.at()
				}
				workspace.FocusHeader(c, &s.focus, opt)
			} else {
				mygo.Row(c).Height(48).PaddingX(12).AlignItems(mygo.Center).Children(func() {
					on := s.focus.SwitchOn()
					if ui.Switch(c, &on, "专注模式").Changed() && on {
						s.player = workspacePlayback{}
						s.focus.EnterFromSwitch(c)
					}
				})
			}
			mygo.Column(c).Padding(6, 20, 24).Gap(8).Children(func() {
				mygo.Text(c, "阅读札记").FontSize(20).FontWeight(600).TextColor(theme.Color(t.Colors.Foreground))
				ui.Label(c, "把今天读到的一段话留在这里。", ui.LabelProps{Muted: true})
			})
		})
		if !s.focus.SwitchOn() {
			s.player = workspacePlayback{}
		}
	})
}

func libraryLoadingStory(c *mygo.Context) {
	type sample struct {
		load    workspace.LoadingState
		player  workspacePlayback
		scene   int
		reduced bool
	}
	view := mygo.Column(c).FillWidth().Gap(10)
	s := mygo.Local(view, "library load", func() sample {
		var s sample
		s.player.origin, s.player.frame = c.Now(), 42
		s.load.Begin(s.player.origin, false)
		return s
	})
	t := theme.Current(c)
	view.Children(func() {
		segments := []ui.Segment{{Label: "首次载入"}, {Label: "目录骨架"}, {Label: "添加文件夹"}, {Label: "快速载入"}}
		if ui.Segmented(c, &s.scene, segments, ui.ControlProps{AriaLabel: "载入场景"}).Changed() {
			s.player.replay(c.Now())
			s.load.Begin(s.player.origin, s.scene == 2)
		}
		ui.Checkbox(c, &s.reduced, "克制动效")
		s.player.controls(c, 150, func() { s.load.Begin(s.player.origin, s.scene == 2) })
		completeFrame := 120
		if s.scene == 3 {
			completeFrame = 12
		}
		if s.player.frame >= completeFrame {
			done := s.player.origin.Add(time.Duration(completeFrame) * time.Second / 60)
			s.load.Complete(done)
			// The recording commits the result here. Carry its two frames
			// across a skipped display refresh or a suspended window.
			s.load.Drawn(done)
			if s.player.frame > completeFrame {
				s.load.Drawn(done.Add(time.Second / 60))
			}
		}
		const total = 15000
		read := min(total, s.player.frame*total/completeFrame)
		opt := workspace.MotionOptions{At: s.player.at(), ReducedMotion: s.reduced}
		page := mygo.Column(c).FillWidth().MaxWidth(520).Height(202).Clip().Radius(t.Geo.CardRadius).Background(theme.Color(t.Colors.Background))
		theme.ApplyShadow(page, t.Shadows.Frame).Children(func() {
			mygo.Column(c).Padding(16).Gap(10).Children(func() {
				mygo.Text(c, "阅读笔记").FontSize(17).FontWeight(600).TextColor(theme.Color(t.Colors.Foreground))
				for _, title := range []string{"山间散步", "沿河的旧书店", "来年春天的书单"} {
					ui.Label(c, title, ui.LabelProps{Muted: true})
				}
			})
			if s.scene == 1 {
				workspace.LoadingRows(c, &s.load, opt)
			} else {
				workspace.LoadingVeil(c, &s.load, workspace.LoadingProps{Read: read, Total: total, Motion: opt})
			}
		})
	})
}

func updatePillStory(c *mygo.Context) {
	type sample struct {
		stage   workspace.UpdateStage
		player  workspacePlayback
		reduced bool
	}
	view := mygo.Column(c).FillWidth().Gap(10)
	s := mygo.Local(view, "update", func() sample { return sample{stage: workspace.UpdateAvailable} })
	view.Children(func() {
		ui.Checkbox(c, &s.reduced, "克制动效")
		s.player.controls(c, 120, func() { s.stage = workspace.UpdateDownloading })
		if s.stage == workspace.UpdateDownloading && s.player.frame == 120 {
			s.stage = workspace.UpdateReady
		}
		opt := workspace.MotionOptions{ReducedMotion: s.reduced}
		if !s.player.origin.IsZero() {
			opt.At = s.player.at()
		}
		mygo.Row(c).Height(44).Gap(12).AlignItems(mygo.Center).Children(func() {
			pill := workspace.UpdatePill(c, workspace.UpdatePillProps{Stage: s.stage, Progress: float64(s.player.frame) / 120, Started: s.player.origin, Motion: opt}).AlignSelf(mygo.Center)
			if pill.Clicked() {
				switch s.stage {
				case workspace.UpdateAvailable:
					s.stage = workspace.UpdateDownloading
					s.player.replay(c.Now())
				case workspace.UpdateReady:
					s.stage = workspace.UpdateInstalling
				}
			}
			if s.stage != workspace.UpdateAvailable && ui.Button(c, "还原示例", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM}).Clicked() {
				s.stage, s.player = workspace.UpdateAvailable, workspacePlayback{}
			}
		})
	})
}
