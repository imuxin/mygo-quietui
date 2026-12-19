package ui_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
	"github.com/imuxin/mygo-quietui/ui"
)

func overlayNode(t *testing.T, tt *mygo.Tester, role mygo.AccessRole, name string) mygo.AccessInfo {
	t.Helper()
	n, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing role %v named %q in %q", role, name, tt.Texts())
	}
	return n
}

func overlayClick(t *testing.T, tt *mygo.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatal(err)
	}
}

func overlayCenter(r mygo.Rect) mygo.Point { return mygo.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

func TestQuietOverlayMenuFocusGraceAndSelection(t *testing.T) {
	open := mygo.NewSignal(false)
	pinned := mygo.NewSignal(false)
	chosen := ""
	tt := mygo.NewTester(func() {
		theme.Apply(nil)
		mygo.Column().Style(s.Padding(16), s.Align(s.Start)).Children(func() {
			var folders []ui.MenuItem
			for _, name := range []string{"桌面", "文档", "音乐", "图片", "归档"} {
				n := name
				folders = append(folders, ui.MenuItem{Label: n, OnSelect: func() { chosen = n }})
			}
			ui.Menu(open, "菜单", []ui.MenuItem{
				{Label: "文件", Kind: ui.MenuLabel}, {Label: "停用", Disabled: true},
				{Label: "移动", Children: folders}, {Label: "复制"}, {Kind: ui.MenuSeparator},
				{Label: "置顶", Kind: ui.MenuSwitch, CheckedSig: pinned},
			})
		})
	}, 520, 340)
	guardTester(t, tt)
	tt.Key(0, mygo.KeyTab)
	tt.Key(0, mygo.KeyDown)
	button := overlayNode(t, tt, mygo.RoleMenuButton, "菜单")
	if !open.Peek() || !button.Expanded || button.HasPopup != mygo.PopupMenu || !overlayNode(t, tt, mygo.RoleMenuItem, "移动").Focused {
		t.Fatalf("opening menu with Down produced %+v", button)
	}
	if !overlayNode(t, tt, mygo.RoleMenuItem, "停用").Disabled {
		t.Fatal("disabled menu item is actionable in the accessibility tree")
	}
	tt.Key(0, mygo.KeyRight)
	tt.Key(0, mygo.KeyDown)
	tt.Key(0, mygo.KeyEnter)
	if chosen != "文档" || open.Peek() || !tt.Focused("菜单") {
		t.Fatalf("keyboard submenu action chose %q, open=%v, trigger focused=%v", chosen, open.Peek(), tt.Focused("菜单"))
	}
	overlayClick(t, tt, "菜单")
	panel := overlayNode(t, tt, mygo.RoleMenu, "菜单").Bounds
	y := overlayCenter(overlayNode(t, tt, mygo.RoleMenuItem, "移动").Bounds).Y
	tt.MoveTo(mygo.Point{X: panel.X + panel.W/2, Y: y})
	overlayNode(t, tt, mygo.RoleMenu, "移动")
	y = overlayCenter(overlayNode(t, tt, mygo.RoleMenuItem, "复制").Bounds).Y
	tt.MoveTo(mygo.Point{X: panel.X + panel.W - 12, Y: y})
	tt.Advance(260 * time.Millisecond)
	overlayNode(t, tt, mygo.RoleMenu, "移动")
	tt.Advance(40 * time.Millisecond)
	if _, exists := tt.AccessByRole(mygo.RoleMenu, "移动"); exists {
		t.Fatal("resting on the sibling past the submenu grace kept its submenu open")
	}
	overlayClick(t, tt, "置顶")
	if !pinned.Peek() || !open.Peek() || !overlayNode(t, tt, mygo.RoleMenuItemCheckBox, "置顶").Checked {
		t.Fatal("a switch row must update its checked state and keep the menu open")
	}
	tt.ClickAt(mygo.Point{X: 510, Y: 330})
	if open.Peek() {
		t.Fatal("outside press left the menu open")
	}
}

func TestQuietOverlayDialogPopoverAndTooltip(t *testing.T) {
	dialog := mygo.NewSignal(false)
	alert := mygo.NewSignal(false)
	outside := 0
	tt := mygo.NewTester(func() {
		theme.Apply(nil)
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(46, 12), s.Gap(4), s.Align(s.Start)).Children(func() {
			b := ui.Button("浮层")
			ui.Tooltip(b, "筛选笔记")
			ui.Popover(nil, b, func() { ui.Button("条件") }, ui.PopoverProps{AriaLabel: "筛选", Width: 156})
			ui.Button("名称").OnClick(func() { dialog.Set(true) })
			ui.Button("清空").OnClick(func() { alert.Set(true) })
			ui.Button("外部操作").OnClick(func() { outside++ })
			ui.Dialog(dialog, "名称编辑", ui.DialogProps{Description: "编辑后保存", Footer: func() {
				ui.Button("取消").AutoFocus()
				ui.Button("确定").OnClick(func() { dialog.Set(false) })
			}})
			ui.AlertDialog(alert, "清空笔记？", ui.DialogProps{Footer: func() {
				ui.Button("保留").OnClick(func() { alert.Set(false) })
			}})
		})
	}, 360, 300)
	guardTester(t, tt)
	b := overlayNode(t, tt, mygo.RoleButton, "浮层")
	if b.Description != "筛选笔记" || b.HasPopup != mygo.PopupDialog {
		t.Fatalf("popover/tooltip trigger semantics %+v", b)
	}
	if tt.HasText("筛选笔记") {
		t.Fatal("tooltip appeared before hover")
	}
	tt.MoveTo(overlayCenter(b.Bounds))
	if !tt.HasText("筛选笔记") {
		t.Fatal("Quiet's tooltip did not show immediately on hover")
	}
	overlayClick(t, tt, "浮层")
	op := overlayNode(t, tt, mygo.RoleDialog, "筛选")
	if op.Bounds.Y < b.Bounds.Y+b.Bounds.H || op.Bounds.W != 156 || tt.HasText("筛选笔记") {
		t.Fatalf("open popover %+v, tooltip still painted=%v", op.Bounds, tt.HasText("筛选笔记"))
	}
	tt.Key(0, mygo.KeyTab)
	if !tt.Focused("条件") {
		t.Fatal("Tab from the popover trigger did not enter its content")
	}
	tt.Key(0, mygo.KeyEscape)
	if _, shows := tt.AccessByRole(mygo.RoleDialog, "筛选"); shows || !tt.Focused("浮层") {
		t.Fatal("Escape did not close the focused popover and return focus")
	}
	overlayClick(t, tt, "浮层")
	// Outside the popover and its anchor, the press reaches the button behind it.
	outsideBox := overlayNode(t, tt, mygo.RoleButton, "外部操作").Bounds
	tt.ClickAt(overlayCenter(outsideBox))
	if outside != 1 {
		t.Fatalf("outside nonmodal press reached the background %d times", outside)
	}
	overlayClick(t, tt, "名称")
	modal := overlayNode(t, tt, mygo.RoleDialog, "名称编辑")
	if !dialog.Peek() || modal.Description != "编辑后保存" || !tt.Focused("取消") {
		t.Fatalf("wrong modal semantics/focus %+v", modal)
	}
	if _, ok := tt.AccessByRole(mygo.RoleButton, "外部操作"); ok {
		t.Fatal("background button remained in the modal accessibility tree")
	}
	tt.Key(0, mygo.KeyTab)
	tt.Key(0, mygo.KeyEnter)
	if dialog.Peek() || !tt.Focused("名称") {
		t.Fatal("modal action did not close and return focus to its opener")
	}
	overlayClick(t, tt, "名称")
	tt.ClickAt(mygo.Point{X: 2, Y: 2})
	if dialog.Peek() || outside != 1 {
		t.Fatal("dialog backdrop did not consume the outside click")
	}
	overlayClick(t, tt, "清空")
	overlayNode(t, tt, mygo.RoleAlertDialog, "清空笔记？")
	if _, ok := tt.AccessByRole(mygo.RoleButton, "关闭"); ok {
		t.Fatal("question dialog has a separate close button")
	}
	tt.Key(0, mygo.KeyEscape)
	if alert.Peek() || !tt.Focused("清空") {
		t.Fatal("Escape did not cancel the question and restore its opener")
	}

	// A focused Field inside Dialog.Body must paint its 3pt outer focus halo
	// on all four straight sides instead of being clipped to four corners.
	fieldOpen := mygo.NewSignal(true)
	draft := mygo.NewSignal("名称")
	haloTheme := preset.Light().Clone()
	haloTheme.Colors.Ring = token.RGBA(0, 96, 226, .70)
	ft := mygo.NewTester(func() {
		theme.Apply(haloTheme)
		mygo.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255)))
		ui.Dialog(fieldOpen, "输入", ui.DialogProps{Body: func() {
			ui.Field(draft, ui.FieldProps{AriaLabel: "名称"}).AutoFocus()
		}})
	}, 420, 220)
	guardTester(t, ft)
	ft.Frame()
	box := overlayNode(t, ft, mygo.RoleTextField, "名称").Bounds
	img := ft.Image()
	cx, cy := int(box.X+box.W/2), int(box.Y+box.H/2)
	for _, pt := range []struct {
		side string
		x, y int
	}{
		{"top", cx, int(box.Y) - 2},
		{"bottom", cx, int(box.Y+box.H) + 1},
		{"left", int(box.X) - 2, cy},
		{"right", int(box.X+box.W) + 1, cy},
	} {
		p := img.RGBAAt(pt.x, pt.y)
		if p.B <= p.R+20 {
			t.Fatalf("dialog body clipped focus halo on %s edge at (%d,%d): %+v (field %+v)", pt.side, pt.x, pt.y, p, box)
		}
	}
}

