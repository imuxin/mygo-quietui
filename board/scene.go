// Package board provides Quiet's document whiteboard block and its native editor.
package board

import (
	"math"
	"slices"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
)

// Kind identifies the geometry stored in a document.
type Kind string

const (
	Rectangle Kind = "rectangle"
	Diamond   Kind = "diamond"
	Ellipse   Kind = "ellipse"
	Arrow     Kind = "arrow"
	Line      Kind = "line"
	Freehand  Kind = "freedraw"
	Text      Kind = "text"
	Sticky    Kind = "stickynote"
	Frame     Kind = "frame"
	Image     Kind = "image"
)

// Shape is in scene coordinates. Points are relative to Box.X/Y. Arrow endpoints
// can reference other shapes by ID. A frame carries its FrameID children when moved.
// Fill and Stroke store light-mode document colors. A zero Stroke uses Quiet's
// default ink. ImageKey is a document asset reference resolved by Props.Image.
type Shape struct {
	Pen               Pen       `json:",omitzero"`
	Angle             float32   `json:",omitempty"` // radians around the shape center
	Pressures         []float32 `json:",omitempty"` // empty for simulated pressure
	ID                string
	Kind              Kind
	Box               mygo.Rect
	Points            []mygo.Point `json:",omitempty"`
	Text              string       `json:",omitempty"`
	FontSize          float32      `json:",omitempty"`
	Stroke, Fill      s.Color
	Start, End        string `json:",omitempty"`
	FrameID, ImageKey string `json:",omitempty"`
}

// Scene lists shapes in stacking order, back to front. Frames paint behind their contents.
type Scene []Shape

func (s Scene) clone() Scene {
	out := slices.Clone(s)
	for i := range out {
		out[i].Points = slices.Clone(out[i].Points)
		out[i].Pressures = slices.Clone(out[i].Pressures)
	}
	return out
}

func (s Scene) index(id string) int {
	if id != "" {
		for i := range s {
			if s[i].ID == id {
				return i
			}
		}
	}
	return -1
}

func point(x, y float32) mygo.Point          { return mygo.Point{X: x, Y: y} }
func add(a, b mygo.Point) mygo.Point         { return point(a.X+b.X, a.Y+b.Y) }
func sub(a, b mygo.Point) mygo.Point         { return point(a.X-b.X, a.Y-b.Y) }
func mul(a mygo.Point, k float32) mygo.Point { return point(a.X*k, a.Y*k) }
func length(p mygo.Point) float32            { return float32(math.Hypot(float64(p.X), float64(p.Y))) }
func center(r mygo.Rect) mygo.Point          { return point(r.X+r.W/2, r.Y+r.H/2) }
func rect(a, b mygo.Point) mygo.Rect {
	return mygo.Rect{X: min(a.X, b.X), Y: min(a.Y, b.Y), W: max(a.X-b.X, b.X-a.X), H: max(a.Y-b.Y, b.Y-a.Y)}
}
func pad(r mygo.Rect, d float32) mygo.Rect {
	return mygo.Rect{X: r.X - d, Y: r.Y - d, W: r.W + 2*d, H: r.H + 2*d}
}
func contains(r mygo.Rect, p mygo.Point) bool {
	return p.X >= r.X && p.Y >= r.Y && p.X <= r.X+r.W && p.Y <= r.Y+r.H
}
func union(a, b mygo.Rect) mygo.Rect {
	return rect(point(min(a.X, b.X), min(a.Y, b.Y)), point(max(a.X+a.W, b.X+b.W), max(a.Y+a.H, b.Y+b.H)))
}

func (k Kind) linear() bool { return k == Line || k == Arrow || k == Freehand }
func (k Kind) bindable() bool {
	return k == Rectangle || k == Diamond || k == Ellipse || k == Sticky || k == Image
}
func (k Kind) labelable() bool {
	return k == Rectangle || k == Diamond || k == Ellipse || k == Sticky || k == Text || k == Frame || k == Arrow
}

// dock intersects the ray from the container's center to toward with the
// actual outline, leaving the little breathing space in Quiet's connectors.
func (e Shape) dock(toward mygo.Point) mygo.Point {
	c := center(e.Box)
	d := sub(rotateAt(toward, c, -e.Angle), c)
	if d == (mygo.Point{}) {
		d.X = 1
	}
	x := float32(math.Abs(float64(d.X))) / max(e.Box.W/2, 1)
	y := float32(math.Abs(float64(d.Y))) / max(e.Box.H/2, 1)
	t := max(x, y)
	switch e.Kind {
	case Diamond:
		t = x + y
	case Ellipse:
		t = length(point(x, y))
	}
	return rotateAt(add(c, mul(d, 1/t+4/length(d))), c, e.Angle)
}

