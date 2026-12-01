package board_test

import (
	"image"
	"image/color"
	"math"
	"reflect"
	"testing"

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

func TestAuthoredColorsInPreviewAndCanvas(t *testing.T) {
	look := preset.Light().Clone()
	look.ID = "studio-board"
	look.BoardFilter = token.SceneFilter{Invert: .31, HueRotateDegrees: 72}
	scene := board.Scene{
		{ID: "shape", Kind: board.Rectangle, Text: "Ink", Stroke: mygo.Hex("#2957b1"), Fill: mygo.Hex("#2957b180"), Box: mygo.Rect{W: 80, H: 60}},
		{ID: "photo", Kind: board.Image, ImageKey: "photo", Box: mygo.Rect{X: 140, W: 60, H: 60}},
	}
	photo := image.NewRGBA(image.Rect(0, 0, 1, 1))
	photo.SetRGBA(0, 0, color.RGBA{0x29, 0x57, 0xb1, 255})
	bitmap := mygo.NewBitmap(photo)
	state := board.NewState(scene)
	window := mygo.NewTester(func(c *mygo.Context) {
		theme.Apply(c, look)
		board.Block(c, state, board.Props{
			Height: 360, Image: func(string) *mygo.Bitmap { return bitmap },
			OnChange: func(board.Scene) { t.Fatal("painting changed the authored scene") },
		})
	}, 800, 360)
	pixel := func(x, y int, want mygo.Color) {
		t.Helper()
		got := window.Image().RGBAAt(x, y)
		if math.Abs(float64(got.R)-float64(want.R)) > 1 || math.Abs(float64(got.G)-float64(want.G)) > 1 || math.Abs(float64(got.B)-float64(want.B)) > 1 || got.A != want.A {
			t.Errorf("expanded=%v at (%d,%d): got %v, want %v", state.Expanded, x, y, got, want)
		}
	}
	canvas := mygo.Hex("#b0b0b0")
	checkScene := func() {
		pixel(230, 180, canvas)
		pixel(315, 180, mygo.Hex("#8b648980").Over(canvas))
		pixel(465, 180, mygo.Hex("#2957b1"))
	}
	checkScene()
	window.Move(700, 100)
	click(t, window, "编辑")
	checkScene()
	window.ClickAt(315, 180)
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
	pixel(int(swatch.Bounds.X+4), int(swatch.Bounds.Y+swatch.Bounds.H/2), mygo.RGB(look.BoardFilter.RGB(0xa5, 0xd8, 0xff)))
	if !reflect.DeepEqual(state.Snapshot(), scene) {
		t.Fatal("display filter changed stored scene colors")
	}
}

func TestLiveBoardOnFolderCard(t *testing.T) {
	shape := board.Shape{ID: "shape", Kind: board.Rectangle, Box: mygo.Rect{W: 80, H: 60}, Fill: mygo.Hex("#a5d8ff")}
	state := board.NewState(board.Scene{shape})
	doc := folder.Document{ID: "map", Title: "路线图", Kind: folder.Board, Thumbnail: state.Thumbnail(nil)}
	look := preset.Light()
	view := mygo.NewTester(func(c *mygo.Context) {
		theme.Apply(c, look)
		folder.DocumentCard(c, folder.DocumentProps{Document: doc})
	}, 200, 240)
	check := func() {
		t.Helper()
		view.Frame()
		ink := mygo.RGB(look.BoardFilter.RGB(shape.Fill.R, shape.Fill.G, shape.Fill.B))
		paper := theme.Color(look.Colors.Background)
		for x, want := range map[int]mygo.Color{100: ink, 30: paper} {
			got := view.Image().RGBAAt(x, 134)
			if got.R != want.R || got.G != want.G || got.B != want.B || got.A != 255 {
				t.Fatalf("card pixel in %s at x=%d: got %v, want %v", look.Name, x, got, want)
			}
		}
	}
	check()
	look = preset.Dark()
	check()
	shape.Fill = mygo.Hex("#ff8787")
	state.SetScene(board.Scene{shape})
	check()
}

func TestDragUndoAndZoom(t *testing.T) {
	s := board.NewState(board.Scene{
		{ID: "idea", Kind: board.Rectangle, Box: mygo.Rect{W: 140, H: 68}, Text: "想法"},
		{ID: "plan", Kind: board.Ellipse, Box: mygo.Rect{X: 300, W: 120, H: 68}, Text: "计划"},
		{ID: "arrow", Kind: board.Arrow, Box: mygo.Rect{X: 144, Y: 34, W: 152}, Start: "idea", End: "plan"},
	})
	before := s.Snapshot()
	var changes []board.Scene
	window := mygo.NewTester(func(c *mygo.Context) {
		board.Canvas(c, s, board.Props{Height: 420, OnChange: func(scene board.Scene) { changes = append(changes, scene) }})
	}, 760, 420)
	window.Press(240, 210)
	window.Move(260, 204)
	window.Move(288, 186)
	if len(changes) != 0 || !reflect.DeepEqual(s.Snapshot(), before) {
		t.Fatal("in-progress drag escaped into the document")
	}
	window.Release(288, 186)
	after := s.Snapshot()
	if len(changes) != 1 || after[0].Box.X != 48 || after[0].Box.Y != -24 {
		t.Fatalf("drag: changes %d, box %+v", len(changes), after[0].Box)
	}
	click(t, window, "撤销")
	if !reflect.DeepEqual(s.Snapshot(), before) {
		t.Fatal("toolbar undo did not restore the scene")
	}
	window.Key(mygo.Cmd|mygo.Shift, mygo.KeyZ)
	if !reflect.DeepEqual(s.Snapshot(), after) {
		t.Fatal("keyboard redo did not restore the drag")
	}
	click(t, window, "放大")
	if math.Abs(float64(s.Zoom()-1.2)) > .00001 {
		t.Fatalf("toolbar zoom %g", s.Zoom())
	}
	// At 120%, a 24 DIP drag must move the shape 20 world units.
	window.Press(270, 181)
	window.Move(294, 181)
	window.Release(294, 181)
	if got := s.Snapshot()[0].Box.X; got != 68 {
		t.Fatalf("world-space drag at 120%%: x=%g", got)
	}
	window.Press(290, 181)
	window.Move(326, 220)
	window.CancelPress()
	if got := s.Snapshot()[0].Box.X; got != 68 || len(changes) != 4 {
		t.Fatalf("canceled drag: x=%g changes=%d", got, len(changes))
	}
	window.Key(mygo.Cmd, mygo.Key0)
	if s.Zoom() != 1 {
		t.Fatalf("keyboard reset: %g", s.Zoom())
	}
}

func TestDocumentBlockOpensEditsAndCloses(t *testing.T) {
	s := board.NewState(boardexample.Guide())
	opened, closed, writes := 0, 0, 0
	window := mygo.NewTester(func(c *mygo.Context) {
		board.Block(c, s, board.Props{Height: 390, OnOpen: func() { opened++ }, OnClose: func() { closed++ }, OnChange: func(board.Scene) { writes++ }})
	}, 820, 390)
	window.Move(60, 72)
	window.ClickAt(60, 72)
	if s.Expanded {
		t.Fatal("single click opened the document thumbnail")
	}
	window.ClickAt(60, 72)
	if !s.Expanded || opened != 1 {
		t.Fatal("double-click did not open the embedded board")
	}
	click(t, window, "矩形")
	click(t, window, "背景 · 蓝")
	window.Press(320, 310)
	window.Move(385, 338)
	window.Release(405, 350)
	scene := s.Snapshot()
	if len(scene) != 5 || scene[4].Kind != board.Rectangle || scene[4].Fill != mygo.Hex("#a5d8ff") {
		t.Fatalf("palette or shape creation failed: %+v", scene)
	}
	window.Key(0, mygo.KeyEnter)
	window.Type("去湖边")
	window.Key(0, mygo.KeyEscape)
	if got := s.Snapshot()[4].Text; got != "去湖边" {
		t.Fatalf("edited label %q", got)
	}
	window.Key(0, mygo.KeyEscape)
	window.Key(0, mygo.KeyEscape)
	if s.Expanded || closed != 1 || writes != 2 {
		t.Fatalf("return to preview: expanded=%v close=%d writes=%d", s.Expanded, closed, writes)
	}
	if _, ok := window.Find("文档画板"); !ok {
		t.Fatal("document thumbnail is missing after close")
	}
	window.Move(710, 60)
	click(t, window, "编辑")
	if !s.Expanded || s.Snapshot()[4].Text != "去湖边" {
		t.Fatal("reopened document lost its shape")
	}
}

func TestSharedBoardDiscardsDraftWhenItsCanvasIsReplaced(t *testing.T) {
	state := board.NewState(nil)
	leftKey, rightKey := "left", "right"
	leftWrites, rightWrites := 0, 0
	window := mygo.NewTester(func(c *mygo.Context) {
		mygo.Row(c).Fill().Children(func() {
			board.Canvas(c.Key(leftKey), state, board.Props{
				Label: "左", Height: 360, OnChange: func(board.Scene) { leftWrites++ },
			}).Width(380)
			board.Canvas(c.Key(rightKey), state, board.Props{
				Label: "右", Height: 360, OnChange: func(board.Scene) { rightWrites++ },
			}).Width(520)
		})
	}, 900, 360)
	centerOf := func(name string) (float32, float32) {
		t.Helper()
		r, ok := window.Find(name)
		if !ok {
			t.Fatalf("missing canvas %q", name)
		}
		return r.X + r.W/2, r.Y + r.H/2
	}
	lx, ly := centerOf("左")
	rx, ry := centerOf("右")
	window.ClickAt(rx-30, ry+30)
	window.Key(0, mygo.KeyN)
	window.ClickAt(rx, ry)
	window.Type("已提交")
	leftKey = "new left"
	window.Frame()
	if field, ok := window.Access("画板文字"); !ok || !field.Focused || field.Bounds.X < lx || field.Value != "已提交" {
		t.Fatalf("mounting a peer disturbed the active draft: %+v", field)
	}
	// A press in the other canvas finishes the label through its own
	// OnChange before that press selects the newly committed note.
	window.ClickAt(lx, ly)
	window.Key(0, mygo.KeyEnter)
	if field, ok := window.Access("画板文字"); !ok || !field.Focused || field.Value != "已提交" || leftWrites != 0 || rightWrites != 1 {
		t.Fatalf("after crossing canvases: field=%+v, changes left=%d right=%d", field, leftWrites, rightWrites)
	}
	window.Key(mygo.Cmd, mygo.KeyEnter)
	window.ClickAt(rx, ry)
	window.Key(mygo.Cmd, mygo.KeyEqual)
	if math.Abs(float64(state.Zoom()-1.2)) > .00001 {
		t.Fatalf("right canvas zoom %g", state.Zoom())
	}
	window.Key(0, mygo.KeyEnter)
	window.Key(mygo.Cmd, mygo.KeyA)
	window.Type("未提交")
	if field, ok := window.Access("画板文字"); !ok || !field.Focused || field.Value != "未提交" {
		t.Fatalf("expected an active draft before removing its canvas: %+v", field)
	}
	rightKey = "replacement" // the new canvas mounts in the frame that removes the editor
	window.Frame()
	if _, open := window.Find("画板文字"); open || len(state.Snapshot()) != 1 || state.Snapshot()[0].Text != "已提交" || rightWrites != 1 {
		t.Fatalf("unmounted edit survived: open=%v scene=%+v writes=%d", open, state.Snapshot(), rightWrites)
	}
	window.ClickAt(lx, ly)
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
	s := board.NewState(nil)
	window := mygo.NewTester(func(c *mygo.Context) {
		board.Canvas(c, s, board.Props{
			Height: 460, Image: boardexample.Image, ChooseImage: func() string { return boardexample.TripPhoto },
		})
	}, 800, 460)
	click(t, window, "自由书写")
	window.Press(305, 195)
	window.Move(322, 200)
	window.Move(335, 221)
	window.Move(352, 207)
	window.Release(367, 210)
	if line := s.Snapshot()[0]; line.Kind != board.Freehand || len(line.Points) < 5 {
		t.Fatalf("freehand lost the traced points: %+v", line)
	}
	window.Key(0, mygo.KeyN)
	window.ClickAt(468, 236)
	window.Type("带雨衣")
	window.Key(mygo.Cmd, mygo.KeyEnter)
	scene := s.Snapshot()
	if len(scene) != 2 || scene[1].Kind != board.Sticky || scene[1].Text != "带雨衣" {
		t.Fatalf("sticky edit: %+v", scene)
	}
	click(t, window, "更多工具")
	click(t, window, "画框")
	window.Press(385, 152)
	window.Move(550, 326)
	window.Release(550, 326)
	scene = s.Snapshot()
	if len(scene) != 3 || scene[1].FrameID != scene[2].ID {
		t.Fatalf("frame did not capture the note: %+v", scene)
	}
	window.Press(540, 151)
	window.Move(580, 161)
	window.Release(580, 161)
	if delta := s.Snapshot()[1].Box.X - scene[1].Box.X; delta != 40 {
		t.Fatalf("moving the frame moved its note by %g", delta)
	}
	click(t, window, "更多工具")
	click(t, window, "插入图像")
	window.ClickAt(325, 290)
	scene = s.Snapshot()
	if len(scene) != 4 || scene[3].ImageKey != boardexample.TripPhoto || scene[3].Box.W/scene[3].Box.H != 5 {
		t.Fatalf("image placement: %+v", scene)
	}
}
