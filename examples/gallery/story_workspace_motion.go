package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/style"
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
	originSig    *mygo.Signal[time.Time]
	frameSig     *mygo.Signal[int]
	playingSig   *mygo.Signal[bool]
	runFrom      time.Time
	runFromFrame int
}

func newWorkspacePlayback() *workspacePlayback {
	return newWorkspacePlaybackAt(time.Time{}, 0)
}

func newWorkspacePlaybackAt(origin time.Time, frame int) *workspacePlayback {
	return &workspacePlayback{
		originSig:  mygo.NewSignal(origin),
		frameSig:   mygo.NewSignal(frame),
		playingSig: mygo.NewSignal(false),
	}
}

func (p *workspacePlayback) reset() {
	p.originSig.Set(time.Time{})
	p.frameSig.Set(0)
	p.playingSig.Set(false)
	p.runFrom = time.Time{}
	p.runFromFrame = 0
}

func (p *workspacePlayback) replay(now time.Time) {
	p.originSig.Set(now)
	p.runFrom = now
	p.runFromFrame = 0
	p.frameSig.Set(0)
	p.playingSig.Set(true)
}

func (p *workspacePlayback) elapsed() time.Duration {
	return time.Duration(p.frameSig.Get()) * time.Second / 60
}

func (p *workspacePlayback) at() time.Time {
	return p.originSig.Get().Add(p.elapsed())
}

func (p *workspacePlayback) controls(last int, restart func()) {
	c := mygo.Current()
	loop := mygo.OnFrame(func(fr mygo.Frame) bool {
		if !p.playingSig.Peek() {
			return false
		}
		elapsed := max(0, fr.Now.Sub(p.runFrom))
		f := min(last, p.runFromFrame+int(elapsed*60/time.Second))
		p.frameSig.Set(f)
		if f >= last {
			p.playingSig.Set(false)
			return false
		}
		return true
	})
	if !p.playingSig.Peek() {
		loop.Stop()
	}
	mygo.Watch(p.playingSig.Get, func(playing, _ bool) {
		if playing {
			loop.Start()
		} else {
			loop.Stop()
		}
	})
	mygo.OnCleanup(loop.Stop)

	mygo.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(func() {
		ui.Button("重播", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM, Icon: "play"}).OnClick(func() {
			p.replay(c.Now())
			restart()
		})
		mygo.Show(p.playingSig, func() {
			ui.Button("暂停", ui.ButtonProps{
				Variant:      ui.ButtonGhost,
				Size:         ui.SizeSM,
				DisabledWhen: func() bool { return p.originSig.Get().IsZero() || p.frameSig.Get() == last },
			}).OnClick(func() {
				p.playingSig.Set(false)
				p.runFrom, p.runFromFrame = c.Now(), p.frameSig.Peek()
			})
		}, func() {
			ui.Button("继续", ui.ButtonProps{
				Variant:      ui.ButtonGhost,
				Size:         ui.SizeSM,
				DisabledWhen: func() bool { return p.originSig.Get().IsZero() || p.frameSig.Get() == last },
			}).OnClick(func() {
				p.runFrom, p.runFromFrame = c.Now(), p.frameSig.Peek()
				p.playingSig.Set(true)
			})
		})
		ui.IconButton("chevron-right", "下一帧", ui.ButtonProps{
			Variant:      ui.ButtonOutline,
			Size:         ui.SizeSM,
			DisabledWhen: func() bool { return p.frameSig.Get() == last },
		}).OnClick(func() {
			if p.originSig.Peek().IsZero() {
				p.replay(c.Now())
				restart()
			}
			p.playingSig.Set(false)
			p.frameSig.Set(min(last, p.frameSig.Peek()+1))
		})
		getTheme := theme.Bound()
		mygo.Show(func() bool { return !p.originSig.Get().IsZero() }, func() {
			mygo.Text(func() string {
				f := p.frameSig.Get()
				return fmt.Sprintf("第 %d 帧 · %d 毫秒", f, p.elapsed().Milliseconds())
			}).Style(
				style.SingleLine(true),
				style.FontSize(func() float32 { return getTheme().Geo.Body }),
				style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
			)
		})
	})
}

