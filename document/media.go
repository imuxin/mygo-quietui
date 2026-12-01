package document

import (
	"fmt"
	"math"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	mygo "github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/netimage"
	"github.com/egoist/mygo/ui/video"
	"github.com/imuxin/mygo-quietui/icon"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
)

// Picture retains its source and displays a decoded bitmap, optionally cropped to normalized edges.
// A remote URL with no bitmap offers a load action. Cover offsets use zero for the center.
type Picture struct {
	Source, Alt, Caption string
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
	mygo.Column(v.c).FillWidth().AlignItems(v.b.Align).Gap(4).Children(func() {
		pic.drawImage(v.c, false)
		if pic.Caption != "" {
			mygo.Text(v.c, pic.Caption).FillWidth().TextAlign(v.b.Align).FontSize(12).TextColor(theme.Color(v.t.Colors.MutedForeground)).Selectable()
		}
	})
}
func (pic *Picture) drawImage(c *mygo.Context, cover bool) {
	t := theme.Current(c)
	label := pic.Alt
	if label == "" {
		label = pic.Source
	}
	el := mygo.Box(c).FillWidth().MinWidth(0).Role(mygo.RoleImage).Label(label)
	load := mygo.Local(el, "load image", func() bool { return false })
	bitmap := pic.Bitmap
	if bitmap == nil {
		el.MinHeight(82).Padding(12).Background(theme.Color(t.Colors.Muted))
		if remote(pic.Source) && *load {
			src, err := netimage.Load(c, pic.Source)
			if err != nil {
				el.Children(func() { mygo.Text(c, err.Error()).FontSize(12) })
				return
			}
			bitmap, _ = src.(*mygo.Bitmap)
		}
		if bitmap == nil {
			el.Children(func() {
				mygo.Text(c, pic.Source).TextColor(theme.Color(t.Colors.MutedForeground)).FontSize(12)
				if remote(pic.Source) && !*load {
					if tool(c, "加载图片").Clicked() {
						*load = true
					}
				}
			})
			return
		}
	}
	bw, bh := bitmap.Size()
	src := mygo.Rect{W: float32(bw), H: float32(bh)}
	crop := pic.Crop
	if crop[0] >= 0 && crop[1] >= 0 && crop[2] <= 1 && crop[3] <= 1 && crop[2] > crop[0] && crop[3] > crop[1] {
		src = mygo.Rect{X: float32(bw) * crop[0], Y: float32(bh) * crop[1], W: float32(bw) * (crop[2] - crop[0]), H: float32(bh) * (crop[3] - crop[1])}
	}
	ratio := src.W / src.H
	if cover {
		h := pic.Height
		if h <= 0 {
			h = 140
		}
		el.Height(h)
	} else {
		w := pic.Width
		if w <= 0 {
			w = src.W
		}
		if pic.Height > 0 {
			ratio = w / pic.Height
		}
		el.MaxWidth(w).AspectRatio(ratio)
	}
	radius := float32(4)
	if src.W != float32(bw) || src.H != float32(bh) {
		radius = 0
	}
	el.Children(func() {
		image := mygo.Box(c).Absolute().Left(0).Right(0).Top(0).Bottom(0).Radius(radius).Clip().IgnoreInput(true)
		image.Draw(func(p *mygo.Painter, dst mygo.Rect) {
			part := src
			if cover && dst.W > 0 && dst.H > 0 {
				scale := max(dst.W/part.W, dst.H/part.H)
				w, h := dst.W/scale, dst.H/scale
				part.X += (part.W - w) * max(0, min(1, .5+pic.OffsetX/2))
				part.Y += (part.H - h) * max(0, min(1, .5+pic.OffsetY/2))
				part.W, part.H = w, h
			}
			p.ImageRegion(bitmap, part, dst, mygo.ImageOptions{})
		})
		if cover {
			return
		}
		selectImage := mygo.ButtonBase(c).Absolute().Left(0).Right(0).Top(0).Bottom(0).
			Label("选择图片「" + label + "」").Cursor(mygo.CursorPointer).FocusRing(false)
		viewer := mygo.Local(selectImage, "image viewer", func() pictureViewer { return pictureViewer{} })
		selectImage.Bind(&viewer.opener).ObserveInput(func(e mygo.InputEvent) {
			if e.Kind == mygo.InputPointerDown && e.Button == 0 {
				viewer.selectionPress = true
				viewer.openOnRelease = viewer.opener.Focused(c) && e.Mods&mygo.Shift == 0
			}
			if e.Kind == mygo.InputKeyDown {
				viewer.selectionPress = false
			}
		})
		if !viewer.mounted {
			selectImage.Jump("viewer fade", 0)
		}
		if selectImage.Clicked() && (!viewer.selectionPress || viewer.openOnRelease) {
			viewer.mounted, viewer.open = true, true
			viewer.viewport = mygo.Point{}
			viewer.lastMove = time.Time{}
		}
		viewer.view(c, selectImage, bitmap, src, label)
		selected, hovered := selectImage.Focused(), el.Hovered()
		rim := theme.Color(t.Colors.PaperInk).Alpha(.24)
		if selected {
			rim = theme.Color(t.Colors.Link)
		}
		if selected || hovered {
			outline := mygo.Box(c).Absolute().Left(0).Right(0).Top(0).Bottom(0).Radius(radius).IgnoreInput(true)
			if selected {
				outline.Border(2, rim)
			} else {
				outline.Border(1, theme.Color(t.Colors.PaperInk).Alpha(.16))
			}
		}
		// editor/image.rs places 10pt white dots in 20pt targets, offset 9pt
		// beyond the corner. The hit targets stay mounted throughout a resize.
		for i, side := range []struct{ right, bottom bool }{{false, false}, {true, false}, {false, true}, {true, true}} {
			h := mygo.Box(c).Key(i).Absolute().Size(20, 20).Center().Label("调整图片宽度")
			if side.right == side.bottom {
				h.Cursor(mygo.CursorResizeNWSE)
			} else {
				h.Cursor(mygo.CursorResizeNESW)
			}
			if side.right {
				h.Right(-9)
			} else {
				h.Left(-9)
			}
			if side.bottom {
				h.Bottom(-9)
			} else {
				h.Top(-9)
			}
			if selected || hovered || h.Pressed() {
				h.Children(func() {
					mygo.Box(c).Size(10, 10).Radius(5).Border(1, rim).Background(mygo.RGB(255, 255, 255)).
						Shadow(0, 1, 2, 0, theme.Color(t.Colors.PaperInk).Alpha(.18)).IgnoreInput(true)
				})
			}
			if dx, _, drag := h.Dragged(); drag && dx != 0 {
				if !side.right {
					dx = -dx
				}
				pic.Width = max(48, el.Bounds().W+dx)
				if pic.Height > 0 {
					pic.Height = pic.Width / ratio
				}
			}
		}
	})
}

