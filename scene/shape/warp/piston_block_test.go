package warp

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestPistonBlockSupportsPolygonOpposedBoxerWAndV5
//
//	tests: NewPistonBlock, NewPolygonOpposedBlock, NewBoxerWBlock, PistonBlock.Cylinders, PistonBlock.Frames
//	behaviour: builds 7-crank opposed polygon, boxer-W24, and V5 MotoGP layouts with exported frames
//	added: 2026-12-19
func TestPistonBlockSupportsPolygonOpposedBoxerWAndV5(t *testing.T) {
	// 7-crank heptagonal opposed-piston block (generalized Napier Deltic).
	poly, err := NewPolygonOpposedBlock(7, 2, 0.25, 0.08, 0.07, 0.14, 0.11, 0.01)
	if err != nil {
		t.Fatalf("7-crank polygon: %v", err)
	}
	if len(poly.Cylinders()) != 14 {
		t.Fatalf("polygon cyls = %d, want 14", len(poly.Cylinders()))
	}
	for _, c := range poly.Cylinders() {
		if !c.Opposed {
			t.Fatal("expected opposed-piston cylinder in polygon block")
		}
	}
	if _, ok := poly.Frames()["crank-c7-front"]; !ok {
		t.Fatal("missing crank-c7-front frame")
	}

	// Horizontally opposed boxer-W24 (6 cylinders x 4 banks sharing one crank).
	bw24, err := NewBoxerWBlock(6, 15, 15, 0.086, 0.086, 0.15, 0.24, 0.11, 0.01)
	if err != nil {
		t.Fatalf("boxer-W24: %v", err)
	}
	if len(bw24.Cylinders()) != 24 {
		t.Fatalf("boxer-W24 cyls = %d, want 24", len(bw24.Cylinders()))
	}
	if _, ok := bw24.Frames()["bank-right-lower-deck"]; !ok {
		t.Fatal("missing bank-right-lower-deck frame")
	}

	// Asymmetric V5 MotoGP (3 front + 2 rear cylinders at 75.5 deg).
	halfAngle := (75.5 * 0.5) * math.Pi / 180
	v5, err := NewPistonBlock(PistonBlockSpec{
		BoreM:          0.078,
		StrokeM:        0.052,
		RodLengthM:     0.105,
		DeckHeightM:    0.16,
		CylinderPitchM: 0.095,
		WallThicknessM: 0.008,
		Cranks:         []CrankSpec{{Name: "main"}},
		Banks: []BankSpec{
			{Name: "front", CrankA: "main", AngleRad: -halfAngle, Cylinders: 3},
			{Name: "rear", CrankA: "main", AngleRad: halfAngle, Cylinders: 2},
		},
	})
	if err != nil {
		t.Fatalf("V5 MotoGP: %v", err)
	}
	if len(v5.Cylinders()) != 5 {
		t.Fatalf("V5 cyls = %d, want 5", len(v5.Cylinders()))
	}
	if d := v5.Distance(maths.V(2, 0, 0)); !(d > 1.0) {
		t.Fatalf("expected far positive distance, got %v", d)
	}
}

// TestPistonBlockRefusesInvalidTopologyOrDimensions
//
//	tests: NewPistonBlock, NewPolygonOpposedBlock
//	behaviour: missing cranks, self-opposed banks, tight crank spacing, and <3 polygon cranks fail
//	anti-test of: TestPistonBlockSupportsPolygonOpposedBoxerWAndV5
//	added: 2026-12-19
func TestPistonBlockRefusesInvalidTopologyOrDimensions(t *testing.T) {
	if _, err := NewPolygonOpposedBlock(2, 1, 0.2, 0.08, 0.07, 0.14, 0.1, 0.01); !errors.Is(err, ErrInvalidPistonBlock) {
		t.Fatalf("expected ErrInvalidPistonBlock for 2-crank polygon, got %v", err)
	}
	bad := []PistonBlockSpec{
		{BoreM: 0, StrokeM: 0.08, RodLengthM: 0.15, DeckHeightM: 0.2, CylinderPitchM: 0.1, WallThicknessM: 0.01, Cranks: []CrankSpec{{Name: "m"}}, Banks: []BankSpec{{Name: "b", CrankA: "m", Cylinders: 1}}},
		{BoreM: 0.08, StrokeM: 0.08, RodLengthM: 0.15, DeckHeightM: 0.2, CylinderPitchM: 0.1, WallThicknessM: 0.01, Cranks: []CrankSpec{{Name: "m"}}, Banks: []BankSpec{{Name: "b", CrankA: "missing", Cylinders: 1}}},
		{BoreM: 0.08, StrokeM: 0.08, RodLengthM: 0.15, DeckHeightM: 0.2, CylinderPitchM: 0.1, WallThicknessM: 0.01, Cranks: []CrankSpec{{Name: "m"}}, Banks: []BankSpec{{Name: "b", CrankA: "m", CrankB: "m", Cylinders: 1}}},
		{BoreM: 0.08, StrokeM: 0.08, RodLengthM: 0.15, DeckHeightM: 0.2, CylinderPitchM: 0.1, WallThicknessM: 0.01, Cranks: []CrankSpec{{Name: "a", Origin: [2]float64{0, 0}}, {Name: "b", Origin: [2]float64{0.05, 0}}}, Banks: []BankSpec{{Name: "x", CrankA: "a", CrankB: "b", Cylinders: 1}}},
	}
	for i, spec := range bad {
		if _, err := NewPistonBlock(spec); !errors.Is(err, ErrInvalidPistonBlock) {
			t.Errorf("case %d: got %v, want ErrInvalidPistonBlock", i, err)
		}
	}
}
