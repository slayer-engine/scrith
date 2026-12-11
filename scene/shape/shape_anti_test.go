package shape

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// towerBase is where the stacked fixtures of this file put their middle.
var towerBase = maths.V(0, 0, 0)

// reversed is a mesh's faces turned the other way: the second and third
// corners swapped, so each faces inward.
func reversed(faces []meshFace) []meshFace {
	turned := make([]meshFace, len(faces))
	for index, face := range faces {
		turned[index] = meshFace{face[meshFirst], face[meshThird],
			face[meshSecond]}
	}
	return turned
}

// TestAThinFaceIsRefusedAtAnySize
//
//	tests: NewMesh
//	behaviour: a face a ten-trillionth as high as its base is refused as having no area, at a base of 1 and 1e100
//	anti-test of: TestAFaceIsMeasuredAtItsOwnSize
//	added: 2026-12-10
func TestAThinFaceIsRefusedAtAnySize(t *testing.T) {
	for _, base := range []float64{1, 1e100} {
		thin := []maths.Vec{towerBase, maths.V(base, 0, 0),
			maths.V(base/2, base*1e-13, 0)}
		_, err := NewMesh(thin, [][3]int{{0, 1, 2}}, nil, false)
		if err == nil || !strings.Contains(err.Error(), "no area") {
			t.Errorf("a thin face at a base of %v: %v", base, err)
		}
	}
}

// TestTheNearestPointOverTheMiddleOfAFaceIsInsideIt
//
//	tests: closest
//	behaviour: straight over the inside of a face, the nearest point is its foot, every weight above nought
//	anti-test of: TestTheNearestPointOnAnEdgeIsOnIt
//	added: 2026-12-10
func TestTheNearestPointOverTheMiddleOfAFaceIsInsideIt(t *testing.T) {
	got := closest(maths.V(1, 1, 5), towerBase, maths.V(4, 0, 0),
		maths.V(0, 4, 0))
	want := [3]float64{0.5, 0.25, 0.25}
	for place := range want {
		if math.Abs(got[place]-want[place]) > 1e-12 {
			t.Errorf("weights %v, want %v", got, want)
		}
	}
}

// TestADistinctEdgeOfNoDeterminantTakesASide
//
//	tests: side
//	behaviour: an edge between two points with a determinant of nought takes a sign; a point to itself takes none
//	anti-test of: TestCoincidentEdgeHasNoOwnership
//	added: 2026-12-10
//
// The edge runs between two different points: only a point to itself,
// which has no direction, takes no side.
func TestADistinctEdgeOfNoDeterminantTakesASide(t *testing.T) {
	if got := side(0, 0, 0, 1, 0); got == 0 {
		t.Error("an edge from one point to another acquired no side")
	}
}

// TestASphereIsMetFromBeforeItsNearSide
//
//	tests: Sphere.Hit
//	behaviour: a near of just under the first meeting meets the first, not the second
//	anti-test of: TestASphereAtTheEdgesOfItsRange
//	added: 2026-12-10
func TestASphereIsMetFromBeforeItsNearSide(t *testing.T) {
	ray := maths.Ray{At: maths.V(-5, 0, 0), Dir: maths.V(1, 0, 0)}
	if got, ok := (Sphere{Radius: 1}).Hit(ray, 3.9, 10); !ok ||
		math.Abs(got-4) > 1e-12 {
		t.Errorf("met at %v, %t, want 4", got, ok)
	}
}

// TestARayAlongThePlaneNeverMeetsIt
//
//	tests: Plane.Hit
//	behaviour: a ray level with the plane, and one going up from above it, never meet it
//	anti-test of: TestThePlaneAtTheEdgesOfItsRange
//	added: 2026-12-10
func TestARayAlongThePlaneNeverMeetsIt(t *testing.T) {
	for _, ray := range []maths.Ray{
		{At: maths.V(0, 2, 0), Dir: maths.V(1, 0, 0)},
		{At: maths.V(0, 2, 0), Dir: maths.V(0, 1, 0)},
	} {
		if got, ok := (Plane{}).Hit(ray, 0, 100); ok {
			t.Errorf("%v met the plane at %v", ray, got)
		}
	}
}

