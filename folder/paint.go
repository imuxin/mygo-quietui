package folder

import (
	"github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/token"
)

type material struct {
	look                                                     *token.Theme
	paper, glass, ink, tint, highlight, caption, base, muted style.Color
	paperShadow, shadowInk                                   style.Color
	shadowAtRest, highlightAtRest, lightResponse             float32
	chips                                                    [3]style.Color
}

func materialOf(t *token.Theme) material {
	c := &t.Colors
	// Quiet's neutral edge ink is black on light paper and white on dark
	// paper. Its luminance interpolates the two source shadow strengths and
	// lets a custom theme choose intermediate contrast without a mode test.
	edge := t.Shadows.Frame.Ring.WithAlpha(1)
	r, g, b, _ := edge.ToSRGB()
	bright := (.2126*float32(r) + .7152*float32(g) + .0722*float32(b)) / 255
	shadow := t.Shadows.Sheet.Layers[0].Color.WithAlpha(1)
	m := material{look: t, paper: theme.Color(c.Paper), glass: theme.Color(c.GlassTint), ink: theme.Color(c.PaperInk), tint: theme.Color(edge),
		highlight: theme.Color(c.GlassHighlight.WithAlpha(1)), highlightAtRest: c.GlassHighlight.A, lightResponse: 1 - bright,
		caption: theme.Color(c.MutedForeground), base: theme.Color(c.Background), muted: theme.Color(c.Muted),
		paperShadow: theme.Color(shadow.Alpha(.07 + (.30-.07)*bright)), shadowInk: theme.Color(shadow), shadowAtRest: .06 + (.35-.06)*bright}
	for i, color := range [...]int{2, 5, 7} {
		m.chips[i] = theme.Color(c.Chips[color].Fill)
	}
	return m
}

func buildRearPath(path *mygo.Path, r mygo.Rect, lift float32) *mygo.Path {
	x, y, w, h := r.X, r.Y+lift, r.W, r.H
	tab, top := x+.40*w, y+.06*h
	return path.Reset().MoveTo(x, y+h-18).LineTo(x, y+18).QuadTo(x, y, x+18, y).
		LineTo(tab-22, y).CubeTo(tab-6, y, tab-2, top, tab+14, top).
		LineTo(x+w-18, top).QuadTo(x+w, top, x+w, top+18).
		LineTo(x+w, y+h-18).QuadTo(x+w, y+h, x+w-18, y+h).
		LineTo(x+18, y+h).QuadTo(x, y+h, x, y+h-18).Close()
}

func buildFrontEdge(path *mygo.Path, r mygo.Rect, f pose) *mygo.Path {
	x, w := r.X, r.W
	yl, yr := r.Y+f.lift+f.yl, r.Y+f.lift+f.yr
	left, right, step := x+f.inset, x+w-f.inset, x+.44*w
	return path.Reset().MoveTo(left, yl+18).QuadTo(left, yl, left+18, yl).LineTo(step-16, yl).
		CubeTo(step+6, yl, step+6, yr, step+26, yr).LineTo(right-18, yr).
		QuadTo(right, yr, right, yr+18)
}

func drawGlass(p *mygo.Painter, r mygo.Rect, f pose, m material, edgePath, frontPath *mygo.Path) {
	x, y, w, bottom := r.X, r.Y+f.yr+f.lift, r.W, r.Y+r.H+f.lift
	lift := -f.lift / 4
	shadow := mygo.Rect{X: x + 6, Y: y + 10, W: w - 12, H: bottom - y - 10}
	// GPUI gives its shader a Gaussian sigma. MyGo's CSS blur is twice sigma.
	p.Shadow(shadow, 18, 0, 8+6*lift, 2*(22+10*lift), -2, m.shadowInk.Alpha(m.shadowAtRest+.04*lift*m.lightResponse))
	edge := buildFrontEdge(edgePath, r, f)
	front := buildFrontEdge(frontPath, r, f)
	front.LineTo(x+w, bottom-18).QuadTo(x+w, bottom, x+w-18, bottom).
		LineTo(x+18, bottom).QuadTo(x, bottom, x, bottom-18).Close()
	p.FillPathGradient(front, mygo.LinearGradient{Angle: 180, From: m.glass.Alpha(.78), To: m.glass.Alpha(.97), End: .42})
	p.FillPathGradient(front, mygo.LinearGradient{Angle: 180, From: m.tint.Alpha(.012), To: m.tint.Alpha(.035)})
	p.StrokePath(front, 1, m.tint.Alpha(.07))
	p.StrokePath(edge, 1.5, m.highlight.Alpha(m.highlightAtRest+.15*unit(f.open)*m.lightResponse))
}

func (f *folderMotion) draw(p *mygo.Painter, r mygo.Rect, pages []Document, m material) {
	pose := f.pose(r.H)
	back := buildRearPath(&f.rearBuf, r, pose.lift)
	p.FillPathGradient(back, mygo.LinearGradient{Angle: 180, From: m.tint.Alpha(.11), To: m.tint.Alpha(.07)})
	for i := len(pages) - 1; i >= 0; i-- {
		doc := pages[i]
		s := f.sheetOn(r, i, doc.ID)
		titleOnly := i == 0 && len(doc.Lines) == 0 && len(doc.Rows) == 0 && doc.Image == nil && doc.Thumbnail == nil
		drawPaper(p, s, doc.ID, i > 0 || titleOnly, titleOnly, m)
		if i == 0 {
			drawPreview(p, s.bounds(), doc, 12, 10, m)
		}
	}
	drawGlass(p, r, pose, m, &f.edgeBuf, &f.frontBuf)
}

