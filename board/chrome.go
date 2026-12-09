package board

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

type toolSpec struct {
	kind          Kind
	glyph         icon.Name
	label, hint   string
	letter, digit mygo.Key
}

func boardTools() [13]toolSpec {
	return [...]toolSpec{
		{handTool, "hand", "抓手", "H", mygo.KeyH, 0},
		{selectTool, "pointer", "选择", "V", mygo.KeyV, mygo.Key1},
		{Rectangle, "shape-square", "矩形", "R", mygo.KeyR, mygo.Key2},
		{Diamond, "diamond", "菱形", "D", mygo.KeyD, mygo.Key3},
		{Ellipse, "shape-circle", "椭圆", "O", mygo.KeyO, mygo.Key4},
		{Arrow, "arrow-right", "箭头", "A", mygo.KeyA, mygo.Key5},
		{Line, "shape-line", "线条", "L", mygo.KeyL, mygo.Key6},
		{Freehand, "pen-line", "自由书写", "P", mygo.KeyP, mygo.Key7},
		{Text, "type", "文字", "T", mygo.KeyT, mygo.Key8},
		{Sticky, "sticky-note", "便签", "N", mygo.KeyN, 0},
		{eraserTool, "eraser", "橡皮", "E", mygo.KeyE, mygo.Key0},
		{Frame, "frame", "画框", "F", mygo.KeyF, 0},
		{Image, "image", "插入图像", "9", mygo.Key9, 0},
	}
}

func toolLabel(kind Kind) string {
	for _, spec := range boardTools() {
		if spec.kind == kind {
			return spec.label
		}
	}
	return string(kind)
}

func (v *viewState) plate(el mygo.Element) mygo.Element {
	theme.SurfaceFunc(el,
		func() s.Color { return theme.Color(v.theme().Colors.Popover) },
		func() float32 { return v.theme().Geo.ControlRadius },
	)
	return el.Style(s.Dynamic(func() s.Attr {
		return theme.ShadowAttr(v.theme().Shadows.Popover)
	}))
}

func (v *viewState) bar(key, label string) mygo.Element {
	return v.plate(mygo.Row().Key(key).Role(mygo.RoleToolbar).Label(label).
		FocusGroup(mygo.Horizontal).Style(
		s.Position(s.Absolute), s.Padding(4), s.Align(s.Center),
	))
}

func toolProps(selected bool) ui.ButtonProps {
	return ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, Selected: selected}
}

func toolPropsFunc(selected func() bool) ui.ButtonProps {
	return ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, SelectedWhen: selected}
}

type propsPanelKey struct {
	show    bool
	hasFill bool
	sticky  bool
}

