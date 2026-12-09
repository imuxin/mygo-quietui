package main

import (
	"fmt"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

func overlayStories() []story {
	const group = "浮层与反馈"
	// Both previews can be mounted in one window. Its one stack takes the
	// theme of the preview that most recently issued a notification.
	toastHost := mygo.NewSignal[uint64](0)
	return []story{
		{ID: "overlay-menu", Group: group, Title: "菜单与子菜单", Draw: overlayMenuStory},
		{ID: "overlay-popover", Group: group, Title: "表单浮层", Draw: overlayPopoverStory},
		{ID: "overlay-dialog", Group: group, Title: "对话框", Draw: overlayDialogStory},
		{ID: "overlay-alert", Group: group, Title: "确认对话框", Draw: overlayAlertStory},
		{ID: "overlay-tooltip", Group: group, Title: "工具提示", Draw: overlayTooltipStory},
		{ID: "overlay-toast", Group: group, Title: "堆叠通知", Draw: func() { overlayToastStory(toastHost) }},
		{ID: "overlay-scroll", Group: group, Title: "渐隐滚动条", Draw: overlayScrollStory},
	}
}

func overlayMenuStory() {
	open := mygo.NewSignal(false)
	pinned := mygo.NewSignal(false)
	folderSig := mygo.NewSignal("收件箱")
	copies := mygo.NewSignal(0)
	view := mygo.Column().Style(style.Gap(12))
	view.Children(func() {
		ui.MenuFunc(open, "文档操作", func() []ui.MenuItem {
			curFolder := folderSig.Peek()
			folders := make([]ui.MenuItem, 0, 4)
			for _, f := range []string{"收件箱", "工作", "读书笔记", "归档"} {
				f := f
				folders = append(folders, ui.MenuItem{
					Label:    f,
					Kind:     ui.MenuRadio,
					Checked:  curFolder == f,
					OnSelect: func() { folderSig.Set(f) },
				})
			}
			return []ui.MenuItem{
				{Kind: ui.MenuLabel, Label: "本周周报"},
				{Label: "创建副本", Icon: "copy", OnSelect: func() { copies.Set(copies.Peek() + 1) }},
				{Label: "移到文件夹", Icon: "folder-open", Children: folders},
				{Kind: ui.MenuSeparator},
				{Label: "置顶", Kind: ui.MenuSwitch, CheckedSig: pinned, OnSelect: func() { pinned.Set(!pinned.Peek()) }},
				{Label: "移除共享", Destructive: true, Disabled: true},
			}
		}, ui.MenuProps{Icon: "doc"})
		mygo.Dynamic(func() {
			status := fmt.Sprintf("%s / 本周周报 · %d 个副本", folderSig.Get(), copies.Get())
			if pinned.Get() {
				status += " · 已置顶"
			}
			ui.Label(status, ui.LabelProps{Muted: true})
		})
	})
}

func overlayPopoverStory() {
	name := mygo.NewSignal("全部文档")
	draft := mygo.NewSignal("")
	open := mygo.NewSignal(false)
	view := mygo.Column().Style(style.Gap(12))
	view.Children(func() {
		b := ui.Button("筛选文档", ui.ButtonProps{Variant: ui.ButtonOutline, Icon: "search"})
		ui.Popover(open, b, func() {
			label := ui.Label("标题包含")
			ui.Field(draft, ui.FieldProps{Placeholder: "输入关键词"}).LabelledBy(label)
			ui.Button("应用筛选").OnClick(func() {
				next := draft.Peek()
				if next == "" {
					next = "全部文档"
				}
				name.Set(next)
				open.Set(false)
			})
		}, ui.PopoverProps{AriaLabel: "文档筛选"})
		mygo.Dynamic(func() {
			ui.Label("当前筛选 · "+name.Get(), ui.LabelProps{Muted: true})
		})
	})
}

func overlayDialogStory() {
	open := mygo.NewSignal(false)
	name := mygo.NewSignal("本周周报")
	draft := mygo.NewSignal("")
	view := mygo.Column().Style(style.Gap(12))
	view.Children(func() {
		mygo.Dynamic(func() {
			ui.Label(name.Get())
		})
		ui.Button("重命名…", ui.ButtonProps{Variant: ui.ButtonOutline, Icon: "pen-line"}).OnClick(func() {
			draft.Set(name.Peek())
			open.Set(true)
		})
		ui.Dialog(open, "重命名文档", ui.DialogProps{
			Body: func() { ui.Field(draft, ui.FieldProps{AriaLabel: "新名称"}).AutoFocus() },
			Footer: func() {
				ui.Button("取消", ui.ButtonProps{Variant: ui.ButtonOutline}).OnClick(func() {
					open.Set(false)
				})
				ui.Button("保存", ui.ButtonProps{
					DisabledWhen: func() bool { return draft.Get() == "" },
				}).OnClick(func() {
					name.Set(draft.Peek())
					open.Set(false)
				})
			},
		})
	})
}

func overlayAlertStory() {
	open := mygo.NewSignal(false)
	deleted := mygo.NewSignal(false)
	view := mygo.Column().Style(style.Gap(12))
	view.Children(func() {
		mygo.Show(deleted, func() {
			ui.Label("「周报」已移到回收站")
			ui.Button("还原文档", ui.ButtonProps{Variant: ui.ButtonOutline, Icon: "undo"}).OnClick(func() {
				deleted.Set(false)
			})
		}, func() {
			ui.Button("删除文档…", ui.ButtonProps{Variant: ui.ButtonDestructive, Icon: "trash-2"}).OnClick(func() {
				open.Set(true)
			})
		})
		ui.AlertDialog(open, "删除「周报」？", ui.DialogProps{
			Description: "文档会移到回收站，30 天内可以恢复。",
			Footer: func() {
				ui.Button("取消", ui.ButtonProps{Variant: ui.ButtonOutline}).OnClick(func() {
					open.Set(false)
				})
				ui.Button("移到回收站", ui.ButtonProps{Variant: ui.ButtonDestructive}).OnClick(func() {
					deleted.Set(true)
					open.Set(false)
				})
			},
		})
	})
}

func overlayTooltipStory() {
	selected := [3]*mygo.Signal[bool]{mygo.NewSignal(false), mygo.NewSignal(false), mygo.NewSignal(false)}
	row := mygo.Row().Style(style.Gap(8))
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
			b := ui.Toggle(selected[i], "", ui.ToggleProps{Icon: item.icon, AriaLabel: item.label, Outline: true})
			ui.Tooltip(b, item.tip, ui.TooltipProps{Side: item.side})
		}
	})
}

