package oceantex

import (
	"errors"
	"math"
	"math/cmplx"
	"runtime"
	"slices"
	"sync"
)

// Falling is how hard the surface of one band of an open sea's waves falls
// away, everywhere and at any time: its acceleration downward, as a share of
// gravity. It is most on the crests, and a crest whose water falls too hard
// comes loose and breaks (Snyder and Kennedy 1983).
//
// A place of it is where the water there would lie had this band not moved
// it. So what is found to break at a place is found again in the same water a
// second later, wherever the waves have carried that.
type Falling struct {
	// falls is the band, each of its waves as tall as it falls and not as it
	// stands.
	falls patch
	// spread is the root mean square of it, over every sea of this wind, and
	// often how many times a second it comes up through nought at a place.
	spread, often float64
}

// NewFalling is the falling of one of WaveCascades' bands for the same sea and
// seed, by its place among them, the longest first. counts says how much of a
// wave is taken, given its length in metres and the cosine of its way off the
// wind's. It refuses what WaveCascades does, and a band there is not.
func NewFalling(sea Sea, seed uint64, band int,
	counts func(length, along float64) float64) (*Falling, error) {
	if band < 0 || band >= len(cascadeExtents) {
		return nil, errors.New("oceantex: a sea has no such band of waves")
	}
	waves, err := bandOf(sea, seed, band)
	if err != nil {
		return nil, err
	}
	made := &Falling{falls: *waves}
	made.falls.waves = slices.Clone(waves.waves)
	made.weigh(counts)
	return made, nil
}

// weigh makes each wave as tall as the surface falls by it, in as far as it
// counts, and finds how hard that is as a rule and how often.
func (falling *Falling) weigh(counts func(length, along float64) float64) {
	falls := &falling.falls
	cell := 2 * math.Pi / falls.extent
	sin, cos := math.Sincos(falls.sea.Toward)
	var square, changes float64
	for index := range falls.waves {
		each := &falls.waves[index]
		hard := each.omega * each.omega / gravity
		length := 2 * math.Pi / each.k
		along := (each.kx*cos + each.ky*sin) / each.k
		ahead, back := hard*counts(length, along), hard*counts(length, -along)
		// the mirror image goes the other way, and counts as one that does
		each.start *= complex(ahead, 0)
		each.mirror *= complex(back, 0)
		power := ahead * ahead * cell * cell *
			falls.sea.wavenumber(each.kx, each.ky)
		square += power
		changes += power * each.omega * each.omega
	}
	if square > 0 {
		falling.spread = math.Sqrt(square)
		falling.often = math.Sqrt(changes/square) / (2 * math.Pi)
	}
}

// Extent is the side of the square it repeats over, in metres.
func (falling *Falling) Extent() float64 { return falling.falls.extent }

// Samples is how many samples a side of that has.
func (falling *Falling) Samples() int { return falling.falls.n }

// Spread is the root mean square of it: how hard the surface falls and is
// thrown up as a rule, as a share of gravity.
func (falling *Falling) Spread() float64 { return falling.spread }

// Often is how many times a second it comes up through nought at a place, as a
// rule. It comes up through so many spreads as often as that times the
// exponential of minus half their square, for waves that add up at random
// (Rice 1945).
func (falling *Falling) Often() float64 { return falling.often }

// fallingWorkers is how many moments are worked out side by side at the most.
// Each holds a grid of a band's waves, some twenty megabytes.
const fallingWorkers = 8

// Each works out how hard the surface falls at some times in seconds, and
// gives take each of them by its place among the times, row by row as a
// Field's grids are. take is called from many threads at once, and what it is
// given is written over once it returns.
//
// Every wave is taken so many radians on from where it is then: a little on,
// and what is found lies on the front of a crest and not on its top.
func (falling *Falling) Each(times []float64, on float64,
	take func(index int, falls []float32)) {
	jobs := make(chan int)
	turns := turnsOf(falling.falls.n, true)
	var workers sync.WaitGroup
	for range min(runtime.GOMAXPROCS(0), fallingWorkers) {
		workers.Go(func() {
			cells := falling.falls.n * falling.falls.n
			both, falls := make([]complex128, cells), make([]float32, cells)
			for first := range jobs {
				second := min(first+1, len(times)-1)
				falling.at(both, turns, times[first], times[second], on)
				for index, value := range both {
					falls[index] = float32(real(value))
				}
				take(first, falls)
				if second == first {
					continue
				}
				for index, value := range both {
					falls[index] = float32(imag(value))
				}
				take(second, falls)
			}
		})
	}
	for first := 0; first < len(times); first += 2 {
		jobs <- first
	}
	close(jobs)
	workers.Wait()
}

// at works out how hard the surface falls at two times, so many radians on.
// Both are real, so they go through one transform side by side, and come out
// as the real part and the imaginary.
func (falling *Falling) at(both, turns []complex128, one, other, on float64) {
	falls := &falling.falls
	clear(both)
	for index := range falls.waves {
		each := &falls.waves[index]
		both[each.at] = each.stands(one, on) +
			complex(0, 1)*each.stands(other, on)
	}
	fftBand(both, falls.n, falls.highest, turns)
}

// stands is a wave as it stands at a time, so many radians on, the wave and
// its mirror image together.
func (each *gridWave) stands(seconds, on float64) complex128 {
	turn := cmplx.Rect(1, -each.omega*seconds-on)
	return each.start*turn + cmplx.Conj(each.mirror*turn)
}