func (v *viewState) mountChrome(chromeWidth *mygo.Memo[float32]) {
	const unit = 32
	tools := boardTools()
	margin := float32(12)

	visibleMemo := mygo.NewMemo(func() int {
		return max(1, min(11, int((chromeWidth.Get()-110)/unit)-2))
	})
	barLeft := func() float32 {
		w := chromeWidth.Get()
		vis := visibleMemo.Get()
		barWidth := float32((vis+2)*unit + 20)
		return max(float32(50), (w-barWidth)/2)
	}

	v.bar("board-menu", "画板菜单").Style(s.Top(10), s.Left(margin)).Children(func() {
		props := toolPropsFunc(func() bool { return v.popupSig.Get() == "menu" })
		ui.IconButton("menu", "画板菜单选项", props).
			Style(s.Width(28), s.Height(30)).
			Tooltip("画板菜单").
			OnClick(func() { v.toggle("menu") })
	})

	v.bar("board-tools", "画板工具").Style(
		s.Top(10),
		s.Left(func() s.Length { return s.Px(barLeft()) }),
	).Children(func() {
		lockedMemo := mygo.NewMemo(func() bool {
			v.rev.Get()
			return v.locked
		})
		mygo.DynamicOn(lockedMemo.Get, func(locked bool) {
			lock := icon.Name("lock-open")
			if locked {
				lock = "lock"
			}
			ui.IconButton(lock, "保持绘图工具", toolProps(locked)).Key("lock").
				Style(s.Width(unit), s.Height(32)).
				Role(mygo.RoleToggleButton).Checked(locked).
				KeyShortcuts(0, mygo.KeyQ).
				Tooltip("绘制后保持当前工具 · Q").
				OnClick(func() {
					v.locked = !v.locked
					v.bump()
					v.focusCanvas()
				})
		})
		v.divider()
		mygo.DynamicOn(visibleMemo.Get, func(visible int) {
			for _, tool := range tools[:visible] {
				tool := tool
				on := func() bool {
					v.rev.Get()
					return v.tool == tool.kind
				}
				button := ui.IconButton(tool.glyph, tool.label, toolPropsFunc(on)).Key(tool.label).
					Style(s.Width(unit), s.Height(32)).
					Role(mygo.RoleToggleButton).Checked(on).
					KeyShortcuts(0, tool.letter).
					Tooltip(tool.label + " · " + tool.hint).
					OnClick(func() { v.activate(tool.kind) })
				if tool.kind != handTool {
					button.Children(func() {
						mygo.Text(tool.hint).Style(
							s.Position(s.Absolute), s.Right(2), s.Bottom(0),
							s.FontSize(8), s.LineHeight(1),
							s.TextColor(func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }),
						).PassThrough(true).AccessHidden(true)
					})
				}
			}
		})
		v.divider()
		moreGlyph := mygo.NewMemo(func() icon.Name {
			v.rev.Get()
			vis := visibleMemo.Get()
			for _, tool := range tools[vis:] {
				if v.tool == tool.kind {
					return tool.glyph
				}
			}
			return "ellipsis"
		})
		moreSelected := func() bool {
			if v.popupSig.Get() == "extra" {
				return true
			}
			v.rev.Get()
			vis := visibleMemo.Get()
			for _, tool := range tools[vis:] {
				if v.tool == tool.kind {
					return true
				}
			}
			return false
		}
		mygo.DynamicOn(moreGlyph.Get, func(glyph icon.Name) {
			ui.IconButton(glyph, "更多工具", toolPropsFunc(moreSelected)).Key("more").
				Style(s.Width(unit), s.Height(32)).
				Tooltip("更多工具").
				OnClick(func() { v.toggle("extra") })
		})
	})

	v.mountFooter(margin)

	propsKey := mygo.NewMemo(func() propsPanelKey {
		if v.editSig.Get() != nil {
			return propsPanelKey{}
		}
		shape := v.inspectedShape()
		if !v.state.isActive(v) {
			return propsPanelKey{}
		}
		switch shape.Kind {
		case selectTool, handTool, eraserTool, Image:
			return propsPanelKey{}
		}
		return propsPanelKey{
			show:    true,
			hasFill: shape.Kind == Sticky || shape.Kind == Rectangle || shape.Kind == Ellipse || shape.Kind == Diamond,
			sticky:  shape.Kind == Sticky,
		}
	})
	mygo.DynamicOn(propsKey.Get, func(k propsPanelKey) {
		if k.show {
			v.mountProperties(k)
		}
	})

	mygo.DynamicOn(v.popupSig.Get, func(popup string) {
		switch popup {
		case "extra":
			menu := v.plate(mygo.ScrollView().Key("extra-menu").Role(mygo.RoleGroup).Label("更多绘图工具")).Style(
				s.Position(s.Absolute), s.Top(54), s.Width(166), s.Padding(5),
				s.Left(func() s.Length {
					vis := visibleMemo.Get()
					barWidth := float32((vis+2)*unit + 20)
					return s.Px(max(margin, barLeft()+barWidth-166))
				}),
				s.Height(func() s.Length {
					v.rev.Get()
					vis := visibleMemo.Get()
					return s.Px(min(float32(len(tools)-vis)*29+10, max(80, v.view.size.Y-114)))
				}),
			)
			menu.Children(func() {
				mygo.DynamicOn(visibleMemo.Get, func(visible int) {
					for _, tool := range tools[visible:] {
						tool := tool
						props := toolPropsFunc(func() bool {
							v.rev.Get()
							return v.tool == tool.kind
						})
						props.Icon = tool.glyph
						props.Disabled = tool.kind == Image && (v.p.Image == nil || v.p.ChooseImage == nil)
						ui.Button(tool.label, props).
							Style(s.Width(s.Fill), s.Justify(s.Start), s.Height(29)).
							KeyShortcuts(0, tool.letter).
							OnClick(func() { v.activate(tool.kind) })
					}
				})
			})
		case "menu":
			v.plate(mygo.Column().Key("main-menu")).Style(
				s.Position(s.Absolute), s.Left(margin), s.Top(54), s.Padding(5), s.Width(150),
			).Children(func() {
				ui.Button("适应画板", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, Icon: "fit-page"}).
					Style(s.Width(s.Fill), s.Justify(s.Start)).
					OnClick(func() {
						v.fit()
						v.setPopup("")
						v.focusCanvas()
					})
				if !v.standalone || v.p.OnClose != nil {
					ui.Button("返回文档", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, Icon: "arrow-left"}).
						Style(s.Width(s.Fill), s.Justify(s.Start)).
						OnClick(v.close)
				}
			})
		case "help":
			v.mountHelp(margin)
		}
	})
}