func focusHeaderStory() {
	getTheme := theme.Bound()
	focus := &workspace.FocusState{}
	player := newWorkspacePlayback()
	reduced := mygo.NewSignal(false)

	view := mygo.Column().Style(style.Width(style.Fill), style.Gap(10))
	view.Children(func() {
		ui.Checkbox(reduced, "克制动效")
		restart := func() {
			focus.Leave()
			focus.Enter()
		}
		player.controls(66, restart)
		mygo.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
			mygo.Show(func() bool { return !player.originSig.Get().IsZero() }, func() {
				ui.Button("用鼠标操作", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM}).OnClick(func() {
					player.reset()
					restart()
				})
			})
			ui.Label("移到预览上沿可见「退出」，按 Esc 也可返回。", ui.LabelProps{Muted: true})
		})
		mygo.Watch(focus.SwitchOn, func(on, _ bool) {
			if !on {
				player.reset()
			}
		})
		page := mygo.Column().Style(
			style.Width(style.Fill), style.MaxWidth(520), style.Overflow(style.Clip),
			style.Dynamic(func() style.Attr {
				t := getTheme()
				return style.Of(
					style.Background(theme.Color(t.Colors.Background)),
					style.Radius(t.Geo.CardRadius),
					theme.ShadowAttr(t.Shadows.Frame),
				)
			}),
		)
		page.Children(func() {
			mygo.Dynamic(func() {
				active := focus.Update(view)
				if active {
					opt := workspace.FocusHeaderProps{Motion: workspace.MotionOptions{ReducedMotion: reduced.Get()}}
					if !player.originSig.Get().IsZero() {
						// Pointer enters at 100 ms and leaves at 400 ms. The
						// grace period and fades are rendered by FocusHeader.
						f := player.frameSig.Get()
						hover := f >= 6 && f < 24
						opt.Hovered, opt.Motion.At = &hover, player.at()
					}
					workspace.FocusHeader(focus, opt)
					return
				}
				mygo.Row().Style(style.Height(48), style.Padding(0, 12, 0, 12), style.Align(style.Center)).Children(func() {
					on := mygo.NewSignal(mygo.Untrack(focus.SwitchOn))
					mygo.Watch(focus.SwitchOn, func(v, _ bool) { on.Set(v) })
					ui.Switch(on, "专注模式").OnChange(func() {
						if on.Peek() {
							player.reset()
							focus.EnterFromSwitch()
						}
					})
				})
			})
			mygo.Column().Style(style.Padding(6, 20, 24), style.Gap(8)).Children(func() {
				mygo.Text("阅读札记").Style(
					style.FontSize(20), style.FontWeight(600),
					style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.Foreground) }),
				)
				ui.Label("把今天读到的一段话留在这里。", ui.LabelProps{Muted: true})
			})
		})
	})
}

