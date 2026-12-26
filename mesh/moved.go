package mesh

import (
	"fmt"
	"runtime"
	"slices"
	"sync"

	"github.com/slayer-engine/scrith/maths"
)

// A mesh that moves. A skin that bends, or a coat of hair on it, is the same
// faces from frame to frame with its corners somewhere else. Made with New at
// each frame it is checked again, edge by edge, and grows a tree of its own,
// which for a dog of four million faces is sixteen seconds of processor time a
// frame (2026-12-23). Moved keeps what does not change.
//
// Its tree is the first one's, with the boxes measured again: every ray meets
// what it would meet in a tree grown there, and the faces stay in one order,
// which is what lets a picture's own structures be refitted too. The boxes of
// faces that have parted company overlap, so a ray looks into more of them.
// Loose says by how much.
//
// measured on a dog's skin cut standing, 2026-12-23: a step leaves it 1.2 loose,
// sitting 1.5, a doze on one side 2.8 and a curl 4.5, its hair a little less
// each time. So a sleeper is better moved from a pose of its sleep.
//
// Move every pose of a shot from one mesh, chosen by the shot and not by the
// frame drawn before: then a frame has the same tree whoever draws it, and
// after whichever others.

// Moved is the mesh with its corners somewhere else and, where it has any,
// other normals. It has the same faces, rest points, colours and winding, and
// shares the order of the faces in its tree. Points and normals are copied.
//
// It is refused, as New refuses, for a count that is not the mesh's, a point
// or a normal that is nowhere, a split weld, or a face with no area left.
// A mesh of fibres is refused, because its fibres' frames would not have moved. It does not look
// for a piece turned inside out by the move.
func (made *Mesh) Moved(points, normals []maths.Vec) (*Mesh, error) {
	if made.fibres != nil {
		return nil, fmt.Errorf("%w: fibres are not moved with their corners",
			ErrMesh)
	}
	if len(points) != len(made.points) {
		return nil, fmt.Errorf("%w: %d corners for a mesh of %d", ErrMesh,
			len(points), len(made.points))
	}
	if len(normals) != len(made.normals) {
		return nil, fmt.Errorf("%w: %d normals for a mesh of %d",
			errNormalCount, len(normals), len(made.normals))
	}
	moved := &Mesh{colours: made.colours, rest: made.rest,
		points: slices.Clone(points), faces: made.faces,
		normals: slices.Clone(normals), smooth: made.smooth,
		closed: made.closed, first: made.origin()}
	if err := moved.settled(); err != nil {
		return nil, err
	}
	for _, weld := range moved.first.welds {
		if moved.points[weld[first]] != moved.points[weld[second]] {
			return nil, fmt.Errorf("%w: welded corners %d and %d moved apart", ErrMesh, weld[first], weld[second])
		}
	}
	hands := runtime.GOMAXPROCS(0)
	inRuns(len(moved.normals), hands, func(_, from, to int) {
		copy(moved.normals[from:to], units(moved.normals[from:to]))
	})
	boxes := make([]span, hands)
	inRuns(len(moved.faces), hands, func(hand, from, to int) {
		boxes[hand] = emptySpan()
		for _, each := range moved.faces[from:to] {
			boxes[hand] = boxes[hand].joined(spanOf(moved.points, each))
		}
	})
	around := emptySpan()
	for _, each := range boxes {
		around = around.joined(each)
	}
	moved.box = maths.NewBox(vectorOf(around.low), vectorOf(around.high))
	return moved, nil
}

// origin is the mesh whose tree this one's is taken from: itself, unless it
// was moved.
func (made *Mesh) origin() *Mesh {
	if made.first != nil {
		return made.first
	}
	return made
}

// SharesOrder is whether two meshes have their faces in one order in their
// trees, because one was moved from the other or both from a third: TreeFace
// gives the same face for the same place in both. It grows no tree.
func (made *Mesh) SharesOrder(other *Mesh) bool {
	return made.origin() == other.origin()
}

