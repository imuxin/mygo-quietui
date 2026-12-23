package board

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

type toolSpec struct {
	kind          Kind
	glyph         icon.Name
	label, hint   string
	letter, digit mygo.Key
}

func boardTools() [13]toolSpec {
	return [...]toolSpec{
		{handTool, "hand", locale.Hand(), "H", mygo.KeyH, 0},
		{selectTool, "pointer", locale.Selection(), "V", mygo.KeyV, mygo.Key1},
		{Rectangle, "shape-square", locale.Rectangle(), "R", mygo.KeyR, mygo.Key2},
		{Diamond, "diamond", locale.Diamond(), "D", mygo.KeyD, mygo.Key3},
		{Ellipse, "shape-circle", locale.Ellipse(), "O", mygo.KeyO, mygo.Key4},
		{Arrow, "arrow-right", locale.Arrow(), "A", mygo.KeyA, mygo.Key5},
		{Line, "shape-line", locale.Line(), "L", mygo.KeyL, mygo.Key6},
		{Freehand, "pen-line", locale.Draw(), "P", mygo.KeyP, mygo.Key7},
		{Text, "type", locale.TextLabel(), "T", mygo.KeyT, mygo.Key8},
		{Sticky, "sticky-note", locale.StickyNote(), "N", mygo.KeyN, 0},
		{eraserTool, "eraser", locale.Eraser(), "E", mygo.KeyE, mygo.Key0},
		{Frame, "frame", locale.Frame(), "F", mygo.KeyF, 0},
		{Image, "image", locale.InsertImage(), "9", mygo.Key9, 0},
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
	return el.Style(
		s.Overflow(s.Clip),
		s.Dynamic(func() s.Attr {
			return theme.ShadowAttr(v.theme().Shadows.Popover)
		}),
	)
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
	freehand, pen bool
	show          bool
	hasFill       bool
	sticky        bool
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

	watchPopup := func(sig *mygo.Signal[bool]) {
		mygo.Watch(sig.Get, func(open, _ bool) {
			if !open {
				return
			}
			v.take()
			v.notify(v.finishLabel())
			for _, other := range []*mygo.Signal[bool]{v.menuOpen, v.extraOpen, v.helpOpen} {
				if other != sig && other.Peek() {
					other.Set(false)
				}
			}
		})
	}
	watchPopup(v.menuOpen)
	watchPopup(v.extraOpen)
	watchPopup(v.helpOpen)
	v.findPanel()

	v.bar("board-menu", locale.BoardMenu()).Style(s.Top(10), s.Left(margin)).Children(func() {
		ui.MenuFunc(v.menuOpen, locale.BoardOptions(), func() []ui.MenuItem {
			items := []ui.MenuItem{
				{Label: locale.FindText(), Icon: "search", OnSelect: func() { v.findOpen.Set(true) }},
				{
					Label: locale.FitToBoard(),
					Icon:  "fit-page",
					OnSelect: func() {
						v.fit()
						v.syncZoom()
						v.syncCameraForEdit()
						v.repaintCanvas()
						v.focusCanvas()
					},
				},
			}
			if !v.standalone || v.p.OnClose != nil {
				items = append(items, ui.MenuItem{
					Label:    locale.BackToDocument(),
					Icon:     "arrow-left",
					OnSelect: v.close,
				})
			}
			return items
		}, ui.MenuProps{
			Icon:      "menu",
			IconOnly:  true,
			AriaLabel: locale.BoardOptions(),
			Width:     150,
		}).Style(s.Width(28), s.Height(30)).Tooltip(locale.BoardMenu())
	})

	v.bar("board-tools", locale.BoardTools()).Style(
		s.Top(10),
		s.Left(func() s.Length { return s.Px(barLeft()) }),
	).Children(func() {
		mygo.DynamicOn(v.lockedSig.Get, func(locked bool) {
			lock := icon.Name("lock-open")
			if locked {
				lock = "lock"
			}
			ui.IconButton(lock, locale.KeepToolActive(), toolProps(locked)).Key("lock").
				Style(s.Width(unit), s.Height(32)).
				Role(mygo.RoleToggleButton).Checked(locked).
				KeyShortcuts(0, mygo.KeyQ).
				Tooltip(locale.KeepToolActiveAfterDrawingQ()).
				OnClick(func() {
					v.setLocked(!v.locked)
					v.focusCanvas()
				})
		})
		v.divider()
		mygo.DynamicOn(visibleMemo.Get, func(visible int) {
			for _, tool := range tools[:visible] {
				tool := tool
				on := func() bool { return v.toolSel.Is(tool.kind) }
				button := ui.IconButton(tool.glyph, tool.label, toolPropsFunc(on)).Key(tool.label).
					Style(s.Width(unit), s.Height(32)).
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
			active := v.toolSig.Get()
			vis := visibleMemo.Get()
			for _, tool := range tools[vis:] {
				if active == tool.kind {
					return tool.glyph
				}
			}
			return "ellipsis"
		})
		mygo.DynamicOn(moreGlyph.Get, func(glyph icon.Name) {
			ui.MenuFunc(v.extraOpen, locale.MoreTools(), func() []ui.MenuItem {
				vis := visibleMemo.Peek()
				active := v.toolSig.Peek()
				items := make([]ui.MenuItem, 0, len(tools)-vis)
				for _, tool := range tools[vis:] {
					tool := tool
					items = append(items, ui.MenuItem{
						Label:    tool.label,
						Icon:     tool.glyph,
						Shortcut: tool.hint,
						Kind:     ui.MenuRadio,
						Checked:  active == tool.kind,
						Disabled: tool.kind == Image && (v.p.Image == nil || v.p.ChooseImage == nil),
						OnSelect: func() { v.activate(tool.kind) },
					})
				}
				return items
			}, ui.MenuProps{
				Icon:      glyph,
				IconOnly:  true,
				AriaLabel: locale.MoreTools(),
				Width:     166,
				AlignEnd:  true,
			}).Key("more").Style(s.Width(unit), s.Height(32)).Tooltip(locale.MoreTools())
		})
	})

	v.mountFooter(margin)

	propsKey := mygo.NewMemo(func() propsPanelKey {
		if v.editSig.Get() != nil {
			return propsPanelKey{}
		}
		inspected := v.inspectedSig.Get()
		if !inspected.active {
			return propsPanelKey{}
		}
		switch inspected.kind {
		case selectTool, handTool, eraserTool, Image:
			return propsPanelKey{}
		}
		return propsPanelKey{
			show:     true,
			freehand: inspected.kind == Freehand, pen: inspected.kind != Text && inspected.kind != Sticky && inspected.kind != Frame,
			hasFill: inspected.kind == Sticky || inspected.kind == Rectangle || inspected.kind == Ellipse || inspected.kind == Diamond,
			sticky:  inspected.kind == Sticky,
		}
	})
	mygo.DynamicOn(propsKey.Get, func(k propsPanelKey) {
		if k.show {
			v.mountProperties(k)
		}
	})
}

func (v *viewState) divider() {
	mygo.Box().Style(
		s.Width(1), s.Height(18), s.MarginX(3),
		s.Background(func() s.Color { return theme.Color(v.theme().Colors.Border) }),
	).AccessHidden(true)
}

func (v *viewState) mountFooter(margin float32) {
	v.bar("zoom", locale.ZoomCanvas()).Style(s.Left(margin), s.Bottom(margin)).Children(func() {
		ui.IconButton("minus", locale.ZoomOut()).
			Style(s.Width(27), s.Height(28)).Tooltip(locale.ZoomOut()).
			OnClick(func() {
				v.zoom(1 / 1.2)
				v.focusCanvas()
			})
		ui.Button("", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, AriaLabel: locale.ResetZoom()}).
			Style(s.Width(54), s.Height(28)).Tooltip(locale.ResetZoom()).
			OnClick(func() {
				v.view.zoomAt(1, mul(v.view.size, .5))
				v.syncZoom()
				v.syncCameraForEdit()
				v.repaintCanvas()
				v.focusCanvas()
			}).Children(func() {
			mygo.Text(func() string {
				return fmt.Sprintf("%.0f%%", v.zoomSig.Get()*100)
			}).Style(s.SingleLine(true))
		})
		ui.IconButton("plus", locale.ZoomIn()).
			Style(s.Width(27), s.Height(28)).Tooltip(locale.ZoomIn()).
			OnClick(func() {
				v.zoom(1.2)
				v.focusCanvas()
			})
	})
	v.bar("history", locale.BoardHistory()).Style(s.Left(margin+124), s.Bottom(margin)).Children(func() {
		undo := toolProps(false)
		undo.DisabledWhen = func() bool { return !v.state.canUndo() }
		redo := toolProps(false)
		redo.DisabledWhen = func() bool { return !v.state.canRedo() }
		ui.IconButton("arrow-undo", locale.Undo(), undo).
			Style(s.Width(28), s.Height(28)).Tooltip(locale.Undo()).
			OnClick(func() {
				v.focusCanvas()
				v.notify(v.undo())
			})
		ui.IconButton("arrow-redo", locale.Redo(), redo).
			Style(s.Width(28), s.Height(28)).Tooltip(locale.Redo()).
			OnClick(func() {
				v.focusCanvas()
				v.notify(v.redo())
			})
	})
	v.bar("help", locale.BoardHelp()).Style(s.Right(margin), s.Bottom(margin)).Children(func() {
		props := toolPropsFunc(v.helpOpen.Get)
		props.HasPopup = mygo.PopupDialog
		helpBtn := ui.IconButton("circle-question", locale.KeyboardShortcuts(), props).
			Style(s.Width(28), s.Height(28)).Tooltip(locale.KeyboardShortcuts())
		ui.Popover(v.helpOpen, helpBtn, v.mountHelpBody, ui.PopoverProps{
			Width:     224,
			AlignEnd:  true,
			AriaLabel: locale.BoardShortcuts(),
		})
	})
}

func (v *viewState) mountHelpBody() {
	fg := func() s.Color { return theme.Color(v.theme().Colors.Foreground) }
	muted := func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }
	mygo.Column().Key("key-help").Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
		mygo.Text(locale.KeyboardShortcuts()).Style(s.FontSize(13), s.FontWeight(600), s.TextColor(fg))
		mod := "Ctrl"
		if mygo.Cmd == mygo.Super {
			mod = "⌘"
		}
		for _, entry := range [][2]string{
			{locale.SelectHand(), "V / H"},
			{locale.RectangleDiamondEllipse(), "R / D / O"},
			{locale.ArrowLineFreehand(), "A / L / P"},
			{locale.TextNoteFrame(), "T / N / F"},
			{locale.EditLabel(), "Enter"},
			{locale.UndoRedo(), mod + " Z / ⇧ Z"},
			{locale.FitToBoard(), "⇧ 1"},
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
		return [5]swatch{{locale.Black(), inkColor(s.Color{})}, {locale.Red(), s.Hex("#e03131")}, {locale.Green(), s.Hex("#2f9e44")}, {locale.Blue(), s.Hex("#1971c2")}, {locale.Orange(), s.Hex("#f08c00")}}
	}
	if sticky {
		return [5]swatch{{locale.Yellow(), s.Hex("#ffdf6b")}, {locale.Pink(), s.Hex("#fcc2d7")}, {locale.Green(), s.Hex("#b2f2bb")}, {locale.Blue(), s.Hex("#a5d8ff")}, {locale.Orange(), s.Hex("#ffd8a8")}}
	}
	return [5]swatch{{locale.Transparent(), s.Transparent}, {locale.Red(), s.Hex("#ffc9c9")}, {locale.Green(), s.Hex("#b2f2bb")}, {locale.Blue(), s.Hex("#a5d8ff")}, {locale.Yellow(), s.Hex("#ffec99")}}
}

