package medium

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// What the anti-tests of the mutation groups choose, each by its reason.
const (
	// antiMutantsHair is how far short of an edge, or past it, a point is
	// taken: a thousandth of a unit.
	antiMutantsHair = 0.001
	// antiMutantsPast is how many times the width of a shape a point is
	// taken from its middle, to lie clear of it.
	antiMutantsPast = 2
	// antiMutantsJustPast is how far past a cut a point is, as a share of
	// the cut.
	antiMutantsJustPast = 1.01
	// antiMutantsQuarter is a share of a disc's density.
	antiMutantsQuarter = 0.25
	// antiMutantsSeeds is how many seeds a search for a difference takes.
	antiMutantsSeeds = 20
	// antiMutantsSpread is how far a ray is shifted, on every axis, to run
	// clear of a shape.
	antiMutantsSpread = 1000
	// antiMutantsRange is the long range of the capped probe.
	antiMutantsRange = 4096
	// antiMutantsShortRange is the range of the probes of no finest.
	antiMutantsShortRange = 48
	// antiMutantsGasLower is where gas begins in the lower half of a cell
	// of the capped probe, and antiMutantsGasUpper in its upper half.
	antiMutantsGasLower, antiMutantsGasUpper = 1000.9, 1001.1
	// antiMutantsGasMiddle is where gas begins in the middle of the short
	// probe's range.
	antiMutantsGasMiddle = 10
	// antiMutantsPlaneHalf is half the thickness of the slab, and
	// antiMutantsCylinderRadius the radius of the cylinder, the plain
	// shapes are held to.
	antiMutantsPlaneHalf, antiMutantsCylinderRadius = 2, 6
	// antiMutantsRayStart is where the rays of the plain shapes start.
	antiMutantsRayStart = -10
	// antiMutantsRayLength is how far they are asked to run.
	antiMutantsRayLength = 100
	// antiMutantsHeight is how high above a slab's middle a ray runs.
	antiMutantsHeight = 5
	// antiMutantsShortFar is a far end that a ray up to a slab does not
	// reach.
	antiMutantsShortFar = 1
)

// TestADiscHasNothingAHairInsideItsInnerOrPastItsOuterEdge
//
//	tests: Disc.Density
//	behaviour: a disc is nothing a hair inside its inner circle and a hair past its outer one
//	anti-test of: TestADiscIncludesItsInnerAndOuterEdges
//	added: 2026-12-10
func TestADiscHasNothingAHairInsideItsInnerOrPastItsOuterEdge(t *testing.T) {
	disc := mutantsDiscBase(t)
	for _, radius := range []float64{disc.Inner - antiMutantsHair,
		disc.Outer + antiMutantsHair} {
		if got := disc.Density(mutantsDiscOut(radius)); got != nought {
			t.Errorf("at radius %v the disc is %v, want none", radius, got)
		}
	}
}

// TestADiscOfDenseAQuarterIsNotAHalf
//
//	tests: Disc.Density
//	behaviour: a disc of Dense a quarter is a quarter where a disc of Dense a half is a half
//	anti-test of: TestADiscOfDenseAHalfIsAHalf
//	added: 2026-12-10
func TestADiscOfDenseAQuarterIsNotAHalf(t *testing.T) {
	disc := mutantsDiscBase(t)
	disc.Dense = antiMutantsQuarter
	middle := mutantsDiscOut(picked(t, "mutants-disc-middle"))
	if got := disc.Density(middle); got != antiMutantsQuarter {
		t.Errorf("a disc of Dense a quarter is %v, want a quarter", got)
	}
}

// TestAProfileDoesNotReachPastTheOuterEdge
//
//	tests: Disc.Density
//	behaviour: a disc with a profile is nothing a hair past its outer edge, where its last entry would hold
//	anti-test of: TestAProfileEndsAtItsLastEntry
//	added: 2026-12-10
func TestAProfileDoesNotReachPastTheOuterEdge(t *testing.T) {
	disc := mutantsDiscBase(t)
	disc.Profile = []float64{unity, halfway, picked(t,
		"mutants-disc-profile-last")}
	if got := disc.Density(mutantsDiscOut(disc.Outer + antiMutantsHair)); got !=
		nought {
		t.Errorf("past its edge a profiled disc is %v", got)
	}
}

