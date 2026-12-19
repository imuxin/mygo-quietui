package workspace

import (
	"image/color"
	"math"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
	quietref "github.com/imuxin/mygo-quietui/workspace/testdata/quiet-reference"
)

const sidebarReferenceTick = time.Second / 64

func referenceEntries() []Entry {
	return []Entry{{ID: "Alpha"}, {ID: "Beta"}, {ID: "Cedar"}}
}

func mountReferenceSidebar(t *testing.T, h *sidebarFixture, look *token.Theme, paint func(*mygo.Painter)) (*mygo.Tester, mygo.Element) {
	t.Helper()
	h.rev = mygo.NewSignal(0)
	h.clock = time.Unix(1, 0)
	h.fixed = true
	var swatch mygo.Element
	tt := mygo.NewTesterWith(func() {
		theme.Apply(look)
		mygo.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(theme.Color(look.Colors.Sidebar))).Children(func() {
			mygo.Column().Style(style.Position(style.Absolute), style.Left(8), style.Top(8), style.Width(228), style.Height(196)).Children(func() {
				sidebarWithState(
					func() []Entry { h.rev.Get(); return h.entries },
					func() SidebarProps { h.rev.Get(); return h.props },
					func(st *sidebarState) {
						h.state = st
						st.clockFn = func() time.Time { return h.clock }
					},
				)
			})
			if paint != nil {
				swatch = mygo.Box().Style(style.Position(style.Absolute), style.Left(244), style.Top(0), style.Width(16), style.Height(220)).IgnoreInput(true).Draw(func(p *mygo.Painter, _ mygo.Rect) { paint(p) })
			}
		})
	}, 270, 220, mygo.TesterOptions{Now: time.Unix(1, 0)})
	guardTester(t, tt)
	return tt, swatch
}

func sidebarReferenceValue(t *testing.T, frame quietref.Frame, key string, got float32) {
	t.Helper()
	if want := frame.Number(key); got != want {
		t.Fatalf("frame %s %s = %.9g, Quiet %.9g", frame.Text("frame"), key, got, want)
	}
}

func referenceTick(h *sidebarFixture, tt *mygo.Tester, swatch mygo.Element) {
	h.clock = h.clock.Add(sidebarReferenceTick)
	if swatch.Valid() {
		swatch.Repaint()
	}
	tt.Frame() // A 64 Hz fixed display, including the settled frames of each trace.
}

func TestQuietReferenceSidebarHoverAndSelection(t *testing.T) {
	for _, look := range preset.All() {
		t.Run(look.ID+"/hover", func(t *testing.T) {
			h := &sidebarFixture{entries: []Entry{{ID: "Group", Children: referenceEntries()}}}
			var washes [2]float32
			tt, swatch := mountReferenceSidebar(t, h, look, func(p *mygo.Painter) {
				for i, wash := range washes {
					p.Fill(mygo.Rect{X: 244, Y: float32(i * 20), W: 16, H: 16}, theme.Color(look.Colors.Foreground).Alpha(wash), 0)
				}
			})
			for n, f := range quietref.Read(t, "hover", 73) {
				washes = [2]float32{f.Number("alpha_wash"), f.Number("beta_wash")}
				switch e := f.Text("event"); e {
				case "leave":
					tt.MoveTo(mygo.Point{X: 265, Y: 210})
				case "Alpha", "Beta":
					tt.MoveTo(sidebarCenter(sidebarItem(t, tt, e).Bounds))
				}
				if n > 0 {
					referenceTick(h, tt, swatch)
				} else if swatch.Valid() {
					swatch.Repaint()
					tt.Frame()
				}
				img := tt.Image()
				for i, row := range []string{"Alpha", "Beta"} {
					key := []string{"alpha", "beta"}[i]
					fx := h.state.fx[row].hover
					sidebarReferenceValue(t, f, key, fx.p)
					sidebarReferenceValue(t, f, key+"_v", fx.v)
					y := int(sidebarCenter(sidebarItem(t, tt, row).Bounds).Y)
					if got, want := img.RGBAAt(156, y), img.RGBAAt(252, i*20+8); got != want {
						t.Fatalf("frame %d %s hover paint = %v, reference wash %v", n, row, got, want)
					}
				}
			}
		})
		t.Run(look.ID+"/selection", func(t *testing.T) {
			h := &sidebarFixture{entries: []Entry{{ID: "Group", Children: referenceEntries()}}, props: SidebarProps{Selected: "Alpha"}}
			h.props.OnSelect = func(id string) { h.props.Selected = id }
			var y, alpha float32
			tt, swatch := mountReferenceSidebar(t, h, look, func(p *mygo.Painter) {
				p.Fill(mygo.Rect{X: 244, Y: 8 + y, W: 16, H: 30}, theme.Color(look.Colors.Foreground).Alpha(alpha), 0)
			})
			for n, f := range quietref.Read(t, "selection", 81) {
				y, alpha = f.Number("y"), f.Number("alpha")
				if e := f.Text("event"); e != "" {
					if err := tt.Click(e); err != nil {
						t.Fatal(err)
					}
					tt.MoveTo(mygo.Point{X: 265, Y: 210})
				}
				if n > 0 {
					referenceTick(h, tt, swatch)
				} else {
					if swatch.Valid() {
						swatch.Repaint()
					}
					tt.Frame()
				}
				pill := h.state.pill
				sidebarReferenceValue(t, f, "y", pill.pos.rect().Y)
				sidebarReferenceValue(t, f, "vy", pill.pos.velocity[1])
				if pill.travel != (f.Number("travel") == 1) || !sidebarItem(t, tt, h.props.Selected).Selected {
					t.Fatalf("frame %d selection state %+v", n, pill)
				}
				img := tt.Image()
				for yy := 38; yy < 142; yy++ {
					if got, want := img.RGBAAt(156, yy), img.RGBAAt(252, yy); got != want {
						t.Fatalf("frame %d selection paint at y=%d = %v, reference %v", n, yy, got, want)
					}
				}
			}
		})
	}
}

