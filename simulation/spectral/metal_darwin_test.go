package spectral

import (
	"errors"
	"testing"
)

// TestMetalPlanWithNothingLiveRefusesWithoutADevice
//
//	tests: MetalPlan.Forward, MetalPlan.Inverse, MetalPlan.Close, MetalPlan.Device
//	behaviour: a nil, empty or closed plan refuses both transforms, closes quietly and names no device
//	added: 2026-12-10
func TestMetalPlanWithNothingLiveRefusesWithoutADevice(test *testing.T) {
	for _, plan := range []*MetalPlan{nil, {}, {closed: true}} {
		plan.Close()
		if name := plan.Device(); name != "" {
			test.Fatalf("a plan with nothing live names device %q", name)
		}
		forward, err := plan.Forward(nil)
		if err == nil || forward != nil {
			test.Fatalf("Forward gave (%v, %v)", forward, err)
		}
		inverse, err := plan.Inverse(nil)
		if err == nil || inverse != nil {
			test.Fatalf("Inverse gave (%v, %v)", inverse, err)
		}
	}
}

// TestMetalPlanThatFailedKeepsItsCause
//
//	tests: MetalPlan.Forward
//	behaviour: a plan that failed once refuses later transforms and the refusal wraps the first cause
//	anti-test of: TestMetalPlanWithNothingLiveRefusesWithoutADevice
//	added: 2026-12-10
func TestMetalPlanThatFailedKeepsItsCause(test *testing.T) {
	cause := errors.New("device lost")
	plan := &MetalPlan{}
	got, err := plan.failedWith(cause)
	if got != nil || !errors.Is(err, cause) {
		test.Fatalf("failedWith gave (%v, %v)", got, err)
	}
	got, err = plan.Forward(nil)
	if got != nil || !errors.Is(err, cause) {
		test.Fatalf("a failed plan answered (%v, %v), want the first cause", got, err)
	}
}

// TestOpenMetalRefusesAnInvalidShapeBeforeAnyDevice
//
//	tests: OpenMetal
//	behaviour: a shape not a power of two, without budget, over budget or past the device limits is refused first
//	anti-test of: TestCheckedShapeCountsTheCellsOfAValidShape
//	added: 2026-12-10
func TestOpenMetalRefusesAnInvalidShapeBeforeAnyDevice(test *testing.T) {
	for _, grid := range []Shape{
		{Width: 0, Height: 2, MaxCells: 4},
		{Width: 2, Height: 1, MaxCells: 4},
		{Width: 3, Height: 4, MaxCells: 12},
		{Width: 4, Height: 3, MaxCells: 12},
		{Width: 4, Height: 4, MaxCells: 0},
		{Width: 4, Height: 4, MaxCells: 15},
		{Width: 2, Height: 4, MaxCells: 7},
		{Width: -2, Height: 4, MaxCells: 8},
		{Width: 1 << 62, Height: 4, MaxCells: int(^uint(0) >> 1)},
		// A power of two within the cell budget, but past the device's
		// largest dimension.
		{Width: 1 << 32, Height: 2, MaxCells: 1 << 40},
	} {
		plan, err := OpenMetal(grid)
		if err == nil || plan != nil {
			test.Errorf("OpenMetal(%+v) gave (%v, %v)", grid, plan, err)
		}
	}
}

// TestMetalSumLimitLeavesRoomForOrdinaryInputs
//
//	tests: checkMetalRange
//	behaviour: ordinary inputs are within the float32 sum limit
//	added: 2026-12-10
func TestMetalSumLimitLeavesRoomForOrdinaryInputs(test *testing.T) {
	if err := checkMetalRange([]complex128{1, 2i, -3}); err != nil {
		test.Fatalf("ordinary input refused: %v", err)
	}
}

// TestMetalSumLimitRefusesAnInputPastIt
//
//	tests: checkMetalRange
//	behaviour: an input whose absolute parts sum past the float32 limit is refused
//	anti-test of: TestMetalSumLimitLeavesRoomForOrdinaryInputs
//	added: 2026-12-10
func TestMetalSumLimitRefusesAnInputPastIt(test *testing.T) {
	over := []complex128{complex(metalSumLimit, 0), complex(0, metalSumLimit)}
	if err := checkMetalRange(over); err == nil {
		test.Fatal("an input past the float32 sum limit was accepted")
	}
}
