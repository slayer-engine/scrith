// This file mends a window where linear theory says what no water does. It
// raises water higher than the way the body has on it could lift it, stands
// faces steeper than water holds, and gives a height inside the body, where
// there is no water.
//
// Both the steep faces and the inside are mended on sheets, each half as
// fine as the last: the coarsest is put right first and what that moved is
// handed to the next, so a long face runs down in as few rounds as a short.

package wake

import (
	"math"
	"slices"
)

// mostLean is the steepest face of water that stands, in metres a metre: the
// tangent of thirty degrees. The highest steady wave has a crest of 120
// degrees (Stokes, 1880), so neither of its faces leans further. A steeper
// one spills: its top runs down its front until it leans no more than this.
const mostLean = 0.5773502691896257

// rounds is the most times a sheet is gone over for steep faces, and
// settled the lean over the most, as a share of it, that is let be. Picked:
// a coarser sheet leaves a face four samples long at most, which has run
// down to a thousandth in some sixty rounds.
const rounds, settled = 64, 1e-3

// smoothings is how many times the inside of a body is gone over on each
// sheet: what is handed down is right but for the last sample's detail.
const smoothings = 8

// fewestSamples is the least samples a side a sheet has that is halved to
// look for steep faces.
const fewestSamples = 8

// aside is how far from a square the body shuts, in a window's steps, its
// samples are taken as inside the body. The heights jump at the body's side,
// and a window, which holds no wave shorter than four steps, holds the jump
// as a ramp with a ripple beside it: three steps are clear of both.
const aside = 3

// heldFrom is how high water stands, as a share of the most it can, before
// it is held at all: half.
const heldFrom = 0.5

// Head is how high water stands that a body's way has brought to rest, in
// metres, for a speed in metres a second: U²/2g. None the body raises stands
// higher.
func Head(speed float64) float64 { return speed * speed / (2 * gravity) }

// held is a height kept under the head of the body's way on the water,
// U²/2g. Water that stood at that height would have no way left, and by
// Bernoulli's law none in a steady flow stands higher. Half as high it is
// left alone, and from there it nears the head and does not pass it.
func held(height, head float64) float64 {
	from := heldFrom * head
	if height <= from {
		return height
	}
	return head - (head-from)*math.Exp(-(height-from)/(head-from))
}

// stands is which of a window's samples the body stands on or close beside:
// those within aside steps of a square of the plan that it shuts.
func (window *Window) stands(grid plan, shut []bool) []bool {
	mask := make([]bool, window.Ahead*window.Across)
	for index, is := range shut {
		if !is {
			continue
		}
		ahead, across := grid.middle(index%grid.ahead, index/grid.ahead)
		column := (ahead - window.Aft) / window.Step
		row := (across - window.Port) / window.Step
		last := int(math.Floor(column + aside))
		for down := math.Ceil(row - aside); down <= row+aside; down++ {
			for over := int(math.Ceil(column - aside)); over <= last; over++ {
				mask[int(down)*window.Ahead+over] = true
			}
		}
	}
	return mask
}

// mended is a window's heights as water: each column's as the share of them
// left there, held under the head, its steep faces run down, and the inside
// of the body filled from the water round it.
func (window *Window) mended(heights []float64, inside []bool,
	left []float64, head float64) []float64 {
	made := &sheet{ahead: window.Ahead, across: window.Across,
		step: window.Step, height: make([]float64, len(heights)),
		body: inside}
	for index, height := range heights {
		made.height[index] = held(height*left[index%window.Ahead], head)
	}
	made.spilled()
	made.filled()
	return made.height
}

// sheet is a level grid of heights being mended, columns ahead and rows to
// starboard, and which of its samples are inside the body.
type sheet struct {
	ahead, across int
	step          float64
	height        []float64
	body          []bool
}

// walled and filling are how many of the four samples a halved one is made
// from may be inside the body and leave it water. None may where the body is
// a wall, or a thin one would let water through on a coarse sheet; all but
// one may where its inside is being filled from what is outside.
const walled, filling = 0, 3

// halved is the sheet at half as many samples each way: each is the mean of
// the water among its four, and is water itself where no more than inside of
// them are in the body.
func (fine *sheet) halved(inside int) *sheet {
	made := &sheet{ahead: (fine.ahead + 1) / 2, across: (fine.across + 1) / 2,
		step: 2 * fine.step}
	made.height = make([]float64, made.ahead*made.across)
	made.body = make([]bool, len(made.height))
	inParallel(made.across, func(row int) {
		for column := range made.ahead {
			at := row*made.ahead + column
			mean, water, body := fine.four(2*column, 2*row)
			made.height[at] = mean
			made.body[at] = body > inside || water == 0
		}
	})
	return made
}

// four is the mean height of the water among the four samples from a column
// and a row on, those past the sheet's edge left out, and how many of them
// are water and how many in the body.
func (fine *sheet) four(column, row int) (mean float64, water, body int) {
	for down := row; down < min(row+2, fine.across); down++ {
		for over := column; over < min(column+2, fine.ahead); over++ {
			at := down*fine.ahead + over
			if fine.body[at] {
				body++
				continue
			}
			mean += fine.height[at]
			water++
		}
	}
	return mean / float64(max(water, 1)), water, body
}