// pictureViewer keeps the document's crop and bitmap. All magnification and
// pan belong to this modal, independently of the block's displayed size.
type pictureViewer struct {
	opener                        mygo.Handle
	selectionPress, openOnRelease bool
	mounted, open, original       bool
	pressed, moved                bool
	viewport, pixels, pan         mygo.Point
	press, startPan               mygo.Point
	scale                         float32
	lastMove                      time.Time
}

func (s *pictureViewer) fit() {
	vw, vh, w, h := s.viewport.X, s.viewport.Y, s.pixels.X, s.pixels.Y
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
}

func (s *pictureViewer) toggleSize() {
	if s.original {
		s.fit()
	} else {
		s.scale, s.pan, s.original = 1, mygo.Point{}, true
	}
}

func (s *pictureViewer) gesture(e mygo.InputEvent) bool {
	if !s.open {
		return false
	}
	switch e.Kind {
	case mygo.InputScroll:
		// MyGo supplies DIPs for both wheels and touchpads. Positive DY
		// scrolls down the content, opposite GPUI's content translation.
		if e.Mods&(mygo.Ctrl|mygo.Super) != 0 {
			divisor := 400.0
			if e.Mods&mygo.Ctrl != 0 {
				divisor = 100
			}
			factor := float32(1 + math.Abs(float64(e.DY))/divisor)
			if e.DY > 0 {
				factor = 1 / factor
			}
			s.zoom(factor)
		} else {
			s.pan.X -= 3 * e.DX
			s.pan.Y -= 3 * e.DY
			s.clamp()
		}
	case mygo.InputZoom:
		s.zoom(e.Scale)
	case mygo.InputPointerDown:
		if e.Button != 0 {
			return false
		}
		s.press, s.startPan = mygo.Point{X: e.X, Y: e.Y}, s.pan
		s.pressed, s.moved = true, false
	case mygo.InputPointerMove:
		if s.pressed {
			dx, dy := e.X-s.press.X, e.Y-s.press.Y
			s.pan = mygo.Point{X: s.startPan.X + dx, Y: s.startPan.Y + dy}
			s.clamp()
			s.moved = s.moved || dx*dx+dy*dy > 25
		}
	case mygo.InputPointerUp:
		if !s.pressed {
			return false
		}
		s.pressed = false
		if !s.moved && !e.Canceled {
			s.open = false
		}
	default:
		return false
	}
	s.lastMove = e.Time
	return true
}

