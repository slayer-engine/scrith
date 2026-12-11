package mesh

import (
	"fmt"
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// the fixture's size: cells along a side of the grid, each two faces, so
// that a cut near the root leaves sides of more than parallelFaces.
const gridCells = 100

// the fixture's relief, a height that folds the grid so its cuts differ
// from a plane's: the wave lengths along each side, and its height.
const (
	reliefLengthX = 0.7
	reliefLengthY = 1.3
	reliefHeight  = 3.0
)

// gridPoints is the corners of a grid of cells by cells squares, each a
// column of the grid, raised by a fixed relief.
func gridPoints(cells int) []maths.Vec {
	var points []maths.Vec
	for row := 0; row <= cells; row++ {
		for column := 0; column <= cells; column++ {
			across, along := float64(column), float64(row)
			height := reliefHeight * math.Sin(across*reliefLengthX) *
				math.Cos(along*reliefLengthY)
			points = append(points, maths.V(across, along, height))
		}
	}
	return points
}

// gridFaces is the faces of that grid, two to a square, all wound alike.
func gridFaces(cells int) [][triangleCorners]int {
	var faces [][triangleCorners]int
	stride := cells + 1
	for row := 0; row < cells; row++ {
		for column := 0; column < cells; column++ {
			low := row*stride + column
			faces = append(faces,
				[triangleCorners]int{low, low + 1, low + stride},
				[triangleCorners]int{low + 1, low + stride + 1, low + stride})
		}
	}
	return faces
}

// sameTrees fails the test unless two trees have the same nodes, bit for
// bit, in the same places, and the same order of faces.
func sameTrees(t *testing.T, name string, want, got tree) {
	t.Helper()
	if !slices.Equal(want.nodes, got.nodes) {
		t.Fatalf("%s: the nodes differ: %d against %d", name,
			len(want.nodes), len(got.nodes))
	}
	if !slices.Equal(want.order, got.order) {
		t.Fatalf("%s: the order of the faces differs", name)
	}
}

// TestATreeGrownByManyIsTheTreeGrownByOne
//
//	tests: grownBy, grown
//	behaviour: a tree grown with places to spare is the tree grown by one, node for node, holding no place
//	added: 2026-11-21
func TestATreeGrownByManyIsTheTreeGrownByOne(t *testing.T) {
	points := gridPoints(gridCells)
	faces := spansFaces(gridFaces(gridCells))
	serial := grown(points, faces)
	for _, places := range []int{1, 2, 3, 8, 64} {
		spare := make(chan struct{}, places)
		sameTrees(t, "places", serial, grownBy(points, faces, spare))
		if len(spare) != 0 {
			t.Fatalf("%d places left held after the tree was grown",
				len(spare))
		}
	}
}

// childrenFollow is nil if every branch of a tree names its children after
// itself, inside the nodes, and each node but the root is the child of one
// branch, and else the first fault it finds.
func childrenFollow(made tree) error {
	reached := make([]int, len(made.nodes))
	for at := range made.nodes {
		each := &made.nodes[at]
		if each.count == nought {
			if each.first <= at || each.first+unity >= len(made.nodes) {
				return fmt.Errorf("node %d names children at %d", at,
					each.first)
			}
			reached[each.first]++
			reached[each.first+unity]++
		}
	}
	for at := unity; at < len(reached); at++ {
		if reached[at] != unity {
			return fmt.Errorf("node %d is the child of %d nodes", at,
				reached[at])
		}
	}
	return nil
}

// TestEveryBranchOfAParallelTreeNamesItsChildrenAfterItself
//
//	tests: grownBy
//	behaviour: in a parallel tree every branch names children after itself, and each non-root node has one branch
//	added: 2026-11-21
func TestEveryBranchOfAParallelTreeNamesItsChildrenAfterItself(t *testing.T) {
	points := gridPoints(gridCells)
	faces := spansFaces(gridFaces(gridCells))
	made := grownBy(points, faces, make(chan struct{}, 8))
	if err := childrenFollow(made); err != nil {
		t.Fatal(err)
	}
}

// TestABranchNamingItsChildrenBeforeItselfIsFound
//
//	tests: grownBy
//	behaviour: the check of a parallel tree finds a branch naming children before itself, or a node named twice
//	anti-test of: TestEveryBranchOfAParallelTreeNamesItsChildrenAfterItself
//	added: 2026-12-10
func TestABranchNamingItsChildrenBeforeItselfIsFound(t *testing.T) {
	points := gridPoints(gridCells)
	faces := spansFaces(gridFaces(gridCells))
	sound := grownBy(points, faces, make(chan struct{}, 8))
	branch := firstBranch(&sound)
	before := tree{nodes: slices.Clone(sound.nodes), order: sound.order}
	before.nodes[branch].first = branch
	if childrenFollow(before) == nil {
		t.Error("a branch naming itself was not found")
	}
	twice := tree{nodes: slices.Clone(sound.nodes), order: sound.order}
	top := twice.nodes[nought].first
	twice.nodes[top].first = top + unity
	if childrenFollow(twice) == nil {
		t.Error("a node two branches name was not found")
	}
}

// TestASideIsLentAPlaceWhenOneIsFreeAndItIsBigEnough
//
//	tests: growing.lends
//	behaviour: a side of at least the size is lent a place when one is free, and the place is taken
//	added: 2026-11-21
func TestASideIsLentAPlaceWhenOneIsFreeAndItIsBigEnough(t *testing.T) {
	roomy := growing{spare: make(chan struct{}, unity)}
	if !roomy.lends(parallelFaces) || len(roomy.spare) != unity {
		t.Fatal("a side of the size was not lent a place")
	}
}

// TestNoSideIsLentWithoutAPlaceOrBelowTheSize
//
//	tests: growing.lends
//	behaviour: a tree with no spare place, or none free, lends no side, and a side below the size is not lent
//	anti-test of: TestASideIsLentAPlaceWhenOneIsFreeAndItIsBigEnough
//	added: 2026-11-21
func TestNoSideIsLentWithoutAPlaceOrBelowTheSize(t *testing.T) {
	alone := growing{}
	if alone.lends(parallelFaces * pair) {
		t.Fatal("a tree with no spare lent a side")
	}
	full := growing{spare: make(chan struct{}, unity)}
	full.spare <- struct{}{}
	if full.lends(parallelFaces * pair) {
		t.Fatal("a side was lent with no place free")
	}
	roomy := growing{spare: make(chan struct{}, unity)}
	if roomy.lends(parallelFaces - unity) {
		t.Fatal("a side below the size was lent")
	}
	if len(roomy.spare) != 0 {
		t.Fatal("a refused side took a place")
	}
}

// growersCase is how many workers grow, and how many cells along a side of
// the grid the meshes they grow have.
type growersCase struct{ workers, cells int }

// TestGrowersGrowEachMeshOnceToTheTreeOneAskWould
//
//	tests: Growers.Grow, NewGrowers
//	behaviour: growers of four workers, or none, grow each mesh once however many ask, holding no place
//	added: 2026-11-21
func TestGrowersGrowEachMeshOnceToTheTreeOneAskWould(t *testing.T) {
	for _, each := range []growersCase{{4, gridCells}, {nought, unity}} {
		growersGrowEach(t, each)
	}
}

// growersGrowEach holds growers of the case's workers to growing three
// meshes of its cells, each asked twice at once, to the one tree.
func growersGrowEach(t *testing.T, each growersCase) {
	t.Helper()
	var meshes []*Mesh
	for range 3 {
		made, err := New(gridPoints(each.cells), gridFaces(each.cells), nil,
			false)
		if err != nil {
			t.Fatal(err)
		}
		meshes = append(meshes, made)
	}
	want := grown(meshes[nought].points, meshes[nought].faces)
	growers := NewGrowers(each.workers)
	var asked sync.WaitGroup
	for _, made := range meshes {
		for range 2 {
			asked.Add(1)
			go func() {
				defer asked.Done()
				growers.Grow(made)
			}()
		}
	}
	asked.Wait()
	for _, made := range meshes {
		sameTrees(t, "growers", want, made.tree)
		if made.TreeSize() != len(want.nodes) {
			t.Fatalf("TreeSize is %d, not %d", made.TreeSize(),
				len(want.nodes))
		}
	}
	if len(growers.places) != 0 {
		t.Fatalf("%d places left held", len(growers.places))
	}
}

// TestGrowersGrowNothingTheyAreNotAskedToGrow
//
//	tests: Growers.Grow
//	behaviour: a mesh the growers were not asked to grow has no tree after they grow another
//	anti-test of: TestGrowersGrowEachMeshOnceToTheTreeOneAskWould
//	added: 2026-12-10
func TestGrowersGrowNothingTheyAreNotAskedToGrow(t *testing.T) {
	asked, err := New(gridPoints(unity), gridFaces(unity), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	left, err := New(gridPoints(unity), gridFaces(unity), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	NewGrowers(unity).Grow(asked)
	if len(asked.tree.nodes) == nought || len(left.tree.nodes) != nought {
		t.Errorf("asked has %d nodes, the other %d", len(asked.tree.nodes),
			len(left.tree.nodes))
	}
}
