package theme

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

// ApplyShadow replaces the element's shadows with the given elevation. A
// ringed elevation owns the edge and clears any built-in border. The face,
// children and geometry stay on the original element. Layers in the token
// run front to back, while MyGo draws them in insertion order.
func ApplyShadow(e mygo.Element, elevation token.Elevation) mygo.Element {
	e.NoShadow()
	for i := len(elevation.Layers) - 1; i >= 0; i-- {
		layer := elevation.Layers[i]
		if layer.Color.A > 0 {
			e.Shadow(layer.X, layer.Y, layer.Blur, layer.Spread, Color(layer.Color))
		}
	}
	if elevation.RingWidth > 0 && elevation.Ring.A > 0 {
		e.BorderWidth(0).Shadow(0, 0, 0, elevation.RingWidth, Color(elevation.Ring))
	}
	return e
}

// ApplyFocusRing draws the active 3-point halo immediately. Call it when
// the control has visible focus or is invalid. A field may also request it
// on pointer focus. BorderColor preserves the caller's border widths.
func ApplyFocusRing(e mygo.Element, t *token.Theme, invalid bool) mygo.Element {
	if t == nil {
		t = preset.Light()
	}
	edge, halo := t.Colors.Ring, t.Colors.Ring.Alpha(0.5)
	if invalid {
		edge = t.Colors.Destructive.Alpha(float32(t.Opacity.InvalidEdge))
		halo = t.Colors.Destructive.Alpha(float32(t.Opacity.InvalidHalo))
	}
	return e.FocusRing(false).BorderColor(Color(edge)).NoShadow().Shadow(0, 0, 0, 3, Color(halo))
}
