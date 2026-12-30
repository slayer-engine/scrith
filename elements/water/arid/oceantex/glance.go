package oceantex

import (
	"slices"
	"sync"
)

// glanceGrid is how many samples a side each band of a Glance has.
var glanceGrid = int(num("glance.grid"))

// Glance is an open sea at every time, for whoever asks only where its surface
// stands, at a few places and at many moments. WaveCascades works out all
// there is to know of one moment at some millions of places. This keeps the
// waves it began with and works out next to nothing until it is asked.
//
// Its waves are those WaveCascades has for the same sea and seed, each in the
// same place at the same time. Only the shortest band is left out, whose waves
// are under half a metre long and stand a finger high.
type Glance struct{ bands []*patch }

// NewGlance is a sea of a seed. It refuses what WaveCascades does.
func NewGlance(sea Sea, seed uint64) (*Glance, error) {
	glance := &Glance{}
	for index := range len(cascadeExtents) - 1 {
		band, err := bandOf(sea, seed, index)
		if err != nil {
			return nil, err
		}
		glance.bands = append(glance.bands, band.middle(glanceGrid))
	}
	return glance, nil
}

// middle is a patch of the same waves on a grid of n samples a side. What it
// carries must be long enough for the coarser grid, as the cut's share of a
// band's own grid is for one half as fine.
func (p *patch) middle(n int) *patch {
	made := *p
	made.n, made.waves = n, slices.Clone(p.waves)
	for index := range made.waves {
		each := &made.waves[index]
		each.at = wrapped(wave(each.at/p.n, p.n), n)*n +
			wrapped(wave(each.at%p.n, p.n), n)
	}
	return &made
}

// Standing is where a Glance's surface stands at one moment. Whoever asks it
// asks at a few places, so half of each band's transforms are left until the
// place that needs them is asked for, and then done a few columns at a time.
type Standing struct{ bands []*risen }

// risen is one band of a Standing: a field's heights and pushes, as many
// columns of them as have been asked for.
type risen struct {
	Field
	// lifts and pushes are the band's two grids with their rows transformed
	// and not their columns, turns the transform's, and level how far under
	// the water at rest the carried surface lies on the mean.
	lifts, pushes, turns []complex128
	level                float64
	// made says of each block of fftColumnBlock columns whether it is in the
	// field, and is nil for a field that was all there from the first.
	made []sync.Once
}

// At is where the surface stands at a time in seconds, which may be before
// the sea's nought.
func (glance *Glance) At(seconds float64) *Standing {
	// a calm sea stands flat at every time, which a standing of no bands says: it
	// is nought high everywhere
	if glance.bands[0].sea.Calm() {
		return &Standing{}
	}
	made := &Standing{bands: make([]*risen, len(glance.bands))}
	for index, band := range glance.bands {
		made.bands[index] = band.standing(seconds)
	}
	return made
}

// standing is a patch's heights and pushes at a time, and none of the rest of
// its field.
//
// Carried water gathers at the crests, so that its surface lies a little lower
// on the mean than the water at rest: by the height times how much the waves
// squeeze it, which for each wave is its height's square times its wave number.
// The heights are over that mean, as a Crested field's are.
func (p *patch) standing(seconds float64) *risen {
	cells := p.n * p.n
	made := &risen{Field: Field{N: p.n, Extent: p.extent,
		Height: make([]float64, cells), PushX: make([]float64, cells),
		PushY: make([]float64, cells)}}
	made.lifts, made.pushes = make([]complex128, cells),
		make([]complex128, cells)
	for index, h := range p.heightsAt(seconds) {
		each := &p.waves[index]
		// two real fields go through one transform: the first comes out of it
		// as the real part and the second as the imaginary
		made.lifts[each.at] = h + complex(-each.kx/each.k, 0)*h
		made.pushes[each.at] = complex(0, each.ky/each.k) * h
		made.level -= chop * each.k * (real(h)*real(h) + imag(h)*imag(h))
	}
	made.turns = turnsOf(p.n, true)
	fftRows(made.lifts, p.n, p.highest, made.turns)
	fftRows(made.pushes, p.n, p.highest, made.turns)
	made.made = make([]sync.Once, (p.n+fftColumnBlock-1)/fftColumnBlock)
	return made
}

// taps is where a band is read for a place in metres, with the columns read
// there made. A read's columns are fewer than a block's, so that its first and
// last are in all the blocks it touches.
func (band *risen) taps(x, y float64) Taps {
	place := band.TapsAt(x, y)
	if band.made != nil {
		for _, column := range [2]int{place.columns[0],
			place.columns[CubicTaps-1]} {
			block := column / fftColumnBlock
			band.made[block].Do(func() { band.make(block) })
		}
	}
	return place
}

// make makes one block of a band's columns.
func (band *risen) make(block int) {
	n, start := band.N, block*fftColumnBlock
	width := min(fftColumnBlock, n-start)
	apart := n + fftColumnGap
	lifts := make([]complex128, width*apart)
	pushes := make([]complex128, width*apart)
	columnsOf(lifts, band.lifts, n, start, width, band.turns)
	columnsOf(pushes, band.pushes, n, start, width, band.turns)
	for y := range n {
		for x := range width {
			at, lift := y*n+start+x, lifts[x*apart+y]
			band.Height[at] = real(lift) - band.level
			band.PushX[at] = imag(lift)
			band.PushY[at] = real(pushes[x*apart+y])
		}
	}
}

// Height is how high the surface stands at a place x and y, all in metres.
// Each band is read where its own water is, and each after the first where the
// longer bands' water came from, as arid's sea reads them.
func (stands *Standing) Height(x, y float64) float64 {
	var total float64
	for _, band := range stands.bands {
		half := band.Extent / 2
		px, py := band.source(half+x, half+y)
		place := band.taps(px, py)
		total += place.Of(band.Height)
		x, y = px-half, py-half
	}
	return total
}

// source is Field.source of a band, its columns made as they are come to.
func (band *risen) source(x, y float64) (px, py float64) {
	px, py = x, y
	for range crestRounds {
		place := band.taps(px, py)
		alongX, alongY := place.both(band.PushX, band.PushY)
		px, py = x-chop*alongX, y-chop*alongY
	}
	return px, py
}
