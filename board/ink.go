package board

import (
	"math"
	"slices"

	mygo "github.com/egoist/mygo/ui"
)

// Pen describes authored geometry independently of the current tool and palette.
// The zero value uses Quiet's variable stroke with simulated pressure. Explicit
// Streamline=0 and Roughness=0 are represented by Raw and Precise respectively.
type Pen struct {
	Width, Streamline, Roughness   float32
	Style, FillStyle               string
	Constant, Raw, Precise, Square bool
}

func (p Pen) width() float32 {
	if p.Width > 0 {
		return min(128, p.Width)
	}
	return 2
}
func (p Pen) smoothing() float32 {
	if p.Raw {
		return 0
	}
	if p.Streamline > 0 {
		return min(1, p.Streamline)
	}
	return .5
}
func (p Pen) rough() float32 {
	if p.Precise {
		return 0
	}
	if p.Roughness > 0 {
		return min(4, p.Roughness)
	}
	return 1
}
func (p Pen) radius() float32 {
	if p.Constant {
		return p.width() * 1.4
	}
	return p.width() * 4.25
}
func (p Pen) dash(path *mygo.Path, lod float32) *mygo.Path {
	w := p.width() * lod
	switch p.Style {
	case "dashed":
		path.Dash(0, 8*lod, 8*lod+w)
	case "dotted":
		path.Dash(0, 0, 4*lod+w)
	}
	return path
}
func rotated(v mygo.Point, rad float64) mygo.Point {
	sn, cs := math.Sincos(rad)
	return point(v.X*float32(cs)-v.Y*float32(sn), v.X*float32(sn)+v.Y*float32(cs))
}
func rotateAt(v, c mygo.Point, rad float32) mygo.Point {
	if rad == 0 {
		return v
	}
	return add(c, rotated(sub(v, c), float64(rad)))
}
func rotatedRect(r mygo.Rect, angle float32) mygo.Rect {
	if angle == 0 {
		return r
	}
	sn, cs := math.Sincos(float64(angle))
	c := center(r)
	w, h := abs(r.W*float32(cs))+abs(r.H*float32(sn)), abs(r.W*float32(sn))+abs(r.H*float32(cs))
	return mygo.Rect{X: c.X - w/2, Y: c.Y - h/2, W: w, H: h}
}

// The stroke model follows Quiet's board/freehand.rs (perfect-freehand 1.2,
// Steve Ruiz, MIT; see LICENSE-ink). Work in world units so zoom and device
// scale cannot alter pressure or the path of a finished stroke.
type inkSample struct {
	at, dir                    mygo.Point
	pressure, distance, travel float32
}

func inkSamples(points []mygo.Point, pressures []float32, pen Pen, size float32) []inkSample {
	if len(points) == 0 {
		return nil
	}
	weight := func(i int, fallback float32) float32 {
		if i < len(pressures) && pressures[i] >= 0 {
			return min(1, pressures[i])
		}
		return fallback
	}
	out := make([]inkSample, 1, len(points))
	out[0] = inkSample{at: points[0], pressure: weight(0, .25)}
	var travel float32
	for i := 1; i < len(points); i++ {
		prev := out[len(out)-1].at
		pt := points[i]
		if i < len(points)-1 {
			pt = add(prev, mul(sub(pt, prev), 1-.85*pen.smoothing()))
		}
		delta := sub(prev, pt)
		dist := length(delta)
		if dist == 0 {
			continue
		}
		travel += dist
		if i < len(points)-1 && travel < size {
			continue
		}
		out = append(out, inkSample{pt, mul(delta, 1/dist), weight(i, .5), dist, travel})
	}
	if len(out) > 1 {
		out[0].dir = out[1].dir
	}
	return out
}
func inkOutline(vertices []mygo.Point, e Shape, lod float32) *mygo.Path {
	size := e.Pen.width() * 4.25
	if e.Pen.Constant {
		size = e.Pen.radius() * 2
	}
	pts := inkSamples(vertices, e.Pressures, e.Pen, size)
	path := new(mygo.Path)
	if len(pts) == 0 {
		return path
	}
	pressure := func(prev float32, sample inkSample) float32 {
		if len(e.Pressures) > 0 {
			return sample.pressure
		}
		v := min(1, sample.distance/size)
		return prev + (1-v-prev)*v*.275
	}
	radius := func(p float32) float32 {
		if e.Pen.Constant {
			return size / 2
		}
		return size * float32(math.Sin(float64(.2+.6*p)*math.Pi/2))
	}
	last := pts[len(pts)-1]
	prev := pts[0].pressure
	for _, s := range pts[:min(len(pts), 10)] {
		prev = (prev + pressure(prev, s)) / 2
	}
	rotateArc := func(dst []mygo.Point, at, offset mygo.Point, angle float64, n int) []mygo.Point {
		for i := 1; i <= n; i++ {
			dst = append(dst, add(at, rotated(offset, angle*float64(i)/float64(n))))
		}
		return dst
	}
	dot := func(a, b mygo.Point) float32 { return a.X*b.X + a.Y*b.Y }
	side := func(v mygo.Point, r float32) mygo.Point { return point(v.Y*r, -v.X*r) }
	left, right := make([]mygo.Point, 0, len(pts)+32), make([]mygo.Point, 0, len(pts)+32)
	prevDir := pts[0].dir
	for i, s := range pts {
		if i+1 < len(pts) && last.travel-s.travel < 3 {
			continue
		}
		p := pressure(prev, s)
		r := radius(p)
		if len(pts) == 1 || len(left) == 0 && i == len(pts)-1 {
			left = rotateArc(left, pts[0].at, point(r, 0), 2*math.Pi, 26)
			break
		}
		if i == len(pts)-1 {
			offset := side(s.dir, r)
			left = append(left, sub(s.at, offset))
			left = rotateArc(left, s.at, mul(offset, -1), math.Pi, 16)
			break
		}
		next := pts[i+1].dir
		cos := dot(s.dir, next)
		if cos < 0 {
			offset := side(prevDir, r)
			left = rotateArc(left, s.at, mul(offset, -1), math.Pi, 13)
			right = rotateArc(right, s.at, offset, -math.Pi, 13)
		} else {
			normal := side(add(next, mul(sub(s.dir, next), cos)), r)
			l, rr := sub(s.at, normal), add(s.at, normal)
			if i <= 1 || length(sub(l, left[len(left)-1])) > size*.5 {
				left = append(left, l)
			}
			if i <= 1 || length(sub(rr, right[len(right)-1])) > size*.5 {
				right = append(right, rr)
			}
		}
		prev, prevDir = p, s.dir
	}
	if len(right) > 0 {
		slices.Reverse(right)
		left = append(left, right...)
		left = rotateArc(left, pts[0].at, sub(right[len(right)-1], pts[0].at), math.Pi, 13)
	}
	mid := mul(add(left[0], left[len(left)-1]), lod/2)
	path.MoveTo(mid.X, mid.Y)
	for i, a := range left {
		b := mul(add(a, left[(i+1)%len(left)]), lod/2)
		path.QuadTo(a.X*lod, a.Y*lod, b.X, b.Y)
	}
	return path.Close()
}
