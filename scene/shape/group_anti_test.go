package shape

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// scaledLone is a group of the lone triangle, from the zero out one along x
// and y, put at the zero at a scale.
func scaledLone(t *testing.T, scale float64) *MeshGroup {
	t.Helper()
	where := maths.Local()
	where.Scale = scale
	group, err := NewMeshGroup([]MeshMember{{Mesh: lone(t), Space: where}})
	if err != nil {
		t.Fatal(err)
	}
	return group
}

// TestAGroupNormalOfTheXPlaneIsTheXPlanes
//
//	tests: MeshGroup.HitNormal
//	behaviour: a ray that meets the x plane of the pair, and not the z plane, gets the x plane's normal
//	anti-test of: TestGroupNormalsKeepTheRayFaceAcrossCoordinateRounding
//	added: 2026-12-10
func TestAGroupNormalOfTheXPlaneIsTheXPlanes(t *testing.T) {
	across := []maths.Vec{maths.V(-2, -2, 0), maths.V(2, -2, 0),
		maths.V(0, 2, 0), maths.V(0.5, -2, -1), maths.V(0.5, 2, -1),
		maths.V(0.5, 0, 1)}
	solid := made(t, across, [][3]int{{0, 1, 2}, {3, 4, 5}}, nil, false)
	group, err := NewMeshGroup([]MeshMember{{Mesh: solid,
		Space: maths.Local()}})
	if err != nil {
		t.Fatal(err)
	}
	ray := maths.Ray{At: maths.V(5, 0, 0.25), Dir: maths.V(-1, 0, 0)}
	along, normal, hit := group.HitNormal(ray, 0, 10)
	if !hit || math.Abs(along-4.5) > 1e-9 ||
		math.Abs(math.Abs(normal.X)-1) > 1e-9 || math.Abs(normal.Z) > 1e-9 {
		t.Errorf("hit %t at %v with normal %v", hit, along, normal)
	}
}

// TestAPlacementOfOriginScaleAndTurnTogetherIsTaken
//
//	tests: ValidPlacement
//	behaviour: the identity, a scale of nought, a scale of two and a quarter turn are each a placement
//	anti-test of: TestGroupPlacementChecksEachIndependentAxis
//	added: 2026-12-10
func TestAPlacementOfOriginScaleAndTurnTogetherIsTaken(t *testing.T) {
	for name, space := range map[string]maths.Subspace{
		"identity": maths.Local(),
		"nought":   maths.NewSubspace(maths.V(1, 2, 3), maths.Identity, 0),
		"two":      maths.NewSubspace(maths.V(1, 2, 3), maths.Identity, 2),
		"quarter": maths.NewSubspace(maths.V(1, 2, 3),
			maths.About(maths.YAxis, math.Pi/2), 2),
	} {
		if !ValidPlacement(space) {
			t.Errorf("the %s placement is refused", name)
		}
	}
}

// TestTheBoxDistanceBeyondACornerIsNotTheLargestGap
//
//	tests: groupBoxDistance
//	behaviour: a point diagonally past a box corner is the root of two from it, not the one of its widest gap
//	anti-test of: TestGroupBoxDistanceIsTheEuclideanDistanceToTheBox
//	added: 2026-12-10
//
// Held in full: a point diagonally past a corner of the box is the root
// of two from it, not the one of its widest gap.
func TestTheBoxDistanceBeyondACornerIsNotTheLargestGap(t *testing.T) {
	box := maths.Box{Min: maths.V(0, 0, 0), Max: maths.V(1, 1, 1)}
	got := groupBoxDistance(box, maths.V(2, 2, 0.5))
	if math.Abs(got-math.Sqrt2) > 1e-12 {
		t.Errorf("past the corner the distance is %v, want %v", got,
			math.Sqrt2)
	}
}

// TestARayBesideAManyMemberGroupMissesAndItsPointIsFar
//
//	tests: MeshGroup.Hit, MeshGroup.Distance
//	behaviour: a ray beside every plate of a long row misses; a point beside it is as far as the nearest plate
//	anti-test of: TestGroupNearestTraversalFinishesForADeepHierarchy
//	added: 2026-12-10
//
// Held in full: a ray beside every plate of a long row misses, and a
// point beside the row is as far as the nearest plate.
func TestARayBesideAManyMemberGroupMissesAndItsPointIsFar(t *testing.T) {
	group := plateRow(t)
	ray := maths.Ray{At: maths.V(-5, 1, 0.25), Dir: maths.V(0, -1, 0)}
	if along, hit := group.Hit(ray, 0, 10); hit {
		t.Errorf("a ray beside the row met it at %v", along)
	}
	if got := group.Distance(maths.V(-5, 0, 0)); math.Abs(got-5) > 1e-9 {
		t.Errorf("a point five beside the row is %v from it", got)
	}
}

