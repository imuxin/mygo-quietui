package main

import (
	"fmt"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

// The window owns these demo values, so both sides of a theme comparison show the same edits.
func controlStories() []story {
	buttons := newControlButtonsState()
	fields := newControlFieldsState()
	choices := newControlChoicesState()
	colors := newControlColorsState()
	badges := newControlBadgesState()
	keyboard := newControlKeyboardState()
	toolbar := newControlToolbarState()
	cards := newControlCardsState()
	return []story{
		{ID: "control-buttons", Group: "基础控件", Title: "按钮与图标按钮", Draw: buttons.draw},
		{ID: "control-fields", Group: "基础控件", Title: "输入框与选择框", Draw: fields.draw},
		{ID: "control-choices", Group: "基础控件", Title: "复选、单选与开关", Draw: choices.draw},
		{ID: "control-colors", Group: "基础控件", Title: "色块与透明度滑块", Draw: colors.draw},
		{ID: "control-badges", Group: "基础控件", Title: "状态徽章与筛选标签", Draw: badges.draw},
		{ID: "control-keyboard", Group: "基础控件", Title: "快捷键与连续按键", Draw: keyboard.draw},
		{ID: "control-toolbar", Group: "基础控件", Title: "格式工具条与块手柄", Draw: toolbar.draw},
		{ID: "control-cards", Group: "基础控件", Title: "设置卡片与分隔线", Draw: cards.draw},
	}
}

func controlStoryRow(draw func()) {
	mygo.Row().Style(style.Wrap(true), style.Gap(8), style.Align(style.Center)).Children(draw)
}

type controlButtonsState struct {
	pending, done, size *mygo.Signal[int]
}

func newControlButtonsState() *controlButtonsState {
	return &controlButtonsState{
		pending: mygo.NewSignal(3),
		done:    mygo.NewSignal(0),
		size:    mygo.NewSignal(0),
	}
}

func (s *controlButtonsState) draw() {
	mygo.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		mygo.Dynamic(func() {
			ui.Label(fmt.Sprintf("待办清单 · 剩余 %d 项，已完成 %d 项", s.pending.Get(), s.done.Get()))
		})
		sizes := []ui.ButtonSize{ui.SizeDefault, ui.SizeSM, ui.SizeTool, ui.SizeXS, ui.SizeLG}
		ui.Segmented(s.size, []ui.Segment{{Label: "默认"}, {Label: "小号"}, {Label: "工具"}, {Label: "特小"}, {Label: "大号"}}, ui.ControlProps{AriaLabel: "按钮尺寸"})
		mygo.DynamicOn(s.size.Get, func(idx int) {
			size := sizes[idx]
			controlStoryRow(func() {
				ui.Button("完成一项", ui.ButtonProps{
					Size:         size,
					DisabledWhen: func() bool { return s.pending.Get() == 0 },
				}).OnClick(func() {
					s.pending.Set(s.pending.Peek() - 1)
					s.done.Set(s.done.Peek() + 1)
				})
				ui.Button("撤销完成", ui.ButtonProps{
					Variant:      ui.ButtonOutline,
					Size:         size,
					DisabledWhen: func() bool { return s.done.Get() == 0 },
				}).OnClick(func() {
					s.done.Set(s.done.Peek() - 1)
					s.pending.Set(s.pending.Peek() + 1)
				})
				ui.Button("添加两项", ui.ButtonProps{Variant: ui.ButtonSecondary, Size: size}).OnClick(func() {
					s.pending.Set(s.pending.Peek() + 2)
				})
				ui.Button("添加一项", ui.ButtonProps{Variant: ui.ButtonGhost, Size: size, Icon: "plus"}).OnClick(func() {
					s.pending.Set(s.pending.Peek() + 1)
				})
				ui.Button("清空清单", ui.ButtonProps{
					Variant:      ui.ButtonDestructive,
					Size:         size,
					DisabledWhen: func() bool { return s.pending.Get()+s.done.Get() == 0 },
				}).OnClick(func() {
					s.pending.Set(0)
					s.done.Set(0)
				})
				ui.Button("恢复示例", ui.ButtonProps{Variant: ui.ButtonLink, Size: size}).OnClick(func() {
					s.pending.Set(3)
					s.done.Set(0)
				})
			})
		})
		controlStoryRow(func() {
			for i, name := range []string{"大号", "默认", "小号", "工具", "特小"} {
				label := name + "按钮添加一项"
				sz := []ui.ButtonSize{ui.SizeLG, ui.SizeDefault, ui.SizeSM, ui.SizeTool, ui.SizeXS}[i]
				ui.IconButton("plus", label, ui.ButtonProps{Variant: ui.ButtonOutline, Size: sz}).Tooltip(label).OnClick(func() {
					s.pending.Set(s.pending.Peek() + 1)
				})
			}
		})
	})
}

