//go:build draw && darwin

package oceantex_test

import (
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/metal"
)

// TestTheWaterLibraryDisagreesWithAnotherWater
//
//	tests: metal.WaterLibrary
//	behaviour: the kernel's index for salt water is not oceantex's index for fresh water
//	anti-test of: TestTheWaterLibraryAgreesWithOceantex
//	added: 2026-12-10
//
// So the agreement is not a tolerance that accepts anything.
func TestTheWaterLibraryDisagreesWithAnotherWater(t *testing.T) {
	kernel, err := metal.Open(waterProbe, "water_points")
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip("no gpu here")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer kernel.Close()
	salt := [][3]float32{{35, 12, 550}}
	got, err := kernel.Points(salt, asked(0, quanFry(t)))
	if err != nil {
		t.Fatal(err)
	}
	fresh := oceantex.Index(0, 12, 550)
	if apart(got[0], fresh) <= 2e-6 {
		t.Errorf("salt water's index %v is within tolerance of fresh water's %v",
			got[0], fresh)
	}
}
