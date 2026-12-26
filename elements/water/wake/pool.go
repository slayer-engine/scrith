// This file is the waves of a body that goes in and out of the water, or about
// in it, by a way of its own: a dolphin that leaps, a stone, an oar. No pattern
// goes along with such a body. Its waves run out from where it has been.
//
// To a wave of wave number k a body takes up room in the water by
//
//	taken = sum of below (1 - exp(-k deep)) / k
//
// over the pieces of its outside that are under the surface, each turned to its
// place: below is how much of a piece's area looks down, and deep how far under
// it is. To the longest waves that is the body's volume in the water. Where it
// changes the water makes way, or closes in, and each change runs out by the
// water's own law, as Cauchy and Poisson found it for a stone:
//
//	height = sum of each change of taken, times cos(w since then), w² = g k
//
// So a body that stands still raises nothing, one that goes steadily the wake
// it always would, and one that leaves the water leaves a hole behind it that
// closes, stands up and runs out in rings. One that goes in so fast that the
// water stands open behind it takes up the room of that hole as well, and the
// hole is seen in the water for as long as it is there.

package wake

import (
	"fmt"
	"math"
	"math/cmplx"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/simulation/spectral"
)

// Press is a piece of a body's outside as the water feels it: where it is on
// the sea, ahead and to starboard in a frame that stands still there; how far
// under the surface, in metres; and how much of its area looks down, in square
// metres, less than nought for one that looks up.
type Press struct{ Ahead, Across, Deep, Below float64 }

// poolLengths is how many of a body's lengths a pool is long and broad, and
// poolSamples how many samples: three centimetres apart about a body of two
// metres. The rings of a leap are two or three lengths out by the time they
// are too low to see.
const poolLengths, poolSamples = 8, 512

// leastPool is how many metres long the smallest body is taken to be, for the
// water round it. The rings of a stone go as far as those of a dolphin, and a
// sample of a pool twelve metres broad still shows the stone.
const leastPool = 1.5

// rings is for how many times the root of a body's length over gravity its
// waves are followed: four and a half seconds for a body of two metres. Over
// the last third of that they are let go, and so are those it raised further
// from a pool's middle than near of its side, all of them by far: a pool
// repeats itself, and a fast body's oldest waves would come in ahead of it.
//
// One that swims off at three lengths a second takes its rings along for a
// second and a half after it leapt. The foam stays (Lather).
const rings, near, far = 10, 0.3, 0.48

// Pool is a square of water about a body that goes about in it by a way of its
// own, and all the waves that square can hold. It is read-only once made.
type Pool struct {
	water Water
	// step is how many metres there are between samples, and follows for how
	// many seconds a wave is followed.
	step, follows float64
	line          *spectral.Line
	// numbers are the wave numbers along a side, and waves each pair of them
	// that stands for a wave, one of the two ways it may be written.
	numbers []number
	waves   []poolWave
	// apart is how many radians a metre there are between the sizes a body's
	// room is worked out for.
	apart float64
	// none is the room a body takes up that is clear of the water, and most
	// moments have no more: they share it.
	none []complex64
}

// poolWave is a wave a pool holds: which of its wave numbers it has ahead and
// to starboard; which of the pool's sizes it is of, by its number; how fast it
// turns, and is worn, for each second; and what share of it the grid holds.
type poolWave struct {
	ahead, across, size int
	turns, wears, share float64
}

// poolSizes is how many sizes of wave a body's room is worked out for, evenly
// spread. A wave is taken as of the one nearest to it.
const poolSizes = 1024