func TestQuietReferenceSidebarDrawer(t *testing.T) {
	kids := append(referenceEntries(), Entry{ID: "Delta"})
	for _, look := range preset.All() {
		t.Run(look.ID, func(t *testing.T) {
			h := &sidebarFixture{entries: []Entry{{ID: "Folder", Children: kids}, {ID: "Tail"}}, props: SidebarProps{Expanded: map[string]bool{}}}
			tt, swatch := mountReferenceSidebar(t, h, look, nil)
			for n, f := range quietref.Read(t, "drawer", 46) {
				if event := f.Text("event"); event != "" {
					label := "展开 Folder"
					if event == "close" {
						label = "折叠 Folder"
					}
					if err := tt.Click(label); err != nil {
						t.Fatal(err)
					}
				}
				if n > 0 {
					referenceTick(h, tt, swatch)
				}
				s := h.state
				d := s.drawers["Folder"]
				if (d != nil) != (f.Number("moving") == 1) || sidebarItem(t, tt, "Folder").Expanded != (f.Number("open") == 1) {
					t.Fatalf("frame %d disclosure or drawer state differs: %+v", n, d)
				}
				if d != nil {
					sidebarReferenceValue(t, f, "h", d.h)
					sidebarReferenceValue(t, f, "from", d.from)
					sidebarReferenceValue(t, f, "duration", d.duration)
				}
				if got, want := sidebarItem(t, tt, "Tail").Bounds.Y, s.bounds.Y+f.Number("below"); got != want {
					t.Fatalf("frame %d sibling top %g, Quiet %g", n, got, want)
				}
				for i, kid := range kids {
					var r *sidebarRow
					if at, ok := s.index[kid.ID]; ok {
						r = &s.rows[at]
					} else if at := slices.IndexFunc(s.closing, func(face sidebarRow) bool { return face.entry.ID == kid.ID }); at >= 0 {
						r = &s.closing[at]
					}
					suffix := strconv.Itoa(i)
					if r == nil {
						if f.Number("alpha"+suffix) != 0 {
							t.Fatalf("frame %d missing visible child %s", n, kid.ID)
						}
						continue
					}
					sidebarReferenceValue(t, f, "alpha"+suffix, r.reveal)
					sidebarReferenceValue(t, f, "face"+suffix, r.faceBox().Y)
					if d != nil && (!r.clipped || r.lo != 31 || r.hi != 31+f.Number("h")) {
						t.Fatalf("frame %d child %s clipped to %v..%v", n, kid.ID, r.lo, r.hi)
					}
				}
			}
		})
	}
}