func (s *pictureViewer) view(c *mygo.Context, opener mygo.Element, bitmap *mygo.Bitmap, src mygo.Rect, label string) {
	if !s.mounted {
		return
	}
	vw, vh := c.Size()
	viewport, pixels := mygo.Point{X: vw, Y: vh}, mygo.Point{X: src.W, Y: src.H}
	if s.viewport != viewport || s.pixels != pixels {
		s.viewport, s.pixels = viewport, pixels
		s.fit()
	}
	to, ease := float32(1), mygo.Easing(cubicOut)
	if !s.open {
		to, ease = 0, mygo.Linear
	}
	alpha := opener.AnimateTo("viewer fade", to, mygo.Animation{Duration: 200 * time.Millisecond, Ease: ease})
	if !s.open && alpha == 0 {
		s.mounted, s.pressed = false, false
		opener.Focus(mygo.FocusOptions{PreventScroll: true})
		return
	}
	t := theme.Current(c)
	keep := true
	mygo.DialogBase(c, &keep, func(back, panel mygo.Element) {
		back.Opacity(alpha).Background(theme.Color(t.Colors.Overlay.WithAlpha(.8)))
		panel.Fill().Clip().Label("图片查看器").Focusable().FocusRing(false).AutoFocus()
		switch {
		case panel.Shortcut(0, mygo.KeyUp), panel.Shortcut(mygo.Cmd, mygo.KeyEqual), panel.Shortcut(mygo.Cmd|mygo.Shift, mygo.KeyEqual):
			s.zoom(1.15)
		case panel.Shortcut(0, mygo.KeyDown), panel.Shortcut(mygo.Cmd, mygo.KeyMinus):
			s.zoom(1 / 1.15)
		case panel.Shortcut(mygo.Cmd, mygo.Key0), panel.Shortcut(mygo.Cmd, mygo.Key1):
			s.toggleSize()
		case panel.Focused() && panel.Shortcut(0, mygo.KeySpace):
			s.fit()
		}
		canvas := mygo.Box(c).Fill().HandleInput(s.gesture).Label("图片画布")
		w, h := src.W*s.scale, src.H*s.scale
		canvas.Children(func() {
			image := mygo.Box(c).Absolute().Size(w, h).Left((vw-w)/2 + s.pan.X).Top((vh-h)/2 + s.pan.Y).
				Role(mygo.RoleImage).Label("查看「" + label + "」").IgnoreInput(true)
			image.Draw(func(p *mygo.Painter, dst mygo.Rect) { p.ImageRegion(bitmap, src, dst, mygo.ImageOptions{}) })
		})
		if w > vw+.5 || h > vh+.5 {
			canvas.Cursor(mygo.CursorGrab)
			if s.pressed {
				canvas.Cursor(mygo.CursorGrabbing)
			}
		}
		s.controls(c, panel)
	})
	if !keep {
		s.open = false
		c.Invalidate()
	}
}

