package board_test

import (
	"image"
	"image/color"
	"math"
	"reflect"
	"testing"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/board"
	"github.com/imuxin/mygo-quietui/board/boardexample"
	"github.com/imuxin/mygo-quietui/folder"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func click(t *testing.T, window *mygo.Tester, name string) {
	t.Helper()
	if err := window.Click(name); err != nil {
		t.Fatal(err)
	}
}

func guardTester(t *testing.T, tt *mygo.Tester) {
	t.Helper()
	t.Cleanup(func() {
		if u := tt.Untracked(); len(u) != 0 {
			t.Errorf("untracked reads: %v", u)
		}
		if w := tt.OwnedWrites(); len(w) != 0 {
			t.Errorf("owned writes: %v", w)
		}
		if se := tt.StaticEffects(); len(se) != 0 {
			t.Errorf("static effects: %v", se)
		}
		if sw := tt.StoreWrites(); len(sw) != 0 {
			t.Errorf("store writes: %v", sw)
		}
		if dm := tt.DisposedMemos(); len(dm) != 0 {
			t.Errorf("disposed memos: %v", dm)
		}
		tt.Close()
	})
}

func TestAuthoredColorsInPreviewAndCanvas(t *testing.T) {
	look := preset.Light().Clone()
	look.ID = "studio-board"
	look.BoardFilter = token.SceneFilter{Invert: .31, HueRotateDegrees: 72}
	scene := board.Scene{
		{ID: "shape", Kind: board.Rectangle, Text: "Ink", Stroke: s.Hex("#2957b1"), Fill: s.Hex("#2957b180"), Box: mygo.Rect{W: 80, H: 60}},
		{ID: "photo", Kind: board.Image, ImageKey: "photo", Box: mygo.Rect{X: 140, W: 60, H: 60}},
	}
	photo := image.NewRGBA(image.Rect(0, 0, 1, 1))
	photo.SetRGBA(0, 0, color.RGBA{0x29, 0x57, 0xb1, 255})
	bitmap := mygo.NewBitmap(photo)
	state := board.NewState(scene)
	window := mygo.NewTester(func() {
		theme.Apply(look)
		board.Block(state, board.Props{
			Height: 360, Image: func(string) *mygo.Bitmap { return bitmap },
			OnChange: func(board.Scene) { t.Fatal("painting changed the authored scene") },
		})
	}, 800, 360)
	guardTester(t, window)
	pixel := func(x, y int, want s.Color) {
		t.Helper()
		got := window.Image().RGBAAt(x, y)
		if math.Abs(float64(got.R)-float64(want.R)) > 1 || math.Abs(float64(got.G)-float64(want.G)) > 1 || math.Abs(float64(got.B)-float64(want.B)) > 1 || got.A != want.A {
			t.Errorf("expanded=%v at (%d,%d): got %v, want %v", state.Expanded, x, y, got, want)
		}
	}
	canvas := s.Hex("#b0b0b0")
	checkScene := func() {
		pixel(230, 180, canvas)
		pixel(315, 180, s.Hex("#8b648980").Over(canvas))
		pixel(465, 180, s.Hex("#2957b1"))
	}
	checkScene()
	window.MoveTo(mygo.Point{X: 700, Y: 100})
	click(t, window, "编辑")
	checkScene()
	window.ClickAt(mygo.Point{X: 315, Y: 180})
	window.Key(0, mygo.KeyEnter)
	field, ok := window.Find("画板文字")
	if !ok {
		t.Fatal("missing native board text editor")
	}
	img := window.Image()
	foundInk := false
	for y := int(field.Y + 4); y < int(field.Y+field.H-4); y++ {
		for x := int(field.X + 6); x < int(field.X+field.W-6); x++ {
			if img.RGBAAt(x, y) == (color.RGBA{0x8b, 0x64, 0x89, 255}) {
				foundInk = true
			}
		}
	}
	if !foundInk {
		t.Error("in-place label editor lost its authored ink")
	}
	window.Key(0, mygo.KeyEscape)
	click(t, window, "矩形")
	swatch, ok := window.AccessByRole(mygo.RoleRadio, "背景 · 蓝")
	if !ok {
		t.Fatal("missing authored fill swatch")
	}
	pixel(int(swatch.Bounds.X+4), int(swatch.Bounds.Y+swatch.Bounds.H/2), s.RGB(look.BoardFilter.RGB(0xa5, 0xd8, 0xff)))
	if !reflect.DeepEqual(state.Snapshot(), scene) {
		t.Fatal("display filter changed stored scene colors")
	}
}

func TestLiveBoardOnFolderCard(t *testing.T) {
	shape := board.Shape{ID: "shape", Kind: board.Rectangle, Box: mygo.Rect{W: 80, H: 60}, Fill: s.Hex("#a5d8ff")}
	state := board.NewState(board.Scene{shape})
	doc := folder.Document{ID: "map", Title: "路线图", Kind: folder.Board, Thumbnail: state.Thumbnail(nil)}
	look := preset.Light()
	rev := mygo.NewSignal(0)
	var ctx *mygo.Context
	view := mygo.NewTester(func() {
		ctx = mygo.Current()
		theme.Apply(look)
		mygo.DynamicOn(rev.Get, func(int) {
			folder.DocumentCard(folder.DocumentProps{Document: doc})
		})
	}, 200, 240)
	guardTester(t, view)
	check := func() {
		t.Helper()
		view.Frame()
		ink := s.RGB(look.BoardFilter.RGB(shape.Fill.R, shape.Fill.G, shape.Fill.B))
		paper := theme.Color(look.Colors.Background)
		for x, want := range map[int]s.Color{100: ink, 30: paper} {
			got := view.Image().RGBAAt(x, 134)
			if got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
				t.Fatalf("card pixel in %s at x=%d: got %v, want %v", look.Name, x, got, want)
			}
		}
	}
	check()
	look = preset.Dark()
	ctx.Post(func() { theme.Apply(look) })
	check()
	shape.Fill = s.Hex("#ff8787")
	state.SetScene(board.Scene{shape})
	ctx.Post(func() { rev.Set(1) })
	check()
}

