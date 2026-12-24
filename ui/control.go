package ui

import (
	"cmp"
	s "github.com/egoist/mygo/style"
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

func choiceRow(el mygo.Element, curTheme func() *token.Theme, label string, p ControlProps, draw func()) mygo.Element {
	el.Style(
		s.Direction(s.Horizontal),
		s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(8),
		s.Dynamic(func() s.Attr {
			t := curTheme()
			return s.Of(s.FontSize(t.Geo.Body), s.TextColor(theme.Color(t.Colors.Foreground)))
		}),
	).Label(controlName(p.AriaLabel, label))
	setControlAvailability(el, p.Disabled)
	controlFocus(el, p.Disabled)
	return el.Children(func() {
		draw()
		if label != "" {
			mygo.Text(label).Style(s.SingleLine(true))
		}
	})
}

// Checkbox binds its native checked state to value. Clicking the label also toggles it.
func Checkbox(value *mygo.Signal[bool], label string, props ...ControlProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || value == nil
	value = controlSignal(value)
	el := mygo.CheckboxBase(value)
	state := func() mygo.CheckState {
		if value.Get() {
			return mygo.CheckOn
		}
		return mygo.CheckOff
	}
	return checkboxFace(el, state, label, p)
}

// CheckboxState supports MyGo's CheckOff, CheckOn and CheckMixed. Activating a mixed box checks it.
func CheckboxState(value *mygo.Signal[mygo.CheckState], label string, props ...ControlProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || value == nil
	value = controlSignal(value)
	el := mygo.CheckboxStateBase(value)
	return checkboxFace(el, value.Get, label, p)
}

func checkboxFace(el mygo.Element, state func() mygo.CheckState, label string, p ControlProps) mygo.Element {
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	return choiceRow(el, curTheme, label, p, func() {
		box := mygo.Box().Style(
			s.Width(16), s.Height(16), s.NoShrink(true),
			s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				t := curTheme()
				if state() == mygo.CheckOff {
					return s.Of(
						s.BorderWidth(1), s.BorderColor(theme.Color(t.Colors.Input)),
						theme.ShadowAttr(t.Shadows.XS),
					)
				}
				return s.Of(s.BorderWidth(0), s.Shadow(s.BoxShadow{}))
			}),
		).AccessHidden(true)
		theme.SurfaceFunc(box, func() s.Color {
			t := curTheme()
			if state() == mygo.CheckOff {
				return theme.Color(t.Colors.Control)
			}
			return theme.Color(t.Colors.Primary)
		}, func() float32 { return 4 })
		box.Children(func() {
			mygo.Show(func() bool { return state() == mygo.CheckMixed }, func() {
				mygo.Box().Style(
					s.Width(8), s.Height(2), s.Radius(1),
					s.Background(func() s.Color { return theme.Color(curTheme().Colors.PrimaryForeground) }),
				)
			})
			mygo.Show(func() bool { return state() == mygo.CheckOn }, func() {
				icon.Glyph("todo-check", 14, s.Color{}).
					Style(s.TextColor(func() s.Color { return theme.Color(curTheme().Colors.PrimaryForeground) }))
			})
		})
	})
}

// Switch animates the track color, thumb color and thumb position on the element's frame clock.
func Switch(on *mygo.Signal[bool], label string, props ...ControlProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || on == nil
	on = controlSignal(on)
	el := mygo.SwitchBase(on)
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	initProg := float32(0)
	if on.Peek() {
		initProg = 1
	}
	anim := mygo.NewAnimated(initProg, mygo.Animation{})
	c := mygo.Current()
	mygo.Watch(on.Get, func(cur, prev bool) {
		if cur == prev {
			return
		}
		target := float32(0)
		if cur {
			target = 1
		}
		dur := mygo.Untrack(curTheme).Motion.Switch
		if dur > 0 && !c.Preferences().ReduceMotion && !c.Instant() {
			// Quiet starts a full slide from the opposite endpoint on every flip.
			anim.Jump(1 - target)
			anim.Animate(target, mygo.Animation{
				Duration: dur,
				Ease:     func(k float32) float32 { return 1 - (1-k)*(1-k) },
			})
		} else {
			anim.Jump(target)
		}
	})

	return choiceRow(el, curTheme, label, p, func() {
		track := mygo.Row().Style(
			s.NoShrink(true), s.Align(s.Center), s.PaddingX(1),
			s.Dynamic(func() s.Attr {
				t := curTheme()
				return s.Of(
					s.Width(t.Geo.SwitchWidth),
					s.Height(t.Geo.SwitchHeight),
					s.Radius(t.Geo.SwitchHeight/2),
					theme.ShadowAttr(t.Shadows.XS),
				)
			}),
			s.Background(func() s.Color {
				trackFill, _ := switchColors(curTheme(), anim.Get())
				return trackFill
			}),
		).AccessHidden(true)
		track.Children(func() {
			mygo.Box().Style(
				s.NoShrink(true),
				s.Dynamic(func() s.Attr {
					thumb := curTheme().Geo.SwitchThumb
					return s.Of(s.Width(thumb), s.Height(thumb), s.Radius(thumb/2))
				}),
				s.Background(func() s.Color {
					_, thumbFill := switchColors(curTheme(), anim.Get())
					return thumbFill
				}),
				mygo.LivePose(func() s.Transform {
					t := curTheme()
					dx := (t.Geo.SwitchWidth - 2 - t.Geo.SwitchThumb) * anim.Get()
					if c.Direction() == mygo.RightToLeft {
						dx = -dx
					}
					return s.Transform{X: dx}
				}),
			)
		})
	})
}

