package workspace

import (
	"image"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
	"github.com/imuxin/mygo-quietui/ui"
)

func headerNode(t *testing.T, tt *mygo.Tester, role mygo.AccessRole, label string) mygo.AccessInfo {
	t.Helper()
	n, ok := tt.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %q (role %v) in %q", label, role, tt.Texts())
	}
	return n
}

func TestHeaderGeometryAndInk(t *testing.T) {
	const width = 640
	glyphs := []icon.Name{"plus", "view-list", "search", "ellipsis"}
	names := []string{"新建", "显示", "搜索", "更多"}
	for _, look := range []*token.Theme{preset.Light(), preset.Dark()} {
		t.Run(look.Name, func(t *testing.T) {
			tt := mygo.NewTester(func() {
				theme.Apply(look)
				mygo.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(theme.Color(look.Colors.Background))).Children(func() {
					items := []ui.MenuItem{{Label: "选择", OnSelect: func() {}}}
					Header("HHH", HeaderProps{
						Parent: "文档", OnParent: func() {}, ViewIcon: "view-list",
						New: items, Display: items, More: items, OnSearch: func() {},
					})
					// The first row of the body paints just the four reference SVGs.
					mygo.Row().Style(style.Width(134), style.Height(32), style.AlignSelf(style.End), style.MarginEnd(8), style.Gap(2)).Children(func() {
						for _, glyph := range glyphs {
							mygo.Box().Style(style.Width(32), style.Height(32), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
								icon.Glyph(glyph, 16, theme.Color(look.Colors.Foreground))
							})
						}
					})
				})
			}, width, 96)
			guardTester(t, tt)
			if r := headerNode(t, tt, mygo.RoleGroup, "工作区顶栏").Bounds; r != (mygo.Rect{W: width, H: 48}) {
				t.Fatalf("header bounds %+v", r)
			}
			var actions []string
			for _, n := range tt.AccessAll() {
				if n.Role == mygo.RoleMenuButton || n.Role == mygo.RoleButton {
					actions = append(actions, n.Name)
				}
			}
			if !slices.Equal(actions, names) {
				t.Fatalf("actions in reading order %q", actions)
			}
			for _, scale := range []int{1, 2} {
				tt.SetScale(float32(scale))
				img := tt.Image()
				for i, name := range names {
					role := mygo.RoleMenuButton
					if name == "搜索" {
						role = mygo.RoleButton
					}
					n := headerNode(t, tt, role, name)
					x := width - 8 - 134 + i*34
					if n.Bounds != (mygo.Rect{X: float32(x), Y: 8, W: 32, H: 32}) || n.Description != name || !n.Focusable || n.Disabled {
						t.Fatalf("%q at %dx: %+v", name, scale, n)
					}
					if headerInk(img, n.Bounds, scale).Empty() {
						t.Fatalf("%q renders an empty trigger", name)
					}
					for py := 8 * scale; py < 40*scale; py++ {
						for px := x * scale; px < (x+32)*scale; px++ {
							if img.RGBAAt(px, py) != img.RGBAAt(px, py+40*scale) {
								t.Fatalf("%q differs from its centered 16-point glyph at (%d,%d) at %dx", name, px, py, scale)
							}
						}
					}
				}
				for _, label := range []string{"HHH", "文档"} {
					r, ok := tt.Find(label)
					if !ok {
						t.Fatalf("no text for %q", label)
					}
					ink := headerInk(img, r, scale)
					center := float64(ink.Min.Y+ink.Max.Y) / (2 * float64(scale))
					// Allow half a device pixel of hinting and half a point of
					// optical overshoot from the font's antialiasing or CJK fallback.
					tolerance := 0.5/float64(scale) + 0.5
					if ink.Empty() || math.Abs(center-24) > tolerance {
						t.Errorf("%q at %dx: ink %v, optical center %.2f pt", label, scale, ink, center)
					}
					t.Logf("%q at %dx: ink %v, center %.2f pt", label, scale, ink, center)
				}
			}
		})
	}
}