func libraryLoadingStory() {
	c := mygo.Current()
	getTheme := theme.Bound()
	load := &workspace.LoadingState{}
	player := newWorkspacePlaybackAt(c.Now(), 42)
	scene := mygo.NewSignal(0)
	reduced := mygo.NewSignal(false)
	type loadingStep struct {
		sc     int
		f      int
		origin time.Time
	}
	mygo.Watch(func() loadingStep {
		return loadingStep{sc: scene.Get(), f: player.frameSig.Get(), origin: player.originSig.Get()}
	}, func(cur, _ loadingStep) {
		load.Begin(cur.origin, cur.sc == 2)
		completeFrame := 120
		if cur.sc == 3 {
			completeFrame = 12
		}
		if cur.f >= completeFrame {
			done := cur.origin.Add(time.Duration(completeFrame) * time.Second / 60)
			load.Complete(done)
			// The recording commits the result here. Carry its two frames
			// across a skipped display refresh or a suspended window.
			load.Drawn(done)
			if cur.f > completeFrame {
				load.Drawn(done.Add(time.Second / 60))
			}
		}
	})
	view := mygo.Column().Style(style.Width(style.Fill), style.Gap(10))
	view.Children(func() {
		segments := []ui.Segment{{Label: "首次载入"}, {Label: "目录骨架"}, {Label: "添加文件夹"}, {Label: "快速载入"}}
		ui.Segmented(scene, segments, ui.ControlProps{AriaLabel: "载入场景"}).OnChange(func() {
			player.replay(c.Now())
		})
		ui.Checkbox(reduced, "克制动效")
		player.controls(150, func() {})
		page := mygo.Column().Style(
			style.Width(style.Fill), style.MaxWidth(520), style.Height(202), style.Overflow(style.Clip),
			style.Dynamic(func() style.Attr {
				t := getTheme()
				return style.Of(
					style.Radius(t.Geo.CardRadius),
					style.Background(theme.Color(t.Colors.Background)),
					theme.ShadowAttr(t.Shadows.Frame),
				)
			}),
		)
		page.Children(func() {
			mygo.Column().Style(style.Padding(16), style.Gap(10)).Children(func() {
				mygo.Text("阅读笔记").Style(
					style.FontSize(17), style.FontWeight(600),
					style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.Foreground) }),
				)
				for _, title := range []string{"山间散步", "沿河的旧书店", "来年春天的书单"} {
					ui.Label(title, ui.LabelProps{Muted: true})
				}
			})
			mygo.Dynamic(func() {
				sc := scene.Get()
				f := player.frameSig.Get()
				completeFrame := 120
				if sc == 3 {
					completeFrame = 12
				}
				const total = 15000
				read := min(total, f*total/completeFrame)
				opt := workspace.MotionOptions{At: player.at(), ReducedMotion: reduced.Get()}
				if sc == 1 {
					workspace.LoadingRows(load, opt)
				} else {
					workspace.LoadingVeil(load, workspace.LoadingProps{Read: read, Total: total, Motion: opt})
				}
			})
		})
	})
}

func updatePillStory() {
	c := mygo.Current()
	stage := mygo.NewSignal(workspace.UpdateAvailable)
	player := newWorkspacePlayback()
	reduced := mygo.NewSignal(false)
	view := mygo.Column().Style(style.Width(style.Fill), style.Gap(10))
	view.Children(func() {
		ui.Checkbox(reduced, "克制动效")
		player.controls(120, func() { stage.Set(workspace.UpdateDownloading) })
		mygo.Watch(func() bool {
			return stage.Get() == workspace.UpdateDownloading && player.frameSig.Get() == 120
		}, func(ready, _ bool) {
			if ready {
				stage.Set(workspace.UpdateReady)
			}
		})
		mygo.Row().Style(style.Height(44), style.Gap(12), style.Align(style.Center)).Children(func() {
			mygo.Dynamic(func() {
				st := stage.Get()
				f := player.frameSig.Get()
				origin := player.originSig.Get()
				opt := workspace.MotionOptions{ReducedMotion: reduced.Get()}
				if !origin.IsZero() {
					opt.At = player.at()
				}
				pill := workspace.UpdatePill(workspace.UpdatePillProps{
					Stage: st, Progress: float64(f) / 120, Started: origin, Motion: opt,
				}).Style(style.AlignSelf(style.Center))
				pill.OnClick(func() {
					switch stage.Peek() {
					case workspace.UpdateAvailable:
						stage.Set(workspace.UpdateDownloading)
						player.replay(c.Now())
					case workspace.UpdateReady:
						stage.Set(workspace.UpdateInstalling)
					}
				})
			})
			mygo.Show(func() bool { return stage.Get() != workspace.UpdateAvailable }, func() {
				ui.Button("还原示例", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM}).OnClick(func() {
					stage.Set(workspace.UpdateAvailable)
					player.reset()
				})
			})
		})
	})
}
