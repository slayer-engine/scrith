// This file is where a body's faces are straight over and under a place, as a
// plumb line let down there finds them.

package wake

import "slices"

// Heights are how high some faces are over the water's mean level at a place so
// far ahead in their body's frame and so far to starboard, from the lowest up.
// A face that stands on edge has no height of its own, and a place clear of
// them all has none.
func Heights(faces []Face, ahead, starboard float64) []float64 {
	var heights []float64
	for _, face := range faces {
		if high, is := face.height(ahead, starboard); is {
			heights = append(heights, high)
		}
	}
	slices.Sort(heights)
	return heights
}

// height is how high a face is at a place in its plan, and whether it is there
// at all.
func (face Face) height(ahead, starboard float64) (high float64, is bool) {
	// each corner's share of the place is the part of the face's plan that lies
	// between the place and the side across from that corner
	var shares [corners]float64
	var all float64
	for index := range face {
		one, other := face[(index+1)%corners], face[(index+2)%corners]
		shares[index] = (one.X-ahead)*(other.Z-starboard) -
			(other.X-ahead)*(one.Z-starboard)
		all += shares[index]
	}
	if all == 0 {
		return 0, false
	}
	for index, share := range shares {
		if share/all < 0 {
			return 0, false
		}
		high += share / all * face[index].Y
	}
	return high, true
}
