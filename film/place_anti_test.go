package film_test

import (
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
)

// TestPlacesOfAnotherIndexAreAnotherPlace
//
//	tests: Place
//	behaviour: the seventh and eighth places of a pixel are not one place
//	anti-test of: TestAPlaceIsTheSameAndInsideItsShape
//	added: 2026-12-10
func TestPlacesOfAnotherIndexAreAnotherPlace(t *testing.T) {
	across, down := film.Place(7, placedCount, tentRamp)
	next, below := film.Place(8, placedCount, tentRamp)
	if across == next && down == below {
		t.Errorf("places 7 and 8 are both %g, %g", across, down)
	}
}

// TestFineNeighboursStartApart
//
//	tests: Within
//	behaviour: two fine pixels side by side start their rays at different places
//	anti-test of: TestWithinIsPlaceInFinePixels
//	added: 2026-12-10
func TestFineNeighboursStartApart(t *testing.T) {
	across, down := film.Within(0, 0, placedSide, tentRamp)
	next, below := film.Within(1, 0, placedSide, tentRamp)
	if across == next && down == below {
		t.Errorf("fine pixels 0 and 1 both start at %g, %g", across, down)
	}
}

// TestAStratumIsNotSharedAcrossPowersOfTwo
//
//	tests: Stratum
//	behaviour: four rays and five rays do not share a half stratum, five needing the next power of two
//	anti-test of: TestAStratumHalvesWithTheCount
//	added: 2026-12-10
func TestAStratumIsNotSharedAcrossPowersOfTwo(t *testing.T) {
	if film.Stratum(4) == film.Stratum(5) {
		t.Errorf("four and five rays share the half stratum %d", film.Stratum(4))
	}
}

// TestAPlainEmitterCarriesNothing
//
//	tests: Carried
//	behaviour: an emitter nothing carried is given back as it was, with empty carried data and no carrier
//	anti-test of: TestCarriedLampKeepsIndependentStateAndNativeEmitter
//	added: 2026-12-10
func TestAPlainEmitterCarriesNothing(t *testing.T) {
	spot := film.Spot{At: maths.Up, Aim: maths.Up.Neg(), Cone: .8, Soft: .2,
		Strength: maths.Grey(4)}
	if base, c, ok := film.Carried(spot); ok || base != spot || c != (film.Carries{}) {
		t.Errorf("a plain emitter came back as %v, %+v, %v", base, c, ok)
	}
}
