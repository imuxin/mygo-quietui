package document

import (
	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// PictureEdit keeps transient gesture state out of the picture payload.
type PictureEdit struct {
	ReadOnly ui.ReadOnly
	Dragging func() bool
	Selected bool
	Align    func(s.Alignment)
	Crop     func([4]float32)
	Drag     func(mygo.Element, mygo.PointerEvent) bool
	SaveAs   func()
}

func (edit *PictureEdit) actions(start func()) {
	if edit.Crop != nil {
		ui.IconButton("crop", locale.CropImage()).OnClick(start)
	}
	if edit.Align != nil {
		for _, opt := range []struct {
			name  icon.Name
			label string
			a     s.Alignment
		}{{"align-left", locale.AlignImageLeft(), s.Start}, {"align-center", locale.CenterImage(), s.Center}, {"align-right", locale.AlignImageRight(), s.End}} {
			ui.IconButton(opt.name, opt.label).OnClick(func() { edit.Align(opt.a) })
		}
	}
}

// All handles operate in the original bitmap's normalized coordinates.
// Resizing or moving the selection never rewrites the attachment.
func (edit *PictureEdit) cropLayer(bitmap *mygo.Bitmap, initial [4]float32, finish func()) {
	if initial[2] <= initial[0] || initial[3] <= initial[1] {
		initial = [4]float32{0, 0, 1, 1}
	}
	area := mygo.NewSignal(initial)
	layer := mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.ZIndex(10), s.Background(s.Palette.Background)).Focusable().FocusRing(false).Label(locale.ImageCropArea()).AutoFocus()
	apply := func() {
		next := area.Peek()
		finish()
		if next != initial {
			edit.Crop(next)
		}
	}
	layer.OnShortcut(0, mygo.KeyEscape, finish).OnShortcut(0, mygo.KeyEnter, apply)
	layer.OnPressOutside(finish)
	layer.Children(func() {
		mygo.Image(bitmap).Fit(mygo.FillBox).Style(s.Width(s.Fill), s.Height(s.Fill)).IgnoreInput(true)
		var rect mygo.Rect
		mygo.Effect(func() {
			a := area.Get()
			rect = mygo.Rect{X: a[0], Y: a[1], W: a[2] - a[0], H: a[3] - a[1]}
			layer.Repaint()
		})
		layer.DrawOver(func(p *mygo.Painter, r mygo.Rect) {
			x, y, w, h := r.X+r.W*rect.X, r.Y+r.H*rect.Y, r.W*rect.W, r.H*rect.H
			fill := s.RGB(0, 0, 0).Alpha(.48)
			p.Fill(mygo.Rect{X: r.X, Y: r.Y, W: r.W, H: y - r.Y}, fill, 0)
			p.Fill(mygo.Rect{X: r.X, Y: y + h, W: r.W, H: r.Y + r.H - y - h}, fill, 0)
			p.Fill(mygo.Rect{X: r.X, Y: y, W: x - r.X, H: h}, fill, 0)
			p.Fill(mygo.Rect{X: x + w, Y: y, W: r.X + r.W - x - w, H: h}, fill, 0)
			for i := range 4 {
				color := s.RGB(255, 255, 255).Alpha(.7)
				p.Fill(mygo.Rect{X: x + w*float32(i)/3, Y: y, W: 1, H: h}, color, 0)
				p.Fill(mygo.Rect{X: x, Y: y + h*float32(i)/3, W: w, H: 1}, color, 0)
			}
		})
		for i := range 9 {
			x, y := i%3, i/3
			cursor := []s.CursorShape{s.CursorResizeNWSE, s.CursorResizeNS, s.CursorResizeNESW, s.CursorResizeEW, s.CursorGrab, s.CursorResizeEW, s.CursorResizeNESW, s.CursorResizeNS, s.CursorResizeNWSE}[i]
			handle := mygo.Box().Style(s.Position(s.Absolute), s.Cursor(cursor), s.Align(s.Center), s.Justify(s.Center), s.Dynamic(func() s.Attr {
				a := area.Get()
				if i == 4 {
					return s.Of(s.ZIndex(1), s.Left(s.Percent(a[0]*100)), s.Top(s.Percent(a[1]*100)), s.Width(s.Percent((a[2]-a[0])*100)), s.Height(s.Percent((a[3]-a[1])*100)))
				}
				return s.Of(s.ZIndex(2), s.Width(18), s.Height(18), s.Left(s.Percent(100*a[0]+50*float32(x)*(a[2]-a[0]))), s.Top(s.Percent(100*a[1]+50*float32(y)*(a[3]-a[1]))), s.MarginTop(-9), s.MarginStart(-9))
			}))
			if i != 4 {
				handle.Children(func() {
					mygo.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(s.RGB(255, 255, 255)), s.BorderWidth(1), s.BorderColor(s.Palette.Accent)).IgnoreInput(true)
				})
			}
			var start mygo.Point
			var before [4]float32
			var drag bool
			handle.OnPointer(func(ev mygo.PointerEvent) {
				switch ev.Kind {
				case mygo.PointerPress:
					if ev.Button == 0 {
						start = ev.Window
						before = area.Peek()
						drag = true
					}
				case mygo.PointerMove:
					if !drag {
						return
					}
					r := layer.Bounds()
					dx, dy := (ev.Window.X-start.X)/max(1, r.W), (ev.Window.Y-start.Y)/max(1, r.H)
					a := before
					if i == 4 {
						dx = max(-a[0], min(1-a[2], dx))
						dy = max(-a[1], min(1-a[3], dy))
						a[0] += dx
						a[2] += dx
						a[1] += dy
						a[3] += dy
					} else {
						if x == 0 {
							a[0] = max(0, min(a[2]-.04, a[0]+dx))
						} else if x == 2 {
							a[2] = min(1, max(a[0]+.04, a[2]+dx))
						}
						if y == 0 {
							a[1] = max(0, min(a[3]-.04, a[1]+dy))
						} else if y == 2 {
							a[3] = min(1, max(a[1]+.04, a[3]+dy))
						}
					}
					area.Set(a)
				case mygo.PointerCancel:
					if drag {
						area.Set(before)
					}
					drag = false
				case mygo.PointerRelease:
					drag = false
				}
			})
		}
		mygo.Row().Style(s.Position(s.Absolute), s.Top(-44), s.Left(0), s.Gap(4), s.Align(s.Center), s.Background(s.Palette.Background), s.Padding(4), s.Radius(7)).Children(func() {
			ui.Button(locale.Restore(), ui.ButtonProps{Variant: ui.ButtonGhost}).OnClick(func() { area.Set([4]float32{0, 0, 1, 1}) })
			ui.Button(locale.Cancel(), ui.ButtonProps{Variant: ui.ButtonGhost}).OnClick(finish)
			ui.Button(locale.FinishCropping()).OnClick(apply)
		})
	})
}
