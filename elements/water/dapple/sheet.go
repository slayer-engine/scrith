// This file is a sheet of water cut in squares, as light meets it: how high
// each stands, how it leans, how it is hollowed, and how rough it is.

package dapple

import "math"

// Water is a surface of water in a sheet's frame.
type Water interface {
	// Height is how high it stands at a place, in metres, and whether there is
	// any there: none stands inside a boat.
	Height(ahead, across float64) (height float64, open bool)
	// Climbs is how far it climbs in a metre there, ahead and to starboard.
	Climbs(ahead, across float64) (onAhead, onAcross float64)
	// Ripples is how much its climbs vary besides, both ways together, by waves
	// so short that Climbs has none of them.
	Ripples() float64
}

// Square is the water over one square of a sheet.
type Square struct {
	// Height is how high it stands, in metres, and Open what share of it is
	// water that light may come by.
	Height, Open float32
	// Ahead and Across are how far it climbs in a metre each way.
	Ahead, Across float32
	// AheadAhead, AheadAcross and AcrossAcross are how much more it climbs ahead
	// a metre further ahead, a metre further to starboard, and to starboard a
	// metre further there.
	AheadAhead, AheadAcross, AcrossAcross float32
	// Rough is how much its climbs vary within it besides, both ways together.
	Rough float32
}

// Sheet is a surface of water over a rectangle.
type Sheet struct {
	// Aft and Port are the middle of its first square, and Step how long the
	// side of one is.
	Aft, Port, Step float64
	// Ahead and Across are how many squares it has each way.
	Ahead, Across int
	// Leans is how much the climbs of all of it vary, along either way.
	Leans float64
	// levels are its squares, row by row, and then as squares twice as long, and
	// again.
	levels [][]Square
}

// Levels is how many times a sheet is cut, each time in squares twice as long,
// and coarsest how many of the first squares lie along one of the last: a side
// of the sheet has a whole number of those.
const Levels, coarsest = 6, 1 << (Levels - 1)

// within are where in a square its climbs are asked for, in its sides from its
// middle: once in each quarter of it.
var within = [...][2]float64{{-quarter, -quarter}, {quarter, -quarter},
	{-quarter, quarter}, {quarter, quarter}}

// half and quarter are parts of one.
const half, quarter = 1.0 / 2, 1.0 / 4

// NewSheet is some water from a corner ahead and to starboard to the opposite
// one, in squares of a side of so many metres. It goes on past the second
// corner to a whole number of its longest squares.
func NewSheet(low, high [2]float64, step float64, water Water) *Sheet {
	sheet := &Sheet{Aft: low[0] + step*half, Port: low[1] + step*half,
		Step: step, Ahead: squares(high[0]-low[0], step),
		Across: squares(high[1]-low[1], step)}
	finest := make([]Square, sheet.Ahead*sheet.Across)
	inParallel(sheet.Across, func(row int) {
		for column := range sheet.Ahead {
			finest[row*sheet.Ahead+column] = squareOf(water,
				sheet.Aft+float64(column)*step,
				sheet.Port+float64(row)*step, step)
		}
	})
	for _, each := range finest {
		sheet.Leans += (square(each.Ahead) + square(each.Across) +
			float64(each.Rough)) * half / float64(len(finest))
	}
	hollow(finest, sheet.Ahead, step)
	sheet.levels = [][]Square{finest}
	for level := 1; level < Levels; level++ {
		longer := halved(sheet.levels[level-1], sheet.Ahead>>(level-1))
		hollow(longer, sheet.Ahead>>level, step*float64(int(1)<<level))
		sheet.levels = append(sheet.levels, longer)
	}
	return sheet
}

// Holds is whether a place is over the sheet or under it.
func (sheet *Sheet) Holds(ahead, across float64) bool {
	column := (ahead-sheet.Aft)/sheet.Step + half
	row := (across-sheet.Port)/sheet.Step + half
	return column >= 0 && row >= 0 && column < float64(sheet.Ahead) &&
		row < float64(sheet.Across)
}

