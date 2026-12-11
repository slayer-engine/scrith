package arid

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// the numbers the coverage tests use
const (
	// coverMean and coverCollar are the far-field level and collar width
	// of the flat continuation tested, metres. Picked: sea level and a
	// quarter of the test core's extent.
	coverMean, coverCollar = 0.0, 2.0
	// coverHeight is how high over the mean plane the test rays begin,
	// metres. Picked: a metre.
	coverHeight = 1.0
	// coverReach is how far along a ray the searches look, in ray lengths.
	// Picked: past the plane the rays cross.
	coverReach = 2.0
	// coverTolerance is how near a found hit stands to the plane's, in
	// metres. Picked: the rounding of the bisection's last bracket.
	coverTolerance = 1e-9
)

// flatInfinite is an infinite continuation of a flat core, or the test
// stops.
func flatInfinite(t *testing.T) *InfiniteMeanContinuation {
	t.Helper()
	surface, err := NewInfiniteMeanContinuation(continuationCore(t, true),
		coverMean, coverCollar)
	if err != nil {
		t.Fatal(err)
	}
	return surface
}

// downward is a ray from over the plane straight down.
func downward() maths.Ray {
	return maths.Ray{At: maths.V(0, coverHeight, 0), Dir: maths.V(0, -1, 0)}
}

// sideways is a ray over the plane that never meets it.
func sideways() maths.Ray {
	return maths.Ray{At: maths.V(0, coverHeight, 0), Dir: maths.V(1, 0, 0)}
}

// TestANilContinuationAnswersNothing
//
//	tests: InfiniteMeanContinuation
//	behaviour: a continuation that is nil refuses or answers its defaults
//	added: 2026-12-10
func TestANilContinuationAnswersNothing(t *testing.T) {
	var none *InfiniteMeanContinuation
	if _, err := none.WithApproximateSmoothNormals(); err == nil {
		t.Error("a nil continuation was smoothed")
	}
	if _, flat := none.ExactPlaneLevel(); flat {
		t.Error("a nil continuation is a plane")
	}
	if none.Bounds() != (maths.Box{}) {
		t.Error("a nil continuation has bounds")
	}
	if !math.IsInf(none.Distance(maths.V(0, 1, 0)), 1) {
		t.Error("a nil continuation is near")
	}
	if none.GeometricNormal(maths.V(0, 1, 0)) != maths.Up {
		t.Error("a nil continuation's normal is not up")
	}
	offset := maths.V(0, -1, 0)
	if none.OffsetToSide(maths.V(1, 1, 1), offset) != maths.V(1, 0, 1) {
		t.Error("a nil continuation moved the offset")
	}
	if _, hit := none.Hit(downward(), 0, coverReach); hit {
		t.Error("a nil continuation was hit")
	}
}

// TestAMadeContinuationAnswersItsOwn
//
//	tests: InfiniteMeanContinuation
//	behaviour: a made continuation has its bounds, normal and plane
//	anti-test of: TestANilContinuationAnswersNothing
//	added: 2026-12-10
func TestAMadeContinuationAnswersItsOwn(t *testing.T) {
	surface := flatInfinite(t)
	if level, flat := surface.ExactPlaneLevel(); !flat || level != coverMean {
		t.Errorf("a flat core is plane %t at %g", flat, level)
	}
	if !math.IsInf(surface.Bounds().Max.X, 1) {
		t.Error("a made continuation is bounded sideways")
	}
	if surface.GeometricNormal(maths.V(0, 1, 0)) != maths.Up {
		t.Error("a flat continuation's normal is not up")
	}
	if got := surface.Distance(maths.V(0, coverHeight, 0)); got <= 0 {
		t.Errorf("a place over the plane is %g from it", got)
	}
	if _, hit := surface.Hit(downward(), 0, coverReach); !hit {
		t.Error("a ray down at the plane did not hit it")
	}
}

// TestAContinuationRefusesWhatItCannotBuildFrom
//
//	tests: NewInfiniteMeanContinuation, NewBoundedInfiniteMeanContinuation
//	behaviour: no core, and a collar of no width, are refused
//	added: 2026-12-10
func TestAContinuationRefusesWhatItCannotBuildFrom(t *testing.T) {
	if _, err := NewInfiniteMeanContinuation(nil, coverMean,
		coverCollar); err == nil {
		t.Error("a continuation of no core was made")
	}
	if _, err := NewBoundedInfiniteMeanContinuation(continuationCore(t,
		true), coverMean, 0); err == nil {
		t.Error("a bounded continuation of a collar of no width was made")
	}
}

// TestARayThatIsNoRayIsNotHit
//
//	tests: InfiniteMeanContinuation.Hit
//	behaviour: no direction, a bad span and a ray not a number are not hit
//	added: 2026-12-10
func TestARayThatIsNoRayIsNotHit(t *testing.T) {
	surface := flatInfinite(t)
	rays := map[string]maths.Ray{
		"no direction": {At: maths.V(0, coverHeight, 0)},
		"not a number": {At: maths.V(math.NaN(), coverHeight, 0),
			Dir: maths.V(0, -1, 0)},
	}
	for name, ray := range rays {
		if _, hit := surface.Hit(ray, 0, coverReach); hit {
			t.Errorf("%s: hit", name)
		}
	}
	if _, hit := surface.Hit(downward(), coverReach, 0); hit {
		t.Error("a span that ends before it begins was hit")
	}
}

