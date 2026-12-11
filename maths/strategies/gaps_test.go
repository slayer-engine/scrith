package strategies

import "testing"

// spreadLamps is eight lamps along one axis, in an order that is not the
// order of their places, with a little spread of the other two axes.
func spreadLamps(axis int, spread float64) ([][3]float64, []float64) {
	order := []float64{5, 1, 4, 0, 3, 2, 7, 6}
	places := make([][3]float64, len(order))
	powers := make([]float64, len(order))
	for index, along := range order {
		for other := range 3 {
			places[index][other] = spread * float64(index%2)
		}
		places[index][axis] = along
		powers[index] = 1
	}
	return places, powers
}

// sidesOfTheRootCut is the greatest place along an axis of the lamps in
// the root's left half, and the least of those in its right half.
func sidesOfTheRootCut(t *testing.T, places [][3]float64, axis int) (float64, float64) {
	t.Helper()
	powers := make([]float64, len(places))
	for index := range powers {
		powers[index] = 1
	}
	tree, err := BuildLightTree(places, powers, ByCoordinateThenIndex)
	if err != nil {
		t.Fatal(err)
	}
	root := tree.Nodes[0]
	leftMost, rightLeast := -1e9, 1e9
	for _, lamp := range below(tree, root.Left) {
		leftMost = max(leftMost, places[lamp][axis])
	}
	for _, lamp := range below(tree, root.Right) {
		rightLeast = min(rightLeast, places[lamp][axis])
	}
	return leftMost, rightLeast
}

// TestALightTreeCutsAlongTheYAndZOfLampsSpreadThere
//
//	tests: BuildLightTree
//	behaviour: lamps spread along y, or along z, are cut in halves that part along that axis
//	added: 2026-12-10
func TestALightTreeCutsAlongTheYAndZOfLampsSpreadThere(t *testing.T) {
	for axis, name := range map[int]string{1: "y", 2: "z"} {
		places, _ := spreadLamps(axis, 0.1)
		leftMost, rightLeast := sidesOfTheRootCut(t, places, axis)
		if !(leftMost < rightLeast) {
			t.Errorf("along %s the halves overlap: left to %g, right from %g",
				name, leftMost, rightLeast)
		}
	}
}

// TestALightTreeCutsAlongTheLongestSideAndNotTheOthers
//
//	tests: BuildLightTree
//	behaviour: lamps spread most along x are cut apart along x, though y and z have some spread
//	anti-test of: TestALightTreeCutsAlongTheYAndZOfLampsSpreadThere
//	added: 2026-12-10
func TestALightTreeCutsAlongTheLongestSideAndNotTheOthers(t *testing.T) {
	places, _ := spreadLamps(0, 0.1)
	leftMost, rightLeast := sidesOfTheRootCut(t, places, 0)
	if !(leftMost < rightLeast) {
		t.Errorf("along x the halves overlap: left to %g, right from %g",
			leftMost, rightLeast)
	}
}

// TestABoxInFrontOfTheSurfaceIsWorthSomething
//
//	tests: LightNode.Worth
//	behaviour: with a facing given, a box in front of the plane, or across it, is worth its power
//	anti-test of: TestABoxBehindTheSurfaceIsWorthNothingWhenFacingIsGiven
//	added: 2026-12-10
func TestABoxInFrontOfTheSurfaceIsWorthSomething(t *testing.T) {
	up := [3]float64{0, 1, 0}
	point := [3]float64{0, 0, 0}
	for name, node := range map[string]LightNode[float64]{
		"in front": {Low: [3]float64{0, 2, 0}, High: [3]float64{1, 3, 1},
			Power: 1, Leaf: NoNode},
		"across": {Low: [3]float64{0, -1, 0}, High: [3]float64{1, 1, 1},
			Power: 1, Leaf: NoNode},
	} {
		if got := node.Worth(point, Weighing[float64]{Floor: 1e-4,
			Facing: &up}); !(got > 0) {
			t.Errorf("a box %s is worth %v", name, got)
		}
	}
}

