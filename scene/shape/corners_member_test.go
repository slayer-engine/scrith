package shape

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// TestMemberCornersReturnsNoneForAMissedMesh
//
//	tests: memberCorners
//	behaviour: a ray stopped short of the face gives no corners
//	anti-test of: TestGroupHitCornersArePutOutOfTheMembersPlace
//	added: 2026-12-03
//
// TestMemberCornersReturnsNoneForAMissedMesh exercises the miss result
// when a corner query finds no face in the requested interval.
func TestMemberCornersReturnsNoneForAMissedMesh(t *testing.T) {
	solid, err := mesh.New(corner[:meshCorners], windFloor(), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	ray := maths.Ray{At: maths.V(half/2, half/2, -unity), Dir: maths.ZAxis}
	if corners, ok := memberCorners(solid, ray, nought, half); ok || corners != ([3]maths.Vec{}) {
		t.Errorf("a ray stopped short of its face returned corners %v, found %t", corners, ok)
	}
}
