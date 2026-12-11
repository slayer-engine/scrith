package globe

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAGlobeOfHalfAMetreReportsItsOwnRadiusAndBounds
//
//	tests: New, Globe.Radius, Globe.Bounds
//	behaviour: a globe of radius a half reports a half and the cube from -0.5 to 0.5, not radius 2's
//	anti-test of: TestGlobeSaysItsRadiusAndBounds, TestAGlobeWithNoSizeIsRefused
//	added: 2026-12-10
func TestAGlobeOfHalfAMetreReportsItsOwnRadiusAndBounds(t *testing.T) {
	const half = 0.5
	ball, err := New(half)
	if err != nil {
		t.Fatal(err)
	}
	if ball.Radius() != half {
		t.Errorf("radius %v, want %v", ball.Radius(), half)
	}
	want := maths.Box{Min: maths.V(-half, -half, -half),
		Max: maths.V(half, half, half)}
	if got := ball.Bounds(); got != want {
		t.Errorf("bounds %v, want %v", got, want)
	}
}

// TestARayLookingUpFromTheEyeMisses
//
//	tests: Globe.Hit
//	behaviour: from 100 km up, a ray turned upward never meets the globe
//	anti-test of: TestTheHorizonDipsAsGeometrySays
//	added: 2026-12-10
func TestARayLookingUpFromTheEyeMisses(t *testing.T) {
	ball := mustGlobe(t, earth)
	eye := maths.V(0, earth+100000, 0)
	if root, met := ball.Hit(maths.Ray{At: eye, Dir: below(-0.1)},
		0, math.Inf(1)); met {
		t.Errorf("a ray looking up meets the globe at %v", root)
	}
}

// TestStraightUpFromTwelveMetresMeetsNothing
//
//	tests: Globe.Hit
//	behaviour: straight up from twelve metres the globe is behind the ray
//	anti-test of: TestStraightDownIsTheHeight
//	added: 2026-12-10
func TestStraightUpFromTwelveMetresMeetsNothing(t *testing.T) {
	ball := mustGlobe(t, earth)
	if root, met := ball.Hit(maths.Ray{At: maths.V(0, earth+12, 0),
		Dir: maths.V(0, 1, 0)}, 0, math.Inf(1)); met {
		t.Errorf("straight up the globe is met at %v m", root)
	}
}

// TestARangeThatStopsShortOfTheExactHitMisses
//
//	tests: Globe.Hit
//	behaviour: a grazing ray whose range ends a metre before the exact hit misses
//	anti-test of: TestAGrazingRayMeetsWhereExactArithmeticSays
//	added: 2026-12-10
func TestARangeThatStopsShortOfTheExactHitMisses(t *testing.T) {
	ball := mustGlobe(t, earth)
	radians := 1e-2
	want := exact(earth, 1.7, radians)
	ray := maths.Ray{At: maths.V(0, earth+1.7, 0), Dir: below(radians)}
	if root, met := ball.Hit(ray, 0, want-1); met {
		t.Errorf("a hit at %v m inside a range ending at %v", root, want-1)
	}
}

// TestAPointInsideTheGlobeIsBelowItAndStillFacesOut
//
//	tests: Globe.Normal, Globe.Distance
//	behaviour: a point 250 m under the surface is 250 m negative and the normal still points away from the middle
//	anti-test of: TestTheGlobeFacesOutAndMeasuresHeight
//	added: 2026-12-10
func TestAPointInsideTheGlobeIsBelowItAndStillFacesOut(t *testing.T) {
	ball := mustGlobe(t, earth)
	at := maths.V(0, earth-250, 0)
	if got := ball.Distance(at); !(math.Abs(got+250) <= 1e-6) {
		t.Errorf("250 m down is %g m from the globe", got)
	}
	if !ball.Normal(at).Near(maths.V(0, 1, 0), 1e-15) {
		t.Errorf("inside the globe faces %v", ball.Normal(at))
	}
}

// TestARayPassingWideOfTheGlobeMisses
//
//	tests: Globe.Hit
//	behaviour: a ray passing a unit beyond a globe of radius 2 has no roots and misses at any range
//	anti-test of: TestARangeThatHoldsARootMeetsTheGlobe
//	added: 2026-12-10
func TestARayPassingWideOfTheGlobeMisses(t *testing.T) {
	ball := mustGlobe(t, 2)
	ray := maths.Ray{At: maths.V(-10, 3, 0), Dir: maths.V(1, 0, 0)}
	if root, met := ball.Hit(ray, 0, math.Inf(1)); met || root != 0 {
		t.Errorf("met=%v root=%v for a ray that passes wide", met, root)
	}
}