func TestQuietOverlayToastDedupeHoverSpringAndFade(t *testing.T) {
	var first, again ui.ToastID
	var actions int
	tt := mygo.NewTester(func() {
		theme.Apply(nil)
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(280, 10, 0), s.Align(s.Start)).Children(func() {
			ui.Button("发送四条").OnClick(func() {
				first = ui.ShowToast("甲", ui.ToastProps{Tone: ui.ToastSuccess, CloseButton: true})
				ui.ShowToast("乙")
				ui.ShowToast("丙", ui.ToastProps{Action: "撤销", OnAction: func() { actions++ }})
				ui.ShowToast("丁")
			})
			ui.Button("续期甲").OnClick(func() {
				again = ui.ShowToast("甲", ui.ToastProps{Tone: ui.ToastSuccess, CloseButton: true})
			})
		})
		ui.Toaster()
	}, 400, 364)
	guardTester(t, tt)
	tt.UseScreenReader()
	overlayClick(t, tt, "发送四条")
	tt.Advance(time.Second)
	front := overlayNode(t, tt, mygo.RoleStatus, "丁")
	if _, shown := tt.AccessByRole(mygo.RoleStatus, "甲"); shown || front.Bounds.W != 356 || front.Bounds.Y != 32 {
		t.Fatalf("collapsed stack %+v / %q", front.Bounds, tt.Texts())
	}
	if a := tt.Announcements(); !slices.Contains(a, "甲") || !slices.Contains(a, "丁") {
		t.Fatalf("missing toast announcements %q", a)
	}
	overlayClick(t, tt, "续期甲")
	if again == 0 || first != again {
		t.Fatalf("dedupe replaced toast identity %d with %d", first, again)
	}
	tt.Advance(800 * time.Millisecond)
	front = overlayNode(t, tt, mygo.RoleStatus, "甲")
	tt.MoveTo(overlayCenter(front.Bounds))
	tt.Advance(30 * time.Millisecond)
	between := overlayNode(t, tt, mygo.RoleStatus, "丁").Bounds.Y
	tt.Advance(time.Second)
	rear := overlayNode(t, tt, mygo.RoleStatus, "丁").Bounds
	if between <= front.Bounds.Y+10 || between >= rear.Y || rear.Y < front.Bounds.Y+front.Bounds.H+13 {
		t.Fatalf("stack did not spring from a 10-point peek to a 14-point gap, front %+v intermediate %g rear %+v", front.Bounds, between, rear)
	}
	overlayNode(t, tt, mygo.RoleStatus, "丙")
	if _, ok := tt.AccessByRole(mygo.RoleStatus, "乙"); ok {
		t.Fatal("more than three cards became visible")
	}
	tt.MoveTo(mygo.Point{X: rear.X + 20, Y: rear.Y - 7})
	tt.Advance(7 * time.Second)
	overlayNode(t, tt, mygo.RoleStatus, "丁")
	overlayClick(t, tt, "关闭通知")
	tt.Advance(250 * time.Millisecond)
	overlayNode(t, tt, mygo.RoleStatus, "甲")
	tt.Advance(60 * time.Millisecond)
	if _, ok := tt.AccessByRole(mygo.RoleStatus, "甲"); ok {
		t.Fatal("manually dismissed toast paused its fade while hovered")
	}
	tt.Advance(time.Second)
	overlayNode(t, tt, mygo.RoleStatus, "乙")
	overlayClick(t, tt, "撤销")
	tt.Advance(350 * time.Millisecond)
	if actions != 1 || tt.HasText("撤销") {
		t.Fatalf("toast action ran %d times or left its action visible", actions)
	}
	tt.MoveTo(mygo.Point{X: 5, Y: 265})
	tt.Advance(2400 * time.Millisecond)
	if _, ok := tt.AccessByRole(mygo.RoleGroup, "通知"); ok {
		t.Fatal("old clocks did not resume with their remaining lifetimes")
	}
}

