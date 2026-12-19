package main

import (
	"bytes"
	"log"
	"slices"
	"strings"
	"testing"
	"time"

	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/workspace"
)

type galleryWindow struct {
	*mygo.Tester
	app *gallery
}

func assertGalleryReactiveHygiene(t *testing.T, tt *mygo.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) != 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if ow := tt.OwnedWrites(); len(ow) != 0 {
		t.Errorf("writes in owned scope: %v", ow)
	}
	if se := tt.StaticEffects(); len(se) != 0 {
		t.Errorf("static effects: %v", se)
	}
	if sw := tt.StoreWrites(); len(sw) != 0 {
		t.Errorf("store writes outside Update: %v", sw)
	}
	if dm := tt.DisposedMemos(); len(dm) != 0 {
		t.Errorf("disposed memos: %v", dm)
	}
}

func registerGalleryTesterCleanup(t *testing.T, tt *mygo.Tester) {
	t.Helper()
	t.Cleanup(func() {
		assertGalleryReactiveHygiene(t, tt)
		tt.Close()
	})
}

func openGalleryWindow(t *testing.T, width, height float32) galleryWindow {
	t.Helper()
	g := newGallery()
	tt := mygo.NewTesterWith(g.view, width, height, mygo.TesterOptions{
		Now:          time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC),
		ReduceMotion: true,
		Preferences:  mygo.Preferences{ReduceMotion: true},
	})
	registerGalleryTesterCleanup(t, tt)
	// Input and accessibility bounds use window DIPs. A smaller backing
	// bitmap keeps the software renderer inexpensive under the race detector.
	tt.SetScale(0.5)
	tt.SetTitleBar(mygo.TitleBar{Left: 86, Height: workspace.HeaderHeight})
	return galleryWindow{tt, g}
}

func (w galleryWindow) click(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		if err := w.Click(name); err != nil {
			t.Fatal(err)
		}
	}
}

func (w galleryWindow) visible(t *testing.T, role mygo.AccessRole, name string) mygo.AccessInfo {
	t.Helper()
	n, ok := w.AccessByRole(role, name)
	if !ok || n.Offscreen || n.Bounds.W <= 0 || n.Bounds.H <= 0 {
		t.Fatalf("page %q: expected visible %q (role %v), found %t, bounds %+v", w.app.current(), name, role, ok, n.Bounds)
	}
	return n
}

func (w galleryWindow) absent(t *testing.T, role mygo.AccessRole, name string) {
	t.Helper()
	if _, ok := w.AccessByRole(role, name); ok {
		t.Fatalf("page %q still contains %q (role %v)", w.app.current(), name, role)
	}
}

func (w galleryWindow) currentTitle(t *testing.T) string {
	t.Helper()
	for _, n := range w.AccessAll() {
		if n.Current == mygo.CurrentPage && !n.Offscreen {
			return n.Name
		}
	}
	t.Fatal("missing current page in the breadcrumb")
	return ""
}

func TestGalleryStaticRoutes(t *testing.T) {
	// Keep just one section expanded so each story takes a single window click.
	w := openGalleryWindow(t, 860, 760)
	if w.currentTitle(t) != "我的文档" {
		t.Fatal("the window did not open the library")
	}
	card := w.visible(t, mygo.RoleButton, "写作手记").Bounds
	toggle := w.visible(t, mygo.RoleButton, "收起侧栏").Bounds
	if card.Y != 64 || toggle.H != 32 || toggle.Y+toggle.H/2 != 24 {
		t.Fatalf("library card or title bar out of position: card=%+v toggle=%+v", card, toggle)
	}
	w.click(t, "折叠 置顶", "折叠 我的文档")
	for _, group := range w.app.groups {
		t.Run(group.id, func(t *testing.T) {
			w.click(t, group.name)
			w.visible(t, mygo.RoleHeading, group.name)
			w.visible(t, mygo.RoleButton, group.pages[0].Title)
			for _, page := range group.pages {
				t.Run(page.ID, func(t *testing.T) {
					beforeU := len(w.Untracked())
					w.click(t, page.Title)
					if got := w.currentTitle(t); got != page.Title {
						t.Fatalf("current breadcrumb = %q, want %q", got, page.Title)
					}
					if page.Group == "文档" {
						w.visible(t, mygo.RoleArticle, "")
					} else {
						w.visible(t, mygo.RoleHeading, page.Title)
					}
					if u := w.Untracked()[beforeU:]; len(u) != 0 {
						t.Errorf("page %q untracked signal reads (%d): %v", page.ID, len(u), u[:min(4, len(u))])
					}
				})
			}
			w.click(t, "折叠 "+group.name)
		})
	}
}

