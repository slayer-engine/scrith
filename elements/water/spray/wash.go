// This file is the white water a sea leaves where it runs over a body and off
// it again: over a deck that is nearly awash, a rail that dips, a round back,
// and over all there is of a thing that goes down. And it is what a short steep
// sea leaves beside a body where it slaps against its sides.

package spray

import (
	"math"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// laps and breaks are how fast the water must come up over skin, or go down off
// it, in metres a second, to leave any foam, and to leave all it can. A sea
// that only laps leaves none. washes is how many layers that is on skin that
// lies level. Picked by eye.
const laps, breaks, washes = 0.2, 0.9, 1.6

// nearlyUpright is how far skin may look up, as the upward part of its way out,
// and still be a side that water runs up and down.
const nearlyUpright = 0.1

// slaps and bursts are how fast the water must come up a side, in metres a
// second, to leave any foam against it, and to leave all it can, and slapped is
// how many layers that is. Picked by eye.
const slaps, bursts, slapped = 0.15, 0.9, 1.6

// glides and rears are how far the water must climb there in a metre, to leave
// any and to leave all it can. A side throws a wave back, and what goes and
// what comes stand up together: a short steep sea breaks at that, and a long
// swell slips up a ship at anchor and down again. Picked by eye.
const glides, rears = 0.03, 0.15

// sheltered is what share of that there is at a side which the wave comes to
// from under the body, for it has broken on the other side of it. Picked.
const sheltered = 0.3

// beside is how far out from a side the middle of a spot of its foam lies, as a
// share of how far the spot reaches. Picked.
const beside = 0.6

// closings are the foam that is there as soon as water closes over skin, and
// what comes up after it: water that runs in over a deck and among what stands
// on it takes air down. Picked by eye.
var closings = [...]rising{{0.6, 0, 1, 0}, {0.25, 1.5, 1.6, 0},
	{0.15, 4, 2.4, 0}}

// Lathers is for how many seconds after a body whitened some water there is any
// of that to see, and of what comes up later.
func Lathers(water wake.Water) float64 {
	return water.Lathers() + closings[len(closings)-1].after
}

// swept is a patch of skin over a while: where on the sea it is at the end, how
// many square metres of it there are as seen from above, or of a side as seen
// from beside it, and how far it was over the water as the while began and is
// as it ends, in metres and less than nought for under it.
type swept struct {
	at      maths.Vec
	shows   float64
	was, is float64
}

// sweep is a while so many seconds long, up to a time, in which the water's
// edge goes up and down a skin whose patches are a grain apart.
type sweep struct{ grain, ended, seconds float64 }

// crossed is when the water's edge was at the middle of a patch that it went
// over in the while.
func (sweep sweep) crossed(one swept) float64 {
	return sweep.ended - sweep.seconds*one.is/(one.is-one.was)
}

// over adds to some spots of foam those that a patch leaves the water's edge
// has gone over in the while, whose skin looks up. One that stayed under or
// stayed over leaves none.
func (sweep sweep) over(made []wake.Spot, one swept) []wake.Spot {
	if (one.was > 0) == (one.is > 0) || !(one.shows > 0) {
		return made
	}
	white := maths.Smooth(laps, breaks,
		math.Abs(one.is-one.was)/sweep.seconds)
	if white == 0 {
		return made
	}
	ahead, across := laid(one.at)
	wide := spatters * sweep.grain
	for _, comes := range closings {
		share := comes.share
		if one.is > 0 {
			share = 1
		}
		made = append(made, wake.Spot{Ahead: ahead, Across: across,
			When: sweep.crossed(one) + comes.after,
			Wide: wide * comes.wide, Layers: washes * white * share *
				one.shows / (wide * wide * comes.wide * comes.wide)})
		if one.is > 0 {
			break
		}
	}
	return made
}

// against adds to some spots of foam the one that a patch of a side leaves
// which some steep water has come up over. It lies beside the patch, which
// faces out so, and is thickest where the water climbs away from the side:
// there the wave comes at it. As the water goes down again it leaves no more.
func (sweep sweep) against(made []wake.Spot, one swept, out maths.Vec,
	water sheet) []wake.Spot {
	upright := math.Hypot(out.X, out.Z)
	if !(one.was > 0) || one.is > 0 || !(upright > 0) {
		return made
	}
	east, south := water.climbs(one.at)
	steep := math.Hypot(east, south)
	white := maths.Smooth(slaps, bursts, (one.was-one.is)/sweep.seconds) *
		maths.Smooth(glides, rears, steep)
	if white == 0 {
		return made
	}
	out = maths.V(out.X/upright, 0, out.Z/upright)
	comes := (east*out.X + south*out.Z) / steep
	wide := spatters * sweep.grain
	ahead, across := laid(one.at.Add(out.Scale(beside * wide)))
	return append(made, wake.Spot{Ahead: ahead, Across: across,
		When: sweep.crossed(one), Wide: wide, Layers: slapped * white *
			(sheltered + (1-sheltered)*half*(1+comes)) *
			one.shows * upright / (wide * wide)})
}

// Washed is the foam the sea leaves where it runs over a skin or off it, or
// slaps against its sides, between two moments. It lies on the sea, ahead to
// the north and across to the east.
func (skin *Skin) Washed(before, after Moment) []wake.Spot {
	stood, stands := sheetOf(before.Stands), sheetOf(after.Stands)
	during := sweep{skin.grain, after.When, after.When - before.When}
	var made []wake.Spot
	for _, each := range skin.patches {
		out := after.Body.Orientation.Out(each.out)
		was, is := before.Body.Out(each.at), after.Body.Out(each.at)
		one := swept{at: is, shows: each.area, was: was.Y - stood.at(was),
			is: is.Y - stands.at(is)}
		if !(out.Y > nearlyUpright) {
			made = during.against(made, one, out, stands)
			continue
		}
		one.shows *= out.Y
		made = during.over(made, one)
	}
	return made
}

// washed is the foam the water leaves where it runs over the body or off it in
// the last while of its fine patches.
func (splash *Splash) washed(fine seen) (made []wake.Spot) {
	last := fine.last()
	during := sweep{splash.fine.grain, fine.when[last],
		fine.when[last] - fine.when[last-1]}
	for index, each := range fine.patches[last] {
		made = during.over(made, swept{at: each.at, shows: each.looks.Y,
			was: fine.patches[last-1][index].over, is: each.over})
	}
	return made
}

// Lather is how the foam lies at a time in seconds that a sea left over a skin,
// from all of it that was made as far back as Lathers. Each is laid as a
// passage of which nothing more is said (arid.Passage).
func (skin *Skin) Lather(when float64, white []wake.Spot,
	water wake.Water) []*wake.Raised {
	return wake.Lather(white, spatters*half*skin.grain, when, water)
}
