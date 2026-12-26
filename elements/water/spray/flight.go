// This file is the water once it has left the skin: the sheet tears into
// fingers, the fingers into drops of some sizes, and each drop flies as its
// weight and the air have it.

package spray

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// size is one size of drop a sheet breaks into: how many metres across, and
// what share of the jet's faces is in such drops. A thread of them comes apart
// into so many pieces, each off its way by up to a share of its speed, and a
// piece gets wider by so much for each metre it has flown.
type size struct {
	across, share, scatters, spreads float64
	pieces                           int
}

// sizes are the drops there are. Picked: real spray has every size from a
// pea to a mist. The largest fly as thrown, in strings, and fall back beside
// the body; the next are stopped by the air in some metres; and the finest go
// where the wind goes at once, as a mist with no pieces to see.
var sizes = [...]size{{1.6e-3, 0.52, 0.05, 0.004, 3},
	{0.45e-3, 0.36, 0.09, 0.012, 4}, {0.1e-3, 0.12, 0, 0.11, 1}}

// veil is which of the sizes is the mist. The air tears that off a sheet, and
// only off one that goes fast through it: none of it up to calm metres a second
// and all there can be from gusty up.
//
// They are from Beaufort's scale: in a wind of ten metres a second no wave's
// crest breaks into spindrift yet, and in one of twenty every one does.
const veil, calm, gusty = 2, 10.0, 20.0

// gravity is how fast a drop gathers speed as it falls, in metres a second a
// second.
const gravity = 9.80665

// airy is the density of air over that of sea water, and thickly how thickly
// air flows, its kinematic viscosity in square metres a second: air at sea
// level at fifteen degrees.
const airy, thickly = 1.225 / 1025, 1.48e-5

// Schiller and Naumann's drag of a ball: how much more a fast one is held
// back than a slow one is by Stokes' law, by its Reynolds number.
const stokes, naumann, naumannPower = 18, 0.15, 0.687

// slowed is how fast the air takes a drop's speed through it away, a share a
// second, at a speed in metres a second.
func (one size) slowed(speed float64) float64 {
	reynolds := speed * one.across / thickly
	return stokes * airy * thickly / (one.across * one.across) *
		(1 + naumann*math.Pow(reynolds, naumannPower))
}

// brakes is how fast each size of drop is slowed by its speed, looked up and
// not worked out for every step of every drop: brakeSteps speeds, each
// brakeStep faster than the last.
var brakes = func() (made [len(sizes)][brakeSteps]float64) {
	for index, one := range sizes {
		for step := range made[index] {
			made[index][step] = one.slowed(float64(step) * brakeStep)
		}
	}
	return made
}()

// brakeSteps and brakeStep are the table's size and its step in metres a
// second: up to 64, past which a drop is slowed as at that.
const brakeSteps, brakeStep = 257, 0.25

// brake is how fast a size of drop is slowed at a speed, from the table.
func brake(which int, speed float64) float64 {
	at := math.Min(speed/brakeStep, brakeSteps-1)
	below := min(int(at), brakeSteps-2)
	part := at - float64(below)
	return brakes[which][below]*(1-part) + brakes[which][below+1]*part
}

// stride is how long a drop is flown by one step, in seconds.
const stride = 1.0 / 40

// flown is where a drop of a size is after some seconds in air that goes with
// a wind, given where it left the water and how fast it went. The air holds it
// so hard, as a share of how hard it holds a drop by itself.
//
// Until it comes loose, so many seconds on, it goes in a string with the
// largest: a mist is torn off a sheet all the way up, and not where the sheet
// leaves the water.
func flown(which int, at, way, wind maths.Vec, grips, loose,
	seconds float64) maths.Vec {
	steps := math.Ceil(seconds / stride)
	if steps < 1 {
		return at
	}
	each := seconds / steps
	falls := maths.V(0, -gravity*each, 0)
	against := way.Sub(wind)
	for step := range int(steps) {
		in := math.Min(1, math.Max(0, loose/each-float64(step)))
		speed := against.Len()
		// the air's hold is taken as it is at the end of the step, or the
		// finest drops would be flung back and forth
		against = against.Add(falls).Scale(1 / (1 + each*grips*
			(in*brake(0, speed)+(1-in)*brake(which, speed))))
		at = at.Add(against.Add(wind).Scale(each))
	}
	return at
}

// lowly is how much of the wind ten metres up there is where the drops fly, a
// metre or two over the water.
const lowly = 0.8

// Lives is how long a drop off a skin is followed, in seconds: what a body
// threw up longer ago than that is no part of its cloud. Nearly all has fallen
// back by then, and what is left is a mist too thin to see.
const Lives = 1.9

// fades is from what share of its life a drop is let go, little by little.
const fades = 0.55

// airs is how some water is in the air: for how many seconds it is followed,
// how long at the most its drops stay in the strings they left in, and how hard
// the air holds them, as a share of how hard it holds a drop by itself.
//
// ragged is how unevenly it leaves, as a share of how a sheet off a skin does,
// and draws how much slower the one end of a string goes than the other, as a
// share of its speed: such a string is drawn out as it flies, and comes apart
// into its pieces one behind another. gaps is what share of the string is empty
// by then, where a piece of it has drawn together.
//
// fine is how large the tears in it are, as a multiple of those in a sheet off
// a yacht's bow, and hasty how many times faster than such tears do by
// themselves they come and go, over once.
//
// drops are the sizes of drop it breaks into. None are said for a sheet that a
// hull throws up as it goes: that breaks into all there are, and has as much
// mist as the air tears off it (flight.veiled).
type airs struct {
	lives, parts, grips, ragged, draws, gaps, fine, hasty float64
	drops                                                 []size
}