func TestDragUndoAndZoom(t *testing.T) {
	st := board.NewState(board.Scene{
		{ID: "idea", Kind: board.Rectangle, Box: mygo.Rect{W: 140, H: 68}, Text: "想法"},
		{ID: "plan", Kind: board.Ellipse, Box: mygo.Rect{X: 300, W: 120, H: 68}, Text: "计划"},
		{ID: "arrow", Kind: board.Arrow, Box: mygo.Rect{X: 144, Y: 34, W: 152}, Start: "idea", End: "plan"},
	})
	before := st.Snapshot()
	var changes []board.Scene
	window := mygo.NewTester(func() {
		board.Canvas(st, board.Props{Height: 420, OnChange: func(scene board.Scene) { changes = append(changes, scene) }})
	}, 760, 420)
	guardTester(t, window)
	window.Press(mygo.Point{X: 240, Y: 210}, 0)
	window.MoveTo(mygo.Point{X: 260, Y: 204})
	window.MoveTo(mygo.Point{X: 288, Y: 186})
	if len(changes) != 0 || !reflect.DeepEqual(st.Snapshot(), before) {
		t.Fatal("in-progress drag escaped into the document")
	}
	window.Release(mygo.Point{X: 288, Y: 186})
	after := st.Snapshot()
	if len(changes) != 1 || after[0].Box.X != 48 || after[0].Box.Y != -24 {
		t.Fatalf("drag: changes %d, box %+v", len(changes), after[0].Box)
	}
	click(t, window, "撤销")
	if !reflect.DeepEqual(st.Snapshot(), before) {
		t.Fatal("toolbar undo did not restore the scene")
	}
	window.Key(mygo.Cmd|mygo.Shift, mygo.KeyZ)
	if !reflect.DeepEqual(st.Snapshot(), after) {
		t.Fatal("keyboard redo did not restore the drag")
	}
	click(t, window, "放大")
	if math.Abs(float64(st.Zoom()-1.2)) > .00001 {
		t.Fatalf("toolbar zoom %g", st.Zoom())
	}
	// At 120%, a 24 DIP drag must move the shape 20 world units.
	window.Press(mygo.Point{X: 270, Y: 181}, 0)
	window.MoveTo(mygo.Point{X: 294, Y: 181})
	window.Release(mygo.Point{X: 294, Y: 181})
	if got := st.Snapshot()[0].Box.X; got != 68 {
		t.Fatalf("world-space drag at 120%%: x=%g", got)
	}
	window.Press(mygo.Point{X: 290, Y: 181}, 0)
	window.MoveTo(mygo.Point{X: 326, Y: 220})
	window.CancelPress()
	if got := st.Snapshot()[0].Box.X; got != 68 || len(changes) != 4 {
		t.Fatalf("canceled drag: x=%g changes=%d", got, len(changes))
	}
	window.Key(mygo.Cmd, mygo.Key0)
	if st.Zoom() != 1 {
		t.Fatalf("keyboard reset: %g", st.Zoom())
	}
}

