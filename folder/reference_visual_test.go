package folder

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

// TestQuietRenderedFolderMaterials compares the public collection to actual macOS GPUI
// screenshots from testdata/reference/capture.py. The mock documents share the same
// black-and-white image, including the page dropped into the folder. Its two halves
// expose the glass transmission independently of fonts, labels and control icons.
func TestQuietRenderedFolderMaterials(t *testing.T) {
	file, err := os.Open("testdata/reference/materials.png")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	atlas, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}
	// Coordinates throughout the comparison are logical points relative to the card.
	area := image.Rect(-12, -12, 212, 260)
	if atlas.Bounds().Size() != image.Pt(area.Dx()*4, area.Dy()*2) {
		t.Fatalf("unexpected reference atlas dimensions %v", atlas.Bounds())
	}
	chart := image.NewRGBA(image.Rect(0, 0, 500, 800))
	draw.Draw(chart, chart.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(chart, image.Rect(0, 0, 250, 800), image.Black, image.Point{}, draw.Src)
	photo := mygo.NewBitmap(chart)
	for row, palette := range []*token.Theme{preset.Light(), preset.Dark()} {
		t.Run(palette.ID, func(t *testing.T) {
			lib := Library{Folders: []Folder{{ID: "box", Title: "Box"}}, Documents: []Document{
				{ID: "page-a", FolderID: "box", Title: "A", Image: photo},
				{ID: "page-b", FolderID: "box", Title: "B", Image: photo},
				{ID: "page-c", FolderID: "box", Title: "C", Image: photo},
				{ID: "loose-draft", Title: "Loose", Image: photo},
			}}
			tt := mygo.NewTesterWith(func() {
				theme.Apply(palette)
				mygo.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(theme.Color(palette.Colors.Background))).Children(func() {
					mygo.Column().Style(s.Position(s.Absolute), s.Left(32), s.Top(32), s.Width(424)).Children(func() {
						Collection(CollectionProps{Library: &lib, OnMove: lib.Move})
					})
				})
			}, 490, 320, mygo.TesterOptions{Now: time.Unix(1, 0)})
			guardTester(t, tt)
			tt.SetScale(2)
			tt.Frame()
			box := boxFor(t, tt, "Box")
			if box != (mygo.Rect{X: 32, Y: 32, W: 200, H: 240}) {
				t.Fatalf("capture geometry requires a 200 × 240 card at (32,32), got %v", box)
			}
			for col, state := range []string{"rest", "hover", "held", "arrival"} {
				ref := image.NewRGBA(area)
				draw.Draw(ref, area, atlas, image.Pt(col*area.Dx(), row*area.Dy()), draw.Src)
				switch state {
				case "hover":
					tt.MoveTo(mygo.Point{X: box.X + 104, Y: box.Y + 156})
					tt.Advance(time.Second)
				case "held":
					doc := boxFor(t, tt, "Loose")
					tt.Press(mygo.Point{X: doc.X + 62, Y: doc.Y + 161}, 0)
					tt.MoveTo(mygo.Point{X: doc.X + 68, Y: doc.Y + 167})
					tt.MoveTo(mygo.Point{X: box.X + 108, Y: box.Y + 120})
					tt.Advance(time.Second)
				case "arrival":
					tt.Release(mygo.Point{X: box.X + 108, Y: box.Y + 120})
					if len(lib.Contents("box")) != 4 {
						t.Fatal("the document did not enter the reference folder")
					}
				}
				got := referenceCardPixels(tt.Image(), box, area)
				if state == "arrival" {
					// Quiet's first burst frame uses a wall clock. Register only on the
					// black chart's exposed left edge; the lip, fan, shading and shadow
					// are independent measurements. The native clock advances deterministically.
					x := chartLeft(ref)
					if x < 34 || x > 64 {
						t.Fatalf("reference does not show an arriving sheet, chart x=%d", x)
					}
					for i := 0; i < 32 && abs(float32(chartLeft(got)-x)) > 1; i++ {
						tt.Frame()
						got = referenceCardPixels(tt.Image(), box, area)
					}
					if abs(float32(chartLeft(got)-x)) > 1 {
						t.Fatalf("could not register arrival, chart x=%d in Go, %d in GPUI", chartLeft(got), x)
					}
				}
				t.Run(state, func(t *testing.T) { compareReferenceCard(t, ref, got, state) })
			}
		})
	}
}

