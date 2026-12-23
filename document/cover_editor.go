package document

import (
	"fmt"
	"math/rand/v2"
	"sync"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// CoverEditor keeps document storage in the host. A source change replaces
// the image, while adjusting its position only changes the crop preview.
type CoverEditor struct {
	ReadOnly ui.ReadOnly
	Bitmap   *mygo.Signal[*mygo.Bitmap]
	Offset   *mygo.Signal[mygo.Point]
	Choose   func(preset string)
	Upload   func()
	Move     func(mygo.Point)
}

func (c CoverEditor) Add() {
	open := mygo.NewSignal(false)
	btn := ui.Button(locale.AddCover(), ui.ButtonProps{Variant: ui.ButtonGhost, Icon: "image", Size: ui.SizeTool}).Style(s.Height(28), s.AlignSelf(s.Center))
	btn.OnClick(func() { open.Set(true) })
	c.picker(btn, open, s.Start)
}

func (c CoverEditor) Banner() {
	frame := mygo.Box().Group().Style(s.Width(s.Fill), s.Height(func() float32 { return min(400, mygo.Current().Size().Get().Height*.27) }), s.Overflow(s.Clip), s.NoShrink(true))
	moving, held, moved := mygo.NewSignal(false), mygo.NewSignal(false), mygo.NewSignal(false)
	draft := mygo.NewSignal(c.Offset.Peek())
	cancel := func() { held.Set(false); moving.Set(false) }
	if c.ReadOnly != nil {
		mygo.Watch(c.ReadOnly.Active, func(on, _ bool) {
			if on {
				cancel()
			}
		})
	}
	frame.Children(func() {
		image := mygo.Box().Label(locale.DocumentCover()).Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0), s.Background(s.Palette.Surface), s.When(moving, s.Cursor(s.CursorGrab)), s.When(held, s.Cursor(s.CursorGrabbing)))
		var bitmap *mygo.Bitmap
		var offset, origin, initial, travel mygo.Point
		mygo.Effect(func() {
			bitmap = c.Bitmap.Get()
			offset = c.Offset.Get()
			if moving.Get() {
				offset = draft.Get()
			}
			image.Repaint()
		})
		image.Draw(func(p *mygo.Painter, r mygo.Rect) {
			if bitmap == nil || r.W <= 0 || r.H <= 0 {
				return
			}
			w, h := bitmap.Size()
			src := mygo.Rect{W: float32(w), H: float32(h)}
			scale := max(r.W/src.W, r.H/src.H)
			travel = mygo.Point{X: max(0, src.W*scale-r.W), Y: max(0, src.H*scale-r.H)}
			p.ImageRegion(bitmap, coverRegion(src, r, offset.X, offset.Y), r, mygo.ImageOptions{})
		})
		image.OnPointer(func(ev mygo.PointerEvent) {
			if !moving.Peek() {
				return
			}
			switch ev.Kind {
			case mygo.PointerPress:
				if ev.Button == 0 {
					held.Set(true)
					origin = ev.Window
					initial = draft.Peek()
				}
			case mygo.PointerMove:
				if held.Peek() {
					d := initial
					if travel.X > .5 {
						d.X = min(1, max(-1, initial.X-2*(ev.Window.X-origin.X)/travel.X))
					}
					if travel.Y > .5 {
						d.Y = min(1, max(-1, initial.Y-2*(ev.Window.Y-origin.Y)/travel.Y))
					}
					draft.Set(d)
					moved.Set(true)
				}
			case mygo.PointerRelease, mygo.PointerCancel:
				held.Set(false)
			}
		})
		mygo.Show(func() bool { return moving.Get() && !moved.Get() }, func() {
			mygo.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Right(0), s.Align(s.Center), s.Justify(s.Center)).IgnoreInput(true).Children(func() {
				mygo.Text(locale.DragToRepositionTheImage()).Style(s.FontSize(12), s.Padding(6, 12), s.Background(s.RGBA(0, 0, 0, .62)), s.TextColor(s.Hex("#ffffff")), s.Radius(8))
			})
		})
		tools := mygo.Row().Style(s.Position(s.Absolute), s.Bottom(8), s.Right(20), s.Gap(6), s.Align(s.Center))
		c.ReadOnly.Hide(tools)
		tools.Children(func() {
			mygo.Show(moving, func() {
				ui.Button(locale.Cancel(), ui.ButtonProps{Size: ui.SizeSM, Variant: ui.ButtonOutline, AriaLabel: locale.CancelAdjustment()}).OnClick(cancel)
				ui.Button(locale.ConfirmAction(), ui.ButtonProps{Size: ui.SizeSM, AriaLabel: locale.ApplyAdjustment()}).OnClick(func() { c.Move(draft.Peek()); cancel() })
			}, func() {
				open, menu := mygo.NewSignal(false), mygo.NewSignal(false)
				btn := ui.Menu(menu, locale.EditCover(), []ui.MenuItem{
					{Label: locale.ChooseImage(), Icon: "image", OnSelect: func() { open.Set(true) }},
					{Label: locale.RepositionImage(), Icon: "move", OnSelect: func() { draft.Set(c.Offset.Peek()); moved.Set(false); moving.Set(true) }},
					{Label: locale.RemoveCover(), Icon: "trash-2", OnSelect: func() { c.Choose("") }},
				}, ui.MenuProps{AlignEnd: true})
				btn.Style(s.Height(28), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1)), s.When(open, s.Opacity(1)), s.When(menu, s.Opacity(1)))
				c.picker(btn, open, s.End)
			})
		})
	})
}

