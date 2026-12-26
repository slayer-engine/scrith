// This file is the waves themselves: how high the water stands over a
// window for a body going through it at a steady speed.
//
// In the body's frame the water runs aft at the speed U and the pattern
// stands still. A wave of wave number (ka, kb), ahead and to starboard,
// feels the body as the sum of its layers, each weakened by its depth z as
// exp(kz), and the water answers it by
//
//	height = body (U ka)² / ((U ka)² - g k)
//
// which is the thin ship of Michell (1898) and the surface pressure of
// Havelock (1908) at once: outside the body the two agree. Where the
// divisor is nought is a free wave, and it must trail behind and not run
// ahead.
//
// So every height is first multiplied by exp(ga), a being the place ahead:
// that fades what is astern, moves ka off the real line to ka + ig where
// the divisor is never nought, and is divided off again at the end. The
// waves are then exact and trail behind only.
//
// Water that is stirred wears a wave down. Eddies as large as the wave, that
// turn at a speed s, mix it through at a rate of sk, so U ka is U ka + isk.
// Short waves are gone within some lengths of the body, as they are at sea,
// and long ones trail on. In still water, s nought, none is worn at all.

package wake

import (
	"fmt"
	"math"
	"math/cmplx"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/simulation/spectral"
)

// gravity is standard gravity in metres a second a second, defined by the
// third General Conference on Weights and Measures, 1901.
const gravity = 9.80665

// fading is how many times e a wave is faded from a window's fore edge to
// its after edge. What leaves the after edge comes in at the fore one at
// exp(-4), two parts in a hundred, of its height. Under 2 pi the wave
// number's square root stays on its own side for a square window.
const fading = 4

// wholeSteps and goneSteps are how long a wave must be, in a window's steps,
// for the window to hold all of it, and at how many it holds none. Between
// them it is shared with the window inside.
const wholeSteps, goneSteps = 8, 4

// repeats is how many times its breadth a window inside another is worked
// out over. A transform repeats sideways; at twice the breadth the waves of
// the repeat, which run out from their track at 19.5 degrees at most, have
// not come back into the window by its after edge.
const repeats = 2

// unfelt is how many times e a layer's push must be weakened by its depth,
// for the longest wave a window holds, to be left out of the window: a
// part in a thousand.
const unfelt = 7

// going is how a body goes: its speed in metres a second, and through what
// water.
type going struct {
	speed float64
	Water
}

// number is one wave number a window holds: where a transform keeps it,
// and its value in radians a metre.
type number struct {
	index int
	value float64
}

// numbers are the wave numbers along a side of count samples that a window
// holds any of.
func numbers(count int, step float64) []number {
	var held []number
	for index := range count {
		signed := index
		if index > count/2 {
			signed -= count
		}
		if goneSteps*max(signed, -signed) < count {
			held = append(held, number{index,
				2 * math.Pi * float64(signed) / (float64(count) * step)})
		}
	}
	return held
}

// holding is the share a grid of a step holds of a wave number.
func holding(length, step float64) float64 {
	return 1 - maths.Smooth(1.0/wholeSteps, 1.0/goneSteps,
		length*step/(2*math.Pi))
}

// working is one window's sum as it is worked out.
type working struct {
	*Window
	along, athwart *spectral.Line
	// outer is the step of the window round this one, whose waves are left
	// out of it, or nought for the outermost.
	outer float64
	way   going
	// layers are the body's that this window's waves feel, and sown what
	// each leaves on the window's rows.
	layers []layer
	sown   [][]spectrum
	// rows are how many the sum is worked out over, spare of them on each
	// side of the window's own, and first the first anything is sown on.
	rows, spare, first int
	ahead, across      []number
}

// spectrum is one row's or one column's transform.
type spectrum = []complex128

// heights is how high the water stands at each of a window's samples, of
// the waves this window holds and the one round it, of step outer, does
// not. It refuses a window whose sides are not powers of two.
func (window *Window) heights(cuts []layer, grid plan, way going,
	outer float64) ([]float64, error) {
	rows := window.Across
	if outer > 0 {
		rows *= repeats
	}
	along, err := spectral.NewLine(window.Ahead)
	if err != nil {
		return nil, fmt.Errorf("wake: a window's length: %w", err)
	}
	athwart, err := spectral.NewLine(rows)
	if err != nil {
		return nil, fmt.Errorf("wake: a window's breadth: %w", err)
	}
	work := &working{Window: window, along: along, athwart: athwart,
		outer: outer, way: way, layers: felt(cuts, outer),
		rows: rows, spare: (rows - window.Across) / 2,
		ahead:  numbers(window.Ahead, window.Step),
		across: numbers(rows, window.Step)}
	work.sow(grid)
	columns := make([]spectrum, len(work.ahead))
	inParallel(len(columns), func(index int) {
		columns[index] = work.column(index)
	})
	return work.standing(columns), nil
}

// felt is the layers a window's waves feel: all of them for the outermost,
// and for one inside another those its longest wave reaches.
func felt(cuts []layer, outer float64) []layer {
	if outer == 0 {
		return cuts
	}
	deep := -unfelt * wholeSteps * outer / (2 * math.Pi)
	for index, cut := range cuts {
		if cut.top < deep {
			return cuts[:index]
		}
	}
	return cuts
}

