package weathering

import (
	"math"
	"sync"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// lookers is how many goroutines look in one shelter at once in the test
// of the first look: more than one, so the first is raced. picked.
const lookers = 16

// roofPlate is a flat square of smallSide at height, as a shape.Mesh of
// two triangles in its own space.
func roofPlate(height float64) *shape.Mesh {
	return &shape.Mesh{Vertices: []maths.Vec{maths.V(0, height, 0),
		maths.V(smallSide, height, 0), maths.V(smallSide, height, smallSide),
		maths.V(0, height, smallSide)},
		Faces: [][3]int{{0, 1, 2}, {0, 2, 3}}}
}

// inPlace is the way out of a shape's own space that leaves it where it
// is.
func inPlace(point maths.Vec) maths.Vec { return point }

// underRoof is a point under the middle of a roof plate, on the ground.
var underRoof = maths.V(smallSide/2, 0, smallSide/2)

// TestNothingIsLaidBeforeTheFirstLook
//
//	tests: Shelter.hold, Shelter.Above
//	behaviour: a held surface costs no triangle until looked in, then is found as a shelter built at once would
//	added: 2026-11-20
func TestNothingIsLaidBeforeTheFirstLook(t *testing.T) {
	shelter := NewShelter(shelterBlock)
	shelter.hold(roofPlate(plateHeight), inPlace, "roof")
	if len(shelter.all) != 0 {
		t.Fatalf("%d triangles laid before a look, want none",
			len(shelter.all))
	}
	rise, name, found := shelter.Above(underRoof, 2*plateHeight)
	if !found || name != "roof" || math.Abs(rise-plateHeight) > 1e-9 {
		t.Errorf("%v %q %v looking up, want %v to a roof", rise, name,
			found, plateHeight)
	}
	if len(shelter.all) != facesOfPlate || shelter.held != nil {
		t.Errorf("%d triangles and %d held after a look, want %d and none",
			len(shelter.all), len(shelter.held), facesOfPlate)
	}
}

// TestATriangleAddedIsLaidAtOnce
//
//	tests: Shelter.Add
//	behaviour: a triangle added outright is laid at once, with no look and nothing held
//	anti-test of: TestNothingIsLaidBeforeTheFirstLook
//	added: 2026-12-10
func TestATriangleAddedIsLaidAtOnce(t *testing.T) {
	shelter := NewShelter(shelterBlock)
	plateAt(shelter, maths.V(0, plateHeight, 0),
		maths.V(smallSide, plateHeight, smallSide), "roof")
	if len(shelter.all) != facesOfPlate || shelter.held != nil {
		t.Errorf("%d triangles laid and %d held, want %d and none",
			len(shelter.all), len(shelter.held), facesOfPlate)
	}
}

// TestManyFirstLooksLayTheShelterOnce
//
//	tests: Shelter.hold, Shelter.Above
//	behaviour: goroutines looking at once all find the same roof, and it is laid once, not once a goroutine
//	added: 2026-11-20
func TestManyFirstLooksLayTheShelterOnce(t *testing.T) {
	shelter := NewShelter(shelterBlock)
	shelter.hold(roofPlate(plateHeight), inPlace, "roof")
	var looking sync.WaitGroup
	names := make([]string, lookers)
	for index := range lookers {
		looking.Go(func() {
			_, names[index], _ = shelter.Above(underRoof, 2*plateHeight)
		})
	}
	looking.Wait()
	for index, name := range names {
		if name != "roof" {
			t.Errorf("look %d found %q, want the roof", index, name)
		}
	}
	if len(shelter.all) != facesOfPlate {
		t.Errorf("%d triangles laid, want %d", len(shelter.all),
			facesOfPlate)
	}
}

// TestManyFirstLooksInAShelterHoldingNothingFindNothing
//
//	tests: Shelter.Above
//	behaviour: goroutines looking at once in a shelter that holds nothing all find nothing and lay nothing
//	anti-test of: TestManyFirstLooksLayTheShelterOnce
//	added: 2026-12-10
func TestManyFirstLooksInAShelterHoldingNothingFindNothing(t *testing.T) {
	shelter := NewShelter(shelterBlock)
	var looking sync.WaitGroup
	found := make([]bool, lookers)
	for index := range lookers {
		looking.Go(func() {
			_, _, found[index] = shelter.Above(underRoof, 2*plateHeight)
		})
	}
	looking.Wait()
	for index, got := range found {
		if got {
			t.Errorf("look %d found a roof in an empty shelter", index)
		}
	}
	if len(shelter.all) != 0 {
		t.Errorf("%d triangles laid, want none", len(shelter.all))
	}
}

// roofedWorld is a world of one roof plate, which holds still, and a
// layer over nothing but its shelter.
func roofedWorld() (*thing.World, *Layer) {
	world := thing.NewWorld()
	world.Add(thing.Thing{Shape: roofPlate(plateHeight),
		Material: &thing.Material{Name: "roof"}})
	return world, &Layer{Setting: Setting{Block: shelterBlock}}
}

// TestARoofInTheWorldAtApplyIsFound
//
//	tests: Apply
//	behaviour: a roof standing when the layer is applied is in the shelter, though it is laid only at the look
//	added: 2026-11-21
func TestARoofInTheWorldAtApplyIsFound(t *testing.T) {
	world, layer := roofedWorld()
	if err := Apply(world, layer); err != nil {
		t.Fatal(err)
	}
	if _, name, found := layer.Over.Above(underRoof,
		2*plateHeight); !found || name != "roof" {
		t.Errorf("found %q %v, want the roof", name, found)
	}
}

// TestARoofAddedAfterApplyIsNotFound
//
//	tests: Apply
//	behaviour: a roof put in the world after the layer was applied is not in the shelter, the world as found
//	anti-test of: TestARoofInTheWorldAtApplyIsFound
//	added: 2026-11-21
//
// the shelter is the world as Apply found it.
func TestARoofAddedAfterApplyIsNotFound(t *testing.T) {
	world, layer := roofedWorld()
	world.Things = nil
	if err := Apply(world, layer); err != nil {
		t.Fatal(err)
	}
	world.Add(thing.Thing{Shape: roofPlate(plateHeight),
		Material: &thing.Material{Name: "late roof"}})
	if _, name, found := layer.Over.Above(underRoof,
		2*plateHeight); found {
		t.Errorf("found %q, a roof added after Apply", name)
	}
}
