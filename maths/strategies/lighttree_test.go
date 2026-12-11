package strategies

import (
	"math"
	"testing"
)

// street is lamps in a row along x, two at each place of the row so that
// lamps share a coordinate, each with the power its index plus one.
func street(count int) ([][3]float64, []float64) {
	var places [][3]float64
	var powers []float64
	for index := range count {
		places = append(places, [3]float64{float64(index / 2 * 4), 3, 0})
		powers = append(powers, float64(index+1))
	}
	return places, powers
}

// leaves is every lamp in the leaves of a tree, counted.
func leaves[T Number](tree LightTree[T]) map[int32]int {
	found := map[int32]int{}
	for _, node := range tree.Nodes {
		if node.IsLeaf() {
			found[node.Leaf]++
		}
	}
	return found
}

// TestEveryLampIsInExactlyOneLeaf
//
//	tests: BuildLightTree
//	behaviour: in each order every lamp is in exactly one leaf and the tree has two nodes to a lamp less one
//	added: 2026-11-01
func TestEveryLampIsInExactlyOneLeaf(t *testing.T) {
	places, powers := street(11)
	for _, order := range []Order{ByCoordinate, ByCoordinateThenIndex} {
		tree, err := BuildLightTree(places, powers, order)
		if err != nil {
			t.Fatal(err)
		}
		found := leaves(tree)
		if len(found) != len(places) {
			t.Errorf("order %d: %d lamps in leaves, want %d", order,
				len(found), len(places))
		}
		for lamp, count := range found {
			if count != 1 {
				t.Errorf("order %d: lamp %d in %d leaves", order, lamp, count)
			}
		}
		if len(tree.Nodes) != 2*len(places)-1 {
			t.Errorf("%d nodes for %d lamps", len(tree.Nodes), len(places))
		}
	}
}

// TestARootHoldsAllThePowerAndTheBoxOfAllTheLamps
//
//	tests: BuildLightTree
//	behaviour: the root's power is the sum of the lamps' and its box holds them all
//	added: 2026-11-01
func TestARootHoldsAllThePowerAndTheBoxOfAllTheLamps(t *testing.T) {
	places, powers := street(6)
	tree, err := BuildLightTree(places, powers, ByCoordinate)
	if err != nil {
		t.Fatal(err)
	}
	root := tree.Nodes[0]
	if root.Power != 21 || root.Low != [3]float64{0, 3, 0} ||
		root.High != [3]float64{8, 3, 0} {
		t.Errorf("a root of %+v", root)
	}
}

// TestALeafHoldsItsOwnLampAndItsPower
//
//	tests: BuildLightTree
//	behaviour: a leaf's box is the lamp's own place and its power the lamp's own, not the root's
//	anti-test of: TestARootHoldsAllThePowerAndTheBoxOfAllTheLamps
//	added: 2026-12-10
func TestALeafHoldsItsOwnLampAndItsPower(t *testing.T) {
	places, powers := street(6)
	tree, err := BuildLightTree(places, powers, ByCoordinate)
	if err != nil {
		t.Fatal(err)
	}
	for _, node := range tree.Nodes {
		if !node.IsLeaf() {
			continue
		}
		lamp := node.Leaf
		if node.Power != powers[lamp] || node.Low != places[lamp] ||
			node.High != places[lamp] {
			t.Errorf("leaf of lamp %d is %+v", lamp, node)
		}
	}
}

// TestOrderingByIndexPutsTheLowerIndexOfAPairFirst
//
//	tests: BuildLightTree
//	behaviour: lamps at one place, ordered by coordinate then index, are in the leaves in index order
//	added: 2026-11-01
func TestOrderingByIndexPutsTheLowerIndexOfAPairFirst(t *testing.T) {
	places := [][3]float64{{1, 0, 0}, {1, 0, 0}, {1, 0, 0}, {1, 0, 0}}
	powers := []float64{1, 1, 1, 1}
	tree, err := BuildLightTree(places, powers, ByCoordinateThenIndex)
	if err != nil {
		t.Fatal(err)
	}
	left := tree.Nodes[tree.Nodes[0].Left]
	right := tree.Nodes[tree.Nodes[0].Right]
	if left.IsLeaf() || right.IsLeaf() {
		t.Fatal("four lamps in two leaves")
	}
	if tree.Nodes[left.Left].Leaf != 0 || tree.Nodes[left.Right].Leaf != 1 ||
		tree.Nodes[right.Left].Leaf != 2 || tree.Nodes[right.Right].Leaf != 3 {
		t.Errorf("lamps of one place are not in index order")
	}
}

// TestOrderingByCoordinatePutsTheLowerPlaceFirstWhateverTheIndex
//
//	tests: BuildLightTree
//	behaviour: lamps at four places in reverse order of index are in the leaves in order of place
//	anti-test of: TestOrderingByIndexPutsTheLowerIndexOfAPairFirst
//	added: 2026-12-10
//
// The highest index comes first.
func TestOrderingByCoordinatePutsTheLowerPlaceFirstWhateverTheIndex(
	t *testing.T) {
	places := [][3]float64{{3, 0, 0}, {2, 0, 0}, {1, 0, 0}, {0, 0, 0}}
	tree, err := BuildLightTree(places, []float64{1, 1, 1, 1},
		ByCoordinateThenIndex)
	if err != nil {
		t.Fatal(err)
	}
	left := tree.Nodes[tree.Nodes[0].Left]
	right := tree.Nodes[tree.Nodes[0].Right]
	if tree.Nodes[left.Left].Leaf != 3 || tree.Nodes[left.Right].Leaf != 2 ||
		tree.Nodes[right.Left].Leaf != 1 || tree.Nodes[right.Right].Leaf != 0 {
		t.Errorf("lamps of four places are not in order of place")
	}
}

