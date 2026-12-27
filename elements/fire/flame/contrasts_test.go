package flame

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
)

// recordedChange is how many of a fixture's rows give another density or
// heat once the fire's seed is changed. A row is read as the fixture's own
// test reads it; appearance rows start with a radius, ragged rows with a seed.
func recordedChange(t *testing.T, path string, appearance bool) (rows, changed int) {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		if strings.HasPrefix(scan.Text(), "#") {
			continue
		}
		var first, x, y, z, density, heat float64
		var hot bool
		var at time.Duration
		if n, err := fmt.Sscan(scan.Text(), &first, &hot, &at, &x, &y, &z, &density, &heat); err != nil || n != 8 {
			t.Fatalf("row %d: %v", rows, err)
		}
		spec := campfire
		spec.HotTongues = hot
		spec.Seed = uint64(first) + 1
		if appearance {
			spec = Fire{Radius: first, Height: first * 2.4, Absorption: .8, Hottest: measure.Kelvin(1100), Edge: measure.Kelvin(800), Seed: 8, HotTongues: hot, Intermittency: .2}
		}
		source := body(t, spec).Tick(at).(*Body)
		point := maths.V(x, y, z)
		if math.Abs(source.Density(point)-density) > 1e-10 || math.Abs(source.Heat(point).InKelvin()-heat) > 1e-8 {
			changed++
		}
		rows++
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	return rows, changed
}

// TestAnotherSeedIsAnotherFlame
//
//	tests: Body.Tick, Body.Density
//	behaviour: a flame of seed 8 is not the flame of seed 7 at the same time and points
//	anti-test of: TestAFlameIsTheSameAtATime
//	added: 2026-12-10
func TestAnotherSeedIsAnotherFlame(t *testing.T) {
	other := campfire
	other.Seed = 8
	first := body(t, campfire).Tick(time.Second).(*Body)
	second := body(t, other).Tick(time.Second).(*Body)
	differs := false
	for i := range 50 {
		p := maths.V(0.1*math.Sin(float64(i)), 0.012*float64(i), 0.05)
		differs = differs || first.Density(p) != second.Density(p)
	}
	if !differs {
		t.Error("two seeds gave one flame")
	}
}

// TestAnotherSeedMovesTheRecordedAppearance
//
//	tests: NewBody, Body.Density, Body.Heat
//	behaviour: a fire of another seed gives another density or heat at many of the recorded appearance points
//	anti-test of: TestAuthoredFlameAppearanceAtFixedPoints
//	added: 2026-12-10
func TestAnotherSeedMovesTheRecordedAppearance(t *testing.T) {
	rows, changed := recordedChange(t, "testdata/appearance.txt", true)
	if rows != 120 || changed < rows/10 {
		t.Fatalf("another seed changed %d of %d recorded points", changed, rows)
	}
}

// TestAnotherSeedMovesTheRaggedSamples
//
//	tests: NewBody, Body.Density, Body.Heat
//	behaviour: a fire of the next seed gives another density or heat at some of the recorded rag points
//	anti-test of: TestAuthoredSootRagsAndContinuousBorders
//	added: 2026-12-10
func TestAnotherSeedMovesTheRaggedSamples(t *testing.T) {
	rows, changed := recordedChange(t, "testdata/ragged.txt", false)
	if rows != 15 || changed == 0 {
		t.Fatalf("another seed changed %d of %d recorded rag points", changed, rows)
	}
}

// TestAFlameGlowsLessWhenItsPeakIsCooler
//
//	tests: Body.Shine
//	behaviour: a flame whose hottest is 900 K glows less in its middle than one whose hottest is 1100 K
//	anti-test of: TestAFlameGlowsAtItsOwnTemperature
//	added: 2026-12-10
func TestAFlameGlowsLessWhenItsPeakIsCooler(t *testing.T) {
	cooler := campfire
	cooler.Hottest = measure.Kelvin(900)
	hot := body(t, campfire).Shine().At(low(campfire)).Luminance()
	cool := body(t, cooler).Shine().At(low(campfire)).Luminance()
	if !(cool < hot) {
		t.Errorf("the cooler flame glows %v, the hotter %v", cool, hot)
	}
}

