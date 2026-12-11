package weathering

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestAPieceWithNoAreaAddsNothingToTheWorld
//
//	tests: builder.add
//	behaviour: a collected quad of one point, which the mesh refuses, adds no thing to the world
//	added: 2026-12-10
func TestAPieceWithNoAreaAddsNothingToTheWorld(t *testing.T) {
	world := thing.NewWorld()
	var collected builder
	collected.quad(maths.Vec{}, maths.Vec{}, maths.Vec{}, maths.Vec{})
	collected.add(world, &thing.Material{Name: "refused"})
	if len(world.Things) != 0 {
		t.Errorf("a piece of no area added %d things", len(world.Things))
	}
}

// TestAPieceWithAreaIsAddedAsOneThing
//
//	tests: builder.add
//	behaviour: a collected quad a metre square is added to the world as one thing
//	anti-test of: TestAPieceWithNoAreaAddsNothingToTheWorld
//	added: 2026-12-10
func TestAPieceWithAreaIsAddedAsOneThing(t *testing.T) {
	world := thing.NewWorld()
	var collected builder
	collected.quad(maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(1, 1, 0),
		maths.V(0, 1, 0))
	collected.add(world, &thing.Material{Name: "added"})
	if len(world.Things) != 1 {
		t.Errorf("a piece with area added %d things", len(world.Things))
	}
}

// the numbers the stood-design tests lay out by
const (
	// tinyFootprint is a footprint, in cells, that any plate is wider than.
	tinyFootprint = 1
	// groundSamples is how many samples a side of the test height field has.
	groundSamples = 2
)

// plateStoodTwice is a shelter with the roof plate mesh held in two places,
// so that it is a design.
func plateStoodTwice(t *testing.T, plate shape.Shape) *Shelter {
	t.Helper()
	shelter := NewShelter(shelterBlock)
	for index := range 2 {
		origin := maths.V(float64(index)*3*smallSide, 0, 0)
		shelter.holdPlaced(plate, maths.Subspace{Origin: origin}, "roof")
	}
	return shelter
}

// TestAShapeThatIsNoMeshIsNeverStoodAsADesign
//
//	tests: Shelter.holdPlaced
//	behaviour: a height field held at an upright place is laid as held, not counted as a design to stand
//	added: 2026-12-10
func TestAShapeThatIsNoMeshIsNeverStoodAsADesign(t *testing.T) {
	ground, err := shape.NewHeightField(make([]float64,
		groundSamples*groundSamples), groundSamples, smallSide)
	if err != nil {
		t.Fatal(err)
	}
	shelter := NewShelter(shelterBlock)
	shelter.holdPlaced(ground, maths.Subspace{}, "ground")
	shelter.holdPlaced(ground, maths.Subspace{}, "ground")
	if shelter.uses != nil || len(shelter.standing) != 0 {
		t.Errorf("uses %v and %d standings for a shape that is no mesh",
			shelter.uses, len(shelter.standing))
	}
}

// TestAMeshHeldInTwoPlacesCountsAsADesign
//
//	tests: Shelter.holdPlaced
//	behaviour: a mesh held twice at upright places is counted as a design used twice
//	anti-test of: TestAShapeThatIsNoMeshIsNeverStoodAsADesign
//	added: 2026-12-10
func TestAMeshHeldInTwoPlacesCountsAsADesign(t *testing.T) {
	plate := plateMesh(t)
	shelter := plateStoodTwice(t, plate)
	if shelter.uses[plate] != 2 {
		t.Errorf("a plate used %d times, held twice", shelter.uses[plate])
	}
}

// TestADesignWithNoFlatTriangleIsNeverStood
//
//	tests: Shelter.stand, designOf
//	behaviour: a mesh of one upright wall, held in two places, keeps no standing and shelters nothing
//	added: 2026-12-10
func TestADesignWithNoFlatTriangleIsNeverStood(t *testing.T) {
	wall, err := shape.NewMesh([]maths.Vec{maths.V(0, 0, 0),
		maths.V(smallSide, 0, 0), maths.V(smallSide, smallSide, 0),
		maths.V(0, smallSide, 0)}, [][3]int{{0, 1, 2}, {0, 2, 3}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	shelter := plateStoodTwice(t, wall)
	if _, _, found := shelter.Above(maths.V(0, -1, 0),
		4*smallSide); found {
		t.Error("a wall with no flat face sheltered a place")
	}
	if len(shelter.standing) != 0 {
		t.Errorf("%d standings of a design with no flat triangle",
			len(shelter.standing))
	}
}

// TestAFlatDesignHeldTwiceIsStoodTwice
//
//	tests: Shelter.stand
//	behaviour: a flat plate held in two places keeps a standing in each
//	anti-test of: TestADesignWithNoFlatTriangleIsNeverStood
//	added: 2026-12-10
func TestAFlatDesignHeldTwiceIsStoodTwice(t *testing.T) {
	shelter := plateStoodTwice(t, plateMesh(t))
	if _, _, found := shelter.Above(underRoof, 2*plateHeight); !found {
		t.Error("no roof over the first plate")
	}
	if len(shelter.standing) != 2 {
		t.Errorf("%d standings of a plate held twice", len(shelter.standing))
	}
}

// TestAStandingWiderThanTheLargeFootprintIsKeptOnTheLargeList
//
//	tests: Shelter.settleStanding
//	behaviour: a standing over more cells than the large footprint is listed large, not in cells, and shelters
//	added: 2026-12-10
func TestAStandingWiderThanTheLargeFootprintIsKeptOnTheLargeList(t *testing.T) {
	shelter := NewShelter(shelterBlock)
	shelter.largeAbove = tinyFootprint
	shelter.holdPlaced(plateGroup(t), maths.Subspace{}, "roof")
	if _, _, found := shelter.Above(underRoof, 2*plateHeight); !found {
		t.Error("no roof over a plate kept large")
	}
	if len(shelter.standingLarge) != 1 || len(shelter.standingCells) != 0 {
		t.Errorf("%d large and %d in cells, want one and none",
			len(shelter.standingLarge), len(shelter.standingCells))
	}
}

// TestAStandingWithinTheLargeFootprintIsKeptInCells
//
//	tests: Shelter.settleStanding
//	behaviour: the same plate under the usual large footprint is kept in cells and not listed large
//	anti-test of: TestAStandingWiderThanTheLargeFootprintIsKeptOnTheLargeList
//	added: 2026-12-10
func TestAStandingWithinTheLargeFootprintIsKeptInCells(t *testing.T) {
	shelter := NewShelter(shelterBlock)
	shelter.holdPlaced(plateGroup(t), maths.Subspace{}, "roof")
	if _, _, found := shelter.Above(underRoof, 2*plateHeight); !found {
		t.Error("no roof over a plate kept in cells")
	}
	if len(shelter.standingLarge) != 0 || len(shelter.standingCells) == 0 {
		t.Errorf("%d large and %d in cells, want none and some",
			len(shelter.standingLarge), len(shelter.standingCells))
	}
}
