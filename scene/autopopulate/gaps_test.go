package autopopulate_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/scene/autopopulate"
)

// definition is a valid one-species region that a test then spoils.
func definition() autopopulate.Definition {
	return autopopulate.Definition{Name: "gaps", Seed: 7,
		Bounds: autopopulate.Rect{MaxEast: 200, MaxSouth: 200}, Cell: measure.Metres(100),
		PerHectare: 1, Species: []autopopulate.Species{{Recipe: "oak", Weight: 1}}}
}

// TestDefaultBudgetReadsThePolicyFile
//
//	tests: DefaultBudget
//	behaviour: the shipped policy file gives 65536 cells and 65536 candidates
//	added: 2026-12-09
func TestDefaultBudgetReadsThePolicyFile(t *testing.T) {
	got, err := autopopulate.DefaultBudget()
	if err != nil {
		t.Fatal(err)
	}
	if want := (autopopulate.Budget{Cells: 65536, Candidates: 65536}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// TestNewRefusesBadDefinitions
//
//	tests: New
//	behaviour: each of fifteen ways to spoil a definition is refused
//	added: 2026-12-09
func TestNewRefusesBadDefinitions(t *testing.T) {
	cases := map[string]func(*autopopulate.Definition){
		"blank name":       func(d *autopopulate.Definition) { d.Name = "  " },
		"empty bounds":     func(d *autopopulate.Definition) { d.Bounds.MaxEast = d.Bounds.MinEast },
		"infinite bounds":  func(d *autopopulate.Definition) { d.Bounds.MaxSouth = math.Inf(1) },
		"zero cell":        func(d *autopopulate.Definition) { d.Cell = measure.Metres(0) },
		"negative cell":    func(d *autopopulate.Definition) { d.Cell = measure.Metres(-5) },
		"not a number":     func(d *autopopulate.Definition) { d.Cell = measure.Metres(math.NaN()) },
		"negative density": func(d *autopopulate.Definition) { d.PerHectare = -1 },
		"density not set":  func(d *autopopulate.Definition) { d.PerHectare = math.NaN() },
		"density overflow": func(d *autopopulate.Definition) { d.PerHectare = math.MaxFloat64 },
		"no species":       func(d *autopopulate.Definition) { d.Species = nil },
		"blank recipe":     func(d *autopopulate.Definition) { d.Species = []autopopulate.Species{{Recipe: " ", Weight: 1}} },
		"zero weight":      func(d *autopopulate.Definition) { d.Species = []autopopulate.Species{{Recipe: "oak"}} },
		"nan weight": func(d *autopopulate.Definition) {
			d.Species = []autopopulate.Species{{Recipe: "oak", Weight: math.NaN()}}
		},
		"duplicate recipe": func(d *autopopulate.Definition) {
			d.Species = []autopopulate.Species{{Recipe: "oak", Weight: 1}, {Recipe: "oak", Weight: 2}}
		},
		"weights overflow": func(d *autopopulate.Definition) {
			d.Species = []autopopulate.Species{{Recipe: "oak", Weight: math.MaxFloat64}, {Recipe: "ash", Weight: math.MaxFloat64}}
		},
	}
	for name, spoil := range cases {
		d := definition()
		spoil(&d)
		if got, err := autopopulate.New(d); err == nil || got != nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// TestSelectRefusesBadQueries
//
//	tests: Region.SelectWithUsage
//	behaviour: a missing region, an empty or infinite query and a negative allowance are refused with no selection
//	added: 2026-12-09
func TestSelectRefusesBadQueries(t *testing.T) {
	population := region(t, 1)
	var none *autopopulate.Region
	good := autopopulate.Rect{MaxEast: 100, MaxSouth: 100}
	cases := map[string]func() (autopopulate.Selection, error){
		"nil region": func() (autopopulate.Selection, error) {
			return none.SelectWithUsage(good, autopopulate.Budget{Cells: 99, Candidates: 99})
		},
		"empty query": func() (autopopulate.Selection, error) {
			return population.SelectWithUsage(autopopulate.Rect{}, autopopulate.Budget{Cells: 99, Candidates: 99})
		},
		"infinite query": func() (autopopulate.Selection, error) {
			return population.SelectWithUsage(autopopulate.Rect{MaxEast: math.Inf(1), MaxSouth: 1}, autopopulate.Budget{Cells: 99, Candidates: 99})
		},
		"negative cells": func() (autopopulate.Selection, error) {
			return population.SelectWithUsage(good, autopopulate.Budget{Cells: -1, Candidates: 99})
		},
		"negative candidates": func() (autopopulate.Selection, error) {
			return population.SelectWithUsage(good, autopopulate.Budget{Cells: 99, Candidates: -1})
		},
	}
	for name, call := range cases {
		if got, err := call(); err == nil || !reflect.DeepEqual(got, autopopulate.Selection{}) {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
}

// TestFractionalMeanRoundsRandomly
//
//	tests: Region.SelectWithUsage
//	behaviour: a mean of one and a half per cell gives one or two candidates a cell, one and a half on average
//	added: 2026-12-09
func TestFractionalMeanRoundsRandomly(t *testing.T) {
	d := definition()
	d.Bounds = autopopulate.Rect{MaxEast: 4000, MaxSouth: 4000}
	d.PerHectare = 1.5
	population, err := autopopulate.New(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := population.SelectWithUsage(d.Bounds, autopopulate.Budget{Cells: 1 << 20, Candidates: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	ratio := float64(got.Generated) / float64(got.Cells)
	if got.Generated <= got.Cells || got.Generated >= 2*got.Cells || math.Abs(ratio-1.5) > 0.1 {
		t.Errorf("%d candidates in %d cells, %.3f a cell", got.Generated, got.Cells, ratio)
	}
}

// TestFootprintBeyondTheLatticeIsRefused
//
//	tests: Region.SelectWithUsage
//	behaviour: a footprint too large to number its cells exactly is refused along either axis
//	added: 2026-12-09
func TestFootprintBeyondTheLatticeIsRefused(t *testing.T) {
	big := autopopulate.Budget{Cells: math.MaxInt, Candidates: math.MaxInt}
	for name, bounds := range map[string]autopopulate.Rect{
		"east":  {MaxEast: 1e300, MaxSouth: 100},
		"south": {MaxEast: 100, MaxSouth: 1e300},
	} {
		d := definition()
		d.Cell = measure.Metres(1)
		d.Bounds = bounds
		population, err := autopopulate.New(d)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := population.SelectWithUsage(bounds, big); err == nil || !reflect.DeepEqual(got, autopopulate.Selection{}) {
			t.Errorf("%s: %+v, %v", name, got, err)
		}
	}
}

// TestRootsStayInsideTheirCellFarFromTheOrigin
//
//	tests: Region.SelectWithUsage
//	behaviour: past the draw's resolution, a root is held just inside the cell's far edge, not on it
//	added: 2026-12-09
//
// Held in full: where the spacing of numbers passes the draw's
// resolution, a root is held just inside the cell's far edge, not on it.
func TestRootsStayInsideTheirCellFarFromTheOrigin(t *testing.T) {
	const origin = 1 << 50
	d := definition()
	d.Cell = measure.Metres(1)
	d.PerHectare = 10000
	d.Bounds = autopopulate.Rect{MinEast: origin, MaxEast: origin + 64, MinSouth: 0, MaxSouth: 64}
	population, err := autopopulate.New(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := population.SelectWithUsage(d.Bounds, autopopulate.Budget{Cells: 1 << 20, Candidates: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Roots) < 1000 {
		t.Fatalf("only %d roots", len(got.Roots))
	}
	onEdge := 0
	for _, root := range got.Roots {
		low := float64(root.ID.Column)
		if root.East < low || root.East >= low+1 {
			t.Fatalf("root of cell %d at %v is outside it", root.ID.Column, root.East)
		}
		if root.East == math.Nextafter(low+1, low) {
			onEdge++
		}
	}
	if onEdge == 0 {
		t.Error("no root was held just inside the far edge")
	}
}