func TestGallerySearchAndSidebarSelection(t *testing.T) {
	w := openGalleryWindow(t, 900, 440)
	w.click(t, "搜索")
	const excerpt = "山脚的溪流"
	w.Type(excerpt)
	w.visible(t, mygo.RoleButton, "山峦全景")
	w.Key(0, mygo.KeyEnter)
	w.visible(t, mygo.RoleDialog, "编辑文档")
	if got := w.visible(t, mygo.RoleTextField, "正文").Value; !strings.Contains(got, excerpt) {
		t.Fatalf("opened document body %q does not contain the search text %q", got, excerpt)
	}
	w.Key(0, mygo.KeyEscape)

	w.Key(mygo.Cmd, mygo.KeyK)
	w.Type("基础控件")
	w.Key(0, mygo.KeyDown)
	w.Key(0, mygo.KeyDown)
	w.Key(0, mygo.KeyUp)
	w.Key(0, mygo.KeyEnter)
	w.visible(t, mygo.RoleHeading, "输入框与选择框")

	// The expanded controls put the icon browser below the sidebar viewport.
	if err := visitStory(w.Tester, w.app, "icons.catalog"); err != nil {
		t.Fatal(err)
	}
	row, ok := w.AccessByRole(mygo.RoleTreeItem, "图标浏览器")
	if !ok || !row.Selected || row.Offscreen || row.Bounds.W <= 0 || row.Bounds.H <= 0 {
		t.Errorf("sidebar row for icons.catalog: found=%t selected=%t bounds=%+v, want a visible selection", ok, row.Selected, row.Bounds)
	}
	w.click(t, "更多", "后退")
	w.visible(t, mygo.RoleHeading, "输入框与选择框")
}

func TestGalleryFolderPlaybackFinishes(t *testing.T) {
	w := openGalleryWindow(t, 960, 660)
	if err := visitStory(w.Tester, w.app, "folder-motion"); err != nil {
		t.Fatal(err)
	}
	w.click(t, "拖入", "重播")
	w.Advance(2 * time.Second)
	w.visible(t, mygo.RoleText, "120 / 120 帧")
	w.visible(t, mygo.RoleButton, "重播")
	if !w.visible(t, mygo.RoleButton, "下一帧").Disabled {
		t.Fatal("advance is enabled after replay reached its last frame")
	}
	w.click(t, "上一帧")
	w.visible(t, mygo.RoleText, "119 / 120 帧")
}

