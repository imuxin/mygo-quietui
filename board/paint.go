package board

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/token"
)

const boardFont = "Excalifont, Xiaolai, Kaiti SC, KaiTi, Chalkboard SE, sans-serif"

func labelSize(e Shape) float32 {
	if e.FontSize > 0 {
		return e.FontSize
	}
	if e.Kind == Frame {
		return 15
	}
	return 20
}

func shapeLabelEntry(e Shape) labelCache {
	align := s.Center
	if e.Kind == Text || e.Kind == Frame {
		align = s.Start
	}
	attrs := s.Of(s.Font(boardFont), s.FontSize(labelSize(e)), s.LineHeight(1.25))
	layout := mygo.ShapeRichTextWith([]mygo.Span{{Text: e.Text}}, attrs, mygo.TextShape{
		Width: max(1, e.Box.W-12),
		Align: align,
	})
	return labelCache{
		text: e.Text, width: e.Box.W, size: labelSize(e), kind: e.Kind,
		height: layout.Height,
		draw: func(p *mygo.Painter, x, y float32, ink s.Color) {
			p.Text(layout, x, y, ink)
		},
	}
}

func shapeLabelHeight(e Shape) float32 {
	return shapeLabelEntry(e).height
}

// Preserve native wide colors when the skin displays the author's original ink.
func sceneColor(c s.Color, filter token.SceneFilter) s.Color {
	if filter == (token.SceneFilter{}) || c.A == 0 {
		return c
	}
	r, g, b := filter.RGB(c.R, c.G, c.B)
	if c.A == 255 {
		return s.RGB(r, g, b)
	}
	return s.RGBA(r, g, b, float32(c.A)/255)
}

func sameColor(a, b s.Color) bool {
	if a.A == 0 && b.A == 0 {
		return true
	}
	return a == b
}

func inkColor(c s.Color) s.Color {
	if c.A != 0 {
		return c
	}
	return s.RGB(30, 30, 30)
}

func fillColor(e Shape) s.Color {
	if e.Kind == Sticky && e.Fill.A == 0 {
		return s.RGB(255, 223, 107)
	}
	if e.Fill.A == 0 {
		return s.Transparent
	}
	return e.Fill
}

type labelCache struct {
	text        string
	width, size float32
	kind        Kind
	height      float32
	draw        func(p *mygo.Painter, x, y float32, ink s.Color)
}

type drawing struct{ labels map[string]labelCache }

// Thumbnail returns a native drawing of the current committed scene, cropped
// to bounds and centered with the four-point inset from Quiet's folder cards.
// Keep the returned function with the card on the UI thread to reuse its text
// layouts. The paper provides the background. Images resolve through image.
func (st *State) Thumbnail(image func(string) *mygo.Bitmap) func(*mygo.Painter, mygo.Rect, *token.Theme) {
	var painter drawing
	return func(p *mygo.Painter, bounds mygo.Rect, look *token.Theme) {
		if st != nil && look != nil {
			painter.fit(p, bounds, st.scene, 4, look.BoardFilter, image)
		}
	}
}

func (d *drawing) fit(p *mygo.Painter, r mygo.Rect, scene Scene, pad float32, filter token.SceneFilter, image func(string) *mygo.Bitmap) {
	view := fitted(scene, point(r.W, r.H), pad, pad)
	d.paint(p, r, scene, view, filter, image, "", "", s.Transparent)
}

func (d *drawing) label(e Shape) labelCache {
	cached := d.labels[e.ID]
	if cached.draw != nil && cached.text == e.Text && cached.width == e.Box.W && cached.size == labelSize(e) && cached.kind == e.Kind {
		return cached
	}
	if d.labels == nil {
		d.labels = make(map[string]labelCache)
	}
	entry := shapeLabelEntry(e)
	d.labels[e.ID] = entry
	return entry
}

func pathLOD(scale float32) float32 {
	if scale <= .5 {
		return .25
	}
	return 1
}

