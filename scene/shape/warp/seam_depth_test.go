// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"pgregory.net/rapid"
)

// counted is a solid that counts how often its distance is asked.
type counted struct {
	Solid
	asked *int
}

// Distance counts the question and passes it on.
func (c counted) Distance(point maths.Vec) float64 {
	*c.asked++
	return c.Solid.Distance(point)
}

// block is a box of the given half sides about its own middle, swept up the Y axis.
func block(t testing.TB, half maths.Vec) Solid {
	t.Helper()
	up := lineThrough(t, maths.ZAxis,
		Knot{Point: maths.V(0, -half.Y, 0), Tangent: maths.V(0, 2*half.Y, 0)},
		Knot{Point: maths.V(0, half.Y, 0), Tangent: maths.V(0, 2*half.Y, 0)})
	solid, err := NewProfileSweep(ProfileSweepSpec{Curve: up,
		StartProfile: RoundedRect{HalfWidth: half.X, HalfHeight: half.Z}})
	if err != nil {
		t.Fatal(err)
	}
	return solid
}

// ballOf is a ball of the given radius about the origin.
func ballOf(t testing.TB, radius float64) Solid {
	t.Helper()
	ball, err := FromShape(shape.Sphere{Radius: radius}, "ball")
	if err != nil {
		t.Fatal(err)
	}
	return ball
}

// rodOf is a round rod through the origin that goes half each way along an axis. It is a ring
// when hole is more than nought.
func rodOf(t testing.TB, half maths.Vec, radius, hole float64) Solid {
	t.Helper()
	up, ends := maths.Up, ClosedEnds
	if half.Unit() == up {
		up = maths.XAxis
	}
	if hole > 0 {
		ends = OpenEnds
	}
	rod, err := NewTube(TubeSpec{Start: half.Neg(), End: half, Up: up, StartRadius: radius,
		InnerStartRadius: hole, Ends: ends})
	if err != nil {
		t.Fatal(err)
	}
	return rod
}

// told is the overlap of two parts and what the criterion says of it. A finding with no code is
// none.
type told struct {
	overlap
	found assess.Finding
	asked int // how often the parts' distances were asked for the finding
}

// overlapOf returns the overlap of a part called a and one called b, the second at a place with
// its own Z axis facing some way, and what is found of it at a limit of a tenth of a millimetre.
func overlapOf(t testing.TB, a, b Solid, at, facing maths.Vec) told {
	t.Helper()
	return overlapAt(t, 0.0001, a, b, at, facing)
}

// overlapAt is overlapOf at another limit, in metres.
func overlapAt(t testing.TB, limit float64, a, b Solid, at, facing maths.Vec) told {
	t.Helper()
	var got told
	here, err := IdentityMate("here")
	if err != nil {
		t.Fatal(err)
	}
	up := maths.Up
	if math.Abs(facing.Unit().Dot(up)) > 0.9 {
		up = maths.XAxis
	}
	there, err := NewMateFrame("there", at, facing, up, 0)
	if err != nil {
		t.Fatal(err)
	}
	group, err := NewSolidGroup(SolidGroupSpec{Name: "g", Parts: []PartSpec{
		{Name: "a", Mate: here, Solid: counted{a, &got.asked}},
		{Name: "b", Mate: there, Solid: counted{b, &got.asked}}}})
	if err != nil {
		t.Fatal(err)
	}
	parts := group.Subject().Parts()
	got.overlap = overlapOfParts(parts[0].Value.(PlacedPart), parts[1].Value.(PlacedPart),
		parts[0].Bounds, parts[1].Bounds)
	got.asked = 0 // from here on
	criterion, err := SeamOverlapCriterion(limit, assess.SeverityViolation)
	if err != nil {
		t.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), group.Subject())
	if err != nil {
		t.Fatal(err)
	}
	if len(found) > 0 {
		got.found = found[0]
	}
	return got
}