// TestTheBoxFollowsTheOutsideOfTheWall
//
//	tests: Tube.Bounds
//	behaviour: thickening the wall of a tube by a metre widens its box by half a metre each side
//	anti-test of: TestTheBoxesAreExact
//	added: 2026-12-10
func TestTheBoxFollowsTheOutsideOfTheWall(t *testing.T) {
	thin := Tube{Radius: 1, Thick: 0.5, Height: 2}.Bounds()
	thick := Tube{Radius: 1, Thick: 1.5, Height: 2}.Bounds()
	if math.Abs(thick.Max.X-thin.Max.X-0.5) > 1e-12 ||
		thick.Max.Y != thin.Max.Y {
		t.Errorf("thin %v, thick %v", thin, thick)
	}
}

// TestAMarchedNormalOverTheEndOfTheWallFacesAlongTheAxis
//
//	tests: Normal
//	behaviour: just over the top of a tube's wall the marched normal faces along the axis, not out
//	anti-test of: TestAMarchedNormalStaysOnItsFace
//	added: 2026-12-10
func TestAMarchedNormalOverTheEndOfTheWallFacesAlongTheAxis(t *testing.T) {
	tube := edgesTube(t)
	over := maths.V(tube.Radius, tube.Height*0.6, 0)
	if got := Normal(tube, over); !got.Near(maths.V(0, 1, 0), 1e-6) {
		t.Errorf("over the end of the wall the normal is %v", got)
	}
}

// TestAMarchedNormalOffTheCornerOfTheWallFacesBetweenItsSides
//
//	tests: Normal
//	behaviour: off the outer top corner of a tube's wall the marched normal is the unit diagonal, not out or axial
//	anti-test of: TestTubeNormalsFaceTheirSides
//	added: 2026-12-10
func TestAMarchedNormalOffTheCornerOfTheWallFacesBetweenItsSides(
	t *testing.T) {
	tube := Tube{Radius: 1, Thick: 0.5, Height: 2}
	off := maths.V(1.25+0.1, 1+0.1, 0)
	want := maths.V(1, 1, 0).Unit()
	if got := Normal(tube, off); !got.Near(want, 1e-6) {
		t.Errorf("off the corner the normal is %v, want %v", got, want)
	}
}

// TestAnUnbuiltMeshPanicsAtAnOrdinaryPoint
//
//	tests: Mesh.Normal, Mesh.Distance
//	behaviour: a mesh not made by NewMesh panics in words when asked its normal or distance at an ordinary point
//	anti-test of: TestNoShapePanicsAtAnyPoint
//	added: 2026-12-10
func TestAnUnbuiltMeshPanicsAtAnOrdinaryPoint(t *testing.T) {
	const want = "shape: a Mesh is made by NewMesh, which builds its tree"
	point := maths.V(1, 2, 3)
	meshtreeMoreAskUnbuilt(t, "Normal", func(mesh *Mesh) { mesh.Normal(point) },
		want)
	meshtreeMoreAskUnbuilt(t, "Distance",
		func(mesh *Mesh) { mesh.Distance(point) }, want)
}

// TestAPointInTheBoreIsOutsideTheWall
//
//	tests: Tube.Distance
//	behaviour: a point on the axis of a tube of radius one with a half-metre wall is three quarters of a metre off
//	anti-test of: TestTubeDistance
//	added: 2026-12-10
func TestAPointInTheBoreIsOutsideTheWall(t *testing.T) {
	tube := Tube{Radius: 1, Thick: 0.5, Height: 2}
	if got := tube.Distance(maths.V(0, 0, 0)); math.Abs(got-0.75) > 1e-12 {
		t.Errorf("a point on the axis is %v from the wall, want 0.75", got)
	}
}

