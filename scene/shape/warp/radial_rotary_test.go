package warp

import (
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestRadialAndRotaryBlocksSupportArbitraryCounts
//
//	tests: NewRadialBlock, NewRotaryBlock, RotaryBlock.Frames, RotaryBlock.Distance
//	behaviour: builds 28-cyl quad-row radial and 6-/12-rotor Wankel blocks with exported frames
//	added: 2026-12-19
func TestRadialAndRotaryBlocksSupportArbitraryCounts(t *testing.T) {
	// 28-cylinder quad-row staggered radial (Pratt & Whitney R-4360 class).
	radial, err := NewRadialBlock(4, 7, 0.16, 0.146, 0.152, 0.28, 0.42, 0.012)
	if err != nil {
		t.Fatalf("quad-row radial: %v", err)
	}
	if len(radial.Cylinders()) != 28 {
		t.Fatalf("radial cyls = %d, want 28", len(radial.Cylinders()))
	}
	if _, ok := radial.Frames()["bank-r4-c7-deck"]; !ok {
		t.Fatal("missing bank-r4-c7-deck frame")
	}

	// 6-rotor and 12-rotor Wankel blocks.
	for _, count := range []int{6, 12} {
		rb, err := NewRotaryBlock(RotaryBlockSpec{
			RotorCount:     count,
			GeneratingRadM: 0.105,
			EccentricityM:  0.015,
			ChamberWidthM:  0.080,
			IronThicknessM: 0.024,
			WallThicknessM: 0.018,
		})
		if err != nil {
			t.Fatalf("%d-rotor: %v", count, err)
		}
		if d := rb.Distance(maths.V(2, 0, 0)); !(d > 1.0) {
			t.Fatalf("%d-rotor far distance = %v", count, d)
		}
		if len(rb.Frames()) != count+2 {
			t.Fatalf("%d-rotor frames = %d, want %d", count, len(rb.Frames()), count+2)
		}
	}
}

// TestRadialAndRotaryRefuseInvalidSpecs
//
//	tests: NewRadialBlock, NewRotaryBlock
//	behaviour: invalid row/cylinder counts, bad eccentricity, or nonpositive widths are refused
//	anti-test of: TestRadialAndRotaryBlocksSupportArbitraryCounts
//	added: 2026-12-19
func TestRadialAndRotaryRefuseInvalidSpecs(t *testing.T) {
	if _, err := NewRadialBlock(0, 5, 0.15, 0.1, 0.1, 0.2, 0.3, 0.01); !errors.Is(err, ErrInvalidPistonBlock) {
		t.Fatalf("expected ErrInvalidPistonBlock for 0 rows, got %v", err)
	}
	if _, err := NewRadialBlock(1, 2, 0.15, 0.1, 0.1, 0.2, 0.3, 0.01); !errors.Is(err, ErrInvalidPistonBlock) {
		t.Fatalf("expected ErrInvalidPistonBlock for 2 cyls/row, got %v", err)
	}
	bad := []RotaryBlockSpec{
		{RotorCount: 0, GeneratingRadM: 0.1, EccentricityM: 0.015, ChamberWidthM: 0.08, IronThicknessM: 0.02, WallThicknessM: 0.015},
		{RotorCount: 2, GeneratingRadM: 0.1, EccentricityM: 0.06, ChamberWidthM: 0.08, IronThicknessM: 0.02, WallThicknessM: 0.015},
		{RotorCount: 2, GeneratingRadM: 0.1, EccentricityM: 0.015, ChamberWidthM: 0, IronThicknessM: 0.02, WallThicknessM: 0.015},
	}
	for i, spec := range bad {
		if _, err := NewRotaryBlock(spec); !errors.Is(err, ErrInvalidRotaryBlock) {
			t.Errorf("case %d: got %v, want ErrInvalidRotaryBlock", i, err)
		}
	}
}
