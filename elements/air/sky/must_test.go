package sky

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// panics is whether a call panics.
func panics(call func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	call()
	return false
}

// TestMustDryAirPanicsOnAnAirTheAirRefuses
//
//	tests: mustDryAir
//	behaviour: a carbon dioxide below nought or past a million parts panics
//	anti-test of: TestTheShippedCarbonDioxideMakesAir
//	added: 2026-12-10
func TestMustDryAirPanicsOnAnAirTheAirRefuses(t *testing.T) {
	for _, parts := range []float64{-1, 1e6 + 1, math.NaN()} {
		if !panics(func() { mustDryAir(parts) }) {
			t.Errorf("%g parts of carbon dioxide made air", parts)
		}
	}
}

// TestTheShippedCarbonDioxideMakesAir
//
//	tests: mustDryAir, package
//	behaviour: the shipped carbon dioxide makes air, so the panic never fires at start
//	anti-test of: TestMustDryAirPanicsOnAnAirTheAirRefuses
//	added: 2026-12-10
func TestTheShippedCarbonDioxideMakesAir(t *testing.T) {
	if dryAir == nil {
		t.Fatal("the shipped carbon dioxide made no air")
	}
	if panics(func() { mustDryAir(co2) }) {
		t.Fatal("the shipped carbon dioxide panicked")
	}
}

// TestMustWayPanicsOnAWayThatPointsNowhere
//
//	tests: mustWay
//	behaviour: no way, or a way that is not a number, panics
//	anti-test of: TestEveryPointOfTheTableLooksSomewhere
//	added: 2026-12-10
func TestMustWayPanicsOnAWayThatPointsNowhere(t *testing.T) {
	for _, look := range []maths.Vec{maths.V(0, 0, 0),
		maths.V(math.NaN(), 0, 0), maths.V(math.Inf(1), 0, 0)} {
		if !panics(func() { mustWay(look) }) {
			t.Errorf("the way %v pointed somewhere", look)
		}
	}
}

// TestEveryPointOfTheTableLooksSomewhere
//
//	tests: Sky.look, mustWay
//	behaviour: every point of the table looks along a unit way, so mustWay never panics
//	anti-test of: TestMustWayPanicsOnAWayThatPointsNowhere
//	added: 2026-12-10
func TestEveryPointOfTheTableLooksSomewhere(t *testing.T) {
	sky := stepped()
	for rise := range skyRises {
		for round := range skyRounds {
			look := sky.look(rise, round)
			length := math.Sqrt(look.X*look.X + look.Y*look.Y +
				look.Z*look.Z)
			if math.Abs(length-1) > 1e-12 {
				t.Fatalf("row %d column %d looks along %v, %g long",
					rise, round, look, length)
			}
			if panics(func() { mustWay(look) }) {
				t.Fatalf("row %d column %d points nowhere", rise, round)
			}
		}
	}
}