// TestARayFromOutsideMeetsTheNearSide
//
//	tests: Sphere.Hit
//	behaviour: a ray from five out meets a unit sphere four along, its near side
//	anti-test of: TestARayFromInsideMeetsTheFarSide
//	added: 2026-12-10
func TestARayFromOutsideMeetsTheNearSide(t *testing.T) {
	ray := maths.Ray{At: maths.V(0, 0, -5), Dir: maths.V(0, 0, 1)}
	if got, ok := (Sphere{Radius: 1}).Hit(ray, 0, 100); !ok ||
		math.Abs(got-4) > 1e-12 {
		t.Errorf("met at %v, %t, want 4", got, ok)
	}
}

// TestARayAboveThePlaneGoingUpMeetsNothing
//
//	tests: Plane.Hit
//	behaviour: a ray from two above the plane, going up, misses it at any range
//	anti-test of: TestThePlaneFacesUpAndHasNoEdge
//	added: 2026-12-10
func TestARayAboveThePlaneGoingUpMeetsNothing(t *testing.T) {
	ray := maths.Ray{At: maths.V(0, 2, 0), Dir: maths.V(0, 1, 0)}
	if got, ok := (Plane{}).Hit(ray, 0, math.Inf(1)); ok {
		t.Errorf("a ray going up met the plane at %v", got)
	}
}

// TestTheMarchedNormalIsNothingFarFromTheOrigin
//
//	tests: Normal
//	behaviour: so far out that the step changes no coordinate the marched normal is the zero vector
//	anti-test of: TestTheMarchedNormalMatchesTheExactOne
//	added: 2026-12-10
func TestTheMarchedNormalIsNothingFarFromTheOrigin(t *testing.T) {
	far := maths.V(1e300, 1e300, 1e300)
	if got := Normal(struct{ Shape }{Plane{}}, far); got != (maths.Vec{}) {
		t.Errorf("the marched normal %v at %v", got, far)
	}
}

// TestARangeThatEndsBeforeTheEntryHasNoSpan
//
//	tests: Sphere.Span
//	behaviour: a range that ends before the ray reaches a unit sphere gives no span
//	anti-test of: TestSphereSpan
//	added: 2026-12-10
func TestARangeThatEndsBeforeTheEntryHasNoSpan(t *testing.T) {
	ray := maths.Ray{At: maths.V(0, 0, -5), Dir: maths.V(0, 0, 1)}
	if enter, leave, ok := (Sphere{Radius: 1}).Span(ray, 0, 3); ok {
		t.Errorf("spans %v to %v", enter, leave)
	}
}

// TestARayWithADirectionMeetsTheSphereItAimsAt
//
//	tests: Sphere.Hit, Sphere.Span
//	behaviour: a ray with a direction, aimed at a unit sphere, meets it and spans it
//	anti-test of: TestARayWithNoDirectionMeetsNothing
//	added: 2026-12-10
func TestARayWithADirectionMeetsTheSphereItAimsAt(t *testing.T) {
	ball := Sphere{Radius: 1}
	ray := maths.Ray{At: maths.V(-5, 0, 0), Dir: maths.V(1, 0, 0)}
	if _, ok := ball.Hit(ray, 0, 100); !ok {
		t.Error("an aimed ray missed")
	}
	if _, _, ok := ball.Span(ray, 0, 100); !ok {
		t.Error("an aimed ray spans nothing")
	}
}

// TestASphereIsAMediumAsWellAsASurface
//
//	tests: Sphere
//	behaviour: a sphere spans a ray as a medium does, which a mesh does not
//	anti-test of: TestAMeshIsASurfaceOnly
//	added: 2026-12-10
func TestASphereIsAMediumAsWellAsASurface(t *testing.T) {
	var ball any = Sphere{Radius: 1}
	if _, ok := ball.(Spanner); !ok {
		t.Error("a sphere does not span")
	}
}