// TestAnOverlapSaysHowThickItIsAndHowFarToMove
//
//	tests: SeamOverlapCriterion, line.sunk
//	behaviour: an overlap's thickness, the move that clears it and what is sunk, in either order
//	added: 2026-12-28
//
//	ft:id=warp.seam.thick_and_far
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOverlapSaysHowThickItIsAndHowFarToMove(t *testing.T) {
	t.Parallel()
	table := block(t, maths.V(0.5, 0.02, 0.5))
	cup := block(t, maths.V(0.04, 0.05, 0.04))
	ball, pip := ballOf(t, 0.1), ballOf(t, 0.03)
	rod := rodOf(t, maths.V(0, 0.2, 0), 0.006, 0)
	short := maths.V(0, 0.0035, 0)
	for name, c := range map[string]struct {
		a, b        Solid
		at          maths.Vec
		thick, move float64
		sunk        sunk
	}{
		"a cup set into a table": {table, cup, maths.V(0.1, 0.06, -0.2), 0.01, 0.01, sunkNeither},
		"two balls": {ball, ball, maths.V(0.1, 0.09, 0.07),
			0.2 - math.Sqrt(0.023), 0.2 - math.Sqrt(0.023), sunkNeither},
		"a ball in a table top": {table, ball, maths.V(0.13, 0.105, 0.07),
			0.015, 0.015, sunkNeither},
		// The least way out for the pipe is up and over the block's top face.
		"a thin pipe right through a block": {block(t, maths.V(0.05, 0.05, 0.05)),
			rodOf(t, maths.V(0.3, 0, 0), 0.02, 0.0195), maths.V(0, 0.01, 0.003),
			0.0005, 0.06, sunkSecond},
		"a small ball at the middle of a big one": {ball, pip, maths.V(0, 0, 0),
			0.06, 0.13, sunkSecond},
		"a rod right through a block": {block(t, maths.V(0.03, 0.05, 0.05)), rod,
			maths.V(0.01, 0, 0.004), 0.012, 0.026, sunkSecond},
		// The shortest way for a ring off its rod is sideways, past the whole of it.
		"a ring 1 mm too tight": {rod, rodOf(t, short, 0.0095, 0.005), maths.Vec{},
			0.001, 0.0155, sunkNeither},
		"a ring 0.2 mm too tight": {rod, rodOf(t, short, 0.0095, 0.0058), maths.Vec{},
			0.0002, 0.0155, sunkNeither},
		"two parts clear of each other": {table, cup, maths.V(0, 0.08, 0), 0, 0, sunkUnknown},
		"two parts that only touch":     {table, cup, maths.V(0, 0.07, 0), 0, 0, sunkUnknown},
	} {
		check := func(over told, want sunk) {
			t.Helper()
			if math.Abs(over.thick-c.thick) > 2e-6 {
				t.Errorf("%s: %.4f mm thick, want %.4f", name, over.thick*1000, c.thick*1000)
			}
			if math.Abs(over.move-c.move) > 0.02*c.move+1e-4 {
				t.Errorf("%s: %.3f mm to move, want %.3f", name, over.move*1000, c.move*1000)
			}
			if over.sunk != want {
				t.Errorf("%s: sunk %d, want %d", name, over.sunk, want)
			}
			if over.found.Remedy.Value != over.move {
				t.Errorf("%s: it's told to move %g m, not %g", name, over.found.Remedy.Value, over.move)
			}
			// The thin pipe takes the most: the grid misses its wall, and cells are cut finer for it.
			if over.asked > 1800 {
				t.Errorf("%s: distance asked %d times, more than 1800", name, over.asked)
			}
			t.Logf("%s: %.4f mm thick, %.3f mm to move, in %d asks", name, over.thick*1000,
				over.move*1000, over.asked)
		}
		check(overlapOf(t, c.a, c.b, c.at, maths.ZAxis), c.sunk)
		// The other way round it's the first part that is sunk, and all the rest is the same.
		other := c.sunk
		if other == sunkSecond {
			other = sunkFirst
		}
		check(overlapOf(t, c.b, c.a, c.at.Neg(), maths.ZAxis), other)
	}
}

