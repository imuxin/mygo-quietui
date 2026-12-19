package document

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

func TestTypewriterCentersTheEditableCaretLine(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		name := "glide"
		if reduced {
			name = "reduced"
		}
		t.Run(name, func(t *testing.T) {
			const title = "听潮"
			const label = "潮水漫过石阶时，沿岸船只摇动。我们停下来辨认水面传来的声音，再把每一种声音写下来。"
			para := P(label)
			page := &Page{Title: Plain(title), Blocks: Blocks{P("来到渡口。"), P("架起录音机。"), para, P("继续沿着堤岸行走。"), P("走到旧灯塔。")}}
			prefs := ReadingPreferences{Typewriter: true}
			tt := guardTester(t, mygo.NewTesterWith(func() { page.Viewport(&prefs).Style(s.Width(s.Fill), s.Height(s.Fill)) }, 315, 320,
				mygo.TesterOptions{Now: time.Unix(100, 0), ReduceMotion: reduced, Preferences: mygo.Preferences{ReduceMotion: reduced}}))
			y := func() float32 {
				b, ok := tt.TextCaret()
				if !ok {
					t.Fatalf("no native input caret at %v", tt.Texts())
				}
				return b.Y + b.H/2
			}
			top := bounds(t, tt, title).Y
			click(t, tt, label)
			click(t, tt, label)
			if !tt.Focused("编辑文字") || bounds(t, tt, title).Y != top {
				t.Fatal("opening a narrow wrapped paragraph changed the scroll position")
			}
			before := y()
			tt.Type("！")
			if para.Text.String() != label+"！" {
				t.Fatalf("writing did not reach the document: %q", para.Text.String())
			}
			tt.Advance(60 * time.Millisecond)
			mid := y()
			tt.Advance(290 * time.Millisecond)
			end := y()
			remaining := (mid - end) / (before - end)
			if math.Abs(float64(end-160)) > 2 || before < 190 || !reduced && (remaining < .20 || remaining > .55) || reduced && math.Abs(float64(mid-end)) > 1 {
				t.Fatalf("actual wrapped caret Y before/60ms/350ms: %.1f / %.1f / %.1f", before, mid, end)
			}
			field := bounds(t, tt, "编辑文字")
			if math.Abs(float64(field.Y+field.H/2-end)) < 17 {
				t.Fatal("the test did not distinguish the caret line from the whole editor")
			}
			tt.Scroll(pt(270, 150), 0, 36)
			wheel := y()
			tt.Advance(350 * time.Millisecond)
			if math.Abs(float64(wheel-end)) < 28 || math.Abs(float64(y()-wheel)) > 1 {
				t.Fatal("manual scrolling did not retain its place")
			}
			tt.Key(mygo.Shift, mygo.KeyLeft)
			tt.Advance(220 * time.Millisecond)
			if math.Abs(float64(y()-wheel)) > 2 {
				t.Fatal("extending a selection pulled the page back")
			}
			tt.Key(0, mygo.KeyRight)
			tt.Advance(300 * time.Millisecond)
			if math.Abs(float64(y()-160)) > 2 {
				t.Fatal("a collapsed keyboard caret did not return to the middle")
			}
			tt.Resize(310, 280)
			tt.Frame()
			if math.Abs(float64(y()-140)) > 2 {
				t.Fatalf("a centered caret did not follow resize: %.2f", y())
			}
			tt.Key(mygo.Cmd|mygo.Shift, mygo.KeyT)
			if prefs.Typewriter {
				t.Fatal("shortcut did not update the host's typewriter preference")
			}
		})
	}
}

func TestTypewriterLargePasteAndComposition(t *testing.T) {
	page := &Page{Title: Plain("手记"), Blocks: Blocks{P("开头"), P("下一段")}}
	prefs := ReadingPreferences{Typewriter: true}
	tt := guardTester(t, mygo.NewTester(func() { page.Viewport(&prefs).Style(s.Width(s.Fill), s.Height(s.Fill)) }, 400, 260))
	for range 8 {
		if tt.Focused("开头") {
			break
		}
		tt.Key(0, mygo.KeyTab)
	}
	tt.Key(0, mygo.KeyEnter)
	if !tt.Focused("编辑文字") {
		t.Fatal("keyboard activation did not enter the focused paragraph")
	}
	tt.SetClipboard(strings.Repeat("\n涨潮了", 30))
	tt.Command("paste")
	for range 3 {
		tt.Frame()
	}
	r, ok := tt.TextCaret()
	if !ok || math.Abs(float64(r.Y+r.H/2-130)) > 2 {
		t.Fatalf("a jump exceeding a page did not land on the caret line: %v", r)
	}
	tt.Scroll(pt(28, 180), 0, -38)
	top := bounds(t, tt, "编辑文字").Y
	tt.Compose("chao", 4)
	tt.Advance(240 * time.Millisecond)
	if !closeCoord(bounds(t, tt, "编辑文字").Y, top) {
		t.Fatal("an uncommitted composition scrolled the page")
	}
}