type controlFieldsState struct {
	title, search, visibility, notes, version *mygo.Signal[string]
}

func newControlFieldsState() *controlFieldsState {
	return &controlFieldsState{
		title:      mygo.NewSignal("阅读笔记"),
		search:     mygo.NewSignal(""),
		visibility: mygo.NewSignal("仅自己可见"),
		notes:      mygo.NewSignal(""),
		version:    mygo.NewSignal("第一版"),
	}
}

func (s *controlFieldsState) draw() {
	getTheme := theme.Bound()
	mygo.Column().Style(style.Width(style.Fill), style.MaxWidth(360), style.Gap(8)).Children(func() {
		title := ui.Label("文档标题")
		in := ui.Field(s.title, ui.FieldProps{
			Placeholder: "输入标题",
			InvalidWhen: func() bool { return s.title.Get() == "" },
		}).LabelledBy(title)
		mygo.Show(func() bool { return s.title.Get() == "" }, func() {
			msg := ui.Label("标题不能为空").Style(
				style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.Destructive) }),
			)
			in.ErrorMessage(msg)
		})
		search := ui.Label("搜索目录")
		ui.Field(s.search, ui.FieldProps{Size: ui.FieldSM, Placeholder: "输入关键词"}).LabelledBy(search)
		visibility := ui.Label("共享范围")
		ui.Select(s.visibility, []string{"仅自己可见", "团队可见", "有链接的人可见"}).LabelledBy(visibility)
		summary := ui.Label("摘要")
		area := ui.Textarea(s.notes, ui.FieldProps{Placeholder: "写下这篇笔记的要点"}).LabelledBy(summary)
		count := mygo.Text(func() string {
			return fmt.Sprintf("已输入 %d 个字", utf8.RuneCountInString(s.notes.Get()))
		}).Style(style.Dynamic(func() style.Attr {
			t := getTheme()
			return style.Of(style.FontSize(t.Geo.Body), style.LineHeight(1.5), style.TextColor(theme.Color(t.Colors.MutedForeground)))
		}))
		area.DescribedBy(count)
		version := ui.Label("已归档的版本", ui.LabelProps{Disabled: true})
		ui.Field(s.version, ui.FieldProps{Size: ui.FieldSM, Disabled: true}).LabelledBy(version)
	})
}

type controlChoicesState struct {
	images, attachments, notify *mygo.Signal[bool]
	rangeVal, view              *mygo.Signal[int]
}

func newControlChoicesState() *controlChoicesState {
	return &controlChoicesState{
		images:      mygo.NewSignal(true),
		attachments: mygo.NewSignal(false),
		notify:      mygo.NewSignal(false),
		rangeVal:    mygo.NewSignal(0),
		view:        mygo.NewSignal(0),
	}
}