func (d *drawing) paint(p *mygo.Painter, r mygo.Rect, scene Scene, view camera, filter token.SceneFilter, image func(string) *mygo.Bitmap, selected, editing string, selection s.Color) {
	origin := add(point(r.X, r.Y), view.local(mygo.Point{}))
	transform := mygo.Scaling(view.scale, view.scale).Then(mygo.Translation(origin.X, origin.Y))
	lod := pathLOD(view.scale)
	p.Clip(r, 0, func() {
		p.Transform(transform, func() {
			// Frames are backplates even when the source file lists them last.
			for _, e := range scene {
				if e.Kind == Frame {
					d.shape(p, scene, e, filter, image, editing, lod)
				}
			}
			for _, e := range scene {
				if e.Kind != Frame {
					d.shape(p, scene, e, filter, image, editing, lod)
				}
			}
			if i := scene.index(selected); i >= 0 && selected != editing {
				box := pad(scene.bounds(scene[i]), 4/view.scale)
				p.Border(box, selection, 1/view.scale, 0)
				for _, x := range []float32{box.X, box.X + box.W} {
					for _, y := range []float32{box.Y, box.Y + box.H} {
						h := pad(mygo.Rect{X: x, Y: y}, 3/view.scale)
						p.Fill(h, sceneColor(s.RGB(255, 255, 255), filter), 1/view.scale)
						p.Border(h, selection, 1/view.scale, 1/view.scale)
					}
				}
			}
		})
	})
	if len(d.labels) > len(scene)+8 {
		for id := range d.labels {
			if scene.index(id) < 0 {
				delete(d.labels, id)
			}
		}
	}
}

func (d *drawing) shape(p *mygo.Painter, scene Scene, e Shape, filter token.SceneFilter, image func(string) *mygo.Bitmap, editing string, lod float32) {
	ink := sceneColor(inkColor(e.Stroke), filter)
	fill := sceneColor(fillColor(e), filter)
	r := e.Box
	withLOD := func(fn func()) {
		if lod == 1 {
			fn()
			return
		}
		p.Transform(mygo.Scaling(1/lod, 1/lod), fn)
	}
	switch e.Kind {
	case Rectangle, Diamond, Ellipse, Sticky:
		withLOD(func() {
			path := outline(e, 0, lod)
			if e.Kind == Sticky {
				p.Transform(mygo.Translation(2*lod, 3*lod), func() { p.FillPath(path, s.RGBA(0, 0, 0, .14)) })
			}
			if fill.A != 0 {
				p.FillPath(path, fill)
			}
			if e.Kind == Sticky {
				p.StrokePath(path, .55*lod, s.RGBA(0, 0, 0, .14))
			} else {
				p.StrokePath(path, 1.65*lod, ink)
				p.StrokePath(outline(e, 1, lod), .95*lod, ink.Alpha(.8))
			}
		})
	case Frame:
		p.Border(r, ink.Alpha(.48), 1.5, 8)
	case Image:
		var photo *mygo.Bitmap
		if image != nil {
			photo = image(e.ImageKey)
		}
		if photo != nil {
			p.Image(photo, r, mygo.Contain)
		} else {
			p.Fill(r, ink.Alpha(.045), 4)
			p.StrokeDashed(r, ink.Alpha(.4), 4, 1)
			l := p.ShapeText("图像未载入", s.FontSize(13), max(1, r.W-12))
			p.Text(l, r.X+6, r.Y+6, ink)
		}
		return
	case Arrow, Line, Freehand:
		v := scene.vertices(e)
		withLOD(func() {
			line := new(mygo.Path).MoveTo(v[0].X*lod, v[0].Y*lod)
			if len(v) == 1 {
				line.LineTo((v[0].X+.25)*lod, v[0].Y*lod)
			}
			for i := 1; i < len(v); i++ {
				prev, curr := v[i-1], v[i]
				if e.Kind == Freehand && i < len(v)-1 {
					mid := mul(add(curr, v[i+1]), .5)
					line.QuadTo(curr.X*lod, curr.Y*lod, mid.X*lod, mid.Y*lod)
				} else if e.Kind != Freehand {
					mid := mul(add(prev, curr), .5)
					delta := sub(curr, prev)
					bend := min(.013, 1.8/max(1, length(delta)))
					line.QuadTo((mid.X-delta.Y*bend)*lod, (mid.Y+delta.X*bend)*lod, curr.X*lod, curr.Y*lod)
				} else {
					line.LineTo(curr.X*lod, curr.Y*lod)
				}
			}
			p.StrokePath(line, 2.1*lod, ink)
			if e.Kind == Arrow && len(v) > 1 {
				arrowhead(p, v[len(v)-2], v[len(v)-1], ink, lod)
			}
		})
		if e.Kind == Arrow && e.Text != "" {
			mid := mul(add(v[0], v[len(v)-1]), .5)
			r = mygo.Rect{X: mid.X - 65, Y: mid.Y - 34, W: 130, H: 32}
		}
	}
	if e.Text == "" || e.ID == editing {
		return
	}
	e.Box = r
	lbl := d.label(e)
	h := lbl.height
	x, y := r.X+6, r.Y+(r.H-h)/2
	switch e.Kind {
	case Text:
		y = r.Y + 3
	case Frame:
		x, y = r.X, r.Y-h-3
	}
	lbl.draw(p, x, y, ink)
}

