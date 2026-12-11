package voxel

import (
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// checkerboard is a grid of side cubes each way with every second cube
// filled, the pattern that gives a surface its most faces.
func checkerboard(t *testing.T, side int) *Grid {
	t.Helper()
	g, err := New(maths.V(float64(side), float64(side), float64(side)), 1)
	if err != nil {
		t.Fatal(err)
	}
	for z := range side {
		for y := range side {
			for x := range side {
				if (x+y+z)%2 == 0 {
					g.Set(x, y, z, 1)
				}
			}
		}
	}
	return g
}

// TestACheckerboardTooFineForASurfaceIsRefused
//
//	tests: Grid.Surface, Grid.FittedSurface
//	behaviour: a checkerboard needing more rectangles or triangles than the limit is refused, flat or fitted
//	added: 2026-12-10
//
// The limits are taken by the two builders, so a checkerboard of six cubes
// a side overflows them where one of 64, over half a million rectangles
// and 530 MB, once did.
func TestACheckerboardTooFineForASurfaceIsRefused(t *testing.T) {
	g := checkerboard(t, 6)
	if _, err := g.surface(10, shapeGroups{}); err == nil {
		t.Error("a flat surface past the rectangle limit was made")
	}
	if _, err := g.fitted(0.5, nil, 3*mostCubeFaces); err == nil {
		t.Error("a fitted surface past the triangle limit was made")
	}
}

// TestASmallCheckerboardHasASurface
//
//	tests: Grid.Surface, Grid.FittedSurface
//	behaviour: a checkerboard of six cubes a side has both surfaces
//	anti-test of: TestACheckerboardTooFineForASurfaceIsRefused
//	added: 2026-12-10
func TestASmallCheckerboardHasASurface(t *testing.T) {
	g := checkerboard(t, 6)
	if _, err := g.Surface(); err != nil {
		t.Errorf("the flat surface of a small checkerboard: %v", err)
	}
	if _, err := g.FittedSurface(0.5); err != nil {
		t.Errorf("the fitted surface of a small checkerboard: %v", err)
	}
}

// strip is a grid of three cubes along x with the first and third filled.
func strip(t *testing.T, middle Voxel) *Grid {
	t.Helper()
	g, err := New(maths.V(3, 1, 1), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.Set(0, 0, 0, 1)
	g.Set(1, 0, 0, middle)
	g.Set(2, 0, 0, 1)
	return g
}

// apartOf is a grid's voxels moved by the motion a second in.
func apartOf(g *Grid, motion Motion) *Apart {
	return (Set{Grid: g, Motion: motion}).Tick(time.Second).(*Apart)
}

// farApart puts every voxel four of its middles out from the middle of
// the set, so that a gap of empty index cells opens between them.
func farApart(home Home, _ time.Duration) Pose {
	return Pose{Offset: home.Middle.Scale(4)}
}

// TestASetApartLeavesOutItsEmptyCells
//
//	tests: Set.Tick
//	behaviour: a grid with an empty cell has a voxel apart for each filled cell and none for the empty
//	added: 2026-12-10
func TestASetApartLeavesOutItsEmptyCells(t *testing.T) {
	if got := len(apartOf(strip(t, Empty), outward).voxels); got != 2 {
		t.Errorf("a strip of two filled cubes has %d voxels apart", got)
	}
}

// TestASetApartHasAVoxelForEveryFilledCell
//
//	tests: Set.Tick
//	behaviour: a grid of three filled cells has three voxels apart
//	anti-test of: TestASetApartLeavesOutItsEmptyCells
//	added: 2026-12-10
func TestASetApartHasAVoxelForEveryFilledCell(t *testing.T) {
	if got := len(apartOf(strip(t, 1), outward).voxels); got != 3 {
		t.Errorf("a strip of three filled cubes has %d voxels apart", got)
	}
}

// TestARayThatMissesTheBoxOfAnApartSetMeetsNothing
//
//	tests: Apart.Hit
//	behaviour: a ray parallel to an axis outside the set's box, or slanting through a gap, meets nothing
//	added: 2026-12-10
func TestARayThatMissesTheBoxOfAnApartSetMeetsNothing(t *testing.T) {
	apart := apartOf(pair(t), outward)
	above := maths.Ray{At: maths.V(-5, 5, 0), Dir: maths.XAxis}
	if _, hit := apart.Hit(above, 0, 20); hit {
		t.Error("a ray above the set's box met a voxel")
	}
	slant := maths.Ray{At: maths.V(0, -3, -3),
		Dir: maths.V(0.1, 0.9, 1).Unit()}
	if at, hit := apart.Hit(slant, 0, 20); hit {
		t.Errorf("a ray slanting through the gap met a voxel at %v", at)
	}
}

// TestARayAlongTheSetMeetsTheFirstVoxel
//
//	tests: Apart.Hit
//	behaviour: a ray along x through the set's middle meets the first voxel at its near face
//	anti-test of: TestARayThatMissesTheBoxOfAnApartSetMeetsNothing
//	added: 2026-12-10
func TestARayAlongTheSetMeetsTheFirstVoxel(t *testing.T) {
	apart := apartOf(pair(t), outward)
	along := maths.Ray{At: maths.V(-5, 0, 0), Dir: maths.XAxis}
	at, hit := apart.Hit(along, 0, 20)
	if !hit || at < 3.499 || at > 3.501 {
		t.Errorf("the ray met %v, %v; want a voxel 3.5 along", at, hit)
	}
}

// TestApartNormalInAnEmptyPartOfTheSetIsNone
//
//	tests: Apart.Normal
//	behaviour: a point in the gap that the motion opened, in cells no voxel reaches, has the zero normal
//	anti-test of: TestApartNormalsFollowTheCutOrTheNearestFace
//	added: 2026-12-10
func TestApartNormalInAnEmptyPartOfTheSetIsNone(t *testing.T) {
	apart := apartOf(pair(t), farApart)
	if got := apart.Normal(maths.Vec{}); got != (maths.Vec{}) {
		t.Errorf("the normal in the gap is %v; want none", got)
	}
}

// TestApartNormalOnAVoxelTopIsUp
//
//	tests: Apart.Normal
//	behaviour: a point on the top of a voxel moved far from its home has the up normal
//	anti-test of: TestApartNormalInAnEmptyPartOfTheSetIsNone
//	added: 2026-12-10
func TestApartNormalOnAVoxelTopIsUp(t *testing.T) {
	apart := apartOf(pair(t), farApart)
	if got := apart.Normal(maths.V(-2.5, 0.5, 0)); got.Sub(maths.YAxis).Len() > 1e-9 {
		t.Errorf("the normal on a voxel's top is %v; want up", got)
	}
}

// TestWedgesOfEachPairOfSignsAreFourKinds
//
//	tests: Wedge
//	behaviour: the four sign pairs of a wedge along one edge are four different kinds
//	added: 2026-12-10
func TestWedgesOfEachPairOfSignsAreFourKinds(t *testing.T) {
	seen := map[Kind]bool{}
	for _, signA := range []float64{1, -1} {
		for _, signB := range []float64{1, -1} {
			seen[Wedge(0, 2, signA, signB)] = true
		}
	}
	if len(seen) != 4 {
		t.Errorf("the four sign pairs gave %d kinds", len(seen))
	}
}

// TestWedgesOfTheSameSignsAreTheSameKind
//
//	tests: Wedge
//	behaviour: a wedge asked for twice with the same signs is the same kind, and another edge is another kind
//	anti-test of: TestWedgesOfEachPairOfSignsAreFourKinds, TestEveryKindIsDistinct
//	added: 2026-12-10
func TestWedgesOfTheSameSignsAreTheSameKind(t *testing.T) {
	first, again := Wedge(0, 2, -1, 1), Wedge(0, 2, -1, 1)
	if first != again {
		t.Error("the same wedge was two kinds")
	}
	if Wedge(0, 2, -1, 1) == Wedge(0, 1, -1, 1) {
		t.Error("two edges had the same kind")
	}
}

// TestAPointOffTheCutOfAWedgeHasNoCutNormal
//
//	tests: Grid.cutNormal
//	behaviour: a point inside a wedge's voxel, but not on its cut, has no cut normal
//	added: 2026-12-10
func TestAPointOffTheCutOfAWedgeHasNoCutNormal(t *testing.T) {
	g, err := New(maths.V(1, 1, 1), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.Set(0, 0, 0, 1)
	kind := Wedge(0, 2, 1, 1)
	g.SetKind(0, 0, 0, kind)
	cut := cuts[kind]
	middle := maths.V(.5, .5, .5)
	if _, on := g.cutNormal(middle.Add(cut.Normal.Scale(.2)), 0, 0, 0); on {
		t.Error("a point off the cut was on it")
	}
}

// TestAPointOnTheCutOfAWedgeHasItsNormal
//
//	tests: Grid.cutNormal
//	behaviour: a point on a wedge's cut has the cut's own normal
//	anti-test of: TestAPointOffTheCutOfAWedgeHasNoCutNormal
//	added: 2026-12-10
func TestAPointOnTheCutOfAWedgeHasItsNormal(t *testing.T) {
	g, err := New(maths.V(1, 1, 1), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.Set(0, 0, 0, 1)
	kind := Wedge(0, 2, 1, 1)
	g.SetKind(0, 0, 0, kind)
	cut := cuts[kind]
	on := maths.V(.5, .5, .5).Add(cut.Normal.Scale(cut.Offset))
	if normal, found := g.cutNormal(on, 0, 0, 0); !found || normal != cut.Normal {
		t.Errorf("a point on the cut gave %v, %v; want its normal", normal, found)
	}
}
