// This file is what water makes of the surface it clings to. A film of it is a
// clear coat: it shines as water does, and leans this way and that as it runs
// down in threads and sheets, so what the surface mirrors is drawn out and
// broken. What is rough and wet through sends back less of its own light.

package wet

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/texture"
)

// Look is what the water on a body makes of one place on it.
type Look struct {
	// Film is the share of the place that water runs over, and Damp the share
	// that is wet through.
	Film, Damp float64
	// Tilts is how the top of the film leans, in metres for each metre along
	// it, as what it takes from the surface's way out in the body's frame.
	Tilts maths.Vec
	// Lost is the variance of those of the film's slopes that are too fine for
	// the pixel to show.
	Lost float64
}

// Numbers is what the look of water on a body is made of, for a renderer that
// works it out on a device of its own. All but Index, Spread and Glass are
// picked by eye, and so they are art.
type Numbers struct {
	// Sizes are how broad the threads and sheets are that water runs down in,
	// in metres, and Slopes how steeply each kind leans, on the mean of its
	// steepest and its flattest places.
	Sizes, Slopes [3]float64
	// Seed is where the noise they are made of begins, and Apart how far apart
	// it is read to find how it slopes, as a share of their breadth.
	Seed  int
	Apart float64
	// Draws is how many times as long as they are broad they are.
	Draws float64
	// Frays is how far up and down the top edge of the water runs in fingers,
	// in metres, and Soft how far to each side of it the water comes in.
	Frays, Soft float64
	// Deep is how far under its top edge the water runs thickest, in metres,
	// Thin how much of its slope it has at that edge, as a share, and Level how
	// much where the surface lies level and nothing runs.
	Deep, Thin, Level float64
	// Spread is how much a slope of the noise varies, one way, as measured
	// over four hundred thousand places.
	Spread float64
	// Index is the refractive index of water, and Glass that of a gloss that
	// says none (thing.Material).
	Index, Glass float64
	// Fine is how much the ripples on the film vary in slope that are finer
	// than any of Sizes, and which no pixel shows.
	Fine float64
	// Dark is the share of its own light that a matt surface loses wet through.
	//
	// The water sends some of that light back down to it, over and over, and
	// each time it takes a part. A grey one that sends back a half when it is
	// dry sends back a third when it is wet (Lekner and Dorf 1988).
	Dark float64
	// Beside is how far out past a body's breadth a place on it may be, in
	// metres, and Facing the least a leaning top may face who looks at it.
	Beside, Facing float64
}

// numbers are those of every Look.
var numbers = Numbers{Sizes: [3]float64{0.22, 0.075, 0.026},
	Slopes: [3]float64{0.05, 0.11, 0.18}, Seed: 7919, Apart: 0.1, Draws: 6,
	Frays: 0.16, Soft: 0.07, Deep: 0.8, Thin: 0.4, Level: 0.35, Spread: 0.49,
	Index: 1.333, Glass: 1.5, Fine: 0.0012, Dark: 0.36, Beside: beside,
	Facing: 0.05}

// Known is the numbers a Look is made of.
func Known() Numbers { return numbers }

// On is what the water makes of a place on the body whose surface faces out
// there, both in the body's frame, for a pixel so many metres wide.
func (reach *Reach) On(place, out maths.Vec, width float64) Look {
	film, damp := reach.under(place)
	if !(damp > -numbers.Frays-numbers.Soft) {
		return Look{}
	}
	tilts, lost, frays := reach.runs(place, width)
	look := Look{Film: reach.shows(film, frays), Damp: reach.shows(damp, frays)}
	thick := numbers.Thin + (1-numbers.Thin)*
		maths.Smooth(0, numbers.Deep, film)
	level := 1 - (1-numbers.Level)*out.Y*out.Y
	leans := thick * level * math.Max(1, reach.Amount)
	look.Tilts = tilts.Scale(look.Film * leans)
	look.Lost = lost*leans*leans + numbers.Fine
	return look
}

