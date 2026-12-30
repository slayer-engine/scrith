package oceantex

import (
	"errors"
	"math"
	"math/rand/v2"
)

// patch is one square of sea, periodic, as the random amplitudes of its
// waves. It can be asked for the surface at any time.
type patch struct {
	n      int
	extent float64
	sea    Sea
	// shortest and longest are the band of wave numbers the patch
	// carries, radians a metre: from shortest up to, not including,
	// longest. A patch on its own carries everything its grid can.
	shortest, longest float64
	// waves is every wave it carries, in the grid's order, and highest the
	// most times one of them fits up its side.
	waves   []gridWave
	highest int
}

// gridWave is one wave of a patch, which no moment changes.
type gridWave struct {
	// at is its place in the grid.
	at int
	// start is its amplitude at time nought, and mirror that of the wave
	// running the other way.
	start, mirror complex128
	// kx, ky and k are its wave vector and the vector's length, radians a
	// metre, and omega how fast it turns, radians a second.
	kx, ky, k, omega float64
}

// Field is the surface of a patch at one moment, row by row, N by N.
type Field struct {
	N      int
	Extent float64   // metres along a side
	Height []float64 // metres above the mean
	SlopeX []float64 // rise per metre along x
	SlopeY []float64 // rise per metre along y
	// PushX and PushY are how far the water at each point is carried
	// sideways by the waves through it, in metres: the displacement of
	// Tessendorf's choppy waves, which sharpens crests and flattens
	// troughs. StretchXX, StretchXY and StretchYY are its gradient.
	PushX, PushY                    []float64
	StretchXX, StretchXY, StretchYY []float64
}

// wave is the signed wave number of a grid index: 0, 1, ... n/2-1, then
// -n/2 ... -1, the order the FFT keeps them in.
func wave(index, n int) int {
	if index < n/2 {
		return index
	}
	return index - n
}

// newPatch draws the waves of a sea on an n by n grid, extent metres along
// a side. n must be a power of two, at least 2. The same seed gives the
// same sea.
//
// This is the Fourier synthesis of [MWM87]. Each wave vector on the grid
// gets a complex Gaussian amplitude whose mean square is half the spectrum
// there times the cell's area in wavenumber space, half because a real
// surface needs each wave and its mirror image [Ho15, eqs. 46-47].
func newPatch(sea Sea, n int, extent float64, seed uint64) (*patch, error) {
	return newBand(sea, n, extent, seed, 0, math.Inf(1))
}

// sound is whether a sea's numbers are ones waves can be drawn from.
func (s Sea) sound() bool {
	return finite(s.Wind) && finite(s.Fetch) && finite(s.Toward) &&
		finite(s.Depth) && s.Wind >= 0 && s.Fetch >= 0 && s.Depth >= 0
}

// newBand is NewPatch keeping only the waves whose wave number is at
// least shortest and under longest.
func newBand(
	sea Sea, n int, extent float64, seed uint64, shortest, longest float64,
) (*patch, error) {
	if n < 2 || n&(n-1) != 0 {
		return nil, errors.New("oceantex: grid size must be a power of two")
	}
	if !(extent > 0) || !finite(extent) {
		return nil, errors.New("oceantex: extent must be positive")
	}
	if n > limits.WaveCells/n {
		return nil, errors.New("oceantex: wave grid exceeds cell budget")
	}
	if !sea.sound() {
		return nil, errors.New("oceantex: invalid sea state")
	}
	p := &patch{n: n, extent: extent, sea: sea,
		shortest: shortest, longest: longest}
	p.draw(seed)
	return p, nil
}

// draw draws the patch's waves from a seed. Every place of the grid takes its
// two numbers, whether or not the patch carries a wave there, so that a wave
// is the same whatever band it is drawn in.
func (p *patch) draw(seed uint64) {
	source := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	cell := 2 * math.Pi / p.extent
	start := make([]complex128, p.n*p.n)
	for iy := range p.n {
		for ix := range p.n {
			re, im := source.NormFloat64(), source.NormFloat64()
			kx, ky, carried := p.vector(ix, iy)
			k := math.Hypot(kx, ky)
			if !carried || k == 0 {
				continue
			}
			density := p.sea.wavenumber(kx, ky)
			size := math.Sqrt(density * cell * cell / 2)
			at := iy*p.n + ix
			start[at] = complex(re, im) * complex(size/math.Sqrt2, 0)
			omega, _ := p.sea.turning(k)
			p.waves = append(p.waves, gridWave{at: at, start: start[at],
				kx: kx, ky: ky, k: k, omega: omega})
			up := wave(iy, p.n)
			p.highest = max(p.highest, up, -up)
		}
	}
	for index := range p.waves {
		each := &p.waves[index]
		ix, iy := each.at%p.n, each.at/p.n
		each.mirror = start[((p.n-iy)%p.n)*p.n+(p.n-ix)%p.n]
	}
}

// vector is the wave vector at a grid index, and whether the patch
// carries a wave there. The row with no mirror image stays flat.
func (p *patch) vector(ix, iy int) (kx, ky float64, carried bool) {
	cell := 2 * math.Pi / p.extent
	wx, wy := wave(ix, p.n), wave(iy, p.n)
	kx, ky = float64(wx)*cell, float64(wy)*cell
	k := math.Hypot(kx, ky)
	carried = wx != -p.n/2 && wy != -p.n/2 &&
		k >= p.shortest && k < p.longest
	return kx, ky, carried
}

// resolved is the slope variance the grid carries, expected over every sea
// with this wind: along the wind and across it. It is the spectrum times
// the squared wave number, summed over the grid.
func (p *patch) resolved() (along, across float64) {
	cell := 2 * math.Pi / p.extent
	sin, cos := math.Sincos(p.sea.Toward)
	for _, each := range p.waves {
		kx, ky := each.kx, each.ky
		power := p.sea.wavenumber(kx, ky) * cell * cell
		ka, kc := kx*cos+ky*sin, -kx*sin+ky*cos
		along += ka * ka * power
		across += kc * kc * power
	}
	return along, across
}

// At is the surface at a time in seconds. Each wave turns at the
// frequency the dispersion relation gives it.
func (p *patch) At(seconds float64) *Field {
	return fieldsAt([]*patch{p}, seconds)[0]
}

// sample is a grid's value at a place in metres, on the straight lines
// between its four nearest samples. The patch repeats in every direction.
func (f *Field) sample(grid []float64, x, y float64) float64 {
	n := f.N
	gx := x / f.Extent * float64(n)
	gy := y / f.Extent * float64(n)
	fx, fy := math.Floor(gx), math.Floor(gy)
	tx, ty := gx-fx, gy-fy
	x0 := ((int(fx) % n) + n) % n
	y0 := ((int(fy) % n) + n) % n
	x1, y1 := (x0+1)%n, (y0+1)%n
	top := grid[y0*n+x0]*(1-tx) + grid[y0*n+x1]*tx
	bottom := grid[y1*n+x0]*(1-tx) + grid[y1*n+x1]*tx
	return top*(1-ty) + bottom*ty
}
