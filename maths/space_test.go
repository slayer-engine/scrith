package maths_test

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAnEmptySubspaceIsItsParent
//
//	tests: Subspace.Out, Subspace.In
//	behaviour: a subspace that sets nothing leaves a point where it was, going out or in
//	added: 2026-11-01
func TestAnEmptySubspaceIsItsParent(test *testing.T) {
	point := vector(test, "a point")
	empty := space(test, "empty")
	near(test, "out", empty.Out(point), point)
	near(test, "in", empty.In(point), point)
}

// TestInUndoesOut
//
//	tests: Subspace.In, Subspace.Out
//	behaviour: for a tilted subspace In takes a far point back to where it was before Out
//	added: 2026-11-01
func TestInUndoesOut(test *testing.T) {
	tilted, point := space(test, "tilted"), vector(test, "a far point")
	out := tilted.Out(point)
	near(test, "in of out", tilted.In(out), point)
}

// TestASubspaceTakesPointsAndRaysAcross
//
//	tests: Subspace.Out, Subspace.In, Subspace.RayIn
//	behaviour: a moved, turned, doubled subspace takes points out and back and rays in, as worked by hand
//	added: 2026-11-01
//
// Distances are taken over the scale.
func TestASubspaceTakesPointsAndRaysAcross(test *testing.T) {
	doubled, start := space(test, "turned and doubled"), vector(test, "one on x")
	out := vector(test, "subspace out")
	near(test, "out", doubled.Out(start), out)
	near(test, "in", doubled.In(out), start)
	ray := maths.Ray{At: vector(test, "subspace in ray start"),
		Dir: vector(test, "subspace in ray way")}
	in := doubled.RayIn(ray)
	near(test, "ray in, start", in.At, vector(test, "subspace in start"))
	near(test, "ray in, way", in.Dir, vector(test, "subspace in way"))
	inside := in.Point(unity)
	near(test, "a distance of one inside", doubled.Out(inside), out)
}

// TestWithinComposesAChildInItsParent
//
//	tests: Subspace.Within
//	behaviour: a ship on a turning planet turns with it, the absolute answer being one multiplication a level
//	added: 2026-11-01
func TestWithinComposesAChildInItsParent(test *testing.T) {
	planet, ship := space(test, "planet"), space(test, "ship in place")
	abs := ship.Within(planet)
	near(test, "origin", abs.Origin, planet.Out(ship.Origin))
	point := vector(test, "a point on the ship")
	onShip := ship.Out(point)
	near(test, "a point on the ship", abs.Out(point), planet.Out(onShip))
}

// TestWithinComposesATurnedChild
//
//	tests: Subspace.Within
//	behaviour: a smaller turned child in a turned parent goes out as each in turn, and its scale is the product
//	added: 2026-11-01
func TestWithinComposesATurnedChild(test *testing.T) {
	planet, ship := space(test, "planet"), space(test, "ship")
	abs := ship.Within(planet)
	for _, name := range []string{"origin", "a point on the ship",
		"a point further out"} {
		point := vector(test, name)
		onShip := ship.Out(point)
		near(test, name+" on the ship", abs.Out(point), planet.Out(onShip))
	}
	if want := picked(test, "doubling") * picked(test, "half"); abs.Scale != want {
		test.Errorf("a half in a double is %v, want %v", abs.Scale, want)
	}
}

// TestASubspaceFacesItsMinusZ
//
//	tests: Subspace.Forward
//	behaviour: a subspace turned a quarter faces minus x, its minus z turned
//	added: 2026-11-01
func TestASubspaceFacesItsMinusZ(test *testing.T) {
	look := maths.Subspace{Orientation: turned(test, "up", quarter)}
	near(test, "forward", look.Forward(), vector(test, "minus x"))
}
