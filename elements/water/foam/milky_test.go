package foam

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// paled is how milky the water under some foam is, and how much of it the
// foam covers, on the mean over a wide water.
func paled(lies Foam) (milky, covered float64) {
	const count = 40
	strolled(count, func(east, south float64) {
		one := lies.Laced(east, south, 0.5)
		milky += one.Milky / count / count
		covered += one.Share / count / count
	})
	return milky, covered
}

// TestWaterIsPaleLongAfterItsFoamHasGone
//
//	tests: Foam.Laced, Lace
//	behaviour: under fresh foam it is milky, and a minute on more so than white
//	anti-test of: TestWaterIsPaleOnlyByTheFoamOverIt
//	added: 2026-12-23
func TestWaterIsPaleLongAfterItsFoamHasGone(t *testing.T) {
	fresh := Foam{}.Made(2)
	if milky, _ := paled(fresh); !(milky > 0.5 && milky < 1) {
		t.Errorf("under fresh foam it is %g milky", milky)
	}
	milky, covered := paled(fresh.Times(Left(60, 1)))
	if !(milky > 0.1 && milky > 2*covered) {
		t.Errorf("a minute on it is %g milky, and %g of it is white", milky,
			covered)
	}
}

// TestWaterIsPaleOnlyByTheFoamOverIt
//
//	tests: Foam.Laced
//	behaviour: with no foam there is none, and with more foam it is paler
//	anti-test of: TestWaterIsPaleLongAfterItsFoamHasGone
//	added: 2026-12-23
func TestWaterIsPaleOnlyByTheFoamOverIt(t *testing.T) {
	last, _ := paled(Foam{})
	if last != 0 {
		t.Fatalf("water with no foam is %g milky", last)
	}
	for _, layers := range []float64{0.05, 0.3, 1, 3} {
		milky, _ := paled(Foam{}.Made(layers))
		if !(milky > last && milky < 1) {
			t.Errorf("under %g layers it is %g milky, and was %g", layers,
				milky, last)
		}
		last = milky
	}
}

// TestBubblesAreSeenInTheWatersOwnColour
//
//	tests: Milky
//	behaviour: white light comes back less by what the water absorbs, most of red
//	anti-test of: TestBubblesAreNeverSoWhiteAsFoam
//	added: 2026-12-23
func TestBubblesAreSeenInTheWatersOwnColour(t *testing.T) {
	sea := Milky(maths.RGB(0.28, 0.06, 0.02))
	if !(sea.B > sea.G && sea.G > 1.3*sea.R) {
		t.Errorf("at sea they are %v", sea)
	}
	coast := Milky(maths.RGB(0.5, 0.35, 0.8))
	if !(coast.G > coast.R && coast.R > coast.B) {
		t.Errorf("in green water they are %v", coast)
	}
}

// TestBubblesAreNeverSoWhiteAsFoam
//
//	tests: Milky
//	behaviour: in water that absorbs nothing they are even, and darker than foam
//	anti-test of: TestBubblesAreSeenInTheWatersOwnColour
//	added: 2026-12-23
func TestBubblesAreNeverSoWhiteAsFoam(t *testing.T) {
	clear := Milky(maths.Light{})
	if clear.R != clear.G || clear.G != clear.B ||
		!(clear.R > 0 && clear.R < Reflectance.R) {
		t.Errorf("in water that absorbs nothing they are %v", clear)
	}
	if none := Milky(maths.Grey(100)); none.B > least {
		t.Errorf("in water no light gets through they are %v", none)
	}
	// its light has gone 1.1 m down and up again
	near(t, "in water that takes a tenth in a metre", Milky(maths.Grey(0.1)).G,
		0.34*math.Exp(-0.1*2.2), 1e-12)
}
