// This file is all that a body does to the water as it goes in and out of it by
// a way of its own, from how it stands at moments one after another: a dolphin
// that leaps, a stone let fall, a boat lowered in. Nothing is asked of it but
// its skin. What it does in each while is worked out by itself, so a frame of a
// film has what the same frame has drawn alone.

package spray

import (
	"math"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// finely and coarsely are how many patches long a body is: as many of the one
// as it takes to see strings of water run off it side by side, and few of the
// other, for each of those is asked of every wave round the body. leastGrain is
// how small the first may be, in metres: a drop is drawn half as wide.
const finely, coarsely, leastGrain = 100, 20, 0.02

// Splash is a body that goes in and out of the water by a way of its own, and
// the water round it. It is read-only once made.
type Splash struct {
	// fine is its skin in the patches it throws water by, and coarse in those
	// that make the water give way.
	fine, coarse *hide
	pool         *wake.Pool
	water        wake.Water
}

// NewSplash is a body by its closed skin as it is at any one moment, on some
// water. Its places are on the sea, in metres: x east, y up and z south. A skin
// of no size is refused.
func NewSplash(faces []wake.Face, water wake.Water) (*Splash, error) {
	box := maths.EmptyBounds()
	for _, face := range faces {
		for _, corner := range face {
			box.Min = lower(box.Min, corner)
			box.Max = higher(box.Max, corner)
		}
	}
	size := box.Max.Sub(box.Min)
	long := math.Max(size.X, math.Max(size.Y, size.Z))
	pool, err := wake.NewPool(long, water)
	if err != nil {
		return nil, err
	}
	return &Splash{pool: pool, water: water,
		coarse: hideOf(faces, long/coarsely),
		fine:   hideOf(faces, math.Max(long/finely, leastGrain))}, nil
}

// Stance is how the body stands at a moment in seconds, given its faces then,
// in the order it was made of, and how high the water stands at a place east
// and south with nothing the body does to it.
func (splash *Splash) Stance(when float64, faces []wake.Face,
	stands func(east, south float64) float64) Stance {
	water := sheetOf(stands)
	return Stance{When: when, fine: splash.fine.posed(faces, water),
		coarse: splash.coarse.posed(faces, water)}
}

// shutting is how long the water stays open behind a body that goes in faster
// than water can follow, as a multiple of the root of how thick the body is
// over gravity. It is what is seen of balls let fall into a tank.
const shutting = 1.7

// shuts is how long the water stays open behind the body, in seconds.
func (splash *Splash) shuts() float64 {
	return shutting * math.Sqrt(2*splash.coarse.thick/gravity)
}

// Back is for how many seconds before a while the body's stances are looked at:
// till its skin has done dripping, and the water has shut behind it.
func (splash *Splash) Back() float64 {
	return math.Max(drips, splash.shuts())
}

// Follows is for how many seconds what the body did is followed, but for the
// foam it left.
func (splash *Splash) Follows() float64 { return splash.pool.Follows() }

// Lathers is for how many seconds that is.
func (splash *Splash) Lathers() float64 { return Lathers(splash.water) }

// Apart is how many seconds there may be from one stance of the body to the
// next, for the water to be stirred as it would be: more for a larger one.
func (splash *Splash) Apart() float64 { return splash.pool.Apart() }

// Stirred is what a body did to the water in one while: what it threw up, the
// foam that makes, now and soon, and the room it takes up at the end of it.
type Stirred struct {
	While
	Foam  []wake.Spot
	Taken wake.Taken
	// touches is whether any of it was in the water, and fastest how fast any
	// of it went, in metres a second.
	touches bool
	fastest float64
}

// Stirs is what the body did in the while between the last two of some stances,
// one after another, that go back for as long as Back before it. There are two
// of them at the least.
func (splash *Splash) Stirs(stances []Stance) Stirred {
	fine, coarse := seen{}, seen{}
	for _, one := range stances {
		fine.when = append(fine.when, one.When)
		fine.patches = append(fine.patches, one.fine)
		coarse.patches = append(coarse.patches, one.coarse)
	}
	coarse.when = fine.when
	last := fine.last()
	ended := fine.when[last]
	body, holes := splash.presses(coarse)
	ahead, across := laid(stances[last].middle())
	made := Stirred{touches: len(body) > 0,
		Taken: splash.pool.Takes(ended, ahead, across, body, holes)}
	for index := range coarse.patches[last] {
		made.fastest = math.Max(made.fastest, coarse.goes(last, index).Len())
	}
	thrown := append(splash.throws(fine), splash.drags(fine)...)
	spurts := splash.spurts(coarse)
	made.Foam = append(append(splash.washed(fine),
		froth(thrown, spatters*splash.fine.grain, ended)...),
		froth(spurts, spatters*splash.coarse.grain, ended)...)
	made.While = While{Began: fine.when[last-1], Ended: ended,
		Jets: append(append(thrown, spurts...), splash.strings(fine)...)}
	return made
}

// laid is a place on the sea as a pool has it: ahead is north and across east,
// from the sea's own origin.
func laid(at maths.Vec) (ahead, across float64) { return -at.Z, at.X }

// Stands is how the water stands about the body at a stance, from what the body
// did in the whiles up to then, one after another and as far back as Follows.
// It is laid as a passage of which nothing more is said (arid.Passage): from
// the sea's own origin, and north. It is nil for a body that has not touched
// the water in all that time.
func (splash *Splash) Stands(now Stance, did []Stirred) *wake.Raised {
	var past []wake.Taken
	var fastest float64
	touches := false
	for _, each := range did {
		past = append(past, each.Taken)
		fastest = math.Max(fastest, each.fastest)
		touches = touches || each.touches
	}
	if !touches {
		return nil
	}
	ahead, across := laid(now.middle())
	return splash.pool.Stands(now.When, ahead, across, fastest, past)
}

// Lather is how the foam lies at a time in seconds that the body made in some
// whiles, as far back as Lathers. Each is laid as Stands is, and none of it
// goes along with the body.
func (splash *Splash) Lather(when float64, white []wake.Spot) []*wake.Raised {
	return wake.Lather(white, spatters*half*splash.fine.grain, when,
		splash.water)
}

// farther is how many times longer than a hull's a splash's cloud may be: it is
// only some leaps long, and most of it has nothing in it.
const farther = 4

// Cloud is where all the drops now are that the body has thrown up and let go
// of in some whiles. Round.Holds may be left out, for a body bends, and the
// drops within it are not seen.
func (splash *Splash) Cloud(did []Stirred, round Round) *Cloud {
	grain, fastest := splash.fine.grain, 0.0
	whiles := make([]While, len(did))
	for index, each := range did {
		whiles[index] = each.While
		fastest = math.Max(fastest, each.fastest)
	}
	for fastest*Lives > farther*longways*finer*grain {
		grain *= 2
	}
	if round.Holds == nil {
		round.Holds = func(maths.Vec) bool { return false }
	}
	return NewCloud(whiles, round, grain)
}