func TestDocumentBlockOpensEditsAndCloses(t *testing.T) {
	st := board.NewState(boardexample.Guide())
	opened, closed, writes := 0, 0, 0
	window := mygo.NewTester(func() {
		board.Block(st, board.Props{Height: 390, OnOpen: func() { opened++ }, OnClose: func() { closed++ }, OnChange: func(board.Scene) { writes++ }})
	}, 820, 390)
	guardTester(t, window)
	window.MoveTo(mygo.Point{X: 60, Y: 72})
	window.ClickAt(mygo.Point{X: 60, Y: 72})
	if st.Expanded {
		t.Fatal("single click opened the document thumbnail")
	}
	window.ClickCount(mygo.Point{X: 60, Y: 72}, 2)
	if !st.Expanded || opened != 1 {
		t.Fatal("double-click did not open the embedded board")
	}
	click(t, window, "矩形")
	click(t, window, "背景 · 蓝")
	window.Press(mygo.Point{X: 320, Y: 310}, 0)
	window.MoveTo(mygo.Point{X: 385, Y: 338})
	window.Release(mygo.Point{X: 405, Y: 350})
	scene := st.Snapshot()
	if len(scene) != 5 || scene[4].Kind != board.Rectangle || scene[4].Fill != s.Hex("#a5d8ff") {
		t.Fatalf("palette or shape creation failed: %+v", scene)
	}
	window.Key(0, mygo.KeyEnter)
	window.Type("去湖边")
	window.Key(0, mygo.KeyEscape)
	if got := st.Snapshot()[4].Text; got != "去湖边" {
		t.Fatalf("edited label %q", got)
	}
	window.Key(0, mygo.KeyEscape)
	window.Key(0, mygo.KeyEscape)
	if st.Expanded || closed != 1 || writes != 2 {
		t.Fatalf("return to preview: expanded=%v close=%d writes=%d", st.Expanded, closed, writes)
	}
	if _, ok := window.Find("文档画板"); !ok {
		t.Fatal("document thumbnail is missing after close")
	}
	window.MoveTo(mygo.Point{X: 710, Y: 60})
	click(t, window, "编辑")
	if !st.Expanded || st.Snapshot()[4].Text != "去湖边" {
		t.Fatal("reopened document lost its shape")
	}
}

