// This file is a hole in a body that air is blown up out of, with water in it,
// as the vents are that a submarine lets the air out of her tanks by when she
// goes down (vents.go). Over the water that is a ragged white plume. With a
// little water on it the spout throws that up, and with more its air only comes
// up as a boil (boil.go).

package spray

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Spout is a hole in a body that air and water are blown up out of.
type Spout struct {
	// At is the middle of its mouth, in the frame the body's skin is in, and
	// Across how wide that is, in metres.
	At     maths.Vec
	Across float64
	// High is how high over its mouth most of it goes where no wind blows, in
	// metres.
	High float64
	// From is when it begins to blow, on the clock the body's moments are told
	// by, and For how long it does, in seconds.
	From, For float64
}

// wakens is how many seconds a spout takes to blow with all it has, tires what
// share of that it has lost by the end, for the tank behind it fills, and
// dribbles how many seconds more the last of its air takes. Picked by eye.
const wakens, tires, dribbles = 0.6, 0.45, 4.0

// blows is how hard a spout blows at a time in seconds, as a share of the most
// it does.
func (spout Spout) blows(when float64) float64 {
	old := when - spout.From
	if !(old > 0) {
		return 0
	}
	return maths.Smooth(0, wakens, old) *
		(1 - tires*math.Min(1, old/spout.For)) *
		(1 - maths.Smooth(spout.For, spout.For+dribbles, old))
}

// blown is how the water is in the air that a spout blows out. The air goes up
// with it and so hardly holds it, and tears it as fast as it blows. It is not
// much drawn out from the plume's foot to its top, or its puffs would run into
// one. Picked by eye.
var blown = airs{grips: 0.15, ragged: 0.8, draws: 0.15, gaps: 0.5, fine: 0.35,
	hasty: 4, drops: mists}

// drifts is for how many seconds a spout's mist is followed after its water is
// down again, and strings for what share of the time that takes its drops may
// stay in those. Picked by eye.
const drifts, strings = 1.0, 0.6

// reached is how high a spout's largest drops go that leave at each of the
// speeds the brakes are known for, in metres, where no wind blows.
var reached = func() (made [brakeSteps]float64) {
	for step := range made {
		for up := float64(step) * brakeStep; up > 0; {
			up = math.Max(0, up-gravity*stride) /
				(1 + stride*blown.grips*brake(0, up))
			made[step] += up * stride
		}
	}
	return made
}()

// upward is how fast the water leaves a spout, in metres a second, for most of
// it to go so many metres high.
func upward(high float64) float64 {
	above, _ := slices.BinarySearch(reached[:], high)
	above = max(1, min(above, brakeSteps-1))
	share := (high - reached[above-1]) / (reached[above] - reached[above-1])
	return (float64(above-1) + math.Min(1, share)) * brakeStep
}

// gusts is how many jets a spout's plume is made of in each while, each faster
// than the last, and slowest how fast the first goes, as a share of the last.
//
// Each of them comes in puffs, that last for so many seconds. flares is how far
// aside one goes, as a share of how fast it goes up, by a noise that is one at
// the most, and swells how much more or less water one has than the next, as
// the power of e at that most. Picked by eye.
const gusts, slowest, puffs, flares, swells = 6, 0.25, 0.10, 0.16, 3.5

// swelled is e to that power on the mean, as measured, which keeps a spout's
// water whole.
const swelled = 1.54

// laden is how much area of drops there is in each cubic metre a spout blows
// out, in square metres seen from one side. Picked by eye: a vent's plume is as
// white as snow at its foot and thins out over its upper half.
const laden = 10.0

// through is how much water a spout's plume still breaks out of, as a share of
// how high it goes over its mouth. Picked by eye.
const through = 0.35

// gives is how much air and water a spout gives when it blows with all it has,
// in cubic metres a second.
func (spout Spout) gives() float64 {
	return upward(spout.High) * math.Pi / 4 * spout.Across * spout.Across
}

// Lives is for how many seconds what a spout throws up is followed.
func (spout Spout) Lives() float64 {
	return math.Min(2*upward(spout.High)/gravity+drifts, lasting)
}

// Throws is what a spout throws up between two moments. With water over its
// mouth it throws that up from the surface, less high the deeper it is, and out
// of more of it as its air spreads on the way.
func (spout Spout) Throws(before, after Moment) []Jet {
	from, to := before.Body.Out(spout.At), after.Body.Out(spout.At)
	deep := math.Max(0, after.Stands(to.X, to.Z)-to.Y)
	clears := math.Max(0, 1-deep/(through*spout.High))
	strong := spout.blows(after.When) * clears * clears
	if !(strong > 0) {
		return nil
	}
	seconds, passes := after.When-before.When, to.Sub(from)
	one := Jet{from: from.Add(maths.V(0, deep, 0)), passes: passes,
		own: spout.At, way: passes.Scale(1 / seconds), air: blown,
		faces: laden * strong * spout.gives() * seconds / gusts}
	one.air.lives = spout.Lives()
	quick, wide := upward(spout.High)*math.Sqrt(strong),
		spout.Across+2*opening*deep
	thrown := make([]Jet, gusts)
	for index := range thrown {
		share := slowest + (1-slowest)*(float64(index)+half)/gusts
		thrown[index] = one.gusting(index, after.When, share*quick, wide)
	}
	return thrown
}

// alone is how far apart two gusts of a spout are taken to be, in metres, when
// it is asked how each is torn: far enough for each to be torn by itself.
const alone = 5.0

// gusting is one of the jets of a spout's plume, by its number, at a time in
// seconds: as fast up as it goes and out of a mouth so wide, of water that goes
// along as the jet has it.
func (jet Jet) gusting(number int, when, up, wide float64) Jet {
	seed := noise.Mix(math.Float64bits(jet.own.X)) ^
		math.Float64bits(jet.own.Z) + uint64(number)<<2
	puff := func(which uint64) float64 {
		return noise.Gradient(seed+which, when/puffs, half, half)
	}
	sin, cos := math.Sincos(2 * math.Pi * noise.Stirred(seed))
	jet.along = maths.V(-sin*wide, 0, cos*wide)
	jet.ownAlong = jet.along
	jet.own = jet.own.Add(maths.V(0, 0, alone*float64(number)))
	jet.way = jet.way.Add(maths.V(flares*up*puff(0), up, flares*up*puff(1)))
	jet.faces *= math.Exp(swells*puff(2)) / swelled
	jet.air.parts = strings * 2 * up / gravity
	return jet
}
