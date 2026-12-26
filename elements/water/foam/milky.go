// This file is the water under the foam. What whitens the top of the water
// drives bubbles down into it too, and it is pale with them.

package foam

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// milkiest is the share of the light that water full of fine bubbles would
// send back if it took none itself, and goesDown how many metres down that
// light goes, on the mean, before it is turned. Both are picked by eye: pale
// beside the sea, and never so white as the foam on it.
const milkiest, goesDown = 0.34, 1.1

// Milky is the share of the light falling on it that water full of fine
// bubbles sends back, by how much of each light a metre of the water absorbs.
// It is white light less what the water keeps of it, on the way down and up
// again: pale turquoise at sea, and green where the water is.
func Milky(absorbs maths.Light) maths.Light {
	left := func(takes float64) float64 {
		return milkiest * math.Exp(-2*goesDown*takes)
	}
	return maths.RGB(left(absorbs.R), left(absorbs.G), left(absorbs.B))
}
