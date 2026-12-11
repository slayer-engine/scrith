package oceantex

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/slayer-engine/scrith/elements/earth/titan"
)

// TestCrestedSlopeDiffersFromTheUncarriedSlope
//
//	tests: Field.Crested
//	behaviour: a carried wave's crested slope is not the slope the field was given
//	anti-test of: TestCrestedSlopeIsTheCarriedSurfacesOwn
//	added: 2026-12-10
func TestCrestedSlopeDiffersFromTheUncarriedSlope(t *testing.T) {
	wave := oneWave(256, 64, 0.5, 2, 1)
	crested := wave.Crested()
	var apart float64
	for index := range wave.SlopeX {
		apart = math.Max(apart, math.Abs(crested.SlopeX[index]-wave.SlopeX[index]))
	}
	if apart < 1e-3 {
		t.Errorf("carrying the water left the slope as it was: %g apart", apart)
	}
}

// TestSmoothBetweenSamplesIsNotASample
//
//	tests: Field.Smooth
//	behaviour: the smooth read between two samples is neither of them
//	anti-test of: TestSmoothPassesThroughItsSamples
//	added: 2026-12-10
func TestSmoothBetweenSamplesIsNotASample(t *testing.T) {
	wave := oneWave(16, 32, 1, 3, 1)
	texel := wave.Extent / float64(wave.N)
	got := wave.Smooth(wave.Height, 4.5*texel, 0)
	if math.Abs(got-wave.Height[4]) < 1e-6 || math.Abs(got-wave.Height[5]) < 1e-6 {
		t.Errorf("between samples 4 and 5 the read is %g, a sample", got)
	}
}

// TestRingedOfAFlatFieldHoldsNothing
//
//	tests: Ringed
//	behaviour: a field with no height has no variance in any ring
//	anti-test of: TestRingedHoldsAWaveInItsOwnRing
//	added: 2026-12-10
func TestRingedOfAFlatFieldHoldsNothing(t *testing.T) {
	for ring, held := range Ringed(make([]float64, 64*64), 64) {
		if held != 0 {
			t.Errorf("ring %d of a flat field holds %g", ring, held)
		}
	}
}

// TestPeakWavelengthLengthensWithTheWind
//
//	tests: Sea.PeakWavelength
//	behaviour: a stronger wind over the same fetch has a longer peak wave
//	anti-test of: TestPeakWavelengthIsNearThePeakFrequencysWave
//	added: 2026-12-10
func TestPeakWavelengthLengthensWithTheWind(t *testing.T) {
	gentle := Sea{Wind: 7, Fetch: 500000}.PeakWavelength()
	strong := Sea{Wind: 14, Fetch: 500000}.PeakWavelength()
	if !(strong > gentle) {
		t.Errorf("a 14 m/s peak wave of %g m, a 7 m/s one of %g m", strong, gentle)
	}
}

// TestCascadesGrowWithTheWind
//
//	tests: WaveCascades
//	behaviour: the bands of a stronger wind hold more height than those of a gentler one
//	anti-test of: TestCascadesHoldNothingPastTheirCut
//	added: 2026-12-10
func TestCascadesGrowWithTheWind(t *testing.T) {
	held := func(wind float64) (sum float64) {
		cascades, err := WaveCascades(Sea{Wind: wind, Fetch: 500000}, 0, 7)
		if err != nil {
			t.Fatal(err)
		}
		for _, cascade := range cascades {
			for _, height := range cascade.Field.Height {
				sum += height * height
			}
		}
		return sum
	}
	if !(held(14) > held(7)) {
		t.Errorf("a 14 m/s sea holds no more than a 7 m/s one")
	}
}

