package strategies

import (
	"errors"
	"math"
	"math/bits"
	"math/rand"
	"testing"
)

// testStack is the walker's stack the gpu gives, as its treeStack has it.
const testStack = 64

// unitBox is a box of side two around a place.
func unitBox(x, y, z float64) TreeBox {
	return TreeBox{Low: [3]float64{x - 1, y - 1, z - 1},
		High: [3]float64{x + 1, y + 1, z + 1}}
}

// scatter is count boxes in a cube, from a seed.
func scatter(count int, seed int64) []TreeBox {
	source := rand.New(rand.NewSource(seed))
	boxes := make([]TreeBox, count)
	for index := range boxes {
		boxes[index] = unitBox(source.Float64()*1000, source.Float64()*1000,
			source.Float64()*1000)
	}
	return boxes
}

// depthOf is the depth of the deepest leaf below a node.
func depthOf(tree BoxTree, at int) int {
	node := tree.Nodes[at]
	if node.IsLeaf() {
		return 0
	}
	first := int(node.First)
	return 1 + max(depthOf(tree, first),
		depthOf(tree, first+1))
}

// checkTree fails the test unless the tree holds every box once, in
// branches whose boxes hold their children's, with 2n-1 nodes.
func checkTree(t *testing.T, tree BoxTree, boxes []TreeBox) {
	t.Helper()
	if len(tree.Nodes) != 2*len(boxes)-1 {
		t.Fatalf("%d nodes for %d boxes", len(tree.Nodes), len(boxes))
	}
	seen := make([]int, len(boxes))
	var visit func(at int)
	visit = func(at int) {
		node := tree.Nodes[at]
		if node.IsLeaf() {
			seen[node.First]++
			box := boxes[node.First]
			if node.Low != box.Low || node.High != box.High {
				t.Fatalf("leaf %d is not its box", at)
			}
			return
		}
		for _, child := range []int{int(node.First), int(node.First) + 1} {
			kid := tree.Nodes[child]
			for axis := range 3 {
				if kid.Low[axis] < node.Low[axis] ||
					kid.High[axis] > node.High[axis] {
					t.Fatalf("node %d does not hold child %d", at, child)
				}
			}
			visit(child)
		}
	}
	visit(0)
	for index, count := range seen {
		if count != 1 {
			t.Fatalf("box %d is in %d leaves", index, count)
		}
	}
}

// TestBoxTreeHoldsEveryBoxOnce
//
//	tests: BuildBoxTree
//	behaviour: over scattered boxes the tree has two nodes to a box less one, every box in one leaf
//	added: 2026-11-21
//
// The boxes number from one to four thousand, and every branch holds its
// children.
func TestBoxTreeHoldsEveryBoxOnce(t *testing.T) {
	for _, count := range []int{1, 2, 3, 17, 500, 4000} {
		boxes := scatter(count, int64(count))
		tree, err := BuildBoxTree(boxes, testStack)
		if err != nil {
			t.Fatal(err)
		}
		checkTree(t, tree, boxes)
	}
}

// TestBoxTreeIsTheSameEveryRun
//
//	tests: BuildBoxTree
//	behaviour: boxes alike are cut by their index, so two builds over the same boxes give the same nodes
//	added: 2026-11-21
func TestBoxTreeIsTheSameEveryRun(t *testing.T) {
	boxes := make([]TreeBox, 300)
	for index := range boxes {
		boxes[index] = unitBox(float64(index%3), 0, 0)
	}
	one, err := BuildBoxTree(boxes, testStack)
	if err != nil {
		t.Fatal(err)
	}
	two, _ := BuildBoxTree(boxes, testStack)
	checkTree(t, one, boxes)
	for index := range one.Nodes {
		if one.Nodes[index] != two.Nodes[index] {
			t.Fatalf("node %d differs between two builds", index)
		}
	}
}

// TestBoxTreeStaysInItsStack
//
//	tests: BuildBoxTree
//	behaviour: over boxes whose places grow by powers, a tree's depth plus the spare is within its stack
//	added: 2026-11-21
//
// Places that grow by powers are the worst case for the heuristic; the fit
// holds for each stack the tree is built for.
func TestBoxTreeStaysInItsStack(t *testing.T) {
	boxes := make([]TreeBox, 3000)
	for index := range boxes {
		growth := math.Pow(1.01, float64(index))
		boxes[index] = unitBox(growth, 0, 0)
	}
	for _, stack := range []int{testStack, 32, 20} {
		tree, err := BuildBoxTree(boxes, stack)
		if err != nil {
			t.Fatal(err)
		}
		checkTree(t, tree, boxes)
		if depth := depthOf(tree, 0); depth+walkSpare > stack {
			t.Fatalf("depth %d does not fit a stack of %d", depth, stack)
		}
	}
}

