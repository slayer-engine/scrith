//go:build shapecount

package shape

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAScanForTheNearestFaceAsksAboutEveryFace
//
//	tests: Mesh.nearest
//	behaviour: a scan of every face for the nearest to a point asks about every face, past the tree's limit
//	anti-test of: TestTheNearerBoxIsLookedInFirstForAPoint
//	added: 2026-12-10
func TestAScanForTheNearestFaceAsksAboutEveryFace(t *testing.T) {
	m := plates(t, towerFaces)
	point := maths.V(0, 0, -5)
	asked := askedWhile(func() {
		for _, face := range m.tris {
			askedAbout()
			closest(point, vec(face.p[0]), vec(face.p[1]), vec(face.p[2]))
		}
	})
	if asked != towerFaces || asked <= towerFaces/askedOfAtMost {
		t.Errorf("a scan asked about %d of %d faces", asked, towerFaces)
	}
}
