package document

import (
	"fmt"
	"math"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
	"github.com/egoist/mygo/ui/video"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Picture retains its source and displays a decoded bitmap, optionally cropped to normalized edges.
// A remote URL with no bitmap offers a load action. Cover offsets use zero for the center.
type Picture struct {
	Fullscreen           *ui.FullscreenHost
	Edit                 *PictureEdit
	Source, Alt, Caption string
	Share                float32
	OnSize               func(width, height, share float32)
	Bitmap               *mygo.Bitmap
	Width, Height        float32
	Crop                 [4]float32
	OffsetX, OffsetY     float32
}

// DecodePicture reads the formats supported by MyGo's native bitmap decoder.
func DecodePicture(source string, data []byte) (*Picture, error) {
	b, err := mygo.DecodeBitmap(data)
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", source, err)
	}
	return &Picture{Source: source, Bitmap: b}, nil
}

func (pic *Picture) draw(v blockView) {
	mygo.Column().Style(style.Width(style.Fill), style.Align(v.b.Align), style.Gap(4)).Children(func() {
		host := pic.Fullscreen
		if host == nil && v.reader != nil {
			host = v.reader.Fullscreen
		}
		pic.drawImage(false, host)
		if pic.Caption != "" {
			mygo.Text(pic.Caption).Style(
				style.Width(style.Fill), style.TextAlign(v.b.Align), style.FontSize(12),
				style.TextColor(func() style.Color { return theme.Color(v.theme().Colors.MutedForeground) }),
			).Selectable()
		}
	})
}

