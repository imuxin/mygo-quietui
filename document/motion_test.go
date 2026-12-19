package document

import (
	"bytes"
	"image"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func TestBlockChipTracksOriginalContentAndDrop(t *testing.T) {
	for _, outcome := range []string{"drop", "escape", "outside", "cancel"} {
		t.Run(outcome, func(t *testing.T) {
			// A live host view makes both the grab and the identity of the lifted
			// content observable. A second instance would mount a second player.
			mounts := 0
			source := New(Board{Height: 56, Name: "载荷"})
			neighbors := Blocks{P("一"), P("二"), P("三")}
			page := Page{Title: Plain("排序"), Blocks: append(Blocks{source}, neighbors...), Embeds: &EmbedViews{
				Board: func(_ Embed) {
					mygo.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(68, 95, 191))).Label("画板原件")
					mounts++
				},
			}}
			tt := guardTester(t, mygo.NewTesterWith(func() { mygo.Column().Style(s.Width(420)).Children(func() { page.View() }) }, 580, 420, mygo.TesterOptions{Now: time.Unix(100, 0)}))
			grip := bounds(t, tt, "移动「内容块」")
			if grip.W != 42 || grip.H != 26 {
				t.Fatalf("grip size %v", grip)
			}
			sheet := bounds(t, tt, "画板原件")
			second := bounds(t, tt, "一")
			last := bounds(t, tt, "三")
			x, y := grip.X+8, grip.Y+17 // off centre so a recentered ghost would fail
			tt.MoveTo(pt(x, y))
			tt.Advance(700 * time.Millisecond)
			if !tt.HasText(gripHint) {
				t.Fatal("native grip tooltip did not appear")
			}
			tt.Press(pt(x, y), 0)
			tx, ty := x+74, last.Y+last.H*.85
			tt.MoveTo(pt(tx, ty))
			carried := bounds(t, tt, "画板原件")
			if !closeCoord(carried.X-sheet.X, tx-x) || !closeCoord(carried.Y-sheet.Y, ty-y) || !closeCoord(carried.W, sheet.W) || !closeCoord(carried.H, sheet.H) {
				t.Fatalf("source %+v, carried %+v, pointer delta (%v, %v)", sheet, carried, tx-x, ty-y)
			}
			if got := tt.Image().RGBAAt(int(sheet.X+4), int(sheet.Y+4)); got.B == 191 {
				t.Fatal("source was painted twice")
			}
			tt.Advance(50 * time.Millisecond)
			mid := bounds(t, tt, "一")
			tt.Advance(450 * time.Millisecond)
			end := bounds(t, tt, "一")
			if !(end.Y < mid.Y && mid.Y < second.Y) {
				t.Fatalf("neighbor trajectory %.2f → %.2f → %.2f", second.Y, mid.Y, end.Y)
			}
			if page.Blocks[0] != source {
				t.Fatal("preview committed before release")
			}
			// Sample inside the slot, clear of both the offset chip and the grip.
			slot := tt.Image().RGBAAt(int(sheet.X+55), int(last.Y+last.H-sheet.H/2))
			colors := preset.Light().Colors
			wantSlot := theme.Color(colors.PaperInk).Alpha(.08).Over(theme.Color(colors.Background))
			// Blending rounds each channel; allow one step either way.
			near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 1 }
			if !near(slot.R, wantSlot.R) || !near(slot.G, wantSlot.G) || !near(slot.B, wantSlot.B) {
				t.Fatalf("expected an 8%% paper ink wash %v, got %v", wantSlot, slot)
			}
			switch outcome {
			case "drop":
				tt.Release(pt(tx, ty))
			case "escape":
				tt.Key(0, mygo.KeyEscape)
				tt.Release(pt(tx, ty))
			case "outside":
				tt.MoveTo(pt(-25, ty))
				tt.Release(pt(-25, ty))
			case "cancel":
				tt.CancelPress()
			}
			startReturn := bounds(t, tt, "画板原件")
			tt.Advance(50 * time.Millisecond)
			midReturn := bounds(t, tt, "画板原件")
			tt.Advance(650 * time.Millisecond)
			landed := bounds(t, tt, "画板原件")
			wantIndex := 0
			if outcome == "drop" {
				wantIndex = len(page.Blocks) - 1
			}
			if slices.Index(page.Blocks, source) != wantIndex || mounts != 1 {
				t.Fatalf("commit index %d, mounts %d", slices.Index(page.Blocks, source), mounts)
			}
			d1, d2 := math.Abs(float64(startReturn.X-landed.X)), math.Abs(float64(midReturn.X-landed.X))
			if !(d1 > d2 && d2 > .5 && closeCoord(landed.X, sheet.X)) {
				t.Fatalf("return x trajectory %.2f → %.2f → %.2f", startReturn.X, midReturn.X, landed.X)
			}
			if outcome == "drop" {
				sampleX, sampleY := int(landed.X+24), int(landed.Y+18)
				tint := tt.Image().RGBAAt(sampleX, sampleY)
				tt.Advance(1350 * time.Millisecond)
				clear := tt.Image().RGBAAt(sampleX, sampleY)
				if clear.B != 191 || clear.R != 68 || clear == tint {
					t.Fatalf("landing tint at 700ms %v, at 2050ms %v", tint, clear)
				}
				t.Logf("slot RGB %v, drop RGB at 700ms %v, at 2050ms %v", slot, tint, clear)
			}
			t.Logf("grip %.0f × %.0f, source %.0f × %.0f, grab delta (%.0f, %.0f), neighbor y %.2f / %.2f / %.2f, landing x %.2f / %.2f / %.2f", grip.W, grip.H, sheet.W, sheet.H, carried.X-sheet.X, carried.Y-sheet.Y, second.Y, mid.Y, end.Y, startReturn.X, midReturn.X, landed.X)
		})
	}
}