func headerInk(img *image.RGBA, r mygo.Rect, scale int) image.Rectangle {
	s := float32(scale)
	region := image.Rect(int(r.X*s), int(r.Y*s), int((r.X+r.W)*s), int((r.Y+r.H)*s)).Intersect(img.Bounds())
	background := int(img.RGBAAt(0, 0).R)
	var ink image.Rectangle
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			delta := int(img.RGBAAt(x, y).R) - background
			if delta < -48 || delta > 48 {
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return ink
}

func TestHeaderInsetsTruncationAndDrag(t *testing.T) {
	parent := strings.Repeat("上级文件夹", 12)
	title := strings.Repeat("Document 文档", 15)
	leftInset := mygo.NewSignal[float32](0)
	sidebar := mygo.NewSignal[float32](180)
	var leading, drags, parentClicks, searchClicks int
	tt := mygo.NewTester(func() {
		mygo.Row().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			mygo.Box().Style(style.Width(func() style.Length { return style.Px(sidebar.Get()) }), style.NoShrink(true))
			mygo.Column().Style(style.Grow(1), style.Height(style.Fill), style.MinWidth(0)).Children(func() {
				mygo.Dynamic(func() {
					p := HeaderProps{
						Parent:    parent,
						LeftInset: leftInset.Get(),
						OnParent:  func() { parentClicks++ },
						OnSearch:  func() { searchClicks++ },
					}
					if sidebar.Get() == 0 {
						p.Leading = func() {
							ui.IconButton("sidebar", "展开侧栏").OnClick(func() {
								leading++
							})
						}
					}
					Header(title, p).OnWindowDoubleClick(func() {
						drags++
					})
				})
				mygo.Box().Style(style.Grow(1)).Label("正文")
			})
		})
	}, 780, 200)
	guardTester(t, tt)
	check := func(paneX, paneWidth, crumbX, right float32) {
		t.Helper()
		bar := headerNode(t, tt, mygo.RoleGroup, "工作区顶栏").Bounds
		p := headerNode(t, tt, mygo.RoleLink, parent).Bounds
		page := headerNode(t, tt, mygo.RoleText, title)
		add := headerNode(t, tt, mygo.RoleMenuButton, "新建").Bounds
		more := headerNode(t, tt, mygo.RoleMenuButton, "更多").Bounds
		body, ok := tt.Find("正文")
		if !ok || body.Y != 48 || bar != (mygo.Rect{X: paneX, W: paneWidth, H: 48}) {
			t.Fatalf("header %+v and body %+v in pane x=%g w=%g", bar, body, paneX, paneWidth)
		}
		if p.X != crumbX || p.W <= 0 || p.W > 220 || page.Bounds.X < p.X+p.W {
			t.Fatalf("parent %+v and title %+v, want parent at x=%g", p, page.Bounds, crumbX)
		}
		if page.Current != mygo.CurrentPage || page.Bounds.W <= 0 || page.Bounds.H != 20 || page.Bounds.X+page.Bounds.W > add.X-16 {
			t.Fatalf("long current title %+v, first action %+v", page, add)
		}
		if more.X+more.W != paneX+paneWidth-right {
			t.Fatalf("last action %+v, want %g points of right clearance", more, right)
		}
	}
	tt.SetTitleBar(mygo.TitleBar{Left: 86, Height: 28, Bottom: 20})
	check(180, 600, 198, 8) // The lights are above the sidebar.
	sidebar.Set(0)
	leftInset.Set(86)
	tt.Resize(400, 200)
	check(0, 400, 86+28+12, 8)
	b := headerNode(t, tt, mygo.RoleButton, "展开侧栏").Bounds
	if b.X != leftInset.Peek() || b.Y+b.H/2 != 24 {
		t.Fatalf("disclosure under the window controls or off baseline: %+v", b)
	}
	for _, name := range []string{"展开侧栏", parent, "搜索"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	tt.Key(mygo.Shift, mygo.KeyTab) // Search back to the parent link.
	tt.Key(0, mygo.KeyEnter)
	tt.Key(mygo.Shift, mygo.KeyTab)
	tt.Key(0, mygo.KeySpace)
	if leading != 2 || parentClicks != 2 || searchClicks != 1 || drags != 0 {
		t.Fatalf("disclosure %d, parent %d, search %d, window double clicks %d", leading, parentClicks, searchClicks, drags)
	}
	page := headerNode(t, tt, mygo.RoleText, title).Bounds
	x := page.X + page.W/2
	tt.ClickCount(mygo.Point{X: x, Y: 24}, 2)
	if drags != 1 {
		t.Fatal("double-clicking the current title did not reach the native drag region")
	}
	leftInset.Set(0)
	tt.Resize(620, 200)
	tt.SetTitleBar(mygo.TitleBar{Right: 144, Height: 32, Bottom: 32})
	check(0, 620, 18+28+12, 144)
	tt.SetDirection(mygo.RightToLeft)
	check(0, 620, 18+28+12, 144)
}

