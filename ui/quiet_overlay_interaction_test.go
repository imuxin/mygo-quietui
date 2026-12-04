package ui_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
	"github.com/imuxin/mygo-quietui/ui"
)

func overlayNode(t *testing.T, tt *mygo.Tester, role mygo.Role, name string) mygo.AccessInfo {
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

func overlayCenter(r mygo.Rect) (float32, float32) { return r.X + r.W/2, r.Y + r.H/2 }

func TestQuietOverlayMenuFocusGraceAndSelection(t *testing.T) {
	open, pinned, chosen := false, false, ""
	tt := mygo.NewTester(func(c *mygo.Context) {
		theme.Apply(c, nil)
		mygo.Column(c).Padding(16).AlignItems(mygo.Start).Children(func() {
			var folders []ui.MenuItem
			for _, name := range []string{"桌面", "文档", "音乐", "图片", "归档"} {
				folders = append(folders, ui.MenuItem{Label: name, OnSelect: func() { chosen = name }})
			}
			ui.Menu(c, &open, "菜单", []ui.MenuItem{
				{Label: "文件", Kind: ui.MenuLabel}, {Label: "停用", Disabled: true},
				{Label: "移动", Children: folders}, {Label: "复制"}, {Kind: ui.MenuSeparator},
				{Label: "置顶", Kind: ui.MenuSwitch, Checked: pinned, OnSelect: func() { pinned = !pinned }},
			})
		})
	}, 520, 340)
	tt.Key(0, mygo.KeyTab)
	tt.Key(0, mygo.KeyDown)
	button := overlayNode(t, tt, mygo.RoleMenuButton, "菜单")
	if !open || !button.Expanded || button.HasPopup != mygo.PopupMenu || !overlayNode(t, tt, mygo.RoleMenuItem, "移动").Focused {
		t.Fatalf("opening menu with Down produced %+v", button)
	}
	if !overlayNode(t, tt, mygo.RoleMenuItem, "停用").Disabled {
		t.Fatal("disabled menu item is actionable in the accessibility tree")
	}
	tt.Key(0, mygo.KeyRight)
	tt.Key(0, mygo.KeyDown)
	tt.Key(0, mygo.KeyEnter)
	if chosen != "文档" || open || !tt.Focused("菜单") {
		t.Fatalf("keyboard submenu action chose %q, open=%v, trigger focused=%v", chosen, open, tt.Focused("菜单"))
	}
	overlayClick(t, tt, "菜单")
	panel := overlayNode(t, tt, mygo.RoleMenu, "菜单").Bounds
	_, y := overlayCenter(overlayNode(t, tt, mygo.RoleMenuItem, "移动").Bounds)
	tt.Move(panel.X+panel.W/2, y)
	overlayNode(t, tt, mygo.RoleMenu, "移动")
	_, y = overlayCenter(overlayNode(t, tt, mygo.RoleMenuItem, "复制").Bounds)
	tt.Move(panel.X+panel.W-12, y)
	tt.Advance(299 * time.Millisecond)
	overlayNode(t, tt, mygo.RoleMenu, "移动")
	tt.Advance(2 * time.Millisecond)
	if _, exists := tt.AccessByRole(mygo.RoleMenu, "移动"); exists {
		t.Fatal("resting on the sibling past the submenu grace kept its submenu open")
	}
	overlayClick(t, tt, "置顶")
	if !pinned || !open || !overlayNode(t, tt, mygo.RoleMenuItemCheckBox, "置顶").Checked {
		t.Fatal("a switch row must update its checked state and keep the menu open")
	}
	tt.ClickAt(510, 330)
	if open {
		t.Fatal("outside press left the menu open")
	}
}

func TestQuietOverlayDialogPopoverAndTooltip(t *testing.T) {
	dialog, alert := false, false
	outside := 0
	tt := mygo.NewTester(func(c *mygo.Context) {
		theme.Apply(c, nil)
		mygo.Column(c).Fill().Padding(46, 12).Gap(4).AlignItems(mygo.Start).Children(func() {
			b := ui.Button(c, "浮层")
			ui.Tooltip(c, b, "筛选笔记")
			ui.Popover(c, nil, b, func() { ui.Button(c, "条件") }, ui.PopoverProps{AriaLabel: "筛选", Width: 156})
			if ui.Button(c, "名称").Clicked() {
				dialog = true
			}
			if ui.Button(c, "清空").Clicked() {
				alert = true
			}
			if ui.Button(c, "外部操作").Clicked() {
				outside++
			}
			ui.Dialog(c, &dialog, "名称编辑", ui.DialogProps{Description: "编辑后保存", Footer: func() {
				ui.Button(c, "取消").AutoFocus()
				if ui.Button(c, "确定").Clicked() {
					dialog = false
				}
			}})
			ui.AlertDialog(c, &alert, "清空笔记？", ui.DialogProps{Footer: func() {
				if ui.Button(c, "保留").Clicked() {
					alert = false
				}
			}})
		})
	}, 360, 300)
	b := overlayNode(t, tt, mygo.RoleButton, "浮层")
	if b.Description != "筛选笔记" || b.HasPopup != mygo.PopupDialog {
		t.Fatalf("popover/tooltip trigger semantics %+v", b)
	}
	if tt.HasText("筛选笔记") {
		t.Fatal("tooltip appeared before hover")
	}
	tt.Move(overlayCenter(b.Bounds))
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
	if !dialog || modal.Description != "编辑后保存" || !tt.Focused("取消") {
		t.Fatalf("wrong modal semantics/focus %+v", modal)
	}
	if _, ok := tt.AccessByRole(mygo.RoleButton, "外部操作"); ok {
		t.Fatal("background button remained in the modal accessibility tree")
	}
	tt.Key(0, mygo.KeyTab)
	tt.Key(0, mygo.KeyEnter)
	if dialog || !tt.Focused("名称") {
		t.Fatal("modal action did not close and return focus to its opener")
	}
	overlayClick(t, tt, "名称")
	tt.ClickAt(2, 2)
	if dialog || outside != 1 {
		t.Fatal("dialog backdrop did not consume the outside click")
	}
	overlayClick(t, tt, "清空")
	overlayNode(t, tt, mygo.RoleAlertDialog, "清空笔记？")
	if _, ok := tt.AccessByRole(mygo.RoleButton, "关闭"); ok {
		t.Fatal("question dialog has a separate close button")
	}
	tt.Key(0, mygo.KeyEscape)
	if alert || !tt.Focused("清空") {
		t.Fatal("Escape did not cancel the question and restore its opener")
	}

	// A focused Field inside Dialog.Body must paint its 3pt outer focus halo
	// on all four straight sides instead of being clipped to four corners.
	fieldOpen, draft := true, "名称"
	haloTheme := preset.Light().Clone()
	haloTheme.Colors.Ring = token.RGBA(0, 96, 226, .70)
	ft := mygo.NewTester(func(c *mygo.Context) {
		theme.Apply(c, haloTheme)
		mygo.Box(c).Fill().Background(mygo.RGB(255, 255, 255))
		ui.Dialog(c, &fieldOpen, "输入", ui.DialogProps{Body: func() {
			ui.Field(c, &draft, ui.FieldProps{AriaLabel: "名称"}).AutoFocus()
		}})
	}, 420, 220)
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
	tt := mygo.NewTester(func(c *mygo.Context) {
		theme.Apply(c, nil)
		mygo.Column(c).Fill().Padding(280, 10, 0).AlignItems(mygo.Start).Children(func() {
			if ui.Button(c, "发送四条").Clicked() {
				first = ui.ShowToast(c, "甲", ui.ToastProps{Tone: ui.ToastSuccess, CloseButton: true})
				ui.ShowToast(c, "乙")
				ui.ShowToast(c, "丙", ui.ToastProps{Action: "撤销", OnAction: func() { actions++ }})
				ui.ShowToast(c, "丁")
			}
			if ui.Button(c, "续期甲").Clicked() {
				again = ui.ShowToast(c, "甲", ui.ToastProps{Tone: ui.ToastSuccess, CloseButton: true})
			}
		})
		ui.Toaster(c)
	}, 400, 364)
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
	tt.Move(overlayCenter(front.Bounds))
	tt.Advance(45 * time.Millisecond)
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
	tt.Move(rear.X+20, rear.Y-7)
	tt.Advance(7 * time.Second)
	overlayNode(t, tt, mygo.RoleStatus, "丁")
	overlayClick(t, tt, "关闭通知")
	tt.Advance(290 * time.Millisecond)
	overlayNode(t, tt, mygo.RoleStatus, "甲")
	tt.Advance(20 * time.Millisecond)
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
	tt.Move(5, 265)
	tt.Advance(2300 * time.Millisecond)
	if _, ok := tt.AccessByRole(mygo.RoleGroup, "通知"); ok {
		t.Fatal("old clocks did not resume with their remaining lifetimes")
	}
}

func TestQuietOverlayToastEscapeAndActionDeadline(t *testing.T) {
	var last ui.ToastID
	tt := mygo.NewTester(func(c *mygo.Context) {
		mygo.Column(c).Padding(140, 12, 0).Children(func() {
			if ui.Button(c, "发送").Clicked() {
				ui.ShowToast(c, "已保存")
				last = ui.ShowToast(c, "已删除", ui.ToastProps{Action: "撤销"})
			}
			if ui.Button(c, "关闭指定通知").Clicked() {
				ui.DismissToast(c, last)
			}
		})
		ui.Toaster(c)
	}, 380, 240)
	overlayClick(t, tt, "发送")
	tt.Key(0, mygo.KeyEscape)
	overlayNode(t, tt, mygo.RoleStatus, "已删除")
	tt.Advance(5900 * time.Millisecond)
	overlayNode(t, tt, mygo.RoleStatus, "已删除")
	tt.Advance(101 * time.Millisecond)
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
	var state mygo.ScrollState
	skin := preset.Light().Clone()
	skin.ID, skin.Mode = "scroll-ink", token.Dark
	skin.Colors.ScrollThumb, skin.Colors.ScrollThumbHeld = token.RGB(182, 90, 40), token.RGB(52, 70, 28)
	tt := mygo.NewTester(func(c *mygo.Context) {
		theme.Apply(c, skin)
		ui.ScrollArea(c, &state, func() {
			for i := 0; i < 16; i++ {
				mygo.Box(c).Height(24).Shrink(0).Label(fmt.Sprint(i)).Background(mygo.RGB(255, 255, 255))
			}
		}, ui.ScrollAreaProps{AriaLabel: "目录", Radius: 8}).Size(160, 120).Background(mygo.RGB(255, 255, 255))
	}, 205, 150)
	if state.MaxY != 264 {
		t.Fatalf("scroll range %v", state.MaxY)
	}
	row, ok := tt.Find("0")
	if !ok || row.W != 148 {
		t.Fatalf("overflowing row covers the scrollbar gutter %+v", row)
	}
	pixel := func(x, y int) uint8 { return tt.Image().RGBAAt(x, y).R }
	if r := pixel(155, 16); r != 255 {
		t.Fatalf("scrollbar was visible before input, R=%v", r)
	}
	tt.Move(40, 40)
	tt.Advance(80 * time.Millisecond)
	mid := pixel(155, 16)
	tt.Advance(90 * time.Millisecond)
	full := pixel(155, 16)
	if full != 182 || !(full < mid && mid < 255) || pixel(155, 5) != 255 {
		t.Fatalf("thumb fade or rounded-end inset is wrong, red levels %d %d %d", full, mid, pixel(155, 5))
	}
	tt.Move(190, 135)
	tt.Advance(599 * time.Millisecond)
	if got := pixel(155, 16); got != full {
		t.Fatalf("thumb faded before 600 ms hold, R=%v want %v", got, full)
	}
	tt.Advance(80 * time.Millisecond)
	if got := pixel(155, 16); got <= full || got >= 255 {
		t.Fatalf("missing 150 ms fade after the hold, R=%v", got)
	}
	tt.Advance(85 * time.Millisecond)
	if got := pixel(155, 16); got != 255 {
		t.Fatalf("idle thumb is still painted, R=%v", got)
	}
	tt.Scroll(30, 30, 0, 48)
	if state.Y != 48 {
		t.Fatalf("native wheel scrolled to %v", state.Y)
	}
	tt.Move(155, 40)
	tt.Press(155, 40)
	tt.Move(185, 133)
	tt.Advance(2 * time.Second)
	if state.Y != state.MaxY || pixel(155, 102) != 52 {
		t.Fatalf("drag outside lost the grab or held tone, y=%g of %g, R=%v", state.Y, state.MaxY, pixel(155, 102))
	}
	tt.Release(185, 133)
	tt.Advance(800 * time.Millisecond)
	if got := pixel(155, 102); got != 255 {
		t.Fatalf("thumb stayed visible after release outside, R=%v", got)
	}
}

func TestQuietOverlayZeroValues(t *testing.T) {
	if ui.Menu(nil, nil, "", nil).Valid() || ui.Dialog(nil, nil, "").Valid() || ui.ShowToast(nil, "x") != 0 || ui.Toaster(nil).Valid() {
		t.Fatal("absent context yielded an active component")
	}
	tt := mygo.NewTester(func(c *mygo.Context) {
		ui.Dialog(c, nil, "空")
		ui.AlertDialog(c, nil, "空")
		ui.Popover(c, nil, mygo.Element{}, nil)
		ui.Tooltip(c, mygo.Element{}, "空")
		ui.Menu(c, nil, "本地菜单", []ui.MenuItem{{Label: "本地操作"}})
		ui.Menu(c, nil, "空菜单", nil)
		ui.ScrollArea(c, nil, nil)
		ui.DismissToast(c, 0)
		ui.Toaster(c)
	}, 300, 180)
	overlayClick(t, tt, "本地菜单")
	overlayNode(t, tt, mygo.RoleMenuItem, "本地操作")
	tt.Key(0, mygo.KeyEscape)
	if !overlayNode(t, tt, mygo.RoleMenuButton, "空菜单").Disabled {
		t.Fatal("empty menu was enabled")
	}
}