func closeCoord(a, b float32) bool { return math.Abs(float64(a-b)) < .6 }

func TestFoldedSectionKeyboardMove(t *testing.T) {
	first, second := H(2, "东岸"), H(2, "西岸")
	first.Folded, second.Folded = true, true
	note, tail := P("第一段"), P("第二段")
	blocks := Blocks{first, note, second, tail}
	tt := viewTester(t, func() { blocks.View() })
	tt.Key(0, mygo.KeyTab)
	if !tt.Focused("移动「东岸」") {
		t.Fatal("first native grip did not accept Tab")
	}
	tt.Key(mygo.Alt, mygo.KeyDown)
	if !slices.Equal(blocks, Blocks{second, tail, first, note}) || !tt.Focused("移动「东岸」") {
		t.Fatal("keyboard move split a folded section or lost grip focus")
	}
	tt.Key(0, mygo.KeyEnter)
	click(t, tt, "上移一块")
	if !slices.Equal(blocks, Blocks{first, note, second, tail}) {
		t.Fatal("grip action did not move the folded section back")
	}
}

func TestGripCanStartAnotherDragDuringLanding(t *testing.T) {
	a, b, c := P("第一块"), P("第二块"), P("第三块")
	blocks := Blocks{a, b, c}
	tt := viewTester(t, func() { blocks.View() })
	drag(tt, bounds(t, tt, "移动「第一块」"), bounds(t, tt, "第三块"), true)
	if !slices.Equal(blocks, Blocks{b, c, a}) {
		t.Fatal("first drop failed")
	}
	tt.Advance(16 * time.Millisecond)
	grip := bounds(t, tt, "移动「第二块」")
	x, y := center(grip)
	tt.Press(pt(x, y), 0)
	tt.MoveTo(pt(x+8, y))
	// The third block's content may still be settling. Its stationary grip
	// identifies the lower half of the native target row.
	target := bounds(t, tt, "移动「第三块」")
	tx, ty := target.X+target.W+24, target.Y+target.H*.83
	tt.MoveTo(pt(tx, ty))
	tt.Release(pt(tx, ty))
	if !slices.Equal(blocks, Blocks{c, b, a}) {
		t.Fatalf("re-grabbed order %v", tt.Texts())
	}
}

func TestPageParagraphFocusShortcut(t *testing.T) {
	page := &Page{Blocks: Blocks{Line(&Todo{}, "当前段落"), P("其他段落")}}
	tt := viewTester(t, func() { page.View() })
	click(t, tt, "任务「当前段落」")
	r := bounds(t, tt, "其他段落")
	original := region(tt.Image(), r)
	tt.Key(mygo.Cmd|mygo.Shift, mygo.KeyF)
	tt.Advance(160 * time.Millisecond)
	if bytes.Equal(original, region(tt.Image(), r)) {
		t.Fatal("page shortcut did not enable paragraph focus")
	}
	tt.Key(mygo.Cmd|mygo.Shift, mygo.KeyF)
	tt.Advance(160 * time.Millisecond)
	if !bytes.Equal(original, region(tt.Image(), r)) {
		t.Fatal("leaving paragraph focus did not restore the original ink")
	}
}

func TestEditorFocusFoldAndTaskClock(t *testing.T) {
	task := &Todo{}
	heading := H(2, "章节")
	page := Page{Title: Plain("手记"), Blocks: Blocks{heading, Line(task, "校对"), H(2, "后记"), P("远方的河岸")}}
	tt := viewTester(t, func() { page.ViewWithOptions(ViewOptions{ParagraphFocus: true}) })
	fold := bounds(t, tt, "折叠「章节」")
	other := bounds(t, tt, "远方的河岸")
	original := region(tt.Image(), other)
	tt.MoveTo(centerPt(fold))
	open := region(tt.Image(), fold)
	click(t, tt, "折叠「章节」")
	if !heading.Folded || tt.HasText("任务「校对」") {
		t.Fatal("fold did not take effect on click")
	}
	tt.Advance(50 * time.Millisecond)
	mid := region(tt.Image(), fold)
	tt.Advance(150 * time.Millisecond)
	closed := region(tt.Image(), fold)
	if bytes.Equal(open, mid) || bytes.Equal(mid, closed) {
		t.Fatal("fold triangle did not turn over its 200ms interval")
	}
	tt.Key(0, mygo.KeySpace)
	if heading.Folded {
		t.Fatal("focused native disclosure did not reopen on Space")
	}
	click(t, tt, "任务「校对」")
	tt.Key(0, mygo.KeySpace)
	if task.Done || !tt.Focused("任务「校对」") {
		t.Fatal("task did not keep native checkbox focus and activation")
	}
	tt.Advance(160 * time.Millisecond)
	if bytes.Equal(original, region(tt.Image(), bounds(t, tt, "远方的河岸"))) {
		t.Fatal("unfocused paragraph ink did not dim")
	}
	var missing *Page
	guardTester(t, mygo.NewTester(func() { missing.View() }, 100, 100))
	if missing.View().Valid() {
		t.Fatal("nil context produced a view")
	}
}

