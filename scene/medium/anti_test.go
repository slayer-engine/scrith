package medium

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// What the anti-tests choose, each by its reason.
const (
	// antiSweepSteps is how many points a sweep takes along an axis, for the
	// tests that look for a difference anywhere in a region: enough lattice
	// cells to meet a patch edge.
	antiSweepSteps = 15
	// antiSweepStep is the step between them: one that does not land on the
	// lattice.
	antiSweepStep = 7
	// antiFar is a distance far past the top of any medium chosen here.
	antiFar = 100
	// antiFoot is a height a thousandth of the height of a plume.
	antiFoot = 0.001
	// antiNear is a place a tenth short of the edge of a unit puff.
	antiNear = 0.9
	// antiAcross is how far beside its axis a point is taken.
	antiAcross = 0.25
)

// TestAGroveThatDoesNotFadeIsNotTapered
//
//	tests: Grove.Density
//	behaviour: a grove that does not fade is as dense short of a canopy's edge as at its centre
//	anti-test of: TestGroveTaperUsesTheOuterThirtyPercentOnly
//	added: 2026-12-10
//
// The rim is read short of the canopy's edge.
func TestAGroveThatDoesNotFadeIsNotTapered(t *testing.T) {
	weather := aGrove00Weather(t, "standard")
	tree := aGrove00Tree(t, "wide")
	grove, err := NewGrove(weather, []Canopy{tree}, flatGround)
	if err != nil {
		t.Fatal(err)
	}
	height := picked(t, "a-grove-00-domain-contracts-taper-height")
	centre := grove.Density(maths.V(tree.At.X, height, tree.At.Z))
	if !(centre > nought) {
		t.Fatalf("no mist at the centre: %g", centre)
	}
	for _, row := range readSheet(t, aGrove00TaperFile) {
		share := cell(t, row, "radius")
		if share >= unity {
			continue
		}
		at := maths.V(tree.At.X+tree.Radius*share, height, tree.At.Z)
		if got := grove.Density(at); got != centre {
			t.Errorf("radius %g: density %g, want the centre's %g", share,
				got, centre)
		}
	}
}

// antiPatchGrove is a grove of half coverage over one broad canopy, of a
// seed: the patches it is clouded in depend on the seed.
func antiPatchGrove(t *testing.T, seed uint64) *Grove {
	t.Helper()
	weather := aGrove00Weather(t, "standard")
	weather.Coverage = halfway
	weather.Seed = seed
	grove, err := NewGrove(weather, []Canopy{aGrove00Tree(t, "broad")},
		flatGround)
	if err != nil {
		t.Fatal(err)
	}
	return grove
}

// TestAnotherSeedMakesAnotherPatchPattern
//
//	tests: Grove.Density
//	behaviour: at half coverage two seeds do not give the same mist, as coverage nought and one do
//	anti-test of: TestGroveCoverageEndpointsIgnoreEvenStrongNoisePeaks
//	added: 2026-12-10
//
// Coverage nought and one give the same mist everywhere under any seed.
func TestAnotherSeedMakesAnotherPatchPattern(t *testing.T) {
	first, second := antiPatchGrove(t, unity), antiPatchGrove(t, double)
	height := picked(t, "a-grove-00-domain-contracts-taper-height")
	for x := range antiSweepSteps {
		for z := range antiSweepSteps {
			at := maths.V(float64(x*antiSweepStep), height,
				float64(z*antiSweepStep))
			if first.Density(at) != second.Density(at) {
				return
			}
		}
	}
	t.Error("two seeds gave the same mist at every place")
}

// TestARayPastTheTopOfTheAirDoesNotCrossIt
//
//	tests: Air.Span
//	behaviour: a ray far beyond the top of the air does not cross it, as a ray through the middle does
//	anti-test of: TestAir
//	added: 2026-12-10
func TestARayPastTheTopOfTheAirDoesNotCrossIt(t *testing.T) {
	air := Air{Radius: unity, Height: halfway, Thick: unity}
	far := math.Inf(unity)
	past := maths.Ray{At: maths.V(antiFar, nought, -unity),
		Dir: maths.V(nought, nought, unity)}
	if _, _, crossed := air.Span(past, nought, far); crossed {
		t.Error("a ray far past the top of the air crossed it")
	}
	through := maths.Ray{At: maths.V(nought, nought, -double*double),
		Dir: maths.V(nought, nought, unity)}
	if _, _, crossed := air.Span(through, nought, far); !crossed {
		t.Error("a ray through the middle of the air did not cross it")
	}
}

// TestABiggerPuffIsThickerAtTheSamePoint
//
//	tests: Puff.Density
//	behaviour: near the edge of a small puff a bigger puff is thicker, though their middles are as thick
//	anti-test of: TestPuff
//	added: 2026-12-10
func TestABiggerPuffIsThickerAtTheSamePoint(t *testing.T) {
	small := Puff{Radius: unity, Thick: unity}
	big := Puff{Radius: double, Thick: unity}
	near := maths.V(antiNear, nought, nought)
	if !(big.Density(near) > small.Density(near)) {
		t.Errorf("big %g not thicker than small %g near the small edge",
			big.Density(near), small.Density(near))
	}
	middle := maths.V(nought, nought, nought)
	if big.Density(middle) != small.Density(middle) {
		t.Error("the middles of the two puffs differ")
	}
}

