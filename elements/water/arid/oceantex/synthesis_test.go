package oceantex

import (
	"math"
	"math/cmplx"
	"testing"
)

const (
	// plainGrid and plainExtent are the grid the plain sum is held to, and
	// its side in metres.
	plainGrid, plainExtent = 64, 200.0
	// plainSeed is the seed its waves are drawn from.
	plainSeed = 5
)

// plainSea is a sea with a swell, so that both its spectra are drawn.
func plainSea(t *testing.T) Sea {
	t.Helper()
	swell, err := NewSwell(1.2, 9, 1.1)
	if err != nil {
		t.Fatal(err)
	}
	return Sea{Wind: 9, Fetch: 80000, Toward: .4, Swell: swell}
}

// plainAt is a patch's grids at a moment written out as the sum is told:
// every place of the grid turned, every row and column transformed, one grid
// after another. It is what fieldsAt must give to the bit.
func plainAt(p *patch, seconds float64) [fieldGrids][]float64 {
	n := p.n
	start := make([]complex128, n*n)
	for _, each := range p.waves {
		start[each.at] = each.start
	}
	var grids [fieldGrids][]complex128
	for index := range grids {
		grids[index] = make([]complex128, n*n)
	}
	for iy := range n {
		for ix := range n {
			kx, ky, _ := p.vector(ix, iy)
			k := math.Hypot(kx, ky)
			if k == 0 {
				continue
			}
			omega, _ := p.sea.turning(k)
			turn := cmplx.Rect(1, -omega*seconds)
			at, mirror := iy*n+ix, ((n-iy)%n)*n+(n-ix)%n
			h := start[at]*turn + cmplx.Conj(start[mirror]*turn)
			pushX, pushY := complex(0, kx/k)*h, complex(0, ky/k)*h
			for index, value := range [fieldGrids]complex128{h,
				complex(0, kx) * h, complex(0, ky) * h, pushX, pushY,
				complex(0, kx) * pushX, complex(0, ky) * pushX,
				complex(0, ky) * pushY} {
				grids[index][at] = value
			}
		}
	}
	var out [fieldGrids][]float64
	for index, grid := range grids {
		fftBand(grid, n, n, turnsOf(n, true))
		out[index] = make([]float64, n*n)
		for at, value := range grid {
			out[index][at] = real(value)
		}
	}
	return out
}

// gridsOf is a field's grids in the order fieldGrid has them.
func gridsOf(f *Field) [fieldGrids][]float64 {
	return [fieldGrids][]float64{f.Height, f.SlopeX, f.SlopeY, f.PushX,
		f.PushY, f.StretchXX, f.StretchXY, f.StretchYY}
}

// apartAt is how many of two fields' numbers differ in any bit.
func apartAt(one, other [fieldGrids][]float64) int {
	differ := 0
	for grid := range one {
		for at, value := range one[grid] {
			if math.Float64bits(value) != math.Float64bits(other[grid][at]) {
				differ++
			}
		}
	}
	return differ
}

// TestASeaIsItsPlainSumToTheBit
//
//	tests: fieldsAt, fftBand, patch.heightsAt, gridWave.fieldGrid
//	behaviour: parallel bands with empty rows omitted match the direct sum bit for bit
//	added: 2026-12-23
func TestASeaIsItsPlainSumToTheBit(t *testing.T) {
	sea := plainSea(t)
	long, err := newBand(sea, plainGrid, plainExtent, plainSeed, 0, .25)
	if err != nil {
		t.Fatal(err)
	}
	short, err := newBand(sea, plainGrid, plainExtent/8, plainSeed+1, .25, 2)
	if err != nil {
		t.Fatal(err)
	}
	const cells = fieldGrids * plainGrid * plainGrid
	for _, seconds := range []float64{0, 1.5, 300} {
		for index, field := range fieldsAt([]*patch{long, short}, seconds) {
			band := []*patch{long, short}[index]
			if got := apartAt(gridsOf(field), plainAt(band, seconds)); got != 0 {
				t.Errorf("band %d at %v s: %d of %d numbers differ", index,
					seconds, got, cells)
			}
			later := gridsOf(band.At(seconds + 1))
			if got := apartAt(gridsOf(field), later); got < cells*9/10 {
				t.Errorf("band %d: a second on, %d of %d numbers differ",
					index, got, cells)
			}
		}
	}
}

