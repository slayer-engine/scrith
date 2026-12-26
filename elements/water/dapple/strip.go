// This file is which part of a sheet sends light to a place: a strip of the
// water from under it, or over it, toward where the light comes from.

package dapple

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// strip is a part of a sheet about a place: from near to far toward where the
// light comes from, and so broad to each side of that.
type strip struct {
	// ahead and across are the way toward where it comes from, on the level,
	// one long.
	ahead, across   float64
	near, far, wide float64
}

// least is the least that anything is divided by.
const least = 1e-9

// stripOf is the part of the sheet whose light may come to a place. How far it
// goes is by how deep under the water there the place is, or how high over it,
// and by how far the sheet's climbs may turn the light.
func (sheet *Sheet) stripOf(place maths.Vec, bend bend) strip {
	flat := bend.off(0, 0)
	level := math.Hypot(flat.way.X, flat.way.Z)
	made := strip{ahead: 1}
	if level > least {
		made.ahead, made.across = -flat.way.X/level, -flat.way.Z/level
	}
	leans := math.Atan2(level, math.Abs(flat.way.Y))
	shallow, deep := sheet.between(place, made, math.Tan(leans))
	climbs := numbers.Reaches * math.Sqrt(sheet.Leans)
	along := climbs * flat.byAhead.Scale(made.ahead).
		Add(flat.byAcross.Scale(made.across)).Len()
	aside := climbs * flat.byAcross.Scale(made.ahead).
		Sub(flat.byAhead.Scale(made.across)).Len()
	least := math.Tan(math.Max(leans-along, -numbers.Lowest))
	made.near = math.Min(shallow*least, deep*least)
	made.far = deep * math.Tan(math.Min(leans+along, numbers.Lowest))
	made.wide = aside * math.Hypot(deep, made.far)
	return made
}

// between is how deep under the water a place is, or how high over it, at the
// least and at the most: where it is itself, and where light comes from that
// goes so far on the level for each metre up or down.
func (sheet *Sheet) between(place maths.Vec, toward strip,
	goes float64) (shallow, deep float64) {
	here := math.Abs(place.Y - sheet.stands(place.X, place.Z))
	there := math.Abs(place.Y - sheet.stands(
		place.X+toward.ahead*here*goes, place.Z+toward.across*here*goes))
	return math.Min(here, there), math.Max(here, there)
}

// stands is how high the water stands about a place, by its longer waves, and
// past the sheet's edge as high as at the edge.
func (sheet *Sheet) stands(ahead, across float64) float64 {
	step := sheet.Step * float64(int(1)<<numbers.Smooths)
	first := (step - sheet.Step) * half
	return sheet.near(numbers.Smooths,
		int(math.Round((ahead-sheet.Aft-first)/step)),
		int(math.Round((across-sheet.Port-first)/step))).high()
}

// high is how high the square stands.
func (one Square) high() float64 { return float64(one.Height) }

// near is a square of a level by its column and its row. Past the sheet's edge
// it is flat water, as high as at the edge.
func (sheet *Sheet) near(level, column, row int) Square {
	ahead, across := sheet.Ahead>>level, sheet.Across>>level
	held, kept := max(0, min(column, ahead-1)), max(0, min(row, across-1))
	one := sheet.levels[level][kept*ahead+held]
	if held == column && kept == row {
		return one
	}
	return Square{Height: one.Height, Open: 1}
}

// level is how coarse a strip's squares are taken for no more than Most of them
// to be looked at, and how long the side of one is.
func (sheet *Sheet) level(from strip) (level int, step float64) {
	step = sheet.Step
	for level < Levels-1 &&
		((from.far-from.near)/step+2*numbers.Margin)*
			(2*from.wide/step+2*numbers.Margin) > float64(numbers.Most) {
		level, step = level+1, step*2
	}
	return level, step
}

// broader is a strip so much longer and broader every way.
func (from strip) broader(by float64) strip {
	from.near, from.far, from.wide = from.near-by, from.far+by, from.wide+by
	return from
}

// rows are how far to starboard of its place a strip goes, from port.
func (from strip) rows() (first, last float64) {
	aside := from.wide * math.Abs(from.ahead)
	one, other := from.near*from.across, from.far*from.across
	return math.Min(one, other) - aside, math.Max(one, other) + aside
}

// columns are how far ahead of its place a strip begins and ends along a row
// that is so far to starboard of it. One it does not cross ends before it
// begins.
func (from strip) columns(starboard float64) (first, last float64) {
	first, last = inside(from.near, from.far, starboard*from.across,
		from.ahead)
	one, other := inside(-from.wide, from.wide, starboard*from.ahead,
		-from.across)
	return math.Max(first, one), math.Min(last, other)
}

// inside is between which numbers one may be for what is so much at nought, and
// grows by so much for each one more, to be from low to high.
func inside(low, high, at, grows float64) (first, last float64) {
	if math.Abs(grows) >= least {
		one, other := (low-at)/grows, (high-at)/grows
		return math.Min(one, other), math.Max(one, other)
	}
	if at < low || at > high {
		return 1, 0
	}
	return math.Inf(-1), math.Inf(1)
}
