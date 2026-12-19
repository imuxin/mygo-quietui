package theme

import (
	"math"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// Surface sets the original element's fill material and uniform corner radius.
// Borders, draw callbacks, children, and pointer/keyboard targets retain their
// native ordering. Children can overflow the face. Call Overflow(Clip) explicitly
// on a container whose children should be cropped. A later Material replaces this fill.
func Surface(e mygo.Element, fill s.Color, radius float32) mygo.Element {
	return e.Style(s.Radius(max(0, radius))).Material(continuousFill(fill))
}

// SurfaceFunc sets a reactive continuous-corner fill material whose fill color
// and corner radius follow signals and theme changes without replacing e.
func SurfaceFunc(e mygo.Element, fill func() s.Color, radius func() float32) mygo.Element {
	e.Style(s.Radius(func() float32 { return max(0, radius()) }))
	return e.MaterialFunc(func() mygo.Material {
		return continuousFill(fill())
	})
}

// SurfaceHoverFunc sets a reactive continuous-corner fill material that paints
// hover while the pointer is over e (and e is not disabled) and rest otherwise,
// switching directly in PaintMaterial with zero reactive bindings on hover.
func SurfaceHoverFunc(e mygo.Element, rest, hover func() s.Color, radius func() float32) mygo.Element {
	e.Style(s.Radius(func() float32 { return max(0, radius()) }))
	return e.MaterialFunc(func() mygo.Material {
		return ContinuousHoverFill(rest(), hover())
	})
}

// ContinuousFill returns a continuous-corner fill material for use with Element.MaterialFunc.
func ContinuousFill(fill s.Color) mygo.Material {
	return continuousFill(fill)
}

// ContinuousHoverFill returns a continuous-corner fill material that switches
// between rest and hover directly in PaintMaterial via Painter.Hovered without
// any hover signal or reactive binding.
func ContinuousHoverFill(rest, hover s.Color) mygo.Material {
	if rest == hover {
		return continuousFill(rest)
	}
	return continuousHoverFill{rest: rest, hover: hover}
}

type continuousFill s.Color

func (f continuousFill) PaintMaterial(p *mygo.Painter, r mygo.Rect, radii [4]float32) {
	paintContinuousFill(p, r, radii, s.Color(f))
}

type continuousHoverFill struct {
	rest, hover s.Color
}

func (f continuousHoverFill) PaintMaterial(p *mygo.Painter, r mygo.Rect, radii [4]float32) {
	c := f.rest
	if !p.Disabled() && p.Hovered() {
		c = f.hover
	}
	paintContinuousFill(p, r, radii, c)
}

func paintContinuousFill(p *mygo.Painter, r mygo.Rect, radii [4]float32, color s.Color) {
	if color.A == 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	half := min(r.W, r.H) / 2
	radius := min(radii[0], half)
	if radius <= 0 {
		p.Fill(r, color, 0)
		return
	}
	// Quiet patch 0047. The corner keeps the circle's diagonal crossing while
	// its extent shrinks to the available half-side. At extent == radius it
	// becomes a quarter circle, even for an overlarge requested pill radius.
	extent := min(radius*1.528, half)
	exponent := max(2, -1/math.Log2(1-(1-math.Sqrt2/2)*float64(radius)/float64(extent)))
	values := cornerShader.NewValues().Color(cornerInk, color).Vec2(cornerShape, extent, float32(exponent))
	cornerShader.Draw(p, r, shader.Options{Values: values})
}

// The gradient length turns the superellipse's implicit function into a
// distance near its edge. The antialias ramp is one device pixel at any scale.
var cornerShader = shader.MustCompile(`package main
var Ink vec4
var Shape vec2

func Fragment(dst vec4, pos vec2) vec4 {
	half := rectSize() * 0.5
	extent, n := Shape.x, Shape.y
	q := abs(pos-half) - half + vec2(extent)
	distance := max(q.x, q.y) - extent
	if q.x > 0 && q.y > 0 {
		v := pow(q/extent, vec2(n))
		norm := extent * pow(v.x+v.y, 1/n)
		gradient := pow(q/max(norm, 0.000001), vec2(n-1))
		distance = (norm-extent)/max(length(gradient), 0.0001)
	}
	alpha := Ink.a * clamp(0.5-distance*pixelScale(), 0, 1)
	return vec4(Ink.rgb*alpha, alpha)
}`)

var (
	cornerInk   = cornerShader.Uniform("Ink")
	cornerShape = cornerShader.Uniform("Shape")
)
