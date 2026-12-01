package board

import (
	"fmt"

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

func (e editor) plate(el mygo.Element) mygo.Element {
	theme.Surface(el, theme.Color(e.t.Colors.Popover), e.t.Geo.ControlRadius)
	theme.ApplyShadow(el, e.t.Shadows.Popover)
	return el
}

func (e editor) bar(key, label string) mygo.Element {
	return e.plate(mygo.Row(e.c.Key(key)).Absolute().Role(mygo.RoleToolbar).Label(label).
		FocusGroup(mygo.Horizontal).Padding(4).AlignItems(mygo.Center))
}

func toolProps(selected bool) ui.ButtonProps {
	return ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, Selected: selected}
}

func (e editor) chrome(width float32) {
	c, s := e.c, e.viewState
	const unit = 32
	tools := boardTools()
	visible := max(1, min(11, int((width-110)/unit)-2))
	barWidth := float32((visible+2)*unit + 20)
	left := max(float32(50), (width-barWidth)/2)
	margin := float32(12)
	e.bar("board-menu", "画板菜单").Top(10).Left(margin).Children(func() {
		menu := ui.IconButton(c, "menu", "画板菜单选项", toolProps(s.popup == "menu")).Size(28, 30).Tooltip("画板菜单")
		if menu.Clicked() {
			e.toggle("menu")
		}
	})
	e.bar("board-tools", "画板工具").Left(left).Top(10).Children(func() {
		lock := icon.Name("lock-open")
		if s.locked {
			lock = "lock"
		}
		button := ui.IconButton(c.Key("lock"), lock, "保持绘图工具", toolProps(s.locked)).Size(unit, 32).
			Role(mygo.RoleToggleButton).Checked(s.locked).KeyShortcuts(0, mygo.KeyQ).Tooltip("绘制后保持当前工具 · Q")
		if button.Clicked() {
			s.locked = !s.locked
			e.focusCanvas()
		}
		e.divider()
		for _, tool := range tools[:visible] {
			on := s.tool == tool.kind
			button := ui.IconButton(c.Key(tool.label), tool.glyph, tool.label, toolProps(on)).Size(unit, 32).
				Role(mygo.RoleToggleButton).Checked(on).KeyShortcuts(0, tool.letter).Tooltip(tool.label + " · " + tool.hint)
			if tool.kind != handTool {
				button.Children(func() {
					mygo.Text(c, tool.hint).Absolute().Right(2).Bottom(0).FontSize(8).LineHeight(1).
						TextColor(theme.Color(e.t.Colors.MutedForeground)).PassThrough().AccessHidden(true)
				})
			}
			if button.Clicked() {
				e.activate(tool.kind)
			}
		}
		e.divider()
		glyph := icon.Name("ellipsis")
		selected := false
		for _, tool := range tools[visible:] {
			if s.tool == tool.kind {
				glyph, selected = tool.glyph, true
			}
		}
		more := ui.IconButton(c.Key("more"), glyph, "更多工具", toolProps(selected || s.popup == "extra")).Size(unit, 32).Tooltip("更多工具")
		if more.Clicked() {
			e.toggle("extra")
		}
	})
	e.footer(margin)
	if s.active == s && s.edit == nil {
		e.properties()
	}
	switch s.popup {
	case "extra":
		menu := e.plate(mygo.Scroll(c.Key("extra-menu")).Absolute().Top(54).Left(max(margin, left+barWidth-166)).Width(166).
			Height(min(float32(len(tools)-visible)*29+10, max(80, s.view.size.Y-114))).Padding(5).Role(mygo.RoleGroup).Label("更多绘图工具"))
		menu.Children(func() {
			for _, tool := range tools[visible:] {
				props := toolProps(s.tool == tool.kind)
				props.Icon = tool.glyph
				props.Disabled = tool.kind == Image && (e.p.Image == nil || e.p.ChooseImage == nil)
				btn := ui.Button(c, tool.label, props).FillWidth().Justify(mygo.Start).Height(29).KeyShortcuts(0, tool.letter)
				if btn.Clicked() {
					e.activate(tool.kind)
				}
			}
		})
	case "menu":
		e.plate(mygo.Column(c.Key("main-menu")).Absolute().Left(margin).Top(54).Padding(5).Width(150)).Children(func() {
			if ui.Button(c, "适应画板", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, Icon: "fit-page"}).FillWidth().Justify(mygo.Start).Clicked() {
				s.fit()
				s.popup = ""
				e.focusCanvas()
			}
			if !e.standalone || e.p.OnClose != nil {
				if ui.Button(c, "返回文档", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, Icon: "arrow-left"}).FillWidth().Justify(mygo.Start).Clicked() {
					e.close()
				}
			}
		})
	case "help":
		e.help(margin)
	}
}

