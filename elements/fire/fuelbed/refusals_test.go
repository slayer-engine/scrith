//go:build draw

package fuelbed_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/fire/fuelbed"
)

// oneCell is a bed of a single hot cell with the coefficients of a
// working fuel; each refusal test changes one thing in it.
func oneCell() fuelbed.Spec {
	return fuelbed.Spec{Width: 1, Depth: 1, Cell: 1, Step: .1, Heating: 1,
		Activation: 550, Consumption: .1, Ambient: 300,
		Initial: []fuelbed.Cell{{Excess: 900, Fuel: 1}}}
}

// TestAdvectionRefusesATransportThatIsNotANumber
//
//	tests: NewAdvected
//	behaviour: a transport of NaN or infinity, east or south, is refused
//	anti-test of: TestAdvectionAcceptsAFiniteTransport
//	added: 2026-12-10
func TestAdvectionRefusesATransportThatIsNotANumber(t *testing.T) {
	for _, transport := range []fuelbed.Transport{
		{East: math.NaN()}, {South: math.Inf(1)}} {
		if _, err := fuelbed.NewAdvected(oneCell(), transport); err == nil {
			t.Errorf("transport %v was taken", transport)
		}
	}
}

// TestAdvectionAcceptsAFiniteTransport
//
//	tests: NewAdvected
//	behaviour: a gentle finite transport over a working bed is taken
//	added: 2026-12-10
func TestAdvectionAcceptsAFiniteTransport(t *testing.T) {
	if _, err := fuelbed.NewAdvected(oneCell(),
		fuelbed.Transport{East: 1}); err != nil {
		t.Error(err)
	}
}

// TestAdvectionRefusesABedThatCannotBeMade
//
//	tests: NewAdvected
//	behaviour: a bed with no cells is refused whatever moves over it
//	anti-test of: TestAdvectionAcceptsAFiniteTransport
//	added: 2026-12-10
func TestAdvectionRefusesABedThatCannotBeMade(t *testing.T) {
	spec := oneCell()
	spec.Width = 0
	if _, err := fuelbed.NewAdvected(spec, fuelbed.Transport{East: 1}); err == nil {
		t.Error("a bed of no width was taken")
	}
}

// TestAdvectionRefusesAHeatYieldThatOverflows
//
//	tests: Transport.weights
//	behaviour: a heat per consumed fraction past binary64 is refused
//	anti-test of: TestAdvectionAcceptsAFiniteTransport
//	added: 2026-12-10
func TestAdvectionRefusesAHeatYieldThatOverflows(t *testing.T) {
	spec := oneCell()
	spec.Heating, spec.Consumption = 1e300, 1e-10 // picked: a ratio past 1.8e308
	if _, err := fuelbed.NewAdvected(spec, fuelbed.Transport{East: 1}); err == nil {
		t.Error("a heat yield of infinity was taken")
	}
}