// TestAGroupOfDistinctMeshesChargesEachMesh
//
//	tests: MeshGroup.StoredFaces, MeshGroup.FaceCount
//	behaviour: two members with meshes of their own store every face, where two of one mesh store it once
//	anti-test of: TestMeshGroupStorageSeparatesInstancesFromTheirPrototype
//	added: 2026-12-10
func TestAGroupOfDistinctMeshesChargesEachMesh(t *testing.T) {
	group, err := NewMeshGroup([]MeshMember{
		{Mesh: lone(t), Space: maths.Local()},
		{Mesh: lone(t), Space: maths.Local()}})
	if err != nil {
		t.Fatal(err)
	}
	if group.StoredFaces() != 2 || group.FaceCount() != 2 {
		t.Errorf("stored %d of %d faces", group.StoredFaces(),
			group.FaceCount())
	}
}

// TestATriangleIsNotMetFromBehindByARayGoingAway
//
//	tests: Mesh.Hit
//	behaviour: a ray over a face going up, and one under it going down, meet nothing
//	anti-test of: TestATriangleIsMetFromBehind
//	added: 2026-12-10
func TestATriangleIsNotMetFromBehindByARayGoingAway(t *testing.T) {
	built := lone(t)
	for _, ray := range []maths.Ray{
		{At: maths.V(0.25, 0.25, 1), Dir: maths.V(0, 0, 1)},
		{At: maths.V(0.25, 0.25, -1), Dir: maths.V(0, 0, -1)},
	} {
		if count := met(built, ray, 0); count != 0 {
			t.Errorf("%v met %d faces", ray, count)
		}
	}
}

// TestARayWellInsideATriangleMeetsItOnce
//
//	tests: Mesh.Hit
//	behaviour: rays down through points well inside a face each meet it once
//	anti-test of: TestARayGrazingAnEdge
//	added: 2026-12-10
func TestARayWellInsideATriangleMeetsItOnce(t *testing.T) {
	built := lone(t)
	for _, at := range [][2]float64{{0.25, 0.25}, {0.1, 0.1}, {0.4, 0.3}} {
		if count := met(built, down(at[0], at[1]), 0); count != 1 {
			t.Errorf("a ray at %v met %d faces", at, count)
		}
	}
}

// TestARayOutsideBothHalvesOfASquareMeetsNeither
//
//	tests: Mesh.Hit
//	behaviour: a ray beside a square made of two faces meets neither
//	anti-test of: TestARayThroughASharedEdgeMeetsOneFace
//	added: 2026-12-10
func TestARayOutsideBothHalvesOfASquareMeetsNeither(t *testing.T) {
	built := made(t, meshSquare(), meshHalves(), nil, false)
	if count := met(built, down(5, 5), 0); count != 0 {
		t.Errorf("a ray beside the square met %d faces", count)
	}
}

// TestARayThroughTheCornerOfALoneFaceMeetsItOnce
//
//	tests: Mesh.Hit
//	behaviour: a ray through a corner no other face shares meets the one face
//	anti-test of: TestARayThroughASharedCornerMeetsOneFace
//	added: 2026-12-10
func TestARayThroughTheCornerOfALoneFaceMeetsItOnce(t *testing.T) {
	if count := met(lone(t), down(0, 0), 0); count != 1 {
		t.Errorf("a ray through the corner met %d faces", count)
	}
}

// TestNormalsOfTheWrongNumberAreRefused
//
//	tests: NewMesh
//	behaviour: normals that are not one for each vertex are refused, where one for each is taken
//	anti-test of: TestGivenNormalsAreMadeOneUnitLong
//	added: 2026-12-10
func TestNormalsOfTheWrongNumberAreRefused(t *testing.T) {
	up := maths.V(0, 0, 1)
	_, err := NewMesh(corner[:meshCorners], windFloor(),
		[]maths.Vec{up, up}, true)
	if err == nil || !strings.Contains(err.Error(), "normals") {
		t.Errorf("two normals for four vertices: %v", err)
	}
}