func TestQuietOverlayToastEscapeAndActionDeadline(t *testing.T) {
	var last ui.ToastID
	tt := mygo.NewTester(func() {
		mygo.Column().Style(s.Padding(140, 12, 0)).Children(func() {
			ui.Button("发送").OnClick(func() {
				ui.ShowToast("已保存")
				last = ui.ShowToast("已删除", ui.ToastProps{Action: "撤销"})
			})
			ui.Button("关闭指定通知").OnClick(func() {
				ui.DismissToast(last)
			})
		})
		ui.Toaster()
	}, 380, 240)
	guardTester(t, tt)
	overlayClick(t, tt, "发送")
	tt.Key(0, mygo.KeyEscape)
	overlayNode(t, tt, mygo.RoleStatus, "已删除")
	tt.Advance(5850 * time.Millisecond)
	overlayNode(t, tt, mygo.RoleStatus, "已删除")
	tt.Advance(200 * time.Millisecond)
	if _, ok := tt.AccessByRole(mygo.RoleGroup, "通知"); ok {
		t.Fatal("an action toast lived longer than six seconds")
	}
	overlayClick(t, tt, "发送")
	tt.ClickAt(overlayCenter(overlayNode(t, tt, mygo.RoleStatus, "已删除").Bounds))
	tt.Key(0, mygo.KeyEscape)
	tt.Advance(350 * time.Millisecond)
	overlayNode(t, tt, mygo.RoleStatus, "已保存")
	if _, ok := tt.AccessByRole(mygo.RoleStatus, "已删除"); ok {
		t.Fatal("focused stack did not dismiss its front toast")
	}
	tt.Key(0, mygo.KeyEscape)
	tt.Advance(350 * time.Millisecond)
	if !tt.Focused("发送") {
		t.Fatal("the last dismissed toast did not give focus back to its opener")
	}
	overlayClick(t, tt, "发送")
	overlayClick(t, tt, "关闭指定通知")
	tt.Advance(350 * time.Millisecond)
	overlayNode(t, tt, mygo.RoleStatus, "已保存")
}