func TestGalleryHeaderAndAppearance(t *testing.T) {
	w := openGalleryWindow(t, 900, 560)
	w.SetScale(1) // Sample the actual page colors at one pixel per window DIP.
	bar := w.visible(t, mygo.RoleGroup, "工作区顶栏").Bounds
	var actions []string
	for _, n := range w.AccessAll() {
		if (n.Role == mygo.RoleButton || n.Role == mygo.RoleMenuButton) && !n.Offscreen && bar.Contains(mygo.Point{X: n.Bounds.X + n.Bounds.W/2, Y: n.Bounds.Y + n.Bounds.H/2}) {
			actions = append(actions, n.Name)
		}
	}
	if want := []string{"新建", "显示", "搜索", "更多"}; !slices.Equal(actions, want) {
		t.Fatalf("toolbar buttons in reading order = %q, want %q", actions, want)
	}

	// Sample the empty padding inside each page viewport.
	background := func(r mygo.Rect) uint8 {
		return w.Image().RGBAAt(int(r.X+8), int(r.Y+4)).R
	}
	page, ok := w.Find("当前页面")
	if !ok {
		t.Fatal("missing page viewport")
	}
	light := background(page)
	w.SetDark(true)
	dark := background(page)
	if dark >= light {
		t.Fatalf("system appearance did not update the page: light %d, dark %d", light, dark)
	}
	w.click(t, "设置")
	w.clickRole(t, mygo.RoleRadio, "浅色")
	w.SetDark(false)
	w.SetDark(true)
	if got := background(page); got != light {
		t.Fatalf("explicit light appearance changed with the system to %d", got)
	}
	w.clickRole(t, mygo.RoleRadio, "跟随系统")
	if got := background(page); got != dark {
		t.Fatalf("following the system did not restore its dark background: %d", got)
	}
	w.SetDark(false)
	w.clickRole(t, mygo.RoleRadio, "深色")
	if got := background(page); got != dark {
		t.Fatalf("manual dark background is %d, want %d", got, dark)
	}
	w.clickRole(t, mygo.RoleRadio, "浅深对照")
	checkPair := func(stacked bool) {
		t.Helper()
		var panes []mygo.Rect
		for _, n := range w.AccessAll() {
			if n.Name == "当前页面" && !n.Offscreen {
				panes = append(panes, n.Bounds)
			}
		}
		if len(panes) != 2 {
			t.Fatalf("expected two page viewports, got %v", panes)
		}
		a, b := panes[0], panes[1]
		if stacked {
			if a.X != b.X || a.Y+a.H > b.Y {
				t.Fatalf("expected light above dark, got %+v and %+v", a, b)
			}
		} else if a.Y != b.Y || a.X+a.W > b.X {
			t.Fatalf("expected light left of dark, got %+v and %+v", a, b)
		}
		if x, y := background(a), background(b); x != light || y != dark {
			t.Fatalf("comparison backgrounds = (%d, %d), single-pane colors = (%d, %d)", x, y, light, dark)
		}
	}
	checkPair(false)
	w.Resize(580, 620)
	checkPair(true)
	w.absent(t, mygo.RoleTree, "组件库目录")
	w.click(t, "展开侧栏")
	w.visible(t, mygo.RoleDialog, "浏览组件库")
	w.click(t, "折叠 置顶", "折叠 我的文档", "文档")
	w.absent(t, mygo.RoleDialog, "浏览组件库")
	w.visible(t, mygo.RoleHeading, "文档")
}

func TestGalleryLiveMotionRetinaAtlasAndReactiveHygiene(t *testing.T) {
	var logs bytes.Buffer
	origOut := log.Writer()
	log.SetOutput(&logs)
	defer log.SetOutput(origOut)

	g := newGallery()
	tt := mygo.NewTesterWith(g.view, 1440, 900, mygo.TesterOptions{
		Now: time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC),
	})
	registerGalleryTesterCleanup(t, tt)
	tt.SetScale(2)
	tt.SetTitleBar(mygo.TitleBar{Left: 86, Height: workspace.HeaderHeight})

	// Hover all glass folders and drag across board thumbnails at 2x Retina:
	// paper sheets (GPU OpFill) and board thumbnail paths (0.25 LOD) must fit
	// in the mask atlas without spilling paths to the CPU.
	for _, name := range []string{"写作手记", "田野资料", "设计工作室"} {
		card, ok := tt.AccessByRole(mygo.RoleButton, name)
		if !ok {
			t.Fatalf("missing folder card %q", name)
		}
		p0 := mygo.Point{X: card.Bounds.X + card.Bounds.W/2, Y: card.Bounds.Y + card.Bounds.H/2}
		tt.MoveTo(p0)
		for range 20 {
			tt.Advance(16 * time.Millisecond)
		}
	}
	card, ok := tt.AccessByRole(mygo.RoleButton, "写作手记")
	if !ok {
		t.Fatal("missing folder card 写作手记")
	}
	p0 := mygo.Point{X: card.Bounds.X + card.Bounds.W/2, Y: card.Bounds.Y + card.Bounds.H/2}
	tt.MoveTo(p0)
	tt.Press(p0, 0)
	for i := range 36 {
		tt.MoveTo(mygo.Point{X: p0.X + float32(i*15), Y: p0.Y + float32((i%5)*8)})
		tt.Advance(16 * time.Millisecond)
	}
	tt.Release(mygo.Point{X: p0.X + 540, Y: p0.Y})
	for range 20 {
		tt.Advance(16 * time.Millisecond)
	}
	if strings.Contains(logs.String(), "drawing paths on the CPU") {
		t.Fatalf("mask atlas spilled paths to CPU:\n%s", logs.String())
	}

	// Click into a document paragraph to edit (exercises richtext.EditorBase / typewriter.go).
	if err := visitStory(tt, g, "doc-writing"); err != nil {
		t.Fatal(err)
	}
	if r, ok := tt.Find("这一页收集了日常写作常用的排版样式"); ok {
		pt := mygo.Point{X: r.X + 20, Y: r.Y + r.H/2}
		tt.ClickAt(pt)
		tt.Frame()
		tt.Type("测试")
		tt.Frame()
		tt.Key(0, mygo.KeyEscape)
		tt.Frame()
	}

	// Enter focus mode with live motion (exercises FocusHeader mount & hover fade).
	if err := visitStory(tt, g, "motion-focus-header"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("专注模式"); err != nil {
		t.Fatal(err)
	}
	for range 20 {
		tt.Advance(16 * time.Millisecond)
	}
	tt.Key(0, mygo.KeyEscape)
	tt.Frame()
}

