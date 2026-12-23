package ui

import (
	"cmp"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// PopoverProps places a form panel under its trigger, aligned to the start or end.
// The default width is 288 points. AriaLabel names the nonmodal dialog.
type PopoverProps struct {
	// Padding defaults to 16. Compact palettes use a smaller inset.
	Padding     float32
	Width       float32
	AlignEnd    bool
	AlignCenter bool
	AriaLabel   string
}

// Popover binds anchor's activation to a padded panel. Pass the button itself
// without separately toggling open on its click. A nil open stores the flag locally.
// The native popover places its tab stops after anchor, flips at a window edge,
// and dismisses on Escape or an outside press.
func Popover(open *mygo.Signal[bool], anchor mygo.Element, body func(), props ...PopoverProps) {
	if !anchor.Valid() {
		return
	}
	if open == nil {
		open = mygo.NewSignal(false)
	}
	anchor.OnClick(func() {
		open.Set(!open.Peek())
	})
	anchor.HasPopup(mygo.PopupDialog)
	p := controlOption(props)
	place := mygo.Placement{Side: mygo.SideBottom, Align: s.Start, Offset: 4, EdgeMargin: 8}
	if p.AlignCenter {
		place.Align = s.Center
	} else if p.AlignEnd {
		place.Align = s.End
	}
	c := mygo.Current()
	curTheme := theme.Bound()
	winSize := c.Size()
	mygo.PopoverBase(anchor, open, func(panel mygo.Element) {
		panel.Style(
			s.Direction(s.Vertical),
			s.Width(func() s.Length {
				return s.Px(min(cmp.Or(p.Width, curTheme().Geo.Popover.FormWidth, 288), max(0, winSize.Get().Width-16)))
			}),
			s.TextColor(func() s.Color { return theme.Color(curTheme().Colors.Foreground) }),
			s.FontSize(func() float32 { return curTheme().Geo.Body }),
			s.Dynamic(func() s.Attr { return theme.ShadowAttr(curTheme().Shadows.Popover) }),
		).Role(mygo.RoleDialog).Label(p.AriaLabel)
		theme.SurfaceFunc(panel,
			func() s.Color { return theme.Color(curTheme().Colors.Popover) },
			func() float32 { return curTheme().Geo.ControlRadius },
		)
		anchor.Controls(panel)
		PopoverContent(func() {
			ScrollArea(nil, body, ScrollAreaProps{
				PaddingWhen: func() float32 { return cmp.Or(p.Padding, curTheme().Geo.Popover.Padding, 16) },
				RadiusWhen:  func() float32 { return curTheme().Geo.ControlRadius },
			}).Style(s.Gap(func() float32 { return cmp.Or(curTheme().Geo.Popover.Gap, 16) }), s.MinHeight(0))
		})
	}, place)
}

// DialogProps lays out a heading and description, optional body, and trailing
// footer buttons. The callbacks build ordinary MyGo elements. Set open to false
// in a footer action to close the dialog. CloseLabel names the ordinary dialog's ×.
type DialogProps struct {
	Description, CloseLabel string
	Body, Footer            func()
	Width                   float32
	HideClose               bool
}

// Dialog shows a modal card while open is true. The native backdrop traps and
// restores keyboard focus, blocks the window behind it, and dismisses on Escape
// or a backdrop click. A nil signal leaves the dialog closed.
func Dialog(open *mygo.Signal[bool], title string, props ...DialogProps) {
	quietDialog(open, title, controlOption(props), false)
}

// AlertDialog shows a question answered by its footer. It has an alert-dialog
// role, a larger heading and no close button. Escape and a backdrop click cancel.
func AlertDialog(open *mygo.Signal[bool], title string, props ...DialogProps) {
	quietDialog(open, title, controlOption(props), true)
}

// DialogFor shows a modal card while item holds a non-zero value, closing and
// rebuilding cleanly when item changes or clears to its zero value.
func DialogFor[T comparable](item *mygo.Signal[T], build func(v T) (title string, props DialogProps)) {
	if item == nil || build == nil {
		return
	}
	c := mygo.Current()
	curTheme := theme.Bound()
	winSize := c.Size()
	var zero T
	mygo.DialogFor(item, func(v T, panel mygo.Element) {
		title, p := build(v)
		populateDialogPanel(panel, curTheme, winSize, title, p, false, func() { item.Set(zero) })
	})
}

func quietDialog(open *mygo.Signal[bool], title string, p DialogProps, alert bool) {
	if open == nil {
		return
	}
	c := mygo.Current()
	curTheme := theme.Bound()
	winSize := c.Size()
	mygo.DialogBase(open, func(back, panel mygo.Element) {
		back.Style(s.Background(func() s.Color { return theme.Color(curTheme().Colors.Overlay) }))
		populateDialogPanel(panel, curTheme, winSize, title, p, alert, func() { open.Set(false) })
	})
}

func populateDialogPanel(panel mygo.Element, curTheme func() *token.Theme, winSize mygo.Reader[mygo.Size], title string, p DialogProps, alert bool, onClose func()) {
	role, width, headerGap := mygo.RoleDialog, float32(448), float32(8)
	if alert {
		role, width, headerGap = mygo.RoleAlertDialog, 512, 6
	}
	if p.Width > 0 {
		width = p.Width
	}
	panel.Style(
		s.Direction(s.Vertical),
		s.Width(func() s.Length { return s.Px(min(width, max(0, winSize.Get().Width-16))) }),
		s.MaxHeight(func() s.Length { return s.Px(max(0, winSize.Get().Height-16)) }),
		s.Padding(24), s.Gap(24),
		s.FontSize(func() float32 { return curTheme().Geo.Body }),
		s.TextColor(func() s.Color { return theme.Color(curTheme().Colors.Foreground) }),
		s.Dynamic(func() s.Attr { return theme.ShadowAttr(curTheme().Shadows.Dialog) }),
	).Role(role).Label(title).Description(p.Description)
	theme.SurfaceFunc(panel,
		func() s.Color { return theme.Color(curTheme().Colors.Popover) },
		func() float32 { return curTheme().Geo.CardRadius },
	)
	closable := !alert && !p.HideClose
	if title != "" || p.Description != "" {
		header := mygo.Column().Style(s.Gap(headerGap))
		if closable {
			header.Style(s.PaddingEnd(32))
		}
		header.Children(func() {
			if title != "" {
				heading := mygo.Text(title).Role(mygo.RoleHeading).Level(2)
				if alert {
					heading.Style(s.FontSize(18), s.FixedLineHeight(28))
				} else {
					heading.Style(
						s.FontSize(func() float32 { return curTheme().Geo.Body }),
						s.FixedLineHeight(func() float32 { return curTheme().Geo.Body }),
					)
				}
			}
			if p.Description != "" {
				mygo.Text(p.Description).Style(
					s.FixedLineHeight(20),
					s.TextColor(func() s.Color { return theme.Color(curTheme().Colors.MutedForeground) }),
				)
			}
		})
	}
	if p.Body != nil {
		ScrollArea(nil, p.Body, ScrollAreaProps{Padding: 4}).Style(s.Margin(-4), s.MinHeight(0))
	}
	if p.Footer != nil {
		mygo.Row().Style(s.Wrap(true), s.Gap(8), s.Justify(s.End), s.NoShrink(true)).Children(p.Footer)
	}
	if closable {
		label := controlName(p.CloseLabel, locale.Close())
		IconButton("x", label, ButtonProps{Variant: ButtonGhost, Size: SizeSM}).
			Style(s.Position(s.Absolute), s.Top(16), s.Right(16)).
			OnClick(onClose)
	}
}

// TooltipSide is the preferred side. MyGo flips the bubble when space is short.
type TooltipSide uint8

const (
	TooltipBelow TooltipSide = iota
	TooltipAbove
	TooltipRight
)

type TooltipProps struct{ Side TooltipSide }

// Tooltip attaches Quiet's arrow and inverted bubble to anchor. It supplies the
// accessible description immediately. Quiet's presets show the bubble on hover
// or keyboard focus. A press, Escape, or opening the anchor's popup hides it.
func Tooltip(anchor mygo.Element, text string, props ...TooltipProps) {
	if !anchor.Valid() || text == "" {
		return
	}
	TooltipFunc(anchor, func() string { return text }, props...)
}

// TooltipFunc attaches Quiet's arrow and inverted bubble to anchor with text
// read reactively from textFn.
func TooltipFunc(anchor mygo.Element, textFn func() string, props ...TooltipProps) {
	tooltipContent(anchor, textFn, controlOption(props), nil)
}

// ShortcutTooltip shows the command above its trigger. The optional second
// line describes a typing shortcut, separately from the keyboard chord.
func ShortcutTooltip(anchor mygo.Element, title string, keys []string, hint string) {
	if !anchor.Valid() || title == "" {
		return
	}
	label := title
	if len(keys) > 0 {
		label += " " + strings.Join(keys, " + ")
	}
	if hint != "" {
		label += "\n" + hint
	}
	cur := theme.Bound()
	anchor.TooltipPlacement(mygo.Placement{Side: mygo.SideTop, Align: s.Center, Offset: 4, EdgeMargin: 4})
	tooltipContent(anchor, func() string { return label }, TooltipProps{Side: TooltipAbove}, func(bubble mygo.Element) {
		bubble.Style(s.Direction(s.Vertical), s.Align(s.Start), s.FontSize(12), s.FontWeight(400),
			mygo.Animate(&mygo.Transition{Opacity: true, Pose: true, Animation: mygo.Animation{Duration: 150 * time.Millisecond}}),
			s.Enter(s.Opacity(0), s.Y(8)))
		if len(keys) > 0 {
			bubble.Style(s.PaddingEnd(6))
		}
		bubble.Children(func() {
			mygo.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				mygo.Text(title).Style(s.SingleLine(true), s.FixedLineHeight(16))
				for i, key := range keys {
					cap := mygo.Box().Style(s.Height(20), s.MinWidth(20), s.PaddingX(4), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
						t := cur()
						ink := theme.Color(t.Colors.Background)
						return s.Of(s.Radius(t.Geo.RowRadius), s.Background(s.LightDark(ink.Alpha(.20), ink.Alpha(.10))))
					}))
					if i == 0 {
						cap.Style(s.MarginStart(2))
					}
					cap.Children(func() { mygo.Text(key).Style(s.FontWeight(500), s.FixedLineHeight(16), s.SingleLine(true)) })
				}
			})
			if hint != "" {
				mygo.Text(hint).Style(s.FixedLineHeight(16))
			}
		})
	})
}