func (pic *Picture) drawImage(cover bool, host *ui.FullscreenHost) {
	getTheme := theme.Bound()
	label := pic.Alt
	if label == "" {
		label = pic.Source
	}
	load := mygo.NewSignal(false)
	var netReader mygo.Reader[mygo.ImageSource]
	resolveBitmap := func() *mygo.Bitmap {
		if pic.Bitmap != nil {
			return pic.Bitmap
		}
		if remote(pic.Source) && load.Get() {
			if netReader == nil {
				netReader = netimage.Load(pic.Source)
			}
			if src := netReader.Get(); src != nil {
				if bmp, ok := src.(*mygo.Bitmap); ok {
					return bmp
				}
			}
		}
		return nil
	}

	mygo.DynamicOn(resolveBitmap, func(bitmap *mygo.Bitmap) {
		el := mygo.Box().Style(style.Width(style.Fill), style.MinWidth(0)).Role(mygo.RoleImage).Label(label)
		if bitmap == nil {
			el.Style(
				style.MinHeight(82),
				style.Padding(12),
				style.Background(func() style.Color { return theme.Color(getTheme().Colors.Muted) }),
			).Children(func() {
				mygo.Text(pic.Source).Style(
					style.TextColor(func() style.Color { return theme.Color(getTheme().Colors.MutedForeground) }),
					style.FontSize(12),
				)
				if remote(pic.Source) {
					mygo.Show(func() bool { return !load.Get() }, func() {
						tool(locale.LoadImage()).OnClick(func() {
							load.Set(true)
						})
					})
				}
			})
			return
		}

		bw, bh := bitmap.Size()
		src := mygo.Rect{W: float32(bw), H: float32(bh)}
		crop := pic.Crop
		if crop[0] >= 0 && crop[1] >= 0 && crop[2] <= 1 && crop[3] <= 1 && crop[2] > crop[0] && crop[3] > crop[1] {
			src = mygo.Rect{X: float32(bw) * crop[0], Y: float32(bh) * crop[1], W: float32(bw) * (crop[2] - crop[0]), H: float32(bh) * (crop[3] - crop[1])}
		}
		baseRatio := src.W / src.H
		widthSig := mygo.NewSignal(pic.Width)
		share := mygo.NewSignal(pic.Share)
		heightSig := mygo.NewSignal(pic.Height)

		if cover {
			h := pic.Height
			if h <= 0 {
				h = 140
			}
			el.Style(style.Height(h))
		} else {
			el.Style(
				style.Width(func() style.Length {
					if share.Get() > 0 {
						return style.Percent(100 * share.Get())
					}
					return style.Fill
				}), style.MaxWidth(func() float32 {
					if share.Get() > 0 {
						return 1e6
					}
					w := widthSig.Get()
					if w <= 0 {
						return src.W
					}
					return w
				}),
				style.AspectRatio(func() float32 {
					w := widthSig.Get()
					if w <= 0 {
						w = src.W
					}
					if h := heightSig.Get(); h > 0 {
						return w / h
					}
					return baseRatio
				}),
			)
		}

		radius := float32(4)
		if src.W != float32(bw) || src.H != float32(bh) {
			radius = 0
		}

		elHovered := mygo.NewSignal(false)
		if !cover {
			el.OnHover(elHovered.Set)
		}

		el.Children(func() {
			image := mygo.Box().Style(
				style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(0), style.Bottom(0),
				style.Radius(radius), style.Overflow(style.Clip),
			).IgnoreInput(true)
			image.Draw(func(p *mygo.Painter, dst mygo.Rect) {
				part := src
				if cover && dst.W > 0 && dst.H > 0 {
					part = coverRegion(src, dst, pic.OffsetX, pic.OffsetY)
				}
				p.ImageRegion(bitmap, part, dst, mygo.ImageOptions{})
			})
			if cover {
				return
			}

			viewer := newPictureViewer(getTheme)
			var selectImage mygo.Element
			selectImage = mygo.ButtonBase().Style(
				style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(0), style.Bottom(0),
				style.Cursor(style.CursorDefault),
			).Label(locale.SelectPicture(label)).FocusRing(false)
			viewer.opener = selectImage
			cropping := mygo.NewSignal(false)
			dragged := false
			if pic.Edit != nil {
				if pic.Edit.ReadOnly != nil {
					mygo.Watch(pic.Edit.ReadOnly.Active, func(on, _ bool) {
						if on {
							cropping.Set(false)
						}
					})
				}
				if pic.Edit.Drag != nil {
					selectImage.OnPointer(func(e mygo.PointerEvent) { dragged = !pic.Edit.ReadOnly.Active() && pic.Edit.Drag(selectImage, e) })
				}
				mygo.Show(cropping, func() { pic.Edit.cropLayer(bitmap, pic.Crop, func() { cropping.Set(false); selectImage.Focus() }) })
			}
			readOnly := func() bool { return pic.Edit != nil && pic.Edit.ReadOnly.Active() }
			chosen := mygo.NewSignal(pic.Edit != nil && pic.Edit.Selected)
			selectedBeforePress := func() bool { return chosen.Peek() && selectImage.Focused() }
			selectImage.ObserveInput(func(e mygo.InputEvent) {
				if e.Kind == mygo.InputPointerDown && e.Button == 0 {
					viewer.selectionPress = true
					viewer.openOnRelease = (readOnly() || e.Clicks >= 2 || selectedBeforePress()) && e.Mods&mygo.Shift == 0
				}
				if e.Kind == mygo.InputKeyDown {
					viewer.selectionPress = false
				}
			}).OnClick(func() {
				if !dragged {
					chosen.Set(true)
				}
				if !dragged && (!viewer.selectionPress || viewer.openOnRelease) {
					viewer.openViewer()
				}
			})

			viewer.mount(host, selectImage, bitmap, src, label)

			moving := func() bool { return pic.Edit != nil && pic.Edit.Dragging != nil && pic.Edit.Dragging() }
			if chosen.Peek() {
				selectImage.AutoFocus()
			}
			overTools := false
			el.OnPressOutside(func() {
				if !overTools {
					chosen.Set(false)
				}
			})
			var cancelResize func()
			selectImage.OnShortcut(0, mygo.KeyEscape, func() {
				if cancelResize != nil {
					cancelResize()
				}
				chosen.Set(false)
			})
			mygo.Watch(selectImage.Focused, func(on, _ bool) {
				if on {
					chosen.Set(true)
				}
			})
			selected := func() bool {
				return !viewer.mounted.Get() && !moving() && !cropping.Get() && chosen.Get() && !readOnly()
			}
			if pic.OnSize != nil {
				mygo.Show(selected, func() {
					mygo.AttachTo(el, mygo.Placement{Side: mygo.SideTop, Align: style.Center, Offset: 8, EdgeMargin: 8}, func(panel mygo.Element) {
						panel.OnHover(func(on bool) { overTools = on })
						mygo.OnCleanup(func() { overTools = false })
						panel.Children(func() {
							ui.Toolbar(func() {
								if pic.Edit != nil {
									pic.Edit.actions(func() { cropping.Set(true) })
								}
								for _, percent := range []int{25, 50, 75, 100} {
									ui.Button(fmt.Sprintf("%d%%", percent), ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM}).OnClick(func() {
										pic.Share = float32(percent) / 100
										share.Set(pic.Share)
										pic.OnSize(pic.Width, pic.Height, pic.Share)
										selectImage.Focus()
									})
								}
								if pic.Edit != nil && pic.Edit.SaveAs != nil {
									ui.IconButton("download", locale.SaveImageAs()).OnClick(pic.Edit.SaveAs)
								}
								ui.IconButton("maximize", locale.ViewOriginal()).OnClick(viewer.openViewer)
							})
						})
					})
				})
			}
			rimColor := func() style.Color {
				if selected() {
					return theme.Color(getTheme().Colors.Link)
				}
				return theme.Color(getTheme().Colors.PaperInk).Alpha(.24)
			}

			mygo.Show(func() bool { return !moving() && !cropping.Get() && (selected() || elHovered.Get()) }, func() {
				mygo.Box().Style(
					style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(0), style.Bottom(0),
					style.Radius(radius),
					style.Dynamic(func() style.Attr {
						if selected() {
							return style.Of(style.BorderWidth(2), style.BorderColor(rimColor()))
						}
						return style.Of(style.BorderWidth(1), style.BorderColor(theme.Color(getTheme().Colors.PaperInk).Alpha(.16)))
					}),
				).IgnoreInput(true)
			})

			// editor/image.rs places 10pt white dots in 20pt targets, offset 9pt
			// beyond the corner. The hit targets stay mounted throughout a resize.
			for i, side := range []struct{ right, bottom bool }{{false, false}, {true, false}, {false, true}, {true, true}} {
				side := side
				cursor := style.CursorResizeNESW
				if side.right == side.bottom {
					cursor = style.CursorResizeNWSE
				}
				attrs := []style.Attr{
					style.Position(style.Absolute), style.Align(style.Center), style.Justify(style.Center),
					style.Width(20), style.Height(20), style.Cursor(cursor),
				}
				if side.right {
					attrs = append(attrs, style.Right(-9))
				} else {
					attrs = append(attrs, style.Left(-9))
				}
				if side.bottom {
					attrs = append(attrs, style.Bottom(-9))
				} else {
					attrs = append(attrs, style.Top(-9))
				}
				pressed := mygo.NewSignal(false)
				var startWinX, startW, oldW, oldH, oldShare float32
				var dragging bool
				cancel := func() {
					if !dragging {
						return
					}
					dragging = false
					pressed.Set(false)
					pic.Width, pic.Height, pic.Share = oldW, oldH, oldShare
					widthSig.Set(oldW)
					heightSig.Set(oldH)
					share.Set(oldShare)
				}
				mygo.Watch(mygo.Current().WindowActive().Get, func(on, _ bool) {
					if !on {
						cancel()
					}
				})

				h := mygo.Box().Key(i).Style(attrs...).Label(locale.ResizeImage())
				if pic.Edit != nil {
					pic.Edit.ReadOnly.Lock(h)
				}
				h.OnPointer(func(e mygo.PointerEvent) {
					switch e.Kind {
					case mygo.PointerPress:
						if e.Button != 0 {
							return
						}
						selectImage.Focus(mygo.FocusOptions{PreventScroll: true})
						cancelResize = cancel
						oldW, oldH, oldShare = pic.Width, pic.Height, pic.Share
						dragging = true
						startWinX = e.Window.X
						startW = el.LayoutBounds().W
						pressed.Set(true)
					case mygo.PointerMove:
						if !dragging {
							return
						}
						dx := e.Window.X - startWinX
						if !side.right {
							dx = -dx
						}
						curRatio := baseRatio
						if pic.Height > 0 && pic.Width > 0 {
							curRatio = pic.Width / pic.Height
						}
						w := max(48, startW+dx)
						pic.Share = 0
						share.Set(0)
						pic.Width = w
						widthSig.Set(w)
						if pic.Height > 0 {
							pic.Height = w / curRatio
							heightSig.Set(pic.Height)
						}
					case mygo.PointerRelease, mygo.PointerCancel:
						if e.Kind == mygo.PointerCancel {
							cancel()
							return
						}
						if dragging && pic.OnSize != nil && e.Kind == mygo.PointerRelease && (oldW != pic.Width || oldH != pic.Height || oldShare != pic.Share) {
							pic.OnSize(pic.Width, pic.Height, pic.Share)
						}
						dragging = false
						pressed.Set(false)
					}
				})
				h.Children(func() {
					mygo.Show(func() bool {
						return !readOnly() && !moving() && !cropping.Get() && (selected() || elHovered.Get()) || pressed.Get()
					}, func() {
						mygo.Box().Style(
							style.Width(10), style.Height(10), style.Radius(5),
							style.BorderWidth(1), style.BorderColor(rimColor),
							style.Background(style.RGB(255, 255, 255)),
							style.Shadow(func() style.BoxShadow {
								return style.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: theme.Color(getTheme().Colors.PaperInk).Alpha(.18)}
							}),
						).IgnoreInput(true)
					})
				})
			}
		})
	})
}