// NewPool is a pool of some water about a body so many metres long. It refuses
// a length that is not over nought and finite.
func NewPool(long float64, water Water) (*Pool, error) {
	if !(long > 0) || math.IsInf(long, 1) {
		return nil, fmt.Errorf("wake: a pool about a body %v metres long",
			long)
	}
	long = math.Max(long, leastPool)
	step := math.Max(long*poolLengths/poolSamples, leastStep)
	// a line of a power of two is never refused
	line, _ := spectral.NewLine(poolSamples)
	made := &Pool{water: water, step: step, line: line,
		follows: rings * math.Sqrt(long/gravity),
		numbers: numbers(poolSamples, step)}
	largest := 2 * math.Pi / (goneSteps * step)
	made.apart = largest / poolSizes
	for ahead, one := range made.numbers {
		for across, other := range made.numbers {
			size := math.Hypot(one.value, other.value)
			half := other.value > 0 || other.value == 0 && one.value > 0
			if !half || size >= largest {
				continue
			}
			made.waves = append(made.waves, poolWave{ahead: ahead,
				across: across, size: int(size / made.apart),
				turns: math.Sqrt(gravity * size),
				wears: water.Stirred * size, share: holding(size, step)})
		}
	}
	made.none = make([]complex64, len(made.waves))
	return made, nil
}

// Follows is for how many seconds back a pool needs to know where its body was.
func (pool *Pool) Follows() float64 { return pool.follows }

// turned is how much of a turn the shortest wave a pool holds may go through
// from one moment its body is looked at to the next. With five looks in a turn
// a wave is raised as high as it would be.
const turned = 0.2

// Apart is how many seconds there may be from one moment a pool's body is
// looked at to the next. It goes with the root of the pool's size: a twentieth
// of a second for a dolphin, and near half of one for a ship.
func (pool *Pool) Apart() float64 {
	shortest := goneSteps * pool.step
	return turned * math.Sqrt(2*math.Pi*shortest/gravity)
}

// Taken is the room a body takes up in the water at a moment, to each of a
// pool's waves, and about where that is. open is how much of it is no more than
// a hole the water stands open round, or nil where there is none.
type Taken struct {
	when, ahead, across float64
	parts, open         []complex64
}

// Takes is the room the pieces of a body take up at a moment, in seconds, round
// a middle place ahead and to starboard. Pieces over the surface take up none.
// Where the water stands open behind the body, holes are the pieces of the
// outside of that: its floor looks down, and its top, if that is under, up. The
// pieces of the body are then those round the two together.
func (pool *Pool) Takes(when, ahead, across float64, pieces,
	holes []Press) Taken {
	made := Taken{when: when, ahead: ahead, across: across,
		parts: pool.room(pieces)}
	if len(holes) > 0 {
		made.open = pool.room(holes)
	}
	return made
}

// room is how much room some pieces shut in, to each of the pool's waves.
func (pool *Pool) room(pieces []Press) []complex64 {
	if !slices.ContainsFunc(pieces, func(one Press) bool {
		return one.Deep > 0
	}) {
		return pool.none
	}
	along := make([]complex128, len(pool.numbers))
	athwart := make([]complex128, len(pool.numbers))
	push := make([]complex128, poolSizes)
	sums := make([]complex128, len(pool.waves))
	for _, one := range pieces {
		if !(one.Deep > 0) {
			continue
		}
		for index, each := range pool.numbers {
			along[index] = cmplx.Rect(1, -each.value*one.Ahead)
			athwart[index] = cmplx.Rect(1, -each.value*one.Across)
		}
		for index := range push {
			size := (float64(index) + 1.0/2) * pool.apart
			push[index] = complex(-one.Below*
				math.Expm1(-size*one.Deep)/size, 0)
		}
		for index, wave := range pool.waves {
			sums[index] += push[wave.size] * along[wave.ahead] *
				athwart[wave.across]
		}
	}
	made := make([]complex64, len(sums))
	for index, sum := range sums {
		made[index] = complex64(sum)
	}
	return made
}