// settled is what is wrong with where the corners went, if anything: the first
// face, in their order, that names a corner or a normal that is nowhere or
// that has no area.
func (made *Mesh) settled() error {
	wrong := make([]error, runtime.GOMAXPROCS(0))
	inRuns(len(made.faces), len(wrong), func(hand, from, to int) {
		for i := from; i < to; i++ {
			for _, corner := range made.faces[i] {
				if wrong[hand] = made.checkCorner(i, int(corner)); wrong[hand] != nil {
					return
				}
			}
			if !somewhere(made.across(i)) {
				wrong[hand] = fmt.Errorf("%w: face %d, its corners in a line",
					errNoArea, i)
				return
			}
		}
	})
	for _, err := range wrong {
		if err != nil {
			return err
		}
	}
	return nil
}

// inRuns does work over the numbers under count in as many runs as there are
// hands, each on a goroutine of its own.
func inRuns(count, hands int, work func(hand, from, to int)) {
	var done sync.WaitGroup
	for hand := range hands {
		done.Go(func() {
			work(hand, hand*count/hands, (hand+unity)*count/hands)
		})
	}
	done.Wait()
}

// treeBy is the mesh's tree: grown, or taken from the shelf, with spare as
// grownBy takes it, or, for a mesh that was moved, the first one's with its
// boxes measured again. A moved tree is never stored: there is one a frame.
func (made *Mesh) treeBy(spare chan struct{}) tree {
	if made.first == nil {
		return keptOrGrown(made.points, made.faces, spare)
	}
	made.first.growOnce(spare)
	return made.first.tree.refitted(made.points, made.faces)
}

// growOnce grows the mesh's tree if nothing has yet, with spare as grownBy
// takes it, under the lock Storage reads it by.
func (made *Mesh) growOnce(spare chan struct{}) {
	made.treeOnce.Do(func() {
		made.treeMu.Lock()
		defer made.treeMu.Unlock()
		made.tree = made.treeBy(spare)
	})
}

// refitted is the same tree over the same faces with its corners elsewhere:
// the order shared, and each box measured again. A child always comes after the
// branch that names it, so one pass back from the last node finds every box's
// children done.
func (grown tree) refitted(points []maths.Vec, faces []face) tree {
	made := tree{nodes: slices.Clone(grown.nodes), order: grown.order}
	inRuns(len(made.nodes), runtime.GOMAXPROCS(0), func(_, from, to int) {
		for i := from; i < to; i++ {
			at := &made.nodes[i]
			if at.count == nought {
				continue
			}
			around := emptySpan()
			for _, held := range made.run(at) {
				around = around.joined(spanOf(points, faces[held]))
			}
			at.bounds[low], at.bounds[high] = around.low, around.high
		}
	})
	for i := len(made.nodes) - unity; i >= nought; i-- {
		at := &made.nodes[i]
		if at.count > nought {
			continue
		}
		around := made.nodes[at.first].span().
			joined(made.nodes[at.first+unity].span())
		at.bounds[low], at.bounds[high] = around.low, around.high
	}
	return made
}

// span is the node's box as one that can be joined.
func (at node) span() span {
	return span{low: at.bounds[low], high: at.bounds[high]}
}

// Loose is how much more a ray looks into in this mesh's tree than in the one
// it was moved from, by the surface area heuristic the trees are grown by: one
// for a mesh that was not moved, and two when it is twice the work. It grows
// the tree if nothing has yet.
func (made *Mesh) Loose() float64 {
	if made.first == nil {
		return unity
	}
	made.ensureTree()
	return made.tree.cost() / made.first.tree.cost()
}

// cost is what a ray that meets the root's box is expected to look into: each
// box and each face, by its box's share of the root's surface.
func (grown tree) cost() float64 {
	sum := float64(nought)
	for i := range grown.nodes {
		at := &grown.nodes[i]
		sum += at.span().area() * float64(unity+at.count)
	}
	return sum / grown.nodes[nought].span().area()
}