func (s *pictureViewer) controls(c *mygo.Context, panel mygo.Element) {
	t := theme.Current(c)
	target := float32(0)
	if left := s.lastMove.Add(5 * time.Second).Sub(c.Now()); left > 0 {
		target = 1
		c.After(left)
	}
	close := ui.IconButton(c, "x", "关闭查看器", ui.ButtonProps{Variant: ui.ButtonOutline}).Absolute().Right(20).Top(20).Radius(20)
	if close.Clicked() {
		s.open = false
	}
	bar := mygo.Row(c).Absolute().Bottom(20).AlignSelf(mygo.Center).AlignItems(mygo.Center).Height(44).PaddingX(8).Gap(4)
	theme.Surface(bar, theme.Color(t.Colors.Popover), 12)
	theme.ApplyShadow(bar, t.Shadows.Popover)
	bar.Children(func() {
		button := func(glyph icon.Name, name string, disabled bool) bool {
			return ui.IconButton(c, glyph, name, ui.ButtonProps{Variant: ui.ButtonGhost, Size: ui.SizeSM, Disabled: disabled}).Clicked()
		}
		if button("zoom-out", "缩小", s.scale <= .1001) {
			s.zoom(1 / 1.15)
		}
		mygo.Text(c, fmt.Sprintf("%.0f%%", s.scale*100)).MinWidth(40).TextAlign(mygo.Center).FontSize(13).TextColor(theme.Color(t.Colors.Foreground))
		if button("zoom-in", "放大", s.scale >= 4.9999) {
			s.zoom(1.15)
		}
		name := "原始尺寸"
		if s.original {
			name = "适应页面"
		}
		if button("fit-page", name, false) {
			s.toggleSize()
		}
	})
	if close.Hovered() || bar.Hovered() || bar.FocusWithin() || close.FocusVisible() {
		target = 1
	}
	alpha := panel.AnimateTo("viewer controls", target, mygo.Animation{Duration: 200 * time.Millisecond, Ease: cubicOut})
	bar.Opacity(alpha)
	close.Opacity(alpha)
}

func remote(source string) bool {
	return strings.HasPrefix(source, "https://") || strings.HasPrefix(source, "http://")
}

type FileView uint8

const (
	FileCard FileView = iota
	FilePreview
)