// TestNoMoveIsLessThanTheOverlapIsThick
//
//	tests: overlapOfParts, SeamOverlapCriterion
//	behaviour: over random pairs of parts the way out is never shorter than their overlap is thick
//	anti-test of: TestAnOverlapSaysHowThickItIsAndHowFarToMove
//	added: 2026-12-28
//
//	ft:id=warp.seam.never_moved_less_than_thick
//	ft:role=property
//	ft:inputs=generated
//	ft:constraints=deterministic
//	ft:objective=none
func TestNoMoveIsLessThanTheOverlapIsThick(t *testing.T) {
	t.Parallel()
	bent, _ := taperedRods["50 to 10 over 100"].bent(t, 0.3)
	parts := []Solid{ballOf(t, 0.05), block(t, maths.V(0.03, 0.05, 0.02)),
		block(t, maths.V(0.08, 0.001, 0.05)), rodOf(t, maths.V(0.01, 0.05, 0.03), 0.012, 0),
		rodOf(t, maths.V(0, 0.02, 0.01), 0.05, 0.04), rodOf(t, maths.V(0.06, 0, 0), 0.02, 0.0195),
		steepWheel(t), bent}
	holds := func(t rapid.TB, over told) {
		t.Helper()
		if !(over.move > over.thick-1e-9) {
			t.Fatalf("%.6f mm thick, and clear after %.6f", over.thick*1000, over.move*1000)
		}
	}
	// The shortest line through where these two are deepest is the way out from the tip.
	holds(t, overlapOf(t, bent, parts[0], maths.V(0.015625, 0.046875, 0.00390625),
		maths.V(1, 1, 0.6)))
	found := 0
	rapid.Check(t, func(rt *rapid.T) {
		a := rapid.SampledFrom(parts).Draw(rt, "a")
		b := rapid.SampledFrom(parts).Draw(rt, "b")
		place, turn := rapid.Float64Range(-0.08, 0.08), rapid.Float64Range(-1, 1)
		over := overlapOf(t, a, b, maths.V(place.Draw(rt, "x"), place.Draw(rt, "y"),
			place.Draw(rt, "z")), maths.V(turn.Draw(rt, "u"), turn.Draw(rt, "v"), 0.6))
		if over.found.Code == "" {
			return
		}
		found++
		holds(rt, over)
	})
	if found < 20 {
		t.Errorf("only %d of the pairs overlapped", found)
	}
}

// TestATightFitIsToldToMakeRoomFirst
//
//	tests: SeamOverlapCriterion
//	behaviour: where a hole is a little too small the hint starts with the fit, and then the move
//	added: 2026-12-28
//
//	ft:id=warp.seam.tight_fit_hint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATightFitIsToldToMakeRoomFirst(t *testing.T) {
	t.Parallel()
	found := overlapOf(t, rodOf(t, maths.V(0, 0.2, 0), 0.006, 0),
		rodOf(t, maths.V(0, 0.0035, 0), 0.0095, 0.005), maths.Vec{}, maths.ZAxis).found
	const starts = "make what goes inside thinner, or the hole wider, by 1.00 mm all round; " +
		"or move \"b\" 15.50 mm towards ("
	if !strings.HasPrefix(found.Hint, starts) ||
		!strings.HasSuffix(found.Hint, "), which takes it off") {
		t.Errorf("a ring 1 mm too tight is told: %s", found.Hint)
	}
}

// TestAPartWithNoHoleForItIsNotToldToWidenOne
//
//	tests: SeamOverlapCriterion
//	behaviour: a wall buried in another part, thin or not, is told to move, trim or fuse
//	anti-test of: TestATightFitIsToldToMakeRoomFirst
//	added: 2026-12-28
//
//	ft:id=warp.seam.buried_wall_hint
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartWithNoHoleForItIsNotToldToWidenOne(t *testing.T) {
	t.Parallel()
	solid := block(t, maths.V(0.05, 0.05, 0.05))
	for name, b := range map[string]Solid{
		"a pipe's wall": rodOf(t, maths.V(0.3, 0, 0), 0.02, 0.0195),
		"a thin rod":    rodOf(t, maths.V(0.3, 0, 0), 0.002, 0),
		"a big block":   block(t, maths.V(0.05, 0.05, 0.05)),
	} {
		found := overlapOf(t, solid, b, maths.V(0, 0.01, 0.003), maths.ZAxis).found
		if !strings.HasPrefix(found.Hint, "move \"b\" ") ||
			!strings.HasSuffix(found.Hint, ", or fuse with SmoothUnion") {
			t.Errorf("%s in a block is told: %s", name, found.Hint)
		}
	}
}

