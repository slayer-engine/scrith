package mesh

import "testing"

// TestTheTreeAccessorsGiveTheTreeRaysAreMetBy
//
//	tests: Mesh.TreeSize, Mesh.TreeBox, Mesh.TreeFace
//	behaviour: the accessors give the tree's own boxes and order, node for node, and asking grows the tree
//	added: 2026-11-21
func TestTheTreeAccessorsGiveTheTreeRaysAreMetBy(t *testing.T) {
	made := cube(t)
	if len(made.tree.nodes) != nought {
		t.Fatal("tree grown by New")
	}
	size := made.TreeSize()
	if size != len(made.tree.nodes) || size == nought {
		t.Fatalf("TreeSize %d, the tree holds %d", size, len(made.tree.nodes))
	}
	for i, at := range made.tree.nodes {
		smaller, larger, place, count := made.TreeBox(i)
		if smaller != vectorOf(at.bounds[low]) ||
			larger != vectorOf(at.bounds[high]) ||
			place != at.first || count != at.count {
			t.Errorf("box %d is not the tree's", i)
		}
	}
	for i, face := range made.tree.order {
		if made.TreeFace(i) != face {
			t.Errorf("place %d holds another face than the tree's", i)
		}
	}
}

// TestEveryFaceIsHeldByOneLeafOfTheTree
//
//	tests: Mesh.TreeBox, Mesh.TreeFace, Mesh.Corners
//	behaviour: walking from the root by the accessors reaches every face once, and each box holds its faces
//	added: 2026-11-21
func TestEveryFaceIsHeldByOneLeafOfTheTree(t *testing.T) {
	made := cube(t)
	held := make([]int, made.FaceCount())
	waiting := []int{nought}
	for len(waiting) > nought {
		at := waiting[len(waiting)-unity]
		waiting = waiting[:len(waiting)-unity]
		smaller, larger, place, count := made.TreeBox(at)
		if count == nought {
			waiting = append(waiting, place, place+unity)
			continue
		}
		for i := place; i < place+count; i++ {
			face := made.TreeFace(i)
			held[face]++
			one, two, three := made.Corners(face)
			for _, corner := range []struct{ x, y, z float64 }{
				{one.X, one.Y, one.Z}, {two.X, two.Y, two.Z},
				{three.X, three.Y, three.Z}} {
				if corner.x < smaller.X || corner.x > larger.X ||
					corner.y < smaller.Y || corner.y > larger.Y ||
					corner.z < smaller.Z || corner.z > larger.Z {
					t.Errorf("face %d leaves its box %d", face, at)
				}
			}
		}
	}
	for face, times := range held {
		if times != unity {
			t.Errorf("face %d is held %d times", face, times)
		}
	}
}

// TestNoTreeIsDeeperThanItsStated
//
//	tests: Mesh.TreeBox
//	behaviour: the deepest leaf of a tree is no more than MostTreeDepth levels below the root
//	added: 2026-11-21
func TestNoTreeIsDeeperThanItsStated(t *testing.T) {
	made := cube(t)
	type level struct{ at, depth int }
	waiting := []level{{nought, nought}}
	for len(waiting) > nought {
		next := waiting[len(waiting)-unity]
		waiting = waiting[:len(waiting)-unity]
		if next.depth > MostTreeDepth {
			t.Fatalf("box %d is %d levels down", next.at, next.depth)
		}
		_, _, place, count := made.TreeBox(next.at)
		if count == nought {
			waiting = append(waiting, level{place, next.depth + unity},
				level{place + unity, next.depth + unity})
		}
	}
}