// TestAnotherWidthBreathesAtAnotherTime
//
//	tests: Body.breath, Body.Tick
//	behaviour: a flame four times as wide, asked at the same time as the narrow one, does not breathe as it does
//	anti-test of: TestAFlameBreathesAtItsFrequency
//	added: 2026-12-10
func TestAnotherWidthBreathesAtAnotherTime(t *testing.T) {
	wide := campfire
	wide.Radius *= 4
	narrow, broad := body(t, campfire), body(t, wide)
	differs := false
	for i := range 400 {
		at := time.Duration(i) * 37 * time.Millisecond
		differs = differs || math.Abs(narrow.Tick(at).(*Body).breath()-broad.Tick(at).(*Body).breath()) > 1e-3
	}
	if !differs {
		t.Error("the wide flame breathed with the narrow at the same time")
	}
}

// TestSootIsNotThickerToRed
//
//	tests: Tilt, Body.Tint
//	behaviour: the flame's soot is thinner to red than to green, and to green than to blue, never the other way
//	anti-test of: TestAFlameIsThickerToBlue
//	added: 2026-12-10
func TestSootIsNotThickerToRed(t *testing.T) {
	tint := body(t, campfire).Tint()
	if tint.R >= tint.G || tint.G >= tint.B {
		t.Errorf("the tint is %v, red %v, green %v, blue %v", tint, tint.R, tint.G, tint.B)
	}
}

// riseAt is the speed the gas rises at a height up a flame's axis, one over
// the slope of its travel time.
func riseAt(flame *Body, height float64) float64 {
	const step = 1e-4
	return 2 * step / (flame.travel(height+step) - flame.travel(height-step))
}

// TestAnEddyDoesNotRiseInNoTime
//
//	tests: Body.lifted, Body.Tick
//	behaviour: the noise a height reads is the same at a time and at that time again, moving only as time passes
//	anti-test of: TestTheGasRisesAsMcCaffreyFound
//	added: 2026-12-10
func TestAnEddyDoesNotRiseInNoTime(t *testing.T) {
	flame := body(t, bonfire)
	again := body(t, bonfire).Tick(0).(*Body)
	if flame.lifted(6) != again.lifted(6) {
		t.Errorf("the noise moved by %g with no time", flame.lifted(6)-again.lifted(6))
	}
	later := body(t, bonfire).Tick(time.Second).(*Body)
	if later.lifted(6) == flame.lifted(6) {
		t.Error("a second on, the noise had not moved")
	}
}

// TestGasSpeedsDifferWellInsideTheirRegions
//
//	tests: Body.travel
//	behaviour: gas speeds differ by over a fiftieth well inside the continuous flame, the tongues and the plume
//	anti-test of: TestTheRegionsMeet
//	added: 2026-12-10
func TestGasSpeedsDifferWellInsideTheirRegions(t *testing.T) {
	flame := body(t, bonfire)
	scale := bonfire.Height / plumeFrom
	speeds := []float64{riseAt(flame, 0.04*scale), riseAt(flame, 0.12*scale), riseAt(flame, 0.40*scale)}
	for i := range speeds {
		for j := i + 1; j < len(speeds); j++ {
			if math.Abs(speeds[i]-speeds[j]) <= 0.02*speeds[i] {
				t.Errorf("regions %d and %d rise at %g and %g m/s", i, j, speeds[i], speeds[j])
			}
		}
	}
}

// TestAPaletteOfAnotherExposureIsNotTheSpectrum
//
//	tests: compositionGlowing, composition.spectrum
//	behaviour: a palette made at twice the exposure is not the prescribed spectrum at the one asked, at 1400 K
//	anti-test of: TestCompositionPaletteTracksThePrescribedSpectrumAcrossItsRange
//	added: 2026-12-10
func TestAPaletteOfAnotherExposureIsNotTheSpectrum(t *testing.T) {
	spec := lineSpec()
	spec.Continuum = .4
	profile, err := NewComposition(spec)
	if err != nil {
		t.Fatal(err)
	}
	const exposure = 1e-5
	right := compositionGlowing(profile, 900, 1900, exposure).At(measure.Kelvin(1400))
	doubled := compositionGlowing(profile, 900, 1900, 2*exposure).At(measure.Kelvin(1400))
	if doubled == right || math.Abs(doubled.R-right.R) <= .005*right.R {
		t.Errorf("a doubled exposure gave %v, the right one %v", doubled, right)
	}
}

