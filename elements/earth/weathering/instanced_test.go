package weathering

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// standings is how many places one design stands in, in the test that
// it is laid once: enough that a copy a place would show. picked.
const standings = 1000

// plateGroup is a roof plate as a group of one member, a design that
// can stand in many places.
func plateGroup(t *testing.T) *shape.MeshGroup {
	t.Helper()
	plate := roofPlate(plateHeight)
	made, err := shape.NewMesh(plate.Vertices, plate.Faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	group, err := shape.NewMeshGroup([]shape.MeshMember{{Mesh: made,
		Space: maths.Subspace{Scale: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	return group
}

// turnedPlace is an upright place: moved, turned about the vertical and
// twice as large as the design's own space.
var turnedPlace = maths.Subspace{Origin: maths.V(40, 1, -25),
	Orientation: maths.About(maths.YAxis, 0.5), Scale: 2}

// TestAGroupStoodUprightIsFoundAsIfLaid
//
//	tests: Shelter.holdPlaced, Shelter.Above, Shelter.Below
//	behaviour: a design stood upright is found over and under a point as the group laid triangle by triangle
//	added: 2026-11-21
func TestAGroupStoodUprightIsFoundAsIfLaid(t *testing.T) {
	group := plateGroup(t)
	stood, laid := NewShelter(shelterBlock), NewShelter(shelterBlock)
	stood.holdPlaced(group, turnedPlace, "roof")
	laid.hold(group, turnedPlace.Out, "roof")
	middle := turnedPlace.Out(maths.V(smallSide/2, 0, smallSide/2))
	for _, from := range []maths.Vec{middle, middle.Add(maths.V(0, 20, 0)),
		turnedPlace.Out(maths.V(smallSide+1, 0, smallSide/2))} {
		rise, name, found := stood.Above(from, 4*plateHeight)
		wantRise, wantName, wantFound := laid.Above(from, 4*plateHeight)
		if found != wantFound || name != wantName ||
			math.Abs(rise-wantRise) > 1e-9 {
			t.Errorf("above %v: %v %q %v stood, %v %q %v laid", from, rise,
				name, found, wantRise, wantName, wantFound)
		}
		fall, found := stood.Below(from, 40)
		wantFall, wantFound := laid.Below(from, 40)
		if found != wantFound || math.Abs(fall-wantFall) > 1e-9 {
			t.Errorf("below %v: %v %v stood, %v %v laid", from, fall,
				found, wantFall, wantFound)
		}
	}
	if len(stood.standing) != 1 || len(stood.all) != 0 {
		t.Errorf("%d standings and %d laid, want one and none",
			len(stood.standing), len(stood.all))
	}
}

// TestAGroupStoodUprightIsNotFoundWhereItIsNot
//
//	tests: Shelter.holdPlaced, Shelter.Above, Shelter.Below
//	behaviour: a design stood at an upright place is found over no point far from it and under none
//	anti-test of: TestAGroupStoodUprightIsFoundAsIfLaid
//	added: 2026-12-10
func TestAGroupStoodUprightIsNotFoundWhereItIsNot(t *testing.T) {
	shelter := NewShelter(shelterBlock)
	shelter.holdPlaced(plateGroup(t), turnedPlace, "roof")
	far := maths.V(1000, 0, 1000)
	if _, _, found := shelter.Above(far, 4*plateHeight); found {
		t.Error("a design was found over a point far from it")
	}
	if _, found := shelter.Below(far.Add(maths.V(0, 20, 0)), 40); found {
		t.Error("a design was found under a point far from it")
	}
}

// TestADesignStoodManyTimesIsLaidOnce
//
//	tests: Shelter.holdPlaced
//	behaviour: a group stood in a thousand places costs its triangles once and a standing a place
//	added: 2026-11-21
func TestADesignStoodManyTimesIsLaidOnce(t *testing.T) {
	group := plateGroup(t)
	shelter := NewShelter(shelterBlock)
	for index := range standings {
		origin := maths.V(float64(index)*3*smallSide, 0, 0)
		shelter.holdPlaced(group, maths.Subspace{Origin: origin}, "roof")
	}
	if _, _, found := shelter.Above(underRoof, 2*plateHeight); !found {
		t.Error("no roof over the first plate")
	}
	if len(shelter.designs) != 1 || len(shelter.standing) != standings ||
		len(shelter.all) != 0 {
		t.Errorf("%d designs, %d standings, %d laid; want 1, %d, 0",
			len(shelter.designs), len(shelter.standing), len(shelter.all),
			standings)
	}
	for _, made := range shelter.designs {
		if len(made.all) != facesOfPlate {
			t.Errorf("a design of %d triangles, want %d", len(made.all),
				facesOfPlate)
		}
	}
	if shelter.next != standings*facesOfPlate {
		t.Errorf("order runs to %d, want %d", shelter.next,
			standings*facesOfPlate)
	}
}

// TestAGroupNotUprightIsLaid
//
//	tests: Shelter.holdPlaced
//	behaviour: a group whose place loses the world's up, here upside down, is laid in the world, not stood
//	anti-test of: TestADesignStoodManyTimesIsLaidOnce
//	added: 2026-11-21
//
// a group laid in the world stands as no design.
func TestAGroupNotUprightIsLaid(t *testing.T) {
	shelter := NewShelter(shelterBlock)
	over := maths.Subspace{Orientation: maths.About(maths.XAxis, math.Pi)}
	shelter.holdPlaced(plateGroup(t), over, "roof")
	shelter.Below(maths.V(0, 0, 0), 1)
	if len(shelter.standing) != 0 || len(shelter.all) != facesOfPlate {
		t.Errorf("%d standings and %d laid, want none and %d",
			len(shelter.standing), len(shelter.all), facesOfPlate)
	}
}

// TestALowerSurfaceWinsWhicheverIsHeldLater
//
//	tests: Shelter.holdPlaced, Shelter.Above
//	behaviour: of two roofs at different heights the lower is found, whichever of them is held later or stood
//	anti-test of: TestALaterSurfaceWinsATieLaidOrStood
//	added: 2026-12-10
func TestALowerSurfaceWinsWhicheverIsHeldLater(t *testing.T) {
	for _, standingFirst := range []bool{true, false} {
		shelter := NewShelter(shelterBlock)
		high := maths.Subspace{Origin: maths.V(0, plateHeight, 0)}
		if standingFirst {
			shelter.holdPlaced(plateGroup(t), high, "high")
			shelter.hold(roofPlate(plateHeight), inPlace, "low")
		} else {
			shelter.hold(roofPlate(plateHeight), inPlace, "low")
			shelter.holdPlaced(plateGroup(t), high, "high")
		}
		_, name, found := shelter.Above(underRoof, 4*plateHeight)
		if !found || name != "low" {
			t.Errorf("standing first %v: found %q, want the low one",
				standingFirst, name)
		}
	}
}

// TestALaterSurfaceWinsATieLaidOrStood
//
//	tests: Shelter.holdPlaced, Shelter.Above
//	behaviour: of two roofs at one height the one held later is found, whichever is laid and whichever stood
//	added: 2026-11-21
func TestALaterSurfaceWinsATieLaidOrStood(t *testing.T) {
	for _, standingFirst := range []bool{true, false} {
		shelter := NewShelter(shelterBlock)
		if standingFirst {
			shelter.holdPlaced(plateGroup(t), maths.Subspace{}, "first")
			shelter.hold(roofPlate(plateHeight), inPlace, "second")
		} else {
			shelter.hold(roofPlate(plateHeight), inPlace, "first")
			shelter.holdPlaced(plateGroup(t), maths.Subspace{}, "second")
		}
		_, name, found := shelter.Above(underRoof, 2*plateHeight)
		if !found || name != "second" {
			t.Errorf("standing first %v: found %q, want the second",
				standingFirst, name)
		}
	}
}

// TestUprightIsTurnedOnlyAboutTheVertical
//
//	tests: upright
//	behaviour: each way a place can lose the world's up is refused, and a turn about the vertical alone is kept
//	anti-test of: TestAGroupStoodUprightIsFoundAsIfLaid
//	added: 2026-11-21
func TestUprightIsTurnedOnlyAboutTheVertical(t *testing.T) {
	for _, each := range []struct {
		place maths.Subspace
		want  bool
	}{
		{maths.Subspace{}, true},
		{turnedPlace, true},
		{maths.Subspace{Orientation: maths.About(maths.XAxis, 0.1)}, false},
		{maths.Subspace{Orientation: maths.About(maths.ZAxis, 0.1)}, false},
		{maths.Subspace{Scale: -1}, false},
		{maths.Subspace{Scale: math.Inf(1)}, false},
	} {
		if got := upright(each.place); got != each.want {
			t.Errorf("upright(%+v) = %v, want %v", each.place, got,
				each.want)
		}
	}
}

// plateMesh is a roof plate as a mesh on its own, not in a group.
func plateMesh(t *testing.T) *shape.Mesh {
	t.Helper()
	plate := roofPlate(plateHeight)
	made, err := shape.NewMesh(plate.Vertices, plate.Faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestAMeshStoodManyTimesIsLaidOnce
//
//	tests: Shelter.holdPlaced
//	behaviour: a mesh stood in a thousand places is a design, its triangles kept once, a standing a place
//	added: 2026-11-21
//
// the mesh is not a group, and is a design as a group is.
func TestAMeshStoodManyTimesIsLaidOnce(t *testing.T) {
	plate := plateMesh(t)
	shelter := NewShelter(shelterBlock)
	for index := range standings {
		origin := maths.V(float64(index)*3*smallSide, 0, 0)
		shelter.holdPlaced(plate, maths.Subspace{Origin: origin}, "roof")
	}
	if _, _, found := shelter.Above(underRoof, 2*plateHeight); !found {
		t.Error("no roof over the first plate")
	}
	if len(shelter.designs) != 1 || len(shelter.standing) != standings ||
		len(shelter.all) != 0 {
		t.Errorf("%d designs, %d standings, %d laid; want 1, %d, 0",
			len(shelter.designs), len(shelter.standing), len(shelter.all),
			standings)
	}
}

// TestAMeshStoodOnceIsLaid
//
//	tests: Shelter.holdPlaced
//	behaviour: a mesh held in one place is laid in the world as before, with no design of its own
//	anti-test of: TestAMeshStoodManyTimesIsLaidOnce
//	added: 2026-11-21
func TestAMeshStoodOnceIsLaid(t *testing.T) {
	shelter := NewShelter(shelterBlock)
	shelter.holdPlaced(plateMesh(t), maths.Subspace{}, "roof")
	if _, _, found := shelter.Above(underRoof, 2*plateHeight); !found {
		t.Error("no roof over the plate")
	}
	if len(shelter.designs) != 0 || len(shelter.all) != facesOfPlate {
		t.Errorf("%d designs and %d laid, want none and %d",
			len(shelter.designs), len(shelter.all), facesOfPlate)
	}
}
