package ui

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
)

// FullscreenHost confines expanded content to one pane. A nil host keeps
// the default window dialog for stand-alone components.
type FullscreenHost struct {
	active *mygo.Signal[*fullscreenView]
	size   mygo.Reader[mygo.Size]
}

type fullscreenView struct {
	open *mygo.Signal[bool]
	draw func(back, panel mygo.Element)
}

// FullscreenArea keeps the document mounted for layout and scroll continuity.
// While a block covers it, only that document stops accepting input. Neighbouring
// panes, window controls and navigation keep their normal focus behaviour.
func FullscreenArea(body func(*FullscreenHost)) mygo.Element {
	area := mygo.Column().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0), s.MinWidth(0), s.Overflow(s.Clip))
	h := &FullscreenHost{active: mygo.NewSignal[*fullscreenView](nil), size: area.Size()}
	covered := func() bool { return h.active.Get() != nil }
	area.Children(func() {
		mygo.Column().Style(s.Width(s.Fill), s.Grow(1), s.Basis(0), s.MinHeight(0), s.MinWidth(0)).IgnoreInput(covered).AccessHidden(covered).Children(func() { body(h) })
		mygo.DynamicOn(h.active.Get, func(view *fullscreenView) {
			if view == nil {
				return
			}
			back := mygo.Column().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Bottom(0), s.Overflow(s.Clip), s.ZIndex(1))
			back.Children(func() {
				panel := mygo.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Overflow(s.Clip)).Role(mygo.RoleRegion).Focusable().FocusRing(false)
				panel.AutoFocus(mygo.FocusOptions{PreventScroll: true})
				panel.OnKey(func(k mygo.KeyEvent) bool {
					if k.Mods != 0 || k.Key != mygo.KeyEscape {
						return false
					}
					view.open.Set(false)
					return true
				})
				panel.Children(func() { view.draw(back, panel) })
			})
		})
	})
	return area
}

func (h *FullscreenHost) Size() mygo.Reader[mygo.Size] {
	if h == nil {
		return mygo.Current().Size()
	}
	return h.size
}

// Close dismisses only the expanded block, keeping the underlying page mounted.
func (h *FullscreenHost) Close() {
	if h != nil {
		if view := h.active.Peek(); view != nil {
			view.open.Set(false)
		}
	}
}

// Bind uses the same content builder as DialogBase. The opening block owns
// its lifetime, so navigation also removes the view.
func (h *FullscreenHost) Bind(open *mygo.Signal[bool], draw func(back, panel mygo.Element)) {
	if h == nil {
		mygo.DialogBase(open, draw)
		return
	}
	cur := theme.Bound()
	view := &fullscreenView{open: open, draw: func(back, panel mygo.Element) { theme.WithScope(cur, func() { draw(back, panel) }) }}
	release := func() {
		if h.active.Peek() == view {
			h.active.Set(nil)
		}
	}
	mygo.Watch(open.Get, func(on, _ bool) {
		if !on {
			release()
			return
		}
		if prev := h.active.Peek(); prev != nil && prev != view {
			prev.open.Set(false)
		}
		h.active.Set(view)
	})
	mygo.OnCleanup(release)
}