// TestOneRingletAndSixtyReadTheNoiseAtDifferentPlaces
//
//	tests: Disc.Density
//	behaviour: at the same radius a disc of one ringlet and one of the default count differ in density
//	anti-test of: TestRingletsScaleTheNoiseAcrossTheDisc
//	added: 2026-12-10
func TestOneRingletAndSixtyReadTheNoiseAtDifferentPlaces(t *testing.T) {
	one := mutantsDiscBase(t)
	one.Grain, one.Ringlets = unity, unity
	one.Seed = uint64(pickedCount(t, "mutants-disc-ringlets-seed"))
	sixty := mutantsDiscBase(t)
	sixty.Grain = unity
	sixty.Seed = one.Seed
	at := mutantsDiscOut(picked(t, "mutants-disc-ringlet-one-radius"))
	if one.Density(at) == sixty.Density(at) {
		t.Errorf("one ringlet and sixty are both %v at %v", one.Density(at), at)
	}
}

// TestAGrainOfOneThinsTheDiscSomewhereAGrainOfNoneDoesNot
//
//	tests: Disc.Density
//	behaviour: a disc of a whole grain is thinned somewhere along a sweep where a disc of no grain is whole
//	anti-test of: TestGrainPastOneIsOne
//	added: 2026-12-10
func TestAGrainOfOneThinsTheDiscSomewhereAGrainOfNoneDoesNot(t *testing.T) {
	plain := mutantsDiscBase(t)
	grained := plain
	grained.Grain = unity
	grained.Seed = uint64(pickedCount(t, "mutants-disc-grain-seed"))
	span := picked(t, "mutants-disc-sweep-span")
	samples := pickedCount(t, "mutants-disc-sweep-samples")
	thinned := false
	for index := range samples {
		at := maths.V(plain.Inner+span*float64(index)/float64(samples), nought,
			nought)
		if plain.Density(at) != unity {
			t.Fatalf("a disc of no grain is %v at %v", plain.Density(at), at)
		}
		thinned = thinned || grained.Density(at) < unity
	}
	if !thinned {
		t.Error("a disc of a whole grain is not thinned anywhere")
	}
}

// TestNoWallLiesBesideThePillarsBoxAtTheFoot
//
//	tests: Pillars.Density
//	behaviour: a point at the foot but well beside the box the pillars stand in has no wall
//	anti-test of: TestPillarsAreAWallAtTheFoot
//	added: 2026-12-10
func TestNoWallLiesBesideThePillarsBoxAtTheFoot(t *testing.T) {
	pillars := mutantsPillarsStanding(t)
	beside := maths.V(antiMutantsPast*pillars.Width, nought, nought)
	if got := pillars.Density(beside); got != nought {
		t.Errorf("a wall of %v beside the box", got)
	}
}

// TestNothingStandsAboveThePillarsBox
//
//	tests: Pillars.Density
//	behaviour: a point above the top of the box the pillars stand in has no density
//	anti-test of: TestThePillarsBoxIsClosed
//	added: 2026-12-10
func TestNothingStandsAboveThePillarsBox(t *testing.T) {
	pillars := mutantsPillarsStanding(t)
	above := mutantsUp(antiMutantsPast * pillars.Height)
	if got := pillars.Density(above); got != nought {
		t.Errorf("density %v above the box", got)
	}
}

// TestAnotherSeedMakesAnotherColumnTip
//
//	tests: Pillars.Tips
//	behaviour: across seeds the tip of a single column is not always in the same place
//	anti-test of: TestAColumnsTipIsItsNoise
//	added: 2026-12-10
func TestAnotherSeedMakesAnotherColumnTip(t *testing.T) {
	first := mutantsPillarsSingle(t, nought).Tips()[mutantsPillarsFirst]
	for seed := uint64(unity); seed < antiMutantsSeeds; seed++ {
		if mutantsPillarsSingle(t, seed).Tips()[mutantsPillarsFirst] != first {
			return
		}
	}
	t.Errorf("every one of %d seeds has the tip at %v", antiMutantsSeeds, first)
}

