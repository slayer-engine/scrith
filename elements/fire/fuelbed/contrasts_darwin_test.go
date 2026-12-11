//go:build draw && darwin

package fuelbed_test

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/elements/fire/fuelbed"
)

// TestMetalAdvectionReleasesNoHeatWithoutFuel
//
//	tests: NewMetalAdvected, Device.At
//	behaviour: a device over a bed with no fuel keeps the CPU's heat within the declared budget and burns nothing
//	anti-test of: TestMetalAdvectionKeepsTheDeclaredReactingFuelBudget
//	added: 2026-12-10
func TestMetalAdvectionReleasesNoHeatWithoutFuel(test *testing.T) {
	data := advectionData(test)
	spec := fixtureWithHot()
	for index := range spec.Initial {
		spec.Initial[index].Fuel = 0
	}
	velocity := fuelbed.Transport{East: data.ReactingVelocity[0], South: data.ReactingVelocity[1]}
	cpu, err := fuelbed.NewAdvected(spec, velocity)
	if err != nil {
		test.Fatal(err)
	}
	device, err := fuelbed.NewMetalAdvected(spec, velocity)
	requireFuelDevice(test, err)
	defer device.Close()
	for _, at := range data.Times {
		want, err := cpu.At(at)
		if err != nil {
			test.Fatal(err)
		}
		got, err := device.At(at)
		if err != nil || len(got) != len(want) {
			test.Fatal("Metal state missing", at, err)
		}
		for index, cell := range got {
			if cell.Fuel != 0 || !(math.Abs(cell.Excess-want[index].Excess) <= data.ReactingHeatHeld) {
				test.Fatal("fuel appeared or heat left the budget", at, index, cell, want[index])
			}
		}
	}
}

// TestMetalRefusesAGridWiderThanTheStencil
//
//	tests: NewMetal
//	behaviour: a grid 257 cells wide is refused for its dimensions, where one 47 wide is taken across threadgroups
//	anti-test of: TestMetalKeepsNeighbourStateAcrossMultipleThreadgroups
//	added: 2026-12-10
func TestMetalRefusesAGridWiderThanTheStencil(t *testing.T) {
	s := fixture()
	s.Width, s.Depth = 257, 1
	s.Initial = make([]fuelbed.Cell, 257)
	device, err := fuelbed.NewMetal(s)
	if device != nil || err == nil || !strings.Contains(err.Error(), "dimensions must be 1..256") {
		t.Fatalf("a grid of 257 cells wide gave %v, %v", device, err)
	}
}
