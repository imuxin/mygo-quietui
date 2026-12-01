package token

import "math"

// RGB projects the straight sRGB bytes of an authored color. Excalidraw rounds
// to whole channels after each filter. Alpha is independent of both operations.
func (f SceneFilter) RGB(r, g, b uint8) (uint8, uint8, uint8) {
	// The source rounds each multiply. The conversion prevents fused multiply-adds
	// from moving a channel across a half-byte boundary on some processors.
	product := func(x, y float64) float64 { return float64(x * y) }
	amount := max(0, min(1, float64(f.Invert)))
	invert := func(v uint8) float64 {
		n := float64(v)
		return math.Floor(product(n, 1-amount)+product(255-n, amount)+.5) / 255
	}
	red, green, blue := invert(r), invert(g), invert(b)
	sin, cos := math.Sincos(float64(f.HueRotateDegrees) * math.Pi / 180)
	coefficient := func(base, cosine, sine float64) float64 {
		return base + product(cosine, cos) + product(sine, sin)
	}
	channel := func(cr, cg, cb float64) uint8 {
		v := max(0, min(1, product(red, cr)+product(green, cg)+product(blue, cb)))
		return uint8(math.Floor(product(v, 255) + .5))
	}
	return channel(coefficient(.213, .787, -.213), coefficient(.715, -.715, -.715), coefficient(.072, -.072, .928)),
		channel(coefficient(.213, -.213, .143), coefficient(.715, .285, .14), coefficient(.072, -.072, -.283)),
		channel(coefficient(.213, -.213, -.787), coefficient(.715, -.715, .715), coefficient(.072, .928, .072))
}
