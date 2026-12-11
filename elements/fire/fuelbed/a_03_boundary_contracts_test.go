//go:build draw

package fuelbed

import (
	"math"
	"strings"
	"testing"
)

func quietBoundarySpec() Spec {
	return Spec{Width: 1, Depth: 1, Cell: 1, Step: .5,
		Heating: 2, Activation: 1, Consumption: .5, Ambient: 300,
		Initial: []Cell{{Excess: 100, Fuel: 0}}}
}

// TestGridAndStateEndpoints
//
//	tests: New
//	behaviour: grids of 1 by 1 up to 256 by 256 and an initial excess of nought or 10000 are taken
//	added: 2026-11-09
//
// These endpoints are the stencil's storage and positivity contracts. Check
// both sides so a broader refusal cannot make an invalid-input test pass.
func TestGridAndStateEndpoints(t *testing.T) {
	for _, dimensions := range [][2]int{{1, 1}, {256, 1}, {1, 256}, {256, 256}} {
		s := quietBoundarySpec()
		s.Width, s.Depth = dimensions[0], dimensions[1]
		s.Initial = make([]Cell, s.Width*s.Depth)
		if _, err := New(s); err != nil {
			t.Fatalf("grid %v: %v", dimensions, err)
		}
	}
	for _, excess := range []float64{0, 10000} {
		s := quietBoundarySpec()
		s.Initial[0].Excess = excess
		if _, err := New(s); err != nil {
			t.Fatalf("excess %.17g: %v", excess, err)
		}
	}
}

// TestGridAndStatePastTheirEndpointsAreRefused
//
//	tests: New
//	behaviour: a grid with no width or depth or past 256, and an excess just past 10000, are refused
//	anti-test of: TestGridAndStateEndpoints
//	added: 2026-12-10
//
// Each refusal gives its reason.
func TestGridAndStatePastTheirEndpointsAreRefused(t *testing.T) {
	for _, dimensions := range [][2]int{{0, 3}, {3, 0}, {257, 1}, {1, 257}} {
		s := quietBoundarySpec()
		s.Width, s.Depth = dimensions[0], dimensions[1]
		s.Initial = make([]Cell, s.Width*s.Depth)
		if _, err := New(s); err == nil || !strings.Contains(err.Error(), "dimensions must be 1..256") {
			t.Fatalf("grid %v: %v", dimensions, err)
		}
	}
	s := quietBoundarySpec()
	s.Initial[0].Excess = math.Nextafter(10000, math.Inf(1))
	if _, err := New(s); err == nil || !strings.Contains(err.Error(), "invalid initial cell") {
		t.Fatalf("excess past 10000: %v", err)
	}
}