func TestSharedBoardDiscardsDraftWhenItsCanvasIsReplaced(t *testing.T) {
	state := board.NewState(nil)
	leftKey, rightKey := mygo.NewSignal("left"), mygo.NewSignal("right")
	leftWrites, rightWrites := 0, 0
	var ctx *mygo.Context
	window := mygo.NewTester(func() {
		ctx = mygo.Current()
		mygo.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			mygo.DynamicOn(leftKey.Get, func(string) {
				board.Canvas(state, board.Props{
					Label: "左", Height: 360, OnChange: func(board.Scene) { leftWrites++ },
				}).Style(s.Width(380))
			})
			mygo.DynamicOn(rightKey.Get, func(string) {
				board.Canvas(state, board.Props{
					Label: "右", Height: 360, OnChange: func(board.Scene) { rightWrites++ },
				}).Style(s.Width(520))
			})
		})
	}, 900, 360)
	guardTester(t, window)
	centerOf := func(name string) mygo.Point {
		t.Helper()
		r, ok := window.Find(name)
		if !ok {
			t.Fatalf("missing canvas %q", name)
		}
		return mygo.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
	}
	l := centerOf("左")
	r := centerOf("右")
	window.ClickAt(mygo.Point{X: r.X - 30, Y: r.Y + 30})
	window.Key(0, mygo.KeyN)
	window.ClickAt(r)
	window.Type("已提交")
	ctx.Post(func() { leftKey.Set("new left") })
	window.Frame()
	if field, ok := window.AccessNamed("画板文字"); !ok || !field.Focused || field.Bounds.X < l.X || field.Value != "已提交" {
		t.Fatalf("mounting a peer disturbed the active draft: %+v", field)
	}
	// A press in the other canvas finishes the label through its own
	// OnChange before that press selects the newly committed note.
	window.ClickAt(l)
	window.Key(0, mygo.KeyEnter)
	if field, ok := window.AccessNamed("画板文字"); !ok || !field.Focused || field.Value != "已提交" || leftWrites != 0 || rightWrites != 1 {
		t.Fatalf("after crossing canvases: field=%+v, changes left=%d right=%d", field, leftWrites, rightWrites)
	}
	window.Key(mygo.Cmd, mygo.KeyEnter)
	window.ClickAt(r)
	window.Key(mygo.Cmd, mygo.KeyEqual)
	if math.Abs(float64(state.Zoom()-1.2)) > .00001 {
		t.Fatalf("right canvas zoom %g", state.Zoom())
	}
	window.Key(0, mygo.KeyEnter)
	window.Key(mygo.Cmd, mygo.KeyA)
	window.Type("未提交")
	if field, ok := window.AccessNamed("画板文字"); !ok || !field.Focused || field.Value != "未提交" {
		t.Fatalf("expected an active draft before removing its canvas: %+v", field)
	}
	ctx.Post(func() { rightKey.Set("replacement") }) // the new canvas mounts in the frame that removes the editor
	window.Frame()
	if _, open := window.Find("画板文字"); open || len(state.Snapshot()) != 1 || state.Snapshot()[0].Text != "已提交" || rightWrites != 1 {
		t.Fatalf("unmounted edit survived: open=%v scene=%+v writes=%d", open, state.Snapshot(), rightWrites)
	}
	window.ClickAt(l)
	if state.Zoom() != 1 {
		t.Fatalf("left canvas inherited right zoom %g", state.Zoom())
	}
	window.Key(0, mygo.KeyEnter)
	window.Type("新草稿")
	state.SetScene(board.Scene{{ID: "replacement", Kind: board.Text, Text: "新场景"}})
	window.Frame()
	if _, open := window.Find("画板文字"); open || state.Snapshot()[0].Text != "新场景" || leftWrites != 0 || state.Undo() {
		t.Fatalf("old edit or history survived SetScene: open=%v scene=%+v writes=%d", open, state.Snapshot(), leftWrites)
	}
}

