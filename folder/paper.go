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

// drawPaper paints a rotated rounded paper sheet and its sketch lines using
// GPU-native transformed rounded rects (OpFill) rather than rasterizing per-frame
// path masks into the shared coverage atlas.
func drawPaper(p *mygo.Painter, s paper, id string, sketch, titled bool, mat material) {
	b := s.bounds()
	p.Shadow(b, 10, 0, 3, 20, 0, mat.paperShadow)
	x0, y0 := s.cx-s.w/2, s.cy-s.h/2
	paint := func() {
		p.Fill(mygo.Rect{X: x0 - .5, Y: y0 - .5, W: s.w + 1, H: s.h + 1}, mat.tint.Alpha(.08), 10.5)
		p.Fill(mygo.Rect{X: x0, Y: y0, W: s.w, H: s.h}, mat.paper, 10)
		if !sketch || s.w <= 24 {
			return
		}
		rng := inkLines(paperSeed(id))
		full, y := s.w-24, float32(36)
		if !titled {
			length := full * (.42 + .3*rng.next())
			p.Fill(mygo.Rect{X: x0 + 12, Y: y0 + 14, W: length, H: 4}, mat.ink.Alpha(.55), 2)
			y = 30
		}
		lineInk := mat.tint.Alpha(.10)
		for ; y < s.h-14; y += 8.5 {
			short := rng.next() < .2
			u := rng.next()
			length := full * (.72 + .28*u)
			if short {
				length = full * (.3 + .3*u)
			}
			p.Fill(mygo.Rect{X: x0 + 12, Y: y0 + y - 1.5, W: length, H: 3}, lineInk, 1.5)
		}
	}
	if s.rot != 0 {
		p.Transform(mygo.Rotation(s.rot*180/math.Pi).Around(s.cx, s.cy), paint)
	} else {
		paint()
	}
}