// TestBoxTreeOfOneBoxIsALeaf
//
//	tests: BuildBoxTree
//	behaviour: the tree of a single box is one node, a leaf
//	added: 2026-11-21
func TestBoxTreeOfOneBoxIsALeaf(t *testing.T) {
	tree, err := BuildBoxTree([]TreeBox{unitBox(1, 2, 3)}, testStack)
	if err != nil {
		t.Fatal(err)
	}
	if len(tree.Nodes) != 1 || !tree.Nodes[0].IsLeaf() {
		t.Fatalf("root of one box is %+v", tree.Nodes)
	}
}

// TestBoxTreeRefusals
//
//	tests: BuildBoxTree
//	behaviour: no boxes, a box with an infinite, inside-out or nan side, and a stack too small are each refused
//	anti-test of: TestBoxTreeHoldsEveryBoxOnce
//	added: 2026-11-21
//
// Each refusal has its own error.
func TestBoxTreeRefusals(t *testing.T) {
	infinite := unitBox(0, 0, 0)
	infinite.High[1] = math.Inf(1)
	inside := unitBox(0, 0, 0)
	inside.Low[2] = 5
	not := unitBox(0, 0, 0)
	not.Low[0] = math.NaN()
	for _, test := range []struct {
		name  string
		boxes []TreeBox
		stack int
		want  error
	}{
		{"none", nil, testStack, ErrNoBoxes},
		{"infinite", []TreeBox{unitBox(1, 1, 1), infinite}, testStack,
			ErrBoxShape},
		{"inside out", []TreeBox{inside}, testStack, ErrBoxShape},
		{"nan", []TreeBox{not}, testStack, ErrBoxShape},
		{"stack", scatter(1000, 1), 5, ErrBoxStack},
	} {
		if _, err := BuildBoxTree(test.boxes, test.stack); !errors.Is(err,
			test.want) {
			t.Errorf("%s: got %v, want %v", test.name, err, test.want)
		}
	}
}

// TestBoxTreeCutsApartAWideGap
//
//	tests: BuildBoxTree
//	behaviour: the heuristic parts two far clusters at the root, which a cut at the median of one cluster would not
//	added: 2026-11-21
func TestBoxTreeCutsApartAWideGap(t *testing.T) {
	var boxes []TreeBox
	for index := range 10 {
		offset := float64(index) * 0.1
		boxes = append(boxes, unitBox(offset, 0, 0))
	}
	for index := range 2 {
		offset := 10000 + float64(index)
		boxes = append(boxes, unitBox(offset, 0, 0))
	}
	tree, err := BuildBoxTree(boxes, testStack)
	if err != nil {
		t.Fatal(err)
	}
	root := tree.Nodes[0]
	left, right := tree.Nodes[root.First], tree.Nodes[root.First+1]
	parted := (left.High[0] < 5000 && right.Low[0] > 5000) ||
		(right.High[0] < 5000 && left.Low[0] > 5000)
	if !parted {
		t.Fatalf("root does not part the clusters: %+v %+v", left, right)
	}
}

// leavesUnder is how many leaves a node has below it, itself if a leaf.
func leavesUnder(tree BoxTree, at int) int {
	node := tree.Nodes[at]
	if node.IsLeaf() {
		return 1
	}
	return leavesUnder(tree, int(node.First)) +
		leavesUnder(tree, int(node.First)+1)
}

// TestBoxTreeOfBoxesInOnePlaceIsCutInHalves
//
//	tests: BuildBoxTree
//	behaviour: twelve boxes about one place, which no heuristic parts, are cut by the median into halves of six
//	anti-test of: TestBoxTreeCutsApartAWideGap
//	added: 2026-12-10
func TestBoxTreeOfBoxesInOnePlaceIsCutInHalves(t *testing.T) {
	boxes := make([]TreeBox, 12)
	for index := range boxes {
		boxes[index] = unitBox(0, 0, 0)
	}
	tree, err := BuildBoxTree(boxes, testStack)
	if err != nil {
		t.Fatal(err)
	}
	root := tree.Nodes[0]
	if left, right := leavesUnder(tree, int(root.First)),
		leavesUnder(tree, int(root.First)+1); left != 6 || right != 6 {
		t.Fatalf("the root has %d and %d leaves, want 6 and 6", left, right)
	}
}