func TestTablePinAndPictureHover(t *testing.T) {
	table := NewTable(2, 2)
	pixels := image.NewRGBA(image.Rect(0, 0, 80, 42))
	for i := range pixels.Pix {
		pixels.Pix[i] = 182
	}
	pic := &Picture{Alt: "底片", Bitmap: mygo.NewBitmap(pixels), Width: 120}
	blocks := Blocks{New(table), New(pic)}
	tt := viewTester(t, func() { blocks.View() })
	column := "在第 2 列前插入列"
	tt.MoveTo(centerPt(bounds(t, tt, column)))
	pin := bounds(t, tt, column)
	if !closeCoord(pin.W, 22) || !closeCoord(pin.H, 24) {
		t.Fatalf("expanded column pin %v", pin)
	}
	tt.Advance(50 * time.Millisecond)
	mid := region(tt.Image(), pin)
	tt.Advance(150 * time.Millisecond)
	if bytes.Equal(mid, region(tt.Image(), pin)) {
		t.Fatal("native insertion pin did not grow")
	}
	click(t, tt, column)
	click(t, tt, "在末尾插入行")
	if table.Rows() != 3 || table.Columns() != 3 {
		t.Fatalf("insert controls produced %d × %d", table.Rows(), table.Columns())
	}
	// Focusing a table wider than its scroll viewport must not scroll away
	// the left gutter holding row insertion pins.
	wide := NewTable(3, 6)
	wtt := viewTester(t, func() { Blocks{New(wide)}.View() })
	click(t, wtt, "在第 2 列前插入列")
	click(t, wtt, "在第 3 行前插入行")
	if wide.Rows() != 4 || wide.Columns() != 7 {
		t.Fatalf("wide table insert controls produced %d × %d", wide.Rows(), wide.Columns())
	}
	photo := bounds(t, tt, "选择图片「底片」")
	corner := mygo.Rect{X: photo.X - 6, Y: photo.Y - 6, W: 14, H: 14}
	sample := func() []byte { return region(tt.Image(), corner) }
	before := sample()
	tt.MoveTo(centerPt(photo))
	after := sample()
	if bytes.Equal(before, after) {
		t.Fatal("picture did not reveal a corner grip on hover")
	}
	click(t, tt, "选择图片「底片」")
	tt.MoveTo(pt(3, 3))
	if !tt.Focused("选择图片「底片」") || bytes.Equal(sample(), before) {
		t.Fatal("picture focus did not retain the resize grips")
	}
	t.Logf("column pin %.0f × %.0f, dimensions after inserts %d × %d", pin.W, pin.H, table.Rows(), table.Columns())
}

func TestBlockSpringFrameBudget(t *testing.T) {
	blocks := Blocks{P("第一段"), P("第二段"), P("第三段"), P("第四段")}
	tt := guardTester(t, mygo.NewTesterWith(func() {
		mygo.Column().Style(s.Width(420)).Children(func() { blocks.View() })
	}, 580, 420, mygo.TesterOptions{Now: time.Unix(100, 0)}))

	grip := bounds(t, tt, "移动「第一段」")
	last := bounds(t, tt, "第四段")
	x, y := grip.X+10, grip.Y+12
	tx, ty := x+60, last.Y+last.H*.85

	tt.Press(pt(x, y), 0)
	tt.MoveTo(pt(tx, ty))
	tt.Advance(16 * time.Millisecond)

	// Post-drop spring settle frame (60Hz): LivePose + LiveOpacity must neither
	// re-measure nor restyle any node.
	tt.Release(pt(tx, ty))
	tt.Advance(32 * time.Millisecond) // let drop highlight mount once
	before := tt.Stats()
	tt.Advance(16 * time.Millisecond)
	after := tt.Stats()
	if made := after.Made - before.Made; made != 0 {
		t.Errorf("60Hz spring settle frame made %d nodes, want 0", made)
	}
	if measured := after.Measured - before.Measured; measured != 0 {
		t.Errorf("60Hz spring settle frame measured %d nodes, want 0", measured)
	}
	if restyled := after.Restyled - before.Restyled; restyled != 0 {
		t.Errorf("60Hz spring settle frame restyled %d nodes, want 0", restyled)
	}
}
