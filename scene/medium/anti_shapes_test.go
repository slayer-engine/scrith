package medium

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// What the shape anti-tests choose, each by its reason.
const (
	// antiShapeDouble is how many times a length or width is taken to make
	// the same shape bigger.
	antiShapeDouble = 2
	// antiShapePast is how many times the reach of a shape a place is
	// taken, to lie clear of it.
	antiShapePast = 2
	// antiShapeCells is how many shock cells the afterburner has.
	antiShapeCells = 5
	// antiShapeStations is how many stations along a jet are looked at.
	antiShapeStations = 6
	// antiShapeStationStep is the distance between them, as a share of the
	// jet's length.
	antiShapeStationStep = 0.1
	// antiShapeFar is a distance far past anything a shape here reaches.
	antiShapeFar = 1000
	// antiShapeAfterburnerLength is the length of the afterburner the test
	// of its one-sided bounds holds, and antiShapeAfterburnerPast a height
	// past it.
	antiShapeAfterburnerLength = 10
	antiShapeAfterburnerPast   = 15
)

// TestALongerAfterburnerReachesFurtherOnOneSideOnly
//
//	tests: Afterburner.Bounds
//	behaviour: an afterburner of twice the length has bounds twice as high; the shorter is empty past it
//	anti-test of: TestAfterburnerCellsAndOneSidedBounds
//	added: 2026-12-10
//
// The longer afterburner keeps the same floor.
func TestALongerAfterburnerReachesFurtherOnOneSideOnly(t *testing.T) {
	short := Afterburner{Length: antiShapeAfterburnerLength, RadiusX: halfway,
		RadiusZ: halfway, Cells: antiShapeCells, Core: true}
	long := short
	long.Length = antiShapeDouble * short.Length
	if !(long.Bounds().Max.Y > short.Bounds().Max.Y) ||
		long.Bounds().Min.Y != short.Bounds().Min.Y {
		t.Errorf("bounds %v and %v of two lengths", short.Bounds(),
			long.Bounds())
	}
	past := maths.V(nought, antiShapeAfterburnerPast, nought)
	if got := short.Density(past); got != nought {
		t.Errorf("a short afterburner has %v past its length", got)
	}
}

// TestAnAuroraOfNoCurtainsIsEvenAlongItsOval
//
//	tests: Aurora.Density
//	behaviour: an aurora with no curtains glows the same all along its oval
//	anti-test of: TestAuroraIsAnOvalRoundEachPole
//	added: 2026-12-10
func TestAnAuroraOfNoCurtainsIsEvenAlongItsOval(t *testing.T) {
	aurora := auroraTested(t)
	aurora.Curtains = nought
	pole := picked(t, "aurora-latitude-degrees") * maths.Degree
	up := picked(t, "aurora-bottom-up")
	turn, step := picked(t, "aurora-turn"), picked(t, "aurora-step")
	first := aurora.Density(auroraAt(aurora.Radius, pole, nought, up))
	for longitude := step; longitude < turn; longitude += step {
		got := aurora.Density(auroraAt(aurora.Radius, pole, longitude, up))
		if math.Abs(got-first) > antiCloudsTolerance {
			t.Fatalf("with no curtains %v at %v, %v at the start", got,
				longitude, first)
		}
	}
}

// TestAWiderPlumeHasAWiderBoxAndStillNoLeak
//
//	tests: Plume.Bounds
//	behaviour: a plume of twice the width has a wider box that holds all its gas
//	anti-test of: TestPlumeBoundsReachItsSkirt
//	added: 2026-12-10
func TestAWiderPlumeHasAWiderBoxAndStillNoLeak(t *testing.T) {
	narrow := Plume{Height: picked(t, "bounds-contract-plume-height"),
		Width: picked(t, "bounds-contract-plume-width"), Thick: unity}
	wide := narrow
	wide.Width = antiShapeDouble * narrow.Width
	if !(wide.Bounds().Max.X > narrow.Bounds().Max.X) {
		t.Errorf("boxes %v and %v of two widths", narrow.Bounds(),
			wide.Bounds())
	}
	if at, found := leak(t, wide); found {
		t.Errorf("the wide plume leaks at %v", at)
	}
}

// TestAWispyHasNoSpanForARayBesideTheBoxOfItsMedium
//
//	tests: Wispy.Span
//	behaviour: a ray down beside the box of a box-only medium has no span
//	anti-test of: TestWispyUsesTheBoxWhenItsMediumHasNoSpan
//	added: 2026-12-10
func TestAWispyHasNoSpanForARayBesideTheBoxOfItsMedium(t *testing.T) {
	edge := picked(t, "box-span-edge")
	only := boxOnlyMedium{edge: edge, density: picked(t, "box-span-density")}
	start := maths.V(antiShapePast*edge, nought, picked(t, "box-span-ray-start"))
	ray := maths.Ray{At: start, Dir: maths.V(nought, nought, -unity)}
	if enter, leave, hit := (Wispy{Of: only}).Span(ray, nought,
		picked(t, "box-span-far")); hit {
		t.Errorf("a ray beside the box has a span %g to %g", enter, leave)
	}
}

// TestAClearCloudMadeWithNoPhaseHasNoneToKeep
//
//	tests: NewClearCloud
//	behaviour: a cloud made without a phase says it has none; one made with a phase of nought has one
//	anti-test of: TestClearCloudExplicitHGValidatesAndDistinguishesZero
//	added: 2026-12-10
func TestAClearCloudMadeWithNoPhaseHasNoneToKeep(t *testing.T) {
	field := Puff{Radius: picked(t, "clear-cloud-phase-field-radius"),
		Thick: picked(t, "clear-cloud-phase-field-thick")}
	plain, err := NewClearCloud(field)
	if err != nil {
		t.Fatal(err)
	}
	given, err := NewClearCloudWithHenyeyGreenstein(field, nought)
	if err != nil {
		t.Fatal(err)
	}
	_, plainExplicit := plain.PhaseAsymmetry()
	_, givenExplicit := given.PhaseAsymmetry()
	if plainExplicit || !givenExplicit {
		t.Errorf("a cloud with none says %t, one given nought says %t",
			plainExplicit, givenExplicit)
	}
}