// squares is how many squares go along a side so many metres long.
func squares(long, step float64) int {
	return coarsest * max(1, int(math.Ceil(long/step/coarsest)))
}

// square is a number times itself.
func square(one float32) float64 { return float64(one) * float64(one) }

// Level is a sheet's squares at one of its Levels, row by row, and how many
// there are in a row.
func (sheet *Sheet) Level(level int) (squares []Square, ahead int) {
	return sheet.levels[level], sheet.Ahead >> level
}

// squareOf is the water over a square about a place. How it is hollowed is not
// said, and what its climbs vary by is all of that they do.
func squareOf(water Water, ahead, across, step float64) Square {
	height, open := water.Height(ahead, across)
	if !open {
		return Square{Height: float32(height)}
	}
	var onAhead, onAcross, squared float64
	for _, off := range within {
		one, other := water.Climbs(ahead+off[0]*step, across+off[1]*step)
		onAhead += one / float64(len(within))
		onAcross += other / float64(len(within))
		squared += (one*one + other*other) / float64(len(within))
	}
	return Square{Height: float32(height), Open: 1, Ahead: float32(onAhead),
		Across: float32(onAcross), Rough: float32(water.Ripples() +
			squared - onAhead*onAhead - onAcross*onAcross)}
}

// hollow says of some squares, so many in a row, how they are hollowed, from
// how their neighbours lean. What that already says is taken from how rough
// each of them is.
//
// They are done where they lie, many at once: nothing that is written here of
// one square is read of another.
func hollow(all []Square, wide int, step float64) {
	inParallel(len(all)/wide, func(row int) {
		for at := row * wide; at < (row+1)*wide; at++ {
			one := &all[at]
			fore, aft := beside(all, at, 1, at%wide < wide-1),
				beside(all, at, -1, at%wide > 0)
			starboard, port := beside(all, at, wide, at+wide < len(all)),
				beside(all, at, -wide, at >= wide)
			apart := float32(1 / (2 * step))
			one.AheadAhead = (fore.Ahead - aft.Ahead) * apart
			one.AcrossAcross = (starboard.Across - port.Across) * apart
			one.AheadAcross = (fore.Across - aft.Across + starboard.Ahead -
				port.Ahead) * apart * half
			curls := square(one.AheadAhead) + square(one.AcrossAcross) +
				2*square(one.AheadAcross)
			one.Rough = float32(math.Max(0, float64(one.Rough)-
				curls*step*step*quarter*quarter))
		}
	})
}

// beside is the square so many on from one, or that one itself where there is
// none, or no water in it.
func beside(all []Square, at, on int, there bool) *Square {
	if there && all[at+on].Open > 0 {
		return &all[at+on]
	}
	return &all[at]
}

// halved is some squares, so many in a row, as a quarter as many of twice the
// side. How they are hollowed is not said.
func halved(all []Square, wide int) []Square {
	made := make([]Square, len(all)/len(within))
	inParallel(len(all)/wide/2, func(row int) {
		for column := range wide / 2 {
			at := row*2*wide + column*2
			made[row*wide/2+column] = together([...]Square{all[at],
				all[at+1], all[at+wide], all[at+wide+1]})
		}
	})
	return made
}

// together is four squares as one, each counting for as much as is open of it.
func together(four [len(within)]Square) Square {
	var open, squared float32
	var made Square
	for _, each := range four {
		open += each.Open
		made.Height += each.Height / float32(len(four))
	}
	if open == 0 {
		return made
	}
	for _, each := range four {
		share := each.Open / open
		made.Ahead += each.Ahead * share
		made.Across += each.Across * share
		squared += share * (each.Ahead*each.Ahead + each.Across*each.Across +
			each.Rough)
	}
	made.Open = open / float32(len(four))
	made.Rough = squared - made.Ahead*made.Ahead - made.Across*made.Across
	return made
}