func TestParagraphFocusFramesAndReversal(t *testing.T) {
	other := P("停泊的船只")
	other.Background = s.RGB(40, 40, 40)
	prefs := ReadingPreferences{}
	page := &Page{Title: Plain("观测"), Blocks: Blocks{Line(&Todo{}, "开始录音"), other}}
	tt := guardTester(t, mygo.NewTesterWith(func() { page.Viewport(&prefs).Style(s.Width(s.Fill), s.Height(s.Fill)) }, 420, 300, mygo.TesterOptions{Now: time.Unix(100, 0)}))
	click(t, tt, "任务「开始录音」")
	r := bounds(t, tt, "停泊的船只")
	x, y := int(r.X+170), int(r.Y+r.H/2)
	ink := func() int { return int(tt.Image().RGBAAt(x, y).R) }
	full := ink()
	// MyGo 1.0 Tester.Key and Tester.Advance each end with a 16ms Frame(), so
	// Advance(d - 32ms) samples the animation at exact elapsed time d after Key.
	const testerStep = 16 * time.Millisecond
	tt.Key(mygo.Cmd|mygo.Shift, mygo.KeyF)
	tt.Advance(75*time.Millisecond - 2*testerStep)
	half := ink()
	tt.Key(mygo.Cmd|mygo.Shift, mygo.KeyF)
	tt.Advance(50*time.Millisecond - 2*testerStep)
	back := ink()
	tt.Advance(120 * time.Millisecond)
	if full != ink() || !(back > full && back < half) {
		t.Fatalf("reversing paragraph focus: %d / %d / %d / %d", full, half, back, ink())
	}
	tt.SetPreferences(mygo.Preferences{ReduceMotion: true})
	tt.Key(mygo.Cmd|mygo.Shift, mygo.KeyF)
	end := ink()
	if end <= half || float64(half-full)/float64(end-full) < .78 || float64(half-full)/float64(end-full) > .95 {
		t.Fatalf("75ms of a 150ms cubic-out fade: %d / %d / %d", full, half, end)
	}
	tt.Key(mygo.Cmd|mygo.Shift, mygo.KeyF)
	if ink() != full {
		t.Fatal("reduced motion did not immediately restore the paragraph")
	}
	tt.Key(mygo.Cmd|mygo.Shift, mygo.KeyF)
	tt.SetPreferences(mygo.Preferences{})
	click(t, tt, "停泊的船只")
	click(t, tt, "停泊的船只")
	tt.Advance(75*time.Millisecond - 3*testerStep)
	writing := ink()
	tt.Advance(85 * time.Millisecond)
	if !tt.Focused("编辑文字") || !(full < writing && writing < end) || ink() != full {
		t.Fatalf("moving from a task to the editable paragraph: %d / %d / %d", end, writing, ink())
	}
}

func TestPictureViewerFitsTallImageAtItsTop(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 500, 1800))
	top, bottom := color.RGBA{230, 65, 20, 255}, color.RGBA{40, 160, 80, 255}
	draw.Draw(source, image.Rect(0, 0, 500, 240), image.NewUniform(top), image.Point{}, draw.Src)
	draw.Draw(source, image.Rect(0, 1560, 500, 1800), image.NewUniform(bottom), image.Point{}, draw.Src)
	block := New(&Picture{Alt: "长卷", Width: 60, Bitmap: mygo.NewBitmap(source)})
	tt := guardTester(t, mygo.NewTesterWith(func() {
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8)).Children(func() { block.View() })
	}, 400, 240,
		mygo.TesterOptions{ReduceMotion: true, Preferences: mygo.Preferences{ReduceMotion: true}}))
	click(t, tt, "选择图片「长卷」")
	click(t, tt, "选择图片「长卷」")
	if !tt.HasText("76%") || tt.Image().RGBAAt(180, 70) != top {
		t.Fatalf("initial fit did not start the long image at its top: %v", tt.Texts())
	}
	tt.Scroll(pt(180, 80), 800, 6000)
	if got := tt.Image().RGBAAt(180, 150); got != bottom {
		t.Fatalf("wheel did not clamp at the bottom of the image: %v", got)
	}
	tt.Pinch(pt(180, 80), 90)
	if !tt.HasText("500%") {
		t.Fatal("native pinch exceeded the 5× limit")
	}
	tt.Pinch(pt(180, 80), .001)
	if !tt.HasText("10%") {
		t.Fatal("native pinch crossed the 0.1× limit")
	}
}

