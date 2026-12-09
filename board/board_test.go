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

func assertCleanGraph(t *testing.T, window *mygo.Tester) {
	t.Helper()
	if reads := window.Untracked(); len(reads) != 0 {
		t.Errorf("untracked reads: %v", reads)
	}
	if writes := window.OwnedWrites(); len(writes) != 0 {
		t.Errorf("owned writes: %v", writes)
	}
	if effects := window.StaticEffects(); len(effects) != 0 {
		t.Errorf("static effects: %v", effects)
	}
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
	assertCleanGraph(t, window)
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
	assertCleanGraph(t, view)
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
	assertCleanGraph(t, window)
}

func TestDocumentBlockOpensEditsAndCloses(t *testing.T) {
	st := board.NewState(boardexample.Guide())
	opened, closed, writes := 0, 0, 0
	window := mygo.NewTester(func() {
		board.Block(st, board.Props{Height: 390, OnOpen: func() { opened++ }, OnClose: func() { closed++ }, OnChange: func(board.Scene) { writes++ }})
	}, 820, 390)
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
	assertCleanGraph(t, window)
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
	assertCleanGraph(t, window)
}

func TestFreehandStickyFrameAndImage(t *testing.T) {
	st := board.NewState(nil)
	window := mygo.NewTester(func() {
		board.Canvas(st, board.Props{
			Height: 460, Image: boardexample.Image, ChooseImage: func() string { return boardexample.TripPhoto },
		})
	}, 800, 460)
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
	assertCleanGraph(t, window)
}
