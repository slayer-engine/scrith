package titan

import (
	"math"
	"testing"
)

// the places and sizes the anti-tests use
const (
	// antiDetail is detail finer than the test chart's samples, metres.
	// Picked: a centimetre, so every depth past the map is made.
	antiDetail = 0.01
	// farApart is how far from the first place the second is, in degrees
	// of longitude: about a kilometre. Picked: far over a centimetre.
	farApart = 0.01
	// otherSeedPlaces is how many places the seed anti-test asks at.
	otherSeedPlaces = 5
	// coarseDetail is detail coarser than the test chart's samples, metres.
	// Picked: ten samples.
	coarseDetail = 1000
)

// roughChart is the chart the anti-tests ask rough ground of.
func roughChart() *chart {
	return &chart{finest: 100, relief: 300, share: 0.6}
}

// TestKindsAreNotEachOthersWord
//
//	tests: kind.String
//	behaviour: measured ground is not called generated, nor the reverse
//	anti-test of: TestKindsSayWhatTheyAre
//	added: 2026-12-10
func TestKindsAreNotEachOthersWord(t *testing.T) {
	if measured.String() == Generated.String() ||
		measured.String() == "generated" || Generated.String() == "measured" {
		t.Errorf("kinds are %q and %q", measured, Generated)
	}
}

// TestADirectionWithNumbersIsAPlace
//
//	tests: vector.point
//	behaviour: a direction made of numbers gives a place and stops nothing
//	anti-test of: TestADirectionThatIsNotAPlaceStopsTheProgram
//	added: 2026-12-10
func TestADirectionWithNumbersIsAPlace(t *testing.T) {
	_ = vector{x: 1, y: 0, z: 0}.point()
}

// TestAMapThatNeverFailsGivesTheGround
//
//	tests: Ground.At
//	behaviour: a map that refuses no reading gives the ground and no error
//	anti-test of: TestAMapThatFailsAtAnyReadingFailsTheGround
//	added: 2026-12-10
func TestAMapThatNeverFailsGivesTheGround(t *testing.T) {
	probe, _ := failing(t, roughChart(), 0, nil)
	if _, err := ground(t, probe, 1).At(spot(t, 12.3, 4.5), 20); err != nil {
		t.Errorf("a map that fails at no reading: %v", err)
	}
}

// TestRoughnessIsReadWhereTheMapKnowsTheRing
//
//	tests: Ground.differs
//	behaviour: round a corner whose ring is known, rough ground differs
//	anti-test of: TestRoughnessIsNoneWhereTheMapKnowsNothingRound
//	added: 2026-12-10
func TestRoughnessIsReadWhereTheMapKnowsTheRing(t *testing.T) {
	at := spot(t, 12.3, 4.5)
	corner := cellCorners(t, at)[1]
	height, _, _ := roughChart().Height(corner)
	differs, _, err := ground(t, roughChart(), 1).differs(vectorOf(corner),
		height, 100)
	if err != nil || differs == 0 {
		t.Errorf("rough ground differs by %v: %v", differs, err)
	}
}

// TestSlopeIsKeptWhereTheUnknownIsFarFromTheRing
//
//	tests: Ground.differs
//	behaviour: an unknown place beside another corner leaves this slope
//	anti-test of: TestSlopeIsTrustedOnlyWhereTheWholeRingIsKnown
//	added: 2026-12-10
func TestSlopeIsKeptWhereTheUnknownIsFarFromTheRing(t *testing.T) {
	at := spot(t, 12.3, 4.5)
	corners := cellCorners(t, at)
	here := vectorOf(corners[1])
	height := slantHeight(corners[1])
	world := ground(t, partial(t, corners[0]), 1)
	_, slope, err := world.differs(here, height, 100)
	if err != nil || slope == (vector{}) {
		t.Errorf("a ring wholly known gave slope %v: %v", slope, err)
	}
}

// TestGroundMadeFromCornersWithSpacingAddsRelief
//
//	tests: Ground.At
//	behaviour: corners with a spacing give made ground its relief
//	anti-test of: TestGroundMadeFromCornersWithNoSpacingAddsNothing
//	added: 2026-12-10
func TestGroundMadeFromCornersWithSpacingAddsRelief(t *testing.T) {
	got, err := ground(t, roughChart(), 1).At(spot(t, 12.3, 4.5), antiDetail)
	if err != nil || got.Made() == 0 {
		t.Errorf("ground made from a spacing: %v m made, %v", got.Made(), err)
	}
}

