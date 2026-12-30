// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// inEitherOrder does something with a rod 12 mm across and a sleeve 7 mm long about the same
// line: with the rod as the first part, and then with the sleeve.
func inEitherOrder(t testing.TB, limit, outer, inner float64, do func(got told, sleeve string)) {
	t.Helper()
	rod := rodOf(t, maths.V(0, 0.2, 0), 0.006, 0)
	sleeve := rodOf(t, maths.V(0, 0.0035, 0), outer, inner)
	do(overlapAt(t, limit, rod, sleeve, maths.Vec{}, maths.ZAxis), "b")
	do(overlapAt(t, limit, sleeve, rod, maths.Vec{}, maths.ZAxis), "a")
}

// TestAThinWallThatIsOnlyATightFitPasses
//
//	tests: SeamOverlapCriterion, overlap.held
//	behaviour: a wall of 1 mm, up to 0.9 mm too tight on its rod, passes at a limit of 1.6 mm
//	added: 2026-12-28
//
//	ft:id=warp.seam.tight_fit_is_held_to_its_thickness
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAThinWallThatIsOnlyATightFitPasses(t *testing.T) {
	t.Parallel()
	for _, tight := range []float64{0.0002, 0.0004, 0.0009} {
		inEitherOrder(t, 0.0016, 0.007-tight, 0.006-tight, func(got told, _ string) {
			if got.found.Code != "" {
				t.Errorf("%g mm too tight, at a limit of 1.6: %s", tight*1000, got.found.Message)
			}
		})
		// Held to a finer limit it's told of, by its thickness, though it's 12 mm from clear.
		inEitherOrder(t, 0.0001, 0.007-tight, 0.006-tight, func(got told, _ string) {
			held := got.found.Measurement
			if held.Quantity != "overlap-depth" || math.Abs(held.Measured-tight) > 2e-6 ||
				got.found.Remedy.Value < 0.012 {
				t.Errorf("%g mm too tight is held to %+v, and to move %+v", tight*1000, held,
					got.found.Remedy)
			}
			if !strings.HasSuffix(got.found.Message, ", which is how thick the piece they "+
				"share is: only a face of each is inside the other") {
				t.Errorf("%g mm too tight is told: %s", tight*1000, got.found.Message)
			}
		})
	}
}

// TestAThinWallThatIsSunkIsHeldToItsMove
//
//	tests: SeamOverlapCriterion, overlap.held, line.sunk
//	behaviour: a wall of 1 mm all inside its rod, or flush with it, is found at a limit of 1.6 mm
//	anti-test of: TestAThinWallThatIsOnlyATightFitPasses
//	added: 2026-12-28
//
//	ft:id=warp.seam.sunk_wall_is_held_to_its_move
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAThinWallThatIsSunkIsHeldToItsMove(t *testing.T) {
	t.Parallel()
	// Faces that lie in each other are as good as flush, whichever is a nanometre the further out.
	for _, outer := range []float64{0.0059, 0.006 - 1e-9, 0.006, 0.006 + 1e-9} {
		inEitherOrder(t, 0.0016, outer, outer-0.001, func(got told, sleeve string) {
			held := got.found.Measurement
			if held.Quantity != "move-to-clear" || math.Abs(held.Measured-(0.006+outer)) > 2e-4 ||
				held.Measured != got.found.Remedy.Value || !held.Violated() {
				t.Errorf("a wall out to %g mm in a rod of 6 is held to %+v", outer*1000, held)
			}
			other := map[string]string{"a": "b", "b": "a"}[sleeve]
			if !strings.HasSuffix(got.found.Message, ", which is how far one must move to be "+
				"clear: \""+sleeve+"\" has all 1.00 mm of its thickness inside \""+other+"\"") {
				t.Errorf("a wall out to %g mm in a rod of 6 is told: %s", outer*1000,
					got.found.Message)
			}
		})
	}
}

// TestASunkWallThatCannotBeMeasuredIsFound
//
//	tests: SeamOverlapCriterion, clash.boxesApart
//	behaviour: a wall of 1 mm, sunk where no line can be measured, is found at a limit of 1.6 mm
//	added: 2026-12-28
//
//	ft:id=warp.seam.unmeasured_wall_is_found
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASunkWallThatCannotBeMeasuredIsFound(t *testing.T) {
	t.Parallel()
	ball, wall := ballOf(t, 0.4), rodOf(t, maths.V(0, 0.1, 0), 0.05, 0.049)
	for _, part := range []float64{1, 0.25, 0.05, 0.02} {
		got := overlapAt(t, 0.0016, timid{ball, part}, timid{wall, part}, maths.Vec{}, maths.ZAxis)
		// It is 0.45 m to the side, and going by the boxes it is no more than that.
		if held := got.found.Measurement; held.Measured < 0.4 || held.Measured > 0.5 {
			t.Errorf("a wall that owns up to %g of its distance is held to %+v", part, held)
		}
	}
}

