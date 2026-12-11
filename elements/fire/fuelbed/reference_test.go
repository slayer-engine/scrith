//go:build draw

package fuelbed_test

import (
	"testing"
)

// TestExcessTemperatureEvolutionIsIndependentOfAbsoluteReference
//
//	tests: Bed.At
//	behaviour: the same excess over the air evolves the same whatever the air's absolute temperature
//	added: 2026-11-09
func TestExcessTemperatureEvolutionIsIndependentOfAbsoluteReference(t *testing.T) {
	s := fixtureWithHot()
	a := must(t, s, 5)
	s.Ambient = 400
	b := must(t, s, 5)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("cell %d evolved absolute rather than excess temperature: %v %v", i, a[i], b[i])
		}
	}
}

// TestAnotherExcessEvolvesAnother
//
//	tests: Bed.At
//	behaviour: an initial excess of 800 K instead of 900 K gives another heat and another fuel after 5 s
//	anti-test of: TestExcessTemperatureEvolutionIsIndependentOfAbsoluteReference
//	added: 2026-12-10
func TestAnotherExcessEvolvesAnother(t *testing.T) {
	s := fixtureWithHot()
	a := must(t, s, 5)
	// The caller converts an absolute ignition temperature to excess.
	// With the same absolute ignition, a warmer reference starts cooler
	// in these coordinates and must not reproduce the first evolution.
	s.Ambient = 400
	s.Initial[4].Excess = 800
	c := must(t, s, 5)
	if c[4].Excess == a[4].Excess || c[4].Fuel == a[4].Fuel {
		t.Fatal("reference conversion had no thermal or reaction effect")
	}
}