func (v *viewState) mountProperties(k propsPanelKey) {
	v.plate(mygo.Column().Key("properties").Role(mygo.RoleGroup).Label(locale.ShapeProperties())).Style(
		s.Position(s.Absolute), s.Top(61), s.Left(12), s.MaxHeight(s.Percent(60)), s.Overflow(s.Scroll), s.Gap(10), s.Padding(10),
	).Children(func() {
		v.paletteRow(locale.Stroke(), false, k.sticky)
		if k.hasFill {
			v.paletteRow(locale.Background(), true, k.sticky)
		}
		if k.pen {
			v.penControls(k)
		}
	})
}

func (v *viewState) paletteRow(label string, fill, sticky bool) {
	sel := v.strokeSel
	if fill {
		sel = v.fillSel
	}
	mygo.Column().Style(s.Gap(5)).Children(func() {
		mygo.Text(label).Style(
			s.FontSize(11),
			s.TextColor(func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }),
		)
		mygo.Row().Role(mygo.RoleRadioGroup).Label(locale.ShapeColor(label)).FocusGroup(mygo.Horizontal).Style(s.Gap(4)).Children(func() {
			for _, pick := range quickPicks(fill, sticky) {
				pick := pick
				on := func() bool { return sel.Is(pick.color) }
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
						ring := theme.FocusRingAttr(t, false)
						attrs := []s.Attr{
							s.BorderColor(theme.Color(t.Colors.Border)),
							s.Background(bg),
							s.Shadow(s.BoxShadow{}),
							s.FocusVisible(ring),
							s.Checked(ring),
						}
						if pick.color.A != 0 {
							checkColor := s.RGB(30, 30, 30)
							if int(color.R)*3+int(color.G)*6+int(color.B) < 1340 {
								checkColor = s.RGB(255, 255, 255)
							}
							attrs = append(attrs, s.TextColor(checkColor))
						}
						return s.Of(attrs...)
					}),
				)
				if pick.color.A == 0 {
					var diagColor s.Color
					mygo.Effect(func() {
						diagColor = theme.Color(v.theme().Colors.Destructive)
						button.Repaint()
					})
					button.Draw(func(p *mygo.Painter, r mygo.Rect) {
						p.StrokePolyline([][2]float32{{r.X + 3, r.Y + r.H - 3}, {r.X + r.W - 3, r.Y + 3}}, 1.2, diagColor)
					})
				} else {
					button.Children(func() {
						mygo.Show(on, func() {
							icon.Glyph("check", 12, s.Color{}).AccessHidden(true)
						})
					})
				}
			}
		})
	})
}
