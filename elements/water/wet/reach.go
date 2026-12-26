// This file is how high up a body the water has come, and how it goes from
// there: a film that runs off in seconds, and under it what is wet through and
// takes the better part of a minute to dry.

package wet

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Height is how high water comes up each side of a body at one station along
// it, the port side first, in metres over the mean level as the body floats.
type Height [2]float64

// Reach is how high up a body the water has come of late, at stations along
// it from its stern to its bow.
type Reach struct {
	// Aft is how far ahead of the body's origin the first station is, which is
	// less than nought for one behind it, Step how much further on the next
	// is, and Half is half of how broad the body is, in metres.
	Aft, Step, Half float64
	// Film is how high water still runs down the body at each station, and
	// Damp how high it has not dried. There are at least two of each, and no
	// film is higher than what is damp.
	Film, Damp []Height
	// Slants is how far aft the water runs for each metre it runs down, and
	// Slid how far it has run by now, in metres.
	Slants, Slid float64
	// Amount is how much of all this shows, as a multiple of what it would.
	Amount float64
}

// Drying is how water goes off a wall from the top down: how fast its top
// sinks as it begins to, in metres a second, and after how many seconds there
// is none.
type Drying struct{ Sinks, Lasts float64 }

// Films and Damps are how a film of water runs off a body and how a wet one
// dries. All four numbers are picked by eye. A film goes on thinning for
// minutes, but after a few seconds there is too little of it to see, and what
// is painted hardly shows that it was wet at all.
var Films, Damps = Drying{Sinks: 0.35, Lasts: 6},
	Drying{Sinks: 0.02, Lasts: 48}

// Falls is how far down its top has come after some seconds, in metres. It
// goes ever faster, and there is no end to it once all of the water is gone.
func (dries Drying) Falls(seconds float64) float64 {
	left := 1 - seconds/dries.Lasts
	if !(left > 0) {
		return math.Inf(1)
	}
	return dries.Sinks * seconds / left
}

// Dry is that many stations of a body no water has come up.
func Dry(stations int) []Height {
	made := make([]Height, stations)
	for at := range made {
		made[at] = Height{math.Inf(-1), math.Inf(-1)}
	}
	return made
}

// Over puts on some heights what is left of others, which the water stood at
// so many seconds ago: whichever is higher, side by side.
func (dries Drying) Over(heights, stood []Height, seconds float64) {
	falls := dries.Falls(seconds)
	for at := range heights {
		for side := range heights[at] {
			heights[at][side] = math.Max(heights[at][side],
				stood[at][side]-falls)
		}
	}
}

// Toward is some heights so far on the way to others: nought is the ones, and
// one the others.
func Toward(ones, others []Height, part float64) []Height {
	made := make([]Height, len(ones))
	for at := range made {
		for side := range made[at] {
			made[at][side] = blend(ones[at][side], others[at][side], part)
		}
	}
	return made
}

// Smoothed is some heights with each a mean of itself, twice over, and its two
// neighbours. A jet of spray wets one station, and water runs to those beside
// it. The first and the last are their own neighbours.
func Smoothed(heights []Height) []Height {
	made, last := make([]Height, len(heights)), len(heights)-1
	for at := range made {
		before, after := heights[max(at-1, 0)], heights[min(at+1, last)]
		for side := range made[at] {
			made[at][side] = (before[side] + 2*heights[at][side] +
				after[side]) / 4
		}
	}
	return made
}

// Highest is the highest any of some heights is.
func Highest(heights []Height) float64 {
	highest := math.Inf(-1)
	for _, each := range heights {
		highest = math.Max(highest, math.Max(each[0], each[1]))
	}
	return highest
}

// beside is how far out past the widest a body was measured a place may be and
// yet be on it, in metres. Picked, for what is carried on deck.
const beside = 0.3

// under is how far a place on the body is under the top of the film there, and
// under the top of what is damp, in metres: less than nought where it is over
// them, and endlessly far where it is not on the body at all.
func (reach *Reach) under(place maths.Vec) (film, damp float64) {
	last := len(reach.Film) - 1
	along := (place.X - reach.Aft) / reach.Step
	if !(along > -1 && along < float64(last)+1) ||
		math.Abs(place.Z) > reach.Half+beside {
		return math.Inf(-1), math.Inf(-1)
	}
	along = math.Min(math.Max(along, 0), float64(last))
	at := min(int(along), last-1)
	starboard := maths.Smooth(-reach.Half/2, reach.Half/2, place.Z)
	stands := func(heights []Height) float64 {
		part := along - float64(at)
		port := blend(heights[at][0], heights[at+1][0], part)
		other := blend(heights[at][1], heights[at+1][1], part)
		return blend(port, other, starboard) - place.Y
	}
	return stands(reach.Film), stands(reach.Damp)
}

// blend keeps the interior dry if either end is dry. At an endpoint
// the other height has no weight, even when it is minus infinity.
func blend(one, other, part float64) float64 {
	if part == 0 {
		return one
	}
	if part == 1 {
		return other
	}
	return (1-part)*one + part*other
}
