// This file is foam over a square of water that repeats without end, kept so
// that a pixel of any width finds at once what it covers.

package foam

import "math"

// Sheet is the foam on a square of water that repeats without end, and the
// same as ever wider pixels see it.
type Sheet struct {
	// Extent is the square's side in metres.
	Extent float64
	// Levels are what lies there, row by row, a Word to a sample. The first
	// is as it was given, and each after it has half as many samples a side,
	// down to one for the whole square.
	Levels [][]uint32
	// samples is how many samples a side the first level has.
	samples int
}

// NewSheet is the foam on a square extent metres a side, given what lies at
// each of its samples, row by row. A side has a power of two of them.
//
// A sample of a coarser level is as white as the four under it are together.
// It has as many layers as cover the same share of the water when they are
// strewn evenly over it, and not the mean of theirs, which would cover more.
func NewSheet(extent float64, lies []Foam) *Sheet {
	made := &Sheet{Extent: extent,
		samples: int(math.Round(math.Sqrt(float64(len(lies)))))}
	for wide := made.samples; ; wide /= pair {
		words := make([]uint32, len(lies))
		for at, one := range lies {
			words[at] = one.Word()
		}
		made.Levels = append(made.Levels, words)
		if wide <= 1 {
			return made
		}
		lies = halved(lies, wide)
	}
}

// halved is the foam of a square on half as many samples a side.
func halved(lies []Foam, wide int) []Foam {
	half := wide / pair
	made := make([]Foam, half*half)
	for at := range made {
		first := at/half*pair*wide + at%half*pair
		made[at] = evenly([...]Foam{lies[first], lies[first+1],
			lies[first+wide], lies[first+wide+1]})
	}
	return made
}

// evenly is four lots of foam strewn evenly over the water they lay on: as
// much of it covered, and as much of the white of the kind that stays.
func evenly(patches [pair * pair]Foam) Foam {
	var covered, stays float64
	for _, lies := range patches {
		if layers := lies.Layers(); layers > 0 {
			cover := Cover(layers)
			covered += cover
			stays += cover * lies.Lasting / layers
		}
	}
	if covered == 0 {
		return Foam{}
	}
	layers := -math.Log1p(-covered / float64(len(patches)))
	return Foam{layers * (1 - stays/covered), layers * stays / covered}
}

// Samples is how many samples a side the finest level has.
func (sheet *Sheet) Samples() int { return sheet.samples }

// At is the foam at a place on the sheet, in metres from its first sample
// along a row and up the rows, as a pixel width metres wide sees it.
func (sheet *Sheet) At(x, y, width float64) Foam {
	last := len(sheet.Levels) - 1
	level := math.Log2(math.Max(1,
		width*float64(sheet.samples)/sheet.Extent))
	fine := min(int(level), last)
	near := sheet.read(fine, x, y)
	if fine == last {
		return near
	}
	return near.toward(sheet.read(fine+1, x, y), level-float64(fine))
}

// read is what lies at a place on one level, on straight lines between its
// samples. A sample of a coarser level is in the middle of those under it.
func (sheet *Sheet) read(level int, x, y float64) Foam {
	const middle = 0.5
	wide := sheet.samples >> level
	each := float64(int(1) << level)
	fine := float64(sheet.samples) / sheet.Extent
	x, y = (x*fine+middle)/each-middle, (y*fine+middle)/each-middle
	column, row := math.Floor(x), math.Floor(y)
	at := func(right, higher int) Foam {
		return FromWord(sheet.Levels[level][wrapped(int(row)+higher,
			wide)*wide+wrapped(int(column)+right, wide)])
	}
	return at(0, 0).toward(at(1, 0), x-column).
		toward(at(0, 1).toward(at(1, 1), x-column), y-row)
}

// wrapped is an index taken into a row of so many samples that repeats.
func wrapped(index, wide int) int { return (index%wide + wide) % wide }

// toward is foam so much of the way from one lot to another.
func (lies Foam) toward(other Foam, share float64) Foam {
	return Foam{toward(lies.Brief, other.Brief, share),
		toward(lies.Lasting, other.Lasting, share)}
}

// wordHalf is how many bits of a Word each kind of foam has, and wordMost the
// most they hold, which stands for Fullest.
const wordHalf, wordMost = 16, 1<<16 - 1

// Word is the foam as one word holds it: each kind as a share of Fullest, the
// kind that is soon gone in the lower half and the kind that stays in the
// upper.
func (lies Foam) Word() uint32 {
	return halfOf(lies.Brief) | halfOf(lies.Lasting)<<wordHalf
}

// halfOf is some layers as half a word holds them.
func halfOf(layers float64) uint32 {
	share := math.Max(0, math.Min(1, layers/Fullest))
	return uint32(math.Round(share * wordMost))
}

// FromWord is the foam a Word holds.
func FromWord(word uint32) Foam {
	return Foam{float64(word&wordMost) * Fullest / wordMost,
		float64(word>>wordHalf) * Fullest / wordMost}
}