// pictureViewer keeps the document's crop and bitmap. All magnification and
// pan belong to this modal, independently of the block's displayed size.
type pictureViewer struct {
	getTheme                      func() *token.Theme
	opener                        mygo.Element
	selectionPress, openOnRelease bool
	openedAt                      time.Time
	mounted                       *mygo.Signal[bool]
	open                          *mygo.Signal[bool]
	rev                           *mygo.Signal[uint64]
	pressedSig                    *mygo.Signal[bool]
	controlsVisible               *mygo.Signal[bool]
	alpha                         *mygo.Animated
	original                      bool
	pressed, moved                bool
	viewport, pixels, pan         mygo.Point
	press, startPan               mygo.Point
	scale                         float32
	cancelHide                    func()
}

func newPictureViewer(getTheme func() *token.Theme) *pictureViewer {
	return &pictureViewer{
		getTheme:        getTheme,
		mounted:         mygo.NewSignal(false),
		open:            mygo.NewSignal(false),
		rev:             mygo.NewSignal[uint64](0),
		pressedSig:      mygo.NewSignal(false),
		controlsVisible: mygo.NewSignal(false),
		alpha:           mygo.NewAnimated(0, mygo.Animation{Duration: 200 * time.Millisecond, Ease: cubicOut}),
		scale:           1,
	}
}

