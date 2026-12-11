package thing

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// floatBytes is the bytes in a float64, which a height field holds its
// samples and slopes in.
const floatBytes = 8 // defined: a float64 is eight bytes

// The corners of the triangle the mutable mesh is made of, by csv.
const (
	storageCornersFile = "testdata/storage-corners.csv"
	storageCorners     = 3 // defined: a triangle has three corners
)

// TestStorageCountsSharedPrototypeAcrossGroupsOnce
//
//	tests: Storage
//	behaviour: groups and placements sharing a prototype count its mesh once
//	added: 2026-11-18
//
// Two material groups and direct placements may share one prototype.
// Their logical geometry must not become three copies of its storage: the
// bytes of the whole are the groups' own, and the mesh's once, which is
// the bytes of each counted alone less the mesh counted again for each
// group after the first.
func TestStorageCountsSharedPrototypeAcrossGroupsOnce(t *testing.T) {
	prototype := triangle(t)
	first, err := shape.NewMeshGroup([]shape.MeshMember{
		{Mesh: prototype, Space: maths.Local()},
		{Mesh: prototype, Space: maths.Local()}})
	if err != nil {
		t.Fatal(err)
	}
	second, err := shape.NewMeshGroup([]shape.MeshMember{
		{Mesh: prototype, Space: maths.Local()}})
	if err != nil {
		t.Fatal(err)
	}
	got := Storage([]Thing{{Shape: first}, {Shape: second}, {Shape: first},
		{Shape: prototype}})
	faces := prototype.Storage().Faces
	referenced := first.FaceCount()*pair + second.FaceCount() + faces
	if got.UniqueMeshes != unity || got.UniqueGroups != pair ||
		got.Instances != first.MemberCount()+second.MemberCount() ||
		got.StoredFaces != faces || got.ReferencedFaces != referenced ||
		got.MutableMeshes != nought {
		t.Fatalf("prototype and placement accounting: %+v", got)
	}
	alone := Storage([]Thing{{Shape: prototype}}).OwnedGeometryBytes
	withFirst := Storage([]Thing{{Shape: first}}).OwnedGeometryBytes
	withSecond := Storage([]Thing{{Shape: second}}).OwnedGeometryBytes
	if want := withFirst + withSecond - alone; got.OwnedGeometryBytes != want {
		t.Fatalf("shared storage counted twice: %d bytes, want %d",
			got.OwnedGeometryBytes, want)
	}
	if got.OwnedGeometryBytes >= withFirst+withSecond+alone {
		t.Fatal("the shared mesh was counted for every placement")
	}
	if first.MemberCount() != pair || first.Member(nought).Mesh != prototype {
		t.Fatal("storage changed the assembly")
	}
}

// TestStorageOfDistinctMeshesCountsEachOfThem
//
//	tests: Storage
//	behaviour: two different meshes are two, their bytes the sum of each
//	anti-test of: TestStorageCountsSharedPrototypeAcrossGroupsOnce
//	added: 2026-12-10
func TestStorageOfDistinctMeshesCountsEachOfThem(t *testing.T) {
	one, two := triangle(t), square(t)
	both := Storage([]Thing{{Shape: one}, {Shape: two}})
	alone := Storage([]Thing{{Shape: one}}).OwnedGeometryBytes +
		Storage([]Thing{{Shape: two}}).OwnedGeometryBytes
	if both.UniqueMeshes != pair || both.OwnedGeometryBytes != alone {
		t.Errorf("two meshes: %+v, want %d bytes of two", both, alone)
	}
}

// TestStorageOfAKnownMeshClaimsToBeComplete
//
//	tests: Storage
//	behaviour: a mesh of a known kind is neither mutable nor unknown
//	anti-test of: TestStorageFlagsMutableAndUnaccountedGeometry
//	added: 2026-12-10
func TestStorageOfAKnownMeshClaimsToBeComplete(t *testing.T) {
	got := Storage([]Thing{{Shape: triangle(t)}, {Shape: shape.Plane{}}})
	if got.MutableMeshes != nought || len(got.Unknown) != nought {
		t.Errorf("a known mesh and a plane were flagged: %+v", got)
	}
}