// TestNoLampsAndMismatchedPowersAreRefused
//
//	tests: BuildLightTree
//	behaviour: a tree over no lamps, and one over a place with no power, are refused
//	anti-test of: TestEveryLampIsInExactlyOneLeaf
//	added: 2026-11-01
func TestNoLampsAndMismatchedPowersAreRefused(t *testing.T) {
	if _, err := BuildLightTree[float64](nil, nil, ByCoordinate); err == nil {
		t.Error("a tree over no lamps")
	}
	if _, err := BuildLightTree([][3]float64{{}}, nil, ByCoordinate); err == nil {
		t.Error("a tree over a place with no power")
	}
}

// TestAWalkOverOneLampTakesItForSure
//
//	tests: Walk
//	behaviour: a tree of one lamp is walked to that lamp with a chance of one, whatever the share
//	anti-test of: TestAWalkTakesALampWithTheChanceItsWorthsGive
//	added: 2026-12-10
func TestAWalkOverOneLampTakesItForSure(t *testing.T) {
	tree, _ := BuildLightTree([][3]float64{{1, 2, 3}}, []float64{5}, ByCoordinate)
	by := Weighing[float64]{Floor: 1e-6, InsideHalfDiagonal: true}
	for _, share := range []float64{0, 0.5, 1 - 1e-12} {
		lamp, chance := Walk(tree, [3]float64{}, share, by)
		if lamp != 0 || chance != 1 {
			t.Errorf("share %v: lamp %d, chance %v; want lamp 0, chance 1",
				share, lamp, chance)
		}
	}
}

// TestAWalkTakesALampWithTheChanceItsWorthsGive
//
//	tests: Walk
//	behaviour: over many shares the weights of the walks, one over each chance, sum to about the number of lamps
//	added: 2026-11-01
func TestAWalkTakesALampWithTheChanceItsWorthsGive(t *testing.T) {
	places, powers := street(8)
	tree, _ := BuildLightTree(places, powers, ByCoordinate)
	by := Weighing[float64]{Floor: 1e-6, InsideHalfDiagonal: true}
	point := [3]float64{5, 0, 2}
	const shares = 2048
	total := 0.0
	for each := range shares {
		lamp, chance := Walk(tree, point, (float64(each)+0.5)/shares, by)
		if lamp == NoNode || !(chance > 0) || chance > 1 {
			t.Fatalf("a walk to lamp %d with chance %v", lamp, chance)
		}
		total += 1 / chance / shares
	}
	count := float64(len(places))
	if math.Abs(total-count) > 0.05*count {
		t.Errorf("the walks' weights sum to %v, want about %d", total,
			len(places))
	}
}

// TestAPointOutsideABoxIsWorthTheSameByEitherRule
//
//	tests: LightNode.Worth
//	behaviour: a point outside the box is worth the same with the half diagonal rule as with the floor
//	anti-test of: TestAPointInsideABoxIsWorthMoreOrLessByTheRuleChosen
//	added: 2026-12-10
//
// The two rules differ only inside the box.
func TestAPointOutsideABoxIsWorthTheSameByEitherRule(t *testing.T) {
	node := LightNode[float64]{Low: [3]float64{0, 0, 0},
		High: [3]float64{2, 0, 0}, Power: 1, Leaf: NoNode}
	point := [3]float64{5, 0, 0}
	half := node.Worth(point, Weighing[float64]{Floor: 1e-4,
		InsideHalfDiagonal: true})
	floor := node.Worth(point, Weighing[float64]{Floor: 1e-4})
	if half != floor {
		t.Errorf("outside: %v with the half diagonal, %v with the floor",
			half, floor)
	}
}

// TestAPointInsideABoxIsWorthMoreOrLessByTheRuleChosen
//
//	tests: LightNode.Worth
//	behaviour: a point inside the box is worth its power over the half diagonal squared, or over the floor
//	added: 2026-11-01
//
// By the half diagonal rule it is the squared half diagonal; by the floor
// rule it is the floor.
func TestAPointInsideABoxIsWorthMoreOrLessByTheRuleChosen(t *testing.T) {
	node := LightNode[float64]{Low: [3]float64{0, 0, 0},
		High: [3]float64{2, 0, 0}, Power: 1, Leaf: NoNode}
	point := [3]float64{1, 0, 0}
	half := node.Worth(point, Weighing[float64]{Floor: 1e-4,
		InsideHalfDiagonal: true})
	floor := node.Worth(point, Weighing[float64]{Floor: 1e-4})
	if math.Abs(half-1) > 1e-12 || math.Abs(floor-1e4) > 1e-6 {
		t.Errorf("inside: %v with the half diagonal, %v with the floor",
			half, floor)
	}
}

// TestABoxBehindTheSurfaceIsWorthNothingWhenFacingIsGiven
//
//	tests: LightNode.Worth
//	behaviour: with a facing given, a box behind the plane is worth nothing, and with none it is worth something
//	added: 2026-11-01
func TestABoxBehindTheSurfaceIsWorthNothingWhenFacingIsGiven(t *testing.T) {
	node := LightNode[float64]{Low: [3]float64{0, -3, 0},
		High: [3]float64{1, -2, 1}, Power: 1, Leaf: NoNode}
	point := [3]float64{0, 0, 0}
	up := [3]float64{0, 1, 0}
	if got := node.Worth(point, Weighing[float64]{Floor: 1e-4,
		Facing: &up}); got != 0 {
		t.Errorf("a box behind the plane is worth %v", got)
	}
	if got := node.Worth(point, Weighing[float64]{Floor: 1e-4}); !(got > 0) {
		t.Errorf("a box with no facing is worth %v", got)
	}
}