// timid is a solid that owns up to only part of its distance, as many solids have to.
type timid struct {
	Solid
	part float64
}

// Distance is that part of the solid's.
func (s timid) Distance(point maths.Vec) float64 { return s.Solid.Distance(point) * s.part }

// TestAnOverlapOfTimidSolidsIsAsThickAsItIs
//
//	tests: SeamOverlapCriterion
//	behaviour: parts whose distance is only a bound give the same thickness as exact ones
//	added: 2026-12-28
//
//	ft:id=warp.seam.thick_when_only_bounded
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOverlapOfTimidSolidsIsAsThickAsItIs(t *testing.T) {
	t.Parallel()
	ball, ring := ballOf(t, 0.1), rodOf(t, maths.V(0, 0.0035, 0), 0.0095, 0.005)
	rod := rodOf(t, maths.V(0, 0.2, 0), 0.006, 0)
	for _, part := range []float64{1, 0.6, 0.25} {
		shy := timid{ball, part}
		got := overlapOf(t, shy, shy, maths.V(0.1, 0.09, 0.07), maths.ZAxis)
		if want := 0.2 - math.Sqrt(0.023); math.Abs(got.thick-want) > 5e-6 {
			t.Errorf("two balls that own up to %g: %.4f mm, want %.4f", part,
				got.thick*1000, want*1000)
		}
		got = overlapOf(t, rod, timid{ring, part}, maths.Vec{}, maths.ZAxis)
		if math.Abs(got.thick-0.001) > 5e-6 {
			t.Errorf("a tight ring that owns up to %g: %.4f mm, want 1", part, got.thick*1000)
		}
	}
}

// TestAnOverlapNoLineCanMeasureIsHeldToTheirBoxes
//
//	tests: overlapOfParts, clash.boxesApart, overlap.held
//	behaviour: where no line can be measured the move is what takes the two parts' boxes apart
//	anti-test of: TestAnOverlapOfTimidSolidsIsAsThickAsItIs
//	added: 2026-12-28
//
//	ft:id=warp.seam.unmeasured_goes_by_the_boxes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnOverlapNoLineCanMeasureIsHeldToTheirBoxes(t *testing.T) {
	t.Parallel()
	hardly := timid{ballOf(t, 0.4), 0.001} // so little that no march arrives
	for _, c := range []struct{ at, way maths.Vec }{
		{maths.V(0.1, 0, 0), maths.XAxis},
		{maths.V(0.02, -0.1, 0.05), maths.YAxis.Neg()},
		{maths.V(-0.05, 0.03, 0.1), maths.ZAxis},
	} {
		got := overlapOf(t, hardly, hardly, c.at, maths.ZAxis)
		if got.sunk != sunkUnknown || math.Abs(got.move-0.7) > 1e-9 || got.way != c.way {
			t.Errorf("a ball at %v: sunk %d, %g m to move towards %v", c.at, got.sunk, got.move, got.way)
		}
		if got.found.Measurement.Measured != got.move || !strings.HasSuffix(got.found.Message,
			": how thick the piece they share is couldn't be measured") {
			t.Errorf("a ball at %v is held to %g m: %s", c.at, got.found.Measurement.Measured,
				got.found.Message)
		}
	}
}

// TestALineThatMissesAPartReachesNothing
//
//	tests: reachAlong
//	behaviour: a line through a part's box that passes the part by is measured as missing it
//	added: 2026-12-28
//
//	ft:id=warp.seam.line_misses
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALineThatMissesAPartReachesNothing(t *testing.T) {
	t.Parallel()
	ball := shape.Sphere{Radius: 0.1}
	past := maths.V(0.09, 0.09, 0)
	if got := reachAlong(ball.Distance, ball.Bounds(), past, maths.ZAxis); !math.IsInf(got, -1) {
		t.Errorf("a line past a ball reaches %g", got)
	}
	// Behind the place asked from is below nought.
	got := reachAlong(ball.Distance, ball.Bounds(), maths.V(0, 0, 0.3), maths.ZAxis)
	if math.Abs(got+0.2) > 1e-4 {
		t.Errorf("a ball behind reaches %g, want -0.2", got)
	}
}