// TestTheNextParameterOfARayIsPastTheOneGiven
//
//	tests: continuationNextParameter
//	behaviour: the next parameter is past along, for each way a ray goes
//	added: 2026-12-10
func TestTheNextParameterOfARayIsPastTheOneGiven(t *testing.T) {
	rays := map[string]maths.Ray{
		"up":      {At: maths.V(1, 1, 1), Dir: maths.V(1, 1, 1)},
		"down":    {At: maths.V(1, 1, 1), Dir: maths.V(-1, -1, -1)},
		"nowhere": {At: maths.V(1, 1, 1)},
	}
	for name, ray := range rays {
		if got := continuationNextParameter(ray, 0); !(got > 0) {
			t.Errorf("%s: next parameter %g is not past 0", name, got)
		}
	}
}

// TestBisectionFindsThePlaneAndOnlyBeyondNear
//
//	tests: continuationBisect
//	behaviour: a sign change is bisected to the plane, a hit past near
//	added: 2026-12-10
func TestBisectionFindsThePlaneAndOnlyBeyondNear(t *testing.T) {
	surface := flatInfinite(t)
	hit, beyond := continuationBisect(surface, downward(), 0, 0, coverReach)
	if !beyond || math.Abs(hit-coverHeight) > coverTolerance {
		t.Errorf("bisected to %g, beyond near %t", hit, beyond)
	}
}

// TestBisectionPastTheHitIsNotAHit
//
//	tests: continuationBisect
//	behaviour: a plane met before near is not a hit
//	anti-test of: TestBisectionFindsThePlaneAndOnlyBeyondNear
//	added: 2026-12-10
func TestBisectionPastTheHitIsNotAHit(t *testing.T) {
	surface := flatInfinite(t)
	_, beyond := continuationBisect(surface, downward(), coverReach, 0,
		coverReach)
	if beyond {
		t.Error("a hit before near was taken")
	}
}

// TestTheCollarSearchesFindACrossingAndNotAMiss
//
//	tests: InfiniteMeanContinuation.collarCandidateBound, InfiniteMeanContinuation.conservativeCollarBound
//	behaviour: both bound a plane that is crossed, and refuse a bad span
//	added: 2026-12-10
func TestTheCollarSearchesFindACrossingAndNotAMiss(t *testing.T) {
	surface := flatInfinite(t)
	ray := downward()
	if bound, ok := surface.collarCandidateBound(ray, 0, coverReach,
		1); !ok || bound < coverHeight {
		t.Errorf("candidate bound %g, found %t", bound, ok)
	}
	if bound, ok := surface.conservativeCollarBound(ray, 0, 0, coverReach,
		1); !ok || bound < coverHeight-coverTolerance {
		t.Errorf("conservative bound %g, found %t", bound, ok)
	}
	if _, ok := surface.collarCandidateBound(ray, coverReach, 0, 1); ok {
		t.Error("a span run backward was bounded")
	}
	if _, ok := surface.collarCandidateBound(ray, 0, coverReach, 0); ok {
		t.Error("a ray of no length was bounded")
	}
	if _, ok := surface.conservativeCollarBound(ray, 0, 0, coverReach,
		0); ok {
		t.Error("a ray of no length was bounded")
	}
}

// TestTheCollarSearchesFindNothingOnARayThatMissesThePlane
//
//	tests: InfiniteMeanContinuation.collarCandidateBound, InfiniteMeanContinuation.conservativeCollarBound
//	behaviour: a ray parallel over the plane has no bound
//	anti-test of: TestTheCollarSearchesFindACrossingAndNotAMiss
//	added: 2026-12-10
func TestTheCollarSearchesFindNothingOnARayThatMissesThePlane(t *testing.T) {
	surface := flatInfinite(t)
	ray := sideways()
	if _, ok := surface.collarCandidateBound(ray, 0, coverReach, 1); ok {
		t.Error("a ray that misses has a candidate bound")
	}
	if _, ok := surface.conservativeCollarBound(ray, 0, 0, coverReach,
		1); ok {
		t.Error("a ray that misses has a conservative bound")
	}
}

// TestASeaIsNotMetByAnEmptySpan
//
//	tests: Sea.Meets
//	behaviour: a span that ends before it begins is not met
//	added: 2026-12-10
func TestASeaIsNotMetByAnEmptySpan(t *testing.T) {
	sea := fixtureSea(t)
	ray := maths.Ray{At: maths.V(0, 50, 0), Dir: maths.V(0, -1, 0)}
	if sea.Meets(ray, 100, 0) {
		t.Error("an empty span was met")
	}
}

// TestASeaIsMetByARayDownThroughIt
//
//	tests: Sea.Meets
//	behaviour: a ray straight down through the sea is met
//	anti-test of: TestASeaIsNotMetByAnEmptySpan
//	added: 2026-12-10
func TestASeaIsMetByARayDownThroughIt(t *testing.T) {
	sea := fixtureSea(t)
	ray := maths.Ray{At: maths.V(0, 50, 0), Dir: maths.V(0, -1, 0)}
	if !sea.Meets(ray, 0, 100) {
		t.Error("a ray down through the sea was not met")
	}
}