func TestQuietOverlayScrollbarWheelDragAndFade(t *testing.T) {
	state := mygo.NewScrollState()
	skin := preset.Light().Clone()
	skin.ID, skin.Mode = "scroll-ink", token.Dark
	skin.Colors.ScrollThumb, skin.Colors.ScrollThumbHeld = token.RGB(182, 90, 40), token.RGB(52, 70, 28)
	tt := mygo.NewTester(func() {
		theme.Apply(skin)
		ui.ScrollArea(state, func() {
			for i := 0; i < 16; i++ {
				mygo.Box().Style(s.Height(24), s.NoShrink(true), s.Background(s.RGB(255, 255, 255))).Label(fmt.Sprint(i))
			}
		}, ui.ScrollAreaProps{AriaLabel: "目录", Radius: 8}).Style(s.Width(160), s.Height(120), s.Background(s.RGB(255, 255, 255)))
	}, 205, 150)
	guardTester(t, tt)
	if mygo.Untrack(state.MaxY) != 264 {
		t.Fatalf("scroll range %v", mygo.Untrack(state.MaxY))
	}
	tt.Frame()
	row, ok := tt.Find("0")
	if !ok || row.W != 148 {
		t.Fatalf("overflowing row covers the scrollbar gutter %+v", row)
	}
	pixel := func(x, y int) uint8 { return tt.Image().RGBAAt(x, y).R }
	if r := pixel(155, 16); r != 255 {
		t.Fatalf("scrollbar was visible before input, R=%v", r)
	}
	tt.MoveTo(mygo.Point{X: 40, Y: 40})
	tt.Advance(60 * time.Millisecond)
	mid := pixel(155, 16)
	tt.Advance(100 * time.Millisecond)
	full := pixel(155, 16)
	if full != 182 || !(full < mid && mid < 255) || pixel(155, 5) != 255 {
		t.Fatalf("thumb fade or rounded-end inset is wrong, red levels %d %d %d", full, mid, pixel(155, 5))
	}
	tt.MoveTo(mygo.Point{X: 190, Y: 135})
	tt.Advance(550 * time.Millisecond)
	if got := pixel(155, 16); got != full {
		t.Fatalf("thumb faded before 600 ms hold, R=%v want %v", got, full)
	}
	tt.Advance(90 * time.Millisecond)
	if got := pixel(155, 16); got <= full || got >= 255 {
		t.Fatalf("missing 150 ms fade after the hold, R=%v", got)
	}
	tt.Advance(100 * time.Millisecond)
	if got := pixel(155, 16); got != 255 {
		t.Fatalf("idle thumb is still painted, R=%v", got)
	}
	tt.Scroll(mygo.Point{X: 30, Y: 30}, 0, 48)
	if mygo.Untrack(state.Y) != 48 {
		t.Fatalf("native wheel scrolled to %v", mygo.Untrack(state.Y))
	}
	tt.MoveTo(mygo.Point{X: 155, Y: 40})
	tt.Press(mygo.Point{X: 155, Y: 40}, 0)
	tt.MoveTo(mygo.Point{X: 185, Y: 133})
	tt.Advance(2 * time.Second)
	if mygo.Untrack(state.Y) != mygo.Untrack(state.MaxY) || pixel(155, 102) != 52 {
		t.Fatalf("drag outside lost the grab or held tone, y=%g of %g, R=%v", mygo.Untrack(state.Y), mygo.Untrack(state.MaxY), pixel(155, 102))
	}
	tt.Release(mygo.Point{X: 185, Y: 133})
	tt.Advance(800 * time.Millisecond)
	if got := pixel(155, 102); got != 255 {
		t.Fatalf("thumb stayed visible after release outside, R=%v", got)
	}
}

