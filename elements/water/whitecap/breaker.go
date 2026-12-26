// This file is one band of a sea's waves, where in it they break, and the foam
// they leave.

package whitecap

import (
	"math"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/elements/water/foam"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// front is how far down the front of its wave a breaker's foam begins, in
// radians of the wave: a twentieth of its length ahead of the crest. A crest
// that comes loose slides down before it. Picked by eye.
const front = 0.3

// sharply is how much harder a crest falls than the least that breaks where
// the sea is all white, in spreads of how hard it falls as a rule. What is
// between is thin, and tears at once. Picked by eye.
const sharply = 0.12

// boils is how many seconds the air a breaker drives down takes to come up,
// and trails what share of the thickest foam is left once it has. A breaker is
// solid white only where it is coming down. Both are picked by eye.
const boils, trails = 0.4, 0.35

// stays is the share of what is left that stays, as foam counts it. It is less
// than of the foam a hull beats up, whose bubbles go deeper. Picked by eye.
const stays = 0.05

// fades and gone are how many seconds after a breaker its foam begins to go
// altogether, and when none of it is left: every moment looked back on costs
// as much as the first. By then a tenth of a layer lies there.
const fades, gone = 5, 15

// rate is how many moments a second are looked back on. A breaker of the
// longest waves that count runs on by a metre and a half in one, and is some
// metres deep.
const rate = 8

// whitens is how many seconds of white a place is given each time a wave
// breaks over it: a place half covered for two seconds has one. It was counted,
// on 24 moments of three seas under each of eight winds from five metres a
// second to twenty-four, and is the same for all.
const whitens = 3.7

// breaker is one band of a sea's waves, and where in it they break.
type breaker struct {
	falls *oceantex.Falling
	// over is how hard the surface falls, in spreads, where it begins to
	// break, and rough how much sooner or later it does at each sample.
	over  float64
	rough []float32
	// broke is where it was breaking at each moment that is kept, by the
	// moment's number: that many of them from the sea's nought.
	broke map[int][]fleck
}

// fleck is a sample over which a wave is breaking, and how white it is, from
// nought to one.
type fleck struct {
	at    int32
	white float32
}

// newBreaker is a band whose breakers keep a share of the sea white, or nil for
// one that never breaks.
//
// A place is broken over as often as the surface there comes up through some
// height, which is known for waves that add up at random. The height is the one
// that is passed just often enough.
func newBreaker(falls *oceantex.Falling, white float64) *breaker {
	often := white / whitens
	if !(often > 0 && falls.Often() > often) {
		return nil
	}
	return &breaker{falls: falls, broke: map[int][]fleck{},
		over:  math.Sqrt(2 * math.Log(falls.Often()/often)),
		rough: roughness(falls.Samples(), falls.Extent())}
}

// ragged is how much sooner or later, in spreads, water breaks here than there,
// and cell how far apart here and there are, in metres, or in samples where
// those are longer. No breaker's edge is smooth. Picked by eye.
const ragged, cell, leastCell = 0.55, 1.6, 2

// roughness is a smooth noise over a square of so many samples a side, extent
// metres long, that repeats as the square does.
func roughness(wide int, extent float64) []float32 {
	made := make([]float32, wide*wide)
	cells := int(math.Min(extent/cell, float64(wide)/leastCell))
	roughen(made, wide, cells, ragged)
	roughen(made, wide, 2*cells, ragged/2)
	return made
}

// roughen adds a noise to a square that is so many cells a side, and at the
// most as strong as much.
func roughen(made []float32, wide, cells int, much float64) {
	drawn := make([]float64, cells*cells)
	for at := range drawn {
		drawn[at] = much * (2*noise.Hash2(uint64(cells),
			int64(at%cells), int64(at/cells)) - 1)
	}
	step := float64(cells) / float64(wide)
	for at := range made {
		x, y := float64(at%wide)*step, float64(at/wide)*step
		column, row := int(x), int(y)
		over := maths.Smooth(0, 1, x-float64(column))
		up := maths.Smooth(0, 1, y-float64(row))
		right, higher := (column+1)%cells, (row+1)%cells*cells
		row *= cells
		low := drawn[row+column]*(1-over) + drawn[row+right]*over
		high := drawn[higher+column]*(1-over) + drawn[higher+right]*over
		made[at] += float32(low*(1-up) + high*up)
	}
}

// breaking is where the surface breaks, given how hard it falls at each sample.
func (one *breaker) breaking(falls []float32) (flecks []fleck) {
	spread := one.falls.Spread()
	for at, fall := range falls {
		over := float64(fall)/spread + float64(one.rough[at]) - one.over
		if over > 0 {
			flecks = append(flecks, fleck{at: int32(at),
				white: float32(maths.Smooth(0, sharply, over))})
		}
	}
	return flecks
}

// look finds where the surface was breaking at the moments from one number to
// another that are not kept, and keeps them, and gives where it breaks at a
// time of its own.
func (one *breaker) look(first, last int, seconds float64) []fleck {
	var numbers []int
	times := []float64{seconds}
	for number := first; number <= last; number++ {
		if _, known := one.broke[number]; !known {
			numbers = append(numbers, number)
			times = append(times, float64(number)/rate)
		}
	}
	found := make([][]fleck, len(times))
	one.falls.Each(times, front, func(index int, falls []float32) {
		found[index] = one.breaking(falls)
	})
	for index, number := range numbers {
		one.broke[number] = found[index+1]
	}
	return found[0]
}

// sheet is the foam the band's breakers have left at a time in seconds, which
// lasts so many times as long as it does at sea.
func (one *breaker) sheet(seconds, lasts float64) *foam.Sheet {
	if one == nil {
		return nil
	}
	last := int(math.Floor(seconds * rate))
	first := last - int(gone*lasts*rate) + 1
	now := one.look(first, last, seconds)
	lies := make([]foam.Foam, len(one.rough))
	for number := first; number <= last; number++ {
		lay(lies, one.broke[number], left(seconds-float64(number)/rate, lasts))
	}
	lay(lies, now, left(0, lasts))
	for number := range one.broke {
		if number < first || number > last {
			delete(one.broke, number)
		}
	}
	return foam.NewSheet(one.falls.Extent(), lies)
}

// left is the foam on a place some seconds after a wave broke over it.
func left(age, lasts float64) foam.Foam {
	kinds := foam.Left(age, lasts)
	trail := trails * (1 - maths.Smooth(fades*lasts, gone*lasts, age))
	boil := (1 - trails) * math.Exp(-age/boils)
	return foam.Foam{
		Brief:   foam.Fullest * (boil + trail*(1-stays)*kinds.Brief),
		Lasting: foam.Fullest * trail * stays * kinds.Lasting}
}

// lay lays the foam that is left of one moment's breakers over what lies
// there. Where two have broken over a place it is as white as the whiter of
// them left it.
func lay(lies []foam.Foam, broke []fleck, leaves foam.Foam) {
	for _, each := range broke {
		here, white := &lies[each.at], float64(each.white)
		here.Brief = math.Max(here.Brief, white*leaves.Brief)
		here.Lasting = math.Max(here.Lasting, white*leaves.Lasting)
	}
}
