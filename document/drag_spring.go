package document

import "time"

// The editor uses Spring and QUICK from Quiet's sidebar_drag.rs. Integrating
// distance from the target carries fractional motion even at large page offsets.
type dragTick struct {
	seconds float32
	reduced bool
}

type dragAxis struct {
	position, velocity, remainder float32
}

func (s *dragAxis) step(target float32, tick dragTick) bool {
	if tick.reduced {
		*s = dragAxis{position: target}
		return false
	}
	dt := tick.seconds
	if s.position == target && s.velocity == 0 {
		s.remainder = 0
		return false
	}
	distance := (s.position - target) + s.remainder
	for range 4 {
		s.velocity += (-420*distance - 31*s.velocity) * dt / 4
		distance += s.velocity * dt / 4
	}
	s.position = target + distance
	s.remainder = distance - (s.position - target)
	if absDrag(distance) < .05 && absDrag(s.velocity) < .1 {
		*s = dragAxis{position: target}
		return false
	}
	return true
}

type dragFade struct{ position, velocity float32 }

func (s *dragFade) step(target float32, tick dragTick) bool {
	if tick.reduced {
		*s = dragFade{position: target}
		return false
	}
	dt := tick.seconds
	if s.position == target && s.velocity == 0 {
		return false
	}
	for range 4 {
		s.velocity += (520*(target-s.position) - 46*s.velocity) * dt / 4
		s.position += s.velocity * dt / 4
	}
	if absDrag(s.position-target) < .002 && absDrag(s.velocity) < .02 {
		*s = dragFade{position: target}
		return false
	}
	return true
}

func absDrag(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func dragFrameSeconds(last, now time.Time) float32 {
	if last.IsZero() {
		return 1.0 / 120
	}
	return min(.032, max(0, float32(now.Sub(last).Seconds())))
}
