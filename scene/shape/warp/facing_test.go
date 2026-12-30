// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// bar is a section with flat sides and round corners.
func bar(wide, high, corner float64) RoundedRect {
	return RoundedRect{HalfWidth: wide, HalfHeight: high, CornerRadius: corner}
}

// leaning are sections that make a wall lean along its line: by a taper, a twist, or both.
var leaning = map[string]ProfileSweepSpec{
	"a tapered rod": {StartProfile: round(0.05), EndProfile: round(0.01)},
	"a twisted bar": {StartProfile: bar(0.03, 0.01, 0.003), Twist: 0.35},
	"a tapered bar": {StartProfile: bar(0.03, 0.03, 0.01),
		EndProfile: bar(0.01, 0.01, 0.003)},
	"a tapered, twisted bar": {StartProfile: bar(0.03, 0.01, 0.003),
		EndProfile: bar(0.02, 0.015, 0.008), Twist: -0.5},
	"a bar turned by a radian": {StartProfile: bar(0.03, 0.01, 0.003), Twist: 1},
}

// asNear is how many degrees off a facing can be before these tests can tell: a finite difference
// blurs the join of a flat side and a round corner by about a thousandth.
const asNear = 0.005

// even are sections that go along a line without changing.
var even = map[string]ProfileSweepSpec{
	"an even rod": {StartProfile: round(0.03)},
	"an even bar": {StartProfile: bar(0.03, 0.02, 0.01)},
}

// straightUp is a line 100 mm long along Z.
func straightUp(t testing.TB) *Curve {
	return lineThrough(t, maths.XAxis,
		Knot{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 0.1)},
		Knot{Point: maths.V(0, 0, 0.1), Tangent: maths.V(0, 0, 0.1)})
}

// tightBend is a line that turns through a right angle in 280 mm.
func tightBend(t testing.TB) *Curve {
	return lineThrough(t, maths.YAxis,
		Knot{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 0.3)},
		Knot{Point: maths.V(0.15, 0, 0.2), Tangent: maths.V(0.3, 0, 0)})
}

// facesOff sweeps a section along line and returns the most degrees that its wall is said to
// face away from the way its distance grows, over places all along it and all round.
func facesOff(t testing.TB, line *Curve, spec ProfileSweepSpec) float64 {
	t.Helper()
	spec.Curve = line
	solid, err := NewProfileSweep(spec)
	if err != nil {
		t.Fatal(err)
	}
	var worst float64
	for share := 0.04; share < 0.97; share += 0.08 {
		for turn := range 40 {
			on, _ := wallAt(t, solid, line, share, float64(turn)*math.Pi/20)
			said := solid.Surface(on)
			if said.Feature != FeatureOuter {
				t.Fatalf("%g along is %q", share, said.Feature)
			}
			apart := said.Normal.Sub(outwards(solid, on)).Len()
			worst = max(worst, 2*math.Asin(apart/2)/maths.Degree)
		}
	}
	return worst
}

// TestAStraightWallFacesTheWayItsDistanceGrows
//
//	tests: ProfileSweep.Surface
//	behaviour: on a straight line a wall that tapers or twists faces just where its distance grows
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.straight_wall_faces_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAStraightWallFacesTheWayItsDistanceGrows(t *testing.T) {
	t.Parallel()
	for name, spec := range leaning {
		if off := facesOff(t, straightUp(t), spec); off > asNear {
			t.Errorf("%s faces %.4f degrees off", name, off)
		}
	}
}

// TestAStraightWallThatNeitherTapersNorTwistsDoesNotLean
//
//	tests: ProfileSweep.Surface, ProfileSweep.Normal
//	behaviour: with no taper and no twist nothing of a straight wall's facing goes along its line
//	anti-test of: TestAStraightWallFacesTheWayItsDistanceGrows
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.even_wall_does_not_lean
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAStraightWallThatNeitherTapersNorTwistsDoesNotLean(t *testing.T) {
	t.Parallel()
	line := straightUp(t)
	for name, spec := range even {
		spec.Curve = line
		solid, err := NewProfileSweep(spec)
		if err != nil {
			t.Fatal(err)
		}
		for turn := range 40 {
			on, _ := wallAt(t, solid, line, 0.3, float64(turn)*math.Pi/20)
			if got := solid.Normal(on); got.Z != 0 {
				t.Errorf("%s leans %g along its line", name, got.Z)
			}
		}
	}
}

// TestALeaningWallOnATightBendFacesNearlyRight
//
//	tests: ProfileSweep.Surface
//	behaviour: on a tight bend a wall that tapers or twists faces within a degree and a half
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.bent_wall_faces_nearly_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALeaningWallOnATightBendFacesNearlyRight(t *testing.T) {
	t.Parallel()
	for name, most := range map[string]float64{"a tapered bar": 0.7,
		"a bar turned by a radian": 1.5} {
		if off := facesOff(t, tightBend(t), leaning[name]); off > most {
			t.Errorf("%s faces %.2f degrees off, more than %g", name, off, most)
		}
	}
}

// TestABendAloneDoesNotTurnAWall
//
//	tests: ProfileSweep.Surface
//	behaviour: on the same bend a wall with no taper and no twist faces just where it should
//	anti-test of: TestALeaningWallOnATightBendFacesNearlyRight
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.even_bent_wall_faces_out
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABendAloneDoesNotTurnAWall(t *testing.T) {
	t.Parallel()
	for name, spec := range even {
		if off := facesOff(t, tightBend(t), spec); off > asNear {
			t.Errorf("%s faces %.4f degrees off", name, off)
		}
	}
}
