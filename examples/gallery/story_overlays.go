package main

import (
	"fmt"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

func overlayStories() []story {
	const group = "浮层与反馈"
	return []story{
		{ID: "overlay-menu", Group: group, Title: "菜单与子菜单", Draw: overlayMenuStory},
		{ID: "overlay-popover", Group: group, Title: "表单浮层", Draw: overlayPopoverStory},
		{ID: "overlay-dialog", Group: group, Title: "对话框", Draw: overlayDialogStory},
		{ID: "overlay-alert", Group: group, Title: "确认对话框", Draw: overlayAlertStory},
		{ID: "overlay-tooltip", Group: group, Title: "工具提示", Draw: overlayTooltipStory},
		{ID: "overlay-toast", Group: group, Title: "堆叠通知", Draw: overlayToastStory},
		{ID: "overlay-scroll", Group: group, Title: "渐隐滚动条", Draw: overlayScrollStory},
	}
}

func overlayMenuStory(c *mygo.Context) {
	type menuState struct {
		Open, Pinned bool
		Folder       string
		Copies       int
	}
	view := mygo.Column(c).Gap(12)
	s := mygo.Local(view, "menu", func() menuState { return menuState{Folder: "收件箱"} })
	view.Children(func() {
		folders := []ui.MenuItem{}
		for _, folder := range []string{"收件箱", "工作", "读书笔记", "归档"} {
			folders = append(folders, ui.MenuItem{Label: folder, Kind: ui.MenuRadio, Checked: s.Folder == folder, OnSelect: func() { s.Folder = folder }})
		}
		ui.Menu(c, &s.Open, "文档操作", []ui.MenuItem{
			{Kind: ui.MenuLabel, Label: "本周周报"},
			{Label: "创建副本", Icon: "copy", OnSelect: func() { s.Copies++ }},
			{Label: "移到文件夹", Icon: "folder-open", Children: folders},
			{Kind: ui.MenuSeparator},
			{Label: "置顶", Kind: ui.MenuSwitch, Checked: s.Pinned, OnSelect: func() { s.Pinned = !s.Pinned }},
			{Label: "移除共享", Destructive: true, Disabled: true},
		}, ui.MenuProps{Icon: "doc"})
		status := fmt.Sprintf("%s / 本周周报 · %d 个副本", s.Folder, s.Copies)
		if s.Pinned {
			status += " · 已置顶"
		}
		ui.Label(c, status, ui.LabelProps{Muted: true})
	})
}

func overlayPopoverStory(c *mygo.Context) {
	type filter struct{ Name, Draft string }
	view := mygo.Column(c).Gap(12)
	s := mygo.Local(view, "filter", func() filter { return filter{Name: "全部文档"} })
	open := mygo.Local(view, "open", func() bool { return false })
	view.Children(func() {
		b := ui.Button(c, "筛选文档", ui.ButtonProps{Variant: ui.ButtonOutline, Icon: "search"})
		ui.Popover(c, open, b, func() {
			label := ui.Label(c, "标题包含")
			ui.Field(c, &s.Draft, ui.FieldProps{Placeholder: "输入关键词"}).LabelledBy(label)
			if ui.Button(c, "应用筛选").Clicked() {
				s.Name = s.Draft
				if s.Name == "" {
					s.Name = "全部文档"
				}
				*open = false
			}
		}, ui.PopoverProps{AriaLabel: "文档筛选"})
		ui.Label(c, "当前筛选 · "+s.Name, ui.LabelProps{Muted: true})
	})
}

func overlayDialogStory(c *mygo.Context) {
	type document struct {
		Open        bool
		Name, Draft string
	}
	view := mygo.Column(c).Gap(12)
	s := mygo.Local(view, "document", func() document { return document{Name: "本周周报"} })
	view.Children(func() {
		ui.Label(c, s.Name)
		if ui.Button(c, "重命名…", ui.ButtonProps{Variant: ui.ButtonOutline, Icon: "pen-line"}).Clicked() {
			s.Draft, s.Open = s.Name, true
		}
		ui.Dialog(c, &s.Open, "重命名文档", ui.DialogProps{
			Body: func() { ui.Field(c, &s.Draft, ui.FieldProps{AriaLabel: "新名称"}).AutoFocus() },
			Footer: func() {
				if ui.Button(c, "取消", ui.ButtonProps{Variant: ui.ButtonOutline}).Clicked() {
					s.Open = false
				}
				if ui.Button(c, "保存", ui.ButtonProps{Disabled: s.Draft == ""}).Clicked() {
					s.Name, s.Open = s.Draft, false
				}
			},
		})
	})
}

func overlayAlertStory(c *mygo.Context) {
	type trash struct{ Open, Deleted bool }
	view := mygo.Column(c).Gap(12)
	s := mygo.Local(view, "trash", func() trash { return trash{} })
	view.Children(func() {
		if s.Deleted {
			ui.Label(c, "「周报」已移到回收站")
			if ui.Button(c, "还原文档", ui.ButtonProps{Variant: ui.ButtonOutline, Icon: "undo"}).Clicked() {
				s.Deleted = false
			}
		} else if ui.Button(c, "删除文档…", ui.ButtonProps{Variant: ui.ButtonDestructive, Icon: "trash-2"}).Clicked() {
			s.Open = true
		}
		ui.AlertDialog(c, &s.Open, "删除「周报」？", ui.DialogProps{
			Description: "文档会移到回收站，30 天内可以恢复。",
			Footer: func() {
				if ui.Button(c, "取消", ui.ButtonProps{Variant: ui.ButtonOutline}).Clicked() {
					s.Open = false
				}
				if ui.Button(c, "移到回收站", ui.ButtonProps{Variant: ui.ButtonDestructive}).Clicked() {
					s.Deleted, s.Open = true, false
				}
			},
		})
	})
}

func overlayTooltipStory(c *mygo.Context) {
	row := mygo.Row(c).Gap(8)
	selected := mygo.Local(row, "format", func() [3]bool { return [3]bool{} })
	row.Children(func() {
		for i, item := range []struct {
			label, tip string
			icon       icon.Name
			side       ui.TooltipSide
		}{
			{"粗体", "粗体（⌘ + B）", "bold", ui.TooltipAbove},
			{"斜体", "斜体（⌘ + I）", "italic", ui.TooltipBelow},
			{"下划线", "下划线（⌘ + U）", "underline", ui.TooltipRight},
		} {
			b := ui.Toggle(c, &selected[i], "", ui.ToggleProps{Icon: item.icon, AriaLabel: item.label, Outline: true})
			ui.Tooltip(c, b, item.tip, ui.TooltipProps{Side: item.side})
		}
	})
}

type galleryToastHost struct{}

func overlayToastStory(c *mygo.Context) {
	view := mygo.Column(c).Gap(12)
	undo := mygo.Local(view, "undo", func() int { return 0 })
	// Both previews can be mounted in one window. Its one stack takes the
	// theme of the preview that most recently issued a notification.
	host := mygo.Local(c.Root(), galleryToastHost{}, func() uint64 { return 0 })
	view.Children(func() {
		mygo.Row(c).Wrap().Gap(8).Children(func() {
			if ui.Button(c, "复制成功", ui.ButtonProps{Variant: ui.ButtonOutline}).Clicked() {
				*host = view.ID()
				ui.ShowToast(c, "已复制为 Markdown", ui.ToastProps{Tone: ui.ToastSuccess})
			}
			if ui.Button(c, "导出失败", ui.ButtonProps{Variant: ui.ButtonOutline}).Clicked() {
				*host = view.ID()
				ui.ShowToast(c, "导出失败", ui.ToastProps{Tone: ui.ToastError, Description: "目标文件夹不可写。", CloseButton: true})
			}
			if ui.Button(c, "连续发送三条", ui.ButtonProps{Variant: ui.ButtonOutline}).Clicked() {
				*host = view.ID()
				ui.ShowToast(c, "正在同步 3 个文件", ui.ToastProps{CloseButton: true})
				ui.ShowToast(c, "已复制为 Markdown", ui.ToastProps{Tone: ui.ToastSuccess})
				ui.ShowToast(c, "已删除「周报」", ui.ToastProps{Tone: ui.ToastSuccess, Action: "撤销", OnAction: func() { *undo++ }})
			}
		})
		ui.Label(c, fmt.Sprintf("已撤销 %d 次删除", *undo), ui.LabelProps{Muted: true})
		if *host == view.ID() {
			ui.Toaster(c)
		}
	})
}

func overlayScrollStory(c *mygo.Context) {
	view := mygo.Column(c).Gap(12)
	state := mygo.Local(view, "scroll", func() mygo.ScrollState { return mygo.ScrollState{} })
	t := theme.Current(c)
	view.Children(func() {
		list := ui.ScrollArea(c, state, func() {
			for i := 1; i <= 24; i++ {
				mygo.Text(c, fmt.Sprintf("第 %02d 篇阅读笔记", i)).Height(30).Shrink(0).FixedLineHeight(30)
			}
		}, ui.ScrollAreaProps{AriaLabel: "阅读笔记目录", Radius: t.Geo.ControlRadius, Padding: 8})
		theme.Surface(list.Width(260).MaxWidthPercent(100).Height(160), theme.Color(t.Colors.Card), t.Geo.ControlRadius)
		theme.ApplyShadow(list, t.Shadows.Frame)
		mygo.Row(c).Gap(8).Children(func() {
			if ui.Button(c, "回到开头", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM}).Clicked() {
				state.ScrollTo(0, 0, mygo.Smooth)
			}
			if ui.Button(c, "跳到末尾", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM}).Clicked() {
				state.ScrollTo(0, state.MaxY, mygo.Smooth)
			}
		})
	})
}
