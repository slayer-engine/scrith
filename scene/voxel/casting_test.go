package voxel

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
)

// boxFaces are a box's twelve triangles, wound to face out, its corners
// numbered x + 2y + 4z from low to high; boxFaces[:10] leave its top open.
var boxFaces = [][3]int{
	{0, 4, 6}, {0, 6, 2}, {1, 3, 7}, {1, 7, 5}, // -x, +x
	{0, 1, 5}, {0, 5, 4}, {2, 6, 7}, {2, 7, 3}, // -y, +y
	{0, 2, 3}, {0, 3, 1}, {4, 5, 7}, {4, 7, 6}, // -z, +z
}

// boxMesh is a mesh of the box from low to high with the given faces.
func boxMesh(t *testing.T, low, high maths.Vec, faces [][3]int) *mesh.Mesh {
	t.Helper()
	var corners []maths.Vec
	for i := range 8 {
		pick := func(bit int, a, b float64) float64 {
			if i&bit == 0 {
				return a
			}
			return b
		}
		corners = append(corners, maths.V(pick(1, low.X, high.X), pick(2, low.Y, high.Y), pick(4, low.Z, high.Z)))
	}
	m, err := mesh.New(corners, faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// filled counts a grid's filled voxels in the column at x, y.
func filledIn(g *Grid, x, y int) int {
	n := 0
	for z := range g.nz {
		if g.At(x, y, z) != Empty {
			n++
		}
	}
	return n
}

// TestACastKeepsAPlateThinnerThanItsVoxels
//
//	tests: Casting.Cast
//	behaviour: a tilted plate a millimetre thick fills a band of one or two voxels, cubes when cut
//	added: 2026-12-08
//
// The plate holds almost no voxel's middle, and still fills a band of one or
// two voxels across the whole grid. Cut, its voxels stay cubes, since its two
// sides pass through each one.
func TestACastKeepsAPlateThinnerThanItsVoxels(t *testing.T) {
	plate := boxMesh(t, maths.V(-1, -1, -.0005), maths.V(1, 1, .0005), boxFaces)
	tilted := maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.XAxis, math.Pi/6), 1)
	g, _, err := Casting{Across: 8, Cut: true}.Cast([]Part{{Shape: plate, At: tilted, Colour: maths.Grey(1)}})
	if err != nil {
		t.Fatal(err)
	}
	for y := range g.ny {
		for x := range g.nx {
			if n := filledIn(g, x, y); n < 1 || n > 2 {
				t.Fatalf("column %d %d holds %d voxels of the plate, want one or two", x, y, n)
			}
			for z := range g.nz {
				if g.At(x, y, z) != Empty && g.KindAt(x, y, z) != Cube {
					t.Errorf("voxel %d %d %d of the plate is cut, want a cube", x, y, z)
				}
			}
		}
	}
}

// TestACastCutsAOneSidedSheetWhereItsFaceAgrees
//
//	tests: Casting.Cast
//	behaviour: a tilted sheet of one side, cast with Cut, has voxels of kinds other than the cube
//	anti-test of: TestACastKeepsAPlateThinnerThanItsVoxels
//	added: 2026-12-10
//
// A single sheet, one side of a plate, is cut where its faces agree: tilted
// and cast with Cut, its voxels are not all cubes.
func TestACastCutsAOneSidedSheetWhereItsFaceAgrees(t *testing.T) {
	sheet := boxMesh(t, maths.V(-1, -1, -1), maths.V(1, 1, 1), boxFaces[10:])
	tilted := maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.XAxis, math.Pi/6), 1)
	g, _, err := Casting{Across: 8, Cut: true}.Cast([]Part{{Shape: sheet, At: tilted, Colour: maths.Grey(1)}})
	if err != nil {
		t.Fatal(err)
	}
	cut := 0
	for z := range g.nz {
		for y := range g.ny {
			for x := range g.nx {
				if g.At(x, y, z) != Empty && g.KindAt(x, y, z) != Cube {
					cut++
				}
			}
		}
	}
	if cut == 0 {
		t.Error("a one-sided sheet was cast with every voxel a cube")
	}
}

