// Package folder draws Quiet's glass folders and document cards with MyGo.
package folder

import (
	"math"
	"time"

	mygo "github.com/egoist/mygo/ui"
)

const (
	firstFrame = float32(1.0 / 120)
	miniW      = float32(110)
	miniH      = miniW * 264 / 236
)

type clock struct{ last time.Time }

func (c *clock) seconds(now time.Time) float32 {
	previous := c.last
	c.last = now
	if previous.IsZero() {
		return firstFrame
	}
	return min(.032, max(0, float32(now.Sub(previous).Seconds())))
}

// sidebar_drag.rs integrates Fade in absolute coordinates and Spring in
// target-relative coordinates. The latter keeps the rounding remainder so
// a carried sheet can settle even far down a scrolled page.
type fade struct{ p, v, to, k, c float32 }

func (f *fade) step(dt float32) bool {
	if f.p == f.to && f.v == 0 {
		return false
	}
	for range 4 {
		f.v += (f.k*(f.to-f.p) - f.c*f.v) * dt / 4
		f.p += f.v * dt / 4
	}
	if abs(f.p-f.to) < .002 && abs(f.v) < .02 {
		f.p, f.v = f.to, 0
		return false
	}
	return true
}

type spring struct{ p, v, target, remainder [4]float32 }

func springAt(r mygo.Rect) spring {
	p := [4]float32{r.X, r.Y, r.W, r.H}
	return spring{p: p, target: p}
}

func (s *spring) aim(r mygo.Rect) { s.target = [4]float32{r.X, r.Y, r.W, r.H} }

func (s *spring) rect() mygo.Rect {
	return mygo.Rect{X: s.p[0], Y: s.p[1], W: s.p[2], H: s.p[3]}
}

func (s *spring) step(dt float32) bool {
	moving := false
	for i := range s.p {
		if s.p[i] == s.target[i] && s.v[i] == 0 {
			s.remainder[i] = 0
			continue
		}
		distance := (s.p[i] - s.target[i]) + s.remainder[i]
		for range 4 {
			s.v[i] += (-420*distance - 31*s.v[i]) * dt / 4
			distance += s.v[i] * dt / 4
		}
		s.p[i] = s.target[i] + distance
		s.remainder[i] = distance - (s.p[i] - s.target[i])
		if abs(distance) < .05 && abs(s.v[i]) < .1 {
			s.p[i], s.v[i], s.remainder[i] = s.target[i], 0, 0
		} else {
			moving = true
		}
	}
	return moving
}

func abs(x float32) float32  { return max(x, -x) }
func unit(x float32) float32 { return max(0, min(1, x)) }

type folderMotion struct {
	open, mouth, dip fade
	rise             [3]fade
	arrival          *spring
	front            string
	rearBuf          mygo.Path
	edgeBuf          mygo.Path
	frontBuf         mygo.Path
}

func newMotion() folderMotion {
	return folderMotion{
		open: fade{k: 260, c: 21}, mouth: fade{k: 300, c: 23}, dip: fade{k: 520, c: 15},
		rise: [3]fade{{k: 320, c: 21}, {k: 230, c: 18}, {k: 170, c: 15.5}},
	}
}

func (f *folderMotion) step(dt float32, hot, over bool, w, h float32) bool {
	f.open.to, f.mouth.to = 0, 0
	if hot || over {
		f.open.to = 1
	}
	if over {
		f.mouth.to = 1
	}
	moving := f.open.step(dt)
	moving = f.mouth.step(dt) || moving
	moving = f.dip.step(dt) || moving
	for i := range f.rise {
		f.rise[i].to = f.open.to + .35*f.mouth.to
		moving = f.rise[i].step(dt) || moving
	}
	if a := f.arrival; a != nil {
		p := f.paper(0, w, h)
		a.aim(p.bounds())
		if a.step(dt) {
			moving = true
		} else {
			f.arrival = nil
		}
	}
	return moving
}

func (f *folderMotion) press() { f.dip.v += 2.2 }
func (f *folderMotion) enter() { f.dip.v -= 1.6 }

func (f *folderMotion) receive(item Item, r mygo.Rect) {
	f.dip.v += 5.5
	// Nesting a folder changes the real documents behind the glass.
	if !item.IsFolder {
		a := springAt(r)
		f.front, f.arrival = item.ID, &a
	}
}

// Coordinates follow folder_card.rs. Angles in the table are degrees.
type paper struct{ cx, cy, w, h, rot float32 }

type pose struct{ lift, open, yl, yr, inset float32 }

func (f *folderMotion) lift() float32 { return -5*f.open.p - 2*f.mouth.p + 3*f.dip.p }

func (f *folderMotion) pose(h float32) pose {
	o, m, d := f.open.p, f.mouth.p, f.dip.p
	lean := .03*h*o + .045*h*m + .05*h*d
	return pose{lift: f.lift(), open: o, yl: .49*h + lean, yr: .54*h + lean, inset: -(3*o + 7*m)}
}

func (f *folderMotion) paper(i int, w, h float32) paper {
	// Each row holds (horizontal offset, top, tilt) at rest, during rise,
	// and while the mouth parts the stack for a carried paper.
	geometry := [3][3][3]float32{
		{{0, .16, 0}, {0, -.07, 0}, {0, -.03, 0}},
		{{.03, .135, 2.5}, {.03, -.055, 2}, {.01, -.02, 1.5}},
		{{-.035, .115, -3}, {-.03, -.05, -2.5}, {-.01, -.02, -1.5}},
	}[i]
	r, m := f.rise[i].p, f.mouth.p
	coordinate := func(axis int) float32 { return geometry[0][axis] + geometry[1][axis]*r + geometry[2][axis]*m }
	pw, ph := .80*w, .64*h
	return paper{w/2 + coordinate(0)*w, coordinate(1)*h + f.lift() + ph/2, pw, ph, coordinate(2) * (math.Pi / 180)}
}

func (f *folderMotion) sheetOn(r mygo.Rect, i int, id string) paper {
	s := f.paper(i, r.W, r.H)
	if i == 0 && f.arrival != nil && f.front == id {
		s = sheetIn(f.arrival.rect())
	}
	return s.translated(r.X, r.Y)
}

func (s paper) translated(x, y float32) paper {
	s.cx += x
	s.cy += y
	return s
}

func sheetIn(r mygo.Rect) paper { return paper{r.X + r.W/2, r.Y + r.H/2, r.W, r.H, 0} }

func (s paper) bounds() mygo.Rect { return mygo.Rect{X: s.cx - s.w/2, Y: s.cy - s.h/2, W: s.w, H: s.h} }
