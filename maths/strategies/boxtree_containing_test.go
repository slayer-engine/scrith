package strategies

import (
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

// containingFunc is a way to walk a tree for the leaves that hold a point.
type containingFunc func(tree BoxTree, p [3]float64, stack []int32,
	visit func(leaf int32) bool) error

// realContaining is the method under test, as a containingFunc.
func realContaining(tree BoxTree, p [3]float64, stack []int32,
	visit func(leaf int32) bool) error {
	return tree.Containing(p, stack, visit)
}

// holdsPoint is whether a box holds a point, its faces included.
func holdsPoint(box TreeBox, p [3]float64) bool {
	for axis := range boxAxes {
		if p[axis] < box.Low[axis] || p[axis] > box.High[axis] {
			return false
		}
	}
	return true
}

// containingFault is how a walk disagrees with a scan of every box for a
// point, or the empty string where they agree.
func containingFault(walk containingFunc, boxes []TreeBox, p [3]float64) string {
	tree, err := BuildBoxTree(boxes, testStack)
	if err != nil {
		return err.Error()
	}
	var found []int32
	err = walk(tree, p, make([]int32, testStack), func(leaf int32) bool {
		found = append(found, leaf)
		return true
	})
	if err != nil {
		return err.Error()
	}
	var scanned []int32
	for index, box := range boxes {
		if holdsPoint(box, p) {
			scanned = append(scanned, int32(index))
		}
	}
	slices.Sort(found)
	if !slices.Equal(found, scanned) {
		return fmt.Sprintf("walk found %v, scan found %v at %v", found,
			scanned, p)
	}
	return ""
}

const (
	// gridMost is the greatest corner, in cells, of a drawn box. Corners
	// on a small grid make boxes share faces and points land on them.
	gridMost = 12
	// gridMostBoxes is the most boxes a drawn tree holds.
	gridMostBoxes = 60
	// gridHalf scales a drawn point to half cells, so it lands on a face
	// as often as inside a cell.
	gridHalf = 2.0
	// scanTries is the points tried against each planted tree.
	scanTries = 400
	// scanSeed seeds the planted-wrong checks.
	scanSeed = 7
)

// drawnBoxes draws boxes with corners on a coarse grid.
func drawnBoxes(test *rapid.T) []TreeBox {
	corner := rapid.IntRange(0, gridMost)
	count := rapid.IntRange(1, gridMostBoxes).Draw(test, "boxes")
	boxes := make([]TreeBox, count)
	for index := range boxes {
		for axis := range boxAxes {
			one, other := corner.Draw(test, "low"), corner.Draw(test, "high")
			boxes[index].Low[axis] = float64(min(one, other))
			boxes[index].High[axis] = float64(max(one, other))
		}
	}
	return boxes
}

// TestContainingFindsWhatAScanFinds
//
//	tests: BoxTree.Containing
//	behaviour: over drawn boxes and points the walk visits the boxes a scan finds, faces included, each once
//	added: 2026-12-07
func TestContainingFindsWhatAScanFinds(t *testing.T) {
	rapid.Check(t, func(test *rapid.T) {
		boxes := drawnBoxes(test)
		half := rapid.IntRange(-1, gridMost*gridHalf+1)
		var p [3]float64
		for axis := range p {
			p[axis] = float64(half.Draw(test, "point")) / gridHalf
		}
		if fault := containingFault(realContaining, boxes, p); fault != "" {
			test.Fatal(fault)
		}
	})
}

// firstOnly is a planted wrong walk that never takes a branch's second
// child.
func firstOnly(tree BoxTree, p [3]float64, _ []int32,
	visit func(leaf int32) bool) error {
	at := 0
	for {
		node := tree.Nodes[at]
		if !holds(node, p) {
			return nil
		}
		if node.IsLeaf() {
			visit(node.First)
			return nil
		}
		at = int(node.First)
	}
}

// scanFaulted is whether a walk fails the scan check on any of many
// drawn trees and points, from a seed.
func scanFaulted(walk containingFunc) bool {
	source := rand.New(rand.NewSource(scanSeed))
	for range scanTries {
		boxes := make([]TreeBox, 1+source.Intn(gridMostBoxes))
		for index := range boxes {
			for axis := range boxAxes {
				one, other := source.Intn(gridMost+1), source.Intn(gridMost+1)
				boxes[index].Low[axis] = float64(min(one, other))
				boxes[index].High[axis] = float64(max(one, other))
			}
		}
		var p [3]float64
		for axis := range p {
			p[axis] = float64(source.Intn(gridMost*gridHalf+1)) / gridHalf
		}
		if containingFault(walk, boxes, p) != "" {
			return true
		}
	}
	return false
}

// skipsTheFaces is a planted wrong walk that drops each leaf whose box has
// the point on a face.
func skipsTheFaces(tree BoxTree, p [3]float64, stack []int32,
	visit func(leaf int32) bool) error {
	return tree.Containing(p, stack, func(leaf int32) bool {
		node := tree.Nodes[leaf]
		for axis := range boxAxes {
			if p[axis] == node.Low[axis] || p[axis] == node.High[axis] {
				return true
			}
		}
		return visit(leaf)
	})
}

// TestContainingCheckCatchesWrongWalks
//
//	tests: BoxTree.Containing
//	behaviour: the scan fails a planted walk that leaves out faces and one that takes only first children
//	anti-test of: TestContainingFindsWhatAScanFinds
//	added: 2026-12-07
//
// The check passes the real walk over the same draws.
func TestContainingCheckCatchesWrongWalks(t *testing.T) {
	for name, walk := range map[string]containingFunc{
		"skipsTheFaces": skipsTheFaces, "firstOnly": firstOnly} {
		if !scanFaulted(walk) {
			t.Errorf("%s passed the scan check", name)
		}
	}
	if scanFaulted(realContaining) {
		t.Error("the real walk failed the scan check")
	}
}

// TestContainingVisitsEveryLeafWhileVisitSaysYes
//
//	tests: BoxTree.Containing
//	behaviour: over three boxes that all hold the point, a visit that always says yes is called three times
//	anti-test of: TestContainingStopsWhenVisitSaysSo
//	added: 2026-12-10
func TestContainingVisitsEveryLeafWhileVisitSaysYes(t *testing.T) {
	boxes := []TreeBox{unitBox(0, 0, 0), unitBox(0, 0, 0), unitBox(0, 0, 0)}
	tree, err := BuildBoxTree(boxes, testStack)
	if err != nil {
		t.Fatal(err)
	}
	visits := 0
	err = tree.Containing([3]float64{}, make([]int32, testStack),
		func(int32) bool { visits++; return true })
	if err != nil || visits != len(boxes) {
		t.Fatalf("%d visits, %v, want %d and none", visits, err, len(boxes))
	}
}

// TestContainingStopsWhenVisitSaysSo
//
//	tests: BoxTree.Containing
//	behaviour: a visit that refuses the second leaf ends the walk there, over boxes that all hold the point
//	added: 2026-12-07
func TestContainingStopsWhenVisitSaysSo(t *testing.T) {
	boxes := []TreeBox{unitBox(0, 0, 0), unitBox(0, 0, 0), unitBox(0, 0, 0)}
	tree, err := BuildBoxTree(boxes, testStack)
	if err != nil {
		t.Fatal(err)
	}
	const wanted = 2
	visits := 0
	err = tree.Containing([3]float64{}, make([]int32, testStack),
		func(int32) bool { visits++; return visits < wanted })
	if err != nil || visits != wanted {
		t.Fatalf("%d visits, %v, want %d and none", visits, err, wanted)
	}
}

// TestContainingTheStackItWasBuiltForIsEnough
//
//	tests: BoxTree.Containing
//	behaviour: a walk over a thousand scattered boxes with the stack the tree was built for is never refused
//	anti-test of: TestContainingShortStackIsRefused
//	added: 2026-12-10
func TestContainingTheStackItWasBuiltForIsEnough(t *testing.T) {
	boxes := scatter(1000, 4)
	tree, err := BuildBoxTree(boxes, testStack)
	if err != nil {
		t.Fatal(err)
	}
	stack := make([]int32, testStack)
	for index := range boxes {
		centre := boxes[index].Low
		for axis := range centre {
			centre[axis]++
		}
		err := tree.Containing(centre, stack, func(int32) bool { return true })
		if err != nil {
			t.Fatalf("a walk to box %d gave %v", index, err)
		}
	}
}

// TestContainingShortStackIsRefused
//
//	tests: BoxTree.Containing
//	behaviour: a walk of a tree of two boxes is refused with no stack and with one, and taken with two
//	added: 2026-12-07
//
// One place on the stack cannot hold a branch's pair.
func TestContainingShortStackIsRefused(t *testing.T) {
	boxes := []TreeBox{unitBox(0, 0, 0), unitBox(0, 0, 0)}
	tree, err := BuildBoxTree(boxes, testStack)
	if err != nil {
		t.Fatal(err)
	}
	for _, stack := range [][]int32{nil, make([]int32, 1)} {
		err = tree.Containing([3]float64{}, stack, func(int32) bool { return true })
		if !errors.Is(err, ErrBoxStack) {
			t.Errorf("a stack of %d gave %v", len(stack), err)
		}
	}
	err = tree.Containing([3]float64{}, make([]int32, 2),
		func(int32) bool { return true })
	if err != nil {
		t.Errorf("a stack of two gave %v", err)
	}
}

// TestContainingAllocatesNothing
//
//	tests: BoxTree.Containing
//	behaviour: a walk over a scattered tree makes no allocation
//	added: 2026-12-07
func TestContainingAllocatesNothing(t *testing.T) {
	const many = 1000
	tree, err := BuildBoxTree(scatter(many, 3), testStack)
	if err != nil {
		t.Fatal(err)
	}
	stack := make([]int32, testStack)
	hits := 0
	visit := func(int32) bool { hits++; return true }
	point := [3]float64{500, 500, 500}
	allocs := testing.AllocsPerRun(many, func() {
		_ = tree.Containing(point, stack, visit)
	})
	if allocs != 0 {
		t.Fatalf("%v allocations a walk", allocs)
	}
}

// allocatingContaining is a planted wrong walk that grows its own stack.
func allocatingContaining(tree BoxTree, p [3]float64, _ []int32,
	visit func(leaf int32) bool) error {
	return tree.Containing(p, make([]int32, testStack), visit)
}

// TestAllocationCheckCatchesAWalkThatAllocates
//
//	tests: BoxTree.Containing
//	behaviour: the allocation count reads more than nought for a walk that makes its own stack
//	anti-test of: TestContainingAllocatesNothing
//	added: 2026-12-07
func TestAllocationCheckCatchesAWalkThatAllocates(t *testing.T) {
	tree, err := BuildBoxTree(scatter(10, 3), testStack)
	if err != nil {
		t.Fatal(err)
	}
	sink := make([]int32, testStack)
	var keep []int32
	allocs := testing.AllocsPerRun(10, func() {
		keep = make([]int32, testStack)
		_ = allocatingContaining(tree, [3]float64{}, sink,
			func(int32) bool { return true })
	})
	_ = keep
	if allocs == 0 {
		t.Fatal("a walk that allocates read as nought")
	}
}

// BenchmarkContaining walks trees of 100 and 10,000 boxes for a point.
func BenchmarkContaining(b *testing.B) {
	for _, count := range []int{100, 10000} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			tree, err := BuildBoxTree(scatter(count, 5), testStack)
			if err != nil {
				b.Fatal(err)
			}
			stack := make([]int32, testStack)
			source := rand.New(rand.NewSource(scanSeed))
			points := make([][3]float64, 1024)
			for index := range points {
				points[index] = [3]float64{source.Float64() * 1000,
					source.Float64() * 1000, source.Float64() * 1000}
			}
			hits := 0
			visit := func(int32) bool { hits++; return true }
			b.ReportAllocs()
			for step := 0; b.Loop(); step++ {
				_ = tree.Containing(points[step%len(points)], stack, visit)
			}
		})
	}
}