func (s *controlChoicesState) draw() {
	checkState := func(img, att bool) mygo.CheckState {
		switch {
		case img && att:
			return mygo.CheckOn
		case img || att:
			return mygo.CheckMixed
		default:
			return mygo.CheckOff
		}
	}
	allState := mygo.NewSignal(checkState(s.images.Peek(), s.attachments.Peek()))
	mygo.Watch(func() mygo.CheckState {
		return checkState(s.images.Get(), s.attachments.Get())
	}, func(st, _ mygo.CheckState) {
		allState.Set(st)
	})
	mygo.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Label("导出内容")
		ui.CheckboxState(allState, "选择所有媒体").OnChange(func() {
			on := allState.Peek() == mygo.CheckOn
			s.images.Set(on)
			s.attachments.Set(on)
		})
		controlStoryRow(func() {
			ui.Checkbox(s.images, "图片")
			ui.Checkbox(s.attachments, "附件")
		})
		ui.Switch(s.notify, "导出完成后通知我")
		ui.RadioGroup("导出范围", func() {
			ui.Radio(s.rangeVal, 0, "当前文档")
			ui.Radio(s.rangeVal, 1, "整个文件夹")
		}).Style(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(12))
		ui.Label("预览布局")
		ui.Segmented(s.view, []ui.Segment{
			{Icon: "view-grid", AriaLabel: "网格布局"}, {Icon: "view-list", AriaLabel: "列表布局"}, {Label: "时间线", Disabled: true},
		}, ui.ControlProps{AriaLabel: "预览布局"})
	})
}

type controlColorsState struct {
	color   *mygo.Signal[int]
	opacity *mygo.Signal[float64]
	mixed   *mygo.Signal[bool]
}

func newControlColorsState() *controlColorsState {
	return &controlColorsState{
		color:   mygo.NewSignal(0),
		opacity: mygo.NewSignal(0.7),
		mixed:   mygo.NewSignal(false),
	}
}

func (s *controlColorsState) draw() {
	getTheme := theme.Bound()
	names := []string{"蓝", "绿", "黄", "橙", "红", "粉", "紫", "青", "天蓝", "灰"}
	mygo.Column().Style(style.Width(style.Fill), style.MaxWidth(340), style.Gap(12)).Children(func() {
		ui.Label("批注颜色")
		ui.RadioGroup("批注颜色", func() {
			for i, name := range names {
				idx := i
				ui.Swatch(s.color, idx, style.Transparent, name+"色", ui.SwatchProps{
					FillWhen:       func() style.Color { return theme.Color(getTheme().Colors.Chips[idx].Fill) },
					CheckColorWhen: func() style.Color { return theme.Color(getTheme().Colors.Chips[idx].Ink) },
				})
			}
		}).Style(style.Direction(style.Horizontal), style.Wrap(true))
		mygo.Dynamic(func() {
			ui.Label(fmt.Sprintf("批注透明度 · %.0f%%", 100*s.opacity.Get()))
		})
		mygo.DynamicOn(s.mixed.Get, func(mixed bool) {
			ui.Slider(s.opacity, 0, 1, ui.SliderProps{AriaLabel: "批注透明度", Step: 0.05, Mixed: mixed}).OnChange(func() {
				s.mixed.Set(false)
			})
		})
		ui.Checkbox(s.mixed, "多个批注的透明度不同")
		preview := mygo.Row().Style(style.Height(40), style.Padding(0, 12, 0, 12), style.Align(style.Center))
		theme.SurfaceFunc(preview, func() style.Color {
			pair := getTheme().Colors.Chips[s.color.Get()]
			return theme.Color(pair.Fill).Alpha(float32(s.opacity.Get()))
		}, func() float32 { return getTheme().Geo.ControlRadius }).Children(func() {
			mygo.Text(func() string {
				return names[s.color.Get()] + "色批注"
			}).Style(
				style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.Chips[s.color.Get()].Ink) }),
				style.FontSize(func() float32 { return getTheme().Geo.Body }),
			)
		})
	})
}

type controlBadgesState struct {
	removed [3]*mygo.Signal[bool]
}

func newControlBadgesState() *controlBadgesState {
	return &controlBadgesState{
		removed: [3]*mygo.Signal[bool]{mygo.NewSignal(false), mygo.NewSignal(false), mygo.NewSignal(false)},
	}
}

