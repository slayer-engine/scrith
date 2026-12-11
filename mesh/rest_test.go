package mesh

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAMeshWithRestPointsIsPosed
//
//	tests: NewWithRestPoints, Mesh.Posed
//	behaviour: a mesh made with rest points is posed
//	added: 2026-11-20
func TestAMeshWithRestPointsIsPosed(t *testing.T) {
	corners := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0),
		maths.V(0, 1, 0)}
	made, err := NewWithRestPoints(corners, corners, [][3]int{{0, 1, 2}},
		nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if !made.Posed() {
		t.Fatal("a mesh with rest points is not posed")
	}
}

// TestAMeshWithoutRestPointsIsNotPosed
//
//	tests: New, Mesh.Posed
//	behaviour: a mesh made without rest points is not posed
//	anti-test of: TestAMeshWithRestPointsIsPosed
//	added: 2026-11-20
func TestAMeshWithoutRestPointsIsNotPosed(t *testing.T) {
	made, err := New([]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0),
		maths.V(0, 1, 0)}, [][3]int{{0, 1, 2}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if made.Posed() {
		t.Fatal("a mesh without rest points is posed")
	}
}