// fade is exp(ga) at a column, a measured from the window's after edge.
func (work *working) fade(column int) float64 {
	return math.Exp(work.slant() * work.Step * float64(column))
}

// slant is g, how far off the real line the wave numbers ahead are taken.
func (work *working) slant() float64 {
	return fading / (work.Step * float64(work.Ahead))
}

// sow deals each layer onto the window's rows and transforms them.
func (work *working) sow(grid plan) {
	_, starboard := grid.middle(0, grid.across-1)
	work.first, _ = work.row(grid.port)
	last, _ := work.row(starboard)
	count := last + 2 - work.first
	work.sown = make([][]spectrum, len(work.layers))
	inParallel(len(work.layers), func(index int) {
		rows := make([]spectrum, count)
		for which := range rows {
			rows[which] = make(spectrum, work.Ahead)
		}
		work.deal(rows, grid, work.layers[index].share)
		for _, each := range rows {
			for column := range each {
				each[column] *= complex(work.fade(column), 0)
			}
			work.along.Forward(each)
		}
		work.sown[index] = rows
	})
}

// row is the row of the sum at or before a place to starboard, and how far
// on to the next the place is.
func (work *working) row(across float64) (row int, part float64) {
	place := (across - work.Port) / work.Step
	floor := math.Floor(place)
	return int(floor) + work.spare, place - floor
}

// deal spreads each square's share of body over the four samples round its
// middle, by its nearness to each: what is there of the layer, as a share
// of one step's square.
func (work *working) deal(rows []spectrum, grid plan, share []float32) {
	part := math.Pow(grid.step/work.Step, 2)
	for index, amount := range share {
		if amount == 0 {
			continue
		}
		ahead, across := grid.middle(index%grid.ahead, index/grid.ahead)
		place := (ahead - work.Aft) / work.Step
		at := int(place)
		over := place - float64(at)
		row, down := work.row(across)
		on := row - work.first
		give := part * float64(amount)
		rows[on][at] += complex(give*(1-over)*(1-down), 0)
		rows[on][at+1] += complex(give*over*(1-down), 0)
		rows[on+1][at] += complex(give*(1-over)*down, 0)
		rows[on+1][at+1] += complex(give*over*down, 0)
	}
}

// column is the water's height at every row, for one wave number ahead.
func (work *working) column(which int) spectrum {
	pushes := make([]spectrum, len(work.layers))
	for index := range pushes {
		pushes[index] = make(spectrum, work.rows)
		for row, sown := range work.sown[index] {
			pushes[index][work.first+row] = sown[work.ahead[which].index]
		}
		work.athwart.Forward(pushes[index])
	}
	sum := make(spectrum, work.rows)
	for _, across := range work.across {
		sum[across.index] = work.answer(pushes, work.ahead[which], across)
	}
	work.athwart.Inverse(sum)
	return sum
}

// shared is the window's share of a wave of a wave number: what its own
// grid holds of it, less what the grid of the window round it does.
func (work *working) shared(length float64) float64 {
	share := holding(length, work.Step)
	if work.outer > 0 {
		share -= holding(length, work.outer)
	}
	return share
}

// answer is the water's height for one wave: what the layers push, each as
// deep as it is, by the water's answer to it and the window's share of it,
// with the smoothing of deal taken off.
func (work *working) answer(pushes []spectrum, ahead,
	across number) complex128 {
	length := math.Hypot(ahead.value, across.value)
	share := work.shared(length)
	if share == 0 || length == 0 {
		return 0
	}
	slanted := complex(ahead.value, work.slant())
	size := cmplx.Sqrt(slanted*slanted +
		complex(across.value*across.value, 0))
	var push complex128
	over := complex(1, 0)
	for index, cut := range work.layers {
		under := cmplx.Exp(size * complex(cut.bottom, 0))
		push += pushes[index][across.index] * (over - under)
		over = under
	}
	pace := complex(work.way.speed, 0)*slanted +
		complex(0, work.way.Stirred)*size
	smoothed := dealt(ahead.value*work.Step) * dealt(across.value*work.Step)
	return push / size * pace * pace / (pace*pace - gravity*size) *
		complex(share/smoothed, 0)
}

// dealt is how much of a wave deal leaves, for a wave that turns through so
// many radians from one sample to the next.
func dealt(turn float64) float64 {
	if turn == 0 {
		return 1
	}
	return math.Pow(math.Sin(turn/2)/(turn/2), 2)
}

// standing is the water's height at every sample, row by row, from the
// heights at every row of each wave number ahead, the fading taken off.
func (work *working) standing(columns []spectrum) []float64 {
	heights := make([]float64, work.Ahead*work.Across)
	inParallel(work.Across, func(row int) {
		line := make(spectrum, work.Ahead)
		for which, ahead := range work.ahead {
			line[ahead.index] = columns[which][work.spare+row]
		}
		work.along.Inverse(line)
		for column, value := range line {
			heights[row*work.Ahead+column] = real(value) /
				work.fade(column)
		}
	})
	return heights
}