func (e editor) toggle(popup string) {
	e.take()
	e.notify(e.finishLabel())
	if e.popup == popup {
		e.popup = ""
	} else {
		e.popup = popup
	}
	e.c.Invalidate()
}

func (e editor) divider() {
	mygo.Box(e.c).Width(1).Height(18).MarginX(3).Background(theme.Color(e.t.Colors.Border)).AccessHidden(true)
}

func (e editor) footer(margin float32) {
	c, s := e.c, e.viewState
	e.bar("zoom", "画布缩放").Left(margin).Bottom(margin).Children(func() {
		if ui.IconButton(c, "minus", "缩小").Size(27, 28).Tooltip("缩小").Clicked() {
			e.zoom(1 / 1.2)
			e.focusCanvas()
		}
		if ui.Button(c, e.zoomLabel(), ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, AriaLabel: "重置缩放"}).Size(54, 28).Tooltip("重置缩放").Clicked() {
			s.view.zoomAt(1, mul(s.view.size, .5))
			e.focusCanvas()
		}
		if ui.IconButton(c, "plus", "放大").Size(27, 28).Tooltip("放大").Clicked() {
			e.zoom(1.2)
			e.focusCanvas()
		}
	})
	e.bar("history", "画板历史").Left(margin + 124).Bottom(margin).Children(func() {
		undo := toolProps(false)
		undo.Disabled = len(s.past) == 0
		redo := toolProps(false)
		redo.Disabled = len(s.future) == 0
		if ui.IconButton(c, "arrow-undo", "撤销", undo).Size(28, 28).Tooltip("撤销").Clicked() {
			e.focusCanvas()
			e.notify(s.Undo())
		}
		if ui.IconButton(c, "arrow-redo", "重做", redo).Size(28, 28).Tooltip("重做").Clicked() {
			e.focusCanvas()
			e.notify(s.Redo())
		}
	})
	e.bar("help", "画板帮助").Right(margin).Bottom(margin).Children(func() {
		if ui.IconButton(c, "circle-question", "快捷键", toolProps(s.popup == "help")).Size(28, 28).Tooltip("快捷键").Clicked() {
			e.toggle("help")
		}
	})
}

func (e editor) help(margin float32) {
	c := e.c
	e.plate(mygo.Column(c.Key("key-help")).Absolute().Right(margin).Bottom(56).Gap(7).Padding(12).Width(214).Role(mygo.RoleGroup).Label("画板快捷键")).Children(func() {
		mygo.Text(c, "快捷键").FontSize(13).FontWeight(600).TextColor(theme.Color(e.t.Colors.Foreground))
		mod := "Ctrl"
		if mygo.Cmd == mygo.Super {
			mod = "⌘"
		}
		for _, entry := range [][2]string{{"选择 / 抓手", "V / H"}, {"矩形 / 菱形 / 椭圆", "R / D / O"}, {"箭头 / 线条 / 自由书写", "A / L / P"}, {"文字 / 便签 / 画框", "T / N / F"}, {"编辑标签", "Enter"}, {"撤销 / 重做", mod + " Z / ⇧ Z"}, {"适应画板", "⇧ 1"}} {
			mygo.Row(c).FillWidth().Justify(mygo.SpaceBetween).Children(func() {
				mygo.Text(c, entry[0]).FontSize(11).TextColor(theme.Color(e.t.Colors.Foreground))
				mygo.Text(c, entry[1]).FontSize(11).TextColor(theme.Color(e.t.Colors.MutedForeground))
			})
		}
	})
}

