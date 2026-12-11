package scrooge

import (
	"math"
	"testing"
)

// TestASurfaceIsFlatWhereItsHeightIsAFootprintWide
//
//	tests: Footprint.FlatFrom
//	behaviour: the distance is where the footprint's width is the surface's height, crest to trough
//	added: 2026-11-21
//
// A finer picture keeps its waves further, and a width the cone starts with
// is taken off what its spread must make up.
func TestASurfaceIsFlatWhereItsHeightIsAFootprintWide(t *testing.T) {
	const reach = 2.5
	fine := Footprint{Spread: 0.002}
	coarse := Footprint{Spread: 0.006}
	started := Footprint{Width: 1, Spread: 0.01}
	for name, row := range map[string]struct {
		cone  Footprint
		reach float64
		want  float64
	}{
		"fine, reach 2.5":  {fine, reach, 2500},
		"coarse, reach 1":  {coarse, 1, 2 / 0.006},
		"fine, reach 1":    {fine, 1, 1000},
		"started 1 m wide": {started, reach, 400},
	} {
		from := row.cone.FlatFrom(row.reach)
		if math.Abs(from-row.want) > 1e-9 {
			t.Errorf("%s: flat from %v, want %v", name, from, row.want)
		}
		width := row.cone.WidthAt(from)
		if math.Abs(width-2*row.reach) > 1e-9 {
			t.Errorf("%s: the footprint is %v wide there, want %v", name,
				width, 2*row.reach)
		}
	}
}

// TestAFootprintAlreadyWideStartsFlat
//
//	tests: Footprint.FlatFrom
//	behaviour: a footprint that starts as wide as the surface is tall, or wider, is flat from the start
//	anti-test of: TestASurfaceIsFlatWhereItsHeightIsAFootprintWide
//	added: 2026-11-21
//
// It is never flat before the start.
func TestAFootprintAlreadyWideStartsFlat(t *testing.T) {
	if from := (Footprint{Width: 5, Spread: 0.01}).FlatFrom(2.5); from != 0 {
		t.Fatalf("flat from %v, want 0", from)
	}
	if from := (Footprint{Width: 9, Spread: 0.01}).FlatFrom(2.5); from != 0 {
		t.Fatalf("flat from %v, want 0", from)
	}
}

// TestARayWithNoSpreadIsNeverFlat
//
//	tests: Footprint.FlatFrom
//	behaviour: a footprint that does not widen, or narrows, or is not a number, never reaches the height
//	anti-test of: TestASurfaceIsFlatWhereItsHeightIsAFootprintWide
//	added: 2026-11-21
//
// So nothing is taken flat by a caller that gave no footprint.
func TestARayWithNoSpreadIsNeverFlat(t *testing.T) {
	for _, cone := range []Footprint{{}, {Spread: -1}, {Spread: math.NaN()}} {
		if from := cone.FlatFrom(2.5); !math.IsInf(from, 1) {
			t.Fatalf("%+v is flat from %v, want never", cone, from)
		}
	}
}

// TestASurfaceWithNoHeightIsFlatEverywhere
//
//	tests: Footprint.FlatFrom
//	behaviour: a reach of nought is the plane, flat from the start
//	anti-test of: TestASurfaceIsFlatWhereItsHeightIsAFootprintWide
//	added: 2026-11-21
func TestASurfaceWithNoHeightIsFlatEverywhere(t *testing.T) {
	if from := (Footprint{Spread: 0.002}).FlatFrom(0); from != 0 {
		t.Fatalf("flat from %v, want 0", from)
	}
}
