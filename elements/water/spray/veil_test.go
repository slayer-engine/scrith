package spray

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// veilOf is how much of a size of drop a thread of some water has that goes so
// fast, straight up, with so much wind across it.
func veilOf(air airs, which int, speed, wind float64) float64 {
	return flight{wind: maths.V(wind, 0, 0)}.veiled(
		thread{air: air, way: maths.V(0, speed, 0)}, which)
}

// inPieces is how many pieces a sheet is in, a tenth of a second on, that a
// hull throws straight up so fast.
func inPieces(speed float64) int {
	jet := Jet{way: maths.V(0, speed, 0), faces: 1, air: thin}
	return len(While{Jets: []Jet{jet}, Began: -0.1, Ended: -0.1 + 1.0/24}.
		flecks(open(), grain))
}

// TestOnlyAFastSheetHasAMist
//
//	tests: flight.veiled, flight.fleck, While.flecks
//	behaviour: sheet mist rises from zero at cruising speed to full strength at racing speed
//	anti-test of: TestBrokenWaterHasItsMistAtAnySpeed
//	added: 2026-12-24
func TestOnlyAFastSheetHasAMist(t *testing.T) {
	for _, one := range []struct{ speed, wind, want float64 }{{0, 0, 0},
		{calm, 0, 0}, {6, 7, 0}, {(calm + gusty) / 2, 0, 0.5}, {gusty, 0, 1},
		{60, 0, 1}, {1, -25, 1}} {
		near(t, "how much of its mist it has", veilOf(thin, veil, one.speed,
			one.wind), one.want, 1e-9)
	}
	strings := strands * (sizes[0].pieces + sizes[1].pieces)
	if slow, fast := inPieces(3), inPieces(200); slow != strings ||
		fast != strings+strands*sizes[veil].pieces {
		t.Errorf("a slow sheet is in %d pieces and a fast one in %d", slow,
			fast)
	}
}

// TestBrokenWaterHasItsMistAtAnySpeed
//
//	tests: flight.veiled, Splash.tears
//	behaviour: broken spray retains mist at low speed and sheets retain their larger drops
//	anti-test of: TestOnlyAFastSheetHasAMist
//	added: 2026-12-24
func TestBrokenWaterHasItsMistAtAnySpeed(t *testing.T) {
	splash, _, _ := filmed(t, falling, 0)
	for name, air := range map[string]airs{"a plume": plumed,
		"a splash": splash.tears(), "a vent": blown} {
		if has := veilOf(air, veil, 1, 0); has != 1 {
			t.Errorf("%s has %.2f of its mist", name, has)
		}
	}
	for which := range veil {
		if has := veilOf(thin, which, 1, 0); has != 1 {
			t.Errorf("a sheet has %.2f of its drops %d", has, which)
		}
	}
}
