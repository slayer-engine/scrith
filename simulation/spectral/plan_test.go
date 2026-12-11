package spectral

import (
	"math"
	"slices"
	"testing"
)

// planValues is a fixed, unremarkable input for a four by two grid.
func planValues() []complex128 {
	return []complex128{1, 2i, -3, 4 + 1i, 0.5, -2i, 7, 1 - 1i}
}

// TestPlanTransformsAreThePackageTransforms
//
//	tests: NewPlan, Plan.Forward, Plan.Inverse, Plan.Cells
//	behaviour: a plan of a valid shape transforms exactly as Forward and Inverse do, and counts its cells
//	added: 2026-12-10
//
// The plan is the shape checked once; its transforms hold no check of
// their own, so equal results show the checks were all the shape's.
func TestPlanTransformsAreThePackageTransforms(test *testing.T) {
	grid := shape(4, 2)
	plan, err := NewPlan(grid)
	if err != nil || plan.Cells() != 8 {
		test.Fatalf("NewPlan gave (%v, %v), want 8 cells", plan, err)
	}
	values := planValues()
	forward, err := Forward(grid, values)
	if err != nil || !slices.Equal(plan.Forward(values), forward) {
		test.Fatalf("plan Forward differs from Forward (%v)", err)
	}
	inverse, err := Inverse(grid, values)
	if err != nil || !slices.Equal(plan.Inverse(values), inverse) {
		test.Fatalf("plan Inverse differs from Inverse (%v)", err)
	}
	if !slices.Equal(values, planValues()) {
		test.Fatal("a plan transform changed its input")
	}
}

// TestNewPlanRefusesAnInvalidShape
//
//	tests: NewPlan
//	behaviour: a shape that is not a power of two, has no budget or is over budget gives no plan
//	anti-test of: TestPlanTransformsAreThePackageTransforms
//	added: 2026-12-10
func TestNewPlanRefusesAnInvalidShape(test *testing.T) {
	for _, grid := range []Shape{
		{Width: 3, Height: 4, MaxCells: 12},
		{Width: 4, Height: 1, MaxCells: 4},
		{Width: 4, Height: 4, MaxCells: 0},
		{Width: 4, Height: 4, MaxCells: 15},
	} {
		if plan, err := NewPlan(grid); err == nil || plan != nil {
			test.Errorf("NewPlan(%+v) gave (%v, %v)", grid, plan, err)
		}
	}
}

// TestPlanCheckRefusesWrongCountsAndNonFiniteValues
//
//	tests: Plan.Check
//	behaviour: values of another count, or with a NaN or an infinity in either part, are refused
//	anti-test of: TestPlanTransformsAreThePackageTransforms
//	added: 2026-12-10
func TestPlanCheckRefusesWrongCountsAndNonFiniteValues(test *testing.T) {
	plan, err := NewPlan(shape(4, 2))
	if err != nil {
		test.Fatal(err)
	}
	if err := plan.Check(planValues()); err != nil {
		test.Fatalf("a valid input was refused: %v", err)
	}
	if plan.Check(planValues()[:7]) == nil {
		test.Fatal("a short input was accepted")
	}
	for _, bad := range []complex128{
		complex(math.NaN(), 0), complex(0, math.Inf(1)),
	} {
		values := planValues()
		values[3] = bad
		if plan.Check(values) == nil {
			test.Fatalf("an input holding %v was accepted", bad)
		}
	}
}

// TestPlanTransformOfAnOverflowingInputIsNotFinite
//
//	tests: Plan.Forward, Plan.Check
//	behaviour: finite values whose sum passes the largest float64 give a result Check refuses
//	anti-test of: TestPlanTransformsAreThePackageTransforms
//	added: 2026-12-10
//
// A plan's transform has no error to return, so the caller who can reach
// an overflow checks the result, as Forward does for its own.
func TestPlanTransformOfAnOverflowingInputIsNotFinite(test *testing.T) {
	plan, err := NewPlan(shape(2, 2))
	if err != nil {
		test.Fatal(err)
	}
	large := 0.75 * math.MaxFloat64
	values := []complex128{complex(large, 0), complex(large, 0), 0, 0}
	if err := plan.Check(values); err != nil {
		test.Fatalf("the finite input was refused: %v", err)
	}
	if plan.Check(plan.Forward(values)) == nil {
		test.Fatal("an overflowed result passed Check")
	}
}