func (s *pictureViewer) bump() { s.rev.Set(s.rev.Peek() + 1) }

func (s *pictureViewer) openViewer() {
	s.openedAt = mygo.Current().Now()
	s.viewport = mygo.Point{}
	s.pressed, s.moved = false, false
	s.pressedSig.Set(false)
	s.controlsVisible.Set(false)
	if s.cancelHide != nil {
		s.cancelHide()
		s.cancelHide = nil
	}
	s.mounted.Set(true)
	s.open.Set(true)
	s.alpha.Jump(0)
	s.alpha.Animate(1, mygo.Animation{Duration: 200 * time.Millisecond, Ease: cubicOut})
}

func (s *pictureViewer) closeViewer() {
	if !s.open.Peek() {
		return
	}
	s.open.Set(false)
	s.pressed = false
	s.pressedSig.Set(false)
	if s.cancelHide != nil {
		s.cancelHide()
		s.cancelHide = nil
	}
	s.alpha.Animate(0, mygo.Animation{Duration: 200 * time.Millisecond, Ease: mygo.Linear})
}

func (s *pictureViewer) markActivity() {
	c := mygo.Current()
	s.controlsVisible.Set(true)
	if s.cancelHide != nil {
		s.cancelHide()
	}
	s.cancelHide = c.After(5*time.Second, func() {
		s.cancelHide = nil
		s.controlsVisible.Set(false)
	})
}

func (s *pictureViewer) fitState() {
	vw, vh, w, h := s.viewport.X, s.viewport.Y, s.pixels.X, s.pixels.Y
	if vw <= 0 || vh <= 0 || w <= 0 || h <= 0 {
		return
	}
	s.pan, s.original = mygo.Point{}, false
	if h/w > 2.4 && h >= vh && w > 400 {
		s.scale = min(520, .95*vw) / w
		s.pan.Y = (h*s.scale - vh) / 2
		return
	}
	cap := float32(1)
	if min(w, h) < 400 {
		cap = 2.55
	} else if min(w, h) < 800 {
		cap = 2
	}
	s.scale = min(cap, .95*vw/w, .9*vh/h)
}

func (s *pictureViewer) fit() {
	s.fitState()
	s.bump()
}

func (s *pictureViewer) clamp() {
	x := max(0, (s.pixels.X*s.scale-s.viewport.X)/2)
	y := max(0, (s.pixels.Y*s.scale-s.viewport.Y)/2)
	s.pan.X, s.pan.Y = max(-x, min(x, s.pan.X)), max(-y, min(y, s.pan.Y))
}

func (s *pictureViewer) zoom(factor float32) {
	old := s.scale
	s.scale = max(.1, min(5, old*factor))
	s.pan.X *= s.scale / old
	s.pan.Y *= s.scale / old
	s.original = false
	s.clamp()
	s.bump()
}

func (s *pictureViewer) toggleSize() {
	if s.original {
		s.fit()
	} else {
		s.scale, s.pan, s.original = 1, mygo.Point{}, true
		s.bump()
	}
}