// TestABandLeavesOutOnlyRowsOfNought
//
//	tests: fftBand
//	behaviour: a band's transform leaves out the rows past its highest wave
//	added: 2026-12-23
func TestABandLeavesOutOnlyRowsOfNought(t *testing.T) {
	band, err := newBand(plainSea(t), plainGrid, plainExtent, plainSeed, 0, .25)
	if err != nil {
		t.Fatal(err)
	}
	if band.highest < 2 || band.highest >= plainGrid/2 {
		t.Fatalf("the band's highest wave is %d of %d", band.highest,
			plainGrid/2)
	}
	whole := gridsOf(band.At(0))
	band.highest--
	if apartAt(gridsOf(band.At(0)), whole) == 0 {
		t.Error("a row with waves in it left out gives the same grid")
	}
}

// TestBandsDrawnSideBySideAreEachTheirOwn
//
//	tests: drawWaves, drawnWaves.at, surface.cascades
//	behaviour: each parallel band matches its own seed and frequency interval
//	added: 2026-12-23
func TestBandsDrawnSideBySideAreEachTheirOwn(t *testing.T) {
	sea := plainSea(t)
	made, err := WaveCascades(sea, 2, plainSeed)
	if err != nil {
		t.Fatal(err)
	}
	shortest := 0.0
	for index, extent := range cascadeExtents {
		longest := cascadeCut * math.Pi / (extent / float64(cascadeGrid))
		for next := range uint64(2) {
			alone, err := newBand(sea, cascadeGrid, extent,
				plainSeed+uint64(index)+next, shortest, longest)
			if err != nil {
				t.Fatal(err)
			}
			differ := apartAt(gridsOf(made[index].Field),
				gridsOf(alone.At(2)))
			if (differ == 0) != (next == 0) {
				t.Errorf("band %d from its seed and %d: %d numbers differ",
					index, next, differ)
			}
		}
		shortest = longest
	}
}

// TestASeaWithANumberThatIsNoneIsRefused
//
//	tests: surface.cascades, Field.finite
//	behaviour: a value that is no number in the last grid of the last band refuses the sea
//	added: 2026-12-23
func TestASeaWithANumberThatIsNoneIsRefused(t *testing.T) {
	made := &surface{}
	for range 2 {
		band, err := newBand(plainSea(t), plainGrid, plainExtent, plainSeed,
			0, .25)
		if err != nil {
			t.Fatal(err)
		}
		made.layers = append(made.layers, layer{field: band.At(1)})
	}
	if whole, err := made.cascades(); err != nil || len(whole) != 2 {
		t.Fatalf("a whole sea has %d bands, %v", len(whole), err)
	}
	last := made.layers[1].field.StretchYY
	last[len(last)-1] = math.NaN()
	if _, err := made.cascades(); err == nil {
		t.Error("a sea with a value that is no number was given")
	}
}

// TestATurnRoundsItsLastSumOnly
//
//	tests: turned
//	behaviour: a complex product's parts are each one product rounded and the other added whole, in that order
//	added: 2026-12-23
func TestATurnRoundsItsLastSumOnly(t *testing.T) {
	differ := 0
	for step := range 200 {
		a := complex(1.1+float64(step)/7, -.3-float64(step)/11)
		w := cmplx.Rect(1, float64(step)/13)
		got := turned(a, w)
		firstReal := real(a) * real(w)
		firstImag := imag(a) * real(w)
		if real(got) != math.FMA(-imag(a), imag(w), firstReal) ||
			imag(got) != math.FMA(real(a), imag(w), firstImag) {
			t.Errorf("%v turned by %v is %v", a, w, got)
		}
		otherImag := real(a) * imag(w)
		if imag(got) != math.FMA(imag(a), real(w), otherImag) {
			differ++
		}
	}
	if differ == 0 {
		t.Error("the order of the roundings never shows")
	}
}

// TestAPlaceReadsEveryGridAlike
//
//	tests: Field.TapsAt, Taps.Of, Taps.Leans, Field.Smooth
//	behaviour: shared taps match Smooth across grid boundaries and reproduce all five derivatives
//	added: 2026-12-23
func TestAPlaceReadsEveryGridAlike(t *testing.T) {
	band, err := newBand(plainSea(t), plainGrid, plainExtent, plainSeed, 0, .25)
	if err != nil {
		t.Fatal(err)
	}
	field := band.At(3)
	texel := field.Extent / float64(field.N)
	for _, at := range [][2]float64{{12.3, 45.6}, {-7, 199.9}, {500, -.1}} {
		place := field.TapsAt(at[0], at[1])
		beside := field.TapsAt(at[0]+texel/10, at[1])
		for index, grid := range gridsOf(field) {
			got := place.Of(grid)
			if got != field.Smooth(grid, at[0], at[1]) {
				t.Errorf("grid %d at %v reads %v", index, at, got)
			}
			if got == beside.Of(grid) {
				t.Errorf("grid %d at %v reads the same beside it", index, at)
			}
		}
		want := Leans{SlopeX: place.Of(field.SlopeX),
			SlopeY: place.Of(field.SlopeY), StretchXX: place.Of(field.StretchXX),
			StretchXY: place.Of(field.StretchXY),
			StretchYY: place.Of(field.StretchYY)}
		if got := place.Leans(field); got != want ||
			got == beside.Leans(field) {
			t.Errorf("at %v it leans by %+v and not by %+v", at, got, want)
		}
	}
}

