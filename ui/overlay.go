package ui

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
)

// PopoverProps places a form panel under its trigger, aligned to the start or end.
// The default width is 288 points. AriaLabel names the nonmodal dialog.
type PopoverProps struct {
	Width     float32
	AlignEnd  bool
	AriaLabel string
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
	if p.AlignEnd {
		place.Align = s.End
	}
	c := mygo.Current()
	curTheme := theme.Bound()
	winSize := c.Size()
	mygo.PopoverBase(anchor, open, func(panel mygo.Element) {
		t := mygo.Untrack(curTheme)
		preferred := p.Width
		if preferred <= 0 {
			preferred = 288
		}
		panel.Style(
			s.Direction(s.Vertical),
			s.Width(func() s.Length { return s.Px(min(preferred, max(0, winSize.Get().Width-16))) }),
			s.TextColor(theme.Color(t.Colors.Foreground)),
			s.FontSize(t.Geo.Body),
			theme.ShadowAttr(t.Shadows.Popover),
		).Role(mygo.RoleDialog).Label(p.AriaLabel)
		theme.Surface(panel, theme.Color(t.Colors.Popover), t.Geo.ControlRadius)
		anchor.Controls(panel)
		ScrollArea(nil, body, ScrollAreaProps{Padding: 16, Radius: t.Geo.ControlRadius}).
			Style(s.Gap(16), s.MinHeight(0))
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

func quietDialog(open *mygo.Signal[bool], title string, p DialogProps, alert bool) {
	if open == nil {
		return
	}
	c := mygo.Current()
	curTheme := theme.Bound()
	winSize := c.Size()
	mygo.DialogBase(open, func(back, panel mygo.Element) {
		t := mygo.Untrack(curTheme)
		back.Style(s.Background(theme.Color(t.Colors.Overlay)))
		role, width, titleSize, titleLine, headerGap := mygo.RoleDialog, float32(448), t.Geo.Body, t.Geo.Body, float32(8)
		if alert {
			role, width, titleSize, titleLine, headerGap = mygo.RoleAlertDialog, 512, 18, 28, 6
		}
		if p.Width > 0 {
			width = p.Width
		}
		panel.Style(
			s.Direction(s.Vertical),
			s.Width(func() s.Length { return s.Px(min(width, max(0, winSize.Get().Width-16))) }),
			s.MaxHeight(func() s.Length { return s.Px(max(0, winSize.Get().Height-16)) }),
			s.Padding(24), s.Gap(24),
			s.FontSize(t.Geo.Body), s.TextColor(theme.Color(t.Colors.Foreground)),
			theme.ShadowAttr(t.Shadows.Dialog),
		).Role(role).Label(title).Description(p.Description)
		theme.Surface(panel, theme.Color(t.Colors.Popover), t.Geo.CardRadius)
		closable := !alert && !p.HideClose
		if title != "" || p.Description != "" {
			header := mygo.Column().Style(s.Gap(headerGap))
			if closable {
				header.Style(s.PaddingEnd(32))
			}
			header.Children(func() {
				if title != "" {
					mygo.Text(title).Role(mygo.RoleHeading).Level(2).Style(
						s.FontSize(titleSize), s.FixedLineHeight(titleLine),
					)
				}
				if p.Description != "" {
					mygo.Text(p.Description).Style(
						s.FixedLineHeight(20), s.TextColor(theme.Color(t.Colors.MutedForeground)),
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
			label := controlName(p.CloseLabel, "关闭")
			IconButton("x", label, ButtonProps{Variant: ButtonGhost, Size: SizeSM}).
				Style(s.Position(s.Absolute), s.Top(16), s.Right(16)).
				OnClick(func() { open.Set(false) })
		}
	})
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
	if !anchor.Valid() || textFn == nil {
		return
	}
	c := mygo.Current()
	curTheme := theme.Bound()
	winSize := c.Size()
	mygo.TooltipBase(anchor, textFn, func(tip mygo.Element) {
		if mygo.Untrack(textFn) == "" {
			return
		}
		t := mygo.Untrack(curTheme)
		fill := theme.Color(t.Colors.Foreground)
		tip.Style(
			s.MaxWidth(func() s.Length { return s.Px(max(0, winSize.Get().Width-8)) }),
			s.Padding(6, 12),
			s.FontSize(t.Geo.Caption),
			s.FixedLineHeight(16),
			s.TextColor(theme.Color(t.Colors.Background)),
		).Label(textFn)
		theme.Surface(tip, fill, t.Geo.ControlRadius)
		tip.Children(func() { mygo.Text(textFn) })
		tip.DrawOver(func(p *mygo.Painter, r mygo.Rect) {
			a := anchor.Bounds()
			side := tip.AttachedPlacement().Side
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
			p.FillPath(path.Close(), fill)
		})
	})
}
