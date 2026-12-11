package weathering

import (
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestEachCellKeepsItsTrianglesInTheOrderTheyCame
//
//	tests: Shelter.ready
//	behaviour: once the cells are worked each run holds its triangles rising, the runs one after another
//	added: 2026-11-20
func TestEachCellKeepsItsTrianglesInTheOrderTheyCame(t *testing.T) {
	shelter := worldWith(moderateSide, everything)
	shelter.ready()
	for cell, slot := range shelter.cells {
		run := shelter.entries[shelter.offsets[slot]:shelter.offsets[slot+1]]
		if len(run) == 0 || !slices.IsSorted(run) {
			t.Errorf("cell %v holds %v, want places rising", cell, run)
		}
	}
	if last := shelter.offsets[len(shelter.offsets)-1]; int(last) !=
		len(shelter.entries) || shelter.offsets[0] != 0 {
		t.Errorf("runs from %d to %d over %d places", shelter.offsets[0],
			last, len(shelter.entries))
	}
}

// TestAPointInNoCellAsksOnlyTheLarge
//
//	tests: Shelter.kept
//	behaviour: a point over no cell's triangle is asked only about the large list
//	added: 2026-11-20
func TestAPointInNoCellAsksOnlyTheLarge(t *testing.T) {
	shelter := worldWith(kilometres, largeFootprint)
	shelter.ready()
	kept := shelter.kept(maths.V(-kilometres, 0, -kilometres))
	if len(kept[0]) != 0 || len(kept[1]) != facesOfPlate {
		t.Errorf("%d in the cell and %d large, want none and %d",
			len(kept[0]), len(kept[1]), facesOfPlate)
	}
}

// TestAPointInACellAsksItsCellAndTheLarge
//
//	tests: Shelter.kept
//	behaviour: a point over a small plate is asked about that plate's cell as well as the large list
//	anti-test of: TestAPointInNoCellAsksOnlyTheLarge
//	added: 2026-12-10
func TestAPointInACellAsksItsCellAndTheLarge(t *testing.T) {
	shelter := worldWith(kilometres, largeFootprint)
	shelter.ready()
	kept := shelter.kept(maths.V(1, 0, 1))
	if len(kept[0]) == 0 || len(kept[1]) != facesOfPlate {
		t.Errorf("%d in the cell and %d large, want some and %d",
			len(kept[0]), len(kept[1]), facesOfPlate)
	}
}

// TestAddingAfterALookPanics
//
//	tests: Shelter.Add
//	behaviour: a triangle added after the first look would be on no cell's run, so Add refuses it out loud
//	anti-test of: TestEachCellKeepsItsTrianglesInTheOrderTheyCame
//	added: 2026-11-20
func TestAddingAfterALookPanics(t *testing.T) {
	shelter := worldWith(smallSide, everything)
	shelter.Above(maths.V(1, 0, 1), plateHeight)
	defer func() {
		if recover() == nil {
			t.Error("a triangle added after a look was taken quietly")
		}
	}()
	plateAt(shelter, maths.V(0, plateHeight, 0),
		maths.V(smallSide, plateHeight, smallSide), "late")
}