// TestACornerWoundInsideOutAtAnySizeIsRefused
//
//	tests: NewMesh
//	behaviour: the small corner and the far small corner, wound inward, are each refused as inside out
//	anti-test of: TestASmallClosedPieceIsOutward
//	added: 2026-12-10
func TestACornerWoundInsideOutAtAnySizeIsRefused(t *testing.T) {
	small := make([]maths.Vec, len(corner))
	for place, vertex := range corner {
		small[place] = vertex.Scale(half)
	}
	if _, err := NewMesh(small, reversed(cornerFaces), nil, false); err ==
		nil {
		t.Error("an inside-out small corner was accepted")
	}
	out := maths.V(1e6, 1e6, 1e6)
	for place, vertex := range corner {
		small[place] = vertex.Scale(1e-3).Add(out)
	}
	if _, err := NewMesh(small, reversed(cornerFaces), nil, false); err ==
		nil {
		t.Error("an inside-out small corner far out was accepted")
	}
}

// TestAnInsideOutPieceBesideAnOutwardOneIsRefused
//
//	tests: NewMesh
//	behaviour: a far corner wound inward beside an outward near one is refused, the pieces being weighed apart
//	anti-test of: TestAPieceIsWeighedWhole
//	added: 2026-12-10
func TestAnInsideOutPieceBesideAnOutwardOneIsRefused(t *testing.T) {
	far := maths.V(100, 100, 100)
	vertices := append([]maths.Vec(nil), corner...)
	for _, vertex := range corner {
		vertices = append(vertices, vertex.Add(far))
	}
	faces := append([]meshFace(nil), cornerFaces...)
	for _, face := range reversed(cornerFaces) {
		faces = append(faces, meshFace{face[meshFirst] + len(corner),
			face[meshSecond] + len(corner), face[meshThird] + len(corner)})
	}
	if _, err := NewMesh(vertices, faces, nil, false); err == nil {
		t.Error("an inside-out piece beside an outward one was accepted")
	}
}

// TestWhereTheNormalsDifferTheBlendIsBetweenThem
//
//	tests: Mesh.Normal
//	behaviour: at the middle of an edge whose ends face two ways the smooth normal is the unit sum, not the face's
//	anti-test of: TestWhereTheNormalsCancelTheFaceIsFlat
//	added: 2026-12-10
func TestWhereTheNormalsDifferTheBlendIsBetweenThem(t *testing.T) {
	up := maths.V(0, 0, 1)
	leaning := maths.V(0.6, 0, 0.8)
	vertices := []maths.Vec{corner[meshFirst], maths.V(2, 0, 0),
		maths.V(0, 2, 0)}
	built, err := NewMesh(vertices, windFloor(),
		[]maths.Vec{up, leaning, up}, true)
	if err != nil {
		t.Fatal(err)
	}
	want := up.Add(leaning).Unit()
	if got := built.Normal(maths.V(1, 0, 0)); !got.Near(want, 1e-9) {
		t.Errorf("at the edge's middle the normal is %v, want %v", got, want)
	}
}