// TestAWalkWhereEveryLampIsBehindTheSurfaceTakesNone
//
//	tests: Walk
//	behaviour: with every lamp behind the facing plane the walk takes no lamp and has no chance
//	added: 2026-12-10
func TestAWalkWhereEveryLampIsBehindTheSurfaceTakesNone(t *testing.T) {
	tree, _, _ := streetTree(t, 11)
	down := [3]float64{0, -1, 0}
	lamp, chance := Walk(tree, [3]float64{0, 0, 0}, 0.5,
		Weighing[float64]{Floor: cutFloor, Facing: &down})
	if lamp != NoNode || chance != 0 {
		t.Errorf("walked to lamp %d with chance %v; want none", lamp, chance)
	}
}

// TestAWalkWhereLampsAreInFrontOfTheSurfaceTakesOne
//
//	tests: Walk
//	behaviour: with the lamps in front of the facing plane the walk takes a lamp with a chance above nought
//	anti-test of: TestAWalkWhereEveryLampIsBehindTheSurfaceTakesNone
//	added: 2026-12-10
func TestAWalkWhereLampsAreInFrontOfTheSurfaceTakesOne(t *testing.T) {
	tree, _, _ := streetTree(t, 11)
	up := [3]float64{0, 1, 0}
	lamp, chance := Walk(tree, [3]float64{0, 0, 0}, 0.5,
		Weighing[float64]{Floor: cutFloor, Facing: &up})
	if lamp == NoNode || !(chance > 0 && chance <= 1) {
		t.Errorf("walked to lamp %d with chance %v; want a lamp and a chance",
			lamp, chance)
	}
}

// TestAnEmptyBoxTreeVisitsNothing
//
//	tests: BoxTree.Containing
//	behaviour: a tree with no nodes visits no leaf and is no error
//	anti-test of: TestATreeOfOneBoxVisitsItsBox
//	added: 2026-12-10
func TestAnEmptyBoxTreeVisitsNothing(t *testing.T) {
	visited := 0
	err := BoxTree{}.Containing([3]float64{}, nil, func(int32) bool {
		visited++
		return true
	})
	if err != nil || visited != 0 {
		t.Errorf("an empty tree visited %d leaves with %v", visited, err)
	}
}

// TestATreeOfOneBoxVisitsItsBox
//
//	tests: BoxTree.Containing
//	behaviour: a tree of one box visits that box for a point inside it
//	added: 2026-12-10
func TestATreeOfOneBoxVisitsItsBox(t *testing.T) {
	tree, err := BuildBoxTree([]TreeBox{unitBox(0, 0, 0)}, testStack)
	if err != nil {
		t.Fatal(err)
	}
	var visited []int32
	err = tree.Containing([3]float64{0, 0, 0}, make([]int32, testStack),
		func(leaf int32) bool { visited = append(visited, leaf); return true })
	if err != nil || len(visited) != 1 || visited[0] != 0 {
		t.Errorf("visited %v with %v; want box 0", visited, err)
	}
}

// TestTheLongestSideIsTheLongestAxis
//
//	tests: longest
//	behaviour: the longest axis of a box is x, y or z by which is longest
//	added: 2026-12-10
func TestTheLongestSideIsTheLongestAxis(t *testing.T) {
	for name, test := range map[string]struct {
		high [3]float64
		want int
	}{
		"x": {[3]float64{3, 2, 1}, 0},
		"y": {[3]float64{1, 3, 2}, 1},
		"z": {[3]float64{1, 2, 3}, 2},
	} {
		if got := longest([3]float64{}, test.high); got != test.want {
			t.Errorf("%s: axis %d; want %d", name, got, test.want)
		}
	}
}

// TestTwoSidesAsLongAreTheLowestAxis
//
//	tests: longest
//	behaviour: where two or three axes are as long the lowest of them is the longest
//	anti-test of: TestTheLongestSideIsTheLongestAxis
//	added: 2026-12-10
func TestTwoSidesAsLongAreTheLowestAxis(t *testing.T) {
	for name, test := range map[string]struct {
		high [3]float64
		want int
	}{
		"y and z": {[3]float64{1, 3, 3}, 1},
		"all":     {[3]float64{3, 3, 3}, 0},
	} {
		if got := longest([3]float64{}, test.high); got != test.want {
			t.Errorf("%s: axis %d; want %d", name, got, test.want)
		}
	}
}
