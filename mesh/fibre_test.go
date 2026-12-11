package mesh

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// shaftField is a fibre field for a body whose every corner has its
// centreline on the z axis and its tangent along it, or at the corner
// itself where onCorners is set. Each shaft ends where one of ends does.
func shaftField(corners []maths.Vec, onCorners bool, ends ...int) FibreField {
	field := FibreField{FaceEnds: ends}
	for _, corner := range corners {
		centre := maths.V(0, 0, corner.Z)
		if onCorners {
			centre = corner
		}
		field.Centres = append(field.Centres, centre)
		field.Tangents = append(field.Tangents, maths.V(0, 0, 1))
	}
	return field
}

// fibreCube is the cube as one shaft along z.
func fibreCube(t *testing.T) *Mesh {
	t.Helper()
	corners := cubeCorners()
	made, err := NewWithFibres(corners, corners, cubeFaces(), nil,
		shaftField(corners, false, 12))
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// fibreCubes is two cubes, three apart along x, each a shaft.
func fibreCubes(t *testing.T) *Mesh {
	t.Helper()
	pair := together(cubeAt(maths.V(0, 0, 0)), cubeAt(maths.V(3, 0, 0)))
	made, err := NewWithFibres(pair.corners, pair.corners, pair.faces, nil,
		shaftField(pair.corners, false, 12, 24))
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestNewWithFibresKeepsFramesForAClosedShaft
//
//	tests: NewWithFibres, Mesh.HasFibres
//	behaviour: a closed cube with a frame at each corner is a mesh that has fibres, and a plain mesh has none
//	added: 2026-12-10
func TestNewWithFibresKeepsFramesForAClosedShaft(t *testing.T) {
	made := fibreCube(t)
	if !made.HasFibres() || made.FaceCount() != 12 {
		t.Fatal("the shaft lost its frames or faces")
	}
	if cube(t).HasFibres() {
		t.Error("a mesh made without frames has fibres")
	}
}

// TestNewWithFibresRefusesFramesThatDoNotFit
//
//	tests: NewWithFibres
//	behaviour: bad frames, tangents, centres, face ranges, faces and an open mesh are each refused
//	anti-test of: TestNewWithFibresKeepsFramesForAClosedShaft
//	added: 2026-12-10
func TestNewWithFibresRefusesFramesThatDoNotFit(t *testing.T) {
	corners := cubeCorners()
	faces := cubeFaces()
	spoil := map[string]func(*FibreField){
		"a centre short":      func(f *FibreField) { f.Centres = f.Centres[1:] },
		"a tangent short":     func(f *FibreField) { f.Tangents = f.Tangents[1:] },
		"a tangent too long":  func(f *FibreField) { f.Tangents[3] = maths.V(0, 0, 2) },
		"a centre not number": func(f *FibreField) { f.Centres[2] = maths.V(0, 0, math.NaN()) },
		"an empty range":      func(f *FibreField) { f.FaceEnds = []int{6, 6, 12} },
		"a range past faces":  func(f *FibreField) { f.FaceEnds = []int{20} },
		"ranges that stop":    func(f *FibreField) { f.FaceEnds = []int{6} },
	}
	for name, mend := range spoil {
		field := shaftField(corners, false, 12)
		mend(&field)
		if _, err := NewWithFibres(corners, corners, faces, nil, field); !errors.Is(err, ErrMesh) {
			t.Errorf("%s: taken, or refused for another reason: %v", name, err)
		}
	}
	badFaces := append([][triangleCorners]int{{0, 1, 99}}, faces[1:]...)
	if _, err := NewWithFibres(corners, corners, badFaces, nil,
		shaftField(corners, false, 12)); err == nil {
		t.Error("a face naming a corner there is not was taken")
	}
	sheet := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}
	if _, err := NewWithFibres(sheet, sheet, [][triangleCorners]int{{0, 1, 2}}, nil,
		shaftField(sheet, false, 1)); !errors.Is(err, ErrMesh) {
		t.Errorf("an open sheet was made a shaft: %v", err)
	}
}

// TestFibreAtRecoversTheFrameWhereARayMetAShaft
//
//	tests: Mesh.FibreAt
//	behaviour: a hit on a shaft's side gives point, tangent, radial, normal and shaft; on its centreline, the face
//	added: 2026-12-10
func TestFibreAtRecoversTheFrameWhereARayMetAShaft(t *testing.T) {
	made := fibreCube(t)
	met := metOn(t, made, maths.V(-2, .1, .2), maths.V(1, 0, 0))
	hit, ok := made.FibreAt(met)
	if !ok {
		t.Fatal("no frame at a hit on the side")
	}
	if hit.Tangent != maths.V(0, 0, 1) || hit.Shaft != 0 || hit.Radial.X >= 0 ||
		hit.Normal != maths.V(-1, 0, 0) || hit.Point.X > -.49 {
		t.Errorf("the frame is %+v", hit)
	}
	corners := cubeCorners()
	spine, err := NewWithFibres(corners, corners, cubeFaces(), nil,
		shaftField(corners, true, 12))
	if err != nil {
		t.Fatal(err)
	}
	side := metOn(t, spine, maths.V(-2, .1, .2), maths.V(1, 0, 0))
	if hit, ok = spine.FibreAt(side); !ok || hit.Radial != maths.V(-1, 0, 0) {
		t.Errorf("a hit on the centreline gives %+v, %v", hit, ok)
	}
}

// TestFibreAtRefusesWhatHasNoFrame
//
//	tests: Mesh.FibreAt
//	behaviour: a mesh without frames, a face past the mesh and a hit on a cap's centre give no frame
//	anti-test of: TestFibreAtRecoversTheFrameWhereARayMetAShaft
//	added: 2026-12-10
func TestFibreAtRefusesWhatHasNoFrame(t *testing.T) {
	plain := cube(t)
	met := metOn(t, plain, maths.V(-2, .1, .2), maths.V(1, 0, 0))
	if _, ok := plain.FibreAt(met); ok {
		t.Error("a plain mesh has a frame")
	}
	made := fibreCube(t)
	if _, ok := made.FibreAt(Met{face: 99}); ok {
		t.Error("a face past the mesh has a frame")
	}
	corners := cubeCorners()
	spine, err := NewWithFibres(corners, corners, cubeFaces(), nil,
		shaftField(corners, true, 12))
	if err != nil {
		t.Fatal(err)
	}
	lid := metOn(t, spine, maths.V(.1, .2, 2), maths.V(0, 0, -1))
	if _, ok := spine.FibreAt(lid); ok {
		t.Error("the centre of a cap has a radial")
	}
}

// TestFibreBlocksCountsTheExitThroughItsOwnShaftOnce
//
//	tests: Mesh.FibreBlocks
//	behaviour: a ray from inside a shaft is blocked only by a later shaft, from outside by the first thing met
//	added: 2026-12-10
func TestFibreBlocksCountsTheExitThroughItsOwnShaftOnce(t *testing.T) {
	pair := fibreCubes(t)
	along := maths.Ray{At: maths.V(0, .1, .2), Dir: maths.V(1, 0, 0)}
	if !pair.FibreBlocks(along, 10, 0, true) {
		t.Error("a ray leaving one shaft for another is not blocked")
	}
	if !pair.FibreBlocks(along, 10, 1, true) {
		t.Error("a ray from inside another shaft is not blocked by this one")
	}
	outside := maths.Ray{At: maths.V(-2, .1, .2), Dir: maths.V(1, 0, 0)}
	if !pair.FibreBlocks(outside, 10, 0, false) {
		t.Error("a ray from outside is not blocked")
	}
	if !pair.FibreBlocks(outside, 10, 0, true) {
		t.Error("a ray entering a shaft is not blocked")
	}
}

// TestFibreBlocksLetsTheExitThroughItsOwnShaftPass
//
//	tests: Mesh.FibreBlocks
//	behaviour: a ray leaving its only shaft, or missing every shaft, is not blocked
//	anti-test of: TestFibreBlocksCountsTheExitThroughItsOwnShaftOnce
//	added: 2026-12-10
func TestFibreBlocksLetsTheExitThroughItsOwnShaftPass(t *testing.T) {
	alone := fibreCube(t)
	leaving := maths.Ray{At: maths.V(0, .1, .2), Dir: maths.V(1, 0, 0)}
	if alone.FibreBlocks(leaving, 10, 0, true) {
		t.Error("the one exit through its own shaft blocked the ray")
	}
	wide := maths.Ray{At: maths.V(-2, 5, .2), Dir: maths.V(1, 0, 0)}
	if alone.FibreBlocks(wide, 10, 0, false) {
		t.Error("a ray that misses was blocked")
	}
}