// TestAPointInsideAClosedCornerIsInside
//
//	tests: Mesh.Inside
//	behaviour: a point inside the closed unit corner is inside it, and one past its sloped face is not
//	anti-test of: TestAnOpenMeshHasNoInsideWhereItsRayCrosses
//	added: 2026-12-10
func TestAPointInsideAClosedCornerIsInside(t *testing.T) {
	built, err := NewMesh(corner, cornerFaces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if !built.Inside(maths.V(0.1, 0.1, 0.1)) || built.Inside(
		maths.V(1, 1, 1)) {
		t.Error("the closed corner mistook inside for outside")
	}
}

// TestASmallPieceFarOutWoundInsideOutIsRefused
//
//	tests: NewMesh
//	behaviour: the thousandth-wide corner a million out is refused wound inward, as it is taken wound outward
//	anti-test of: TestASmallPieceFarOutIsWeighedFromItsMiddle
//	added: 2026-12-10
func TestASmallPieceFarOutWoundInsideOutIsRefused(t *testing.T) {
	out := maths.V(1e6, 1e6, 1e6)
	small := make([]maths.Vec, len(corner))
	for place, vertex := range corner {
		small[place] = vertex.Scale(1e-3).Add(out)
	}
	if _, err := NewMesh(small, reversed(cornerFaces), nil, false); err ==
		nil {
		t.Error("an inside-out piece far out was accepted")
	}
}

// TestAPointOutsideBothOverlappingCubesIsOutside
//
//	tests: Mesh.Inside
//	behaviour: of two overlapping cubes in one mesh a point in both is inside and a point past both is outside
//	anti-test of: TestOverlappingPiecesAreInsideEachOther
//	added: 2026-12-10
func TestAPointOutsideBothOverlappingCubesIsOutside(t *testing.T) {
	vertices, faces := cube(1, false)
	count := len(vertices)
	for _, vertex := range append([]maths.Vec(nil), vertices...) {
		vertices = append(vertices, vertex.Add(maths.V(1, 0, 0)))
	}
	for _, face := range faces {
		faces = append(faces, meshtreeMoreShifted(face, count))
	}
	built := made(t, vertices, faces, nil, false)
	if !built.Inside(maths.V(0.5, 0, 0)) || built.Inside(maths.V(5, 0, 0)) {
		t.Error("the overlapping cubes mistook inside for outside")
	}
}

// TestARayPastTheTessellatedSphereMissesIt
//
//	tests: Mesh.Hit
//	behaviour: a ray passing two from the middle of the icosphere meets none of its faces
//	anti-test of: TestATessellatedSphereAgreesWithTheSphere
//	added: 2026-12-10
func TestARayPastTheTessellatedSphereMissesIt(t *testing.T) {
	vertices, faces := icosphere(t, 2)
	built := made(t, vertices, faces, nil, false)
	ray := maths.Ray{At: maths.V(-5, 2, 0), Dir: maths.V(1, 0, 0)}
	if along, hit := built.Hit(ray, 0, 100); hit {
		t.Errorf("a ray two off met the icosphere at %v", along)
	}
}

// TestARayBesideACubeMeetsNothing
//
//	tests: Mesh.Hit
//	behaviour: a ray a half beyond the cube's side misses it, where one through it meets it four along
//	anti-test of: TestACubeLetsNoRayThrough
//	added: 2026-12-10
func TestARayBesideACubeMeetsNothing(t *testing.T) {
	vertices, faces := cube(1, false)
	built := made(t, vertices, faces, nil, false)
	beside := maths.Ray{At: maths.V(-5, 1.5, 0), Dir: maths.V(1, 0, 0)}
	if along, hit := built.Hit(beside, 0, 100); hit {
		t.Errorf("a ray beside the cube met it at %v", along)
	}
	through := maths.Ray{At: maths.V(-5, 0.5, 0), Dir: maths.V(1, 0, 0)}
	if along, hit := built.Hit(through, 0, 100); !hit ||
		math.Abs(along-4) > 1e-9 {
		t.Errorf("a ray through the cube met it at %v, %t", along, hit)
	}
}

// TestFlatNormalsOnTheIcosphereAreOffTheSphere
//
//	tests: Mesh.Normal
//	behaviour: flat faces on the coarse icosphere differ from the sphere's normal by over 0.01 radian somewhere
//	anti-test of: TestSmoothNormalsFollowTheSphere
//	added: 2026-12-10
func TestFlatNormalsOnTheIcosphereAreOffTheSphere(t *testing.T) {
	vertices, faces := icosphere(t, 1)
	built := made(t, vertices, faces, nil, false)
	worst := 0.0
	for step := range 30 {
		at := maths.V(4, 0.1*float64(step), 0.07*float64(step))
		ray := aimed(at, towerBase)
		along, hit := built.Hit(ray, 0, 100)
		if !hit {
			t.Fatalf("a ray aimed at the middle missed at step %d", step)
		}
		point := ray.Point(along)
		worst = math.Max(worst, angle(built.Normal(point), point.Unit()))
	}
	if worst < 0.01 {
		t.Errorf("flat normals are within %v of the sphere's", worst)
	}
}

// TestTheNearerOfTwoFacesIsTheNearest
//
//	tests: Mesh.nearest
//	behaviour: of two faces a hundred apart, a point three over the far one is three from it
//	anti-test of: TestTheOnlyFaceIsNearestFromAnywhere
//	added: 2026-12-10
//
// The point is three from the far face, squared distance 9, and a
// hundred from the near one: the answer is not far from the near one.
func TestTheNearerOfTwoFacesIsTheNearest(t *testing.T) {
	built := grown(t, []maths.Vec{towerBase, maths.V(100, 0, 0)},
		[]float64{2}, []float64{2})
	if _, _, squared := built.nearest(maths.V(100, 0, 3)); squared != 9 {
		t.Errorf("the nearest is %v away squared, want 9", squared)
	}
}

// TestAWindingFromBehindIsTheNegativeOfFromFront
//
//	tests: Mesh.winding
//	behaviour: a ray down through a face and a ray up through it wind by opposite amounts
//	anti-test of: TestWindingCountsFacesLeftLessFacesEntered
//	added: 2026-12-10
func TestAWindingFromBehindIsTheNegativeOfFromFront(t *testing.T) {
	built := lone(t)
	front := built.winding(maths.Ray{At: maths.V(0.25, 0.25, 1),
		Dir: maths.V(0, 0, -1)})
	back := built.winding(maths.Ray{At: maths.V(0.25, 0.25, -1),
		Dir: maths.V(0, 0, 1)})
	if front == 0 || front != -back {
		t.Errorf("windings %d from the front and %d from behind", front, back)
	}
}

// TestAMeshOfOneFaceHasNoCuts
//
//	tests: Mesh.build
//	behaviour: a mesh of one face is a single leaf holding it, with no cut brute force would not allow
//	anti-test of: TestEveryNodeIsCutAsBruteForceAllows
//	added: 2026-12-10
func TestAMeshOfOneFaceHasNoCuts(t *testing.T) {
	if got := shapeOf(lone(t), meshtreeMoreRoot); got != "1" {
		t.Errorf("a mesh of one face is %s", got)
	}
}

// TestThreeFacesCloseTogetherStayOneLeaf
//
//	tests: Mesh.build
//	behaviour: three faces whose boxes lie on one another are one leaf, where the same three far apart are cut
//	anti-test of: TestThreeFacesFarApartAreCut
//	added: 2026-12-10
func TestThreeFacesCloseTogetherStayOneLeaf(t *testing.T) {
	size := []float64{picked(t, "meshtree-more-far-size")}
	near := []maths.Vec{towerBase, maths.V(1, 0, 0), maths.V(2, 0, 0)}
	built := grown(t, near, size, size, size)
	if got := shapeOf(built, meshtreeMoreRoot); got != "3" {
		t.Errorf("three faces close together are %s, want 3", got)
	}
}

// TestEightNestedFacesAreOneLeaf
//
//	tests: Mesh.build
//	behaviour: eight faces of one middle make a leaf, where a ninth beside them cuts it
//	anti-test of: TestMoreThanEightFacesAreCutWhateverALeafCosts
//	added: 2026-12-10
func TestEightNestedFacesAreOneLeaf(t *testing.T) {
	eight := meshtreeMoreGroup(t, meshtreeMoreNested, "eight", "size")
	built := grown(t, []maths.Vec{towerBase}, eight)
	if got := shapeOf(built, meshtreeMoreRoot); got != "8" {
		t.Errorf("eight nested faces are %s, want 8", got)
	}
}

// TestARayThatStartsPastTheBoxMissesIt
//
//	tests: slab
//	behaviour: a ray whose near is past where it leaves the box misses it
//	anti-test of: TestARayEntersABoxWhereItsSlabsSay
//	added: 2026-12-10
func TestARayThatStartsPastTheBoxMissesIt(t *testing.T) {
	_, ok := boxAt(maths.V(0.5, 0.5, -1), maths.V(0, 0, 1),
		maths.V(0, 0, 0), maths.V(1, 1, 1), 5, 10)
	if ok {
		t.Error("a ray whose range starts past the box met it")
	}
}

// TestARayWhoseSlabsAreAWholeUnitApartMissesTheBox
//
//	tests: slab
//	behaviour: a ray that leaves the x slab at one and enters the y slab at two misses, well past a trillionth
//	anti-test of: TestASlabMissedByAHairIsLetThrough
//	added: 2026-12-10
func TestARayWhoseSlabsAreAWholeUnitApartMissesTheBox(t *testing.T) {
	_, ok := boxAt(maths.V(0, 3, 0.5), maths.V(1, -1, 0),
		maths.V(0, 0, 0), maths.V(1, 1, 1), 0, 10)
	if ok {
		t.Error("a ray whose slabs miss by a unit met the box")
	}
}

// TestTheAreaOfABoxIsNotItsVolume
//
//	tests: area
//	behaviour: the area of a two by three by five box is 62, not its volume 30, and a flat five by five box is 50
//	anti-test of: TestTheAreaOfABox
//	added: 2026-12-10
func TestTheAreaOfABoxIsNotItsVolume(t *testing.T) {
	solid := maths.Box{Min: maths.V(0, 0, 0), Max: maths.V(2, 3, 5)}
	flatBox := maths.Box{Min: maths.V(0, 0, 0), Max: maths.V(5, 5, 0)}
	if area(solid) == 30 || area(flatBox) != 50 {
		t.Errorf("areas %v and %v", area(solid), area(flatBox))
	}
}

// TestTheLongestAxisIsNotTheFarthestOut
//
//	tests: longest
//	behaviour: a box far out along x but longest along y has y as its longest axis
//	anti-test of: TestTheLongestAxisOfABox
//	added: 2026-12-10
func TestTheLongestAxisIsNotTheFarthestOut(t *testing.T) {
	far := maths.Box{Min: maths.V(10, 0, 0), Max: maths.V(11, 3, 0.5)}
	if got := longest(far); got != 1 {
		t.Errorf("the longest axis is %d, want 1", got)
	}
}

// TestAPointAlongAnAxisIsNotItsOtherParts
//
//	tests: along
//	behaviour: the part of a point on the y axis is neither its x part nor its z part
//	anti-test of: TestAPointAlongAnAxis
//	added: 2026-12-10
func TestAPointAlongAnAxisIsNotItsOtherParts(t *testing.T) {
	point := maths.V(1, 2, 3)
	if got := along(point, 1); got == 1 || got == 3 {
		t.Errorf("along y is %v", got)
	}
}

// TestAPointInsideABoxIsNoDistanceFromIt
//
//	tests: away
//	behaviour: from a point inside the unit box the squared distance to it is nought
//	anti-test of: TestHowFarAPointIsFromABox
//	added: 2026-12-10
func TestAPointInsideABoxIsNoDistanceFromIt(t *testing.T) {
	box := maths.Box{Min: maths.V(0, 0, 0), Max: maths.V(1, 1, 1)}
	if got := away(box, maths.V(0.5, 0.5, 0.5)); got != 0 {
		t.Errorf("a point inside is %v from the box", got)
	}
}

// TestTheTestBookDoesNotHoldANameItLacks
//
//	tests: package
//	behaviour: numbers.yaml in testdata refuses a name it does not hold
//	anti-test of: TestTheTestBookIsRead
//	added: 2026-12-10
func TestTheTestBookDoesNotHoldANameItLacks(t *testing.T) {
	chosen, err := chosenNumbers()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chosen.Get("no-such-number"); err == nil {
		t.Error("the test book gave a number it does not hold")
	}
}

// TestTwoBoxesOnOneAnotherAreOneLeafNotACut
//
//	tests: builder.cheapest
//	behaviour: two boxes on one another with one middle are one leaf, answered at the range start, not cut
//	anti-test of: TestSplitChoiceIgnoresEmptyBinsInALooseCentroidBound
//	added: 2026-12-10
func TestTwoBoxesOnOneAnotherAreOneLeafNotACut(t *testing.T) {
	box := sparseBinsBox(0, 1)
	tree := builder{order: []int32{0, 1},
		mids:  []maths.Vec{maths.V(0.5, 0, 0), maths.V(0.5, 0, 0)},
		boxes: []maths.Box{box, box}}
	cut := tree.cheapest(0, len(tree.order), 0, box, box)
	if cut != 0 {
		t.Errorf("two boxes on one another were cut at %d", cut)
	}
}
