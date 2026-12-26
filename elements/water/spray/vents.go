// This file is where a body has its vents, the holes it lets the air out of its
// tanks by. The tanks are in its hull, so a vent of a body that does not say
// where it has them is on top of that, and not on what is built up on it or
// stands out from it.

package spray

import (
	"cmp"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// vented is how wide a vent is, as a share of how high the body is from its
// bottom to its vents, and staggers by how many seconds at the most one of them
// begins after another. Picked by eye: half a metre on a submarine ten metres
// high.
const vented, staggers = 0.045, 0.8

// Vents are a spout at each of some places on a body, in its skin's frame. They
// blow so many metres high, or where that is nought as high as the body is
// under them, for that is how deep the water is that drives the air out.
//
// None of them has any time to blow in yet, but for how long after the first
// each begins.
func (skin *Skin) Vents(places []maths.Vec, high float64) []Spout {
	lowest, level := math.Inf(1), 0.0
	for _, each := range skin.patches {
		lowest = math.Min(lowest, each.at.Y)
	}
	made := make([]Spout, len(places))
	for index, at := range places {
		made[index].At = at
		made[index].From = staggers * noise.Stirred(uint64(index))
		level += at.Y / float64(len(places))
	}
	deep := level - lowest
	if high == 0 {
		high = deep
	}
	for index := range made {
		made[index].Across, made[index].High = vented*deep, high
	}
	return made
}

// topmost is how far skin looks up, as the upward part of its way out, that a
// vent may stand in, and shoulders how far out from the middle of a hull's top
// it does, as a share of the way to its side: clear of what is built up along
// the middle. Picked.
const topmost, shoulders = 0.7, 0.5

// Shoulders are so many places along the top of a body's hull, from its after
// end to its fore end, first to one side of the middle and then to the other:
// where vents are likely to be. A body none of whose skin looks up has none.
func (skin *Skin) Shoulders(count int) []maths.Vec {
	top := skin.deck()
	if len(top) == 0 {
		return nil
	}
	made := make([]maths.Vec, count)
	for index := range made {
		made[index] = shoulder(top, index, count)
	}
	return made
}

// shoulder is one of so many places, by its number, on the patches of a hull's
// top from the after end to the fore: the patch nearest to where it should be.
func shoulder(top []patch, index, count int) maths.Vec {
	aft, fore := top[0].at.X, top[len(top)-1].at.X
	apart := (fore - aft) / float64(count)
	ahead := aft + (float64(index)+half)*apart
	port, starboard := math.Inf(1), math.Inf(-1)
	for _, each := range top {
		if math.Abs(each.at.X-ahead) <= apart*half {
			port = math.Min(port, each.at.Z)
			starboard = math.Max(starboard, each.at.Z)
		}
	}
	// where none of the top is abeam of it there is no side to be nearer to
	aside := 0.0
	if port <= starboard {
		side := float64(1 - 2*(index%2))
		aside = (port+starboard)*half + side*shoulders*(starboard-port)*half
	}
	off := func(each patch) float64 {
		return math.Hypot(each.at.X-ahead, each.at.Z-aside)
	}
	return slices.MinFunc(top, func(one, other patch) int {
		return cmp.Compare(off(one), off(other))
	}).at
}

// thinnest is how deep a body goes down under its top at the least where its
// hull is, as a share of how deep it mostly does: a fin is thinner, and so is a
// tube of a lattice with water under it. stepped is how far over or under the
// level of most of a hull's top some of it may be, as a share of the same: a
// sail or a house stands higher. Picked by eye.
const thinnest, stepped = 0.6, 0.25

// deck are the patches of the top of a body's hull, from its after end to its
// fore end: of all that looks up, what is about as deep and as high as most of
// it is.
func (skin *Skin) deck() []patch {
	var top []patch
	for _, each := range skin.patches {
		if each.out.Y > topmost {
			top = append(top, each)
		}
	}
	usual, level := skin.mostly(top, skin.deep), skin.mostly(top, patch.high)
	top = slices.DeleteFunc(top, func(each patch) bool {
		return skin.deep(each) < thinnest*usual ||
			math.Abs(each.high()-level) > stepped*usual
	})
	slices.SortStableFunc(top, func(one, other patch) int {
		return cmp.Compare(one.at.X, other.at.X)
	})
	return top
}

// deep is how far down the body goes under a patch of its top, in metres.
func (skin *Skin) deep(each patch) float64 { return skin.berth.Deep(each.at) }

// high is how high up a patch is.
func (each patch) high() float64 { return each.at.Y }

// mostly is a measure of a body's top as it is over the middle of all the
// body's room: half of that is under the patches where it is less.
func (skin *Skin) mostly(top []patch, of func(patch) float64) (is float64) {
	least := slices.Clone(top)
	slices.SortStableFunc(least, func(one, other patch) int {
		return cmp.Compare(of(one), of(other))
	})
	var all, under float64
	for _, each := range least {
		all += each.area * skin.deep(each)
	}
	for _, each := range least {
		if under >= all*half {
			break
		}
		is = of(each)
		under += each.area * skin.deep(each)
	}
	return is
}