func TestGalleryStatsBudgets(t *testing.T) {
	w := openGalleryWindow(t, 920, 720)
	if err := visitStory(w.Tester, w.app, "doc-writing"); err != nil {
		t.Fatal(err)
	}

	// Resizing within the wide breakpoint must not rebuild any nodes.
	before := w.Stats()
	w.Resize(1040, 720)
	w.Resize(960, 720)
	if dMade := w.Stats().Made - before.Made; dMade != 0 {
		t.Fatalf("resizing within wide breakpoint rebuilt %d nodes, want 0", dMade)
	}

	// Switching Light <-> Dark <-> System and Feishu <-> Craft must rebuild zero nodes.
	before = w.Stats()
	w.app.appearance(lookLight)
	w.Frame()
	w.app.appearance(lookDark)
	w.Frame()
	w.app.appearance(lookSystem)
	w.Frame()
	w.app.setCraftCodeBlocks(true)
	w.Frame()
	w.app.setCraftCodeBlocks(false)
	w.Frame()
	if dMade := w.Stats().Made - before.Made; dMade != 0 {
		t.Fatalf("switching appearance/code-block style rebuilt %d nodes, want 0", dMade)
	}

	// Navigating search results with Down/Up inside the visible window must rebuild zero nodes.
	w.Key(mygo.Cmd, mygo.KeyK)
	w.Type("基础")
	before = w.Stats()
	w.Key(0, mygo.KeyDown)
	w.Key(0, mygo.KeyDown)
	w.Key(0, mygo.KeyUp)
	if dMade := w.Stats().Made - before.Made; dMade != 0 {
		t.Fatalf("navigating search results rebuilt %d nodes, want 0", dMade)
	}
	w.Key(0, mygo.KeyEscape)

	// Hovering icon catalog tiles must run zero hover bindings on the tiles.
	if err := visitStory(w.Tester, w.app, "icons.catalog"); err != nil {
		t.Fatal(err)
	}
	a := w.visible(t, mygo.RoleRadio, "侧边栏 · sidebar").Bounds
	b := w.visible(t, mygo.RoleRadio, "文件夹 · folder").Bounds
	w.MoveTo(mygo.Point{X: 2, Y: 2})
	before = w.Stats()
	w.MoveTo(mygo.Point{X: a.X + a.W/2, Y: a.Y + a.H/2})
	w.MoveTo(mygo.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	w.MoveTo(mygo.Point{X: 2, Y: 2})
	after := w.Stats()
	if dMade := after.Made - before.Made; dMade > 4 {
		t.Fatalf("hovering icon tiles rebuilt %d nodes (expected at most tooltip popup)", dMade)
	}
}
