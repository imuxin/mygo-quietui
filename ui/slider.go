package ui

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
)

const SliderThumb = 16

type SliderProps struct {
	AriaLabel string
	Disabled  bool
	// Mixed hides the filled range when the selected objects have different values.
	Mixed bool
	Step  float64
}

// Slider binds a horizontal range to value. The native base handles dragging, arrow keys,
// Home and End. The drawing and the pointer both measure between the thumb centers.
func Slider(c *mygo.Context, value *float64, lo, hi float64, props ...SliderProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || value == nil || !(hi > lo)
	value = controlBinding(value)
	el := mygo.SliderBase(c, value, lo, hi)
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	el.Label(p.AriaLabel).Height(SliderThumb).FillWidth().PaddingX(SliderThumb / 2).Step(p.Step).FocusRing(false)
	setControlAvailability(el, p.Disabled)
	var fraction float32
	if hi > lo && *value > lo {
		fraction = float32(min(1, (*value-lo)/(hi-lo)))
	}
	return el.Children(func() {
		track := mygo.Row(c).Absolute().Start(0).End(0).TopPercent(50).MarginY(-3).Height(6).
			Radius(3).Clip().Background(theme.Color(t.Colors.Muted)).AccessHidden(true)
		if !p.Mixed {
			track.Children(func() {
				mygo.Box(c).WidthPercent(100 * fraction).FillHeight().Background(theme.Color(t.Colors.Primary))
			})
		}
		thumb := mygo.Box(c).Absolute().Size(SliderThumb, SliderThumb).Radius(SliderThumb/2).
			StartPercent(100*fraction).MarginStart(-SliderThumb*fraction).TopPercent(50).MarginY(-SliderThumb/2).
			Background(theme.Color(t.Colors.Background)).Border(1, theme.Color(t.Colors.Primary)).AccessHidden(true)
		theme.ApplyShadow(thumb, t.Shadows.Small)
		if !el.IsDisabled() && (el.Hovered() || el.FocusVisible()) {
			thumb.Shadow(0, 0, 0, 4, theme.Color(t.Colors.Ring).Alpha(0.5))
		}
	})
}
