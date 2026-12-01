package main

import (
	"fmt"
	"unicode/utf8"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

func controlStories() []story {
	return []story{
		{ID: "control-buttons", Group: "基础控件", Title: "按钮与图标按钮", Draw: controlButtonsStory},
		{ID: "control-fields", Group: "基础控件", Title: "输入框与选择框", Draw: controlFieldsStory},
		{ID: "control-choices", Group: "基础控件", Title: "复选、单选与开关", Draw: controlChoicesStory},
		{ID: "control-colors", Group: "基础控件", Title: "色块与透明度滑块", Draw: controlColorsStory},
		{ID: "control-badges", Group: "基础控件", Title: "状态徽章与筛选标签", Draw: controlBadgesStory},
		{ID: "control-keyboard", Group: "基础控件", Title: "快捷键与连续按键", Draw: controlKeyboardStory},
		{ID: "control-toolbar", Group: "基础控件", Title: "格式工具条与块手柄", Draw: controlToolbarStory},
		{ID: "control-cards", Group: "基础控件", Title: "设置卡片与分隔线", Draw: controlCardsStory},
	}
}

// The window owns these demo values, so both sides of a theme comparison show the same edits.
type controlStoryKey string

func controlStoryRow(c *mygo.Context, draw func()) {
	mygo.Row(c).Wrap().Gap(8).AlignItems(mygo.Center).Children(draw)
}

func controlButtonsStory(c *mygo.Context) {
	type tasks struct{ Pending, Done, Size int }
	s := mygo.Local(c.Root(), controlStoryKey("buttons"), func() tasks { return tasks{Pending: 3} })
	mygo.Column(c).FillWidth().Gap(12).Children(func() {
		ui.Label(c, fmt.Sprintf("待办清单 · 剩余 %d 项，已完成 %d 项", s.Pending, s.Done))
		sizes := []ui.ButtonSize{ui.SizeDefault, ui.SizeSM, ui.SizeTool, ui.SizeXS, ui.SizeLG}
		ui.Segmented(c, &s.Size, []ui.Segment{{Label: "默认"}, {Label: "小号"}, {Label: "工具"}, {Label: "特小"}, {Label: "大号"}}, ui.ControlProps{AriaLabel: "按钮尺寸"})
		size := sizes[s.Size]
		controlStoryRow(c, func() {
			if ui.Button(c, "完成一项", ui.ButtonProps{Size: size, Disabled: s.Pending == 0}).Clicked() {
				s.Pending--
				s.Done++
			}
			if ui.Button(c, "撤销完成", ui.ButtonProps{Variant: ui.ButtonOutline, Size: size, Disabled: s.Done == 0}).Clicked() {
				s.Done--
				s.Pending++
			}
			if ui.Button(c, "添加两项", ui.ButtonProps{Variant: ui.ButtonSecondary, Size: size}).Clicked() {
				s.Pending += 2
			}
			if ui.Button(c, "添加一项", ui.ButtonProps{Variant: ui.ButtonGhost, Size: size, Icon: "plus"}).Clicked() {
				s.Pending++
			}
			if ui.Button(c, "清空清单", ui.ButtonProps{Variant: ui.ButtonDestructive, Size: size, Disabled: s.Pending+s.Done == 0}).Clicked() {
				s.Pending, s.Done = 0, 0
			}
			if ui.Button(c, "恢复示例", ui.ButtonProps{Variant: ui.ButtonLink, Size: size}).Clicked() {
				s.Pending, s.Done = 3, 0
			}
		})
		controlStoryRow(c, func() {
			for i, name := range []string{"大号", "默认", "小号", "工具", "特小"} {
				label := name + "按钮添加一项"
				size := []ui.ButtonSize{ui.SizeLG, ui.SizeDefault, ui.SizeSM, ui.SizeTool, ui.SizeXS}[i]
				if ui.IconButton(c, "plus", label, ui.ButtonProps{Variant: ui.ButtonOutline, Size: size}).Tooltip(label).Clicked() {
					s.Pending++
				}
			}
		})
	})
}

func controlFieldsStory(c *mygo.Context) {
	type form struct{ Title, Search, Visibility, Notes, Version string }
	s := mygo.Local(c.Root(), controlStoryKey("fields"), func() form {
		return form{Title: "阅读笔记", Visibility: "仅自己可见", Version: "第一版"}
	})
	mygo.Column(c).FillWidth().MaxWidth(360).Gap(8).Children(func() {
		title := ui.Label(c, "文档标题")
		in := ui.Field(c, &s.Title, ui.FieldProps{Placeholder: "输入标题", Invalid: s.Title == ""}).LabelledBy(title)
		if s.Title == "" {
			msg := ui.Label(c, "标题不能为空").TextColor(theme.Color(theme.Current(c).Colors.Destructive))
			in.ErrorMessage(msg)
		}
		search := ui.Label(c, "搜索目录")
		ui.Field(c, &s.Search, ui.FieldProps{Size: ui.FieldSM, Placeholder: "输入关键词"}).LabelledBy(search)
		visibility := ui.Label(c, "共享范围")
		ui.Select(c, &s.Visibility, []string{"仅自己可见", "团队可见", "有链接的人可见"}).LabelledBy(visibility)
		summary := ui.Label(c, "摘要")
		area := ui.Textarea(c, &s.Notes, ui.FieldProps{Placeholder: "写下这篇笔记的要点"}).LabelledBy(summary)
		area.DescribedBy(ui.Label(c, fmt.Sprintf("已输入 %d 个字", utf8.RuneCountInString(s.Notes)), ui.LabelProps{Muted: true}))
		version := ui.Label(c, "已归档的版本", ui.LabelProps{Disabled: true})
		ui.Field(c, &s.Version, ui.FieldProps{Size: ui.FieldSM, Disabled: true}).LabelledBy(version)
	})
}

func controlChoicesStory(c *mygo.Context) {
	type choices struct {
		Images, Attachments, Notify bool
		Range, View                 int
	}
	s := mygo.Local(c.Root(), controlStoryKey("choices"), func() choices { return choices{Images: true} })
	mygo.Column(c).FillWidth().Gap(12).Children(func() {
		ui.Label(c, "导出内容")
		state := mygo.CheckOff
		switch {
		case s.Images && s.Attachments:
			state = mygo.CheckOn
		case s.Images || s.Attachments:
			state = mygo.CheckMixed
		}
		if ui.CheckboxState(c, &state, "选择所有媒体").Changed() {
			s.Images, s.Attachments = state == mygo.CheckOn, state == mygo.CheckOn
		}
		controlStoryRow(c, func() {
			ui.Checkbox(c, &s.Images, "图片")
			ui.Checkbox(c, &s.Attachments, "附件")
		})
		ui.Switch(c, &s.Notify, "导出完成后通知我")
		ui.RadioGroup(c, "导出范围", func() {
			ui.Radio(c, &s.Range, 0, "当前文档")
			ui.Radio(c, &s.Range, 1, "整个文件夹")
		}).Row().Wrap().Gap(12)
		ui.Label(c, "预览布局")
		ui.Segmented(c, &s.View, []ui.Segment{
			{Icon: "view-grid", AriaLabel: "网格布局"}, {Icon: "view-list", AriaLabel: "列表布局"}, {Label: "时间线", Disabled: true},
		}, ui.ControlProps{AriaLabel: "预览布局"})
	})
}

func controlColorsStory(c *mygo.Context) {
	type paint struct {
		Color   int
		Opacity float64
		Mixed   bool
	}
	s := mygo.Local(c.Root(), controlStoryKey("colors"), func() paint { return paint{Opacity: 0.7} })
	t := theme.Current(c)
	names := []string{"蓝", "绿", "黄", "橙", "红", "粉", "紫", "青", "天蓝", "灰"}
	mygo.Column(c).FillWidth().MaxWidth(340).Gap(12).Children(func() {
		ui.Label(c, "批注颜色")
		ui.RadioGroup(c, "批注颜色", func() {
			for i, name := range names {
				pair := t.Colors.Chips[i]
				ui.Swatch(c, &s.Color, i, theme.Color(pair.Fill), name+"色", ui.SwatchProps{CheckColor: theme.Color(pair.Ink)})
			}
		}).Row().Wrap()
		ui.Label(c, fmt.Sprintf("批注透明度 · %.0f%%", 100*s.Opacity))
		if ui.Slider(c, &s.Opacity, 0, 1, ui.SliderProps{AriaLabel: "批注透明度", Step: 0.05, Mixed: s.Mixed}).Changed() {
			s.Mixed = false
		}
		ui.Checkbox(c, &s.Mixed, "多个批注的透明度不同")
		pair := t.Colors.Chips[s.Color]
		theme.Surface(mygo.Row(c).Height(40).PaddingX(12), theme.Color(pair.Fill).Alpha(float32(s.Opacity)), t.Geo.ControlRadius).Children(func() {
			mygo.Text(c, names[s.Color]+"色批注").TextColor(theme.Color(pair.Ink)).FontSize(t.Geo.Body)
		})
	})
}

func controlBadgesStory(c *mygo.Context) {
	removed := mygo.Local(c.Root(), controlStoryKey("badges"), func() [3]bool { return [3]bool{} })
	mygo.Column(c).FillWidth().Gap(12).Children(func() {
		ui.Label(c, "文档状态")
		controlStoryRow(c, func() {
			ui.Badge(c, "草稿")
			ui.Badge(c, "已发布", ui.BadgeProps{Variant: ui.BadgePrimary})
			ui.Badge(c, "只读", ui.BadgeProps{Variant: ui.BadgeOutline})
			ui.Badge(c, "已过期", ui.BadgeProps{Variant: ui.BadgeDestructive})
		})
		ui.Label(c, "当前筛选条件")
		controlStoryRow(c, func() {
			for i, text := range []string{"状态为在读", "超过三百页", "有读书笔记"} {
				if !removed[i] && ui.Badge(c.Key(i), text, ui.BadgeProps{Variant: ui.BadgeChip, Chip: i, Closable: true, AriaLabel: "移除筛选：" + text}).Clicked() {
					removed[i] = true
				}
			}
		})
		if ui.Button(c, "恢复筛选条件", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM, Icon: "undo", Disabled: *removed == [3]bool{}}).Clicked() {
			*removed = [3]bool{}
		}
	})
}