// largest is all the water in the largest drops there are, with no mist torn
// off.
var largest = []size{{across: sizes[0].across, share: 1,
	scatters: sizes[0].scatters, spreads: sizes[0].spreads,
	pieces: sizes[0].pieces}}

// mists is water that is blown out along with a lot of air: the same drops, but
// more of them small, and the smallest in more pieces than off a skin. Picked
// by eye. The finest stay where they come loose long after the rest is down, so
// with much more of them, or with them in wide pieces, it is as smooth as
// steam.
var mists = []size{{sizes[0].across, 0.40, 0.07, 0.010, 4},
	{sizes[1].across, 0.35, 0.09, 0.022, 4},
	{sizes[2].across, 0.25, 0.08, 0.055, 3}}

// strung is water that stands up out of the sea in strings: the drops of a
// sheet, each string of them in more pieces, for it is drawn out from its foot
// to its top.
var strung = []size{{sizes[0].across, sizes[0].share, 0.07, 0.004, 6},
	{sizes[1].across, sizes[1].share, 0.11, 0.012, 6}, sizes[2]}

// gouts is water that goes up already broken: next to no mist, and pieces that
// are flung every way out of the strings they left in. Picked by eye.
var gouts = []size{{sizes[0].across, 0.64, 0.16, 0.006, 6},
	{sizes[1].across, 0.28, 0.20, 0.016, 5}, {sizes[2].across, 0.08, 0, 0.11, 1}}

// breaks is the sizes of drop some water breaks into.
func (air airs) breaks() []size {
	if air.drops == nil {
		return sizes[:]
	}
	return air.drops
}

// sooner is how many times as fast as in a sheet off a yacht's bow the tears in
// some water come and go: small ones do sooner, as small waves do.
func (air airs) sooner() float64 {
	return (1 + air.hasty) / math.Sqrt(air.fine)
}

// holds is how much of its own stretch of a string a piece of it still fills,
// some seconds after the water left, as a share: all of it at first, and less
// as it draws together into a lump with a gap on either side.
func (air airs) holds(old float64) float64 {
	return 1 - air.gaps*maths.Smooth(0, air.parts, old)
}

// thin is how water off a skin is in the air, a thin sheet that is soon torn.
var thin = airs{lives: Lives, parts: 2 * tears, grips: 1, ragged: 1, fine: 1}

// A sheet comes off a hull in bursts, so many metres long and lasting so many
// seconds, and tears into fingers and then strings, so wide and so long-lived.
// Picked by eye. A piece of water is thrown for as long as a bow's shoulder
// takes to pass it, half a second or so. A tear that lasts as long runs from
// the foot of the sheet to its top, and shorter ones would leave it in balls.
//
// thins is how much of the unevenness of the sheet's thickness is in each,
// hastens how much of that of its speed, and wanders how far each goes off its
// way, as a share of its speed. The thick of a sheet goes fastest. So strings
// side by side go up one way and end at heights of their own, and the sheet is
// feathered; if they wandered as much they would cross, and it would be a fog.
var rents = [...]rent{{1.6, 1.6, 0.50, 0.30, 0.10},
	{0.45, 1.1, 0.42, 0.32, 0.05}, {0.16, 0.8, 0.70, 0.25, 0.03}}

// rent is one kind of tear in a sheet.
type rent struct{ long, lasts, thins, hastens, wanders float64 }

// torn is how a sheet is torn that leaves the skin at a place on the body at a
// time: how thick it is there, more or less than nought on the mean, how much
// faster than the rest it goes, the same, and how far off its way, both as
// shares of its speed. The water slides along the skin so fast, in the body's
// frame.
func torn(own, slides maths.Vec, seconds float64) (thick, faster float64,
	off maths.Vec) {
	for index, kind := range rents {
		drawn, wanders := kind.at(uint64(index), own, slides, seconds)
		thick += kind.thins * drawn
		faster += kind.hastens * drawn
		off = off.Add(wanders)
	}
	return thick, faster, off
}

// uneven is how strongly a torn sheet is thinned and thickened, and tears how
// old it is when it is torn through, in seconds: it leaves the skin whole, and
// is drawn together into strings as it flies. Picked by eye. strays is the mean
// square of how thick torn has it, as measured, which keeps the sheet's whole.
const uneven, tears, strays = 3.0, 0.35, 0.0756

// drawn is how much more than its share of the water a piece of a sheet has
// that is so thick, some seconds after it left the skin: one on the mean.
func drawn(thick, old float64) float64 {
	pulls := uneven * maths.Smooth(0, tears, old)
	return math.Exp(pulls * (thick - pulls*strays*half))
}

// at is one kind of rent at a place on the body at a time. The rents are the
// water's and not the body's: one that is met by the stem goes aft along the
// side. Each goes with the water as long as it lasts, and fades as another
// comes in its place. How high on the skin a place is makes no difference to
// it, for a finger is as wide at its foot as where the ripples leave it.
func (kind rent) at(which uint64, own, slides maths.Vec,
	seconds float64) (thick float64, off maths.Vec) {
	turn := seconds / kind.lasts
	first := math.Floor(turn)
	part := turn - first
	for next := range 2 {
		begun := first + float64(next)
		place := own.Sub(slides.Scale((turn - begun) * kind.lasts)).
			Scale(1 / kind.long)
		share := shared(part, next) / math.Hypot(part, 1-part)
		// four noises for each kind and each time it comes again
		seed := noise.Mix(uint64(int64(begun))<<4|which<<2) << 2
		one := func(noises uint64) float64 {
			return share * noise.Gradient(seed+noises, place.X, half,
				place.Z)
		}
		thick += one(0)
		off = off.Add(maths.V(one(1), one(2), one(3)).Scale(kind.wanders))
	}
	return thick, off
}