// TestAFilamentsOfOneTakesTheWholeColumnWhereItsStreakIsDeep
//
//	tests: Pillars.Density
//	behaviour: where the streak is deepest a Filaments of one leaves less gas than none, which is whole
//	anti-test of: TestANegativeFilamentsIsNone
//	added: 2026-12-10
//
// A Filaments of none leaves the column whole.
func TestAFilamentsOfOneTakesTheWholeColumnWhereItsStreakIsDeep(
	t *testing.T) {
	plain := mutantsPillarsSingle(t, uint64(pickedCount(t,
		"mutants-pillars-filaments-seed")))
	full := plain
	full.Filaments = unity
	for _, row := range readSheet(t, mutantsPillarsStreaks) {
		at := maths.V(cell(t, row, "x"), cell(t, row, "y"), cell(t, row, "z"))
		if got := full.Density(at); !(got < plain.Density(at)) {
			t.Fatalf("at %v a Filaments of one is %v, none %v", at, got,
				plain.Density(at))
		}
	}
}

// TestFilamentsDoNotThinTheWallAtTheFoot
//
//	tests: Pillars.Density
//	behaviour: filaments thin a column and not the wall at the foot, which is the same without them
//	anti-test of: TestFilamentsTakeNoMoreThanTheirShare
//	added: 2026-12-10
func TestFilamentsDoNotThinTheWallAtTheFoot(t *testing.T) {
	plain := mutantsPillarsSingle(t, uint64(pickedCount(t,
		"mutants-pillars-filaments-seed")))
	half := plain
	half.Filaments = halfway
	if half.Density(mutantsOrigin()) != plain.Density(mutantsOrigin()) {
		t.Errorf("filaments thinned the wall: %v against %v",
			half.Density(mutantsOrigin()), plain.Density(mutantsOrigin()))
	}
}

// TestAnotherSeedDoesNotMatchTheLonghandOfTheFirst
//
//	tests: Pillars.Density
//	behaviour: pillars of another seed are not the longhand arithmetic of the first at every probe
//	anti-test of: TestPillarsAreTheLonghandArithmeticBitForBit
//	added: 2026-12-10
func TestAnotherSeedDoesNotMatchTheLonghandOfTheFirst(t *testing.T) {
	literal := pillarsExactNamed(t, pillarsExactFilamented)
	other := literal
	other.Seed++
	at := maths.V(picked(t, "pillars-exact-probe-x"),
		picked(t, "pillars-exact-probe-y"), picked(t, "pillars-exact-probe-z"))
	for _, probe := range []maths.Vec{at, literal.Tips()[mutantsPillarsFirst]} {
		if !pillarsExactSame(other.Density(probe), longhandDensity(literal,
			probe)) {
			return
		}
	}
	t.Error("pillars of another seed match the longhand of the first")
}

// TestALiteralPillarsSeesALaterCount
//
//	tests: Pillars.Prepared
//	behaviour: pillars that were not prepared see a Count changed after them, a prepared value does not
//	anti-test of: TestAPreparedPillarsDoesNotDependOnThickOrFilaments
//	added: 2026-12-10
func TestALiteralPillarsSeesALaterCount(t *testing.T) {
	standing := pillarsExactNamed(t, pillarsExactFilamented)
	later := standing
	later.Count = unity
	if got := len(later.Tips()); got != unity {
		t.Errorf("an unprepared value saw %d tips, want one", got)
	}
}

// TestAPuffOfRadiusOneIsNothingPastItsRadius
//
//	tests: Puff.Density
//	behaviour: a puff of radius one is nothing two units from its middle
//	anti-test of: TestPuffAtItsRadii
//	added: 2026-12-10
func TestAPuffOfRadiusOneIsNothingPastItsRadius(t *testing.T) {
	unit := Puff{Radius: unity, Thick: picked(t, "mutants-puff-thick")}
	if got := unit.Density(mutantsUp(antiMutantsPast)); got != nought {
		t.Errorf("a puff of radius one is %v two units out", got)
	}
}