func controlKeyboardStory(c *mygo.Context) {
	type shortcuts struct{ Pinned, Notes bool }
	s := mygo.Local(c.Root(), controlStoryKey("keyboard"), func() shortcuts { return shortcuts{} })
	mygo.Column(c).FillWidth().Gap(12).Children(func() {
		controlStoryRow(c, func() {
			ui.Kbd(c, "P")
			ui.Label(c, "切换置顶")
		})
		controlStoryRow(c, func() {
			ui.KbdGroup(c, []string{"G"}, []string{"N"})
			ui.Label(c, "跳到笔记")
		})
		controlStoryRow(c, func() {
			ui.KbdGroup(c, []string{"⇧", "Tab"})
			ui.Label(c, "焦点移到上一项")
		})
		pad := ui.Button(c, "试用快捷键", ui.ButtonProps{Variant: ui.ButtonOutline})
		waiting := mygo.Local(pad, controlStoryKey("chord"), func() bool { return false })
		switch {
		case !pad.Focused(), pad.Shortcut(0, mygo.KeyEscape):
			*waiting = false
		case pad.Shortcut(0, mygo.KeyP):
			s.Pinned, *waiting = !s.Pinned, false
		case pad.Shortcut(0, mygo.KeyG):
			*waiting = true
		case *waiting && pad.Shortcut(0, mygo.KeyN):
			s.Notes, *waiting = true, false
		}
		status := "文档未置顶"
		if s.Pinned {
			status = "文档已置顶"
		}
		if s.Notes {
			status += " · 当前位于笔记"
		}
		if *waiting {
			status = "已按 G，等待 N"
		}
		ui.Label(c, status, ui.LabelProps{Muted: true}).Role(mygo.RoleStatus)
	})
}