// TestAWallThatCannotBeMeasuredAndIsClearPasses
//
//	tests: SeamOverlapCriterion
//	behaviour: the same wall about the ball, and not in it, is clear though their boxes are not
//	anti-test of: TestASunkWallThatCannotBeMeasuredIsFound
//	added: 2026-12-28
//
//	ft:id=warp.seam.unmeasured_wall_is_clear
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWallThatCannotBeMeasuredAndIsClearPasses(t *testing.T) {
	t.Parallel()
	ball, wall := ballOf(t, 0.4), rodOf(t, maths.V(0, 0.1, 0), 0.402, 0.401)
	for _, part := range []float64{1, 0.25, 0.05, 0.02} {
		got := overlapAt(t, 0, timid{ball, part}, timid{wall, part}, maths.Vec{}, maths.ZAxis)
		if got.found.Code != "" {
			t.Errorf("a wall that owns up to %g of its distance: %s", part, got.found.Message)
		}
	}
}

// plateInBall is what is found of a ball 120 mm across and a plate 1 mm thick, with the ball as
// the first part and then the plate, and how deep in the ball the plate's nearest point lies.
func plateInBall(t testing.TB, limit float64, at, facing maths.Vec) (both [2]told, deep float64) {
	t.Helper()
	half := maths.V(0.03, 0.0005, 0.06)
	ball, plate := ballOf(t, 0.06), block(t, half)
	mate, err := NewMateFrame("there", at, facing, maths.Up, 0)
	if err != nil {
		t.Fatal(err)
	}
	middle := mate.ToLocal(maths.Vec{}) // of the ball, as the plate has it
	nearest := maths.V(min(max(middle.X, -half.X), half.X), min(max(middle.Y, -half.Y), half.Y),
		min(max(middle.Z, -half.Z), half.Z))
	both[0] = overlapAt(t, limit, ball, plate, at, facing)
	both[1] = overlapAt(t, limit, plate, ball, middle, maths.ZAxis)
	return both, 0.06 - middle.Sub(nearest).Len()
}

// TestAPlateSunkInABallMovesAsFarAsItIsDeep
//
//	tests: clash.tip, overlapOfParts
//	behaviour: a plate in a ball is told to go straight out, by how deep its nearest point lies
//	added: 2026-12-28
//
//	ft:id=warp.seam.moves_as_far_as_its_tip_is_deep
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateSunkInABallMovesAsFarAsItIsDeep(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ at, facing maths.Vec }{
		{maths.V(0.05, 0.02, 0.08), maths.V(1, 0.5, 0.3)},  // 23 mm deep
		{maths.V(0.05, 0.035, 0.03), maths.V(1, 0.5, 0.3)}, // 51
		{maths.V(0.08, 0.02, 0), maths.ZAxis},              // 6.3
		{maths.V(0.08, 0.035, 0.08), maths.V(0.4, 0, 1)},   // 2.2
	} {
		both, deep := plateInBall(t, 0.0016, c.at, c.facing)
		for i, got := range both {
			if got.found.Code == "" || math.Abs(got.move-deep) > 0.04*deep {
				t.Errorf("a plate at %v, part %d, %.2f mm deep, is told to move %.2f mm",
					c.at, 2-i, deep*1000, got.move*1000)
			}
		}
	}
}

// TestAPlateThatOnlyComesNearABallIsClear
//
//	tests: overlapOfParts
//	behaviour: a plate that stops 0.1 mm short of a ball shares nothing with it, at any limit
//	anti-test of: TestAPlateSunkInABallMovesAsFarAsItIsDeep
//	added: 2026-12-28
//
//	ft:id=warp.seam.plate_near_a_ball_is_clear
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPlateThatOnlyComesNearABallIsClear(t *testing.T) {
	t.Parallel()
	both, deep := plateInBall(t, 0, maths.V(0.01, 0.0606, 0.02), maths.ZAxis)
	if math.Abs(deep+0.0001) > 1e-9 {
		t.Fatalf("the plate is %g mm deep, want 0.1 short", deep*1000)
	}
	for _, got := range both {
		if got.found.Code != "" {
			t.Error(got.found.Message)
		}
	}
}