// TestStorageFlagsMutableAndUnaccountedGeometry
//
//	tests: Storage
//	behaviour: a mutable mesh and an uncountable shape are flagged incomplete
//	added: 2026-11-18
func TestStorageFlagsMutableAndUnaccountedGeometry(t *testing.T) {
	var corners []maths.Vec
	for _, row := range readSheet(t, storageCornersFile) {
		corners = append(corners, keyedVec(t, row, ""))
	}
	face := [storageCorners]int{nought, unity, pair}
	made, err := shape.NewMesh(corners, [][storageCorners]int{face}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	got := Storage([]Thing{{Shape: made}, {Shape: shape.Plane{}},
		{Shape: unaccountedShape(t)}})
	if got.MutableMeshes != unity || len(got.Unknown) != unity ||
		got.StoredFaces != unity {
		t.Fatalf("unknown storage claimed complete: %+v", got)
	}
}

// TestStorageCountsAHeightFieldsSamplesAndSlopes
//
//	tests: Storage
//	behaviour: a height field counts by samples, 3 times if shaded, once if twice
//	added: 2026-11-20
//
// A height field is counted by its samples: as many float64 as it has
// samples, worked here from its grid. A field shaded by vertex slopes
// carries two arrays more, as long, and so is three times as big. Neither
// is named among the shapes it cannot count, and a field placed twice is
// counted once.
func TestStorageCountsAHeightFieldsSamplesAndSlopes(t *testing.T) {
	flat := grid(t)
	_, side, _, _, _, _ := flat.Pack()
	samples := uint64(side * side)
	got := Storage([]Thing{{Shape: flat}, {Shape: flat}})
	if want := samples * floatBytes; got.OwnedGeometryBytes != want ||
		len(got.Unknown) != nought {
		t.Errorf("a flat field of %d samples: %+v, want %d bytes", samples,
			got, want)
	}
	shaded, err := flat.WithApproximateSmoothNormals()
	if err != nil {
		t.Fatal(err)
	}
	got = Storage([]Thing{{Shape: shaded}})
	arrays := uint64(sampleArrays + slopeArrays)
	if want := arrays * samples * floatBytes; got.OwnedGeometryBytes != want {
		t.Errorf("a shaded field of %d samples: %d bytes, want %d", samples,
			got.OwnedGeometryBytes, want)
	}
}

// TestAShapeStorageCannotCountAddsNoBytes
//
//	tests: Storage
//	behaviour: a shape it cannot count adds no bytes to the owned geometry
//	anti-test of: TestStorageCountsAHeightFieldsSamplesAndSlopes
//	added: 2026-11-20
func TestAShapeStorageCannotCountAddsNoBytes(t *testing.T) {
	unaccounted := Storage([]Thing{{Shape: unaccountedShape(t)}})
	if unaccounted.OwnedGeometryBytes != nought {
		t.Errorf("an unaccounted shape added %d bytes",
			unaccounted.OwnedGeometryBytes)
	}
}

// storageMutableTriangle is the triangle of the csv corners, a mesh that
// a caller may still change.
func storageMutableTriangle(t *testing.T) *shape.Mesh {
	t.Helper()
	var corners []maths.Vec
	for _, row := range readSheet(t, storageCornersFile) {
		corners = append(corners, keyedVec(t, row, ""))
	}
	made, err := shape.NewMesh(corners,
		[][storageCorners]int{{nought, unity, pair}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestStorageOfAMeshOutsideAnyGroupCountsNoGroup
//
//	tests: Storage, Count
//	behaviour: a mutable mesh placed alone is no group, references its face
//	anti-test of: TestStorageAndCensusCountAGroupedReferenceMesh
//	added: 2026-12-10
//
// A mesh in a group is referenced once for each member; a mesh placed
// alone is no group, holds one face, references that one face, and is
// counted once in the census.
func TestStorageOfAMeshOutsideAnyGroupCountsNoGroup(t *testing.T) {
	alone := storageMutableTriangle(t)
	got := Storage([]Thing{{Shape: alone}})
	if got.UniqueGroups != nought ||
		got.MutableMeshes != unity || got.StoredFaces != unity ||
		got.ReferencedFaces != unity {
		t.Errorf("a mesh placed alone: %+v", got)
	}
	world := NewWorld()
	world.Add(Thing{Shape: alone})
	staged, err := Count(world)
	if err != nil {
		t.Fatal(err)
	}
	if faces := staged.Placed[nought].Faces; faces == nil || *faces != unity {
		t.Errorf("the census of a mesh placed alone = %+v", staged.Placed[nought])
	}
}

// TestStorageAndCensusCountAGroupedReferenceMesh
//
//	tests: Storage, Count
//	behaviour: legacy mutable meshes count in grouped storage and census
//	added: 2026-12-03
func TestStorageAndCensusCountAGroupedReferenceMesh(t *testing.T) {
	triangle := storageMutableTriangle(t)
	member := shape.MeshMember{Mesh: triangle, Space: maths.Local()}
	group, err := shape.NewMeshGroup([]shape.MeshMember{member, member})
	if err != nil {
		t.Fatal(err)
	}
	world := NewWorld()
	world.Add(Thing{Shape: group})
	world.Add(Thing{Shape: triangle})
	storage := Storage([]Thing{*world.Things[0], *world.Things[1]})
	if storage.MutableMeshes != unity || storage.UniqueMeshes != unity ||
		storage.StoredFaces != unity || storage.ReferencedFaces != storageCorners {
		t.Errorf("reference prototype storage = %+v", storage)
	}
	staged, err := Count(world)
	if err != nil {
		t.Fatal(err)
	}
	if faceCount := staged.Placed[1].Faces; faceCount == nil || *faceCount != unity {
		t.Errorf("reference mesh census = %+v", staged.Placed[1])
	}
}
