package shape_test

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// TestMeshGroupStorageSeparatesInstancesFromTheirPrototype
//
//	tests: Mesh.Storage, MeshGroup.Storage
//	behaviour: a group accounts for its placements as instances without charging ownership of the mesh
//	added: 2026-12-03
//
// TestMeshGroupStorageSeparatesInstancesFromTheirPrototype checks that
// a group accounts for placements without charging ownership of the mesh.
func TestMeshGroupStorageSeparatesInstancesFromTheirPrototype(t *testing.T) {
	prototype := aSquare(t)
	geometry := prototype.Storage()
	if geometry.Faces != 2 || geometry.Vertices != 4 || geometry.Normals != 0 ||
		geometry.Nodes != 1 || geometry.Instances != 0 || geometry.Immutable || geometry.Bytes == 0 {
		t.Fatalf("square storage = %+v", geometry)
	}
	first := shape.MeshMember{Mesh: prototype, Space: maths.Local()}
	second := first
	second.Space.Origin = maths.V(2, 0, 0)
	members := []shape.MeshMember{first, second}
	group, err := shape.NewMeshGroup(members)
	if err != nil {
		t.Fatal(err)
	}
	members[0] = second
	if group.MemberCount() != 2 || group.Member(0) != first || group.Member(1) != second {
		t.Fatal("the group lost its own member placements")
	}
	instances := group.Storage()
	if instances.Instances != 2 || instances.Nodes != 1 || !instances.Immutable ||
		instances.Faces != 0 || instances.Vertices != 0 || instances.Normals != 0 || instances.Bytes == 0 {
		t.Errorf("instance storage = %+v", instances)
	}
}