// comparisonBand builds one band with the reference frequency interval.
func comparisonBand(t *testing.T, seed uint64) *patch {
	t.Helper()
	band, err := newBand(plainSea(t), plainGrid, plainExtent, seed, 0, .25)
	if err != nil {
		t.Fatal(err)
	}
	return band
}

// TestDifferentTimesGiveDifferentSums
//
//	tests: fieldsAt
//	behaviour: another second changes the grid even with the same seed
//	anti-test of: TestASeaIsItsPlainSumToTheBit
//	added: 2026-12-25
func TestDifferentTimesGiveDifferentSums(t *testing.T) {
	band := comparisonBand(t, plainSeed)
	if apartAt(gridsOf(fieldsAt([]*patch{band}, 1)[0]), plainAt(band, 0)) == 0 {
		t.Fatal("time had no effect")
	}
}

// TestPaddingTheBandLeavesItsGridUnchanged
//
//	tests: fftBand
//	behaviour: including an extra zero row leaves every value unchanged
//	anti-test of: TestABandLeavesOutOnlyRowsOfNought
//	added: 2026-12-25
func TestPaddingTheBandLeavesItsGridUnchanged(t *testing.T) {
	band := comparisonBand(t, plainSeed)
	before := gridsOf(band.At(1))
	band.highest++
	if apartAt(before, gridsOf(band.At(1))) != 0 {
		t.Fatal("zero padding changed the grid")
	}
}

// TestChangingTheSeedChangesTheBand
//
//	tests: drawWaves
//	behaviour: distinct seeds produce distinct grids at the same time
//	anti-test of: TestBandsDrawnSideBySideAreEachTheirOwn
//	added: 2026-12-25
func TestChangingTheSeedChangesTheBand(t *testing.T) {
	one, other := comparisonBand(t, plainSeed), comparisonBand(t, plainSeed+1)
	if apartAt(gridsOf(one.At(2)), gridsOf(other.At(2))) == 0 {
		t.Fatal("seed had no effect")
	}
}

// TestFiniteBandsAreAccepted
//
//	tests: surface.cascades
//	behaviour: a single finite band survives conversion
//	anti-test of: TestASeaWithANumberThatIsNoneIsRefused
//	added: 2026-12-25
func TestFiniteBandsAreAccepted(t *testing.T) {
	made := &surface{layers: []layer{{field: comparisonBand(t, plainSeed).At(1)}}}
	if got, err := made.cascades(); err != nil || len(got) != 1 {
		t.Fatalf("single band: %v", err)
	}
}

// TestReversingTheProductsChangesRounding
//
//	tests: turned
//	behaviour: reversing the imaginary products can change the final bit
//	anti-test of: TestATurnRoundsItsLastSumOnly
//	added: 2026-12-25
func TestReversingTheProductsChangesRounding(t *testing.T) {
	for step := range 200 {
		a := complex(1.1+float64(step)/7, -.3-float64(step)/11)
		w := cmplx.Rect(1, float64(step)/13)
		if imag(turned(a, w)) != math.FMA(imag(a), real(w), real(a)*imag(w)) {
			return
		}
	}
	t.Fatal("reversing the products never changed rounding")
}

// TestMovingTheTapsChangesHeight
//
//	tests: Field.TapsAt, Taps.Of
//	behaviour: a subpixel displacement changes the interpolated height
//	anti-test of: TestAPlaceReadsEveryGridAlike
//	added: 2026-12-25
func TestMovingTheTapsChangesHeight(t *testing.T) {
	field := comparisonBand(t, plainSeed).At(3)
	one, other := field.TapsAt(12.3, 45.6), field.TapsAt(12.3+field.Extent/float64(field.N)/10, 45.6)
	if one.Of(field.Height) == other.Of(field.Height) {
		t.Fatal("height unchanged")
	}
}
