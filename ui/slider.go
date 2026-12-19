package ui

import (
	s "github.com/egoist/mygo/style"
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
func Slider(value *mygo.Signal[float64], lo, hi float64, props ...SliderProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || value == nil || !(hi > lo)
	value = controlSignal(value)
	var opts []mygo.SliderOptions
	if p.Step > 0 {
		opts = append(opts, mygo.SliderOptions{Step: p.Step})
	}
	el := mygo.SliderBase(value, lo, hi, opts...)
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	el.Group().Label(p.AriaLabel).FocusRing(false).Style(
		s.Height(SliderThumb), s.Width(s.Fill), s.PaddingX(SliderThumb/2),
	)
	setControlAvailability(el, p.Disabled)

	fraction := mygo.NewMemo(func() float32 {
		v := value.Get()
		if hi > lo && v > lo {
			return float32(min(1, (v-lo)/(hi-lo)))
		}
		return 0
	})

	return el.Children(func() {
		track := mygo.Row().Style(
			s.Position(s.Absolute),
			s.InsetStart(0), s.InsetEnd(0),
			s.Top(s.Percent(50)), s.MarginY(-3), s.Height(6),
			s.Radius(3), s.Overflow(s.Clip),
			s.Background(func() s.Color { return theme.Color(curTheme().Colors.Muted) }),
		).AccessHidden(true)
		if !p.Mixed {
			track.Children(func() {
				mygo.Box().Style(
					s.Width(func() s.Length { return s.Percent(100 * fraction.Get()) }),
					s.Height(s.Fill),
					s.Background(func() s.Color { return theme.Color(curTheme().Colors.Primary) }),
				)
			})
		}
		mygo.Box().Style(
			s.Position(s.Absolute),
			s.Width(SliderThumb), s.Height(SliderThumb), s.Radius(SliderThumb/2),
			s.Top(s.Percent(50)), s.MarginY(-SliderThumb/2),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				t := curTheme()
				f := fraction.Get()
				attrs := []s.Attr{
					s.InsetStart(s.Percent(100 * f)),
					s.MarginStart(-SliderThumb * f),
					s.Background(theme.Color(t.Colors.Background)),
					s.BorderColor(theme.Color(t.Colors.Primary)),
				}
				if !p.Disabled {
					shadows := make([]s.BoxShadow, 0, len(t.Shadows.Small.Layers)+2)
					for i := len(t.Shadows.Small.Layers) - 1; i >= 0; i-- {
						layer := t.Shadows.Small.Layers[i]
						if layer.Color.A > 0 {
							shadows = append(shadows, s.BoxShadow{
								X: layer.X, Y: layer.Y, Blur: layer.Blur, Spread: layer.Spread,
								Color: theme.Color(layer.Color),
							})
						}
					}
					if t.Shadows.Small.RingWidth > 0 && t.Shadows.Small.Ring.A > 0 {
						shadows = append(shadows, s.BoxShadow{Spread: t.Shadows.Small.RingWidth, Color: theme.Color(t.Shadows.Small.Ring)})
					}
					shadows = append(shadows, s.BoxShadow{Spread: 4, Color: theme.Color(t.Colors.Ring).Alpha(0.5)})
					if el.FocusVisible() {
						attrs = append(attrs, s.Shadow(shadows))
					} else {
						attrs = append(attrs, theme.ShadowAttr(t.Shadows.Small), s.GroupHover(s.Shadow(shadows)))
					}
				} else {
					attrs = append(attrs, theme.ShadowAttr(t.Shadows.Small))
				}
				return s.Of(attrs...)
			}),
		).AccessHidden(true)
	})
}