func (s *controlBadgesState) draw() {
	mygo.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Label("文档状态")
		controlStoryRow(func() {
			ui.Badge("草稿")
			ui.Badge("已发布", ui.BadgeProps{Variant: ui.BadgePrimary})
			ui.Badge("只读", ui.BadgeProps{Variant: ui.BadgeOutline})
			ui.Badge("已过期", ui.BadgeProps{Variant: ui.BadgeDestructive})
		})
		ui.Label("当前筛选条件")
		controlStoryRow(func() {
			for i, text := range []string{"状态为在读", "超过三百页", "有读书笔记"} {
				idx := i
				label := text
				mygo.Show(func() bool { return !s.removed[idx].Get() }, func() {
					ui.Badge(label, ui.BadgeProps{
						Variant:   ui.BadgeChip,
						Chip:      idx,
						Closable:  true,
						AriaLabel: "移除筛选：" + label,
					}).Key(idx).OnClick(func() {
						s.removed[idx].Set(true)
					})
				})
			}
		})
		ui.Button("恢复筛选条件", ui.ButtonProps{
			Variant: ui.ButtonOutline,
			Size:    ui.SizeSM,
			Icon:    "undo",
			DisabledWhen: func() bool {
				return !s.removed[0].Get() && !s.removed[1].Get() && !s.removed[2].Get()
			},
		}).OnClick(func() {
			for i := range s.removed {
				s.removed[i].Set(false)
			}
		})
	})
}

type controlKeyboardState struct {
	pinned, notes *mygo.Signal[bool]
}

func newControlKeyboardState() *controlKeyboardState {
	return &controlKeyboardState{
		pinned: mygo.NewSignal(false),
		notes:  mygo.NewSignal(false),
	}
}

func (s *controlKeyboardState) draw() {
	waiting := mygo.NewSignal(false)
	mygo.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		controlStoryRow(func() {
			ui.Kbd("P")
			ui.Label("切换置顶")
		})
		controlStoryRow(func() {
			ui.KbdGroup([]string{"G"}, []string{"N"})
			ui.Label("跳到笔记")
		})
		controlStoryRow(func() {
			ui.KbdGroup([]string{"⇧", "Tab"})
			ui.Label("焦点移到上一项")
		})
		pad := ui.Button("试用快捷键", ui.ButtonProps{Variant: ui.ButtonOutline})
		pad.OnFocus(func(in bool) {
			if !in {
				waiting.Set(false)
			}
		})
		pad.OnKey(func(ev mygo.KeyEvent) bool {
			if ev.Mods != 0 {
				return false
			}
			switch ev.Key {
			case mygo.KeyEscape:
				waiting.Set(false)
				return true
			case mygo.KeyP:
				s.pinned.Set(!s.pinned.Peek())
				waiting.Set(false)
				return true
			case mygo.KeyG:
				waiting.Set(true)
				return true
			case mygo.KeyN:
				if waiting.Peek() {
					s.notes.Set(true)
					waiting.Set(false)
					return true
				}
			}
			return false
		})
		mygo.Dynamic(func() {
			status := "文档未置顶"
			if s.pinned.Get() {
				status = "文档已置顶"
			}
			if s.notes.Get() {
				status += " · 当前位于笔记"
			}
			if waiting.Get() {
				status = "已按 G，等待 N"
			}
			ui.Label(status, ui.LabelProps{Muted: true}).Role(mygo.RoleStatus)
		})
	})
}

type controlToolbarState struct {
	bold, italic *mygo.Signal[bool]
	size, blocks *mygo.Signal[int]
	kind         *mygo.Signal[string]
}

func newControlToolbarState() *controlToolbarState {
	return &controlToolbarState{
		bold:   mygo.NewSignal(false),
		italic: mygo.NewSignal(false),
		size:   mygo.NewSignal(16),
		blocks: mygo.NewSignal(1),
		kind:   mygo.NewSignal("段落"),
	}
}