func (s *pictureViewer) mount(host *ui.FullscreenHost, opener mygo.Element, bitmap *mygo.Bitmap, src mygo.Rect, label string) {
	paneSize := host.Size()
	mygo.OnCleanup(func() {
		if s.cancelHide != nil {
			s.cancelHide()
			s.cancelHide = nil
		}
	})

	// Unmount dialog and restore focus once the exit fade finishes.
	mygo.Watch(func() bool {
		return s.mounted.Get() && !s.open.Get() && s.alpha.Get() == 0
	}, func(done, _ bool) {
		if done {
			s.mounted.Set(false)
			s.pressed = false
			s.pressedSig.Set(false)
			opener.Focus(mygo.FocusOptions{PreventScroll: true})
		}
	})

	mygo.Show(s.mounted, func() {
		sz := paneSize.Peek()
		s.viewport = mygo.Point{X: sz.Width, Y: sz.Height}
		s.pixels = mygo.Point{X: src.W, Y: src.H}
		s.fitState()

		mygo.Watch(paneSize.Get, func(sz, _ mygo.Size) {
			vp := mygo.Point{X: sz.Width, Y: sz.Height}
			if vp != s.viewport {
				s.viewport = vp
				s.fit()
			}
		})

		dialogOpen := mygo.NewSignal(true)
		mygo.Watch(dialogOpen.Get, func(keep, prev bool) {
			if !keep && prev {
				s.closeViewer()
				if s.mounted.Peek() {
					dialogOpen.Set(true)
				}
			}
		})

		host.Bind(dialogOpen, func(back, panel mygo.Element) {
			back.Style(
				mygo.LiveOpacity(s.alpha),
				style.Background(func() style.Color { return theme.Color(s.getTheme().Colors.Overlay.WithAlpha(.8)) }),
			)
			panel.Style(
				style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip),
			).Label(locale.ImageViewer()).Focusable().FocusRing(false).AutoFocus()

			panel.OnShortcut(0, mygo.KeyEscape, s.closeViewer)
			panel.OnShortcut(0, mygo.KeyUp, func() { s.zoom(1.15); s.markActivity() })
			panel.OnShortcut(mygo.Cmd, mygo.KeyEqual, func() { s.zoom(1.15); s.markActivity() })
			panel.OnShortcut(mygo.Cmd|mygo.Shift, mygo.KeyEqual, func() { s.zoom(1.15); s.markActivity() })
			panel.OnShortcut(0, mygo.KeyDown, func() { s.zoom(1 / 1.15); s.markActivity() })
			panel.OnShortcut(mygo.Cmd, mygo.KeyMinus, func() { s.zoom(1 / 1.15); s.markActivity() })
			panel.OnShortcut(mygo.Cmd, mygo.Key0, func() { s.toggleSize(); s.markActivity() })
			panel.OnShortcut(mygo.Cmd, mygo.Key1, func() { s.toggleSize(); s.markActivity() })
			panel.OnShortcut(0, mygo.KeySpace, func() {
				if panel.Focused() {
					s.fit()
					s.markActivity()
				}
			})

			canvas := mygo.Box().Style(
				style.Width(style.Fill), style.Height(style.Fill),
				style.Cursor(func() style.CursorShape {
					s.rev.Get()
					sz := paneSize.Get()
					w, h := src.W*s.scale, src.H*s.scale
					if w > sz.Width+.5 || h > sz.Height+.5 {
						if s.pressedSig.Get() {
							return style.CursorGrabbing
						}
						return style.CursorGrab
					}
					return style.CursorDefault
				}),
			).Label(locale.ImageCanvas())

			canvas.OnScroll(func(e mygo.ScrollEvent) bool {
				if !s.open.Peek() {
					return false
				}
				dx, dy := e.Distance()
				if e.Mods&(mygo.Ctrl|mygo.Super) != 0 {
					divisor := 400.0
					if e.Mods&mygo.Ctrl != 0 {
						divisor = 100
					}
					factor := float32(1 + math.Abs(float64(dy))/divisor)
					if dy > 0 {
						factor = 1 / factor
					}
					s.zoom(factor)
				} else {
					s.pan.X -= 3 * dx
					s.pan.Y -= 3 * dy
					s.clamp()
					s.bump()
				}
				s.markActivity()
				return true
			}).OnPinch(func(p mygo.Pinch) {
				if !s.open.Peek() {
					return
				}
				s.zoom(p.Scale)
				s.markActivity()
			}).OnPointer(func(e mygo.PointerEvent) {
				if !s.open.Peek() {
					return
				}
				switch e.Kind {
				case mygo.PointerPress:
					if e.Button != 0 {
						return
					}
					s.press, s.startPan = mygo.Point{X: e.X, Y: e.Y}, s.pan
					s.pressed, s.moved = true, false
					s.pressedSig.Set(true)
					s.markActivity()
				case mygo.PointerMove:
					if s.pressed {
						dx, dy := e.X-s.press.X, e.Y-s.press.Y
						s.pan = mygo.Point{X: s.startPan.X + dx, Y: s.startPan.Y + dy}
						s.clamp()
						s.moved = s.moved || dx*dx+dy*dy > 25
						s.bump()
					}
					s.markActivity()
				case mygo.PointerRelease:
					if !s.pressed {
						return
					}
					s.pressed = false
					s.pressedSig.Set(false)
					if !s.moved && mygo.Current().Now().Sub(s.openedAt) > 300*time.Millisecond {
						s.closeViewer()
					}
				case mygo.PointerCancel:
					s.pressed = false
					s.pressedSig.Set(false)
				}
			}).OnPointerMove(func(_, _ float32) {
				if s.open.Peek() {
					s.markActivity()
				}
			})

			canvas.Children(func() {
				image := mygo.Box().Style(
					style.Position(style.Absolute),
					style.Left(func() float32 {
						s.rev.Get()
						return (paneSize.Get().Width-src.W*s.scale)/2 + s.pan.X
					}),
					style.Top(func() float32 {
						s.rev.Get()
						return (paneSize.Get().Height-src.H*s.scale)/2 + s.pan.Y
					}),
					style.Width(func() float32 { s.rev.Get(); return src.W * s.scale }),
					style.Height(func() float32 { s.rev.Get(); return src.H * s.scale }),
				).Role(mygo.RoleImage).Label(locale.ViewPicture(label)).IgnoreInput(true)
				image.Draw(func(p *mygo.Painter, dst mygo.Rect) {
					p.ImageRegion(bitmap, src, dst, mygo.ImageOptions{})
				})
			})

			s.mountControls()
		})
	})
}