func TestQuietOverlayZeroValues(t *testing.T) {
	disabledOpen := mygo.NewSignal(true)
	tt := mygo.NewTester(func() {
		ui.Dialog(nil, "空")
		ui.AlertDialog(nil, "空")
		ui.Popover(nil, mygo.Element{}, nil)
		ui.Tooltip(mygo.Element{}, "空")
		ui.Menu(nil, "本地菜单", []ui.MenuItem{{Label: "本地操作"}})
		ui.Menu(disabledOpen, "空菜单", nil)
		ui.ScrollArea(nil, nil)
		ui.DismissToast(0)
		ui.Toaster()
	}, 300, 180)
	guardTester(t, tt)
	if disabledOpen.Peek() {
		t.Fatal("empty menu left open signal true")
	}
	overlayClick(t, tt, "本地菜单")
	overlayNode(t, tt, mygo.RoleMenuItem, "本地操作")
	tt.Key(0, mygo.KeyEscape)
	if !overlayNode(t, tt, mygo.RoleMenuButton, "空菜单").Disabled {
		t.Fatal("empty menu was enabled")
	}
}

func TestTooltipSidesOpenOverlayThemeSwitchAndMenuFill(t *testing.T) {
	dialogOpen := mygo.NewSignal(false)
	tt := mygo.NewTester(func() {
		theme.ApplyThemes(preset.Light(), preset.Dark())
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(80, 40), s.Gap(12)).Children(func() {
			mygo.Row().Style(s.Gap(12)).Children(func() {
				above := ui.Button("上方")
				ui.Tooltip(above, "在上方显示", ui.TooltipProps{Side: ui.TooltipAbove})
				below := ui.Button("下方")
				ui.Tooltip(below, "在下方显示", ui.TooltipProps{Side: ui.TooltipBelow})
				right := ui.Button("右侧")
				ui.Tooltip(right, "在右侧显示", ui.TooltipProps{Side: ui.TooltipRight})
			})
			ui.Menu(nil, "铺满菜单", []ui.MenuItem{{Label: "一项"}}).Style(s.Width(s.Fill))
			ui.Button("开弹窗").OnClick(func() { dialogOpen.Set(true) })
			ui.Dialog(dialogOpen, "弹窗标题", ui.DialogProps{Body: func() { ui.Label("内容") }})
		})
	}, 420, 320)
	guardTester(t, tt)

	// Menu trigger without wrapper accepts caller Width(Fill).
	menuBtn := overlayNode(t, tt, mygo.RoleMenuButton, "铺满菜单").Bounds
	if menuBtn.W < 320 {
		t.Fatalf("Menu.Style(Width(Fill)) width = %v, want >= 320", menuBtn.W)
	}

	// TooltipAbove / TooltipBelow / TooltipRight appear on the requested side.
	aboveBtn := overlayNode(t, tt, mygo.RoleButton, "上方").Bounds
	tt.MoveTo(overlayCenter(aboveBtn))
	aboveTip := overlayNode(t, tt, mygo.RoleTooltip, "在上方显示").Bounds
	if aboveTip.Y+aboveTip.H > aboveBtn.Y {
		t.Fatalf("TooltipAbove placed at %+v, anchor %+v", aboveTip, aboveBtn)
	}
	belowBtn := overlayNode(t, tt, mygo.RoleButton, "下方").Bounds
	tt.MoveTo(overlayCenter(belowBtn))
	belowTip := overlayNode(t, tt, mygo.RoleTooltip, "在下方显示").Bounds
	if belowTip.Y < belowBtn.Y+belowBtn.H {
		t.Fatalf("TooltipBelow placed at %+v, anchor %+v", belowTip, belowBtn)
	}
	rightBtn := overlayNode(t, tt, mygo.RoleButton, "右侧").Bounds
	tt.MoveTo(overlayCenter(rightBtn))
	rightTip := overlayNode(t, tt, mygo.RoleTooltip, "在右侧显示").Bounds
	if rightTip.X < rightBtn.X+rightBtn.W {
		t.Fatalf("TooltipRight placed at %+v, anchor %+v", rightTip, rightBtn)
	}
	tt.MoveTo(mygo.Point{X: 2, Y: 2})

	// Open Dialog must repaint its surface when theme switches light -> dark.
	overlayClick(t, tt, "开弹窗")
	panel := overlayNode(t, tt, mygo.RoleDialog, "弹窗标题").Bounds
	sampleX, sampleY := int(panel.X+panel.W-10), int(panel.Y+panel.H-10)
	lightPixel := tt.Image().RGBAAt(sampleX, sampleY)
	tt.SetDark(true)
	tt.Frame()
	darkPixel := tt.Image().RGBAAt(sampleX, sampleY)
	if darkPixel == lightPixel {
		t.Fatalf("open Dialog surface froze across theme switch: light=%v dark=%v", lightPixel, darkPixel)
	}
}