func (s *controlToolbarState) draw() {
	getTheme := theme.Bound()
	mygo.Column().Style(style.Width(style.Fill), style.Gap(12)).Children(func() {
		ui.Toolbar(func() {
			ui.ToggleGroup("字形", func() {
				ui.Toggle(s.bold, "", ui.ToggleProps{Icon: "bold", AriaLabel: "粗体"}).Tooltip("粗体")
				ui.Toggle(s.italic, "", ui.ToggleProps{Icon: "italic", AriaLabel: "斜体"}).Tooltip("斜体")
			})
			ui.ButtonGroupSeparator()
			ui.ButtonGroup(func() {
				ui.IconButton("minus", "减小字号", ui.ButtonProps{
					Variant:      ui.ButtonOutline,
					Size:         ui.SizeSM,
					DisabledWhen: func() bool { return s.size.Get() <= 12 },
				}).OnClick(func() {
					s.size.Set(s.size.Peek() - 2)
				})
				ui.IconButton("plus", "增大字号", ui.ButtonProps{
					Variant:      ui.ButtonOutline,
					Size:         ui.SizeSM,
					DisabledWhen: func() bool { return s.size.Get() >= 28 },
				}).OnClick(func() {
					s.size.Set(s.size.Peek() + 2)
				})
			})
		}).Label("文字格式")
		controlStoryRow(func() {
			mygo.DynamicOn(s.kind.Get, func(kind string) {
				glyph := icon.Name("type")
				if kind == "列表" {
					glyph = "view-list"
				}
				handle := ui.BlockHandle(glyph, "更改块类型", ui.BlockHandleProps{
					GlyphColorWhen: func() style.Color { return theme.Color(getTheme().Colors.Chips[0].Ink) },
				})
				handle.Menu(func(m *mygo.Menu) {
					cur := s.kind.Peek()
					for _, k := range []string{"段落", "列表"} {
						k := k
						m.Item(k).Checked(cur == k).OnClick(func() {
							s.kind.Set(k)
						})
					}
				})
			})
			mygo.Text(func() string {
				return fmt.Sprintf("%s · 阅读笔记", s.kind.Get())
			}).Style(style.Dynamic(func() style.Attr {
				attrs := []style.Attr{
					style.FontSize(float32(s.size.Get())),
					style.TextColor(theme.Color(getTheme().Colors.Foreground)),
				}
				if s.bold.Get() {
					attrs = append(attrs, style.FontWeight(style.Bold))
				}
				if s.italic.Get() {
					attrs = append(attrs, style.Italic(true))
				}
				return style.Of(attrs...)
			}))
		})
		controlStoryRow(func() {
			add := ui.BlockHandle("", "添加内容块")
			add.Menu(func(m *mygo.Menu) {
				m.Item("添加空段落").OnClick(func() {
					s.blocks.Set(s.blocks.Peek() + 1)
				})
				m.Item("移除末段").Disabled(s.blocks.Peek() < 2).OnClick(func() {
					s.blocks.Set(s.blocks.Peek() - 1)
				})
			})
			mygo.Dynamic(func() {
				ui.Label(fmt.Sprintf("共 %d 个内容块", s.blocks.Get()), ui.LabelProps{Muted: true})
			})
		})
	})
}

type controlCardsState struct {
	sync, offline *mygo.Signal[bool]
	order         *mygo.Signal[string]
}

func newControlCardsState() *controlCardsState {
	return &controlCardsState{
		sync:    mygo.NewSignal(true),
		offline: mygo.NewSignal(false),
		order:   mygo.NewSignal("最近编辑"),
	}
}

func (s *controlCardsState) draw() {
	ui.Card(func() {
		ui.Item("云端同步", "在其他设备上继续编辑这份笔记。", func() {
			ui.Switch(s.sync, "", ui.ControlProps{AriaLabel: "云端同步"})
		})
		ui.Separator()
		ui.Item("离线副本", "将最近打开的文档保存在此设备。", func() {
			ui.Toggle(s.offline, "保留副本", ui.ToggleProps{Outline: true})
		})
		ui.Separator()
		ui.Item("默认排序", "文件夹打开时使用此顺序。", func() {
			ui.Select(s.order, []string{"最近编辑", "按标题"}, ui.FieldProps{AriaLabel: "默认排序", Size: ui.FieldSM}).Style(style.Width(104))
		})
		controlStoryRow(func() {
			mygo.Row().Style(style.Gap(8), style.Padding(8, 16)).Children(func() {
				ui.Badge("本机偏好", ui.BadgeProps{Variant: ui.BadgeOutline})
				ui.Separator(ui.SeparatorProps{Vertical: true})
				ui.Button("还原默认设置", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS}).OnClick(func() {
					s.sync.Set(true)
					s.offline.Set(false)
					s.order.Set("最近编辑")
				})
			})
		})
	}).Style(style.Width(style.Fill), style.MaxWidth(460))
}
