package icon

import (
	"crypto/sha256"
	"image"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

func TestGlyphCatalog(t *testing.T) {
	const size, columns = 36, 16
	const missing Name = "unregistered-icon"
	names := Names()
	if !slices.IsSorted(names) || len(names) == 0 {
		t.Fatalf("expected a sorted, populated catalog")
	}
	original := names[0]
	names[0] = missing
	if Names()[0] != original {
		t.Fatal("changing a returned slice changed the catalog")
	}
	names[0] = original
	names = append(names, missing)
	rows := (len(names) + columns - 1) / columns
	ink := s.RGB(255, 0, 0)
	view := mygo.NewTester(func() {
		mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(s.RGB(0, 0, 0))).Children(func() {
			for row := range slices.Chunk(names, columns) {
				mygo.Row().Style(s.Height(size)).Children(func() {
					for _, name := range row {
						Glyph(name, size, ink).Label(string(name))
					}
				})
			}
		})
	}, float32(columns*size), float32(rows*size))
	view.Frame()
	frame := view.Image()
	hashes := make(map[[32]byte]Name)
	shapes := make(map[Name][32]byte)
	for _, name := range names {
		bounds, ok := view.Find(string(name))
		if !ok || bounds.W != size || bounds.H != size {
			t.Fatalf("%q has incorrect bounds %+v, found %v", name, bounds, ok)
		}
		box := image.Rect(int(bounds.X), int(bounds.Y), int(bounds.X)+size, int(bounds.Y)+size)
		var mask [size * size * 3]byte
		painted := 0
		for y := range size {
			for x := range size {
				pixel := frame.RGBAAt(box.Min.X+x, box.Min.Y+y)
				if (pixel.G > 0 || pixel.B > 0) && !strings.HasPrefix(string(name), "kind-") {
					t.Fatalf("%q painted outside the requested red channel: %v", name, pixel)
				}
				i := 3 * (y*size + x)
				mask[i], mask[i+1], mask[i+2] = pixel.R, pixel.G, pixel.B
				if pixel.R != 0 || pixel.G != 0 || pixel.B != 0 {
					painted++
				}
			}
		}
		if name == missing {
			if painted != 0 {
				t.Errorf("unknown name painted %d pixels", painted)
			}
			continue
		}
		if painted == 0 {
			t.Errorf("%q rendered empty", name)
			continue
		}
		if omitted := glyphs[name].Unsupported(); len(omitted) > 0 {
			t.Errorf("%q uses unsupported features %v", name, omitted)
		}
		hash := sha256.Sum256(mask[:])
		if other, exists := hashes[hash]; exists && glyphs[name] != glyphs[other] {
			t.Errorf("%q and %q have identical pixels without a declared alias", name, other)
		}
		hashes[hash] = name
		shapes[name] = hash
	}
	t.Logf("rendered %d names with %d distinct glyphs at %d px", len(shapes), len(hashes), size)
	// These controls convey different actions. A shared fallback (including an
	// accidental alias to a real drawing) must fail even when it draws pixels.
	common := []Name{"sidebar", "folder", "folder-open", "document", "search", "plus", "more", "chevron-down", "chevron-right", "chevron-left", "grid", "list", "table", "database", "code", "board", "layout", "settings", "moon", "sun", "sliders", "grip", "check", "close", "play", "pause", "previous", "next", "copy", "bookmark", "link", "heading-1", "heading-2", "heading-3", "heading-4", "heading-5", "heading-6", "braces", "button", "todo", "quote", "callout", "list-tree", "list-ordered", "sigma", "alarm-clock", "timer", "excalidraw/group", "excalidraw/ungroup"}
	clear(hashes)
	for _, name := range common {
		hash, ok := shapes[name]
		if !ok {
			t.Errorf("required glyph %q missing", name)
			continue
		}
		if other, exists := hashes[hash]; exists {
			t.Errorf("distinct controls %q and %q share a glyph", name, other)
		}
		hashes[hash] = name
	}
}