func switchColors(t *token.Theme, progress float32) (track, thumb s.Color) {
	c := &t.Colors
	off := theme.Color(c.Input).Alpha(float32(t.Opacity.SwitchTrackOff))
	return off.MixOklab(theme.Color(c.Primary), progress), theme.Color(c.SwitchThumbOff).MixOklab(theme.Color(c.SwitchThumbOn), progress)
}

// Radio selects one value from the caller's model. Build related buttons inside RadioGroup for arrow navigation.
func Radio[T comparable](selected *mygo.Signal[T], value T, label string, props ...ControlProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || selected == nil
	selected = controlSignal(selected)
	el := mygo.RadioBase(selected, value)
	if !el.Valid() {
		return el
	}
	curTheme := theme.Bound()
	return choiceRow(el, curTheme, label, p, func() {
		ring := mygo.Box().Style(
			s.Width(16), s.Height(16), s.NoShrink(true), s.Radius(8),
			s.Align(s.Center), s.Justify(s.Center),
			s.Dynamic(func() s.Attr {
				t := curTheme()
				if selected.Get() != value {
					return s.Of(
						s.Background(theme.Color(t.Colors.Control)),
						s.BorderWidth(1), s.BorderColor(theme.Color(t.Colors.Input)),
					)
				}
				return s.Of(
					s.Background(theme.Color(t.Colors.Primary)),
					s.BorderWidth(0),
				)
			}),
		).AccessHidden(true)
		ring.Children(func() {
			mygo.Show(func() bool { return selected.Get() == value }, func() {
				mygo.Box().Style(
					s.Width(8), s.Height(8), s.Radius(4),
					s.Background(func() s.Color { return theme.Color(curTheme().Colors.PrimaryForeground) }),
				)
			})
		})
	})
}

// RadioGroup makes its radios one Tab stop. The arrows, Home and End choose an enabled radio.
func RadioGroup(label string, children func()) mygo.Element {
	if children == nil {
		children = func() {}
	}
	return mygo.RadioGroup(children).Style(s.Gap(8)).Label(label)
}

// Segment may show text, an icon or both. AriaLabel names an icon-only segment.
type Segment struct {
	Label, AriaLabel string
	Icon             icon.Name
	Disabled         bool
}

// Segmented presents a single-choice radio group.
func Segmented(selected *mygo.Signal[int], segments []Segment, props ...ControlProps) mygo.Element {
	return segmented(selected, segments, false, props...)
}

// EqualSegments distributes the available width evenly between choices.
func EqualSegments(selected *mygo.Signal[int], segments []Segment, props ...ControlProps) mygo.Element {
	return segmented(selected, segments, true, props...)
}

