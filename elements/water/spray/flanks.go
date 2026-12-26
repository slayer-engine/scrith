// This file is how high the water comes up the two sides of a body: where the
// sea stands against each at a moment, and how high the sheets of water it
// throws up climb there and fall back on it.

package spray

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/elements/water/wet"
	"github.com/slayer-engine/scrith/maths"
)

// stations is how many places along a body the water is asked for on each side:
// a third of a metre apart on a yacht of thirty metres.
const stations = 96

// waterlines is how far over the mean level, or under it, skin still says where
// the side of a body is that the sea comes up, in metres, to 1/e, and offSide
// how far out from there the sea is asked how high it stands. Picked.
const waterlines, offSide = 0.3, 0.1

// uprights is the least the way up in a body points up, as a share, for a
// height up it to be told from one over the sea. Picked: one that has gone
// right over has no sides for the water to come up.
const uprights = 0.2

// Flanks are the port and the starboard side of a skin, at stations along it.
type Flanks struct {
	// aft is where the first station is, ahead of the body's origin, step how
	// far on the next is, and half is half of how broad the skin is.
	aft, step, half float64
	// top is how high over the mean level the highest of the skin is.
	top float64
	// out is how far to starboard each side of the skin is at each station, at
	// about the mean level.
	out [][2]float64
}

// Flanks are the skin's two sides.
func (skin *Skin) Flanks() *Flanks {
	bow := math.Inf(-1)
	made := &Flanks{aft: math.Inf(1), top: bow, out: make([][2]float64,
		stations)}
	for _, each := range skin.patches {
		made.aft, bow = math.Min(made.aft, each.at.X), math.Max(bow, each.at.X)
		made.half = math.Max(made.half, math.Abs(each.at.Z))
		made.top = math.Max(made.top, each.at.Y)
	}
	made.step = math.Max((bow-made.aft)/(stations-1), least)
	made.half = math.Max(made.half, least)
	weighs := make([][2]float64, stations)
	for _, each := range skin.patches {
		at, side := made.station(each.at.X), sideOf(each.at.Z)
		// a deck, a bottom and a stern say nothing of where a side is
		weight := each.area * math.Abs(each.out.Z) *
			math.Exp(-math.Abs(each.at.Y)/waterlines)
		weighs[at][side] += weight
		made.out[at][side] += weight * each.at.Z
	}
	for side := range 2 {
		made.filled(weighs, side)
	}
	return made
}

// filled makes means of the sums one side has at each station, and has a
// station with no skin there be as the nearest that has some. A side with none
// at all is the middle.
func (flanks *Flanks) filled(weighs [][2]float64, side int) {
	var known []int
	for at := range weighs {
		if weight := weighs[at][side]; weight > 0 {
			flanks.out[at][side] /= weight
			known = append(known, at)
		}
	}
	if len(known) == 0 {
		return
	}
	for at := range flanks.out {
		off := func(one int) int { return max(one-at, at-one) }
		flanks.out[at][side] = flanks.out[slices.MinFunc(known,
			func(one, other int) int { return off(one) - off(other) })][side]
	}
}

// station is which station is nearest to a place so far ahead. It may be before
// the first or past the last.
func (flanks *Flanks) station(ahead float64) int {
	return int(math.Round((ahead - flanks.aft) / flanks.step))
}

// sideOf is which side of a body a place so far to starboard is on: nought for
// the port side and one for the other.
func sideOf(starboard float64) int {
	if starboard > 0 {
		return 1
	}
	return 0
}

// Stands is how high the sea stands against each side at a moment, with the
// waves the body raises itself.
func (flanks *Flanks) Stands(moment Moment) []wet.Height {
	made := make([]wet.Height, stations)
	up := math.Max(moment.Body.Orientation.Out(maths.Up).Y, uprights)
	for at := range made {
		for side, out := range flanks.out[at] {
			place := moment.Body.Out(maths.V(
				flanks.aft+float64(at)*flanks.step, 0,
				out+math.Copysign(offSide, float64(side)-half)))
			made[at][side] = (moment.Stands(place.X, place.Z) - place.Y) / up
		}
	}
	return made
}

// wetted is how high up a body the water it throws up wets it, as a share of
// how high that goes, for most of it goes out and away. enough is how much area
// of drops a metre of the water's edge throws up in a second to do half of
// that, in square metres. Both are picked by eye.
const wetted, enough = 0.6, 2.0

// Thrown puts on some heights how high the water that the body threw up in some
// whiles has come up its sides by a time in seconds, less how far that has run
// down again since, as it dries. Water that is thrown up at a bow is left
// behind as the body goes on, and comes down on it further aft.
func (flanks *Flanks) Thrown(heights []wet.Height, whiles []While,
	dries wet.Drying, now float64) {
	for _, each := range whiles {
		for _, jet := range each.Jets {
			long := jet.along.Len() * (each.Ended - each.Began)
			if jet.way.Y > 0 && long > 0 {
				flanks.splashed(heights, jet, jet.faces/long, dries,
					now-each.Ended)
			}
		}
	}
}

// splashed is Thrown for one jet, that threw up so much area of drops a second
// for each metre of the water's edge and left it some seconds ago.
func (flanks *Flanks) splashed(heights []wet.Height, jet Jet, much float64,
	dries wet.Drying, ago float64) {
	share := wetted * much / (much + enough)
	lasts := 2 * jet.way.Y / gravity
	steps := int(math.Abs(jet.slides.X)*lasts/flanks.step) + 1
	side := sideOf(jet.own.Z)
	for step := range steps {
		after := lasts * (float64(step) + half) / float64(steps)
		at := flanks.station(jet.own.X + jet.slides.X*after)
		if after > ago || at < 0 || at >= stations {
			break
		}
		climbs := share * after * (jet.way.Y - gravity*after/2)
		heights[at][side] = math.Max(heights[at][side],
			jet.own.Y+climbs-dries.Falls(ago-after))
	}
}

// slantsMost is how far aft water runs on a body for each metre it runs down,
// at the most, and slantsAt how fast the body goes when it runs a metre aft for
// a metre down, in metres a second. Picked by eye: the wind of its own going
// drives the water along it.
const slantsMost, slantsAt = 1.3, 9.0

// runsDown is how fast water runs down over a body, in metres a second. Picked:
// a film as thick as a sheet of card runs so on a wall.
const runsDown = 0.6

// Highest is how high up the body a film of water comes at the most, given how
// high it would at each station. That may be higher than there is any body.
func (flanks *Flanks) Highest(film []wet.Height) float64 {
	return math.Min(flanks.top, wet.Highest(film))
}

// Wets is how wet the body is at a time in seconds, going so fast in metres a
// second, given how high its film and what is damp of it come at each station.
// What is under a film is damp.
func (flanks *Flanks) Wets(film, damp []wet.Height, now, speed,
	amount float64) *wet.Reach {
	film = wet.Smoothed(wet.Smoothed(film))
	damp = wet.Smoothed(damp)
	wet.Drying{Lasts: 1}.Over(damp, film, 0)
	return &wet.Reach{Aft: flanks.aft, Step: flanks.step, Half: flanks.half,
		Film: film, Damp: damp, Slants: math.Min(slantsMost, speed/slantsAt),
		Slid: runsDown * now, Amount: amount}
}