func TestHeaderMenuAndButtonInput(t *testing.T) {
	var selected []string
	add := func(name string) func() { return func() { selected = append(selected, name) } }
	tt := mygo.NewTester(func() {
		Header("工作笔记", HeaderProps{
			New: []ui.MenuItem{
				{Kind: ui.MenuLabel, Label: "创建"}, {Label: "不可用", Disabled: true},
				{Label: "文档", OnSelect: add("文档")}, {Kind: ui.MenuSeparator}, {Label: "导入", OnSelect: add("导入")},
			},
			Display: []ui.MenuItem{
				{Kind: ui.MenuLabel, Label: "视图"}, {Label: "列表", Kind: ui.MenuRadio, OnSelect: add("列表")},
				{Label: "宫格", Kind: ui.MenuRadio, Checked: true, OnSelect: add("宫格")},
			},
			OnSearch: add("搜索"),
			More: []ui.MenuItem{
				{Label: "移动到", Children: []ui.MenuItem{{Label: "桌面", OnSelect: add("桌面")}, {Label: "归档", OnSelect: add("归档")}}},
				{Label: "重命名", OnSelect: add("重命名")},
			},
		})
	}, 640, 256)
	guardTester(t, tt)
	key := func(k mygo.Key) { tt.Key(0, k) }
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
	}
	open := func(name string) {
		t.Helper()
		b := headerNode(t, tt, mygo.RoleMenuButton, name)
		p := headerNode(t, tt, mygo.RoleMenu, name)
		if !b.Expanded || b.HasPopup != mygo.PopupMenu || p.Bounds.X+p.Bounds.W != b.Bounds.X+b.Bounds.W || p.Bounds.Y < b.Bounds.Y+b.Bounds.H {
			t.Fatalf("%q trigger %+v, popup %+v", name, b, p)
		}
	}
	for _, name := range []string{"新建", "显示", "搜索", "更多"} {
		key(mygo.KeyTab)
		if !tt.Focused(name) {
			t.Fatalf("Tab did not reach %q", name)
		}
		headerNode(t, tt, mygo.RoleTooltip, name)
		switch name {
		case "搜索":
			key(mygo.KeySpace)
		case "新建":
			key(mygo.KeyDown)
			open(name)
			if !headerNode(t, tt, mygo.RoleMenuItem, "文档").Focused {
				t.Fatal("keyboard opening did not skip the label and disabled item")
			}
			key(mygo.KeyEnter) // 文档
			key(mygo.KeyUp)    // Open on the last menu item.
			key(mygo.KeyEnter) // 导入
		case "显示":
			key(mygo.KeyEnter)
			open(name)
			if !headerNode(t, tt, mygo.RoleMenuItemRadio, "宫格").Checked {
				t.Fatal("current view is missing its radio state")
			}
			key(mygo.KeyEnter) // 列表
			key(mygo.KeyDown)
			key(mygo.KeyEnd)
			key(mygo.KeyEnter) // 宫格
		case "更多":
			key(mygo.KeySpace)
			open(name)
			key(mygo.KeyRight)
			key(mygo.KeyDown)
			key(mygo.KeyEnter) // 归档
			key(mygo.KeyDown)
			key(mygo.KeyRight)
			key(mygo.KeyEnter) // 桌面
			key(mygo.KeyUp)
			key(mygo.KeyEnter) // 重命名
		}
		if !tt.Focused(name) {
			t.Fatalf("activation lost focus on %q", name)
		}
	}
	newButton := headerNode(t, tt, mygo.RoleMenuButton, "新建").Bounds
	pt := mygo.Point{X: newButton.X + newButton.W/2, Y: newButton.Y + newButton.H/2}
	tt.Press(pt, 0)
	open("新建")
	tt.Release(pt)
	click("文档")
	for _, pick := range [][2]string{{"新建", "导入"}, {"显示", "列表"}, {"显示", "宫格"}} {
		click(pick[0])
		open(pick[0])
		click(pick[1])
	}
	click("搜索")
	click("更多")
	open("更多")
	move := headerNode(t, tt, mygo.RoleMenuItem, "移动到").Bounds
	tt.MoveTo(mygo.Point{X: move.X + move.W/2, Y: move.Y + move.H/2})
	sub := headerNode(t, tt, mygo.RoleMenu, "移动到").Bounds
	rename := headerNode(t, tt, mygo.RoleMenuItem, "重命名").Bounds
	// This right-aligned menu opens its submenu to the left of the parent.
	if sub.X+sub.W > move.X {
		t.Fatalf("submenu covers its trigger: submenu %+v, trigger %+v", sub, move)
	}
	tt.MoveTo(mygo.Point{X: move.X + 8, Y: rename.Y + 4})
	tt.Advance(267 * time.Millisecond) // MoveTo + Advance Frame advance 16ms each -> 299ms elapsed
	headerNode(t, tt, mygo.RoleMenu, "移动到")
	tt.Advance(0) // +16ms -> past 300ms grace period
	if _, ok := tt.AccessByRole(mygo.RoleMenu, "移动到"); ok {
		t.Fatal("pointer resting on the sibling past the grace period kept the submenu open")
	}
	click("重命名")
	for _, dest := range []string{"桌面", "归档"} {
		click("更多")
		tt.MoveTo(mygo.Point{X: move.X + move.W/2, Y: move.Y + move.H/2})
		click(dest)
	}
	want := []string{
		"文档", "导入", "列表", "宫格", "搜索", "归档", "桌面", "重命名",
		"文档", "导入", "列表", "宫格", "搜索", "重命名", "桌面", "归档",
	}
	if !slices.Equal(selected, want) {
		t.Fatalf("actions fired %q, want %q", selected, want)
	}
}