func TestFreehandStickyFrameAndImage(t *testing.T) {
	st := board.NewState(nil)
	window := mygo.NewTester(func() {
		board.Canvas(st, board.Props{
			Height: 460, Image: boardexample.Image, ChooseImage: func() string { return boardexample.TripPhoto },
		})
	}, 800, 460)
	guardTester(t, window)
	click(t, window, "自由书写")
	window.Press(mygo.Point{X: 305, Y: 195}, 0)
	window.MoveTo(mygo.Point{X: 322, Y: 200})
	window.MoveTo(mygo.Point{X: 335, Y: 221})
	window.MoveTo(mygo.Point{X: 352, Y: 207})
	window.Release(mygo.Point{X: 367, Y: 210})
	if line := st.Snapshot()[0]; line.Kind != board.Freehand || len(line.Points) < 5 {
		t.Fatalf("freehand lost the traced points: %+v", line)
	}
	window.Key(0, mygo.KeyN)
	window.ClickAt(mygo.Point{X: 468, Y: 236})
	window.Type("带雨衣")
	window.Key(mygo.Cmd, mygo.KeyEnter)
	scene := st.Snapshot()
	if len(scene) != 2 || scene[1].Kind != board.Sticky || scene[1].Text != "带雨衣" {
		t.Fatalf("sticky edit: %+v", scene)
	}
	click(t, window, "更多工具")
	click(t, window, "画框")
	window.Press(mygo.Point{X: 385, Y: 152}, 0)
	window.MoveTo(mygo.Point{X: 550, Y: 326})
	window.Release(mygo.Point{X: 550, Y: 326})
	scene = st.Snapshot()
	if len(scene) != 3 || scene[1].FrameID != scene[2].ID {
		t.Fatalf("frame did not capture the note: %+v", scene)
	}
	window.Press(mygo.Point{X: 540, Y: 151}, 0)
	window.MoveTo(mygo.Point{X: 580, Y: 161})
	window.Release(mygo.Point{X: 580, Y: 161})
	if delta := st.Snapshot()[1].Box.X - scene[1].Box.X; delta != 40 {
		t.Fatalf("moving the frame moved its note by %g", delta)
	}
	click(t, window, "更多工具")
	click(t, window, "插入图像")
	window.ClickAt(mygo.Point{X: 325, Y: 290})
	scene = st.Snapshot()
	if len(scene) != 4 || scene[3].ImageKey != boardexample.TripPhoto || scene[3].Box.W/scene[3].Box.H != 5 {
		t.Fatalf("image placement: %+v", scene)
	}
}

func TestDragPanAndThemeSwitchStatsBudgets(t *testing.T) {
	st := board.NewState(board.Scene{
		{ID: "idea", Kind: board.Rectangle, Box: mygo.Rect{W: 140, H: 68}, Text: "想法"},
		{ID: "plan", Kind: board.Ellipse, Box: mygo.Rect{X: 300, W: 120, H: 68}, Text: "计划"},
		{ID: "arrow", Kind: board.Arrow, Box: mygo.Rect{X: 144, Y: 34, W: 152}, Start: "idea", End: "plan"},
	})
	window := mygo.NewTester(func() {
		theme.ApplyThemes(preset.Light(), preset.Dark())
		board.Canvas(st, board.Props{Height: 420})
	}, 760, 420)
	guardTester(t, window)

	// Select the rectangle so the properties panel and swatch selectors are mounted too.
	window.ClickAt(mygo.Point{X: 240, Y: 210})
	if _, ok := window.AccessByRole(mygo.RoleRadio, "背景 · 透明"); !ok {
		t.Fatal("expected properties panel after selecting rectangle")
	}

	// Start dragging the shape past the 2px threshold, then measure steady drag frames.
	window.Press(mygo.Point{X: 240, Y: 210}, 0)
	window.MoveTo(mygo.Point{X: 246, Y: 210})
	beforeDrag := window.Stats()
	for i := 1; i <= 10; i++ {
		window.MoveTo(mygo.Point{X: 246 + float32(i*6), Y: 210 + float32(i*2)})
	}
	afterDrag := window.Stats()
	dragBindings := afterDrag.Bindings - beforeDrag.Bindings
	dragMade := afterDrag.Made - beforeDrag.Made
	t.Logf("steady drag (10 moves): Bindings=%d Made=%d Frames=%d", dragBindings, dragMade, afterDrag.Frames-beforeDrag.Frames)
	if dragBindings != 0 || dragMade != 0 {
		t.Fatalf("steady shape drag exceeded budget: Bindings=%d Made=%d, want 0, 0", dragBindings, dragMade)
	}
	window.Release(mygo.Point{X: 306, Y: 230})
	if got := st.Snapshot()[0].Box.X; got != 66 {
		t.Fatalf("shape did not move as expected: x=%g, want 66", got)
	}

	// Measure steady camera pan frames with hand tool.
	window.Key(0, mygo.KeyH)
	window.Press(mygo.Point{X: 400, Y: 210}, 0)
	window.MoveTo(mygo.Point{X: 408, Y: 210})
	beforePan := window.Stats()
	for i := 1; i <= 10; i++ {
		window.MoveTo(mygo.Point{X: 408 + float32(i*5), Y: 210 - float32(i*3)})
	}
	afterPan := window.Stats()
	panBindings := afterPan.Bindings - beforePan.Bindings
	panMade := afterPan.Made - beforePan.Made
	t.Logf("steady pan (10 moves): Bindings=%d Made=%d Frames=%d", panBindings, panMade, afterPan.Frames-beforePan.Frames)
	if panBindings != 0 || panMade != 0 {
		t.Fatalf("steady camera pan exceeded budget: Bindings=%d Made=%d, want 0, 0", panBindings, panMade)
	}
	window.Release(mygo.Point{X: 458, Y: 180})

	// Switch to dark mode (and back to light) with properties panel mounted: zero nodes created.
	window.Key(0, mygo.KeyV)
	window.Key(0, mygo.KeyBracketRight)
	beforeDark := window.Stats()
	window.SetDark(true)
	afterDark := window.Stats()
	darkMade := afterDark.Made - beforeDark.Made
	t.Logf("SetDark(true): Made=%d Bindings=%d", darkMade, afterDark.Bindings-beforeDark.Bindings)
	if darkMade != 0 {
		t.Fatalf("SetDark(true) created %d nodes, want 0", darkMade)
	}
	beforeLight := window.Stats()
	window.SetDark(false)
	afterLight := window.Stats()
	if lightMade := afterLight.Made - beforeLight.Made; lightMade != 0 {
		t.Fatalf("SetDark(false) created %d nodes, want 0", lightMade)
	}
}