func coverRegion(src, dst mygo.Rect, x, y float32) mygo.Rect {
	scale := max(dst.W/src.W, dst.H/src.H)
	w, h := dst.W/scale, dst.H/scale
	src.X += (src.W - w) * min(1, max(0, .5+x/2))
	src.Y += (src.H - h) * min(1, max(0, .5+y/2))
	src.W, src.H = w, h
	return src
}

var coverThumbs sync.Map

func thumb(name string) *mygo.Bitmap {
	if b, ok := coverThumbs.Load(name); ok {
		return b.(*mygo.Bitmap)
	}
	b := PresetCover("covers/thumb/" + name)
	if b != nil {
		coverThumbs.Store(name, b)
	}
	return b
}
func (c CoverEditor) picker(btn mygo.Element, open *mygo.Signal[bool], align s.Alignment) {
	artPopover(btn, open, locale.ChooseCover(), 540, 520, align, func() {
		local := mygo.NewSignal(false)
		mygo.Row().Style(s.Width(s.Fill), s.Height(44), s.NoShrink(true), s.Align(s.Center), s.Gap(18), s.PaddingX(16)).Children(func() {
			for i, label := range []string{locale.Gallery(), locale.Upload()} {
				active := func() bool { return local.Get() == (i == 1) }
				b := mygo.ButtonBase().Label(label).Style(s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.TextColor(s.Palette.TextMuted), s.When(active, s.TextColor(s.Palette.Text), s.BorderWidth(0, 0, 2, 0), s.BorderColor(s.Palette.Text)))
				b.Children(func() { mygo.Text(label).Style(s.FontSize(13), s.FontWeight(500)) })
				b.OnClick(func() { local.Set(i == 1) })
			}
			mygo.Box().Style(s.Grow(1))
			mygo.Show(func() bool { return !local.Get() }, func() {
				ui.Button(locale.Random(), ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, Icon: "shuffle", AriaLabel: locale.RandomCover()}).Style(s.AlignSelf(s.Center)).OnClick(func() {
					r := coverGroups[rand.IntN(len(coverGroups))]
					c.Choose(fmt.Sprintf("covers/%s-%d.jpg", r.prefix, 1+rand.IntN(r.count)))
				})
			})
			ui.Button(locale.Remove(), ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeTool, AriaLabel: locale.RemoveCover()}).Style(s.AlignSelf(s.Center)).OnClick(func() { open.Set(false); c.Choose("") })
		})
		ui.Separator()
		mygo.Show(local, func() {
			mygo.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(12), s.Padding(12)).Children(func() {
				ui.Button(locale.UploadImage()).Style(s.Width(270), s.MaxWidth(s.Fill), s.AlignSelf(s.Center)).OnClick(func() { open.Set(false); c.Upload() })
				mygo.Text(locale.ForBestResultsUseA2000400()).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
			})
		}, func() {
			ui.ScrollArea(nil, func() {
				for _, r := range coverGroups {
					panel := mygo.Column().Style(s.Width(s.Fill), s.Gap(9), s.NoShrink(true))
					panel.Children(func() {
						mygo.Text(locale.Text(r.name)).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(s.Palette.TextMuted))
						mygo.Box().Style(s.Width(s.Fill), s.Columns(s.Repeat(4, s.Fr(1))), s.Gap(12)).Children(func() {
							for i := range r.count {
								name := fmt.Sprintf("%s-%d.jpg", r.prefix, i+1)
								b := mygo.ButtonBase().Label(fmt.Sprintf("%s %d", locale.Text(r.name), i+1)).Style(s.Width(s.Fill), s.Height(64), s.MinWidth(0), s.Radius(6), s.Overflow(s.Clip), s.Cursor(s.CursorPointer), s.Hover(s.Opacity(.82)))
								b.Children(func() { mygo.Image(thumb(name)).Style(s.Width(s.Fill), s.Height(s.Fill)).IgnoreInput(true) })
								b.OnClick(func() { c.Choose("covers/" + name) })
							}
						})
					})
				}
			}, ui.ScrollAreaProps{Padding: 16, Radius: 10, AriaLabel: locale.CoverGallery(), ContainScroll: true}).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(18))
		})
	})
}