// TestAnotherFieldsShineDoesNotNameThisField
//
//	tests: Field.Shine, fieldShine.Flames
//	behaviour: the glow of one field does not name another field made from the same patch
//	anti-test of: TestAFieldsShineNamesItsField
//	added: 2026-12-10
func TestAnotherFieldsShineDoesNotNameThisField(t *testing.T) {
	first, err := NewField([]Ignition{{Fire: campfire}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewField([]Ignition{{Fire: campfire}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	named := first.Shine().(interface{ Flames() *Field })
	if named.Flames() == second {
		t.Error("a glow named a field it was not made from")
	}
}

// TestAFireballOfAnotherRadiusHasAnotherFinestEddy
//
//	tests: NewFireball, Fireball.Finest
//	behaviour: a ball of radius 20 has its finest eddy 20 / 48 across, not the 10 / 48 of a ball of radius 10
//	anti-test of: TestAFireballsFinestEddyIsItsRadiusOverTheEddiesAndOctaves
//	added: 2026-12-10
func TestAFireballOfAnotherRadiusHasAnotherFinestEddy(t *testing.T) {
	ball, err := NewFireball(Thermal{Radius: 20, Height: 60, Hottest: measure.Kelvin(1800),
		Air: measure.Kelvin(290), Soot: 0.5, Seed: 11}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := ball.Finest(); math.Abs(got-20.0/48) > 1e-12 || math.Abs(got-10.0/48) < 1e-6 {
		t.Errorf("Finest=%v, want %v", got, 20.0/48)
	}
}

// TestAFireballIsDarkerBeforeItIsLetGo
//
//	tests: Fireball.Shine, Fireball.Tick
//	behaviour: the glow at the heart of a ball let go at 5 s is dimmer at 2 s than at 5 s
//	anti-test of: TestAFireballsTintAndShine
//	added: 2026-12-10
func TestAFireballIsDarkerBeforeItIsLetGo(t *testing.T) {
	ball, err := NewFireball(Thermal{Radius: 10, Height: 30, Hottest: measure.Kelvin(1800),
		Air: measure.Kelvin(290), Soot: 0.5, Seed: 1, Start: 5 * time.Second}, 1)
	if err != nil {
		t.Fatal(err)
	}
	heart := maths.V(0, ball.centre(), 0)
	before := thermalAt(ball, 2).Shine().At(heart).Luminance()
	during := thermalAt(ball, 5).Shine().At(heart).Luminance()
	if !(before < during) {
		t.Errorf("the heart glows %v before it is let go and %v when it is", before, during)
	}
}

// TestACoolerFireballGlowsLess
//
//	tests: Fireball.Shine
//	behaviour: the heart of a ball let go at 1000 K glows less than the heart of one let go at 1800 K
//	anti-test of: TestAFireballGlowsByItsHeat
//	added: 2026-12-10
func TestACoolerFireballGlowsLess(t *testing.T) {
	cool, err := NewFireball(Thermal{Radius: 10, Height: 30, Hottest: measure.Kelvin(1000),
		Air: measure.Kelvin(290), Soot: 0.5, Stem: 0.3, Seed: 11}, 1)
	if err != nil {
		t.Fatal(err)
	}
	heart := maths.V(0, 30, 0)
	hot := thermalAt(aFireball(t), 0).Shine().At(heart).Luminance()
	if got := thermalAt(cool, 0).Shine().At(heart).Luminance(); !(got < hot) {
		t.Errorf("the cooler heart glows %v, the hotter %v", got, hot)
	}
}

// TestAFieldGivesNoLightWhereItHasNoSoot
//
//	tests: Field.Shine, Field.Density
//	behaviour: a point far outside every patch has no density and no light, though a point in the flame has both
//	anti-test of: TestUnitDensityStillEmitsItsSourceFunction
//	added: 2026-12-10
func TestAFieldGivesNoLightWhereItHasNoSoot(t *testing.T) {
	field, err := NewField([]Ignition{{Fire: campfire}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	inside, outside := maths.V(0, .05, 0), maths.V(5, .05, 0)
	if !(field.Density(inside) > 0) || field.Shine().At(inside) == (maths.Light{}) {
		t.Fatal("the flame has no soot or light inside")
	}
	if field.Density(outside) != 0 || field.Shine().At(outside) != (maths.Light{}) {
		t.Error("light or soot where there is none")
	}
}

// TestAFadeBeginsBelowItsPlateau
//
//	tests: Field.Tick, Field.Density
//	behaviour: a patch has no opacity at the start of its fade and less than the plateau's part-way through it
//	anti-test of: TestFadePlateauPreservesUnitOpacityAndEmission
//	added: 2026-12-10
func TestAFadeBeginsBelowItsPlateau(t *testing.T) {
	field, err := NewField([]Ignition{{Fire: campfire, Duration: 4 * time.Second, Fade: 500 * time.Millisecond}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	point := maths.V(0, .05, 0)
	part := 250 * time.Millisecond
	reference := body(t, campfire).Tick(part).(*Body).Density(point)
	if !(reference > 0) {
		t.Fatal("the fade reference misses its source")
	}
	if got := field.Tick(0).(*Field).Density(point); got != 0 {
		t.Errorf("the fade begins at an opacity of %g", got)
	}
	if got := field.Tick(part).(*Field).Density(point); !(got > 0 && got < reference) {
		t.Errorf("part-way through its fade the opacity is %g, the plateau's %g", got, reference)
	}
}

// TestAFieldMadeFromAChangedSliceIsChanged
//
//	tests: NewField, Field.Density
//	behaviour: a field made from cells whose fire has no absorption has no soot where the first field had it
//	anti-test of: TestFuelFieldDoesNotRetainMutablePlacementSlices
//	added: 2026-12-10
func TestAFieldMadeFromAChangedSliceIsChanged(t *testing.T) {
	cells := patchFixture()
	first, err := NewField(cells, 1)
	if err != nil {
		t.Fatal(err)
	}
	cells[0].Fire.Absorption = 0
	second, err := NewField(cells, 1)
	if err != nil {
		t.Fatal(err)
	}
	p := cells[0].At.Add(maths.V(0, 0.2, 0))
	if !(first.Density(p) > 0) || second.Density(p) != 0 {
		t.Errorf("the fields hold %v and %v where one patch lost its soot", first.Density(p), second.Density(p))
	}
}

// TestAFieldAtAnotherTimeGlowsAnother
//
//	tests: Field.Tick, Field.Shine
//	behaviour: a field ticked 137 ms on gives, at some point, light unlike the light of its first time
//	anti-test of: TestFuelFieldTimeAndSourceLightStayTogether
//	added: 2026-12-10
func TestAFieldAtAnotherTimeGlowsAnother(t *testing.T) {
	field, err := NewField(patchFixture(), 1)
	if err != nil {
		t.Fatal(err)
	}
	later := field.Shine().Tick(137 * time.Millisecond)
	differs := false
	for i := range 20 {
		p := patchFixture()[0].At.Add(maths.V(0, 0.04+float64(i)*0.05, 0))
		differs = differs || field.Shine().At(p) != later.At(p)
	}
	if !differs {
		t.Error("the glow was the same 137 ms on")
	}
}

// TestASinglePatchIsNotTheSumOfTwo
//
//	tests: NewField, Field.Density
//	behaviour: a field of two patches has more density than a field of the first alone where both have soot
//	anti-test of: TestFuelFieldPreservesAdditiveTransportAcrossSeededSamples
//	added: 2026-12-10
func TestASinglePatchIsNotTheSumOfTwo(t *testing.T) {
	fire := patchFixture()[0].Fire
	other := fire
	other.Hottest = measure.Kelvin(1300)
	alone, err := NewField([]Ignition{{Fire: fire}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	both, err := NewField([]Ignition{{Fire: fire}, {Fire: other}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	p := maths.V(0, 0.2, 0)
	if !(alone.Density(p) > 0) || !(both.Density(p) > alone.Density(p)) {
		t.Errorf("one patch holds %v, two hold %v", alone.Density(p), both.Density(p))
	}
}

// TestPatchesOfOneWindowShareOneAge
//
//	tests: Field.Tick, Field.Pieces, Body.Samples
//	behaviour: two patches that start together and last as long have the same age when ticked
//	anti-test of: TestAFieldKeepsIndependentIgnitionAgesAndLifetimes
//	added: 2026-12-10
func TestPatchesOfOneWindowShareOneAge(t *testing.T) {
	fire := Fire{Radius: 1, Height: 3, Absorption: 1, Hottest: measure.Kelvin(1800), Edge: measure.Kelvin(900), Seed: 5}
	field, err := NewField([]Ignition{
		{At: maths.V(0, 0, 0), Fire: fire, Start: time.Second, Duration: 2 * time.Second},
		{At: maths.V(5, 0, 0), Fire: fire, Start: time.Second, Duration: 2 * time.Second},
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	pieces := field.Tick(2500 * time.Millisecond).(*Field).Pieces()
	if len(pieces) != 2 {
		t.Fatalf("%d patches burn", len(pieces))
	}
	_, first, _, _ := pieces[0].Body.Samples()
	_, second, _, _ := pieces[1].Body.Samples()
	if first != 1500*time.Millisecond || second != first {
		t.Errorf("the ages are %v and %v", first, second)
	}
}

// TestSamplesAtOtherIndicesAreOtherColours
//
//	tests: Body.Samples
//	behaviour: the first and last of the 256 samples differ, and a middle one is not another index's spectrum
//	anti-test of: TestExportedCompositionSamplesFollowTheirTemperatureCoordinates
//	added: 2026-12-10
func TestSamplesAtOtherIndicesAreOtherColours(t *testing.T) {
	spec := lineSpec()
	spec.Continuum = .4
	profile, err := NewComposition(spec)
	if err != nil {
		t.Fatal(err)
	}
	fire := campfire
	fire.Composition = profile
	fire.Hottest = profile.spec.Reference
	description, _, _, samples := body(t, fire).Samples()
	if samples[0] == samples[255] {
		t.Error("the coolest and hottest samples are one colour")
	}
	cold, hot := description.Edge.InKelvin(), description.Hottest.InKelvin()
	fraction := 200.0 / 255
	other := body(t, fire).glows.at(measure.Kelvin(cold*(1-fraction) + hot*fraction))
	if samples[127] == other {
		t.Error("sample 127 is the colour at index 200's temperature")
	}
}

// TestAPlacementAtUnitScaleKeepsItsPower
//
//	tests: Source.Placed
//	behaviour: a source placed at scale one moves but keeps its width and its power
//	anti-test of: TestPlacedSourceKeepsCellPowerPerEmittingVolume
//	added: 2026-12-10
func TestAPlacementAtUnitScaleKeepsItsPower(t *testing.T) {
	cell := Source{At: maths.V(1, 2, 3), Across: 2, Strength: maths.RGB(3, 4, 5)}
	got := cell.Placed(maths.Subspace{Origin: maths.V(10, 20, 30), Scale: 1})
	if got.At != maths.V(11, 22, 33) || got.Across != 2 || got.Strength != cell.Strength {
		t.Errorf("placed at scale one: %+v", got)
	}
}

// TestAnUnlitFieldKeepsNoSource
//
//	tests: Field.Sources
//	behaviour: a field whose one patch starts at a second gives no source in one cell at its first time
//	anti-test of: TestSingleCellFieldSamplingKeepsAnOccupiedSource
//	added: 2026-12-10
func TestAnUnlitFieldKeepsNoSource(t *testing.T) {
	field, err := NewField([]Ignition{{Fire: campfire, Start: time.Second}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := field.Sources(1); len(got) != 0 {
		t.Errorf("an unlit field gave %d sources", len(got))
	}
}

// TestAFireballsRadiusIsNotLinearInTime
//
//	tests: Fireball.radius
//	behaviour: twice as long gives less than twice the growth of the radius itself
//	anti-test of: TestAFireballGrowsAsTheRootOfTime
//	added: 2026-12-10
func TestAFireballsRadiusIsNotLinearInTime(t *testing.T) {
	ball := aFireball(t)
	r0 := 10.0
	once := thermalAt(ball, 3).radius() - r0
	twice := thermalAt(ball, 6).radius() - r0
	if !(twice < 1.9*once) {
		t.Errorf("the radius grew %v in 3 s and %v in 6 s", once, twice)
	}
}

// TestAFireballTurnsTwiceAsFarAtFourTimesItsSize
//
//	tests: Fireball.turned
//	behaviour: at four times its radius it has turned twice what it had at twice its radius
//	anti-test of: TestAFireballTurnsAboutItsRingAsItGrows
//	added: 2026-12-10
//
// The turn is 4 ln 4 times 3 over the root of two.
func TestAFireballTurnsTwiceAsFarAtFourTimesItsSize(t *testing.T) {
	ball := aFireball(t)
	k := thermalAt(ball, 1).radius()*thermalAt(ball, 1).radius() - 100
	want := 3 * 4 / math.Sqrt2 * math.Log(4)
	got := thermalAt(ball, 1500/k).turned()
	if !thermalNear(got, want, 1e-6) || thermalNear(got, 5.881549, 1e-3) {
		t.Errorf("at four times its size it has turned %v radians, want %v", got, want)
	}
}

// TestAFireballHasSootAtItsHeartOnceLetGo
//
//	tests: Fireball.Density
//	behaviour: the heart of a fireball holds soot when it is let go and three seconds on
//	anti-test of: TestAFireballsSootStaysInItsBox
//	added: 2026-12-10
func TestAFireballHasSootAtItsHeartOnceLetGo(t *testing.T) {
	ball := aFireball(t)
	for _, seconds := range []float64{0, 3} {
		now := thermalAt(ball, seconds)
		if got := now.Density(maths.V(0, now.centre(), 0)); !(got > 0) {
			t.Errorf("at %v s its heart holds %v", seconds, got)
		}
	}
}

// TestAFireballLetGoAtOnceIsNotTheOneLetGoLater
//
//	tests: NewFireball, Fireball.Tick, Fireball.radius
//	behaviour: a fireball let go at 5 s and seen at 7 s is smaller than the one let go at once and seen at 7 s
//	anti-test of: TestAFireballsStartOnlyMovesItsClock
//	added: 2026-12-10
func TestAFireballLetGoAtOnceIsNotTheOneLetGoLater(t *testing.T) {
	early := aFireball(t)
	thermal := early.thermal
	thermal.Start = 5 * time.Second
	late, err := NewFireball(thermal, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got, other := thermalAt(late, 7).radius(), thermalAt(early, 7).radius(); !(got < other) {
		t.Errorf("seen at 7 s, the late one is %v m and the early one %v m", got, other)
	}
}

// TestAScheduledPatchNeverReturnsOnceItsWindowEnds
//
//	tests: NewField, Field.Tick
//	behaviour: a patch of two seconds from nought is gone at 2 s and after, where one with no duration burns on
//	anti-test of: TestLegacyAndScheduledFieldsKeepTheirDistinctBurnWindows
//	added: 2026-12-10
//
// The patch is gone at 2 s, 3 s, 10 s and an hour; the one with no duration
// still burns at an hour.
func TestAScheduledPatchNeverReturnsOnceItsWindowEnds(t *testing.T) {
	scheduled, err := NewField([]Ignition{{Fire: campfire, Duration: 2 * time.Second}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := NewField([]Ignition{{Fire: campfire}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []time.Duration{2 * time.Second, 3 * time.Second, 10 * time.Second, time.Hour} {
		if got := len(scheduled.Tick(at).(*Field).Pieces()); got != 0 {
			t.Errorf("at %v the scheduled patch still burns: %d pieces", at, got)
		}
	}
	if got := len(legacy.Tick(time.Hour).(*Field).Pieces()); got != 1 {
		t.Errorf("a patch with no duration has %d pieces at an hour", got)
	}
}

// TestTheHeatFallsAboveTheContinuousFlame
//
//	tests: Body.Heat
//	behaviour: up its axis at 0.8 and 0.95 of its height the heat is well below the hottest of the continuous flame
//	anti-test of: TestTheContinuousFlameHoldsItsHeat
//	added: 2026-12-10
func TestTheHeatFallsAboveTheContinuousFlame(t *testing.T) {
	fire := campfire
	fire.Seed = 11
	hot := fire.Hottest.InKelvin()
	for _, up := range []float64{0.8, 0.95} {
		if got := axisHeat(t, fire, up); !(got < hot-3) {
			t.Errorf("%g of the way up, %g K, not below the hottest %g", up, got, hot)
		}
	}
}