// TestTheGaussianIsNothingPastTwoAndAHalfWidths
//
//	tests: Jet.Density, Tail.Density
//	behaviour: a hair past two and a half widths the jet and the tail are nothing
//	anti-test of: TestTheGaussianReachesTwoAndAHalfWidths
//	added: 2026-12-10
func TestTheGaussianIsNothingPastTwoAndAHalfWidths(t *testing.T) {
	past := mutantsAlong(antiMutantsJustPast * picked(t,
		"mutants-gaussian-reach"))
	length := picked(t, "mutants-stream-length")
	base := picked(t, "mutants-stream-base")
	if got := (Jet{Length: length, Base: base, Thick: unity}).Density(past); got !=
		nought {
		t.Errorf("the jet past 2.5 widths is %v", got)
	}
	if got := (Tail{Length: length, Base: base, Thick: unity}).Density(
		past); got != nought {
		t.Errorf("the tail past 2.5 widths is %v", got)
	}
}

// TestAKnottedJetIsNotPlainAwayFromItsOrigin
//
//	tests: Jet.Density
//	behaviour: a knotted jet along its axis is not the plain jet's density for some seed, unlike at its origin
//	anti-test of: TestAKnottedJetIsPlainAtItsOrigin
//	added: 2026-12-10
func TestAKnottedJetIsNotPlainAwayFromItsOrigin(t *testing.T) {
	length := picked(t, "mutants-stream-length")
	thick := picked(t, "mutants-knotted-thick")
	along := mutantsUp(halfway * length)
	for seed := range uint64(antiMutantsSeeds) {
		knotted := Jet{Length: length, Base: unity, Thick: thick, Knots: unity,
			Seed: seed}
		plain := knotted
		plain.Knots = nought
		if knotted.Density(along) != plain.Density(along) {
			return
		}
	}
	t.Error("a knotted jet is plain along its axis for every seed")
}

// TestATailOfLengthOneIsNothingPastItsLength
//
//	tests: Tail.Density
//	behaviour: a tail a unit long is nothing two units along
//	anti-test of: TestTailAtItsHeadAndOfLengthOne
//	added: 2026-12-10
func TestATailOfLengthOneIsNothingPastItsLength(t *testing.T) {
	short := Tail{Length: unity, Base: picked(t, "mutants-stream-base"),
		Thick: picked(t, "mutants-stream-thick")}
	if got := short.Density(mutantsUp(antiMutantsPast)); got != nought {
		t.Errorf("a tail a unit long is %v two units along", got)
	}
}

// TestAPointOffTheAxisIsNotAtThePole
//
//	tests: Aurora.Density
//	behaviour: a point on the equator, a quarter turn from the pole's axis, has less glow than one on it
//	anti-test of: TestAPointOnTheAxisIsAtThePole
//	added: 2026-12-10
func TestAPointOffTheAxisIsNotAtThePole(t *testing.T) {
	aurora := mutantsAuroraShell(t)
	middle := halfway * (aurora.Low + aurora.High)
	onAxis := aurora.Density(mutantsAuroraAbove(aurora.Radius + middle))
	equator := aurora.Density(mutantsAlong(aurora.Radius + middle))
	if !(equator < onAxis) {
		t.Errorf("the equator glows %v, the pole %v", equator, onAxis)
	}
}

// TestAnAuroraFarFromItsOvalIsCutOff
//
//	tests: Aurora.Density
//	behaviour: a point on the equator, over three widths off the oval, has none; one a width off glows
//	anti-test of: TestNoOvalIsExactlyAThousandth
//	added: 2026-12-10
func TestAnAuroraFarFromItsOvalIsCutOff(t *testing.T) {
	aurora := mutantsAuroraShell(t)
	up := halfway * (aurora.Low + aurora.High)
	near := auroraAt(aurora.Radius, aurora.Lat-aurora.Width, nought, up)
	far := auroraAt(aurora.Radius, nought, nought, up)
	if got := aurora.Density(near); !(got > nought) {
		t.Errorf("a width off the oval is %v", got)
	}
	if got := aurora.Density(far); got != nought {
		t.Errorf("the equator is %v", got)
	}
}

