package preset

import "github.com/imuxin/mygo-quietui/token"

// Layers are in CSS order, nearest the viewer first. The ring is above both.
func elevations(mode token.Mode) token.Shadows {
	drop := func(alpha, x, y, blur, spread float32) token.Shadow {
		return token.Shadow{X: x, Y: y, Blur: blur, Spread: spread, Color: token.RGBA(0, 0, 0, alpha)}
	}
	steps := func(front token.Shadow, back ...token.Shadow) token.Elevation {
		e := token.Elevation{Layers: [2]token.Shadow{front}}
		copy(e.Layers[1:], back)
		return e
	}
	edge := func(color token.Color, e token.Elevation) token.Elevation {
		e.Ring, e.RingWidth = color, 0.5
		return e
	}
	black, white := rgb(0), rgb(0xffffff)
	if mode == token.Dark {
		floating := white.WithAlpha(0.14)
		return token.Shadows{
			Plane: steps(drop(0.036, 0, 0, 1, 0), drop(0.042, -1, 0, 6, 0)),
			Rest:  steps(drop(0.15, 0, 1, 2, 0)), Sheet: steps(drop(0.105, 0, 8, 22, -2)),
			Frame:   edge(white.WithAlpha(0.12), steps(drop(0.40, 0, 1, 2, 0))),
			Toast:   edge(floating, steps(drop(0.42, 0, 4, 12, -2), drop(0.25, 0, 1, 3, 0))),
			Popover: edge(floating, steps(drop(0.60, 0, 12, 32, -8))),
			Dialog:  edge(floating, steps(drop(0.60, 0, 24, 48, -12))),
		}
	}
	rest := steps(drop(0.05, 0, 1, 2, 0))
	floating := black.WithAlpha(0.08)
	return token.Shadows{
		Plane: steps(drop(0.012, 0, 0, 1, 0), drop(0.014, -1, 0, 6, 0)),
		XS:    rest, Small: steps(drop(0.10, 0, 1, 3, 0), drop(0.10, 0, 1, 2, -1)), Rest: rest,
		Sheet:   steps(drop(0.035, 0, 8, 22, -2)),
		Frame:   edge(black.WithAlpha(0.10), steps(drop(0.10, 0, 1, 1, -1), drop(0.05, 0, 1, 2, 0))),
		Toast:   edge(floating, steps(drop(0.10, 0, 4, 12, -2), drop(0.06, 0, 1, 3, 0))),
		Popover: edge(floating, steps(drop(0.14, 0, 8, 24, -6), drop(0.06, 0, 2, 6, -2))),
		Dialog:  edge(floating, steps(drop(0.18, 0, 24, 48, -12), drop(0.06, 0, 4, 12, -4))),
	}
}