func segmented(selected *mygo.Signal[int], segments []Segment, equal bool, props ...ControlProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || selected == nil || len(segments) == 0
	selected = controlSignal(selected)
	parts := mygo.SegmentedBase(selected)
	track := parts.Group
	if !track.Valid() {
		return track
	}
	curTheme := theme.Bound()
	track.Style(
		s.Direction(s.Horizontal),
		// The selection fills the padded track, even if a parent adjusts its height.
		s.AlignSelf(s.Start), s.Align(s.Stretch), s.Padding(3.5, 3),
		s.Dynamic(func() s.Attr {
			g := curTheme().Geo
			role := g.Segment
			a := s.Of(s.Height(cmp.Or(role.Height, g.ControlHeight)), s.FontSize(cmp.Or(role.FontSize, g.Body)))
			if role.Family != "" {
				a = s.Of(a, s.Font(role.Family))
			}
			if role.FontWeight > 0 {
				a = s.Of(a, s.FontWeight(s.Weight(role.FontWeight)))
			}
			if role.LineHeight > 0 {
				a = s.Of(a, s.FixedLineHeight(role.LineHeight))
			}
			return a
		}),
	).Label(p.AriaLabel)
	if p.Disabled {
		setControlAvailability(track, true)
	}
	theme.SurfaceFunc(track,
		func() s.Color { return theme.Color(curTheme().Colors.Muted) },
		func() float32 { return curTheme().Geo.Radius },
	)
	return track.Children(func() {
		for i, seg := range segments {
			idx := i
			segCopy := seg
			el := parts.Segment()
			if equal {
				el.Style(s.Grow(1), s.Basis(0), s.MinWidth(0))
			}
			el.Label(controlName(segCopy.AriaLabel, controlName(segCopy.Label, string(segCopy.Icon))))
			disabled := p.Disabled || segCopy.Disabled
			if !p.Disabled {
				setControlAvailability(el, segCopy.Disabled)
			}
			el.Style(
				s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
				s.PaddingX(8), s.Gap(6),
				s.Dynamic(func() s.Attr {
					t := curTheme()
					fg := theme.Color(t.Colors.Foreground)
					var attrs []s.Attr
					if idx == selected.Get() {
						attrs = append(attrs,
							s.TextColor(fg),
							s.BorderWidth(t.Geo.SegmentBorderWidth),
							s.BorderColor(theme.Color(t.Colors.Input)),
							theme.ShadowAttr(t.Shadows.Small),
						)
					} else {
						attrs = append(attrs,
							s.TextColor(theme.Color(t.Colors.SegmentInactiveInk)),
							s.BorderWidth(0), s.Shadow(s.BoxShadow{}),
						)
						if !disabled {
							attrs = append(attrs, s.Hover(s.TextColor(fg)))
						}
					}
					if !disabled {
						attrs = append(attrs, s.FocusVisible(theme.FocusRingAttr(t, false)))
					}
					return s.Of(attrs...)
				}),
			).FocusRing(false)
			el.Style(s.Radius(func() float32 { return max(0, curTheme().Geo.ControlRadius) }))
			el.MaterialFunc(func() mygo.Material {
				if idx != selected.Get() {
					return nil
				}
				return theme.ContinuousFill(theme.Color(curTheme().Colors.SegmentSelected))
			})
			buttonContent(el, segCopy.Label, segCopy.Icon, "", 16)
		}
	})
}

type SwatchProps struct {
	Size     float32
	Disabled bool
	// FillWhen overrides the static fill argument with a reactive swatch fill.
	FillWhen func() s.Color
	// CheckColor adds a check mark in the selected swatch when visible.
	CheckColor     s.Color
	CheckColorWhen func() s.Color
}

// Swatch is a labeled color choice. The selected swatch has a two-point ring.
func Swatch[T comparable](selected *mygo.Signal[T], value T, fill s.Color, label string, props ...SwatchProps) mygo.Element {
	p := controlOption(props)
	p.Disabled = p.Disabled || selected == nil
	selected = controlSignal(selected)
	el := mygo.RadioBase(selected, value)
	if !el.Valid() {
		return el
	}
	el.Label(label)
	return SwatchStyle(el, func() bool { return value == selected.Get() }, fill, p)
}

// SwatchStyle applies Quiet's swatch sizing, corner radius, selection ring,
// focus ring, reactive fill and optional check mark to an existing button or
// radio whose state lives outside a writable Signal.
func SwatchStyle(el mygo.Element, selected func() bool, fill s.Color, props ...SwatchProps) mygo.Element {
	if !el.Valid() {
		return el
	}
	p := controlOption(props)
	curTheme := theme.Bound()
	if p.Size <= 0 {
		p.Size = 22
	}
	isSelected := func() bool { return selected != nil && selected() }
	el.Style(
		s.Width(p.Size), s.Height(p.Size), s.AlignSelf(s.Start),
		s.Align(s.Center), s.Justify(s.Center),
		s.Dynamic(func() s.Attr {
			t := curTheme()
			var attrs []s.Attr
			if isSelected() {
				attrs = append(attrs, s.BorderWidth(2), s.BorderColor(theme.Color(t.Colors.Ring)))
			} else {
				attrs = append(attrs, s.BorderWidth(1), s.BorderColor(theme.Color(t.Colors.Border)))
				if !p.Disabled {
					attrs = append(attrs, s.Hover(s.BorderWidth(1.5), s.BorderColor(theme.Color(t.Colors.Ring))))
				}
			}
			if !p.Disabled {
				attrs = append(attrs, s.FocusVisible(theme.FocusRingAttr(t, false)))
			}
			return s.Of(attrs...)
		}),
	).FocusRing(false)
	fillFn := func() s.Color {
		if p.FillWhen != nil {
			return p.FillWhen()
		}
		return fill
	}
	theme.SurfaceFunc(el, fillFn, func() float32 { return curTheme().Geo.RowRadius })
	setControlAvailability(el, p.Disabled)
	if p.CheckColorWhen != nil {
		el.Children(func() {
			mygo.Show(func() bool { return isSelected() && p.CheckColorWhen().A != 0 }, func() {
				icon.Glyph("check", 12, s.Transparent).Style(s.TextColor(p.CheckColorWhen)).AccessHidden(true)
			})
		})
	} else if p.CheckColor.A != 0 {
		el.Children(func() {
			mygo.Show(isSelected, func() {
				icon.Glyph("check", 12, p.CheckColor).AccessHidden(true)
			})
		})
	}
	return el
}