func drawPreview(p *mygo.Painter, r mygo.Rect, doc Document, pad, radius float32, m material) {
	if r.W <= pad*2 || r.H <= pad {
		return
	}
	p.Clip(r, radius, func() {
		// Quiet clips overflowing blocks at the paper edge, including its bottom padding.
		inner := mygo.Rect{X: r.X + pad, Y: r.Y + pad, W: r.W - 2*pad, H: r.H - pad}
		p.Clip(inner, 0, func() {
			_, titleH := p.RichText(inner.X, inner.Y, inner.W, mygo.Span{Text: doc.Title, Style: style.Of(style.FontSize(14), style.FontWeight(700), style.TextColor(m.ink))})
			y := inner.Y + max(20, titleH) + 8
			if doc.Thumbnail != nil {
				body := mygo.Rect{X: inner.X, Y: y, W: inner.W, H: max(0, r.Y+r.H-pad-y)}
				if body.H > 0 {
					p.Clip(body, 0, func() { doc.Thumbnail(p, body, m.look) })
				}
				return
			}
			if doc.Image != nil {
				width, height := doc.Image.Size()
				if width > 0 && height > 0 {
					const scale = .28 // Quiet's thumb_style::SCALE
					w := inner.W
					if doc.Kind == Note {
						y += 16 * scale
						w = min(w, min(690, float32(width))*scale)
					}
					h := w * float32(height) / float32(width)
					if doc.Kind == Board {
						h = min(h, max(0, inner.Y+inner.H-pad-y))
					}
					picture := mygo.Rect{X: inner.X, Y: y, W: w, H: h}
					p.Clip(picture, 10*scale, func() { p.Image(doc.Image, picture, mygo.Contain) })
					y += h + 6
				}
			}
			switch doc.Kind {
			case Database:
				drawTable(p, inner.X, y, inner.W, doc.Rows, m)
			case Board:
				if doc.Image == nil {
					drawBoard(p, inner.X, y, inner.W, doc.Lines, m)
				}
			default:
				bodyStyle := style.Of(style.FontSize(9), style.TextColor(m.ink))
				for _, paragraph := range doc.Lines {
					if y >= inner.Y+inner.H {
						break
					}
					_, h := p.RichText(inner.X, y, inner.W, mygo.Span{Text: paragraph, Style: bodyStyle})
					y += h + 5
				}
			}
		})
	})
}

func drawTable(p *mygo.Painter, x, y, w float32, rows [][2]string, m material) {
	const rowHeight = 18
	cellStyle := style.Of(style.FontSize(9), style.TextColor(m.ink))
	borderInk := m.tint.Alpha(.12)
	for i, cells := range rows {
		r := mygo.Rect{X: x, Y: y + float32(i)*rowHeight, W: w, H: rowHeight}
		if i == 0 {
			p.Fill(r, m.muted, 0)
		}
		p.Border(r, borderInk, .65, 0)
		p.Line(x+.60*w, r.Y, x+.60*w, r.Y+rowHeight, .65, borderInk)
		for j, cell := range cells {
			left, width := x, w*.60
			if j == 1 {
				left, width = x+width, w-width
			}
			p.Clip(mygo.Rect{X: left + 4, Y: r.Y, W: max(1, width-8), H: rowHeight}, 0, func() {
				p.RichText(left+4, r.Y+2, 0, mygo.Span{Text: cell, Style: cellStyle})
			})
		}
	}
}

func drawBoard(p *mygo.Painter, x, y, w float32, notes []string, m material) {
	points := [...]mygo.Point{{X: .04, Y: .06}, {X: .54, Y: .30}, {X: .13, Y: .60}}
	n := min(len(notes), len(points))
	lineInk := m.tint.Alpha(.35)
	for i := 1; i < n; i++ {
		a, b := points[i-1], points[i]
		p.StrokePolyline([][2]float32{
			{x + (a.X+.18)*w, y + (a.Y+.08)*w},
			{x + (b.X+.18)*w, y + (b.Y+.08)*w},
		}, 1.25, lineInk)
	}
	noteStyle := style.Of(style.FontSize(9), style.FontWeight(500), style.TextColor(m.ink))
	borderInk := m.tint.Alpha(.08)
	for i, pos := range points[:n] {
		r := mygo.Rect{X: x + pos.X*w, Y: y + pos.Y*w, W: .40 * w, H: max(22, .20*w)}
		p.Fill(r, m.chips[i], 4)
		p.Border(r, borderInk, .6, 4)
		p.Clip(r, 4, func() {
			p.RichText(r.X+5, r.Y+4, r.W-10, mygo.Span{Text: notes[i], Style: noteStyle})
		})
	}
}
