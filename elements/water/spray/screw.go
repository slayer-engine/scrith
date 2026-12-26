// This file is a propeller that runs half out of the water, as a fast boat's
// does. Every blade comes up out of the sea with a lump of it and lets go of
// it on the way, and all of that flies up behind the boat in one high narrow
// plume: a roostertail.

package spray

import (
	"math"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// Screw is a propeller on a body that runs half out of flat water.
type Screw struct {
	// At is its middle, in the frame the body's skin is in, and Across how wide
	// the round is that its blades go in, in metres.
	At     maths.Vec
	Across float64
	// Deep is how far under flat water the body's stern reaches, in metres.
	// The water that runs off the bottom of it is what the screw bites.
	Deep float64
}

// sized is how wide across a boat's screws are, as a share of the breadth of
// its stern under the water. Picked, from racers whose stern is some three
// metres broad and whose two screws are half a metre across.
const sized = 0.16

// Screws are so many propellers half out of the water behind a body's stern,
// spread evenly over it: one in the middle of a hull, and two in the middles of
// two hulls. Each is so many metres across, or where that is nought as wide as
// such a boat's are. A body that touches no water has none.
func Screws(body *wake.Body, count int, across float64) []Screw {
	stern := body.Stern(count)
	if across == 0 {
		across = sized * stern.Broad
	}
	made := make([]Screw, len(stern.Across))
	for index, aside := range stern.Across {
		made[index] = Screw{At: maths.V(stern.Aft-across, 0, aside),
			Across: across, Deep: stern.Deep}
	}
	return made
}

// runs and races are how fast a boat goes, in metres a second, when its screws
// begin to throw water up behind it, and when they throw as much as they do.
// Picked by eye: under twenty knots a screw half out of the water only churns.
const runs, races = 7.0, 16.0

// lifts is how fast the highest of a screw's water goes up, as a share of how
// fast the boat goes, and lowest that of the lowest, as a share of the
// highest's. Picked by eye: a racer's plume at a hundred and thirty knots is
// some twelve metres high, and at fifty some three.
const lifts, lowest = 0.27, 0.1

// slips is how fast its water is sent astern through the sea, and opens how far
// the plume opens to each side, both as shares of the boat's speed. Picked by
// eye.
const slips, opens = 0.10, 0.028

// fan is how many jets a screw's plume is made of, each higher than the last.
const fan = 16

// scoops is how much area of drops a second each square metre of a screw's
// round throws up for each metre a second the boat goes, in square metres seen
// from one side. Picked by eye: a racer's plume is white through and through
// for as long as it goes up.
const scoops = 400.0

// lingers is how long a screw's water is followed once the string it left in
// would be down again, in seconds, and lasting the longest any of it is.
const lingers, lasting = 0.7, 5.0

// plumed is how a screw's water is in the air, but for how long. There is so
// much of it that the air goes along and holds it less, it leaves more evenly
// than a sheet does, and a lump of it is flung off a blade's tip and its root
// at once and so drawn out in a string. The blades have beaten its mist out of
// it, however fast it goes. Picked by eye.
var plumed = airs{grips: 0.3, ragged: 0.55, draws: 0.35, gaps: 0.4, fine: 1,
	drops: sizes[:]}

// Lives is how long the water a screw throws up is followed, in seconds, behind
// a boat that goes so fast.
func (screw Screw) Lives(speed float64) float64 {
	return aloft(lifts * speed)
}

// aloft is how long water is followed that goes up so fast.
func aloft(up float64) float64 {
	return math.Min(2*up/gravity+lingers, lasting)
}

// bites is how much of what it can a screw throws whose middle is so far over
// the sea: all of it while the body's stern is in the water, none once that is
// clear of it, and none where the sea has closed over both.
func (screw Screw) bites(over float64) float64 {
	return (1 - maths.Smooth(screw.Deep*half, screw.Deep+screw.Across*half,
		over)) * (1 - maths.Smooth(screw.Across, 3*screw.Across, -over))
}

// Throws is what a screw throws up between two moments.
func (screw Screw) Throws(before, after Moment) []Jet {
	seconds := after.When - before.When
	from, to := before.Body.Out(screw.At), after.Body.Out(screw.At)
	goes := to.Sub(from).Scale(1 / seconds)
	goes.Y = 0
	speed := goes.Len()
	bites := screw.bites(to.Y-after.Comes(to.X, to.Z)) *
		maths.Smooth(runs, races, speed)
	if !(bites > 0) {
		return nil
	}
	passes, on := goes.Scale(seconds), goes.Scale(1/speed)
	starboard := maths.V(-on.Z, 0, on.X)
	one := Jet{from: from, along: starboard.Scale(screw.Across),
		passes: passes, own: from, ownPasses: passes, air: plumed,
		faces: bites * scoops * math.Pi / 4 * screw.Across * screw.Across *
			speed * seconds / fan}
	thrown := make([]Jet, fan)
	for level := range thrown {
		up := lifts * speed * (lowest +
			(1-lowest)*(float64(level)+half)/fan)
		opened := opens * speed * (2*math.Mod(float64(level)*ahead, 1) - 1)
		one.way = starboard.Scale(opened).Sub(on.Scale(slips * speed)).
			Add(maths.Up.Scale(up))
		one.air.lives, one.air.parts = aloft(up), aloft(up)
		thrown[level] = one
	}
	return thrown
}

// churned is how many layers thick a screw leaves the foam in its wash, which
// is as wide as washed of its rounds, and rises how many seconds the air it
// beats in takes to come up. Picked by eye.
const churned, washed, rises = 2.5, 2.2, 0.25

// rained is how thick a foam its plume makes of the lane it comes down on, as a
// share of the wash's. Picked by eye.
const rained = 0.5

// Churned is the water a screw turns white behind a boat that goes so fast: its
// own wash, and all along the lane its plume comes down on.
func (screw Screw) Churned(speed float64) []wake.Churn {
	wide, long := washed*screw.Across, speed*rises
	gives := churned * wide * speed
	falls := 2 * lifts * speed / gravity * speed
	return []wake.Churn{
		{At: screw.At.Sub(maths.V(long*half, 0, 0)), Long: long, Wide: wide,
			Gives: gives},
		{At: screw.At.Sub(maths.V(falls*half, 0, 0)), Long: falls,
			Wide:  2*opens*falls + wide,
			Gives: gives * rained * maths.Smooth(runs, races, speed)}}
}
