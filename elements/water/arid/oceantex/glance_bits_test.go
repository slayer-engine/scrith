package oceantex

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"math"
	"sync"
	"testing"
)

// plainStanding is a patch's standing with every column of it transformed at
// once.
func plainStanding(p *patch, seconds float64) *Field {
	cells := p.n * p.n
	lifts, pushes := make([]complex128, cells), make([]complex128, cells)
	var level float64
	for index, h := range p.heightsAt(seconds) {
		each := &p.waves[index]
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

// TestAStandingReadPlaceByPlaceIsItsWholeTransform
//
//	tests: patch.standing, risen.taps, risen.make, Standing.Height, columnsOf
//	behaviour: columns transformed as places ask, by many at once, hold the bits of all at once
//	added: 2026-12-28
//
//	ft:id=oceantex.standing.is_its_whole_transform
//	ft:role=regression
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAStandingReadPlaceByPlaceIsItsWholeTransform(t *testing.T) {
	t.Parallel()
	glance, err := NewGlance(glanced, glancedSeed)
	if err != nil {
		t.Fatal(err)
	}
	stands := glance.At(glancedAt)
	whole := &Standing{}
	for _, band := range glance.bands {
		whole.bands = append(whole.bands,
			&risen{Field: *plainStanding(band, glancedAt)})
	}
	var asking sync.WaitGroup
	for worker := range 4 {
		asking.Go(func() {
			for place := worker; place < glancedPlaces; place += 3 {
				x, y := float64(place)*glancedStep, float64(place%7)*glancedStep
				if got, want := stands.Height(x, y), whole.Height(x, y); got != want {
					t.Errorf("it stands %v high at %d, not %v", got, place, want)
					return
				}
			}
		})
	}
	asking.Wait()
	// and every column there is, asked for, is the column of the whole
	for index, band := range stands.bands {
		for column := range band.N {
			band.taps(float64(column)*band.Extent/float64(band.N), 0)
		}
		want := whole.bands[index]
		for at := range band.Height {
			if math.Float64bits(band.Height[at]) != math.Float64bits(want.Height[at]) ||
				math.Float64bits(band.PushX[at]) != math.Float64bits(want.PushX[at]) ||
				math.Float64bits(band.PushY[at]) != math.Float64bits(want.PushY[at]) {
				t.Fatalf("band %d is not the whole's at %d", index, at)
			}
		}
	}
}