// TestPixelShareNeverRisesWithTheFootprint
//
//	tests: PixelShare
//	behaviour: a pixel that covers more sea shows no more of a band
//	anti-test of: TestPixelShareFadesByTheShortestWave
//	added: 2026-12-10
func TestPixelShareNeverRisesWithTheFootprint(t *testing.T) {
	const texel = 0.5
	last := 1.0
	for footprint := 0.01; footprint < 4; footprint += 0.01 {
		share := PixelShare(footprint, texel)
		if share > last {
			t.Fatalf("a footprint of %g shows %g, after %g", footprint, share, last)
		}
		last = share
	}
}

// TestFoamTraceAcceptsAValidHistory
//
//	tests: NewFoamTrace
//	behaviour: a field with no history, or with frames in rising age, is accepted
//	anti-test of: TestFoamTraceRejectsInvalidHistory
//	added: 2026-12-10
func TestFoamTraceAcceptsAValidHistory(t *testing.T) {
	field := pulseField{dryBefore: -20}
	frames := []FoamFrame{{Age: 1, Field: field}, {Age: 2, Field: field}}
	for _, history := range [][]FoamFrame{nil, frames} {
		if _, err := NewFoamTrace(field, history, 1, 0, 0); err != nil {
			t.Errorf("refused a valid history of %d frames: %v", len(history), err)
		}
	}
}