// Both renderers draw at 2x. Box-average identical device pixels into one sample per
// point, including the source's gradient dither and each rasterizer's edge coverage.
func referenceCardPixels(frame *image.RGBA, box mygo.Rect, area image.Rectangle) *image.RGBA {
	out := image.NewRGBA(area)
	for y := area.Min.Y; y < area.Max.Y; y++ {
		for x := area.Min.X; x < area.Max.X; x++ {
			i := frame.PixOffset((x+int(box.X))*2, (y+int(box.Y))*2)
			j := out.PixOffset(x, y)
			for c := range 3 {
				p := frame.Pix[i+c:]
				v := int(p[0]) + int(p[4]) + int(p[frame.Stride]) + int(p[frame.Stride+4])
				out.Pix[j+c] = uint8((v + 2) / 4)
			}
			out.Pix[j+3] = 255
		}
	}
	return out
}

func chartLeft(img *image.RGBA) int {
	for x := 24; x < 90; x++ {
		if c := img.RGBAAt(x, 98); c.A == 255 && c.R < 16 {
			return x
		}
	}
	return -1
}

func compareReferenceCard(t *testing.T, ref, got *image.RGBA, state string) {
	t.Helper()
	var histogram [256]int
	var total, n int
	for i := 0; i < len(ref.Pix); i += 4 {
		if ref.Pix[i+3] == 0 {
			continue
		}
		var peak int
		for c := range 3 {
			d := int(ref.Pix[i+c]) - int(got.Pix[i+c])
			d = max(d, -d)
			total += d
			peak = max(peak, d)
		}
		histogram[peak]++
		n++
	}
	if n < 20000 {
		t.Fatalf("incomplete GPUI material mask, %d samples", n)
	}
	mean := float64(total) / float64(n*3)
	var p95, accumulated int
	for p95 = range histogram {
		accumulated += histogram[p95]
		if 100*accumulated >= 95*n {
			break
		}
	}
	t.Logf("%d sampled points, RGB MAE %.2f/255, p95 max-channel error %d/255", n, mean, p95)
	// The optical budgets are about 1% on average and 3% for antialiased outlines.
	// Separately probe the edge and a flat patch so agreement on the large fills
	// cannot conceal a displaced silhouette or an incorrect shadow on white.
	if mean > 3 || p95 > 8 {
		t.Errorf("material difference exceeds RGB MAE 3 or p95 8")
	}
	lip := func(im *image.RGBA) int {
		best, strongest := 0, 0
		for y := 112; y <= 139; y++ {
			d := int(im.RGBAAt(48, y).R) - int(im.RGBAAt(48, y-1).R)
			if d > strongest {
				best, strongest = y, d
			}
		}
		return best
	}
	if a, b := lip(got), lip(ref); abs(float32(a-b)) > 1 {
		t.Errorf("lit left lip y=%d, GPUI %d (1pt tolerance)", a, b)
	}
	if state != "held" {
		// At this x the top of the step is lower. Its cast shadow falls onto
		// the exposed white half of the calibrated page before the glass starts.
		patch := image.Rect(140, 122, 152, 127)
		meanRed := func(img *image.RGBA) float64 {
			var sum int
			for y := patch.Min.Y; y < patch.Max.Y; y++ {
				for x := patch.Min.X; x < patch.Max.X; x++ {
					sum += int(img.RGBAAt(x, y).R)
				}
			}
			return float64(sum) / float64(patch.Dx()*patch.Dy())
		}
		a, b := meanRed(got), meanRed(ref)
		t.Logf("shadow over white mean red %.2f, GPUI %.2f", a, b)
		if a-b > 3 || b-a > 3 {
			t.Errorf("shadow over white differs by %.2f/255 (flat-patch tolerance 3)", a-b)
		}
	}
	if state == "rest" || state == "hover" {
		top, bottom := chartExtent(got)
		wantTop, wantBottom := chartExtent(ref)
		if abs(float32(top-wantTop)) > 1 || abs(float32(bottom-wantBottom)) > 1 {
			t.Errorf("visible photo spans y=%d..%d, GPUI %d..%d (1pt tolerance)", top, bottom, wantTop, wantBottom)
		}
	}
}

func chartExtent(img *image.RGBA) (top, bottom int) {
	top, bottom = -1, -1
	for y := 44; y < 195; y++ {
		var black, white int
		for dx := range 5 {
			black += int(img.RGBAAt(56+dx, y).R)
			white += int(img.RGBAAt(142+dx, y).R)
		}
		if top == -1 && black < 5*16 {
			top = y
		}
		// The contrast still transmitted by the near-opaque bottom of the flap
		// is 6–8 code values on this chart. Upstream dither varies by about one.
		if white-black > 5*4 {
			bottom = y
		}
	}
	return top, bottom
}