// TestAWindowThatEndsBeforeAFaceMissesIt
//
//	tests: MeshGroup.Hit
//	behaviour: a window that ends short of a plate misses it and one that reaches it meets it at its distance
//	anti-test of: TestGroupPreservesFiniteRayWindowsAtEveryScale
//	added: 2026-12-10
func TestAWindowThatEndsBeforeAFaceMissesIt(t *testing.T) {
	group := plateRow(t)
	ray := maths.Ray{At: maths.V(0.25, 1, 0.25), Dir: maths.V(0, -1, 0)}
	if along, hit := group.Hit(ray, 0, 0.5); hit {
		t.Errorf("a window ending at a half met a plate at %v", along)
	}
	if along, hit := group.Hit(ray, 0, 2); !hit || math.Abs(along-1) > 1e-9 {
		t.Errorf("a window to two met at %v, %t", along, hit)
	}
}

// TestAGroupDistanceOfAScaledMemberIsTheScaledDistance
//
//	tests: MeshGroup.Distance
//	behaviour: a point three up the y axis is one past a member scaled by two and two past the unscaled one
//	anti-test of: TestGroupDistanceKeepsScaledNearestSurfaceAwayFromHits
//	added: 2026-12-10
//
// Held in full: a point three up the y axis is one past the corner of a
// member scaled by two and two past the unscaled one.
func TestAGroupDistanceOfAScaledMemberIsTheScaledDistance(t *testing.T) {
	point := maths.V(-1, 0, 0)
	plain := scaledLone(t, 0).Distance(point)
	scaled := scaledLone(t, 2).Distance(point)
	if math.Abs(plain-1) > 1e-9 || math.Abs(scaled-1) > 1e-9 {
		t.Errorf("one beside the near edge is %v unscaled, %v scaled", plain,
			scaled)
	}
	far := maths.V(0, 3, 0)
	if got, want := scaledLone(t, 2).Distance(far), 1.0; math.Abs(got-want) >
		1e-9 {
		t.Errorf("one past the scaled corner is %v, want %v", got, want)
	}
	if got := scaledLone(t, 0).Distance(far); math.Abs(got-2) > 1e-9 {
		t.Errorf("two past the unscaled corner is %v", got)
	}
}

// TestAnUnturnedMembersBoundsAreItsMeshs
//
//	tests: MeshGroup.Bounds
//	behaviour: a member left unturned at the origin has the bounds of its mesh, not a turned box
//	anti-test of: TestGroupBoundsAgreeWithRotatedBoxCentreAndHalfWidths
//	added: 2026-12-10
func TestAnUnturnedMembersBoundsAreItsMeshs(t *testing.T) {
	flatBounds := lone(t).Bounds()
	if got := scaledLone(t, 0).Bounds(); got != flatBounds {
		t.Errorf("the group is in %v, its mesh in %v", got, flatBounds)
	}
}

// TestAGroupDoesNotMatchFacesPutInTheWrongPlace
//
//	tests: MeshGroup.Hit
//	behaviour: a member placed three along x is met above its new place and missed above the old one
//	anti-test of: TestGroupMatchesExplicitlyTransformedFaces
//	added: 2026-12-10
func TestAGroupDoesNotMatchFacesPutInTheWrongPlace(t *testing.T) {
	where := maths.Local()
	where.Origin = maths.V(3, 0, 0)
	group, err := NewMeshGroup([]MeshMember{{Mesh: lone(t), Space: where}})
	if err != nil {
		t.Fatal(err)
	}
	if _, hit := group.Hit(down(0.25, 0.25), 0, 10); hit {
		t.Error("a ray above the old place met the moved member")
	}
	if along, hit := group.Hit(down(3.25, 0.25), 0, 10); !hit ||
		math.Abs(along-1) > 1e-9 {
		t.Errorf("a ray above the new place met at %v, %t", along, hit)
	}
}

