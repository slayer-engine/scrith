package firefront

import (
	"github.com/slayer-engine/scrith/maths"
	"math"
	"testing"
	"time"
)

// TestCoordinatePredicatesAcceptFiniteInput
//
//	tests: finite, pointOK
//	behaviour: nought, the largest number and an ordinary point are finite and a point of them is fine
//	added: 2026-12-10
func TestCoordinatePredicatesAcceptFiniteInput(t *testing.T) {
	if !pointOK(maths.V(1, -2, 3)) || !pointOK(maths.Vec{}) ||
		!finite(-math.MaxFloat64) || !finite(math.MaxFloat64) || !finite(0) {
		t.Fatal("finite input refused")
	}
}

// TestCoordinatePredicatesRejectEachNonfiniteComponent
//
//	tests: finite, pointOK
//	behaviour: an infinity or NaN is not finite, and a point with one in any component is refused
//	anti-test of: TestCoordinatePredicatesAcceptFiniteInput
//	added: 2026-11-09
func TestCoordinatePredicatesRejectEachNonfiniteComponent(t *testing.T) {
	for _, bad := range []float64{math.Inf(-1), math.Inf(1), math.NaN()} {
		if finite(bad) {
			t.Fatal("nonfinite scalar accepted")
		}
		for axis := range 3 {
			p := maths.Vec{}
			switch axis {
			case 0:
				p.X = bad
			case 1:
				p.Y = bad
			case 2:
				p.Z = bad
			}
			if pointOK(p) {
				t.Fatalf("nonfinite component %d accepted", axis)
			}
		}
	}
}

// TestGroupBudgetCountsBirthsAfterEarlierDeaths
//
//	tests: plan.PeakGroups
//	behaviour: a group born as another's window ends does not share it
//	added: 2026-11-09
func TestGroupBudgetCountsBirthsAfterEarlierDeaths(t *testing.T) {
	spec := Spec{Direction: maths.XAxis, Speed: 1, Cell: 1, Duration: time.Second}
	plan, err := New(spec, []Target{{At: maths.Vec{}}, {At: maths.V(1, 0, 10)}})
	if err != nil {
		t.Fatal(err)
	}
	if got := plan.PeakGroups(); got != 1 {
		t.Fatalf("half-open group occupancy %d want 1", got)
	}
}

// TestGroupBudgetCountsABirthInsideAnEarlierWindow
//
//	tests: plan.PeakGroups
//	behaviour: a group born before another's window ends shares it, so the peak is two
//	anti-test of: TestGroupBudgetCountsBirthsAfterEarlierDeaths
//	added: 2026-12-10
func TestGroupBudgetCountsABirthInsideAnEarlierWindow(t *testing.T) {
	spec := Spec{Direction: maths.XAxis, Speed: 1, Cell: 1, Duration: time.Second}
	targets := []Target{{At: maths.Vec{}}, {At: maths.V(1, 0, 10)}, {At: maths.V(1.5, 0, 20)}}
	plan, err := New(spec, targets)
	if err != nil {
		t.Fatal(err)
	}
	if got := plan.PeakGroups(); got != 2 {
		t.Fatalf("overlapping group occupancy %d want 2", got)
	}
}