func arrowhead(p *mygo.Painter, start, end mygo.Point, ink s.Color, lod float32) {
	d := sub(end, start)
	span := length(d)
	if span < .1 {
		return
	}
	d = mul(d, min(float32(17), span*.35)/span)
	left := point(end.X-d.X+.48*d.Y, end.Y-d.Y-.48*d.X)
	right := point(end.X-d.X-.48*d.Y, end.Y-d.Y+.48*d.X)
	path := new(mygo.Path).MoveTo(left.X*lod, left.Y*lod).LineTo(end.X*lod, end.Y*lod).LineTo(right.X*lod, right.Y*lod)
	p.StrokePath(path, 2.1*lod, ink)
}

// A rough stroke uses the shape's ID for its small deviations. They stay
// fixed under pan, zoom and undo. Corners round into slightly bowed sides.
func outline(e Shape, pass uint32, lod float32) *mygo.Path {
	r := mygo.Rect{X: e.Box.X * lod, Y: e.Box.Y * lod, W: e.Box.W * lod, H: e.Box.H * lod}
	seed := uint32(2166136261)
	for i := 0; i < len(e.ID); i++ {
		seed = (seed ^ uint32(e.ID[i])) * 16777619
	}
	seed += pass * 7919
	jitter := func(amplitude float32) float32 {
		seed = seed*1664525 + 1013904223
		return (float32(seed>>16)/32768 - 1) * amplitude
	}
	amp := min(float32(1.6)*lod, min(r.W, r.H)*.017)
	path := new(mygo.Path)
	if e.Kind == Ellipse {
		cx, cy := r.X+r.W/2+jitter(amp), r.Y+r.H/2+jitter(amp)
		rx, ry := max(1*lod, r.W/2+jitter(amp)), max(1*lod, r.H/2+jitter(amp))
		const k = .552285
		return path.MoveTo(cx+rx, cy).CubeTo(cx+rx, cy+k*ry+jitter(amp), cx+k*rx, cy+ry, cx, cy+ry).
			CubeTo(cx-k*rx, cy+ry, cx-rx, cy+k*ry, cx-rx, cy).CubeTo(cx-rx, cy-k*ry, cx-k*rx, cy-ry, cx, cy-ry).
			CubeTo(cx+k*rx, cy-ry, cx+rx, cy-k*ry, cx+rx, cy).Close()
	}
	corners := [4]mygo.Point{point(r.X, r.Y), point(r.X+r.W, r.Y), point(r.X+r.W, r.Y+r.H), point(r.X, r.Y+r.H)}
	radius := min(float32(12)*lod, min(r.W, r.H)*.12)
	if e.Kind == Diamond {
		m := center(r)
		corners = [4]mygo.Point{point(m.X, r.Y), point(r.X+r.W, m.Y), point(m.X, r.Y+r.H), point(r.X, m.Y)}
		radius *= .55
	} else if e.Kind == Sticky {
		radius = min(float32(16)*lod, min(r.W, r.H)*.04)
	}
	for i := range corners {
		corners[i] = add(corners[i], point(jitter(amp), jitter(amp)))
	}
	toward := func(a, b mygo.Point) mygo.Point {
		d := sub(b, a)
		return add(a, mul(d, min(.5, radius/max(.01, length(d)))))
	}
	prev := toward(corners[0], corners[1])
	path.MoveTo(prev.X, prev.Y)
	for i := 1; i <= 4; i++ {
		corner := corners[i%4]
		a, b := toward(corner, corners[(i+3)%4]), toward(corner, corners[(i+1)%4])
		mid := mul(add(prev, a), .5)
		path.QuadTo(mid.X+jitter(amp), mid.Y+jitter(amp), a.X, a.Y).QuadTo(corner.X, corner.Y, b.X, b.Y)
		prev = b
	}
	return path.Close()
}
