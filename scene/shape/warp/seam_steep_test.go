// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// steepWheel is an impeller swept so far back that its distance is a fifth of the true one.
func steepWheel(t testing.TB) Solid {
	t.Helper()
	wheel, err := NewImpeller(ImpellerSpec{HubRadius: 0.02, TipRadius: 0.05, AxialWidth: 0.03,
		BladeCount: 6, BladeThickness: 0.002, SweepAngle: 2})
	if err != nil {
		t.Fatal(err)
	}
	return wheel
}

// TestASeamOverlapBetweenSteepSolidsIsFound
//
//	tests: SeamOverlapCriterion
//	behaviour: hubs sunk 4 to 7 mm into each other are found, though blades nearer the grid crowd it
//	added: 2026-12-28
//
//	ft:id=warp.seam.steep_overlap_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASeamOverlapBetweenSteepSolidsIsFound(t *testing.T) {
	t.Parallel()
	wheel := steepWheel(t)
	// How deep the deepest shared place is, asked at 48 places along each side.
	for _, c := range []struct {
		at   maths.Vec
		deep float64
	}{
		{maths.V(-0.0037, -0.0206, 0.0096), 0.0050},
		{maths.V(-0.0178, -0.0037, 0.0060), 0.0066},
		{maths.V(0.0204, 0.0051, -0.0055), 0.0057},
		{maths.V(0.0021, -0.0232, -0.0090), 0.0045},
	} {
		// A ball that lies in both is as wide as that, whichever way one goes through it.
		got := overlapOf(t, wheel, wheel, c.at, maths.ZAxis)
		thick, move := got.thick, got.move
		if thick < 2*c.deep || move < thick || move > 0.1 {
			t.Errorf("at %v: %.2f mm thick and %.2f to move, want %.2f at least and 100 at most",
				c.at, thick*1000, move*1000, 2000*c.deep)
		}
	}
}

// TestSteepSolidsClearOfEachOtherOverlapNothing
//
//	tests: SeamOverlapCriterion
//	behaviour: two impellers whose boxes meet at a corner and whose blades don't are reported clear
//	anti-test of: TestASeamOverlapBetweenSteepSolidsIsFound
//	added: 2026-12-28
//
//	ft:id=warp.seam.steep_and_clear
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestSteepSolidsClearOfEachOtherOverlapNothing(t *testing.T) {
	t.Parallel()
	wheel := steepWheel(t)
	if got := overlapOf(t, wheel, wheel, maths.V(0.08, 0.08, 0), maths.ZAxis).found; got.Code != "" {
		t.Errorf("wheels 113 mm apart: %s", got.Message)
	}
}
