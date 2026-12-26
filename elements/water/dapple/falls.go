// This file is the light at a place in the water or over it: all that goes by
// there of what each square of a sheet bends down or throws up.

package dapple

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Falls is light at a place.
type Falls struct {
	// From is the way to where it comes from, one long.
	From maths.Vec
	// Share is how much lands there on a surface that faces it, as a share of
	// what the sun lands on one that faces the sun in the open.
	Share float64
	// Far is how many metres it has come from the water's surface.
	Far float64
}

// Numbers are what the light at a place is reckoned by that are no law of
// light.
type Numbers struct {
	// Overlaps is how far the light of a square spreads past it as it leaves
	// the water, in sides of the square. The squares' light runs together so,
	// and flat water is even to one part in a hundred.
	Overlaps float64
	// Disc is how much of the square of the sun's width the ways to it vary by
	// along one way across it.
	Disc float64
	// Reaches is how many times as far as a sheet's climbs vary the steepest
	// of them are looked for. Light off steeper water is left out.
	Reaches float64
	// Margin is how many squares further than that are looked at each way.
	Margin float64
	// Lowest is how far from upright the light may go that is looked for, in
	// radians.
	Lowest float64
	// Most is how many squares are looked at for a place. Where more might
	// send light there, they are taken twice as long.
	Most int
	// Smooths is at which of its Levels a sheet is asked how high it stands
	// about a place.
	Smooths int
	// Sinks is how far under the water's surface a place has to be, in metres,
	// to be in the water. The surface itself, and foam on it, are not.
	Sinks float64
	// Deepest is how far under it the net of light is looked for, in metres.
	// From half of that it goes, and there the light is even (Shows).
	Deepest float64
}

// numbers are the ones used. Overlaps and Disc are worked out, and the others
// are picked: with fewer squares, or less steep ones, the net is seen to
// change, and any deeper it is broad and faint.
var numbers = Numbers{Overlaps: 0.55, Disc: 1.0 / 16, Reaches: 2.5, Margin: 2,
	Lowest: 1.52, Most: 1600, Smooths: Levels / 2, Sinks: 0.01, Deepest: 12}

// Known are the numbers the light at a place is reckoned by, for whoever
// reckons it on a device.
func Known() Numbers { return numbers }

// Shows is how much of the net of light shows at a place so many metres under
// the water: all of it near the surface, and none where the light is as even as
// under flat water.
func Shows(deep float64) float64 {
	return 1 - maths.Smooth(numbers.Deepest*half, numbers.Deepest, deep)
}

// Flat is a sun's light under water that lies flat, of an index. A sun that has
// set gives none, there or anywhere.
func Flat(sun Sun, index float64) Falls {
	if sun.Toward.Y <= 0 {
		return Falls{}
	}
	beam := turned(sun, index, false).off(0, 0)
	return Falls{From: beam.way.Neg(), Share: beam.light / -beam.way.Y}
}

// Under is a sun's light at a place under the water, which has an index. Past
// the sheet's edge the water is flat.
func (sheet *Sheet) Under(place maths.Vec, sun Sun, index float64) Falls {
	return sheet.falls(place, turned(sun, index, false))
}

// Over is a sun's light that the water throws up at a place over it. None is
// thrown up from past the sheet's edge, so high over the water there is none.
func (sheet *Sheet) Over(place maths.Vec, sun Sun, index float64) Falls {
	return sheet.falls(place, turned(sun, index, true))
}

// falls is the light at a place that goes by there off all of the sheet's
// squares.
func (sheet *Sheet) falls(place maths.Vec, bend bend) Falls {
	if bend.toward.Y <= 0 {
		return Falls{}
	}
	from := sheet.stripOf(place, bend)
	level, step := sheet.level(from)
	from = from.broader(numbers.Margin * step)
	aft := sheet.Aft + (step-sheet.Step)*half - place.X
	port := sheet.Port + (step-sheet.Step)*half - place.Z
	low, high := from.rows()
	row, last := run((low-port)/step, (high-port)/step, sheet.Across>>level,
		bend.thrown)
	var sum gathered
	for ; row <= last; row++ {
		starboard := port + float64(row)*step
		low, high = from.columns(starboard)
		column, end := run((low-aft)/step, (high-aft)/step,
			sheet.Ahead>>level, bend.thrown)
		for ; column <= end; column++ {
			one := sheet.near(level, column, row)
			sum.takes(one, maths.V(-aft-float64(column)*step,
				place.Y-one.high(), -starboard), step, bend)
		}
	}
	return sum.falls()
}

// run is from which whole number to which there are between two others, and
// kept to those of so many squares in a row, from nought, where it is to be.
func run(low, high float64, count int, kept bool) (first, last int) {
	first, last = int(math.Ceil(low)), int(math.Floor(high))
	if kept {
		return max(first, 0), min(last, count-1)
	}
	return first, last
}

// gathered is light at a place as it is added up: which way it goes, as long as
// how much there is, and how far it has come, times that.
type gathered struct {
	goes maths.Vec
	far  float64
}

// takes adds the light of a square of so many metres a side that goes by a
// place, which lies so far off the square's middle.
func (sum *gathered) takes(one Square, off maths.Vec, step float64,
	bend bend) {
	beam := bend.off(float64(one.Ahead), float64(one.Across))
	far := off.Dot(beam.way)
	// light goes on and not back, but for a place in the square itself
	if beam.light == 0 || one.Open == 0 || far < -step {
		return
	}
	far = math.Max(far, 0)
	light := beam.light * float64(one.Open) * step * step *
		one.spreads(beam, far, step).at(off, bend.blurs*far*far)
	sum.goes = sum.goes.Add(beam.way.Scale(light))
	sum.far += light * far
}

// spreads is how the light of a square of so many metres a side has spread when
// it has gone so far: by the square itself, whose two sides part or close as
// the light goes on, for the water is hollowed, and by how rough it is.
func (one Square) spreads(beam beam, far, step float64) spread {
	lies := across(beam.way)
	parts := func(ahead, across float32) maths.Vec {
		return beam.byAhead.Scale(float64(ahead)).
			Add(beam.byAcross.Scale(float64(across))).Scale(far)
	}
	wide := numbers.Overlaps * step
	lies.takes(maths.V(1, float64(one.Ahead), 0).
		Add(parts(one.AheadAhead, one.AheadAcross)).Scale(wide))
	lies.takes(maths.V(0, float64(one.Across), 1).
		Add(parts(one.AheadAcross, one.AcrossAcross)).Scale(wide))
	unseen := far * math.Sqrt(float64(one.Rough)*half)
	lies.takes(beam.byAhead.Scale(unseen))
	lies.takes(beam.byAcross.Scale(unseen))
	return lies
}

// falls is the light that was gathered.
func (sum gathered) falls() Falls {
	light := sum.goes.Len()
	if light < least {
		return Falls{}
	}
	return Falls{From: sum.goes.Scale(-1 / light), Share: light,
		Far: sum.far / light}
}
