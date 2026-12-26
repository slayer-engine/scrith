// This file is the cloud as a renderer takes it: in some boxes side by side,
// each no bigger than it need be, so that a look marches through spray and not
// through the air between two bursts of it.

package spray

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Lobe is how far on the light goes that a cloud of drops scatters, as a
// phase's asymmetry: nought for every way alike, and one for straight on. One
// drop alone sends most of it on, about 0.85. In a cloud thick enough to see
// the light goes from drop to drop and comes out nearly every way.
const Lobe = 0.25

// unseen is how thin spray may be, in square metres a cubic metre, and count
// for nothing: a look goes through ten metres of it and loses a fiftieth.
const unseen = 0.002

// leastCells is how few cells long a box may be and still be cut in two.
const leastCells = 8

// nothing is the side of a box with no spray in it, in metres: a box with no
// room at all is refused by who would march through it.
const nothing = 0.01

// longest is a block's longest side in cells, and which axis it is along.
func (some block) longest() (cells, axis int) {
	for index := range some.low {
		if long := some.high[index] - some.low[index]; long > cells {
			cells, axis = long, index
		}
	}
	return cells, axis
}

// Part is the spray in one box of a cloud, as a medium in the cloud's frame. A
// part of nothing is a small empty box.
type Part struct {
	cloud *Cloud
	box   maths.Box
	// below is how far on under its spray the part's box goes, in metres.
	below float64
}

// Parts are the cloud in so many boxes that share no room, some of them empty
// where fewer will do. Each time the longest is cut across its middle, and the
// halves drawn in to what spray they hold.
func (cloud *Cloud) Parts(count int) []Part {
	parts := make([]Part, count)
	blocks := []block{cloud.drawnIn(block{high: [3]int{
		cloud.size[0] * brickSide, cloud.size[1] * brickSide,
		cloud.size[2] * brickSide}})}
	for len(blocks) < count {
		at, most := 0, 0
		for index, each := range blocks {
			if cells, _ := each.longest(); cells > most {
				at, most = index, cells
			}
		}
		if most < leastCells {
			break
		}
		one, other := blocks[at], blocks[at]
		_, axis := one.longest()
		one.high[axis] = (one.low[axis] + one.high[axis]) / 2
		other.low[axis] = one.high[axis]
		blocks[at] = cloud.drawnIn(one)
		blocks = append(blocks, cloud.drawnIn(other))
	}
	for index, each := range blocks {
		if cells, _ := each.longest(); cells > 0 {
			parts[index] = Part{cloud: cloud, box: cloud.boxOf(each)}
		}
	}
	return parts
}

// boxOf is the room a block's cells take up.
func (cloud *Cloud) boxOf(some block) maths.Box {
	corner := func(at [3]int) maths.Vec {
		return cloud.low.Add(maths.V(float64(at[0]), float64(at[1]),
			float64(at[2])).Scale(cloud.step))
	}
	return maths.Box{Min: corner(some.low), Max: corner(some.high)}
}

// drawnIn is a block less the cells at its sides that hold no spray to see, or
// a block of none.
func (cloud *Cloud) drawnIn(some block) block {
	made := block{low: some.high, high: some.low}
	for which, each := range cloud.bricks {
		if each == nil {
			continue
		}
		first := [3]int{which % cloud.size[0] * brickSide,
			which / cloud.size[0] % cloud.size[1] * brickSide,
			which / cloud.size[0] / cloud.size[1] * brickSide}
		for cell, thick := range each {
			at := [3]int{first[0] + cell%brickSide,
				first[1] + cell/brickSide%brickSide,
				first[2] + cell/brickSide/brickSide}
			if thick < unseen || !some.holds(at) {
				continue
			}
			for axis := range at {
				made.low[axis] = min(made.low[axis], at[axis])
				made.high[axis] = max(made.high[axis], at[axis]+1)
			}
		}
	}
	return made
}

// holds is whether a cell is one of a block's.
func (some block) holds(at [3]int) bool {
	for axis, cell := range at {
		if cell < some.low[axis] || cell >= some.high[axis] {
			return false
		}
	}
	return true
}

// Down is the part in a box that goes down as far as a height in the cloud's
// frame, or further where its spray does. It has no more spray for that, and a
// part of nothing stays as it is.
//
// It is for who must look through all the room a box shares with another thing,
// the finer the thinner that is, and would look for ever where the one only
// just dips into the other.
func (part Part) Down(to float64) Part {
	if part.cloud != nil {
		part.below = math.Max(0, part.box.Min.Y-to)
	}
	return part
}

// Bounds is the box the part is in.
func (part Part) Bounds() maths.Box {
	if part.cloud == nil {
		return maths.Box{Max: maths.V(nothing, nothing, nothing)}
	}
	box := part.box
	box.Min.Y -= part.below
	return box
}

// Density is how thick with drops the air is at a place in the part, read
// between the middles of the cells round it. There are none outside the part
// and none in the water, however near its surface the place is.
func (part Part) Density(place maths.Vec) float64 {
	if part.cloud == nil || !inside(part.box, place) {
		return 0
	}
	thick := part.cloud.between(place)
	if thick > 0 && part.cloud.wet(place) {
		return 0
	}
	return thick
}

// inside is whether a box holds a place.
func inside(box maths.Box, place maths.Vec) bool {
	return place.X >= box.Min.X && place.X <= box.Max.X &&
		place.Y >= box.Min.Y && place.Y <= box.Max.Y &&
		place.Z >= box.Min.Z && place.Z <= box.Max.Z
}

// Finest is the smallest thing the part shows, in metres: two of its cells.
func (part Part) Finest() float64 {
	if part.cloud == nil {
		return nothing
	}
	return 2 * part.cloud.step
}

// Asymmetry is the cloud's lobe.
func (part Part) Asymmetry() float64 { return Lobe }