func TestPictureViewerFitZoomScrollAndExit(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		source := image.NewRGBA(image.Rect(0, 0, 800, 500))
		draw.Draw(source, source.Bounds(), image.NewUniform(color.RGBA{38, 82, 114, 255}), image.Point{}, draw.Src)
		draw.Draw(source, image.Rect(362, 232, 398, 268), image.NewUniform(color.RGBA{255, 20, 20, 255}), image.Point{}, draw.Src)
		pic := &Picture{Bitmap: mygo.NewBitmap(source), Alt: "底片", Width: 160, Crop: [4]float32{.1, .1, .85, .9}}
		block := New(pic)
		tt := guardTester(t, mygo.NewTesterWith(func() {
			mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(28)).Children(func() { block.View() })
		}, 360, 250,
			mygo.TesterOptions{Now: time.Unix(100, 0), ReduceMotion: reduced, Preferences: mygo.Preferences{ReduceMotion: reduced}}))
		const selectImage, enlarged = "选择图片「底片」", "查看「底片」"
		click(t, tt, selectImage)
		if _, ok := tt.Find(enlarged); ok {
			t.Fatal("first click skipped selection and resizing")
		}
		clear := int(tt.Image().RGBAAt(2, 2).R)
		if reduced {
			click(t, tt, selectImage)
		} else {
			tt.Key(0, mygo.KeyEnter)
		}
		fit := bounds(t, tt, enlarged)
		if !closeCoord(fit.W, 337.5) || !closeCoord(fit.H, 225) {
			t.Fatalf("cropped 600×400 fitted in 360×250: %v", fit)
		}
		mark := func() image.Rectangle {
			frame := tt.Image()
			var red image.Rectangle
			for p, c := range frame.Pix {
				if p%4 != 0 || c < 205 || frame.Pix[p+1] > 65 || frame.Pix[p+2] > 65 {
					continue
				}
				x, y := p%frame.Stride/4, p/frame.Stride
				red = red.Union(image.Rect(x, y, x+1, y+1))
			}
			return red
		}
		tt.Advance(100 * time.Millisecond)
		middle := int(tt.Image().RGBAAt(2, 2).R)
		tt.Advance(110 * time.Millisecond)
		black := int(tt.Image().RGBAAt(2, 2).R)
		if black >= clear || reduced && middle != black || !reduced && !(black < middle && middle < clear) {
			t.Fatalf("200ms viewer entrance, reduced=%t: %d / %d / %d", reduced, clear, middle, black)
		}
		fitted := mark()
		tt.Pinch(pt(140, 100), 2)
		zoom := mark()
		tt.Scroll(pt(140, 100), 10, 15)
		pan := mark()
		if math.Abs(float64(zoom.Dx()-2*fitted.Dx())) > 2 || pan != zoom.Sub(image.Pt(30, 45)) {
			t.Fatalf("pinch and 3× wheel pan moved the painted landmark to %v / %v / %v", fitted, zoom, pan)
		}
		tt.Key(0, mygo.KeyUp)
		key := mark()
		if math.Abs(float64(key.Dx())-float64(zoom.Dx())*1.15) > 2 {
			t.Fatalf("keyboard zoom: %v", key)
		}
		tt.Press(pt(125, 100), 0)
		tt.MoveTo(pt(155, 118))
		tt.Release(pt(155, 118))
		if got := mark(); got != key.Add(image.Pt(30, 18)) {
			t.Fatalf("pointer drag moved the landmark from %v to %v", key, got)
		}
		tt.Key(mygo.Cmd, mygo.Key0)
		if got := mark(); got.Dx() != 36 || got.Dy() != 36 {
			t.Fatalf("landmark at actual pixel size: %v", got)
		}
		tt.Key(0, mygo.KeySpace)
		if got := bounds(t, tt, enlarged); !closeCoord(got.W, fit.W) || !closeCoord(got.Y, fit.Y) {
			t.Fatalf("fit did not recenter after panning: %v", got)
		}
		tt.Key(0, mygo.KeyEscape)
		tt.Advance(75 * time.Millisecond)
		_, present := tt.Find(enlarged)
		exiting := int(tt.Image().RGBAAt(2, 2).R)
		if !reduced && !(black < exiting && exiting < clear) {
			t.Fatalf("200ms linear exit: %d / %d / %d", black, exiting, clear)
		}
		if reduced == present {
			t.Fatalf("75ms into the 200ms exit, reduced=%v present=%v", reduced, present)
		}
		tt.Advance(150 * time.Millisecond)
		if _, ok := tt.Find(enlarged); ok || !tt.Focused(selectImage) {
			t.Fatal("viewer did not restore the picture selection after its exit")
		}
	}
}
