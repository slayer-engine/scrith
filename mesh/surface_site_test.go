package mesh

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// flatTriangle is the unit right triangle in the z plane, with rest
// points a share times as far out.
func flatTriangle(t *testing.T, share float64) *Mesh {
	t.Helper()
	posed := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}
	rest := []maths.Vec{maths.V(0, 0, 0), maths.V(share, 0, 0), maths.V(0, share, 0)}
	made, err := NewWithRestPoints(posed, rest, [][triangleCorners]int{{0, 1, 2}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestSurfaceNearFindsTheNearestPointAndItsFacingNormal
//
//	tests: Mesh.SurfaceNear, Mesh.NearestRestPoint
//	behaviour: the nearest point on a cube from outside is on the facing face, its rest point on the same triangle
//	added: 2026-12-10
func TestSurfaceNearFindsTheNearestPointAndItsFacingNormal(t *testing.T) {
	site, ok := cube(t).SurfaceNear(maths.V(2, .1, .2))
	if !ok || site.Normal != maths.V(1, 0, 0) || math.Abs(site.Point.X-.5) > 1e-12 ||
		math.Abs(site.Point.Y-.1) > 1e-12 {
		t.Fatalf("the nearest site is %+v, %v", site, ok)
	}
	rest, ok := flatTriangle(t, 2).NearestRestPoint(maths.V(.25, .25, 1))
	if !ok || math.Abs(rest.X-.5) > 1e-12 || math.Abs(rest.Y-.5) > 1e-12 {
		t.Errorf("the rest point is %v, %v, want 0.5 0.5", rest, ok)
	}
}

// TestSurfaceNearFindsNothingNearAPointThatIsNotANumber
//
//	tests: Mesh.SurfaceNear, Mesh.NearestRestPoint
//	behaviour: a point that is not a number has no nearest site, and an unposed mesh has no rest point
//	anti-test of: TestSurfaceNearFindsTheNearestPointAndItsFacingNormal
//	added: 2026-12-10
func TestSurfaceNearFindsNothingNearAPointThatIsNotANumber(t *testing.T) {
	lost := maths.V(math.NaN(), 0, 0)
	if _, ok := cube(t).SurfaceNear(lost); ok {
		t.Error("a point that is not a number has a nearest site")
	}
	if _, ok := flatTriangle(t, 2).NearestRestPoint(lost); ok {
		t.Error("a point that is not a number has a rest point")
	}
	if _, ok := cube(t).NearestRestPoint(maths.V(2, 0, 0)); ok {
		t.Error("an unposed mesh has a rest point")
	}
}

// TestPosedSlopeCarriesARestGradientOntoThePosedFace
//
//	tests: Mesh.PosedSlope
//	behaviour: a rest chart twice as wide as the face doubles the gradient along it
//	added: 2026-12-10
func TestPosedSlopeCarriesARestGradientOntoThePosedFace(t *testing.T) {
	slope := flatTriangle(t, 2).PosedSlope(Met{face: 0}, maths.V(1, 0, 0))
	if math.Abs(slope.X-2) > 1e-12 || math.Abs(slope.Y) > 1e-12 {
		t.Errorf("the posed slope is %v, want 2 0 0", slope)
	}
}

// TestPosedSlopeLeavesAGradientOnAnUnposedMesh
//
//	tests: Mesh.PosedSlope, Mesh.VertexPointAt
//	behaviour: a mesh without rest points hands the gradient back, and a field of the wrong length has no point
//	anti-test of: TestPosedSlopeCarriesARestGradientOntoThePosedFace
//	added: 2026-12-10
func TestPosedSlopeLeavesAGradientOnAnUnposedMesh(t *testing.T) {
	made := cube(t)
	gradient := maths.V(1, 2, 3)
	if got := made.PosedSlope(Met{face: 0}, gradient); got != gradient {
		t.Errorf("an unposed mesh changed the gradient to %v", got)
	}
	if _, ok := made.VertexPointAt(Met{face: 0}, []maths.Vec{gradient}); ok {
		t.Error("a field of one value has a point on a cube")
	}
}

// TestPosedSlopeOnAFaceTooSmallToSquareIsNone
//
//	tests: Mesh.PosedSlope
//	behaviour: a face of edges 1e-100, whose cross squared underflows, gives the zero slope
//	anti-test of: TestPosedSlopeCarriesARestGradientOntoThePosedFace
//	added: 2026-12-10
//
// A face posed so small that the square of its cross underflows to nought
// has no posed plane to carry a gradient onto, though it has an area: the
// slope is none, not a division by nought.
func TestPosedSlopeOnAFaceTooSmallToSquareIsNone(t *testing.T) {
	const tiny = 1e-100
	posed := []maths.Vec{maths.V(0, 0, 0), maths.V(tiny, 0, 0), maths.V(0, tiny, 0)}
	rest := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}
	made, err := NewWithRestPoints(posed, rest, [][triangleCorners]int{{0, 1, 2}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := made.PosedSlope(Met{face: 0}, maths.V(1, 0, 0)); got != (maths.Vec{}) {
		t.Errorf("the posed slope of a face too small to square is %v, want none", got)
	}
}

// TestVertexNormalsAreCopiedForASmoothMesh
//
//	tests: Mesh.VertexNormals
//	behaviour: a smooth mesh gives one normal a corner
//	added: 2026-12-10
func TestVertexNormalsAreCopiedForASmoothMesh(t *testing.T) {
	corners := cubeCorners()
	normals := make([]maths.Vec, len(corners))
	for i, corner := range corners {
		normals[i] = corner.Unit()
	}
	smooth := mustMesh(t, corners, cubeFaces(), normals, true)
	if got := smooth.VertexNormals(); len(got) != len(corners) {
		t.Errorf("a smooth mesh gives %d normals", len(got))
	}
}

// TestAFlatMeshGivesNoNormalsAndABadRestMeshIsRefused
//
//	tests: Mesh.VertexNormals, NewWithRestPoints
//	behaviour: a flat mesh gives no normals, and a rest mesh over a face naming no corner is refused
//	anti-test of: TestVertexNormalsAreCopiedForASmoothMesh
//	added: 2026-12-10
func TestAFlatMeshGivesNoNormalsAndABadRestMeshIsRefused(t *testing.T) {
	corners := cubeCorners()
	if got := cube(t).VertexNormals(); got != nil {
		t.Errorf("a flat mesh gives normals %v", got)
	}
	if _, err := NewWithRestPoints(corners, corners, [][triangleCorners]int{{0, 1, 99}}, nil, false); err == nil {
		t.Error("a rest mesh over a face naming no corner was made")
	}
}
