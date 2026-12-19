package folder

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

func studyTester(t *testing.T, p *Playback, lib *Library, colors *token.Theme) *mygo.Tester {
	t.Helper()
	tt := mygo.NewTesterWith(func() {
		theme.Apply(colors)
		mygo.Column().Style(s.Position(s.Absolute), s.Left(24), s.Top(32), s.Width(424)).Children(func() {
			MotionStudy(CollectionProps{Library: lib}, p)
		})
	}, 472, 306, mygo.TesterOptions{Now: time.Unix(1, 0)})
	guardTester(t, tt)
	tt.Frame()
	return tt
}

// These measurements use the rendered native material over black. The
// independently specified optical model knows only the source's three
// stop positions, four opacities and two ink colors.
func TestGlassOpticsAndTexture(t *testing.T) {
	m := materialOf(preset.Light())
	const x, y, w, h = 21, 17, 200, 240
	r := mygo.Rect{X: x, Y: y, W: w, H: h}
	img := mygo.Render(func() {
		var edgeBuf, frontBuf mygo.Path
		mygo.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 0))).Draw(func(p *mygo.Painter, _ mygo.Rect) {
			drawGlass(p, r, pose{yl: .49 * h, yr: .54 * h}, m, &edgeBuf, &frontBuf)
		})
	}, 250, 290, 1)
	for _, py := range []int{139, 148, 159, 171, 185, 207, 232, 248} {
		top := float64(y) + .49*h
		u := (float64(py) + .5 - top) / (y + h - top)
		a := .78 + .19*min(1, u/.42)
		tint := .012 + .023*u
		want := int(math.Round(255 * a * (1 - tint)))
		got := img.RGBAAt(x+40, py)
		if abs(float32(int(got.R)-want)) > 2 || got.R != got.G || got.G != got.B {
			t.Fatalf("glass at y=%d: %+v, source composite %d", py, got, want)
		}
	}
	// The rear plate's tab and shadow are visible outside the material.
	folder := newMotion()
	imageOfFolder := mygo.Render(func() {
		mygo.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(255, 255, 255))).Draw(func(p *mygo.Painter, _ mygo.Rect) { folder.draw(p, r, nil, m) })
	}, 250, 290, 1)
	if plate, air := imageOfFolder.RGBAAt(x+28, y+4), imageOfFolder.RGBAAt(x+144, y+4); plate.R < 223 || plate.R > 233 || air.R != 255 {
		t.Fatalf("back tab: plate=%v air=%v", plate, air)
	}
	if shade := imageOfFolder.RGBAAt(x+100, y+h+4); shade.R >= 254 {
		t.Fatalf("no cast shadow below folder: %v", shade)
	}
	// First seeded line ends at pad + 84.3144; the next at pad + 62.06448.
	sheet := mygo.Render(func() {
		mygo.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Draw(func(p *mygo.Painter, _ mygo.Rect) {
			drawPaper(p, sheetIn(mygo.Rect{X: 15, Y: 17, W: miniW, H: miniH}), "loose-draft", true, false, m)
		})
	}, 150, 165, 1)
	for _, probe := range []struct {
		x, y int
		ink  bool
	}{{15 + 65, 17 + 16, true}, {15 + 70, 17 + 16, false}, {15 + 93, 17 + 30, true}, {15 + 100, 17 + 30, false}, {15 + 71, 17 + 38, true}, {15 + 78, 17 + 38, false}} {
		got := sheet.RGBAAt(probe.x, probe.y)
		if (got.R < 245) != probe.ink {
			t.Fatalf("seeded ink at %d,%d = %v, ink=%t", probe.x, probe.y, got, probe.ink)
		}
	}
}

// Locate the lit edge in real rendered frames using a probe theme. Both
// horizontal sections are checked against Rust's independent y values;
// pixels behind the floating ghost are occluded just as in Quiet.
func TestSteppedEdgePixelsAcrossMotion(t *testing.T) {
	colors := preset.Light().Clone()
	colors.Colors.GlassHighlight = token.RGB(0, 255, 0)
	lib := testLibrary()
	var player Playback
	tt := studyTester(t, &player, &lib, colors)
	origin := boxFor(t, tt, "春日手记")
	if origin.X != 24 || origin.Y != 32 || origin.W != 200 {
		t.Fatalf("reference coordinate system misplaced: %+v", origin)
	}
	for _, frame := range readSource(t) {
		player.Seek(frame.seq, frame.n)
		tt.Frame()
		var img *image.RGBA
		for side, x := range []int{40, 160} {
			at := frame.motion[9] + frame.motion[10+side]
			if frame.flight == 1 || frame.flight == 2 {
				r := mygo.Rect{X: frame.rect[0] - 2, Y: frame.rect[1] - 2, W: frame.rect[2] + 4, H: frame.rect[3] + 4}
				if r.Contains(mygo.Point{X: float32(x), Y: at}) {
					continue
				}
			}
			if img == nil {
				img = tt.Image()
			}
			row := litRow(img, x+24, float64(at)+32)
			if math.Abs(row-(float64(at)+32)) > 1.15 {
				t.Fatalf("%s frame %d x=%d: lit edge y=%.2f, Rust y=%.2f", frame.seq, frame.n, x, row, at+32)
			}
		}
	}
}

func litRow(img *image.RGBA, x int, expected float64) float64 {
	var total, weight float64
	for y := int(expected) - 4; y <= int(expected)+4; y++ {
		c := img.RGBAAt(x, y)
		green := max(0, float64(c.G)-float64(max(c.R, c.B))-5)
		total += (float64(y) + .5) * green
		weight += green
	}
	if weight < 32 {
		return -1000
	}
	return total / weight
}

func TestDarkAndScopedMaterial(t *testing.T) {
	for _, theme := range []*token.Theme{preset.Light(), preset.Dark()} {
		lib := testLibrary()
		var player Playback
		tt := studyTester(t, &player, &lib, theme)
		img := tt.Image()
		// A point on the rear tab and a point on the exposed paper have
		// independent source colors in each appearance.
		paper, plate := img.RGBAAt(24+170, 32+64), img.RGBAAt(24+29, 32+4)
		r, g, b, _ := theme.Colors.Paper.ToSRGB()
		if paper != (color.RGBA{r, g, b, 255}) || plate == paper {
			t.Fatalf("%s: paper=%v rear=%v, expected paper=%v", theme.ID, paper, plate, color.RGBA{r, g, b, 255})
		}
	}
}