// TestARayLeavingTheLayersMeetsNothing
//
//	tests: MeshGroup.Hit
//	behaviour: a ray from under a stack of layers, going down, meets none of them
//	anti-test of: TestGroupSearchKeepsTheNearestLayerAlongItsLongestAxis
//	added: 2026-12-10
func TestARayLeavingTheLayersMeetsNothing(t *testing.T) {
	var members []MeshMember
	for layer := 0; layer < 3; layer++ {
		where := maths.Local()
		where.Origin = maths.V(0, 0, float64(layer))
		members = append(members, MeshMember{Mesh: lone(t), Space: where})
	}
	group, err := NewMeshGroup(members)
	if err != nil {
		t.Fatal(err)
	}
	away := maths.Ray{At: maths.V(0.25, 0.25, -1), Dir: maths.V(0, 0, -1)}
	if along, hit := group.Hit(away, 0, 10); hit {
		t.Errorf("a ray leaving the layers met one at %v", along)
	}
}

// TestAListOfOneMeshMemberIsCountedAndTaken
//
//	tests: NewMeshGroup
//	behaviour: a list of one built mesh is counted and made a group of one member
//	anti-test of: TestNewMeshGroupCountsBeforeItLooksAtMembers
//	added: 2026-12-10
func TestAListOfOneMeshMemberIsCountedAndTaken(t *testing.T) {
	group := scaledLone(t, 0)
	if group.MemberCount() != 1 || group.FaceCount() != 1 {
		t.Errorf("%d members and %d faces", group.MemberCount(),
			group.FaceCount())
	}
}

// TestAScaleOfTwoWidensWhatAGroupCovers
//
//	tests: MeshGroup.HitNormal, MeshGroup.Hit
//	behaviour: a ray a quarter past the triangle's slope line meets it at scale two and misses it at scale one
//	anti-test of: TestReferenceMeshGroupKeepsExactHitNormalAndIdentityScale
//	added: 2026-12-10
//
// Held in full: a ray at a quarter past the triangle's slope line meets
// it at a scale of two and misses it at the default scale.
func TestAScaleOfTwoWidensWhatAGroupCovers(t *testing.T) {
	ray := down(0.75, 0.75)
	if _, _, hit := scaledLone(t, 2).HitNormal(ray, 0, 10); !hit {
		t.Error("a scale of two missed a ray inside the widened triangle")
	}
	if _, _, hit := scaledLone(t, 0).HitNormal(ray, 0, 10); hit {
		t.Error("the default scale met a ray outside the triangle")
	}
}

// TestACornerOfAScaledMemberIsPutOutByTheScale
//
//	tests: MeshGroup.HitCorners
//	behaviour: at a scale of two the corners of the face met are two along each axis, not one
//	anti-test of: TestGroupHitCornersWithDefaultScale
//	added: 2026-12-10
func TestACornerOfAScaledMemberIsPutOutByTheScale(t *testing.T) {
	_, corners, hit := scaledLone(t, 2).HitCorners(down(0.25, 0.25), 0, 10)
	if !hit {
		t.Fatal("the ray missed the scaled member")
	}
	want := map[maths.Vec]bool{maths.V(0, 0, 0): true,
		maths.V(2, 0, 0): true, maths.V(0, 2, 0): true}
	for _, corner := range corners {
		if !want[corner] {
			t.Errorf("a corner at %v is not a corner of the scaled face",
				corner)
		}
	}
}

// TestACopyBesideADistanceWalkAllocates
//
//	tests: MeshGroup.Distance, MeshGroup.Members
//	behaviour: a copy of the members made beside a Distance walk counts as allocating, so the count can see it
//	anti-test of: TestANearestWalkThroughAGroupAllocatesNothing
//	added: 2026-12-10
//
// Held in full: a copy of the members made beside a Distance walk is
// counted as allocating, so the count sees the walk's own allocations.
func TestACopyBesideADistanceWalkAllocates(t *testing.T) {
	walk := groupHitRoomWalk{group: plateRow(t), point: aboveThePlate}
	runs := pickedCount(t, "group-hit-room-walks")
	both := testing.AllocsPerRun(runs, func() {
		walk.members()
		walk.distance()
	})
	if both == 0 {
		t.Error("a copy beside a distance walk allocated nothing")
	}
}
