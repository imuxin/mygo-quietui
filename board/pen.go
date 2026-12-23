package board

import (
	"slices"

	s "github.com/egoist/mygo/style"
	mygo "github.com/egoist/mygo/ui"
	"github.com/imuxin/mygo-quietui/theme"
	"github.com/imuxin/mygo-quietui/ui"
	"github.com/imuxin/mygo-quietui/ui/locale"
)

// Use the same undo transaction for pen options as for authored colors.
func (v *viewState) applyPen(change func(*Pen)) {
	change(&v.pen)
	if selected, i, ok := v.state.selectedShape(); ok {
		next := slices.Clone(v.state.scene)
		change(&next[i].Pen)
		if selected.Pen != next[i].Pen {
			v.state.commit(next)
			v.notify(true)
		}
	}
	v.syncInspected()
	v.focusCanvas()
}
func (v *viewState) penControls(k propsPanelKey) {
	option := func(label string, labels []string, index func(Pen) int, apply func(*Pen, int)) {
		mygo.Column().Style(s.Gap(4)).Children(func() {
			mygo.Text(label).Style(s.FontSize(11), s.TextColor(func() s.Color { return theme.Color(v.theme().Colors.MutedForeground) }))
			read := func() int { return index(v.inspectedSig.Get().pen) }
			choice := mygo.NewSignal(mygo.Untrack(read))
			mygo.Watch(read, func(i, _ int) { choice.Set(i) })
			var segments []ui.Segment
			for _, text := range labels {
				segments = append(segments, ui.Segment{Label: text})
			}
			ui.Segmented(choice, segments, ui.ControlProps{AriaLabel: label}).OnChange(func() { v.applyPen(func(p *Pen) { apply(p, choice.Peek()) }) })
		})
	}
	option(locale.StrokeWidth(), []string{locale.Thin(), locale.Medium(), locale.Bold()}, func(p Pen) int {
		if p.width() < 1.5 {
			return 0
		}
		if p.width() < 3 {
			return 1
		}
		return 2
	}, func(p *Pen, i int) { p.Width = []float32{1, 2, 4}[i] })
	if k.freehand {
		option(locale.StrokeStyleName(), []string{locale.Pressure(), locale.Monospace()}, func(p Pen) int {
			if p.Constant {
				return 1
			}
			return 0
		}, func(p *Pen, i int) { p.Constant = i == 1 })
		option(locale.Smoothing(), []string{locale.Original(), locale.Standard(), locale.Soft()}, func(p Pen) int {
			if p.Raw {
				return 0
			}
			if p.smoothing() > .7 {
				return 2
			}
			return 1
		}, func(p *Pen, i int) { p.Raw = i == 0; p.Streamline = []float32{0, .5, .85}[i] })
		return
	}
	lines := []string{"solid", "dashed", "dotted"}
	option(locale.StrokeStyle(), []string{locale.Solid(), locale.Dashed(), locale.Dotted()}, func(p Pen) int { return max(0, slices.Index(lines, p.Style)) }, func(p *Pen, i int) { p.Style = lines[i] })
	option(locale.Roughness(), []string{locale.Precise(), locale.HandDrawn(), locale.Rough()}, func(p Pen) int {
		if p.Precise {
			return 0
		}
		if p.rough() > 1 {
			return 2
		}
		return 1
	}, func(p *Pen, i int) { p.Precise = i == 0; p.Roughness = float32(i) })
	if k.hasFill {
		fills := []string{"solid", "hachure", "cross-hatch", "zigzag"}
		option(locale.FillStyle(), []string{locale.SolidFill(), locale.Hachure(), locale.CrossHatch(), locale.Polyline()}, func(p Pen) int { return max(0, slices.Index(fills, p.FillStyle)) }, func(p *Pen, i int) { p.FillStyle = fills[i] })
	}
}

func paintFill(p *mygo.Painter, path *mygo.Path, e Shape, color s.Color, lod float32) {
	kind := e.Pen.FillStyle
	if kind != "hachure" && kind != "cross-hatch" && kind != "zigzag" {
		p.FillPath(path, color)
		return
	}
	// Clip a single path rather than issuing a draw call per hatch.
	w, h := e.Box.W*lod, e.Box.H*lod
	x, y := e.Box.X*lod, e.Box.Y*lod
	step := max(4*lod, e.Pen.width()*3*lod, (w+h)/2048)
	hatch := new(mygo.Path)
	for d := -h; d <= w; d += step {
		hatch.MoveTo(x+d, y).LineTo(x+d+h, y+h)
		if kind == "cross-hatch" {
			hatch.MoveTo(x+d, y+h).LineTo(x+d+h, y)
		}
		if kind == "zigzag" {
			hatch.LineTo(x+d+step, y)
		}
	}
	p.ClipPath(path, func() { p.StrokePath(hatch, max(.75, e.Pen.width()*.5)*lod, color) })
}
