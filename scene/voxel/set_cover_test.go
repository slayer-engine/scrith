package voxel

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// TestASetAtHomeAnswersForItsGrid
//
//	tests: Set.Bounds, Set.Distance, Set.Paint
//	behaviour: a voxset's box, distance and paint are its grid's
//	added: 2026-12-10
func TestASetAtHomeAnswersForItsGrid(t *testing.T) {
	g := pair(t)
	set := Set{Grid: g}
	point := maths.V(.3, .2, .1)
	if set.Bounds() != g.Bounds() || set.Distance(point) != g.Distance(point) {
		t.Error("a voxset at home has a box or distance of its own")
	}
	if set.Paint().At(point) != g.Paint().At(point) {
		t.Error("a voxset at home is painted differently from its grid")
	}
}

// TestAMovedSetIsNearerItsVoxelsThanItsGridWas
//
//	tests: Set.Tick, Apart.Distance
//	behaviour: apart, the gap's middle is half a voxel from the nearest, where in the grid it was inside
//	anti-test of: TestASetAtHomeAnswersForItsGrid
//	added: 2026-12-10
func TestAMovedSetIsNearerItsVoxelsThanItsGridWas(t *testing.T) {
	g := pair(t)
	apart := (Set{Grid: g, Motion: outward}).Tick(time.Second).(*Apart)
	if g.Distance(maths.Vec{}) > 0 || math.Abs(apart.Distance(maths.Vec{})-.5) > 1e-9 {
		t.Errorf("distance at the middle is %v at home and %v apart, want 0.5",
			g.Distance(maths.Vec{}), apart.Distance(maths.Vec{}))
	}
}

// TestASetForgetsItsOldestMomentWhenItHoldsTooMany
//
//	tests: Set.Tick
//	behaviour: past the moments it remembers, the oldest is moved again when asked for
//	added: 2026-12-10
func TestASetForgetsItsOldestMomentWhenItHoldsTooMany(t *testing.T) {
	asked := 0
	set := NewSet(pair(t), countedOutward(&asked))
	for step := 1; step <= rememberedMoments+1; step++ {
		set.Tick(time.Duration(step) * 100 * time.Millisecond)
	}
	asked = 0
	set.Tick(100 * time.Millisecond)
	if asked == 0 {
		t.Error("the oldest moment was still remembered past the limit")
	}
}

// TestASetKeepsItsRecentMoments
//
//	tests: Set.Tick
//	behaviour: the latest moment asked for is not moved again
//	anti-test of: TestASetForgetsItsOldestMomentWhenItHoldsTooMany
//	added: 2026-12-10
func TestASetKeepsItsRecentMoments(t *testing.T) {
	asked := 0
	set := NewSet(pair(t), countedOutward(&asked))
	for step := 1; step <= rememberedMoments+1; step++ {
		set.Tick(time.Duration(step) * 100 * time.Millisecond)
	}
	asked = 0
	set.Tick(time.Duration(rememberedMoments+1) * 100 * time.Millisecond)
	if asked != 0 {
		t.Errorf("the latest moment was moved again, %d asks", asked)
	}
}

// TestApartNormalsFollowTheCutOrTheNearestFace
//
//	tests: Apart.Normal
//	behaviour: on a cut face the normal is the cut's, and on a cube's top it is up
//	added: 2026-12-10
func TestApartNormalsFollowTheCutOrTheNearestFace(t *testing.T) {
	g := pair(t)
	g.SetKind(1, 0, 0, Wedge(0, 2, 1, 1))
	apart := (Set{Grid: g, Motion: outward}).Tick(time.Second).(*Apart)
	cut := cuts[Wedge(0, 2, 1, 1)]
	onCut := maths.V(1, 0, 0).Add(cut.Normal.Scale(cut.Offset))
	if n := apart.Normal(onCut); n.Sub(cut.Normal).Len() > 1e-9 {
		t.Errorf("on the cut the normal is %v, want %v", n, cut.Normal)
	}
	if n := apart.Normal(maths.V(-1, .5, 0)); n.Sub(maths.YAxis).Len() > 1e-9 {
		t.Errorf("on the top of a cube the normal is %v", n)
	}
}
