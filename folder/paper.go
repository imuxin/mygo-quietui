package folder

import (
	"encoding/binary"
	"math"
	"math/bits"

	mygo "github.com/egoist/mygo/ui"
)

// The desktop source hashes str with rustc-hash 2.1 (64-bit FxHasher).
// Rust's stable Hash for str writes its UTF-8 bytes followed by a 0xff byte.
func paperSeed(id string) uint64 {
	const multiplier = uint64(0xf1357aea2e62a9c5)
	b := []byte(id)
	s0, s1 := uint64(0x243f6a8885a308d3), uint64(0x13198a2e03707344)
	mix := func(a, b uint64) uint64 { hi, lo := bits.Mul64(a, b); return hi ^ lo }
	switch n := len(b); {
	case n > 16:
		for i := 0; i < n-16; i += 16 {
			x, y := binary.LittleEndian.Uint64(b[i:]), binary.LittleEndian.Uint64(b[i+8:])
			s0, s1 = s1, mix(s0^x, 0xa4093822299f31d0^y)
		}
		s0 ^= binary.LittleEndian.Uint64(b[n-16:])
		s1 ^= binary.LittleEndian.Uint64(b[n-8:])
	case n >= 8:
		s0 ^= binary.LittleEndian.Uint64(b)
		s1 ^= binary.LittleEndian.Uint64(b[n-8:])
	case n >= 4:
		s0 ^= uint64(binary.LittleEndian.Uint32(b))
		s1 ^= uint64(binary.LittleEndian.Uint32(b[n-4:]))
	case n > 0:
		s0 ^= uint64(b[0])
		s1 ^= uint64(b[n-1])<<8 | uint64(b[n/2])
	}
	hash := mix(s0, s1) ^ uint64(len(b))
	return bits.RotateLeft64((hash*multiplier+255)*multiplier, 26)
}

type inkLines uint64

func (r *inkLines) next() float32 {
	*r ^= *r << 13
	*r ^= *r >> 7
	*r ^= *r << 17
	return float32(*r%1000) / 1000
}

// The source rounds a sheet with six 15-degree segments per corner, all
// transformed about the sheet's centre, including the rounded text lines.
type paperSpace struct {
	paper
	sin, cos float32
}

func (s paper) space() paperSpace {
	sin, cos := math.Sincos(float64(s.rot))
	return paperSpace{s, float32(sin), float32(cos)}
}

func (s paperSpace) rounded(path *mygo.Path, x, y, w, h, radius float32) {
	if w <= 0 || h <= 0 {
		return
	}
	r := min(radius, w/2, h/2)
	arc := [...]float32{0, .2588190451, .5, .7071067812, .8660254038, .9659258263, 1}
	for corner := range 4 {
		for k := range arc {
			a, b := r*arc[k], r*arc[6-k]
			var dx, dy float32
			switch corner {
			case 0:
				dx, dy = w/2-r+a, -h/2+r-b
			case 1:
				dx, dy = w/2-r+b, h/2-r+a
			case 2:
				dx, dy = -w/2+r-a, h/2-r+b
			case 3:
				dx, dy = -w/2+r-b, -h/2+r-a
			}
			dx, dy = dx+x-s.w/2, dy+y-s.h/2
			px, py := s.cx+dx*s.cos-dy*s.sin, s.cy+dx*s.sin+dy*s.cos
			if corner == 0 && k == 0 {
				path.MoveTo(px, py)
			} else {
				path.LineTo(px, py)
			}
		}
	}
	path.Close()
}

func drawPaper(p *mygo.Painter, s paper, id string, sketch, titled bool, mat material) {
	b := s.bounds()
	p.Shadow(b, 10, 0, 3, 20, 0, mat.paperShadow)
	space := s.space()
	var path mygo.Path
	space.rounded(&path, s.w/2, s.h/2, s.w+1, s.h+1, 10.5)
	p.FillPath(&path, mat.tint.Alpha(.08))
	space.rounded(path.Reset(), s.w/2, s.h/2, s.w, s.h, 10)
	p.FillPath(&path, mat.paper)
	if !sketch || s.w <= 24 {
		return
	}
	rng := inkLines(paperSeed(id))
	full, y := s.w-24, float32(36)
	if !titled {
		length := full * (.42 + .3*rng.next())
		space.rounded(path.Reset(), 12+length/2, 16, length, 4, 2)
		p.FillPath(&path, mat.ink.Alpha(.55))
		y = 30
	}
	path.Reset()
	for ; y < s.h-14; y += 8.5 {
		short := rng.next() < .2
		u := rng.next()
		length := full * (.72 + .28*u)
		if short {
			length = full * (.3 + .3*u)
		}
		space.rounded(&path, 12+length/2, y, length, 3, 1.5)
	}
	p.FillPath(&path, mat.tint.Alpha(.10))
}