// TestBoxTreeOfBoxesTooWideToBinIsStillATree
//
//	tests: BuildBoxTree
//	behaviour: boxes whose middles span more than a number holds are cut by the median, each box held once
//	anti-test of: TestBoxTreeHoldsEveryBoxOnce
//	added: 2026-12-10
//
// The tree still holds every box once.
func TestBoxTreeOfBoxesTooWideToBinIsStillATree(t *testing.T) {
	const huge = 0.6 * math.MaxFloat64
	boxes := []TreeBox{
		{Low: [3]float64{-huge, 0, 0}, High: [3]float64{-huge, 1, 1}},
		{Low: [3]float64{huge, 0, 0}, High: [3]float64{huge, 1, 1}},
		{Low: [3]float64{0, 0, 0}, High: [3]float64{1, 1, 1}},
	}
	tree, err := BuildBoxTree(boxes, testStack)
	if err != nil {
		t.Fatal(err)
	}
	checkTree(t, tree, boxes)
}

// TestBoxTreeIsDifferentForDifferentBoxes
//
//	tests: BuildBoxTree
//	behaviour: boxes in other places give other nodes, so the sameness of two builds is the boxes'
//	anti-test of: TestBoxTreeIsTheSameEveryRun
//	added: 2026-12-10
//
// The sameness of two builds is the boxes' and not the builder's.
func TestBoxTreeIsDifferentForDifferentBoxes(t *testing.T) {
	one, _ := BuildBoxTree(scatter(50, 1), testStack)
	other, _ := BuildBoxTree(scatter(50, 2), testStack)
	for index := range one.Nodes {
		if one.Nodes[index] != other.Nodes[index] {
			return
		}
	}
	t.Fatal("two scatters of boxes built the same tree")
}

// TestBoxTreeOfTwoBoxesIsABranch
//
//	tests: BuildBoxTree
//	behaviour: the tree of two boxes is three nodes, the root a branch of two leaves
//	anti-test of: TestBoxTreeOfOneBoxIsALeaf
//	added: 2026-12-10
func TestBoxTreeOfTwoBoxesIsABranch(t *testing.T) {
	boxes := []TreeBox{unitBox(0, 0, 0), unitBox(10, 0, 0)}
	tree, err := BuildBoxTree(boxes, testStack)
	if err != nil {
		t.Fatal(err)
	}
	if len(tree.Nodes) != 3 || tree.Nodes[0].IsLeaf() ||
		leavesUnder(tree, 0) != 2 {
		t.Fatalf("two boxes give %+v", tree.Nodes)
	}
}

// TestBoxTreeFitsTheLeastStackItIsGiven
//
//	tests: BuildBoxTree
//	behaviour: a stack of exactly the levels the boxes need and the spare builds a tree, and one less is refused
//	anti-test of: TestBoxTreeStaysInItsStack
//	added: 2026-12-10
func TestBoxTreeFitsTheLeastStackItIsGiven(t *testing.T) {
	boxes := scatter(1000, 1)
	least := bits.Len(uint(len(boxes))) + walkSpare
	if _, err := BuildBoxTree(boxes, least); err != nil {
		t.Fatalf("a stack of %d refused: %v", least, err)
	}
	if _, err := BuildBoxTree(boxes, least-1); !errors.Is(err,
		ErrBoxStack) {
		t.Fatalf("a stack of %d gave %v, want ErrBoxStack", least-1, err)
	}
}

// TestACountOfBoxesTooManyForAWordIsRefused
//
//	tests: checkCount
//	behaviour: a count of boxes over half an int32 is refused with its own error, the greatest that holds is not
//	anti-test of: TestBoxTreeHoldsEveryBoxOnce
//	added: 2026-12-10
//
// No boxes at all is ErrNoBoxes, a different error.
func TestACountOfBoxesTooManyForAWordIsRefused(t *testing.T) {
	const greatest = math.MaxInt32 / 2
	for _, row := range []struct {
		count int
		want  error
	}{{0, ErrNoBoxes}, {1, nil}, {greatest, nil},
		{greatest + 1, errBoxCounted}, {math.MaxInt32, errBoxCounted}} {
		if got := checkCount(row.count); !errors.Is(got, row.want) &&
			got != row.want {
			t.Errorf("%d boxes gave %v, want %v", row.count, got, row.want)
		}
	}
}