func overlayToastStory(host *mygo.Signal[uint64]) {
	undo := mygo.NewSignal(0)
	view := mygo.Column().Style(style.Gap(12))
	viewID := view.ID()
	view.Children(func() {
		mygo.Row().Style(style.Wrap(true), style.Gap(8)).Children(func() {
			ui.Button("复制成功", ui.ButtonProps{Variant: ui.ButtonOutline}).OnClick(func() {
				host.Set(viewID)
				ui.ShowToast("已复制为 Markdown", ui.ToastProps{Tone: ui.ToastSuccess})
			})
			ui.Button("导出失败", ui.ButtonProps{Variant: ui.ButtonOutline}).OnClick(func() {
				host.Set(viewID)
				ui.ShowToast("导出失败", ui.ToastProps{Tone: ui.ToastError, Description: "目标文件夹不可写。", CloseButton: true})
			})
			ui.Button("连续发送三条", ui.ButtonProps{Variant: ui.ButtonOutline}).OnClick(func() {
				host.Set(viewID)
				ui.ShowToast("正在同步 3 个文件", ui.ToastProps{CloseButton: true})
				ui.ShowToast("已复制为 Markdown", ui.ToastProps{Tone: ui.ToastSuccess})
				ui.ShowToast("已删除「周报」", ui.ToastProps{
					Tone:     ui.ToastSuccess,
					Action:   "撤销",
					OnAction: func() { undo.Set(undo.Peek() + 1) },
				})
			})
		})
		mygo.Dynamic(func() {
			ui.Label(fmt.Sprintf("已撤销 %d 次删除", undo.Get()), ui.LabelProps{Muted: true})
		})
		mygo.Show(func() bool { return host.Get() == viewID }, ui.Toaster)
	})
}

func overlayScrollStory() {
	getTheme := theme.Bound()
	state := mygo.NewScrollState()
	view := mygo.Column().Style(style.Gap(12))
	view.Children(func() {
		list := ui.ScrollArea(state, func() {
			for i := 1; i <= 24; i++ {
				mygo.Textf("第 %02d 篇阅读笔记", i).Style(style.Height(30), style.NoShrink(true), style.FixedLineHeight(30))
			}
		}, ui.ScrollAreaProps{AriaLabel: "阅读笔记目录", RadiusWhen: func() float32 { return getTheme().Geo.ControlRadius }, Padding: 8})
		list.Style(
			style.Width(260), style.MaxWidth(style.Percent(100)), style.Height(160),
			style.Dynamic(func() style.Attr { return theme.ShadowAttr(getTheme().Shadows.Frame) }),
		)
		theme.SurfaceFunc(list,
			func() style.Color { return theme.Color(getTheme().Colors.Card) },
			func() float32 { return getTheme().Geo.ControlRadius },
		)
		mygo.Row().Style(style.Gap(8)).Children(func() {
			ui.Button("回到开头", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM}).OnClick(func() {
				state.ScrollTo(0, 0, mygo.Smooth)
			})
			ui.Button("跳到末尾", ui.ButtonProps{Variant: ui.ButtonOutline, Size: ui.SizeSM}).OnClick(func() {
				state.ScrollTo(0, state.MaxY(), mygo.Smooth)
			})
		})
	})
}