// TestTheKeptCornersAreKeptBelowTheirLimit
//
//	tests: Ground.read
//	behaviour: below the limit each corner read is kept beside the others
//	anti-test of: TestTheKeptCornersAreClearedWhenTheyReachTheirLimit
//	added: 2026-12-10
func TestTheKeptCornersAreKeptBelowTheirLimit(t *testing.T) {
	world := ground(t, roughChart(), 1)
	place := vectorOf(*spot(t, 12.3, 4.5))
	for name := range uint64(2) {
		if _, err := world.read(place, name+1); err != nil {
			t.Fatal(err)
		}
	}
	if world.cornersHeld() != 2 {
		t.Errorf("the cache holds %d corners, not 2", world.cornersHeld())
	}
}

// TestCoarseGroundIsNotGenerated
//
//	tests: Ground.At
//	behaviour: ground asked no finer than the map is never called generated
//	anti-test of: TestFineGroundIsGeneratedAndSaysSo
//	added: 2026-12-10
func TestCoarseGroundIsNotGenerated(t *testing.T) {
	world := ground(t, roughChart(), 1)
	got, err := world.At(spot(t, 12.3, 4.5), coarseDetail)
	if err != nil || got.Kind() == Generated {
		t.Errorf("coarse ground is %v: %v", got.Kind(), err)
	}
}

// TestTheSameSeedGivesTheSameMeasuredGroundEverywhere
//
//	tests: Ground.At
//	behaviour: two seeds agree at many places where only the map is read
//	anti-test of: TestSeedPicksOnlyTheMadeGround
//	added: 2026-12-10
func TestTheSameSeedGivesTheSameMeasuredGroundEverywhere(t *testing.T) {
	one, other := ground(t, roughChart(), 7), ground(t, roughChart(), 8)
	for place := range otherSeedPlaces {
		at := spot(t, -70.2+float64(place), -33.1)
		a, _ := one.At(at, coarseDetail)
		b, _ := other.At(at, coarseDetail)
		if a.Height() != b.Height() {
			t.Errorf("seeds differ in the map's own ground at place %d",
				place)
		}
	}
}

// TestAGroundAsRoughAsItsMapIsGivenMadeRelief
//
//	tests: Ground.At
//	behaviour: ground asked finer than a rough map is given some made relief
//	anti-test of: TestMadeGroundTakesAfterTheMap
//	added: 2026-12-10
func TestAGroundAsRoughAsItsMapIsGivenMadeRelief(t *testing.T) {
	world := ground(t, &chart{finest: 100, relief: 300, share: 0.9}, 3)
	got, err := world.At(spot(t, 20, 10), antiDetail)
	if err != nil || got.Made() == 0 {
		t.Errorf("rough ground was given %v m made: %v", got.Made(), err)
	}
}

// TestLookingCloserDoesMoveTheGroundBetweenCorners
//
//	tests: Ground.At
//	behaviour: at a place between corners a finer look gives another height
//	anti-test of: TestLookingCloserMovesNothing
//	added: 2026-12-10
func TestLookingCloserDoesMoveTheGroundBetweenCorners(t *testing.T) {
	world := ground(t, roughChart(), 5)
	at := spot(t, 151.2, -33.9)
	coarse, err := world.At(at, coarseDetail)
	if err != nil {
		t.Fatal(err)
	}
	fine, err := world.At(at, antiDetail)
	if err != nil || coarse.Height() == fine.Height() {
		t.Errorf("a finer look left the height at %v: %v", fine.Height(), err)
	}
}

// TestGroundAKilometreApartIsNotLevel
//
//	tests: Ground.At
//	behaviour: two places a kilometre apart differ by far over a millimetre
//	anti-test of: TestNoCracks
//	added: 2026-12-10
func TestGroundAKilometreApartIsNotLevel(t *testing.T) {
	world := ground(t, roughChart(), 9)
	here, _ := world.At(spot(t, 30, 20), inchworm)
	there, _ := world.At(spot(t, 30+farApart, 20), inchworm)
	if math.Abs(here.Height()-there.Height()) < 0.02 {
		t.Errorf("places a kilometre apart are %v m apart in height",
			math.Abs(here.Height()-there.Height()))
	}
}