// TestAWispyOfNoAmountIsItsPlainMedium
//
//	tests: Wispy.Density
//	behaviour: a wispy medium of no amount is the medium it wraps; one of an amount is thinner somewhere
//	anti-test of: TestWispy
//	added: 2026-12-10
func TestAWispyOfNoAmountIsItsPlainMedium(t *testing.T) {
	puff := Puff{Radius: double * double, Thick: unity}
	plain := Wispy{Of: puff, Seed: unity, Scale: unity}
	ragged := Wispy{Of: puff, Seed: unity, Scale: unity, Amount: unity}
	thinner := false
	for step := range antiSweepSteps {
		at := maths.V(float64(step)/double/double, halfway, nought)
		if plain.Density(at) != puff.Density(at) {
			t.Errorf("no amount changed the density at %v", at)
		}
		thinner = thinner || ragged.Density(at) < puff.Density(at)
	}
	if !thinner {
		t.Error("an amount of one thinned nowhere")
	}
}

// TestADeeperGiantIsThinnerAtTheSameDepth
//
//	tests: Giant.Density
//	behaviour: half a unit below the radius a giant with a half-unit ramp is thick, one with a unit ramp not
//	anti-test of: TestGiant
//	added: 2026-12-10
func TestADeeperGiantIsThinnerAtTheSameDepth(t *testing.T) {
	shallow := Giant{Radius: unity, Depth: halfway, Thick: unity}
	deep := Giant{Radius: unity, Depth: unity, Thick: unity}
	at := maths.V(halfway, nought, nought)
	if shallow.Density(at) != unity {
		t.Errorf("a shallow giant is %g at its full depth", shallow.Density(at))
	}
	if !(deep.Density(at) < shallow.Density(at)) {
		t.Errorf("a deep giant is %g, not thinner", deep.Density(at))
	}
}

// TestATailThatDoesNotCurveDoesNotBend
//
//	tests: Tail.Density
//	behaviour: a tail with no curve is the same either side of its axis; a curved one is thicker on one side
//	anti-test of: TestTailStreamsAndBends
//	added: 2026-12-10
func TestATailThatDoesNotCurveDoesNotBend(t *testing.T) {
	straight := Tail{Length: double * double * double, Base: unity,
		Spread: halfway / double, Thick: unity}
	bent := straight
	bent.Curve = unity
	at := maths.V(halfway, double*double, nought)
	opposite := maths.V(-halfway, double*double, nought)
	if straight.Density(at) != straight.Density(opposite) {
		t.Error("a straight tail is not the same either side of its axis")
	}
	if !(bent.Density(at) > bent.Density(opposite)) {
		t.Error("a curved tail is not thicker on the side it bends toward")
	}
}

// TestARayAboveADiscDoesNotCrossIt
//
//	tests: Disc.Span
//	behaviour: a level ray above a disc's faces does not cross it; one level with the disc crosses its ring
//	anti-test of: TestDisc
//	added: 2026-12-10
func TestARayAboveADiscDoesNotCrossIt(t *testing.T) {
	disc := Disc{Inner: unity, Outer: double, Thick: halfway / double}
	far := math.Inf(unity)
	along := maths.V(unity, nought, nought)
	above := maths.Ray{At: maths.V(-antiAcross, unity, nought), Dir: along}
	if _, _, crossed := disc.Span(above, nought, far); crossed {
		t.Error("a ray above the disc crossed it")
	}
	level := maths.Ray{At: maths.V(-antiAcross, nought, nought), Dir: along}
	if _, _, crossed := disc.Span(level, nought, far); !crossed {
		t.Error("a ray level with the disc did not cross it")
	}
}

// TestADiscOfNoGrainIsNotThinned
//
//	tests: Disc.Density
//	behaviour: a disc of no grain is the same under any seed, as one of grain one is thinned by ringlets
//	anti-test of: TestRinglets
//	added: 2026-12-10
func TestADiscOfNoGrainIsNotThinned(t *testing.T) {
	smooth := Disc{Inner: unity, Outer: double, Thick: unity, Seed: unity}
	other := smooth
	other.Seed = double
	grained := smooth
	grained.Grain = unity
	at := maths.V(unity+halfway/double, nought, nought)
	if smooth.Density(at) != other.Density(at) {
		t.Error("the seed changed a disc of no grain")
	}
	if !(grained.Density(at) < smooth.Density(at)) {
		t.Error("a grain of one did not thin the disc")
	}
}

// TestAPlumeOffItsAxisIsThinnerThanOnIt
//
//	tests: Plume.Density
//	behaviour: a little above its foot a plume is thinner off its axis than on it
//	anti-test of: TestSmallPlumesAreThickOnTheAxis
//	added: 2026-12-10
func TestAPlumeOffItsAxisIsThinnerThanOnIt(t *testing.T) {
	plume := Plume{Height: unity, Width: unity, Thick: unity}
	on := maths.V(nought, antiFoot, nought)
	off := maths.V(antiAcross, antiFoot, nought)
	if !(plume.Density(off) < plume.Density(on)) {
		t.Errorf("off the axis %g is not thinner than on it %g",
			plume.Density(off), plume.Density(on))
	}
}
