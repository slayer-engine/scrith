package flow

import (
	"testing"

	"github.com/slayer-engine/scrith/simulation/spectral"
)

// TestMetalStepperRefusesAShapePastTheDeviceLimits
//
//	tests: newMetalStepperOn
//	behaviour: a power-of-two shape within its budget but past the device's largest dimension is refused first
//	anti-test of: TestMetalStepperOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
//
// No device is asked and no grid is allocated: the shape is refused before
// the velocity or the opener is touched.
func TestMetalStepperRefusesAShapePastTheDeviceLimits(test *testing.T) {
	config := testConfig()
	config.Shape = spectral.Shape{Width: 1 << 32, Height: 2, MaxCells: 1 << 40}
	plan, err := spectral.NewPlan(config.Shape)
	if err != nil {
		test.Fatal(err)
	}
	stepper, err := newMetalStepperOn(nil, plan, config, Velocity{})
	if err == nil || stepper != nil {
		test.Fatalf("newMetalStepperOn gave (%v, %v)", stepper, err)
	}
}