// TestAnotherGroundAsksTheMapAgain
//
//	tests: Ground.At
//	behaviour: a second ground over the same map asks it for its own corners
//	anti-test of: TestTheMapIsAskedOnce
//	added: 2026-12-10
func TestAnotherGroundAsksTheMapAgain(t *testing.T) {
	from := roughChart()
	at := spot(t, 5, 5)
	if _, err := ground(t, from, 1).At(at, antiDetail); err != nil {
		t.Fatal(err)
	}
	first := from.asked
	if _, err := ground(t, from, 1).At(at, antiDetail); err != nil {
		t.Fatal(err)
	}
	if from.asked != 2*first {
		t.Errorf("the map was asked %d times, then %d", first, from.asked)
	}
}

// TestAGroundWithAMapAndASizeIsTaken
//
//	tests: New, Ground.At
//	behaviour: a map and a size make a ground that gives a place its height
//	anti-test of: TestRefusals
//	added: 2026-12-10
func TestAGroundWithAMapAndASizeIsTaken(t *testing.T) {
	world, err := New(roughChart(), earth, 1)
	if err != nil {
		t.Fatalf("a map and a size: %v", err)
	}
	if _, err := world.At(spot(t, 10, 80), 1); err != nil {
		t.Errorf("a place the map has: %v", err)
	}
}

// TestNoTwoDepthsHaveTheSameEdge
//
//	tests: Ground.edge
//	behaviour: each depth's edge is shorter than the one before
//	anti-test of: TestDepths
//	added: 2026-12-10
func TestNoTwoDepthsHaveTheSameEdge(t *testing.T) {
	world := ground(t, &chart{finest: 100}, 1)
	for depth := range 30 {
		if !(world.edge(depth+1) < world.edge(depth)) {
			t.Fatalf("depth %d is no shorter than depth %d", depth+1, depth)
		}
	}
}

// TestFlatGroundIsNoSteeperAtAnyLag
//
//	tests: Ground.At
//	behaviour: ground made over a flat map has the same height either side
//	anti-test of: TestMadeGroundIsAboutAsSteepAsTheMap
//	added: 2026-12-10
func TestFlatGroundIsNoSteeperAtAnyLag(t *testing.T) {
	world := ground(t, &chart{finest: 100, relief: 0, share: 0.6}, 11)
	for _, lag := range []float64{10, 1, 0.1} {
		aside := lag / earth * 180 / math.Pi
		here, _ := world.At(spot(t, 40, 5), lag)
		there, _ := world.At(spot(t, 40+aside, 5), lag)
		if here.Height() != there.Height() {
			t.Errorf("flat ground rises over %v m", lag)
		}
	}
}

// TestSphereMapFinestWithASpacingIsFinite
//
//	tests: SphereMap.Finest
//	behaviour: where the raster gives a spacing, the map's finest is that
//	anti-test of: TestSphereMapFinestWithoutSpacing
//	added: 2026-12-10
func TestSphereMapFinestWithASpacingIsFinite(t *testing.T) {
	raster := sphereOf(t)
	raster.EXPECT().GroundSpacing(testLatitude).Return(testRow, testRow, nil)
	from, err := NewSphereMap(raster, "key")
	if err != nil {
		t.Fatal(err)
	}
	if got := from.Finest(venera(t)); got != testRow {
		t.Errorf("got %g, want %g", got, testRow)
	}
}

// TestAReliefOfNoughtOrMoreOnALengthIsTaken
//
//	tests: Ground.Relief
//	behaviour: a steepness of nought or more over a longest edge is taken
//	anti-test of: TestReliefRefusals
//	added: 2026-12-10
func TestAReliefOfNoughtOrMoreOnALengthIsTaken(t *testing.T) {
	world := ground(t, roughChart(), 1)
	for _, asked := range [][2]float64{{0, 10}, {0.1, 10}} {
		if err := world.Relief(asked[0], asked[1]); err != nil {
			t.Errorf("relief %v was refused: %v", asked, err)
		}
	}
}
