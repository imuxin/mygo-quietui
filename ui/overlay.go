package ui

import (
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

type popoverOpenKey struct{}

// Popover binds anchor's activation to a padded panel. Pass the button itself
// without separately toggling open on its click. A nil open stores the flag on
// anchor. The native popover places its tab stops after anchor, flips at a window
// edge, and dismisses on Escape or an outside press.
func Popover(c *mygo.Context, open *bool, anchor mygo.Element, body func(), props ...PopoverProps) mygo.Element {
	if !c.Valid() || !anchor.Valid() {
		return mygo.Element{}
	}
	if open == nil {
		open = mygo.Local(anchor, popoverOpenKey{}, func() bool { return false })
	}
	if anchor.IsDisabled() {
		*open = false
	} else if anchor.Clicked() {
		*open = !*open
	}
	anchor.HasPopup(mygo.PopupDialog)
	p, t := controlOption(props), theme.Current(c)
	panel := mygo.PopoverBase(c, anchor, open, func(panel mygo.Element) {
		if p.AlignEnd {
			panel.AttachTo(anchor, mygo.AnchorBottomEnd, mygo.AnchorTopEnd)
		}
		width, _ := c.Size()
		preferred := p.Width
		if preferred <= 0 {
			preferred = 288
		}
		panel.Column().Width(min(preferred, max(0, width-16))).AttachEdgeMargin(8).Margin(4, 0, 0, 0).
			Role(mygo.RoleDialog).Label(p.AriaLabel).TextColor(theme.Color(t.Colors.Foreground)).FontSize(t.Geo.Body)
		theme.Surface(panel, theme.Color(t.Colors.Popover), t.Geo.ControlRadius)
		theme.ApplyShadow(panel, t.Shadows.Popover)
		ScrollArea(c, nil, body, ScrollAreaProps{Padding: 16, Radius: t.Geo.ControlRadius}).Gap(16).MinHeight(0).Shrink(1)
	})
	anchor.Expanded(*open)
	if panel.Valid() {
		anchor.Controls(panel)
	}
	return panel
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
// or a backdrop click. A nil flag leaves the dialog closed.
func Dialog(c *mygo.Context, open *bool, title string, props ...DialogProps) mygo.Element {
	return quietDialog(c, open, title, controlOption(props), false)
}

// AlertDialog shows a question answered by its footer. It has an alert-dialog
// role, a larger heading and no close button. Escape and a backdrop click cancel.
func AlertDialog(c *mygo.Context, open *bool, title string, props ...DialogProps) mygo.Element {
	return quietDialog(c, open, title, controlOption(props), true)
}

func quietDialog(c *mygo.Context, open *bool, title string, p DialogProps, alert bool) mygo.Element {
	if !c.Valid() || open == nil || !*open {
		return mygo.Element{}
	}
	t := theme.Current(c)
	return mygo.DialogBase(c, open, func(back, panel mygo.Element) {
		back.Background(theme.Color(t.Colors.Overlay))
		role, width, titleSize, titleLine, headerGap := mygo.RoleDialog, float32(448), t.Geo.Body, t.Geo.Body, float32(8)
		if alert {
			role, width, titleSize, titleLine, headerGap = mygo.RoleAlertDialog, 512, 18, 28, 6
		}
		if p.Width > 0 {
			width = p.Width
		}
		vw, vh := c.Size()
		panel.Column().Role(role).Label(title).Description(p.Description).Width(min(width, max(0, vw-16))).MaxHeight(max(0, vh-16)).
			Padding(24).Gap(24).FontSize(t.Geo.Body).TextColor(theme.Color(t.Colors.Foreground))
		theme.Surface(panel, theme.Color(t.Colors.Popover), t.Geo.CardRadius)
		theme.ApplyShadow(panel, t.Shadows.Dialog)
		closable := !alert && !p.HideClose
		if title != "" || p.Description != "" {
			header := mygo.Column(c).Gap(headerGap)
			if closable {
				header.PaddingEnd(32)
			}
			header.Children(func() {
				if title != "" {
					mygo.Text(c, title).Role(mygo.RoleHeading).Level(2).FontSize(titleSize).FixedLineHeight(titleLine)
				}
				if p.Description != "" {
					mygo.Text(c, p.Description).FixedLineHeight(20).TextColor(theme.Color(t.Colors.MutedForeground))
				}
			})
		}
		if p.Body != nil {
			ScrollArea(c, nil, p.Body, ScrollAreaProps{Padding: 4}).Margin(-4).Shrink(1).MinHeight(0)
		}
		if p.Footer != nil {
			mygo.Row(c).Wrap().Gap(8).Justify(mygo.End).Shrink(0).Children(p.Footer)
		}
		if closable {
			label := controlName(p.CloseLabel, "关闭")
			if IconButton(c, "x", label, ButtonProps{Variant: ButtonGhost, Size: SizeSM}).Absolute().Top(16).Right(16).Clicked() {
				*open = false
			}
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
func Tooltip(c *mygo.Context, anchor mygo.Element, text string, props ...TooltipProps) mygo.Element {
	if !c.Valid() || !anchor.Valid() || text == "" {
		return mygo.Element{}
	}
	anchor.Description(text)
	p, t := controlOption(props), theme.Current(c)
	return mygo.TooltipBase(c, anchor, func(tip mygo.Element) {
		vw, _ := c.Size()
		fill := theme.Color(t.Colors.Foreground)
		tip.MaxWidth(max(0, vw-8)).Padding(6, 12).FontSize(t.Geo.Caption).FixedLineHeight(16).TextColor(theme.Color(t.Colors.Background)).Label(text)
		theme.Surface(tip, fill, t.Geo.ControlRadius)
		switch p.Side {
		case TooltipAbove:
			tip.AttachTo(anchor, mygo.AnchorTop, mygo.AnchorBottom).Margin(0, 0, 10, 0)
		case TooltipRight:
			tip.AttachTo(anchor, mygo.AnchorRight, mygo.AnchorLeft).Margin(0, 0, 0, 10)
		default:
			tip.AttachTo(anchor, mygo.AnchorBottom, mygo.AnchorTop).Margin(10, 0, 0, 0)
		}
		tip.Children(func() { mygo.Text(c, text) })
		a := anchor.Bounds()
		tip.DrawOver(func(p *mygo.Painter, r mygo.Rect) {
			_, side := tip.AttachedAnchors()
			var path mygo.Path
			if side == mygo.AnchorLeft || side == mygo.AnchorRight {
				y := max(r.Y+10, min(r.Y+r.H-10, a.Y+a.H/2))
				x, dx := r.X, float32(-4.4)
				if side == mygo.AnchorRight {
					x, dx = r.X+r.W, -dx
				}
				path.MoveTo(x, y-5).LineTo(x+dx, y-.8).LineTo(x+dx, y+.8).LineTo(x, y+5)
			} else {
				x := max(r.X+10, min(r.X+r.W-10, a.X+a.W/2))
				y, dy := r.Y, float32(-4.4)
				if side == mygo.AnchorBottom {
					y, dy = r.Y+r.H, -dy
				}
				path.MoveTo(x-5, y).LineTo(x-.8, y+dy).LineTo(x+.8, y+dy).LineTo(x+5, y)
			}
			p.FillPath(path.Close(), fill)
		})
	})
}