// Stands is how the water stands at a time about a body at a place and behind
// it, from the room it took up at some moments one after another up to then.
// None stands higher than a speed could lift it, in metres a second: the most
// the body has gone at.
func (pool *Pool) Stands(now, ahead, across, speed float64,
	past []Taken) *Raised {
	side := pool.step * poolSamples
	ahead, across = pool.behind(ahead, across, past)
	// the first sample is on a sample of the frame's own, so that the water
	// does not swim as the pool goes along with the body
	window := windowAt(math.Round((ahead-side/2)/pool.step)*pool.step,
		math.Round((across-side/2)/pool.step)*pool.step, pool.step,
		poolSamples, poolSamples)
	heights := pool.heights(window, pool.sums(now, ahead, across, past))
	coming := window.atBorder(heights)
	dry, whole := make([]bool, len(heights)), make([]float64, window.Ahead)
	for column := range whole {
		whole[column] = 1
	}
	window.weigh(window.mended(heights, dry, whole, Head(speed)))
	made := &Raised{}
	made.lay(window, coming, dry)
	return made
}

// sums is how high each of the pool's waves stands at a time, and where in its
// turn it is, for a pool round a middle place. A hole that stands open at the
// last of the moments is in the water as it is.
func (pool *Pool) sums(now, ahead, across float64,
	past []Taken) []complex128 {
	sums := make([]complex128, len(pool.waves))
	if len(past) > 0 {
		for index, open := range past[len(past)-1].open {
			sums[index] = -complex128(open)
		}
	}
	side := pool.step * poolSamples
	const parts = 16
	inParallel(parts, func(part int) {
		first, last := part*len(sums)/parts, (part+1)*len(sums)/parts
		for later := 1; later < len(past); later++ {
			before, after := past[later-1], past[later]
			old := now - (before.when+after.when)/2
			away := math.Max(math.Abs(after.ahead-ahead),
				math.Abs(after.across-across))
			stays := (1 - maths.Smooth(pool.follows*2/3, pool.follows, old)) *
				(1 - maths.Smooth(near*side, far*side, away))
			if stays == 0 {
				continue
			}
			for index := first; index < last; index++ {
				wave := pool.waves[index]
				sums[index] += complex128(after.parts[index]-
					before.parts[index]) * complex(stays*
					math.Exp(-wave.wears*old)*math.Cos(wave.turns*old), 0)
			}
		}
	})
	return sums
}

// heights is how high the water stands at each of a window's samples, all the
// pool's waves together.
func (pool *Pool) heights(window *Window, sums []complex128) []float64 {
	count := len(pool.numbers)
	columns := make([]spectrum, count)
	for index := range columns {
		columns[index] = make(spectrum, poolSamples)
	}
	for index, wave := range pool.waves {
		ahead, across := pool.numbers[wave.ahead], pool.numbers[wave.across]
		part := sums[index] * cmplx.Rect(wave.share/(pool.step*pool.step),
			ahead.value*window.Aft+across.value*window.Port)
		columns[wave.ahead][across.index] += part
		// the same wave written the other way, so that the sum is real
		columns[(count-wave.ahead)%count][(poolSamples-across.index)%
			poolSamples] += cmplx.Conj(part)
	}
	inParallel(count, func(index int) { pool.line.Inverse(columns[index]) })
	heights := make([]float64, poolSamples*poolSamples)
	inParallel(poolSamples, func(row int) {
		line := make(spectrum, poolSamples)
		for index, ahead := range pool.numbers {
			line[ahead.index] = columns[index][row]
		}
		pool.line.Inverse(line)
		for column, value := range line {
			heights[row*poolSamples+column] = real(value)
		}
	})
	return heights
}

// trails is how many of a body's lengths behind it a pool's middle is, along
// the way it came: most of what there is to see of it on the water is there.
const trails = 1.5

// behind is where a pool's middle is for a body that is at a place now: where
// it was when it was so far off, or the first place known of it where it has
// always been nearer.
func (pool *Pool) behind(ahead, across float64, past []Taken) (float64,
	float64) {
	stays, off := pool.step*poolSamples*trails/poolLengths, 0.0
	aft, port := ahead, across
	for index := len(past) - 1; index >= 0; index-- {
		one := past[index]
		further := math.Hypot(one.ahead-ahead, one.across-across)
		if further >= stays {
			share := (stays - off) / (further - off)
			return aft + share*(one.ahead-aft),
				port + share*(one.across-port)
		}
		aft, port, off = one.ahead, one.across, further
	}
	return aft, port
}
