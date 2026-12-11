package mesh

import (
	"errors"
	"math"
	"slices"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh/mocks"
)

// keptGrid is a mesh large enough to keep a tree for: the parallel tests'
// grid, folded by its relief.
func keptGrid(t *testing.T) *Mesh {
	t.Helper()
	made, err := New(gridPoints(gridCells), gridFaces(gridCells), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(made.faces) < fewestKept {
		t.Fatalf("the fixture has %d faces, fewer than %d", len(made.faces),
			fewestKept)
	}
	return made
}

// shelving keeps trees on a mock shelf for the rest of the test.
func shelving(t *testing.T) *mocks.MockShelf {
	t.Helper()
	shelf := mocks.NewMockShelf(gomock.NewController(t))
	KeepTreesOn(shelf)
	t.Cleanup(func() { KeepTreesOn(nil) })
	return shelf
}

// TestAPackedTreeUnpacksToTheTreeGrown
//
//	tests: packTree, unpackTree
//	behaviour: a tree packed and unpacked over its own points and faces is the tree grown, node for node
//	added: 2026-12-07
func TestAPackedTreeUnpacksToTheTreeGrown(t *testing.T) {
	made := keptGrid(t)
	want := grown(made.points, made.faces)
	got, err := unpackTree(packTree(want), made.points, made.faces)
	if err != nil {
		t.Fatal(err)
	}
	sameTrees(t, "unpacked", want, got)
}

// TestAMeshTakesASoundTreeFromTheShelfAndGrowsNothing
//
//	tests: Mesh.TreeSize, KeepTreesOn, TreesKept
//	behaviour: a mesh whose shelf holds a sound tree under its key takes it, stores nothing, and counts one kept
//	added: 2026-12-07
func TestAMeshTakesASoundTreeFromTheShelfAndGrowsNothing(t *testing.T) {
	made := keptGrid(t)
	want := grown(made.points, made.faces)
	shelf := shelving(t)
	shelf.EXPECT().Look(treeKey(made.points, made.faces)).
		Return(packTree(want), nil)
	// no Store is expected: a mesh that took its tree stores nothing
	made.TreeSize()
	sameTrees(t, "kept", want, made.tree)
	if tally := TreesKept(); tally != (KeptTally{Kept: unity}) {
		t.Fatalf("tally %+v, not one kept", tally)
	}
}

// TestAMeshStoresTheTreeItGrowsUnderItsKey
//
//	tests: Mesh.TreeSize, KeepTreesOn, TreesKept
//	behaviour: a mesh whose shelf holds nothing grows its tree, stores it under its key, and counts one grown
//	anti-test of: TestAMeshTakesASoundTreeFromTheShelfAndGrowsNothing
//	added: 2026-12-07
func TestAMeshStoresTheTreeItGrowsUnderItsKey(t *testing.T) {
	made := keptGrid(t)
	want := grown(made.points, made.faces)
	key := treeKey(made.points, made.faces)
	shelf := shelving(t)
	shelf.EXPECT().Look(key).Return(nil, nil)
	shelf.EXPECT().Store(key, packTree(want)).Return(nil)
	made.TreeSize()
	sameTrees(t, "grown", want, made.tree)
	if tally := TreesKept(); tally != (KeptTally{Grown: unity}) {
		t.Fatalf("tally %+v, not one grown", tally)
	}
}

// TestGrowersTakeTheTreeFromTheShelfToo
//
//	tests: Growers.Grow, KeepTreesOn, TreesKept
//	behaviour: growers asked to grow a mesh whose shelf holds its tree take it from the shelf and grow nothing
//	added: 2026-12-07
func TestGrowersTakeTheTreeFromTheShelfToo(t *testing.T) {
	made := keptGrid(t)
	want := grown(made.points, made.faces)
	shelf := shelving(t)
	shelf.EXPECT().Look(gomock.Any()).Return(packTree(want), nil)
	NewGrowers(pair).Grow(made)
	sameTrees(t, "growers", want, made.tree)
	if TreesKept().Kept != unity {
		t.Fatal("the growers grew a tree the shelf held")
	}
}

// TestAShelfThatCannotLookIsNotWrittenAndTheTreeIsGrown
//
//	tests: Mesh.TreeSize, TreesKept
//	behaviour: a shelf that fails to look is not written to, the tree is grown, the failure counted
//	anti-test of: TestAMeshTakesASoundTreeFromTheShelfAndGrowsNothing
//	added: 2026-12-07
func TestAShelfThatCannotLookIsNotWrittenAndTheTreeIsGrown(t *testing.T) {
	made := keptGrid(t)
	lost := errors.New("the shelf is locked")
	shelf := shelving(t)
	shelf.EXPECT().Look(gomock.Any()).Return(nil, lost)
	made.TreeSize()
	sameTrees(t, "grown", grown(made.points, made.faces), made.tree)
	tally := TreesKept()
	if tally.Failed != unity || !errors.Is(tally.First, lost) {
		t.Fatalf("tally %+v, not one failed by the lock", tally)
	}
}

// TestAShelfThatCannotStoreIsCountedAndTheTreeStands
//
//	tests: Mesh.TreeSize, TreesKept
//	behaviour: a shelf that fails to store is counted as a failure with its reason, and the tree grown stands
//	anti-test of: TestAMeshStoresTheTreeItGrowsUnderItsKey
//	added: 2026-12-07
func TestAShelfThatCannotStoreIsCountedAndTheTreeStands(t *testing.T) {
	made := keptGrid(t)
	full := errors.New("the shelf is full")
	shelf := shelving(t)
	shelf.EXPECT().Look(gomock.Any()).Return(nil, nil)
	shelf.EXPECT().Store(gomock.Any(), gomock.Any()).Return(full)
	made.TreeSize()
	sameTrees(t, "grown", grown(made.points, made.faces), made.tree)
	if tally := TreesKept(); tally.Failed != unity || !errors.Is(tally.First, full) {
		t.Fatalf("tally %+v, not one failed by the store", tally)
	}
}

// TestASmallMeshNeverAsksTheShelf
//
//	tests: Mesh.TreeSize, KeepTreesOn
//	behaviour: a mesh of fewer faces than the least kept never uses the shelf and is not counted
//	anti-test of: TestAMeshStoresTheTreeItGrowsUnderItsKey
//	added: 2026-12-07
func TestASmallMeshNeverAsksTheShelf(t *testing.T) {
	made, err := New(gridPoints(unity), gridFaces(unity), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	shelving(t) // no call is expected
	made.TreeSize()
	if TreesKept() != (KeptTally{}) {
		t.Fatal("a small mesh was counted")
	}
}

// broken is a sound tree changed by one fault, packed with a sum that
// matches, so only the tree's own checks can find the fault.
type broken struct {
	name  string
	fault func(made *tree)
}

// firstLeaf and firstBranch are the places of the tree's first leaf and
// first branch.
func firstLeaf(made *tree) int {
	return slices.IndexFunc(made.nodes, func(at node) bool { return at.count > nought })
}

func firstBranch(made *tree) int {
	return slices.IndexFunc(made.nodes, func(at node) bool { return at.count == nought })
}

// keptFaults is every fault a kept tree can have, each a change to a sound
// tree.
func keptFaults() []broken {
	return []broken{
		{"a face named twice", func(made *tree) { made.order[unity] = made.order[nought] }},
		{"a face past the end", func(made *tree) { made.order[nought] = len(made.order) }},
		{"a leaf past the order", func(made *tree) {
			made.nodes[firstLeaf(made)].first = len(made.order)
		}},
		{"a leaf that does not hold its face", func(made *tree) {
			made.nodes[firstLeaf(made)].bounds[high][alongX] =
				made.nodes[firstLeaf(made)].bounds[low][alongX]
		}},
		{"a child outside its branch", func(made *tree) {
			made.nodes[made.nodes[nought].first].bounds[high][alongZ] += unity
		}},
		{"a branch whose children come before it", func(made *tree) {
			branch := firstBranch(made)
			made.nodes[branch].first = branch
		}},
		{"a node no branch names", func(made *tree) {
			made.nodes = append(made.nodes, made.nodes[firstLeaf(made)])
		}},
		{"a box that is not a number", func(made *tree) {
			made.nodes[nought].bounds[low][alongY] = math.NaN()
		}},
		{"a box turned inside out", func(made *tree) {
			at := &made.nodes[nought].bounds
			at[low][alongX], at[high][alongX] = at[high][alongX], at[low][alongX]
		}},
		{"a leaf of negative faces", func(made *tree) {
			made.nodes[firstLeaf(made)].count = -unity
		}},
		{"a face two leaves hold", func(made *tree) {
			first := firstLeaf(made)
			second := first + unity + slices.IndexFunc(made.nodes[first+unity:],
				func(at node) bool { return at.count > nought })
			made.nodes[second].first = made.nodes[first].first
		}},
		{"a node two branches name", func(made *tree) {
			top := made.nodes[nought].first
			made.nodes[top].first = top + unity
		}},
		{"faces no leaf holds", func(made *tree) {
			made.nodes[firstLeaf(made)].count--
		}},
	}
}

// keptFaultsOfFaces are the names of the faults that leave a face held
// twice, not at all, or by a place outside the order.
var keptFaultsOfFaces = []string{"a face named twice", "a face past the end",
	"a leaf past the order", "a leaf of negative faces",
	"a face two leaves hold", "faces no leaf holds"}

// checkKeptFaultsRefused holds each fault of faces held wrongly, or each
// other fault of the boxes and branches, to being refused.
func checkKeptFaultsRefused(t *testing.T, ofFaces bool) {
	t.Helper()
	made := keptGrid(t)
	sound := grown(made.points, made.faces)
	for _, each := range keptFaults() {
		if slices.Contains(keptFaultsOfFaces, each.name) != ofFaces {
			continue
		}
		t.Run(each.name, func(t *testing.T) {
			faulty := tree{nodes: slices.Clone(sound.nodes),
				order: slices.Clone(sound.order)}
			each.fault(&faulty)
			_, err := unpackTree(packTree(faulty), made.points, made.faces)
			if !errors.Is(err, errKeptTree) {
				t.Fatalf("the fault was taken: %v", err)
			}
		})
	}
}

// TestAFaultInTheFacesAKeptTreeHoldsIsRefused
//
//	tests: unpackTree
//	behaviour: a kept tree with its faces held wrong is refused though its sum matches
//	anti-test of: TestEveryFaceIsHeldByOneLeafOfTheTree
//	added: 2026-12-07
func TestAFaultInTheFacesAKeptTreeHoldsIsRefused(t *testing.T) {
	checkKeptFaultsRefused(t, true)
}

// TestAFaultInTheBoxesOrBranchesOfAKeptTreeIsRefused
//
//	tests: unpackTree
//	behaviour: a kept tree with boxes or branches wrong is refused though its sum matches
//	anti-test of: TestTheTreeHoldsEveryFaceOnceInsideItsBoxes
//	added: 2026-12-07
func TestAFaultInTheBoxesOrBranchesOfAKeptTreeIsRefused(t *testing.T) {
	checkKeptFaultsRefused(t, false)
}

// TestBytesThatAreNotATreeAreRefused
//
//	tests: unpackTree
//	behaviour: bytes that are empty, cut short, changed by a byte, or the tree of another mesh are refused
//	anti-test of: TestAPackedTreeUnpacksToTheTreeGrown
//	added: 2026-12-07
func TestBytesThatAreNotATreeAreRefused(t *testing.T) {
	made := keptGrid(t)
	packed := packTree(grown(made.points, made.faces))
	flipped := slices.Clone(packed)
	flipped[len(flipped)-unity] ^= unity
	for name, bytes := range map[string][]byte{
		"empty":          nil,
		"cut short":      packed[:len(packed)-unity],
		"a changed byte": flipped,
	} {
		if _, err := unpackTree(bytes, made.points, made.faces); !errors.Is(err, errKeptTree) {
			t.Fatalf("%s: taken: %v", name, err)
		}
	}
	other, err := New(gridPoints(gridCells+unity), gridFaces(gridCells+unity), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := unpackTree(packed, other.points, other.faces); !errors.Is(err, errKeptTree) {
		t.Fatalf("another mesh's tree was taken: %v", err)
	}
}

// TestAnUnsoundKeptTreeIsGrownAgainAndStoredOverIt
//
//	tests: Mesh.TreeSize, TreesKept
//	behaviour: a shelf holding bytes that are no tree has the tree grown and stored over them, counted a failure
//	anti-test of: TestAMeshTakesASoundTreeFromTheShelfAndGrowsNothing
//	added: 2026-12-07
func TestAnUnsoundKeptTreeIsGrownAgainAndStoredOverIt(t *testing.T) {
	made := keptGrid(t)
	want := grown(made.points, made.faces)
	key := treeKey(made.points, made.faces)
	shelf := shelving(t)
	shelf.EXPECT().Look(key).Return([]byte("not a tree"), nil)
	shelf.EXPECT().Store(key, packTree(want)).Return(nil)
	made.TreeSize()
	sameTrees(t, "grown", want, made.tree)
	if tally := TreesKept(); tally.Failed != unity || !errors.Is(tally.First, errKeptTree) {
		t.Fatalf("tally %+v, not one failed by the bad tree", tally)
	}
}

// TestTheSamePointsAndFacesGiveTheSameKey
//
//	tests: treeKey
//	behaviour: copies of the same points and faces give the key they gave
//	added: 2026-12-07
func TestTheSamePointsAndFacesGiveTheSameKey(t *testing.T) {
	made := keptGrid(t)
	key := treeKey(made.points, made.faces)
	if treeKey(slices.Clone(made.points), slices.Clone(made.faces)) != key {
		t.Fatal("the same points and faces gave another key")
	}
}

// TestAnyChangeToThePointsOrFacesChangesTheKey
//
//	tests: treeKey
//	behaviour: a point moved a step, corners reordered, faces swapped or a point more each give another key
//	anti-test of: TestTheSamePointsAndFacesGiveTheSameKey
//	added: 2026-12-07
func TestAnyChangeToThePointsOrFacesChangesTheKey(t *testing.T) {
	made := keptGrid(t)
	key := treeKey(made.points, made.faces)
	nudged := slices.Clone(made.points)
	nudged[len(nudged)/pair].Z = math.Nextafter(nudged[len(nudged)/pair].Z, math.Inf(plusInfinity))
	if treeKey(nudged, made.faces) == key {
		t.Fatal("a point moved by the least step kept the key")
	}
	turned := slices.Clone(made.faces)
	turned[nought][first], turned[nought][second] = turned[nought][second], turned[nought][first]
	if treeKey(made.points, turned) == key {
		t.Fatal("a face's corners in another order kept the key")
	}
	swapped := slices.Clone(made.faces)
	swapped[nought], swapped[unity] = swapped[unity], swapped[nought]
	if treeKey(made.points, swapped) == key {
		t.Fatal("two faces swapped kept the key")
	}
	if treeKey(append(slices.Clone(made.points), maths.V(nought, nought, nought)), made.faces) == key {
		t.Fatal("a point more kept the key")
	}
}