// TestExplicitStepPositivityLimits
//
//	tests: New
//	behaviour: diffusion with cooling at their joint limit, consumption at its limit, and extreme steps are taken
//	added: 2026-11-09
//
// The steps taken are one second and the minimum step.
func TestExplicitStepPositivityLimits(t *testing.T) {
	base := quietBoundarySpec()
	tests := []struct {
		name   string
		change func(*Spec)
	}{
		{"joint diffusion and cooling limit", func(s *Spec) { s.Diffusion, s.Cooling = .375, .25 }},
		{"consumption at limit", func(s *Spec) { s.Consumption = 2 }},
		{"one second", func(s *Spec) { s.Step = 1 }},
		{"minimum step", func(s *Spec) { s.Step = .0001 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := base
			test.change(&s)
			if _, err := New(s); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestExplicitStepPastItsLimitsIsRefused
//
//	tests: New
//	behaviour: the first diffusion, cooling, consumption or step past each limit is refused as unstable
//	anti-test of: TestExplicitStepPositivityLimits, TestStepConvergesAndFuelNeverGrows
//	added: 2026-12-10
//
// The step is refused as unstable or impractical.
func TestExplicitStepPastItsLimitsIsRefused(t *testing.T) {
	base := quietBoundarySpec()
	tests := []struct {
		name   string
		change func(*Spec)
	}{
		{"joint diffusion and cooling overflow", func(s *Spec) { s.Diffusion, s.Cooling = .376, .25 }},
		{"submetre diffusion overflow", func(s *Spec) { s.Cell, s.Diffusion = .5, .13 }},
		{"cooling alone overflow", func(s *Spec) { s.Cooling = 1.001 }},
		{"consumption beyond limit", func(s *Spec) { s.Consumption = 2.1 }},
		{"above one second", func(s *Spec) { s.Step = math.Nextafter(1, 2) }},
		{"below minimum step", func(s *Spec) { s.Step = math.Nextafter(.0001, 0) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := base
			test.change(&s)
			if _, err := New(s); err == nil || !strings.Contains(err.Error(), "unstable or impractical fixed time step") {
				t.Fatalf("accepted or wrong error: %v", err)
			}
		})
	}
}

// TestEveryCoefficientRefusesNonfiniteValues
//
//	tests: New, finite
//	behaviour: an infinity or NaN in any of the eight coefficients is refused
//	anti-test of: TestExplicitStepPositivityLimits
//	added: 2026-11-09
func TestEveryCoefficientRefusesNonfiniteValues(t *testing.T) {
	for index := range 8 {
		for _, value := range []float64{math.Inf(-1), math.Inf(1), math.NaN()} {
			s := quietBoundarySpec()
			fields := []*float64{&s.Cell, &s.Step, &s.Heating, &s.Activation, &s.Consumption, &s.Ambient, &s.Diffusion, &s.Cooling}
			*fields[index] = value
			if _, err := New(s); err == nil || !strings.Contains(err.Error(), "coefficient") {
				t.Fatalf("coefficient %d=%v: %v", index, value, err)
			}
		}
	}
	for _, value := range []float64{math.Inf(-1), math.Inf(1), math.NaN()} {
		if finite(value) {
			t.Fatalf("nonfinite value admitted: %v", value)
		}
	}
}

// TestCompletedTickDomainIncludesOneDay
//
//	tests: ticks
//	behaviour: a time of nought and a whole day on, at a step of one second, count as 0 and 86400 ticks
//	added: 2026-11-09
func TestCompletedTickDomainIncludesOneDay(t *testing.T) {
	for _, at := range []float64{0, 86400} {
		got, err := ticks(at, 1)
		if err != nil || got != int64(at) {
			t.Fatalf("completed ticks at %.17g: %d %v", at, got, err)
		}
	}
}

// TestATimeThatCannotBeIsRefused
//
//	tests: ticks
//	behaviour: a time below nought, NaN, infinite or just past a day counts no ticks and is refused
//	anti-test of: TestCompletedTickDomainIncludesOneDay
//	added: 2026-12-10
func TestATimeThatCannotBeIsRefused(t *testing.T) {
	for _, at := range []float64{-1, math.NaN(), math.Inf(1), math.Nextafter(86400, math.Inf(1))} {
		if got, err := ticks(at, 1); err == nil {
			t.Fatalf("time %.17g counted %d ticks", at, got)
		}
	}
}

// TestReactionStopsAtNonpositiveHeatOrFuel
//
//	tests: Reaction
//	behaviour: with no heat or no fuel the reaction rate is nought
//	anti-test of: TestReactionConsumesFuelAndProducesCorrespondingHeat
//	added: 2026-11-09
func TestReactionStopsAtNonpositiveHeatOrFuel(t *testing.T) {
	for _, cell := range []Cell{{Excess: -1, Fuel: 1}, {Excess: 1, Fuel: -1}, {Excess: 0, Fuel: 1}, {Excess: 1, Fuel: 0}} {
		if got := Reaction(cell, 1); got != 0 {
			t.Fatalf("inactive state %v reacted: %.17g", cell, got)
		}
	}
	if got := Reaction(Cell{Excess: 1, Fuel: .5}, 1); !(math.Abs(got-.5/math.E) <= 1e-16) {
		t.Fatalf("positive low-temperature state did not react: %.17g", got)
	}
}
