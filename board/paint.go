package board

import (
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

func shapeLabel(e Shape) *mygo.TextLayout {
	align := mygo.Center
	if e.Kind == Text || e.Kind == Frame {
		align = mygo.Start
	}
	return mygo.ShapeRichTextWith([]mygo.Span{{Text: e.Text}}, mygo.Font{Family: boardFont, Size: labelSize(e), LineHeight: 1.25}, mygo.TextShape{Width: max(1, e.Box.W-12), Align: align})
}

// Preserve native wide colors when the skin displays the author's original ink.
func sceneColor(c mygo.Color, filter token.SceneFilter) mygo.Color {
	if filter == (token.SceneFilter{}) || c.A == 0 {
		return c
	}
	r, g, b := filter.RGB(c.R, c.G, c.B)
	return mygo.Color{R: r, G: g, B: b, A: c.A}
}

func inkColor(c mygo.Color) mygo.Color {
	if c.A != 0 {
		return c
	}
	return mygo.RGB(30, 30, 30)
}
func fillColor(e Shape) mygo.Color {
	if e.Kind == Sticky && e.Fill.A == 0 {
		return mygo.RGB(255, 223, 107)
	}
	return e.Fill
}

type labelCache struct {
	text        string
	width, size float32
	kind        Kind
	layout      *mygo.TextLayout
}

type drawing struct{ labels map[string]labelCache }

// Thumbnail returns a native drawing of the current committed scene, cropped
// to bounds and centered with the four-point inset from Quiet's folder cards.
// Keep the returned function with the card on the UI thread to reuse its text
// layouts. The paper provides the background. Images resolve through image.
func (s *State) Thumbnail(image func(string) *mygo.Bitmap) func(*mygo.Painter, mygo.Rect, *token.Theme) {
	var painter drawing
	return func(p *mygo.Painter, bounds mygo.Rect, look *token.Theme) {
		if s != nil && look != nil {
			painter.fit(p, bounds, s.scene, 4, look.BoardFilter, image)
		}
	}
}

func (d *drawing) fit(p *mygo.Painter, r mygo.Rect, scene Scene, pad float32, filter token.SceneFilter, image func(string) *mygo.Bitmap) {
	view := fitted(scene, point(r.W, r.H), pad, pad)
	d.paint(p, r, scene, view, filter, image, "", "", mygo.Transparent)
}

func (d *drawing) label(e Shape) *mygo.TextLayout {
	cached := d.labels[e.ID]
	if cached.layout != nil && cached.text == e.Text && cached.width == e.Box.W && cached.size == labelSize(e) && cached.kind == e.Kind {
		return cached.layout
	}
	if d.labels == nil {
		d.labels = make(map[string]labelCache)
	}
	layout := shapeLabel(e)
	d.labels[e.ID] = labelCache{text: e.Text, width: e.Box.W, size: labelSize(e), kind: e.Kind, layout: layout}
	return layout
}

func (d *drawing) paint(p *mygo.Painter, r mygo.Rect, scene Scene, view camera, filter token.SceneFilter, image func(string) *mygo.Bitmap, selected, editing string, selection mygo.Color) {
	origin := add(point(r.X, r.Y), view.local(mygo.Point{}))
	transform := mygo.Scaling(view.scale, view.scale).Then(mygo.Translation(origin.X, origin.Y))
	p.Clip(r, 0, func() {
		p.Transform(transform, 0, 0, func() {
			// Frames are backplates even when the source file lists them last.
			for _, e := range scene {
				if e.Kind == Frame {
					d.shape(p, scene, e, filter, image, editing)
				}
			}
			for _, e := range scene {
				if e.Kind != Frame {
					d.shape(p, scene, e, filter, image, editing)
				}
			}
			if i := scene.index(selected); i >= 0 && selected != editing {
				box := pad(scene.bounds(scene[i]), 4/view.scale)
				p.Stroke(box, selection, 0, 1/view.scale)
				for _, x := range []float32{box.X, box.X + box.W} {
					for _, y := range []float32{box.Y, box.Y + box.H} {
						h := pad(mygo.Rect{X: x, Y: y}, 3/view.scale)
						p.Fill(h, sceneColor(mygo.RGB(255, 255, 255), filter), 1/view.scale)
						p.Stroke(h, selection, 1/view.scale, 1/view.scale)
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

func (d *drawing) shape(p *mygo.Painter, scene Scene, e Shape, filter token.SceneFilter, image func(string) *mygo.Bitmap, editing string) {
	ink := sceneColor(inkColor(e.Stroke), filter)
	fill := sceneColor(fillColor(e), filter)
	r := e.Box
	switch e.Kind {
	case Rectangle, Diamond, Ellipse, Sticky:
		path := outline(e, 0)
		if e.Kind == Sticky {
			p.Transform(mygo.Translation(2, 3), 0, 0, func() { p.FillPath(path, mygo.RGBA(0, 0, 0, .14)) })
		}
		if fill.A != 0 {
			p.FillPath(path, fill)
		}
		if e.Kind == Sticky {
			p.StrokePath(path, .55, mygo.RGBA(0, 0, 0, .14))
		} else {
			p.StrokePath(path, 1.65, ink)
			p.StrokePath(outline(e, 1), .95, ink.Alpha(.8))
		}
	case Frame:
		p.Stroke(r, ink.Alpha(.48), 8, 1.5)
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
			p.Text(r.X+6, r.Y+6, "图像未载入", 13, ink)
		}
		return
	case Arrow, Line, Freehand:
		v := scene.vertices(e)
		line := new(mygo.Path).MoveTo(v[0].X, v[0].Y)
		if len(v) == 1 {
			line.LineTo(v[0].X+.25, v[0].Y)
		}
		for i := 1; i < len(v); i++ {
			prev, curr := v[i-1], v[i]
			if e.Kind == Freehand && i < len(v)-1 {
				mid := mul(add(curr, v[i+1]), .5)
				line.QuadTo(curr.X, curr.Y, mid.X, mid.Y)
			} else if e.Kind != Freehand {
				mid := mul(add(prev, curr), .5)
				delta := sub(curr, prev)
				bend := min(.013, 1.8/max(1, length(delta)))
				line.QuadTo(mid.X-delta.Y*bend, mid.Y+delta.X*bend, curr.X, curr.Y)
			} else {
				line.LineTo(curr.X, curr.Y)
			}
		}
		p.StrokePath(line, 2.1, ink)
		if e.Kind == Arrow && len(v) > 1 {
			arrowhead(p, v[len(v)-2], v[len(v)-1], ink)
		}
		if e.Kind == Arrow && e.Text != "" {
			mid := mul(add(v[0], v[len(v)-1]), .5)
			r = mygo.Rect{X: mid.X - 65, Y: mid.Y - 34, W: 130, H: 32}
		}
	}
	if e.Text == "" || e.ID == editing {
		return
	}
	e.Box = r
	layout := d.label(e)
	_, h := layout.Size()
	x, y := r.X+6, r.Y+(r.H-h)/2
	switch e.Kind {
	case Text:
		y = r.Y + 3
	case Frame:
		x, y = r.X, r.Y-h-3
	}
	p.TextLayout(layout, x, y, ink)
}

func arrowhead(p *mygo.Painter, start, end mygo.Point, ink mygo.Color) {
	d := sub(end, start)
	span := length(d)
	if span < .1 {
		return
	}
	d = mul(d, min(float32(17), span*.35)/span)
	left := point(end.X-d.X+.48*d.Y, end.Y-d.Y-.48*d.X)
	right := point(end.X-d.X-.48*d.Y, end.Y-d.Y+.48*d.X)
	path := new(mygo.Path).MoveTo(left.X, left.Y).LineTo(end.X, end.Y).LineTo(right.X, right.Y)
	p.StrokePath(path, 2.1, ink)
}

// A rough stroke uses the shape's ID for its small deviations. They stay
// fixed under pan, zoom and undo. Corners round into slightly bowed sides.
func outline(e Shape, pass uint32) *mygo.Path {
	r := e.Box
	seed := uint32(2166136261)
	for i := 0; i < len(e.ID); i++ {
		seed = (seed ^ uint32(e.ID[i])) * 16777619
	}
	seed += pass * 7919
	jitter := func(amplitude float32) float32 {
		seed = seed*1664525 + 1013904223
		return (float32(seed>>16)/32768 - 1) * amplitude
	}
	amp := min(float32(1.6), min(r.W, r.H)*.017)
	path := new(mygo.Path)
	if e.Kind == Ellipse {
		cx, cy := r.X+r.W/2+jitter(amp), r.Y+r.H/2+jitter(amp)
		rx, ry := max(1, r.W/2+jitter(amp)), max(1, r.H/2+jitter(amp))
		const k = .552285
		return path.MoveTo(cx+rx, cy).CubeTo(cx+rx, cy+k*ry+jitter(amp), cx+k*rx, cy+ry, cx, cy+ry).
			CubeTo(cx-k*rx, cy+ry, cx-rx, cy+k*ry, cx-rx, cy).CubeTo(cx-rx, cy-k*ry, cx-k*rx, cy-ry, cx, cy-ry).
			CubeTo(cx+k*rx, cy-ry, cx+rx, cy-k*ry, cx+rx, cy).Close()
	}
	corners := [4]mygo.Point{point(r.X, r.Y), point(r.X+r.W, r.Y), point(r.X+r.W, r.Y+r.H), point(r.X, r.Y+r.H)}
	radius := min(float32(12), min(r.W, r.H)*.12)
	if e.Kind == Diamond {
		m := center(r)
		corners = [4]mygo.Point{point(m.X, r.Y), point(r.X+r.W, m.Y), point(m.X, r.Y+r.H), point(r.X, m.Y)}
		radius *= .55
	} else if e.Kind == Sticky {
		radius = min(float32(16), min(r.W, r.H)*.04)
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
