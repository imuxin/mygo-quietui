package theme

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/token/preset"
)

// ShadowAttr returns style attributes replacing an element's shadows with the
// given elevation. A ringed elevation owns the edge and clears any built-in
// border. Layers in the token run front to back, while MyGo draws them in
// insertion order.
func ShadowAttr(elevation token.Elevation) s.Attr {
	shadows := make([]s.BoxShadow, 0, len(elevation.Layers)+1)
	for i := len(elevation.Layers) - 1; i >= 0; i-- {
		layer := elevation.Layers[i]
		if layer.Color.A > 0 {
			shadows = append(shadows, s.BoxShadow{
				X:      layer.X,
				Y:      layer.Y,
				Blur:   layer.Blur,
				Spread: layer.Spread,
				Color:  Color(layer.Color),
			})
		}
	}
	hasRing := elevation.RingWidth > 0 && elevation.Ring.A > 0
	if hasRing {
		shadows = append(shadows, s.BoxShadow{
			Spread: elevation.RingWidth,
			Color:  Color(elevation.Ring),
		})
	}
	var shadowAttr s.Attr
	if len(shadows) == 0 {
		shadowAttr = s.Shadow(s.BoxShadow{})
	} else {
		shadowAttr = s.Shadow(shadows)
	}
	if hasRing {
		return s.Of(s.BorderWidth(0), shadowAttr)
	}
	return shadowAttr
}

// ApplyShadow replaces the element's shadows with the given elevation. A
// ringed elevation owns the edge and clears any built-in border. The face,
// children and geometry stay on the original element. Layers in the token
// run front to back, while MyGo draws them in insertion order.
func ApplyShadow(e mygo.Element, elevation token.Elevation) mygo.Element {
	return e.Style(ShadowAttr(elevation))
}

// FocusRingAttr returns style attributes for the active 3-point focus or
// invalid halo. BorderColor preserves the caller's border widths.
func FocusRingAttr(t *token.Theme, invalid bool) s.Attr {
	if t == nil {
		t = preset.Light()
	}
	edge, halo := t.Colors.Ring, t.Colors.Ring.Alpha(0.5)
	if invalid {
		edge = t.Colors.Destructive.Alpha(float32(t.Opacity.InvalidEdge))
		halo = t.Colors.Destructive.Alpha(float32(t.Opacity.InvalidHalo))
	}
	return s.Of(
		s.BorderColor(Color(edge)),
		s.Shadow(s.BoxShadow{Spread: 3, Color: Color(halo)}),
	)
}

// ApplyFocusRing draws the active 3-point halo immediately. Call it when
// the control has visible focus or is invalid. A field may also request it
// on pointer focus. BorderColor preserves the caller's border widths.
func ApplyFocusRing(e mygo.Element, t *token.Theme, invalid bool) mygo.Element {
	return e.FocusRing(false).Style(FocusRingAttr(t, invalid))
}

// TableAccent is Quiet's solid B500 for selected tracks and insertion edges.
// It remains distinct from the darker ink used for links in body text.
func TableAccent(t *token.Theme) s.Color {
	if t.Mode == token.Dark {
		return s.Hex("#3370ff")
	}
	return s.Hex("#336df4")
}

// DatabaseHeader resolves Quiet's neutral header surface and the single
// rule between the field names and the first record.
func DatabaseHeader(t *token.Theme) (s.Color, token.Color) {
	if t.Mode == token.Dark {
		return s.RGB(255, 255, 255).Alpha(.03).Over(Color(t.Colors.Background)), token.RGBA(255, 255, 255, .16)
	}
	return s.Hex("#fafafa"), token.RGB(212, 212, 212)
}

// CommentMark supplies Quiet's blue underline and its active word wash.
func CommentMark(t *token.Theme) (line, fill s.Color) {
	blue := s.Hex("#3a85f7")
	if t != nil && t.Mode == token.Dark {
		return blue.Alpha(.8), blue.Alpha(.26)
	}
	return blue.Alpha(.9), blue.Alpha(.20)
}