// TestASlabHasNothingWhereTheRayNeverReachesItsPlanes
//
//	tests: slab
//	behaviour: a ray along above the slab, and one up that stops short of it, have no span in it
//	anti-test of: TestSlabIsBetweenTwoPlanes
//	added: 2026-12-10
func TestASlabHasNothingWhereTheRayNeverReachesItsPlanes(t *testing.T) {
	above := maths.Ray{At: maths.V(nought, antiMutantsHeight, nought),
		Dir: alongX}
	if _, _, ok := slab(antiMutantsPlaneHalf, above, nought,
		antiMutantsRayLength); ok {
		t.Error("a ray above the slab has a span in it")
	}
	short := maths.Ray{At: maths.V(nought, -antiMutantsHeight, nought),
		Dir: alongY}
	if _, _, ok := slab(antiMutantsPlaneHalf, short, nought,
		antiMutantsShortFar); ok {
		t.Error("a ray that stops short of the slab has a span in it")
	}
}

// TestACylinderHasNothingBesideItsWall
//
//	tests: cylinder
//	behaviour: a ray along x two radii off the axis has no span in the cylinder
//	anti-test of: TestCylinderIsInsideARadius
//	added: 2026-12-10
func TestACylinderHasNothingBesideItsWall(t *testing.T) {
	beside := maths.Ray{At: maths.V(antiMutantsRayStart, nought,
		antiMutantsPast*antiMutantsCylinderRadius), Dir: alongX}
	if _, _, ok := cylinder(antiMutantsCylinderRadius, beside, nought,
		antiMutantsRayLength); ok {
		t.Error("a ray beside the cylinder has a span in it")
	}
}

// TestProbedFindsNothingInGasPastItsRangeOfThousands
//
//	tests: probed
//	behaviour: gas that begins past the end of a long range is not found, however fine the cells
//	anti-test of: TestProbedStopsAtTwoThousandAndFortyEight
//	added: 2026-12-10
func TestProbedFindsNothingInGasPastItsRangeOfThousands(t *testing.T) {
	ray := mutantsSpanRayFrom(mutantsSpanOrigin, alongX)
	if _, _, ok := probed(gasFrom{antiMutantsRange + unity}, ray, nought,
		antiMutantsRange, unity); ok {
		t.Error("gas past the end of the range was found")
	}
}

// TestProbedFindsNothingInGasPastItsShortRange
//
//	tests: probed
//	behaviour: with no finest, gas past the end of the short range is not found
//	anti-test of: TestProbedWithNoFinestIsFortyEightCells
//	added: 2026-12-10
func TestProbedFindsNothingInGasPastItsShortRange(t *testing.T) {
	ray := mutantsSpanRayFrom(mutantsSpanOrigin, alongX)
	if _, _, ok := probed(gasFrom{antiMutantsShortRange + unity}, ray, nought,
		antiMutantsShortRange, nought); ok {
		t.Error("gas past the end of the short range was found")
	}
}

// TestProbedEntersLaterForGasThatBeginsInTheLowerHalfOfACell
//
//	tests: probed
//	behaviour: gas that begins in the lower half of a cell has its middle in gas, so the span enters earlier
//	anti-test of: TestProbedKeepsGasThatBeginsInTheUpperHalfOfACell
//	added: 2026-12-10
func TestProbedEntersLaterForGasThatBeginsInTheLowerHalfOfACell(
	t *testing.T) {
	ray := mutantsSpanRayFrom(mutantsSpanOrigin, alongX)
	lower, _, lowerOK := probed(gasFrom{antiMutantsGasLower}, ray, nought,
		antiMutantsRange, unity)
	upper, _, upperOK := probed(gasFrom{antiMutantsGasUpper}, ray, nought,
		antiMutantsRange, unity)
	if !lowerOK || !upperOK || !(lower < upper) {
		t.Errorf("lower-half gas enters at %v (%t), upper-half at %v (%t)",
			lower, lowerOK, upper, upperOK)
	}
}