type swatch struct {
	name  string
	color mygo.Color
}

// Quiet's five quick picks are scene data, independent of the surrounding chrome.
func quickPicks(fill, sticky bool) [5]swatch {
	if !fill {
		return [5]swatch{{"黑", inkColor(mygo.Transparent)}, {"红", mygo.Hex("#e03131")}, {"绿", mygo.Hex("#2f9e44")}, {"蓝", mygo.Hex("#1971c2")}, {"橙", mygo.Hex("#f08c00")}}
	}
	if sticky {
		return [5]swatch{{"黄", mygo.Hex("#ffdf6b")}, {"粉", mygo.Hex("#fcc2d7")}, {"绿", mygo.Hex("#b2f2bb")}, {"蓝", mygo.Hex("#a5d8ff")}, {"橙", mygo.Hex("#ffd8a8")}}
	}
	return [5]swatch{{"透明", mygo.Transparent}, {"红", mygo.Hex("#ffc9c9")}, {"绿", mygo.Hex("#b2f2bb")}, {"蓝", mygo.Hex("#a5d8ff")}, {"黄", mygo.Hex("#ffec99")}}
}

func (e editor) properties() {
	s := e.viewState
	shape := Shape{Kind: s.tool, Stroke: s.stroke, Fill: s.fill}
	if s.tool == Sticky {
		shape.Fill = s.stickyFill
	}
	if i := s.scene.index(s.selected); i >= 0 {
		shape = s.scene[i]
	}
	switch shape.Kind {
	case selectTool, handTool, eraserTool, Image:
		return
	}
	e.plate(mygo.Column(e.c.Key("properties")).Absolute().Top(61).Left(12).Gap(10).Padding(10).Role(mygo.RoleGroup).Label("图形属性")).Children(func() {
		e.paletteRow("描边", false, shape)
		if shape.Kind == Sticky || shape.Kind == Rectangle || shape.Kind == Ellipse || shape.Kind == Diamond {
			e.paletteRow("背景", true, shape)
		}
	})
}

func (e editor) paletteRow(label string, fill bool, shape Shape) {
	c := e.c
	mygo.Column(c).Gap(5).Children(func() {
		mygo.Text(c, label).FontSize(11).TextColor(theme.Color(e.t.Colors.MutedForeground))
		mygo.Row(c).Gap(4).Role(mygo.RoleRadioGroup).Label(label + "色").FocusGroup(mygo.Horizontal).Children(func() {
			current := inkColor(shape.Stroke)
			if fill {
				current = fillColor(shape)
			}
			for _, pick := range quickPicks(fill, shape.Kind == Sticky) {
				on := current == pick.color
				name := fmt.Sprintf("%s · %s", label, pick.name)
				button := mygo.ButtonBase(c.Key(name)).Label(name).Tooltip(name).Size(21, 21).Radius(5).Role(mygo.RoleRadio).Checked(on).
					Border(1, theme.Color(e.t.Colors.Border)).FocusRing(false).Cursor(mygo.CursorPointer)
				color := sceneColor(pick.color, e.t.BoardFilter)
				if color.A == 0 {
					button.Background(theme.Color(e.t.Colors.Background)).Draw(func(p *mygo.Painter, r mygo.Rect) {
						p.Line(r.X+3, r.Y+r.H-3, r.X+r.W-3, r.Y+3, 1.2, theme.Color(e.t.Colors.Destructive))
					})
				} else {
					button.Background(color)
					if on {
						button.Children(func() {
							check := mygo.RGB(30, 30, 30)
							if int(color.R)*3+int(color.G)*6+int(color.B) < 1340 {
								check = mygo.RGB(255, 255, 255)
							}
							icon.Glyph(c, "check", 12, check).AccessHidden(true)
						})
					}
				}
				if on || button.FocusVisible() {
					theme.ApplyFocusRing(button, e.t, false)
				}
				if button.Clicked() {
					e.notify(e.applyColor(fill, pick.color))
					e.focusCanvas()
				}
			}
		})
	})
}