func controlToolbarStory(c *mygo.Context) {
	type format struct {
		Bold, Italic bool
		Size, Blocks int
		Kind         string
	}
	s := mygo.Local(c.Root(), controlStoryKey("toolbar"), func() format { return format{Size: 16, Blocks: 1, Kind: "段落"} })
	t := theme.Current(c)
	mygo.Column(c).FillWidth().Gap(12).Children(func() {
		ui.Toolbar(c, func() {
			ui.ToggleGroup(c, "字形", func() {
				ui.Toggle(c, &s.Bold, "", ui.ToggleProps{Icon: "bold", AriaLabel: "粗体"}).Tooltip("粗体")
				ui.Toggle(c, &s.Italic, "", ui.ToggleProps{Icon: "italic", AriaLabel: "斜体"}).Tooltip("斜体")
			})
			ui.ButtonGroupSeparator(c)
			ui.ButtonGroup(c, func() {
				if ui.IconButton(c, "minus", "减小字号", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM, Disabled: s.Size <= 12}).Clicked() {
					s.Size -= 2
				}
				if ui.IconButton(c, "plus", "增大字号", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM, Disabled: s.Size >= 28}).Clicked() {
					s.Size += 2
				}
			})
		}).Label("文字格式")
		controlStoryRow(c, func() {
			glyph := icon.Name("type")
			if s.Kind == "列表" {
				glyph = "view-list"
			}
			handle := ui.BlockHandle(c, glyph, "更改块类型", ui.BlockHandleProps{GlyphColor: theme.Color(t.Colors.Chips[0].Ink)})
			handle.Menu(func(m *mygo.Menu) {
				for _, kind := range []string{"段落", "列表"} {
					if m.Item(kind).Checked(s.Kind == kind).Chosen() {
						s.Kind = kind
					}
				}
			})
			preview := mygo.Text(c, fmt.Sprintf("%s · 阅读笔记", s.Kind)).FontSize(float32(s.Size)).TextColor(theme.Color(t.Colors.Foreground))
			if s.Bold {
				preview.Bold()
			}
			if s.Italic {
				preview.Italic()
			}
		})
		controlStoryRow(c, func() {
			add := ui.BlockHandle(c, "", "添加内容块")
			add.Menu(func(m *mygo.Menu) {
				if m.Item("添加空段落").Chosen() {
					s.Blocks++
				}
				if m.Item("移除末段").Disabled(s.Blocks < 2).Chosen() {
					s.Blocks--
				}
			})
			ui.Label(c, fmt.Sprintf("共 %d 个内容块", s.Blocks), ui.LabelProps{Muted: true})
		})
	})
}