func (s Scene) vertices(e Shape) []mygo.Point {
	base := point(e.Box.X, e.Box.Y)
	points := make([]mygo.Point, len(e.Points))
	for i, p := range e.Points {
		points[i] = rotateAt(add(base, p), center(e.Box), e.Angle)
	}
	if len(points) == 0 {
		points = []mygo.Point{base, add(base, point(e.Box.W, e.Box.H))}
	}
	if e.Kind != Arrow || len(points) < 2 {
		return points
	}
	last := len(points) - 1
	start, end := s.index(e.Start), s.index(e.End)
	if start >= 0 && end >= 0 && last == 1 {
		points[0] = s[start].dock(center(s[end].Box))
		points[last] = s[end].dock(center(s[start].Box))
	} else {
		if start >= 0 {
			points[0] = s[start].dock(points[1])
		}
		if end >= 0 {
			points[last] = s[end].dock(points[last-1])
		}
	}
	return points
}

func (s Scene) bounds(e Shape) mygo.Rect {
	if !e.Kind.linear() {
		return rotatedRect(e.Box, e.Angle)
	}
	v := s.vertices(e)
	r := rect(v[0], v[0])
	for _, p := range v[1:] {
		r = union(r, rect(p, p))
	}
	if e.Kind == Freehand {
		return pad(r, e.Pen.radius())
	}
	return r
}

func (s Scene) extent() mygo.Rect {
	if len(s) == 0 {
		return mygo.Rect{}
	}
	var r mygo.Rect
	for i, e := range s {
		b := s.bounds(e)
		if e.Kind == Frame && e.Text != "" {
			b.Y -= 22
			b.H += 22
		}
		if i == 0 {
			r = b
		} else {
			r = union(r, b)
		}
	}
	return r
}

func segmentDistance(p, a, b mygo.Point) float32 {
	d := sub(b, a)
	t := float32(0)
	if dd := d.X*d.X + d.Y*d.Y; dd > 0 {
		o := sub(p, a)
		t = min(1, max(0, (o.X*d.X+o.Y*d.Y)/dd))
	}
	return length(sub(p, add(a, mul(d, t))))
}

func (s Scene) hit(p mygo.Point, tolerance float32, bindOnly bool) int {
	frame := -1
	for i := len(s) - 1; i >= 0; i-- {
		e := s[i]
		if bindOnly && !e.Kind.bindable() {
			continue
		}
		if e.Kind == Frame {
			r := pad(e.Box, tolerance)
			r.Y -= 22
			r.H += 22
			if frame < 0 && contains(r, p) && !contains(pad(e.Box, -tolerance), p) {
				frame = i
			}
			continue
		}
		if e.Kind.linear() {
			v := s.vertices(e)
			reach := tolerance + e.Pen.width()/2
			if e.Kind == Freehand {
				reach = tolerance + e.Pen.radius()
			}
			for j, b := range v {
				if segmentDistance(p, v[max(0, j-1)], b) <= reach {
					return i
				}
			}
			continue
		}
		r := pad(e.Box, tolerance)
		local := rotateAt(p, center(e.Box), -e.Angle)
		if !contains(r, local) {
			continue
		}
		v := sub(local, center(r))
		x, y := v.X/max(1, r.W/2), v.Y/max(1, r.H/2)
		if e.Kind == Ellipse && x*x+y*y > 1 {
			continue
		}
		if e.Kind == Diamond && math.Abs(float64(x))+math.Abs(float64(y)) > 1 {
			continue
		}
		return i
	}
	return frame
}

// Moving or deleting a bound arrow endpoint should keep the other visible
// geometry. Freeze its current world points before removing its bindings.
func (s Scene) unbind(e *Shape) {
	v := s.vertices(*e)
	for i, p := range v {
		v[i] = sub(p, point(e.Box.X, e.Box.Y))
	}
	e.Points, e.Start, e.End, e.Angle = v, "", "", 0
}

func (s Scene) moved(i int, delta mygo.Point) Scene {
	out := slices.Clone(s)
	if out[i].Kind == Arrow && (out[i].Start != "" || out[i].End != "") {
		s.unbind(&out[i])
	}
	for j := range out {
		if j == i || (out[i].Kind == Frame && out[j].FrameID == out[i].ID) {
			out[j].Box.X += delta.X
			out[j].Box.Y += delta.Y
		}
	}
	return out
}

func (s Scene) assignFrame(i int) {
	e := &s[i]
	if e.Kind == Frame {
		for j := range s {
			if s[j].Kind != Frame && s[j].FrameID == "" && contains(e.Box, center(s.bounds(s[j]))) {
				s[j].FrameID = e.ID
			}
		}
		return
	}
	e.FrameID = ""
	p := center(s.bounds(*e))
	for j := len(s) - 1; j >= 0; j-- {
		if s[j].Kind == Frame && contains(s[j].Box, p) {
			e.FrameID = s[j].ID
			return
		}
	}
}

func (s Scene) without(index int) Scene {
	out := make(Scene, 0, len(s)-1)
	id := s[index].ID
	for i, e := range s {
		if i == index {
			continue
		}
		if e.FrameID == id {
			e.FrameID = ""
		}
		if e.Start == id || e.End == id {
			start, end := e.Start, e.End
			s.unbind(&e)
			if start != id {
				e.Start = start
			}
			if end != id {
				e.End = end
			}
		}
		out = append(out, e)
	}
	return out
}