func tooltipContent(anchor mygo.Element, textFn func() string, p TooltipProps, content func(mygo.Element)) {
	if !anchor.Valid() || textFn == nil {
		return
	}
	c := mygo.Current()
	curTheme := theme.Bound()
	winSize := c.Size()

	mountBubble := func(bubble mygo.Element) {
		var fill s.Color
		bubble.Style(
			s.MaxWidth(func() s.Length { return s.Px(max(0, winSize.Get().Width-8)) }),
			s.Padding(6, 12),
			s.FontSize(func() float32 { return curTheme().Geo.Caption }),
			s.FixedLineHeight(16),
			s.TextColor(func() s.Color { return theme.Color(curTheme().Colors.Background) }),
		).Role(mygo.RoleTooltip).Label(textFn).IgnoreInput(true)
		theme.SurfaceFunc(bubble, func() s.Color {
			fill = theme.Color(curTheme().Colors.Foreground)
			return fill
		}, func() float32 { return curTheme().Geo.ControlRadius })
		if content != nil {
			content(bubble)
		} else {
			bubble.Children(func() { mygo.Text(textFn) })
		}
		bubble.DrawOver(func(pt *mygo.Painter, r mygo.Rect) {
			a := anchor.Bounds()
			side := bubble.AttachedPlacement().Side
			var path mygo.Path
			if side == mygo.SideLeft || side == mygo.SideRight {
				y := max(r.Y+10, min(r.Y+r.H-10, a.Y+a.H/2))
				x, dx := r.X, float32(-4.4)
				if side == mygo.SideLeft {
					x, dx = r.X+r.W, -dx
				}
				path.MoveTo(x, y-5).LineTo(x+dx, y-.8).LineTo(x+dx, y+.8).LineTo(x, y+5)
			} else {
				x := max(r.X+10, min(r.X+r.W-10, a.X+a.W/2))
				y, dy := r.Y, float32(-4.4)
				if side == mygo.SideTop {
					y, dy = r.Y+r.H, -dy
				}
				path.MoveTo(x-5, y).LineTo(x-.8, y+dy).LineTo(x+.8, y+dy).LineTo(x+5, y)
			}
			pt.FillPath(path.Close(), fill)
		})
	}

	mygo.TooltipBase(anchor, textFn, func(tip mygo.Element) {
		if mygo.Untrack(textFn) == "" {
			return
		}
		if p.Side == TooltipAbove {
			mountBubble(tip)
			return
		}
		side := mygo.SideBottom
		if p.Side == TooltipRight {
			side = mygo.SideRight
		}
		// Keep a zero-size sentinel child inside TooltipBase's layer so MyGo
		// does not substitute its default dark bubble, and attach our bubble
		// to a non-anchor proxy box at anchor.Bounds() on the requested side.
		tip.Style(s.Width(0), s.Height(0)).Role(mygo.RoleNone).IgnoreInput(true).Children(func() {
			mygo.Box().Style(s.Width(0), s.Height(0))
		})
		mygo.Overlay(func() {
			a := anchor.Bounds()
			proxy := mygo.Box().Style(
				s.Position(s.Absolute),
				s.Left(a.X), s.Top(a.Y), s.Width(a.W), s.Height(a.H),
			).Role(mygo.RoleNone).AccessHidden(true).IgnoreInput(true)
			mygo.AttachTo(proxy, mygo.Placement{Side: side, Align: s.Center, Offset: 6, EdgeMargin: 4}, mountBubble)
		})
	})
}