// TestATickedCloudWithNoPhaseStillHasNone
//
//	tests: ClearCloud.Tick
//	behaviour: a ticked cloud made without a phase still has none, and still ticks its field
//	anti-test of: TestClearCloudTickRetainsExplicitHGAndTicksUnderlyingField
//	added: 2026-12-10
func TestATickedCloudWithNoPhaseStillHasNone(t *testing.T) {
	cloud, err := NewClearCloud(phaseClockField{})
	if err != nil {
		t.Fatal(err)
	}
	seconds := time.Duration(pickedCount(t, "clear-cloud-phase-tick-seconds"))
	ticked := cloud.Tick(seconds * time.Second).(ClearCloud)
	if _, explicit := ticked.PhaseAsymmetry(); explicit {
		t.Error("Tick gave a cloud a phase it was never given")
	}
	if got := ticked.Density(clearCloudPhaseOrigin()); got !=
		picked(t, "clear-cloud-phase-ticked-density") {
		t.Errorf("the ticked field reads %v", got)
	}
}

// TestAnotherSeedOfFizzChurnsAnotherWay
//
//	tests: Fizz.Density
//	behaviour: two churning fizzes of different seeds are not the same fizz at the same moment
//	anti-test of: TestAFizzsChurnRisesWithTime
//	added: 2026-12-10
func TestAnotherSeedOfFizzChurnsAnotherWay(t *testing.T) {
	one := fizzChurned(t, true)
	other := one
	other.Seed++
	at := maths.V(picked(t, "fizz-point-x"), picked(t, "fizz-point-y"),
		picked(t, "fizz-point-z"))
	moment := fizzMoment(t)
	if one.Tick(moment).Density(at) == other.Tick(moment).Density(at) {
		t.Errorf("two seeds of fizz are the same at %v", at)
	}
}

// TestAJetOfNoFromStartsAtItsOrigin
//
//	tests: Jet.Density
//	behaviour: a jet that starts at its origin has gas at the height a later start would hide
//	anti-test of: TestJetStartsWhereAsked
//	added: 2026-12-10
func TestAJetOfNoFromStartsAtItsOrigin(t *testing.T) {
	jet := jetTested(t)
	jet.From = nought
	before := picked(t, "jet-before-height")
	if jet.Density(jetAt(before)) <= nought {
		t.Error("no gas where a jet from the origin has it")
	}
}

// TestAJetWithNoFlowKeepsItsKnotsWhereTheyAre
//
//	tests: Jet.Density
//	behaviour: a knotted jet with no flow has the same density at every station after a tick
//	anti-test of: TestAJetsKnotsFlow
//	added: 2026-12-10
func TestAJetWithNoFlowKeepsItsKnotsWhereTheyAre(t *testing.T) {
	still := mediumJet(t, "still")
	later := still.Tick(time.Hour).(Jet)
	for index := 1; index <= antiShapeStations; index++ {
		at := maths.V(nought, antiShapeStationStep*float64(index)*still.Length,
			nought)
		if now, then := later.Density(at), still.Density(at); now != then {
			t.Fatalf("a jet with no flow moved at %v: %v to %v", at, then, now)
		}
	}
}

// TestNoGasLiesPastTheBoundsOfAJetsSkirt
//
//	tests: Jet.Bounds
//	behaviour: a point past the box of the jet's skirt has no gas, and a ray beside the box has no span
//	anti-test of: TestJetBoundsContainItsRadiatingSkirt
//	added: 2026-12-10
func TestNoGasLiesPastTheBoundsOfAJetsSkirt(t *testing.T) {
	jet := Jet{Length: picked(t, "jet-bounds-regression-length"),
		Base:   picked(t, "jet-bounds-regression-base"),
		Spread: picked(t, "jet-bounds-regression-spread"),
		Thick:  unity}
	up := picked(t, "jet-bounds-regression-witness-y")
	past := antiShapePast * jet.Bounds().Max.X
	if got := jet.Density(maths.V(past, up, nought)); got != nought {
		t.Errorf("gas %v past the box of the skirt", got)
	}
	back := picked(t, "jet-bounds-regression-ray-back")
	ray := maths.Ray{At: maths.V(past, up, -back), Dir: maths.ZAxis}
	if enter, leave, ok := jet.Span(ray, nought, antiShapeFar*back); ok {
		t.Errorf("a ray past the box has a span %g to %g", enter, leave)
	}
}

// TestNoRecordedJetHasASpanForARayPastItsBox
//
//	tests: Jet.Span
//	behaviour: for every recorded jet a ray beside its box has no span
//	anti-test of: TestJetRecordedSkirtsFollowTheGaussianSupport
//	added: 2026-12-10
func TestNoRecordedJetHasASpanForARayPastItsBox(t *testing.T) {
	for _, name := range []string{"jet", "jet, flowing", "jet, knotted",
		"jet, wide open"} {
		jet := recorded()[name].(Jet)
		past := antiShapePast * jet.Bounds().Max.X
		ray := maths.Ray{At: maths.V(past, nought, -past), Dir: maths.ZAxis}
		if enter, leave, ok := jet.Span(ray, nought, antiShapeFar*past); ok {
			t.Errorf("%s: a ray past its box has a span %g to %g", name,
				enter, leave)
		}
	}
}