func (v *viewState) toggle(popup string) {
	v.take()
	v.notify(v.finishLabel())
	if v.popup == popup {
		v.setPopup("")
	} else {
		v.setPopup(popup)
	}
}

func (v *viewState) divider() {
	mygo.Box().Style(
		s.Width(1), s.Height(18), s.MarginX(3),
		s.Background(func() s.Color { return theme.Color(v.theme().Colors.Border) }),
	).AccessHidden(true)
}

func (v *viewState) mountFooter(margin float32) {
	v.bar("zoom", "画布缩放").Style(s.Left(margin), s.Bottom(margin)).Children(func() {
		ui.IconButton("minus", "缩小").
			Style(s.Width(27), s.Height(28)).Tooltip("缩小").
			OnClick(func() {
				v.zoom(1 / 1.2)
				v.focusCanvas()
			})
		ui.Button("", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, AriaLabel: "重置缩放"}).
			Style(s.Width(54), s.Height(28)).Tooltip("重置缩放").
			OnClick(func() {
				v.view.zoomAt(1, mul(v.view.size, .5))
				v.bump()
				v.focusCanvas()
			}).Children(func() {
			mygo.Text(func() string {
				v.rev.Get()
				return v.zoomLabel()
			}).Style(s.SingleLine(true))
		})
		ui.IconButton("plus", "放大").
			Style(s.Width(27), s.Height(28)).Tooltip("放大").
			OnClick(func() {
				v.zoom(1.2)
				v.focusCanvas()
			})
	})
	v.bar("history", "画板历史").Style(s.Left(margin+124), s.Bottom(margin)).Children(func() {
		undo := toolProps(false)
		undo.DisabledWhen = func() bool { return !v.state.canUndo() }
		redo := toolProps(false)
		redo.DisabledWhen = func() bool { return !v.state.canRedo() }
		ui.IconButton("arrow-undo", "撤销", undo).
			Style(s.Width(28), s.Height(28)).Tooltip("撤销").
			OnClick(func() {
				v.focusCanvas()
				v.notify(v.undo())
			})
		ui.IconButton("arrow-redo", "重做", redo).
			Style(s.Width(28), s.Height(28)).Tooltip("重做").
			OnClick(func() {
				v.focusCanvas()
				v.notify(v.redo())
			})
	})
	v.bar("help", "画板帮助").Style(s.Right(margin), s.Bottom(margin)).Children(func() {
		props := toolPropsFunc(func() bool { return v.popupSig.Get() == "help" })
		ui.IconButton("circle-question", "快捷键", props).
			Style(s.Width(28), s.Height(28)).Tooltip("快捷键").
			OnClick(func() { v.toggle("help") })
	})
}

func (v *viewState) mountHelp(margin float32) {
	fg := func() s.Color { return theme.Color(v.theme().Colors.Foreground) }
	muted := func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }
	v.plate(mygo.Column().Key("key-help").Role(mygo.RoleGroup).Label("画板快捷键")).Style(
		s.Position(s.Absolute), s.Right(margin), s.Bottom(56), s.Gap(7), s.Padding(12), s.Width(214),
	).Children(func() {
		mygo.Text("快捷键").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(fg))
		mod := "Ctrl"
		if mygo.Cmd == mygo.Super {
			mod = "⌘"
		}
		for _, entry := range [][2]string{
			{"选择 / 抓手", "V / H"},
			{"矩形 / 菱形 / 椭圆", "R / D / O"},
			{"箭头 / 线条 / 自由书写", "A / L / P"},
			{"文字 / 便签 / 画框", "T / N / F"},
			{"编辑标签", "Enter"},
			{"撤销 / 重做", mod + " Z / ⇧ Z"},
			{"适应画板", "⇧ 1"},
		} {
			mygo.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
				mygo.Text(entry[0]).Style(s.FontSize(11), s.TextColor(fg))
				mygo.Text(entry[1]).Style(s.FontSize(11), s.TextColor(muted))
			})
		}
	})
}