func (s *pictureViewer) mountControls() {
	closeHovered := mygo.NewSignal(false)
	barHovered := mygo.NewSignal(false)
	var closeBtn, bar mygo.Element

	controlsHidden := func() bool {
		return !s.controlsVisible.Get() && !closeHovered.Get() && !barHovered.Get() &&
			!(bar.Valid() && bar.FocusWithin()) && !(closeBtn.Valid() && closeBtn.FocusVisible())
	}

	ctrlAlpha := mygo.AnimateTo(func() float32 {
		if !controlsHidden() {
			return 1
		}
		return 0
	}, mygo.Animation{Duration: 200 * time.Millisecond, Ease: cubicOut})

	closeBtn = ui.IconButton("x", locale.CloseViewer(), ui.ButtonProps{Variant: ui.ButtonOutline}).Style(
		style.Position(style.Absolute), style.Right(20), style.Top(20), style.Radius(20),
		mygo.LiveOpacity(ctrlAlpha),
	).IgnoreInput(controlsHidden).OnHover(closeHovered.Set).OnClick(s.closeViewer)

	mygo.Row().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(20), style.Justify(style.Center)).PassThrough(true).Children(func() {
		bar = mygo.Row().Style(
			style.Align(style.Center), style.Height(44), style.Padding(0, 8, 0, 8), style.Gap(4),
			mygo.LiveOpacity(ctrlAlpha),
			style.Dynamic(func() style.Attr { return theme.ShadowAttr(s.getTheme().Shadows.Popover) }),
		).IgnoreInput(controlsHidden).OnHover(barHovered.Set)
	})
	theme.SurfaceFunc(bar,
		func() style.Color { return theme.Color(s.getTheme().Colors.Popover) },
		func() float32 { return 12 },
	)
	bar.Children(func() {
		ui.IconButton("zoom-out", locale.ZoomOut(), ui.ButtonProps{
			Variant:      ui.ButtonGhost,
			Size:         ui.SizeSM,
			DisabledWhen: func() bool { s.rev.Get(); return s.scale <= .1001 },
		}).OnClick(func() { s.zoom(1 / 1.15); s.markActivity() })

		mygo.Text(func() string {
			s.rev.Get()
			return fmt.Sprintf("%.0f%%", s.scale*100)
		}).Style(
			style.MinWidth(40), style.TextAlign(style.Center), style.FontSize(13),
			style.TextColor(func() style.Color { return theme.Color(s.getTheme().Colors.Foreground) }),
		)

		ui.IconButton("zoom-in", locale.ZoomIn(), ui.ButtonProps{
			Variant:      ui.ButtonGhost,
			Size:         ui.SizeSM,
			DisabledWhen: func() bool { s.rev.Get(); return s.scale >= 4.9999 },
		}).OnClick(func() { s.zoom(1.15); s.markActivity() })

		ui.IconButton("fit-page", locale.ActualSize(), ui.ButtonProps{
			Variant: ui.ButtonGhost,
			Size:    ui.SizeSM,
		}).Label(func() string {
			s.rev.Get()
			if s.original {
				return locale.FitToPage()
			}
			return locale.ActualSize()
		}).OnClick(func() { s.toggleSize(); s.markActivity() })
	})
}