// File serves as a card, preview, or inline attachment. Set Data for an embedded file or Source for a video path/URL.
// Poster is an optional real thumbnail, for example the first page of a PDF. Open delegates system file actions to the host.
type File struct {
	Name, Source, MIME string
	Size               int64
	Data               []byte
	Poster             *mygo.Bitmap
	View               FileView
	Open               func(*mygo.Context)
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
	ink := theme.Color(v.t.Colors.Link)
	el := v.chip(f.String(), ink, ink.Alpha(.09))
	if activated(el, mygo.RoleLink, f.Source) {
		if f.Open != nil {
			f.Open(v.c)
		} else if v.state.file == f {
			v.state.file = nil
		} else {
			v.state.file = f
		}
	}
}
func (f *File) draw(v blockView) {
	box := mygo.Column(v.c).FillWidth().MinWidth(0).Radius(6).Border(1, theme.Color(v.t.Colors.Border)).Clip()
	open := mygo.Local(box, "preview", func() bool { return f.View == FilePreview })
	box.Children(func() {
		mygo.Row(v.c).FillWidth().MinWidth(0).Padding(7, 10).Gap(10).Children(func() {
			name := icon.Name("paperclip")
			if f.video() {
				name = "play"
			}
			icon.Glyph(v.c, name, 19, theme.Color(v.t.Colors.Link))
			mygo.Column(v.c).Grow(1).MinWidth(0).Children(func() {
				mygo.Text(v.c, f.String()).FontSize(14).FontWeight(600).TextColor(v.ink)
				size := f.Size
				if size == 0 {
					size = int64(len(f.Data))
				}
				details := strings.ToUpper(strings.TrimPrefix(path.Ext(f.String()), "."))
				if size > 0 {
					details += " · " + byteSize(size)
				}
				mygo.Text(v.c, details).FontSize(12).TextColor(theme.Color(v.t.Colors.MutedForeground))
			})
			if f.Open != nil {
				if tool(v.c, "打开").Clicked() {
					f.Open(v.c)
				}
			}
			label := "预览"
			if *open {
				label = "收起预览"
			}
			if tool(v.c, label).Clicked() {
				*open = !*open
			}
		})
		if *open {
			f.preview(v.renderer)
		}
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
	c := r.c
	switch {
	case f.video():
		f.player(r)
	case f.Poster != nil:
		mygo.Image(c, f.Poster).Label(f.String()).FillWidth().Height(248).Fit(mygo.Contain).Background(theme.Color(r.t.Colors.Muted))
	case f.text() && utf8.Valid(f.Data) && len(f.Data) > 0:
		mygo.Text(c, string(f.Data)).FillWidth().Padding(12).Font("monospace").FontSize(13).TextColor(r.ink).Selectable()
	default:
		mygo.Text(c, f.Source).FillWidth().Padding(10).FontSize(12).TextColor(theme.Color(r.t.Colors.MutedForeground)).Selectable()
	}
}
func (f *File) player(r renderer) {
	box := mygo.Column(r.c).FillWidth().MinWidth(0)
	type playback struct {
		p   *mygo.VideoPlayer
		err error
	}
	state := mygo.Local(box, "playback", func() playback { return playback{} })
	box.OnUnmount(func() {
		if state.p != nil {
			state.p.Close()
			state.p = nil
		}
	})
	box.Children(func() {
		screen := mygo.Box(r.c).FillWidth().Height(164).Clip().AlignItems(mygo.Center).Justify(mygo.Center).Background(mygo.RGB(25, 26, 29))
		screen.Children(func() {
			if state.p != nil {
				mygo.Video(r.c, state.p).Fill().Fit(mygo.Contain)
			} else if f.Poster != nil {
				mygo.Image(r.c, f.Poster).Fill().Fit(mygo.Cover)
			}
		})
		mygo.Row(r.c).Gap(8).Padding(4, 8).Children(func() {
			label := "播放"
			glyph := icon.Name("play")
			if state.p != nil && state.p.Playing() {
				label, glyph = "暂停", "pause"
			}
			if ui.Button(r.c, label, ui.ButtonProps{Icon: glyph, Variant: ui.ButtonGhost, Size: ui.SizeXS}).Clicked() {
				switch {
				case state.p == nil:
					switch {
					case f.OpenVideo != nil:
						state.p, state.err = f.OpenVideo()
					case len(f.Data) > 0:
						state.p, state.err = video.OpenData(f.Data)
					case remote(f.Source):
						state.p, state.err = video.OpenURL(f.Source)
					default:
						state.p, state.err = video.Open(f.Source)
					}
					if state.p != nil {
						state.p.Play()
					}
				case state.p.Playing():
					state.p.Pause()
				default:
					state.p.Play()
				}
			}
			if state.p != nil && state.p.Duration() > 0 {
				total := state.p.Duration()
				seconds := state.p.Position().Seconds()
				mygo.Text(r.c, fmt.Sprintf("%02d:%02d / %02d:%02d", int(seconds)/60, int(seconds)%60, int(total.Seconds())/60, int(total.Seconds())%60)).FontSize(12).TextColor(r.ink)
			}
			if state.err != nil {
				mygo.Text(r.c, state.err.Error()).FontSize(12).TextColor(theme.Color(r.t.Colors.Destructive))
			}
		})
	})
}
