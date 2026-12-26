package oceantex

import "slices"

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

// Standing is where a Glance's surface stands at one moment.
type Standing struct{ bands []*Field }

// At is where the surface stands at a time in seconds, which may be before
// the sea's nought.
func (glance *Glance) At(seconds float64) *Standing {
	made := &Standing{bands: make([]*Field, len(glance.bands))}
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
func (p *patch) standing(seconds float64) *Field {
	cells := p.n * p.n
	lifts, pushes := make([]complex128, cells), make([]complex128, cells)
	var level float64
	for index, h := range p.heightsAt(seconds) {
		each := &p.waves[index]
		// two real fields go through one transform: the first comes out of it
		// as the real part and the second as the imaginary
		lifts[each.at] = h + complex(-each.kx/each.k, 0)*h
		pushes[each.at] = complex(0, each.ky/each.k) * h
		level -= chop * each.k * (real(h)*real(h) + imag(h)*imag(h))
	}
	turns := turnsOf(p.n, true)
	fftBand(lifts, p.n, p.highest, turns)
	fftBand(pushes, p.n, p.highest, turns)
	field := &Field{N: p.n, Extent: p.extent, Height: make([]float64, cells),
		PushX: make([]float64, cells), PushY: make([]float64, cells)}
	for at, lift := range lifts {
		field.Height[at], field.PushX[at] = real(lift)-level, imag(lift)
		field.PushY[at] = real(pushes[at])
	}
	return field
}

// Height is how high the surface stands at a place x and y, all in metres.
// Each band is read where its own water is, and each after the first where the
// longer bands' water came from, as arid's sea reads them.
func (stands *Standing) Height(x, y float64) float64 {
	var total float64
	for _, band := range stands.bands {
		half := band.Extent / 2
		px, py := band.source(half+x, half+y)
		total += band.Smooth(band.Height, px, py)
		x, y = px-half, py-half
	}
	return total
}