// between is a halved sheet's height at a sample of the sheet it was halved
// from, on straight lines between the middles of its samples.
func (coarse *sheet) between(column, row int) float64 {
	near, next := coarse.pair(column, coarse.ahead)
	level, other := coarse.pair(row, coarse.across)
	line := func(row int) float64 {
		return nearer*coarse.height[row*coarse.ahead+near] +
			(1-nearer)*coarse.height[row*coarse.ahead+next]
	}
	return nearer*line(level) + (1-nearer)*line(other)
}

// nearer is the weight of the nearer of two samples of a halved sheet, whose
// middles are half a fine sample off and one and a half.
const nearer = 0.75

// pair is the two samples of a halved side of count that a fine sample lies
// between, the nearer first, both the last one at the side's end.
func (*sheet) pair(fine, count int) (near, next int) {
	near = fine / 2
	return near, min(max(near-1+2*(fine%2), 0), count-1)
}

// spilled lets every face of the sheet that leans too far run down: first
// the long ones on a coarser sheet, then what is left of them here.
func (fine *sheet) spilled() {
	if min(fine.ahead, fine.across) > fewestSamples {
		coarse := fine.halved(walled)
		before := slices.Clone(coarse.height)
		coarse.spilled()
		for index, height := range before {
			coarse.height[index] -= height
		}
		inParallel(fine.across, func(row int) {
			for column := range fine.ahead {
				if at := row*fine.ahead + column; !fine.body[at] {
					fine.height[at] += coarse.between(column, row)
				}
			}
		})
	}
	fine.run()
}

// run goes over the sheet until no face leans too far, or for as many
// rounds as it may. Only rows where water moved, and those beside them, are
// gone over again.
func (fine *sheet) run() {
	change := make([]float64, len(fine.height))
	busy := slices.Repeat([]bool{true}, fine.across+2)
	for range rounds {
		moved := make([]bool, len(busy))
		inParallel(fine.across, func(row int) {
			if busy[row] || busy[row+1] || busy[row+2] {
				moved[row+1] = fine.runs(row, change)
			}
		})
		if !slices.Contains(moved, true) {
			return
		}
		inParallel(fine.across, func(row int) {
			for at := row * fine.ahead; moved[row+1] &&
				at < (row+1)*fine.ahead; at++ {
				fine.height[at] += change[at]
			}
		})
		busy = moved
	}
}

// neighbours is how many samples stand round one, and toCorner how far the
// four at its corners are, in steps. An eighth of what is too much between
// two neighbours goes from one to the other: at a sixth and over, a sheet of
// alternate rows would swing for ever.
const neighbours, toCorner = 8, math.Sqrt2

// runs works out how each sample of a row changes as water runs from the
// higher of every two neighbours to the lower, and says whether any does.
// None runs into the body or out of it.
func (fine *sheet) runs(row int, change []float64) (moved bool) {
	for column := range fine.ahead {
		at := row*fine.ahead + column
		change[at] = 0
		if fine.body[at] {
			continue
		}
		for down := max(row-1, 0); down <= min(row+1, fine.across-1); down++ {
			for over := max(column-1, 0); over <= min(column+1,
				fine.ahead-1); over++ {
				given := fine.given(at, down*fine.ahead+over,
					down != row && over != column)
				change[at] += given
				moved = moved || given != 0
			}
		}
	}
	return moved
}

// given is how much a sample is given by one beside it, or at its corner:
// the share of what that one stands too high over it, less than nought
// where it is the higher, and nought where neither stands too high or one
// is inside the body.
func (fine *sheet) given(at, other int, corner bool) float64 {
	over := fine.height[other] - fine.height[at]
	most := mostLean * fine.step
	if corner {
		most *= toCorner
	}
	if math.Abs(over) <= most*(1+settled) || fine.body[other] {
		return 0
	}
	return (over - math.Copysign(most, over)) / neighbours
}

// filled gives the inside of the body the heights of a skin drawn over it
// from the water round it. No water is there to be seen. It is so that the
// water beside the body is read without what the theory has inside, and so
// that a deck gone under has water over it.
func (fine *sheet) filled() {
	var holes []int
	for index, is := range fine.body {
		if is {
			holes = append(holes, index)
		}
	}
	if len(holes) == 0 || len(holes) == len(fine.body) {
		return
	}
	coarse := fine.halved(filling)
	coarse.filled()
	for _, at := range holes {
		fine.height[at] = coarse.between(at%fine.ahead, at/fine.ahead)
	}
	for range smoothings {
		for _, at := range holes {
			fine.height[at] = fine.around(at)
		}
	}
}

// around is the mean height of the samples beside one, before and after it
// and to its either side, those there are.
func (fine *sheet) around(at int) float64 {
	column, row := at%fine.ahead, at/fine.ahead
	var sum, count float64
	add := func(there bool, other int) {
		if there {
			sum += fine.height[other]
			count++
		}
	}
	add(column > 0, at-1)
	add(column < fine.ahead-1, at+1)
	add(row > 0, at-fine.ahead)
	add(row < fine.across-1, at+fine.ahead)
	return sum / count
}