type swatch struct {
	name  string
	color s.Color
}

// Quiet's five quick picks are scene data, independent of the surrounding chrome.
func quickPicks(fill, sticky bool) [5]swatch {
	if !fill {
		return [5]swatch{{"黑", inkColor(s.Transparent)}, {"红", s.Hex("#e03131")}, {"绿", s.Hex("#2f9e44")}, {"蓝", s.Hex("#1971c2")}, {"橙", s.Hex("#f08c00")}}
	}
	if sticky {
		return [5]swatch{{"黄", s.Hex("#ffdf6b")}, {"粉", s.Hex("#fcc2d7")}, {"绿", s.Hex("#b2f2bb")}, {"蓝", s.Hex("#a5d8ff")}, {"橙", s.Hex("#ffd8a8")}}
	}
	return [5]swatch{{"透明", s.Transparent}, {"红", s.Hex("#ffc9c9")}, {"绿", s.Hex("#b2f2bb")}, {"蓝", s.Hex("#a5d8ff")}, {"黄", s.Hex("#ffec99")}}
}

func (v *viewState) mountProperties(k propsPanelKey) {
	v.plate(mygo.Column().Key("properties").Role(mygo.RoleGroup).Label("图形属性")).Style(
		s.Position(s.Absolute), s.Top(61), s.Left(12), s.Gap(10), s.Padding(10),
	).Children(func() {
		v.paletteRow("描边", false, k.sticky)
		if k.hasFill {
			v.paletteRow("背景", true, k.sticky)
		}
	})
}

func (v *viewState) paletteRow(label string, fill, sticky bool) {
	mygo.Column().Style(s.Gap(5)).Children(func() {
		mygo.Text(label).Style(
			s.FontSize(11),
			s.TextColor(func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }),
		)
		mygo.Row().Role(mygo.RoleRadioGroup).Label(label + "色").FocusGroup(mygo.Horizontal).Style(s.Gap(4)).Children(func() {
			for _, pick := range quickPicks(fill, sticky) {
				pick := pick
				on := func() bool {
					shape := v.inspectedShape()
					current := inkColor(shape.Stroke)
					if fill {
						current = fillColor(shape)
					}
					return sameColor(current, pick.color)
				}
				name := fmt.Sprintf("%s · %s", label, pick.name)
				var button mygo.Element
				button = mygo.ButtonBase().Key(name).Label(name).Tooltip(name).
					Role(mygo.RoleRadio).Checked(on).FocusRing(false).
					OnClick(func() {
						v.notify(v.applyColor(fill, pick.color))
						v.focusCanvas()
					})
				button.Style(
					s.Width(21), s.Height(21), s.Radius(5),
					s.BorderWidth(1), s.Cursor(s.CursorPointer),
					s.Dynamic(func() s.Attr {
						t := v.theme()
						color := sceneColor(pick.color, t.BoardFilter)
						bg := color
						if color.A == 0 {
							bg = theme.Color(t.Colors.Background)
						}
						attrs := []s.Attr{
							s.BorderColor(theme.Color(t.Colors.Border)),
							s.Background(bg),
						}
						if on() || button.FocusVisible() {
							attrs = append(attrs, theme.FocusRingAttr(t, false))
						} else {
							attrs = append(attrs, s.Shadow(s.BoxShadow{}))
						}
						return s.Of(attrs...)
					}),
				)
				if pick.color.A == 0 {
					var diagColor s.Color
					mygo.Effect(func() {
						v.state.track()
						diagColor = theme.Color(v.theme().Colors.Destructive)
						button.Repaint()
					})
					button.Draw(func(p *mygo.Painter, r mygo.Rect) {
						p.StrokePolyline([][2]float32{{r.X + 3, r.Y + r.H - 3}, {r.X + r.W - 3, r.Y + 3}}, 1.2, diagColor)
					})
				} else {
					button.Children(func() {
						mygo.Show(on, func() {
							checkColor := func() s.Color {
								color := sceneColor(pick.color, v.theme().BoardFilter)
								if int(color.R)*3+int(color.G)*6+int(color.B) < 1340 {
									return s.RGB(255, 255, 255)
								}
								return s.RGB(30, 30, 30)
							}
							icon.Glyph("check", 12, s.Transparent).Style(s.TextColor(checkColor)).AccessHidden(true)
						})
					})
				}
			}
		})
	})
}