// TestProbedIsNotTheWholeRangeForGasInsideIt
//
//	tests: probed
//	behaviour: gas that begins inside the range gives a span that starts after the range does
//	anti-test of: TestProbedIsKeptWithinItsRange
//	added: 2026-12-10
func TestProbedIsNotTheWholeRangeForGasInsideIt(t *testing.T) {
	ray := mutantsSpanRayFrom(mutantsSpanOrigin, alongX)
	enter, _, ok := probed(gasFrom{antiMutantsGasMiddle}, ray, nought,
		antiMutantsShortRange, nought)
	if !ok || !(enter > nought) {
		t.Errorf("gas in the middle of the range enters at %v (%t)", enter, ok)
	}
}

// antiMissed is the ray of a row, shifted far on every axis, cut by a shape.
func antiMissed(t *testing.T, spanner mutantsSpanner, row map[string]string) bool {
	t.Helper()
	ray := mutantsSpanRay(t, row)
	ray.At = ray.At.Add(maths.V(antiMutantsSpread, antiMutantsSpread*2,
		antiMutantsSpread*3))
	_, _, ok := spanner(ray, nought, endless)
	return !ok
}

// TestAJetOfHalfItsBaseHasNoSpanForARayFarOffIt
//
//	tests: Jet.Span
//	behaviour: the ray of the jet's row, shifted far off it, has no span
//	anti-test of: TestAJetsSpanIsProbedByHalfItsBase
//	added: 2026-12-10
func TestAJetOfHalfItsBaseHasNoSpanForARayFarOffIt(t *testing.T) {
	row := mutantsSpanRow(t, mutantsSpanShapesFile, "jet-half-base")
	if !antiMissed(t, mutantsSpanJet(t, row).Span, row) {
		t.Error("a ray far off the jet has a span")
	}
}

// TestAJetOfNoBaseHasNoSpanForARayFarOffIt
//
//	tests: Jet.Span
//	behaviour: the ray of the baseless jet's row, shifted far off it, has no span
//	anti-test of: TestAJetOfNoBaseIsProbedByAnEighthOfItsSpread
//	added: 2026-12-10
func TestAJetOfNoBaseHasNoSpanForARayFarOffIt(t *testing.T) {
	row := mutantsSpanRow(t, mutantsSpanShapesFile, "jet-no-base")
	if !antiMissed(t, mutantsSpanJet(t, row).Span, row) {
		t.Error("a ray far off the jet has a span")
	}
}

// TestATailOfNoBaseHasNoSpanForARayFarOffIt
//
//	tests: Tail.Span
//	behaviour: the ray of the baseless tail's row, shifted far off it, has no span
//	anti-test of: TestATailOfNoBaseIsProbedByAnEighthOfItsSpread
//	added: 2026-12-10
func TestATailOfNoBaseHasNoSpanForARayFarOffIt(t *testing.T) {
	row := mutantsSpanRow(t, mutantsSpanShapesFile, "tail-no-base")
	if !antiMissed(t, mutantsSpanTail(t, row).Span, row) {
		t.Error("a ray far off the tail has a span")
	}
}

// TestARayFarOffATailsHeadIsNotInIt
//
//	tests: Tail.Span
//	behaviour: the ray along a tail's head, shifted far off it, has no span
//	anti-test of: TestARayAlongATailsHeadIsInIt
//	added: 2026-12-10
func TestARayFarOffATailsHeadIsNotInIt(t *testing.T) {
	row := mutantsSpanRow(t, mutantsSpanShapesFile, "tail-head")
	if !antiMissed(t, mutantsSpanTail(t, row).Span, row) {
		t.Error("a ray far off the tail's head has a span")
	}
}

// TestADiscHasNoSpanForARayFarOffIt
//
//	tests: Disc.Span
//	behaviour: the ray of the disc's first row, shifted far off it, has no span
//	anti-test of: TestADiscsSpan
//	added: 2026-12-10
func TestADiscHasNoSpanForARayFarOffIt(t *testing.T) {
	row := mutantsSpanRow(t, mutantsSpanDiscFile, "disc-up")
	if !antiMissed(t, mutantsSpanDisc(t).Span, row) {
		t.Error("a ray far off the disc has a span")
	}
}
