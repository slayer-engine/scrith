package oceantex

import (
	"math/cmplx"
	"runtime"
	"sync"
)

// A sea at a moment is eight grids for each of its bands, each its own
// Fourier transform. None needs another, so they are made side by side, and
// a grid is the same whichever worker makes it.

// fieldGrids is how many grids a Field has.
const fieldGrids = 8

// fieldGrid is a wave's part in one of a Field's grids, given its height at
// the moment, by the grid's place in Field: the height, the two slopes, the
// two pushes, and the push's gradient.
//
// The push is i (k/|k|) h, and its gradient is i k times that. The sign is
// the one that makes a single wave Gerstner's: height A cos, push -A sin,
// water gathered at the crests.
func (each *gridWave) fieldGrid(grid int, h complex128) complex128 {
	kx, ky, k := each.kx, each.ky, each.k
	switch grid {
	case 0:
		return h
	case 1:
		return complex(0, kx) * h
	case 2:
		return complex(0, ky) * h
	case 3:
		return complex(0, kx/k) * h
	case 4:
		return complex(0, ky/k) * h
	case 5:
		return complex(0, kx) * (complex(0, kx/k) * h)
	case 6:
		return complex(0, ky) * (complex(0, kx/k) * h)
	}
	return complex(0, ky) * (complex(0, ky/k) * h)
}

// synthesis is some patches being made at one moment.
type synthesis struct {
	patches []*patch
	// heights is each patch's waves as they stand then, turns each patch's
	// transform's own, and grids its field's grids as they are made.
	heights, turns [][]complex128
	grids          [][fieldGrids][]float64
}

// fieldsAt is the surface of each of some patches at a time in seconds.
func fieldsAt(patches []*patch, seconds float64) []*Field {
	made := synthesis{patches: patches,
		heights: make([][]complex128, len(patches)),
		turns:   make([][]complex128, len(patches)),
		grids:   make([][fieldGrids][]float64, len(patches))}
	for index, p := range patches {
		made.heights[index] = p.heightsAt(seconds)
		made.turns[index] = turnsOf(p.n, true)
	}
	made.work()
	fields := make([]*Field, len(patches))
	for index, p := range patches {
		out := made.grids[index]
		fields[index] = &Field{N: p.n, Extent: p.extent,
			Height: out[0], SlopeX: out[1], SlopeY: out[2],
			PushX: out[3], PushY: out[4],
			StretchXX: out[5], StretchXY: out[6], StretchYY: out[7]}
	}
	return fields
}

// heightsAt is each of a patch's waves as it stands at a time, the wave and
// its mirror image together.
func (p *patch) heightsAt(seconds float64) []complex128 {
	heights := make([]complex128, len(p.waves))
	for index := range p.waves {
		each := &p.waves[index]
		turn := cmplx.Rect(1, -each.omega*seconds)
		heights[index] = each.start*turn + cmplx.Conj(each.mirror*turn)
	}
	return heights
}

// work makes every grid of every patch, as many at once as there are
// processors, each worker in one grid of its own that it uses again.
func (made *synthesis) work() {
	jobs := make(chan int)
	var workers sync.WaitGroup
	count := len(made.patches) * fieldGrids
	for range min(runtime.GOMAXPROCS(0), count) {
		workers.Go(func() {
			var scratch []complex128
			for job := range jobs {
				scratch = made.make(job/fieldGrids, job%fieldGrids, scratch)
			}
		})
	}
	for job := range count {
		jobs <- job
	}
	close(jobs)
	workers.Wait()
}

// make makes one grid of one patch, and gives back the scratch it was made
// in for the next.
func (made *synthesis) make(index, grid int,
	scratch []complex128) []complex128 {
	p := made.patches[index]
	cells := p.n * p.n
	if len(scratch) != cells {
		scratch = make([]complex128, cells)
	}
	clear(scratch)
	for order := range p.waves {
		each := &p.waves[order]
		scratch[each.at] = each.fieldGrid(grid, made.heights[index][order])
	}
	fftBand(scratch, p.n, p.highest, made.turns[index])
	values := make([]float64, cells)
	for at, value := range scratch {
		values[at] = real(value)
	}
	made.grids[index][grid] = values
	return scratch
}