func TestExplicitTransparentColorsCullingAndNativePopups(t *testing.T) {
	st := board.NewState(board.Scene{
		{ID: "default-sticky", Kind: board.Sticky, Box: mygo.Rect{X: 0, Y: 0, W: 80, H: 80}},
		{ID: "clear-sticky", Kind: board.Sticky, Box: mygo.Rect{X: 120, Y: 0, W: 80, H: 80}, Fill: s.Transparent},
		{ID: "clear-stroke", Kind: board.Rectangle, Box: mygo.Rect{X: 240, Y: 0, W: 80, H: 80}, Stroke: s.Transparent, Fill: s.Hex("#a5d8ff")},
	})
	window := mygo.NewTester(func() {
		theme.Apply(preset.Light())
		board.Canvas(st, board.Props{Height: 420})
	}, 800, 420)
	guardTester(t, window)

	img := window.Image()
	// Scene extent is X:[0..320], Y:[0..80] -> center (160, 40) maps to (400, 210) at scale 1.
	// default-sticky center (40,40) -> (280, 210), clear-sticky center (160,40) -> (400, 210), clear-stroke center (280,40) -> (520, 210).
	defaultYellow := color.RGBA{255, 223, 107, 255}
	canvasWhite := color.RGBA{255, 255, 255, 255}
	if got := img.RGBAAt(280, 210); got != defaultYellow {
		t.Fatalf("unset sticky fill at (280,210): got %v, want %v", got, defaultYellow)
	}
	if got := img.RGBAAt(400, 210); got != canvasWhite {
		t.Fatalf("explicit s.Transparent sticky fill at (400,210): got %v, want %v", got, canvasWhite)
	}
	// clear-stroke has transparent stroke: no dark default ink (30,30,30) anywhere along its perimeter.
	for y := 165; y <= 255; y++ {
		for x := 475; x <= 565; x++ {
			p := img.RGBAAt(x, y)
			if p.R < 100 && p.G < 100 && p.B < 100 {
				t.Fatalf("explicit s.Transparent stroke painted dark ink %v at (%d,%d)", p, x, y)
			}
		}
	}

	// Pan the scene completely outside the viewport to exercise viewport culling.
	click(t, window, "抓手")
	window.Press(mygo.Point{X: 700, Y: 210}, 0)
	window.MoveTo(mygo.Point{X: 10, Y: 210})
	window.Release(mygo.Point{X: 10, Y: 210})
	panned := window.Image()
	if got := panned.RGBAAt(280, 210); got != canvasWhite {
		t.Fatalf("panned off-viewport area at (280,210): got %v, want %v", got, canvasWhite)
	}
	if got := panned.RGBAAt(520, 210); got != canvasWhite {
		t.Fatalf("panned off-viewport area at (520,210): got %v, want %v", got, canvasWhite)
	}

	// Verify native menu/popover trigger roles (no RoleToggleButton misuse).
	for _, want := range []struct {
		name string
		role mygo.AccessRole
	}{
		{"画板菜单选项", mygo.RoleMenuButton},
		{"更多工具", mygo.RoleMenuButton},
		{"快捷键", mygo.RoleButton},
	} {
		node, ok := window.AccessNamed(want.name)
		if !ok {
			t.Fatalf("missing trigger %q", want.name)
		}
		if node.Role != want.role {
			t.Fatalf("trigger %q role = %v, want %v", want.name, node.Role, want.role)
		}
	}

	// Escape dismisses main menu.
	click(t, window, "画板菜单选项")
	if _, ok := window.AccessByRole(mygo.RoleMenuItem, "适应画板"); !ok {
		t.Fatal("main menu did not open")
	}
	window.Key(0, mygo.KeyEscape)
	if _, ok := window.AccessByRole(mygo.RoleMenuItem, "适应画板"); ok {
		t.Fatal("Escape did not dismiss main menu")
	}

	// Outside click dismisses extra tools menu.
	click(t, window, "更多工具")
	if _, ok := window.AccessByRole(mygo.RoleMenuItemRadio, "画框"); !ok {
		t.Fatal("extra tools menu did not open")
	}
	window.ClickAt(mygo.Point{X: 400, Y: 360})
	if _, ok := window.AccessByRole(mygo.RoleMenuItemRadio, "画框"); ok {
		t.Fatal("outside click did not dismiss extra tools menu")
	}

	// Escape from toolbar focus and outside click both dismiss help popover.
	click(t, window, "快捷键")
	if _, ok := window.AccessByRole(mygo.RoleDialog, "画板快捷键"); !ok {
		t.Fatal("help popover did not open")
	}
	window.Key(0, mygo.KeyEscape)
	if _, ok := window.AccessByRole(mygo.RoleDialog, "画板快捷键"); ok {
		t.Fatal("Escape did not dismiss help popover")
	}
	click(t, window, "快捷键")
	if _, ok := window.AccessByRole(mygo.RoleDialog, "画板快捷键"); !ok {
		t.Fatal("help popover did not reopen")
	}
	window.ClickAt(mygo.Point{X: 400, Y: 360})
	if _, ok := window.AccessByRole(mygo.RoleDialog, "画板快捷键"); ok {
		t.Fatal("outside click did not dismiss help popover")
	}
}

func TestFindOnCanvas(t *testing.T) {
	state := board.NewState(board.Scene{
		{Kind: board.Text, ID: "east", Box: mygo.Rect{X: 620, Y: 40, W: 120, H: 30}, Text: "东门"},
		{Kind: board.Text, ID: "west", Box: mygo.Rect{X: -620, Y: 40, W: 120, H: 30}, Text: "西门"},
	})
	tt := mygo.NewTester(func() { theme.Apply(preset.Light()); board.Canvas(state, board.Props{Height: 560}) }, 900, 600)
	guardTester(t, tt)
	click(t, tt, "画板菜单选项")
	click(t, tt, "查找文本")
	tt.Type("门")
	if _, ok := tt.Find("2 个结果"); !ok {
		t.Fatalf("missing matches: %q", tt.Texts())
	}
	click(t, tt, "下一处")
	click(t, tt, "关闭查找")
	if _, ok := tt.Find("画板查找"); ok {
		t.Fatal("panel not dismissed")
	}
}