// TestReferenceOceanBuildsWhatFitsItsBudget
//
//	tests: newPatch, NewShore
//	behaviour: a grid and a shore inside the cell budget are built
//	anti-test of: TestReferenceOceanRefusesUnboundedAllocationsBeforeRendering
//	added: 2026-12-10
func TestReferenceOceanBuildsWhatFitsItsBudget(t *testing.T) {
	if _, err := newPatch(north, 16, 100, 1); err != nil {
		t.Errorf("a small wave grid was refused: %v", err)
	}
	ground, err := titan.New(coverMap(t, -5, nil), EarthRadius, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewShore(ground, EarthRadius, 0, 0, 0, 20, 1); err != nil {
		t.Errorf("a small shore was refused: %v", err)
	}
}

// TestFFTTwiceTheSameWayIsNotTheIdentity
//
//	tests: fft
//	behaviour: a forward transform applied twice does not return the input
//	anti-test of: TestFFTIsTheSlowTransform
//	added: 2026-12-10
func TestFFTTwiceTheSameWayIsNotTheIdentity(t *testing.T) {
	in := []complex128{1, 2, 3, 4, 5, 6, 7, 8}
	twice := append([]complex128(nil), in...)
	fft(twice, false)
	fft(twice, false)
	same := true
	for index := range in {
		same = same && math.Abs(real(twice[index])/8-real(in[index])) < 1e-9
	}
	if same {
		t.Error("the transform twice the same way returned the input")
	}
}

// TestSpreadOfAQuarterTurnIsNotAll
//
//	tests: spread
//	behaviour: the spreading shares out only part of the energy over a quarter turn
//	anti-test of: TestSpreadSumsToOne
//	added: 2026-12-10
func TestSpreadOfAQuarterTurnIsNotAll(t *testing.T) {
	const steps = 20000
	var sum float64
	for i := 0; i < steps; i++ {
		theta := -math.Pi/4 + (float64(i)+0.5)*math.Pi/2/steps
		sum += spread(1, 1, theta) * math.Pi / 2 / steps
	}
	if !(sum > 0 && sum < 0.99) {
		t.Errorf("a quarter turn about the wind holds %g of the energy", sum)
	}
}

// TestSpectrumIsLowerAwayFromItsPeak
//
//	tests: Sea.frequency
//	behaviour: the spectrum at half and at twice the peak is under the peak's
//	anti-test of: TestSpectrumPeaksAtItsPeak
//	added: 2026-12-10
func TestSpectrumIsLowerAwayFromItsPeak(t *testing.T) {
	peak := north.Peak()
	at := north.frequency(peak)
	if !(north.frequency(peak/2) < at && north.frequency(2*peak) < at) {
		t.Errorf("the spectrum away from the peak is not lower than %g", at)
	}
}

// TestWavenumberFallsAwayFromItsPeak
//
//	tests: Sea.wavenumber
//	behaviour: a wave vector far longer or shorter than the peak's carries less
//	anti-test of: TestWavenumberKeepsTheEnergy
//	added: 2026-12-10
func TestWavenumberFallsAwayFromItsPeak(t *testing.T) {
	sin, cos := math.Sincos(north.Toward)
	peak := math.Pow(north.Peak(), 2) / gravity
	at := north.wavenumber(peak*cos, peak*sin)
	for _, scale := range []float64{1e-3, 1e3} {
		if got := north.wavenumber(scale*peak*cos, scale*peak*sin); !(got < at) {
			t.Errorf("%gx the peak wave vector carries %g, the peak's %g", scale, got, at)
		}
	}
}

// TestSeedsDrawDifferentSeas
//
//	tests: newPatch
//	behaviour: two seeds give two different seas of the one spectrum
//	anti-test of: TestPatchIsItsSpectrum
//	added: 2026-12-10
func TestSeedsDrawDifferentSeas(t *testing.T) {
	one, _ := newPatch(north, 64, 500, 1)
	other, _ := newPatch(north, 64, 500, 2)
	a, b := one.At(0), other.At(0)
	for index := range a.Height {
		if a.Height[index] != b.Height[index] {
			return
		}
	}
	t.Error("two seeds drew one sea")
}

// TestWavesTurnedUpwindTravelTheOtherWay
//
//	tests: patch.At
//	behaviour: a sea running against x travels toward minus x
//	anti-test of: TestWavesTravelDownwind
//	added: 2026-12-10
func TestWavesTurnedUpwindTravelTheOtherWay(t *testing.T) {
	sea := Sea{Wind: 10, Fetch: 100e3, Toward: math.Pi}
	const n, extent = 128, 1000.0
	p, _ := newPatch(sea, n, extent, 3)
	now, later := p.At(0), p.At(1.5)
	match := func(shift int) (sum float64) {
		for iy := 0; iy < n; iy++ {
			for ix := 0; ix < n; ix++ {
				sum += later.Height[iy*n+ix] * now.Height[iy*n+(ix-shift+n)%n]
			}
		}
		return sum
	}
	if match(-2) <= match(2) {
		t.Error("waves running toward minus x travel toward plus x")
	}
}

// TestFresnelIsBetweenHeadOnAndGrazing
//
//	tests: Fresnel
//	behaviour: an angle between square and grazing reflects more than square and less than all
//	anti-test of: TestFresnel
//	added: 2026-12-10
func TestFresnelIsBetweenHeadOnAndGrazing(t *testing.T) {
	const index = 1.34
	got := Fresnel(0.5, index)
	if !(got > Fresnel(1, index) && got < 1) {
		t.Errorf("Fresnel at sixty degrees is %g", got)
	}
}

// TestWarmerWaterBendsLightLess
//
//	tests: Index
//	behaviour: the index of seawater falls as it warms
//	anti-test of: TestIndexIsSeawater
//	added: 2026-12-10
func TestWarmerWaterBendsLightLess(t *testing.T) {
	if !(Index(35, 30, 550) < Index(35, 5, 550)) {
		t.Error("warm seawater bends light no less than cold")
	}
}

// TestRoughnessGrowsWithTheWind
//
//	tests: roughness
//	behaviour: a stronger wind makes more slope variance both ways
//	anti-test of: TestPublishedValues
//	added: 2026-12-10
func TestRoughnessGrowsWithTheWind(t *testing.T) {
	alongSlow, acrossSlow := roughness(5)
	alongFast, acrossFast := roughness(10)
	if !(alongFast > alongSlow && acrossFast > acrossSlow) {
		t.Error("a faster wind did not roughen the sea")
	}
}

// TestDensityOfATinyBoxIsSmall
//
//	tests: SlopeChance
//	behaviour: the slope density over a box of a hundredth either way holds little
//	anti-test of: TestDensitySumsToOne
//	added: 2026-12-10
func TestDensityOfATinyBoxIsSmall(t *testing.T) {
	a, c := roughness(8)
	const reach, steps = 0.01, 100
	var sum float64
	for i := 0; i < steps; i++ {
		for j := 0; j < steps; j++ {
			x := -reach + (float64(i)+0.5)*2*reach/steps
			y := -reach + (float64(j)+0.5)*2*reach/steps
			sum += SlopeChance(x, y, a, c) * (2 * reach / steps) * (2 * reach / steps)
		}
	}
	if !(sum > 0 && sum < 0.5) {
		t.Errorf("the density over a tiny box sums to %g", sum)
	}
}

// TestChlorophyllTakesTheBlueOut
//
//	tests: water
//	behaviour: more chlorophyll leaves a greener sea in the same water
//	anti-test of: TestWaterIsBlue
//	added: 2026-12-10
func TestChlorophyllTakesTheBlueOut(t *testing.T) {
	share := func(chlorophyll float64) float64 {
		_, g, b := srgb.Light(water(swatch.D65(), chlorophyll))
		return g / b
	}
	if !(share(10) > share(0)) {
		t.Error("a sea full of chlorophyll is no greener than a clear one")
	}
}

// TestSlopeChanceIsConcentratedAtNoSlope
//
//	tests: SlopeChance
//	behaviour: the glint's slope chance is highest at no slope
//	anti-test of: TestGlintConservesEnergy
//	added: 2026-12-10
func TestSlopeChanceIsConcentratedAtNoSlope(t *testing.T) {
	a, c := roughness(5)
	if !(SlopeChance(0, 0, a, c) > SlopeChance(0.5, 0.5, a, c)) {
		t.Error("a steep slope is as likely as a flat one")
	}
}

// TestFinerTilesCarryMoreSlope
//
//	tests: patch.resolved
//	behaviour: a tile of half the extent carries more of the slope variance
//	anti-test of: TestGridCarriesLessFromHigher
//	added: 2026-12-10
func TestFinerTilesCarryMoreSlope(t *testing.T) {
	sea := Sea{Wind: 10, Fetch: 100e3}
	carried := func(cells int) float64 {
		p, _ := newPatch(sea, cells, 60, 1)
		a, c := p.resolved()
		return a + c
	}
	if !(carried(512) > carried(256)) {
		t.Error("a grid of 512 cells carries no more than one of 256")
	}
}

// TestRenderSeedsDiffer
//
//	tests: Render
//	behaviour: two seeds render two different seas
//	anti-test of: TestRenderIsRepeatableAndFinite
//	added: 2026-12-10
func TestRenderSeedsDiffer(t *testing.T) {
	scene := Scene{Sea: north, Salinity: 35, Celsius: 15, Sun: Vec{0.3, 0.2, 1}}
	one, _, err := Render(scene, Tile{Size: 64, Extent: 100, Altitude: 50, Seed: 5})
	if err != nil {
		t.Fatal(err)
	}
	other, _, _ := Render(scene, Tile{Size: 64, Extent: 100, Altitude: 50, Seed: 6})
	for index := range one.Light {
		if one.Light[index] != other.Light[index] {
			return
		}
	}
	t.Error("two seeds rendered one sea")
}

// TestColourOfAnotherMonthIsAnotherColour
//
//	tests: ColourAt
//	behaviour: the same place in another month, with another chlorophyll, is another colour
//	anti-test of: TestGridAndColourAt
//	added: 2026-12-10
func TestColourOfAnotherMonthIsAnotherColour(t *testing.T) {
	rows := "lat,lon,month,chl\n35,-125,6,0.2\n35,-125,1,0.6\n"
	grid, err := ReadGrid(strings.NewReader(rows), 10)
	if err != nil {
		t.Fatal(err)
	}
	at := func(month time.Month) swatch.Swatch {
		colour, err := ColourAt(37.5, -122.5, time.Date(2026, month, 1, 0, 0, 0, 0, time.UTC), grid)
		if err != nil {
			t.Fatal(err)
		}
		return colour
	}
	if at(time.June) == at(time.January) {
		t.Error("two chlorophylls gave one colour")
	}
}

// TestSunAtAnotherLongitudeIsElsewhere
//
//	tests: sun
//	behaviour: the same instant at two longitudes puts the sun in two places
//	anti-test of: TestSunFollowsTheCalendar
//	added: 2026-12-10
func TestSunAtAnotherLongitudeIsElsewhere(t *testing.T) {
	when := time.Date(2026, time.March, 20, 12, 0, 0, 0, time.UTC)
	here, _ := sun(50, 0, when)
	there, _ := sun(50, 90, when)
	if here == there {
		t.Error("the sun is in one place at two longitudes")
	}
}

// TestAirMassFallsAsTheSunClimbs
//
//	tests: airMass
//	behaviour: a higher sun crosses less air
//	anti-test of: TestLowSunIsDimAndRed
//	added: 2026-12-10
func TestAirMassFallsAsTheSunClimbs(t *testing.T) {
	if !(airMass(0.2) > airMass(0.5) && airMass(0.5) > airMass(1)) {
		t.Error("a higher sun crosses no less air")
	}
}

// TestSeaStateNeverFallsWithHeight
//
//	tests: StateOf
//	behaviour: a taller sea is never a lower state
//	anti-test of: TestSeaStates
//	added: 2026-12-10
func TestSeaStateNeverFallsWithHeight(t *testing.T) {
	last := StateOf(0)
	for height := 0.0; height < 40; height += 0.05 {
		if code := StateOf(height); code < last {
			t.Fatalf("%v m is state %d, after state %d", height, code, last)
		}
		last = StateOf(height)
	}
}

// TestDeepWaterIsNotShallow
//
//	tests: Sea.turning, Sea.Height
//	behaviour: water thousands of metres deep turns and grows waves as deep water does
//	anti-test of: TestShallowWater
//	added: 2026-12-10
func TestDeepWaterIsNotShallow(t *testing.T) {
	deep := Sea{Wind: 15, Fetch: 200e3}
	sea := deep
	sea.Depth = 5000
	omega, _ := sea.turning(0.01)
	near(t, "deep-water frequency", omega, math.Sqrt(gravity*0.01), 1e-6)
	near(t, "deep-water height", sea.Height(), deep.Height(), 0.01*deep.Height())
}

// TestTideOfNoAmplitudeIsLevel
//
//	tests: Tide.Level
//	behaviour: a constituent of no amplitude never moves the level
//	anti-test of: TestTide
//	added: 2026-12-10
func TestTideOfNoAmplitudeIsLevel(t *testing.T) {
	tide := Tide{{Name: "M2", Amplitude: 0, Phase: 90}}
	for _, hours := range []float64{0, 3, 6.2} {
		if level, err := tide.Level(hours); err != nil || level != 0 {
			t.Errorf("at %g hours the level is %g, %v", hours, level, err)
		}
	}
}

// TestUncarriedWaterHasNoChop
//
//	tests: Field.Crested
//	behaviour: water with no push gathers nothing at the crests
//	anti-test of: TestChopSharpensCrests
//	added: 2026-12-10
func TestUncarriedWaterHasNoChop(t *testing.T) {
	f := oneWave(64, 64, 0.5, 2, 0)
	var both float64
	for i, h := range f.Height {
		both += h * (f.StretchXX[i] + f.StretchYY[i])
	}
	if both != 0 {
		t.Errorf("uncarried water squeezes its crests: %g", both)
	}
}

// TestSeaFromAnotherSeedIsAnotherPicture
//
//	tests: View
//	behaviour: two seeds from the shore give two different pictures
//	anti-test of: TestViewFromTheShore
//	added: 2026-12-10
func TestSeaFromAnotherSeedIsAnotherPicture(t *testing.T) {
	scene := Scene{Sea: Sea{Wind: 8, Fetch: 100e3, Toward: 1},
		Salinity: 35, Celsius: 15, Sun: Vec{0.5, 0.2, 0.6}}
	eye := Vec{Z: 2}
	camera := Camera{Eye: Subspace{eye, LookAt(eye, Vec{Y: 100, Z: 2})},
		Lens: NewLens(35, Gauge{}, 0), Width: 48, Height: 32, Seed: 2}
	one, err := View(scene, camera)
	if err != nil {
		t.Fatal(err)
	}
	camera.Seed = 3
	other, _ := View(scene, camera)
	for index := range one.Light {
		if one.Light[index] != other.Light[index] {
			return
		}
	}
	t.Error("two seeds gave one picture")
}

// TestViewFromLowDownIsNotSmooth
//
//	tests: View
//	behaviour: a view straight down from twenty metres has neighbouring pixels that jump
//	anti-test of: TestViewFromOrbitIsSmooth
//	added: 2026-12-10
func TestViewFromLowDownIsNotSmooth(t *testing.T) {
	scene := Scene{Sea: north, Salinity: 35, Celsius: 15, Sun: Vec{0.2, 0, 1}}
	picture, err := View(scene, Camera{Eye: Subspace{Origin: Vec{Z: 20}},
		Lens: NewLens(50, Gauge{}, 0), Width: 16, Height: 16})
	if err != nil {
		t.Fatal(err)
	}
	var jump float64
	for i := 1; i < len(picture.Light); i++ {
		if i%16 != 0 {
			jump = math.Max(jump, math.Abs(picture.Light[i][2]-picture.Light[i-1][2])/picture.Light[i][2])
		}
	}
	if !(jump > 0) {
		t.Error("the sea seen from twenty metres is perfectly smooth")
	}
}

// TestStrongerWindsRaiseTallerSeas
//
//	tests: Sea.Height
//	behaviour: a fully developed sea in a stronger wind is taller
//	anti-test of: TestSeaStopsGrowing
//	added: 2026-12-10
func TestStrongerWindsRaiseTallerSeas(t *testing.T) {
	slow := Sea{Wind: 10, Fetch: 20000e3}
	fast := Sea{Wind: 12, Fetch: 20000e3}
	if !(fast.Height() > slow.Height()) {
		t.Error("a stronger wind raised no taller a sea")
	}
}

// TestSamplePointsRefuseATruncatedFile
//
//	tests: ReadGrid
//	behaviour: a row short of its columns is refused
//	anti-test of: TestSamplePointsLoad
//	added: 2026-12-10
func TestSamplePointsRefuseATruncatedFile(t *testing.T) {
	if _, err := ReadGrid(strings.NewReader("lat,lon,month,chl\n35,-125\n"), 10); err == nil {
		t.Error("a short row was accepted")
	}
}

// TestALongerLensSeesLess
//
//	tests: Lens.Wide
//	behaviour: an 85 sees a narrower angle than a 50 on one gauge
//	anti-test of: TestCameraIsPatternedOnSlayers
//	added: 2026-12-10
func TestALongerLensSeesLess(t *testing.T) {
	full, err := gaugeNamed("full frame")
	if err != nil {
		t.Fatal(err)
	}
	if !(NewLens(85, full, 0).Wide() < NewLens(50, full, 0).Wide()) {
		t.Error("an 85 sees no narrower than a 50")
	}
}

// TestFFT2WithTheOtherSignDoesNotAgree
//
//	tests: fft2
//	behaviour: the transform of an impulse is not the one the opposite direction gives
//	anti-test of: TestFFT2AgreesWithShiftedImpulse
//	added: 2026-12-10
func TestFFT2WithTheOtherSignDoesNotAgree(t *testing.T) {
	const n, px, py = 32, 29, 9
	grid := make([]complex128, n*n)
	grid[py*n+px] = 1
	back := append([]complex128(nil), grid...)
	fft2(grid, n, false)
	fft2(back, n, true)
	for index := range grid {
		if grid[index] != back[index] {
			return
		}
	}
	t.Error("both directions gave one transform")
}

// TestWaveNumberThatCannotSettleStopsShortOfTheAnswer
//
//	tests: Sea.number
//	behaviour: a turning so slow that Newton's rounds run out returns the last iterate, not the root
//	anti-test of: TestWaveNumber
//	added: 2026-12-10
func TestWaveNumberThatCannotSettleStopsShortOfTheAnswer(t *testing.T) {
	sea := Sea{Depth: 1}
	const omega = 1e-9
	deep := omega * omega / gravity
	root := omega / math.Sqrt(gravity*sea.Depth)
	got := sea.number(omega)
	if !(got > deep) || math.Abs(got-root) < 1e-3*root {
		t.Errorf("number is %g; the deep start is %g and the root %g", got, deep, root)
	}
}

// TestSwellAloneIsNotTheWindSea
//
//	tests: Sea.wavenumber
//	behaviour: with a swell the wave vector of the swell's peak carries more than without
//	anti-test of: TestSeaWithNoSwellIsTheWindSeaAlone
//	added: 2026-12-10
func TestSwellAloneIsNotTheWindSea(t *testing.T) {
	swelled := Sea{Swell: madeSwell(t, swellToward)}
	k := math.Pow(swelled.Swell.peak(), 2) / gravity
	if !(swelled.wavenumber(0, k) > Sea{}.wavenumber(0, k)) {
		t.Error("a swell added no energy at its own wave vector")
	}
}

// TestSwellSpreadIsNotUniform
//
//	tests: swellSpread
//	behaviour: a swell's energy lies along its direction, not across it
//	anti-test of: TestSwellSpreadSumsToOne
//	added: 2026-12-10
func TestSwellSpreadIsNotUniform(t *testing.T) {
	if !(swellSpread(0) > swellSpread(math.Pi/2)) {
		t.Error("a swell spreads as much across its way as along it")
	}
}

// TestDeepWaterCarriesAsMuchSwell
//
//	tests: Sea.Height
//	behaviour: a swell over water thousands of metres deep keeps its height
//	anti-test of: TestShallowWaterCarriesLessSwell
//	added: 2026-12-10
func TestDeepWaterCarriesAsMuchSwell(t *testing.T) {
	deep := Sea{Swell: madeSwell(t, 0)}
	sea := Sea{Swell: madeSwell(t, 0), Depth: 5000}
	near(t, "the swell's height", sea.Height(), deep.Height(), 0.01*deep.Height())
}

// TestATallerSwellIsSteeper
//
//	tests: Swell.slope
//	behaviour: a swell of twice the height has more slope
//	anti-test of: TestSwellAddsItsOwnSlope
//	added: 2026-12-10
func TestATallerSwellIsSteeper(t *testing.T) {
	tall, err := NewSwell(2*swellMetres, swellSeconds, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !(tall.slope() > madeSwell(t, 0).slope()) {
		t.Error("a taller swell is no steeper")
	}
}

// TestResolvedSlopeAtAnotherSpacingIsNotThePatchSum
//
//	tests: Sea.resolvedSlope
//	behaviour: the integral at a four metre grid is not the sum of a one metre patch
//	anti-test of: TestResolvedSlopeMatchesAPatchSum
//	added: 2026-12-10
func TestResolvedSlopeAtAnotherSpacingIsNotThePatchSum(t *testing.T) {
	patch, err := newPatch(glintSea, 512, 512, 1)
	if err != nil {
		t.Fatal(err)
	}
	along, across := patch.resolved()
	if math.Abs(glintSea.resolvedSlope(4)/(along+across)-1) < 0.02 {
		t.Error("a four metre grid resolves as much as a one metre one")
	}
}