func controlCardsStory(c *mygo.Context) {
	type settings struct {
		Sync, Offline bool
		Order         string
	}
	s := mygo.Local(c.Root(), controlStoryKey("cards"), func() settings { return settings{Sync: true, Order: "最近编辑"} })
	ui.Card(c, func() {
		ui.Item(c, "云端同步", "在其他设备上继续编辑这份笔记。", func() {
			ui.Switch(c, &s.Sync, "", ui.ControlProps{AriaLabel: "云端同步"})
		})
		ui.Separator(c)
		ui.Item(c, "离线副本", "将最近打开的文档保存在此设备。", func() {
			ui.Toggle(c, &s.Offline, "保留副本", ui.ToggleProps{Outline: true})
		})
		ui.Separator(c)
		ui.Item(c, "默认排序", "文件夹打开时使用此顺序。", func() {
			ui.Select(c, &s.Order, []string{"最近编辑", "按标题"}, ui.FieldProps{AriaLabel: "默认排序", Size: ui.FieldSM}).Width(104)
		})
		controlStoryRow(c, func() {
			mygo.Row(c).Gap(8).Padding(8, 16).Children(func() {
				ui.Badge(c, "本机偏好", ui.BadgeProps{Variant: ui.BadgeOutline})
				ui.Separator(c, ui.SeparatorProps{Vertical: true})
				if ui.Button(c, "还原默认设置", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS}).Clicked() {
					*s = settings{Sync: true, Order: "最近编辑"}
				}
			})
		})
	}).FillWidth().MaxWidth(460)
}