func TestQuietReferenceSidebarPins(t *testing.T) {
	for _, look := range preset.All() {
		t.Run(look.ID, func(t *testing.T) {
			h := &sidebarFixture{entries: referenceEntries()}
			moves := 0
			h.props.OnMove = func(id, parent, before string) bool {
				if id != "Alpha" || parent != "" || before != "" {
					t.Fatalf("wrong pin move %q %q %q", id, parent, before)
				}
				h.entries = []Entry{h.entries[1], h.entries[2], h.entries[0]}
				moves++
				return true
			}
			tt, swatch := mountReferenceSidebar(t, h, look, nil)
			start := sidebarCenter(sidebarItem(t, tt, "Alpha").Bounds)
			h.clock = h.clock.Add(250 * time.Millisecond)
			tt.Frame()
			tt.Press(start, 0)
			for n, f := range quietref.Read(t, "pins", 62) {
				switch f.Text("event") {
				case "past-c":
					tt.MoveTo(mygo.Point{X: start.X + 45, Y: start.Y + 70})
				case "past-b":
					tt.MoveTo(mygo.Point{X: start.X - 25, Y: start.Y + 35})
				case "drop":
					tt.Release(mygo.Point{X: start.X + 45, Y: start.Y + 70})
				}
				if n > 1 {
					referenceTick(h, tt, swatch)
				}
				s := h.state
				d := s.lifted()
				if d != nil {
					if !d.flat || d.slot != int(f.Number("slot")) {
						t.Fatalf("frame %d pin slot %d", n, d.slot)
					}
					sidebarReferenceValue(t, f, "lift", d.lift.p)
					sidebarReferenceValue(t, f, "lift_v", d.lift.v)
					ghost := s.ghost()
					sidebarReferenceValue(t, f, "ghost_x", ghost.X)
					sidebarReferenceValue(t, f, "ghost_y", ghost.Y)
					sidebarReferenceValue(t, f, "ghost_w", ghost.W)
				} else if f.Number("lift") != 0 {
					t.Fatalf("frame %d lost held pin", n)
				}
				for i, row := range []string{"Alpha", "Beta", "Cedar"} {
					if d != nil && d.id == row {
						continue
					}
					key := []string{"a", "b", "c"}[i]
					sidebarReferenceValue(t, f, key+"_v", s.fx[row].pos.velocity[1])
					sidebarReferenceValue(t, f, key+"_y", s.rows[s.index[row]].box.Y)
					want := max(s.viewport.Y, s.bounds.Y+f.Number(key+"_y"))
					if got := sidebarItem(t, tt, row).Bounds.Y; got != want {
						t.Fatalf("frame %d pin %s accessible top %.9g, clipped Quiet top %.9g", n, row, got, want)
					}
				}
			}
			if moves != 1 {
				t.Fatalf("pin reorder committed %d times", moves)
			}
		})
	}
}

func TestQuietReferenceSidebarGPUIPaint(t *testing.T) {
	bands := quietref.Read(t, "paint", 6)
	for _, look := range preset.All() {
		t.Run(look.ID, func(t *testing.T) {
			h := &sidebarFixture{entries: []Entry{{ID: "Reference", Children: referenceEntries()}}, props: SidebarProps{Selected: "Alpha"}}
			h.props.OnSelect = func(id string) { h.props.Selected = id }
			tt, _ := mountReferenceSidebar(t, h, look, nil)
			var scale int
			name := "light"
			if look.Mode == token.Dark {
				name = "dark"
			}
			for _, band := range bands {
				if band.Text("theme") == name {
					scale = int(band.Number("device_scale"))
				}
			}
			tt.SetScale(float32(scale))
			b := sidebarItem(t, tt, "Alpha").Bounds
			x := int(math.Round(float64(b.X+134) * float64(scale)))
			top := int(math.Round(float64(b.Y) * float64(scale)))
			strip := func() []color.RGBA {
				img := tt.Image()
				var col []color.RGBA
				for dy := -2 * scale; dy < 95*scale; dy++ {
					col = append(col, img.RGBAAt(x, top+dy))
				}
				return col
			}
			base := strip()
			for _, state := range []string{"hover", "cedar"} {
				if state == "hover" {
					tt.MoveTo(sidebarCenter(sidebarItem(t, tt, "Beta").Bounds))
				} else {
					if err := tt.Click("Cedar"); err != nil {
						t.Fatal(err)
					}
					tt.MoveTo(mygo.Point{X: 265, Y: 210})
				}
				h.step(tt, sidebarReferenceTick, 64)
				for i, pixel := range strip() {
					dy := i - 2*scale
					want := slices.ContainsFunc(bands, func(f quietref.Frame) bool {
						return f.Text("theme") == name && f.Text("frame") == state && dy >= int(f.Number("first_pixel")) && dy < int(f.Number("past_pixel"))
					})
					if (pixel != base[i]) != want {
						t.Fatalf("%s relative device row %d changed=%t, GPUI %t", state, dy, pixel != base[i], want)
					}
				}
			}
		})
	}
}