// TestACastFillsWhatAClosedMeshWallsIn
//
//	tests: Casting.Cast
//	behaviour: a closed box fills every voxel, its inside in its walls' paint
//	added: 2026-12-08
//
// A closed box fills every voxel, its inside in its walls' paint.
func TestACastFillsWhatAClosedMeshWallsIn(t *testing.T) {
	part := Part{Shape: boxMesh(t, maths.Vec{}, maths.V(1, 1, 1), boxFaces), At: maths.Local(), Colour: maths.RGB(1, 0, 0)}
	g, _, err := Cast([]Part{part}, 10)
	if err != nil {
		t.Fatal(err)
	}
	for y := range g.ny {
		for x := range g.nx {
			if n := filledIn(g, x, y); n != 10 {
				t.Fatalf("column %d %d of the closed box holds %d voxels, want 10", x, y, n)
			}
		}
	}
	if got := g.Palette[g.At(5, 5, 5)]; got != maths.RGB(1, 0, 0) {
		t.Errorf("the walled-in middle is %v, want the walls' red", got)
	}
}

// TestACastWallsNothingInOfAnOpenMesh
//
//	tests: Casting.Cast
//	behaviour: a box with no top fills its walls and floor and leaves its inside empty, the outside reaching it
//	anti-test of: TestACastFillsWhatAClosedMeshWallsIn
//	added: 2026-12-10
//
// The same box with no top fills its walls and floor only, since the outside
// reaches its inside.
func TestACastWallsNothingInOfAnOpenMesh(t *testing.T) {
	part := Part{Shape: boxMesh(t, maths.Vec{}, maths.V(1, 1, 1), boxFaces[:10]), At: maths.Local(), Colour: maths.RGB(1, 0, 0)}
	g, _, err := Cast([]Part{part}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if g.At(5, 5, 5) != Empty || filledIn(g, 5, 5) != 1 {
		t.Errorf("the open box's middle column holds %d voxels, want its floor alone", filledIn(g, 5, 5))
	}
}

// finestParts are a ball and, out beside it, a ball 8 mm across, far from
// every voxel's middle.
func finestParts() []Part {
	return []Part{
		{Shape: shape.Sphere{Radius: 1}, At: maths.Local(), Colour: maths.Grey(1)},
		{Shape: shape.Sphere{Radius: .004}, At: maths.NewSubspace(maths.V(1.5, 0, 0), maths.Local().Orientation, 1), Colour: maths.Grey(1)},
	}
}

// smallBallVoxels is how many voxels of the last column of g are filled.
func smallBallVoxels(g *Grid) int {
	n := 0
	for y := range g.ny {
		n += filledIn(g, g.nx-1, y)
	}
	return n
}

// TestFinestFindsAThinPartWithNoFaces
//
//	tests: Casting.Cast
//	behaviour: a ball 8 mm across, far from every voxel's middle, fills its voxel when cast down to a millimetre
//	added: 2026-12-08
func TestFinestFindsAThinPartWithNoFaces(t *testing.T) {
	fine, _, err := Casting{Across: 10, Finest: .001}.Cast(finestParts())
	if err != nil {
		t.Fatal(err)
	}
	if n := smallBallVoxels(fine); n < 1 {
		t.Error("looking down to a millimetre, the small ball filled no voxel")
	}
}

// TestACastLookingOnlyAtMiddlesMissesAThinBall
//
//	tests: Casting.Cast
//	behaviour: the same 8 mm ball fills no voxel when the cast looks only at voxel middles
//	anti-test of: TestFinestFindsAThinPartWithNoFaces
//	added: 2026-12-10
//
// The same ball is nothing when the cast looks only at middles.
func TestACastLookingOnlyAtMiddlesMissesAThinBall(t *testing.T) {
	coarse, _, err := Cast(finestParts(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if n := smallBallVoxels(coarse); n != 0 {
		t.Errorf("looking only at middles, the small ball filled %d voxels, want none", n)
	}
}

// TestAPlaneTakesTheKindItCuts
//
//	tests: kindOfPlane
//	behaviour: a plane through a voxel's middle facing plus x and plus z keeps the wedge cutting that edge
//	added: 2026-12-08
func TestAPlaneTakesTheKindItCuts(t *testing.T) {
	if got := kindOfPlane(maths.V(.5, .5, .5), maths.V(1, 0, 1).Unit()); got != Wedge(0, 2, 1, 1) {
		t.Errorf("kind %d, want the wedge cut along +x +z, %d", got, Wedge(0, 2, 1, 1))
	}
}

// TestAPlaneFacingTheOtherWayTakesTheOppositeWedge
//
//	tests: kindOfPlane
//	behaviour: a plane through a voxel's middle facing minus x and minus z keeps the opposite edge's wedge
//	anti-test of: TestAPlaneTakesTheKindItCuts
//	added: 2026-12-10
func TestAPlaneFacingTheOtherWayTakesTheOppositeWedge(t *testing.T) {
	got := kindOfPlane(maths.V(.5, .5, .5), maths.V(-1, 0, -1).Unit())
	if got != Wedge(0, 2, -1, -1) || got == Wedge(0, 2, 1, 1) {
		t.Errorf("kind %d, want the wedge cut along -x -z, %d", got, Wedge(0, 2, -1, -1))
	}
}

// byX is paint by where a point lies along x: red below nought, blue at
// and above.
type byX struct{}

// At is red or blue by the point's x.
func (byX) At(p maths.Vec) maths.Light {
	if p.X < 0 {
		return maths.RGB(1, 0, 0)
	}
	return maths.RGB(0, 0, 1)
}

// TestAPosedBodyIsPaintedAtItsRest
//
//	tests: Casting.Cast
//	behaviour: a box posed two metres along x is painted where its rest lies, red at its low x and blue at its high
//	added: 2026-12-08
//
// A box posed two metres along x from its rest, all of it at x above nought,
// is painted where its rest lies: red at its rest's low x and blue at its
// high, and not all blue as its posed place would paint it.
func TestAPosedBodyIsPaintedAtItsRest(t *testing.T) {
	var rest, posed []maths.Vec
	for i := range 8 {
		corner := maths.V(float64(i&1)*2-1, float64(i>>1&1)*2-1, float64(i>>2&1)*2-1)
		rest, posed = append(rest, corner), append(posed, corner.Add(maths.V(2, 0, 0)))
	}
	body, err := mesh.NewWithRestPoints(posed, rest, boxFaces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := Cast([]Part{{Shape: body, At: maths.Local(), Texture: byX{}}}, 8)
	if err != nil {
		t.Fatal(err)
	}
	if got := g.Palette[g.At(0, 4, 4)]; got != maths.RGB(1, 0, 0) {
		t.Errorf("the low x face is %v, want its rest's red", got)
	}
	if got := g.Palette[g.At(7, 4, 4)]; got != maths.RGB(0, 0, 1) {
		t.Errorf("the high x face is %v, want its rest's blue", got)
	}
}

// TestABodyWithNoRestIsPaintedWhereItIsPosed
//
//	tests: Casting.Cast
//	behaviour: a box posed two metres along x with no rest points is painted by its posed place, blue at both ends
//	anti-test of: TestAPosedBodyIsPaintedAtItsRest
//	added: 2026-12-10
//
// A body with no rest points has only its posed place to be painted by: the
// same box, at x above nought throughout, is blue at both ends.
func TestABodyWithNoRestIsPaintedWhereItIsPosed(t *testing.T) {
	var posed []maths.Vec
	for i := range 8 {
		corner := maths.V(float64(i&1)*2-1, float64(i>>1&1)*2-1, float64(i>>2&1)*2-1)
		posed = append(posed, corner.Add(maths.V(2, 0, 0)))
	}
	body, err := mesh.New(posed, boxFaces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := Cast([]Part{{Shape: body, At: maths.Local(), Texture: byX{}}}, 8)
	if err != nil {
		t.Fatal(err)
	}
	blue := maths.RGB(0, 0, 1)
	if g.Palette[g.At(0, 4, 4)] != blue || g.Palette[g.At(7, 4, 4)] != blue {
		t.Errorf("the ends are %v and %v, want blue at both", g.Palette[g.At(0, 4, 4)], g.Palette[g.At(7, 4, 4)])
	}
}

// TestACastingRefusesAFinestThatIsNoLength
//
//	tests: Casting.Cast
//	behaviour: a Finest below nought, no number or infinite is refused
//	anti-test of: TestFinestFindsAThinPartWithNoFaces
//	added: 2026-12-08
func TestACastingRefusesAFinestThatIsNoLength(t *testing.T) {
	parts := []Part{{Shape: shape.Sphere{Radius: 1}, At: maths.Local()}}
	for _, finest := range []float64{-.001, math.NaN(), math.Inf(1)} {
		if _, _, err := (Casting{Across: 4, Finest: finest}).Cast(parts); err == nil {
			t.Errorf("finest %v was taken", finest)
		}
	}
}