func remote(source string) bool {
	return strings.HasPrefix(source, "https://") || strings.HasPrefix(source, "http://")
}

type FileView uint8

const (
	FileCard FileView = iota
	FilePreview
	FileInline
)

// File serves as a card, preview, or inline attachment. Set Data for an embedded file or Source for a video path/URL.
// Poster is an optional real thumbnail, for example the first page of a PDF. Open delegates system file actions to the host.
type File struct {
	Name, Source, MIME string
	Size               int64
	Data               []byte
	Poster             *mygo.Bitmap
	View               FileView
	OnView             func(FileView)
	Open               func()
	SaveAs             func()
	// OpenVideo supplies a decoder to the view. It owns and closes the returned player on unmount.
	OpenVideo func() (*mygo.VideoPlayer, error)
}

func (f *File) String() string {
	if f.Name != "" {
		return f.Name
	}
	return path.Base(f.Source)
}

func (f *File) video() bool {
	if f.OpenVideo != nil || strings.HasPrefix(f.MIME, "video/") {
		return true
	}
	switch strings.ToLower(path.Ext(f.String())) {
	case ".mp4", ".mov", ".m4v", ".webm":
		return true
	}
	return false
}

func (f *File) text() bool {
	if strings.HasPrefix(f.MIME, "text/") {
		return true
	}
	switch strings.ToLower(path.Ext(f.String())) {
	case ".txt", ".md", ".csv", ".json", ".xml", ".go":
		return true
	}
	return false
}

func (f *File) inline(v *inlineView) {
	inkFn := func() style.Color { return theme.Color(v.theme().Colors.Link) }
	fillFn := func() style.Color { return inkFn().Alpha(.09) }
	el := v.chip(func() string { return f.String() }, inkFn, fillFn)
	activateElement(el, mygo.RoleLink, f.Source, func() {
		if f.Open != nil {
			f.Open()
		} else if v.state.file.Peek() == f {
			v.state.file.Set(nil)
		} else {
			v.state.file.Set(f)
		}
	})
}

func (f *File) draw(v blockView) {
	if f.View == FileInline {
		RichText{{Object: f}}.View()
		return
	}
	open := mygo.NewSignal(f.View == FilePreview)
	box := mygo.Column().Style(
		style.Width(style.Fill), style.MinWidth(0), style.Radius(6), style.BorderWidth(1),
		style.BorderColor(func() style.Color { return theme.Color(v.theme().Colors.Border) }),
		style.Overflow(style.Clip),
	)
	box.Group().Style(style.MaxWidth(func() float32 {
		if open.Get() {
			return 1e6
		}
		return 400
	}))
	box.Children(func() {
		mygo.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.MinHeight(64), style.Padding(7, 14), style.Gap(10), style.Align(style.Center)).Children(func() {
			name := icon.Name("file-text")
			if f.video() {
				name = "play"
			}
			icon.Glyph(name, 28, style.Transparent).Style(
				style.TextColor(func() style.Color { return theme.Color(v.theme().Colors.Link) }),
			)
			mygo.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
				mygo.Text(f.String()).Style(style.FontSize(14), style.FontWeight(600), style.TextColor(v.inkColor))
				size := f.Size
				if size == 0 {
					size = int64(len(f.Data))
				}
				details := byteSize(size)
				mygo.Text(details).Style(
					style.FontSize(12),
					style.TextColor(func() style.Color { return theme.Color(v.theme().Colors.MutedForeground) }),
				)
			})
			if f.Open != nil || f.SaveAs != nil {
				mygo.Row().Style(style.Align(style.Center), style.Gap(3), style.Opacity(0), style.GroupHover(style.Opacity(1)), style.GroupFocusWithin(style.Opacity(1))).Children(func() {
					if f.SaveAs != nil {
						ui.IconButton("download", locale.SaveTo()).OnClick(f.SaveAs)
					}
					if f.Open != nil {
						ui.IconButton("folder-open", locale.Open()).OnClick(f.Open)
					}
				})
			}
			ui.IconButton("eye", locale.Preview(), ui.ButtonProps{Variant: ui.ButtonGhost, SelectedWhen: open.Get}).Label(func() string {
				if open.Get() {
					return locale.HidePreview()
				}
				return locale.Preview()
			}).OnClick(func() {
				open.Set(!open.Peek())
				if f.OnView != nil {
					if open.Peek() {
						f.OnView(FilePreview)
					} else {
						f.OnView(FileCard)
					}
				}
			})
		})
		mygo.Show(open, func() {
			f.preview(v.renderer)
		})
	})
}