// shows is the share of a place that has water on it whose top is so far over
// the place, where its edge is drawn up or down so much.
func (reach *Reach) shows(over, frays float64) float64 {
	return math.Min(1, reach.Amount) * maths.Smooth(-numbers.Soft,
		numbers.Soft, over+numbers.Frays*frays)
}

// runs is how the water leans that runs down over a place, all of it as thick
// as it gets, the variance of the slopes a pixel so wide does not show, and how
// far up or down it draws the water's edge there, from -1 to 1.
//
// What it is made of is noise, drawn out along the way the water runs, that
// goes that way with it.
func (reach *Reach) runs(place maths.Vec, width float64) (tilts maths.Vec,
	lost, frays float64) {
	down := maths.V(-reach.Slants, -1, 0).Unit()
	along := place.Dot(down)
	drawn := place.Add(down.Scale((along-reach.Slid)/numbers.Draws - along))
	for kind, size := range numbers.Sizes {
		slope, here := sloped(uint64(numbers.Seed+kind), drawn.Scale(1/size))
		if kind == 0 {
			frays = here
		}
		shown, steep := texture.Detail(width, size), numbers.Slopes[kind]
		tilts = tilts.Add(slope.Scale(steep * shown))
		lost += (1 - shown*shown) * steep * steep * numbers.Spread
	}
	drawnOut := tilts.Dot(down) * (1 - 1/numbers.Draws)
	return tilts.Sub(down.Scale(drawnOut)), lost, frays
}

// sloped is how the noise of a seed slopes at a place, for each cell of it, and
// how high it is there.
func sloped(seed uint64, at maths.Vec) (slope maths.Vec, here float64) {
	here = noise.Gradient(seed, at.X, at.Y, at.Z)
	return maths.V(
		noise.Gradient(seed, at.X+numbers.Apart, at.Y, at.Z)-here,
		noise.Gradient(seed, at.X, at.Y+numbers.Apart, at.Z)-here,
		noise.Gradient(seed, at.X, at.Y, at.Z+numbers.Apart)-here,
	).Scale(1 / numbers.Apart), here
}

// Tilted is the way out of the top of a film that leans so on a surface which
// faces out there, all in one frame, for who looks from a way. It is the
// surface's own where the film would face away from them.
func Tilted(out, from, tilts maths.Vec) maths.Vec {
	across := tilts.Sub(out.Scale(tilts.Dot(out)))
	tilted := out.Sub(across).Unit()
	if !(tilted.Dot(from) > numbers.Facing) {
		return out
	}
	return tilted
}

// Coats is the gloss and the refractive index of a surface that is no metal
// (thing.Material) with the water on it. Under water that is whole a dry
// surface's own gloss hardly shows: the two are too much alike.
func (look Look) Coats(gloss, index float64) (wetGloss, wetIndex float64) {
	if !(index > 0) {
		index = numbers.Glass
	}
	return gloss + look.Film*(1-gloss), index +
		look.Film*(numbers.Index-index)
}

// Spreads is how much those slopes of a surface vary that are too fine to see,
// with the water on it. Without, they vary so much, or for a surface that says
// nothing of that by how far from polished it is (thing.Material's
// SlopeVariance and Satin). Where no water runs it is left as it was.
func (look Look) Spreads(variance, satin float64) float64 {
	if look.Film == 0 {
		return variance
	}
	if !(variance > 0) {
		rough := math.Min(satin, 1) * math.Min(satin, 1)
		variance = rough * rough
	}
	return variance + look.Film*(look.Lost-variance)
}

// Keeps is the share of its own light a surface of such a gloss still sends
// back with the water on it. One that is glossy has a clear coat already, and
// hardly darkens.
func (look Look) Keeps(gloss float64) float64 {
	return 1 - numbers.Dark*look.Damp*(1-math.Min(1, math.Max(0, gloss)))
}