func TestHeaderDisabledInputs(t *testing.T) {
	tt := mygo.NewTester(func() {
		mygo.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Header("文档", HeaderProps{Parent: "目录"})
			ui.Button("正文按钮")
		})
	}, 320, 160)
	guardTester(t, tt)
	for _, name := range []string{"目录", "新建", "显示", "搜索", "更多"} {
		n, ok := tt.AccessNamed(name)
		if !ok || !n.Disabled {
			t.Fatalf("%q is actionable without a callback or menu: %+v", name, n)
		}
		tt.ClickAt(mygo.Point{X: n.Bounds.X + n.Bounds.W/2, Y: 24})
	}
	tt.Key(0, mygo.KeyTab)
	if _, ok := tt.AccessByRole(mygo.RoleMenu, ""); ok || !tt.Focused("正文按钮") {
		t.Fatal("a disabled header control opened a menu or took the Tab stop")
	}
}

func TestHeaderBreadcrumbHoverZeroBindings(t *testing.T) {
	tt := mygo.NewTester(func() {
		mygo.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Header("正文", HeaderProps{Parent: "文档库", OnParent: func() {}})
		})
	}, 360, 80)
	guardTester(t, tt)
	crumb := headerNode(t, tt, mygo.RoleLink, "文档库").Bounds
	before := tt.Stats()
	tt.MoveTo(mygo.Point{X: crumb.X + crumb.W/2, Y: crumb.Y + crumb.H/2})
	tt.MoveTo(mygo.Point{X: 2, Y: 70})
	after := tt.Stats()
	if dBind, dMade, dArr := after.Bindings-before.Bindings, after.Made-before.Made, after.Arranged-before.Arranged; dBind != 0 || dMade != 0 || dArr != 0 {
		t.Fatalf("hovering header breadcrumb ran bindings=%d made=%d arranged=%d, want 0", dBind, dMade, dArr)
	}
}
