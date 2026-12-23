// Package motion contains movement shared by Quiet's editing surfaces.
package motion

import (
	"math"

	mygo "github.com/egoist/mygo/ui"
)

// ReorderThreshold is the axis travel in points before a press becomes a lift.
const ReorderThreshold = 4

// ReorderSpring moves the gap, the displaced tracks and the released strip.
// Jump follows the pointer directly and Set hands its velocity to the spring.
func ReorderSpring() mygo.SpringOptions {
	return mygo.SpringOptions{Mass: 1, Stiffness: 420, Damping: 31}
}

// NewTrack follows the same spring as the reorder gap on both axes.
func NewTrack(position float32) *mygo.Animated {
	return mygo.NewAnimated(position, mygo.Animation{Spring: ReorderSpring()})
}

// ColumnSlot picks the closest original edge to the pointer, then converts it
// into an insertion index after removing [first,last]. Edges in the lifted
// range mean "stay here". Frozen and scrolling headers may overlap, so the
// window coordinates need not be sorted.
func ColumnSlot(x float32, edges []float32, first, last int) int {
	best := 0
	for i := 1; i < len(edges); i++ {
		if math.Abs(float64(x-edges[i])) < math.Abs(float64(x-edges[best])) {
			best = i
		}
	}
	if best <= first {
		return best
	}
	return max(first, best-(last-first+1))
}