func byteSize(n int64) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func (f *File) preview(r renderer) {
	switch {
	case f.video():
		f.player(r)
	case f.Poster != nil:
		mygo.Image(f.Poster).Fit(mygo.Contain).Label(f.String()).Style(
			style.Width(style.Fill), style.Height(248),
			style.Background(func() style.Color { return theme.Color(r.theme().Colors.Muted) }),
		)
	case f.text() && utf8.Valid(f.Data) && len(f.Data) > 0:
		mygo.Text(string(f.Data)).Style(
			style.Width(style.Fill), style.Padding(12), style.Font("monospace"), style.FontSize(13),
			style.TextColor(r.inkColor),
		).Selectable()
	default:
		mygo.Text(f.Source).Style(
			style.Width(style.Fill), style.Padding(10), style.FontSize(12),
			style.TextColor(func() style.Color { return theme.Color(r.theme().Colors.MutedForeground) }),
		).Selectable()
	}
}

func (f *File) player(r renderer) {
	playerSig := mygo.NewSignal[*mygo.VideoPlayer](nil)
	errSig := mygo.NewSignal[error](nil)
	mygo.OnCleanup(func() {
		if p := playerSig.Peek(); p != nil {
			p.Close()
			playerSig.Set(nil)
		}
	})
	box := mygo.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	box.Children(func() {
		screen := mygo.Box().Style(
			style.Width(style.Fill), style.Height(164), style.Overflow(style.Clip),
			style.Align(style.Center), style.Justify(style.Center),
			style.Background(style.RGB(25, 26, 29)),
		)
		screen.Children(func() {
			mygo.DynamicOn(playerSig.Get, func(p *mygo.VideoPlayer) {
				if p != nil {
					mygo.Video(p).Fit(mygo.Contain).Style(style.Width(style.Fill), style.Height(style.Fill))
				} else if f.Poster != nil {
					mygo.Image(f.Poster).Fit(mygo.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
				}
			})
		})
		mygo.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Gap(8), style.Padding(4, 8)).Children(func() {
			isPlaying := func() bool {
				p := playerSig.Get()
				return p != nil && p.Playing()
			}
			playLabel := func() string {
				if isPlaying() {
					return locale.Pause()
				}
				return locale.Play()
			}
			playBtn := ui.Button("", ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeXS}).Label(playLabel)
			playBtn.Style(style.Width(style.Auto), style.PaddingStart(6), style.PaddingEnd(8))
			playBtn.Children(func() {
				mygo.DynamicOn(isPlaying, func(playing bool) {
					glyph := icon.Name("play")
					if playing {
						glyph = "pause"
					}
					icon.Glyph(glyph, 12, style.Color{}).AccessHidden(true)
				})
				mygo.Text(playLabel).Style(style.SingleLine(true))
			}).OnClick(func() {
				p := playerSig.Peek()
				switch {
				case p == nil:
					var err error
					switch {
					case f.OpenVideo != nil:
						p, err = f.OpenVideo()
					case len(f.Data) > 0:
						p, err = video.OpenData(f.Data)
					case remote(f.Source):
						p, err = video.OpenURL(f.Source)
					default:
						p, err = video.Open(f.Source)
					}
					errSig.Set(err)
					if p != nil {
						playerSig.Set(p)
						p.Play()
					}
				case p.Playing():
					p.Pause()
				default:
					p.Play()
				}
			})
			mygo.Show(func() bool {
				p := playerSig.Get()
				return p != nil && p.Duration() > 0
			}, func() {
				p := playerSig.Peek()
				position := mygo.NewSignal[float64](0).OwnedWrite()
				mygo.Watch(func() float64 { return p.Position().Seconds() }, func(pos, _ float64) { position.Set(pos) })
				ui.Slider(position, 0, mygo.Untrack(p.Duration).Seconds(), ui.SliderProps{AriaLabel: locale.PlaybackPosition()}).Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).OnChange(func() { p.Seek(time.Duration(position.Peek() * float64(time.Second))) })
				mygo.Text(func() string {
					p := playerSig.Get()
					if p == nil || p.Duration() <= 0 {
						return ""
					}
					total := p.Duration()
					seconds := p.Position().Seconds()
					return fmt.Sprintf("%02d:%02d / %02d:%02d", int(seconds)/60, int(seconds)%60, int(total.Seconds())/60, int(total.Seconds())%60)
				}).Style(style.FontSize(12), style.TextColor(r.inkColor))
			})
			mygo.Show(func() bool { return errSig.Get() != nil }, func() {
				mygo.Text(func() string {
					if err := errSig.Get(); err != nil {
						return err.Error()
					}
					return ""
				}).Style(
					style.FontSize(12),
					style.TextColor(func() style.Color { return theme.Color(r.theme().Colors.Destructive) }),
				)
			})
		})
	})
}
