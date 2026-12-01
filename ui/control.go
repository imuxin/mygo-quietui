package ui

import (
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

// ControlProps applies to a checkbox, radio button or switch. An empty visible label
// leaves just the indicator. AriaLabel names that indicator for assistive technology.
type ControlProps struct {
	AriaLabel string
	Disabled  bool
}

func choiceRow(c *mygo.Context, el mygo.Element, label string, p ControlProps, t *token.Theme, draw func()) mygo.Element {
	el.AlignSelf(mygo.Start).AlignItems(mygo.Center).Gap(8).Label(controlName(p.AriaLabel, label)).
		FontSize(t.Geo.Body).TextColor(theme.Color(t.Colors.Foreground))
	setControlAvailability(el, p.Disabled)
	controlFocus(el, t)
	return el.Children(func() {
		draw()
		if label != "" {
			mygo.Text(c, label).SingleLine()
		}
	})
}

// Checkbox binds its native checked state to value. Clicking the label also toggles it.
func Checkbox(c *mygo.Context, value *bool, label string, props ...ControlProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || value == nil
	value = controlBinding(value)
	el := mygo.CheckboxBase(c, value)
	state := mygo.CheckOff
	if *value {
		state = mygo.CheckOn
	}
	return checkboxFace(c, el, state, label, p)
}

// CheckboxState supports MyGO's CheckOff, CheckOn and CheckMixed. Activating a mixed box checks it.
func CheckboxState(c *mygo.Context, value *mygo.CheckState, label string, props ...ControlProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || value == nil
	value = controlBinding(value)
	el := mygo.CheckboxStateBase(c, value)
	return checkboxFace(c, el, *value, label, p)
}

func checkboxFace(c *mygo.Context, el mygo.Element, state mygo.CheckState, label string, p ControlProps) mygo.Element {
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	return choiceRow(c, el, label, p, t, func() {
		box := mygo.Box(c).Size(16, 16).Shrink(0).Center().AccessHidden(true)
		if state == mygo.CheckOff {
			theme.Surface(box, theme.Color(t.Colors.Control), 4).Border(1, theme.Color(t.Colors.Input))
			theme.ApplyShadow(box, t.Shadows.XS)
			return
		}
		ink := theme.Color(t.Colors.PrimaryForeground)
		theme.Surface(box, theme.Color(t.Colors.Primary), 4).Children(func() {
			if state == mygo.CheckMixed {
				mygo.Box(c).Size(8, 2).Radius(1).Background(ink)
			} else {
				icon.Glyph(c, "todo-check", 14, ink)
			}
		})
	})
}

// Switch animates the track color, thumb color and thumb position on the element's frame clock.
func Switch(c *mygo.Context, on *bool, label string, props ...ControlProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || on == nil
	on = controlBinding(on)
	el := mygo.SwitchBase(c, on)
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	progress := float32(0)
	if *on {
		progress = 1
	}
	const slide = "quiet-switch"
	previous := mygo.Local(el, slide, func() bool { return *on })
	if *previous != *on {
		*previous = *on
		// Quiet starts a full slide from the opposite endpoint on every flip.
		el.Jump(slide, 1-progress)
	}
	if t.Motion.Switch > 0 {
		progress = el.AnimateWith(slide, progress, t.Motion.Switch, func(k float32) float32 { return 1 - (1-k)*(1-k) })
	} else {
		el.Jump(slide, progress)
	}
	trackFill, thumbFill := switchColors(t, progress)
	return choiceRow(c, el, label, p, t, func() {
		width, height, thumb := t.Geo.SwitchWidth, t.Geo.SwitchHeight, t.Geo.SwitchThumb
		track := mygo.Row(c).Size(width, height).Shrink(0).AlignItems(mygo.Center).PaddingX(1).Radius(height / 2).
			Background(trackFill).AccessHidden(true)
		theme.ApplyShadow(track, t.Shadows.XS)
		track.Children(func() {
			mygo.Box(c).Size(thumb, thumb).Shrink(0).Radius(thumb / 2).MarginStart((width - 2 - thumb) * progress).
				Background(thumbFill)
		})
	})
}

func switchColors(t *token.Theme, progress float32) (track, thumb mygo.Color) {
	c := &t.Colors
	off := theme.Color(c.Input).Alpha(float32(t.Opacity.SwitchTrackOff))
	return off.Mix(theme.Color(c.Primary), progress), theme.Color(c.SwitchThumbOff).Mix(theme.Color(c.SwitchThumbOn), progress)
}

// Radio selects one value from the caller's model. Build related buttons inside RadioGroup for arrow navigation.
func Radio[T comparable](c *mygo.Context, selected *T, value T, label string, props ...ControlProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || selected == nil
	selected = controlBinding(selected)
	el := mygo.RadioBase(c, selected, value)
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	return choiceRow(c, el, label, p, t, func() {
		ring := mygo.Box(c).Size(16, 16).Shrink(0).Radius(8).Center().AccessHidden(true)
		if *selected != value {
			ring.Background(theme.Color(t.Colors.Control)).Border(1, theme.Color(t.Colors.Input))
			return
		}
		ring.Background(theme.Color(t.Colors.Primary)).Children(func() {
			mygo.Box(c).Size(8, 8).Radius(4).Background(theme.Color(t.Colors.PrimaryForeground))
		})
	})
}

// RadioGroup makes its radios one Tab stop. The arrows, Home and End choose an enabled radio.
func RadioGroup(c *mygo.Context, label string, children func()) mygo.Element {
	if children == nil {
		children = func() {}
	}
	return mygo.RadioGroup(c, children).Gap(8).Label(label)
}

// Segment may show text, an icon or both. AriaLabel names an icon-only segment.
type Segment struct {
	Label, AriaLabel string
	Icon             icon.Name
	Disabled         bool
}

// Segmented presents a single-choice radio group. FillEqually on its return value shares the available width.
func Segmented(c *mygo.Context, selected *int, segments []Segment, props ...ControlProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || selected == nil || len(segments) == 0
	selected = controlBinding(selected)
	parts := mygo.SegmentedBase(c, selected, len(segments))
	track := parts.Track
	if !track.Valid() {
		return track
	}
	t := theme.Current(c)
	track.Height(t.Geo.ControlHeight).AlignSelf(mygo.Start).AlignItems(mygo.Center).Padding(3).Label(p.AriaLabel)
	if p.Disabled {
		setControlAvailability(track, true)
	}
	return theme.Surface(track, theme.Color(t.Colors.Muted), t.Geo.Radius).Children(func() {
		for i, seg := range segments {
			el := parts.Segment(i).Height(t.Geo.ControlHeight - 7).PaddingX(8).Gap(6).FontSize(t.Geo.Body).
				Label(controlName(seg.AriaLabel, controlName(seg.Label, string(seg.Icon))))
			if !p.Disabled {
				setControlAvailability(el, seg.Disabled)
			}
			ink := theme.Color(t.Colors.Foreground)
			if i == *selected {
				theme.Surface(el, theme.Color(t.Colors.SegmentSelected), t.Geo.ControlRadius).
					Border(t.Geo.SegmentBorderWidth, theme.Color(t.Colors.Input))
				theme.ApplyShadow(el, t.Shadows.Small)
			} else if !el.Hovered() {
				ink = theme.Color(t.Colors.SegmentInactiveInk)
			}
			controlFocus(el, t)
			buttonContent(c, el.TextColor(ink), seg.Label, seg.Icon, "", 16, ink)
		}
	})
}

type SwatchProps struct {
	Size     float32
	Disabled bool
	// CheckColor adds a check mark in the selected swatch when visible.
	CheckColor mygo.Color
}

// Swatch is a labeled color choice. The selected swatch has a two-point ring.
func Swatch[T comparable](c *mygo.Context, selected *T, value T, fill mygo.Color, label string, props ...SwatchProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || selected == nil
	selected = controlBinding(selected)
	el := mygo.RadioBase(c, selected, value)
	if !el.Valid() {
		return el
	}
	t := theme.Current(c)
	if p.Size <= 0 {
		p.Size = 22
	}
	el.Label(label).Size(p.Size, p.Size).AlignSelf(mygo.Start).Center()
	theme.Surface(el, fill, t.Geo.RowRadius)
	setControlAvailability(el, p.Disabled)
	if value == *selected {
		el.Border(2, theme.Color(t.Colors.Ring))
		if p.CheckColor.A != 0 {
			el.Children(func() { icon.Glyph(c, "check", 12, p.CheckColor).AccessHidden(true) })
		}
	} else {
		el.Border(1, theme.Color(t.Colors.Border))
	}
	controlFocus(el, t)
	return el
}
