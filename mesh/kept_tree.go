package mesh

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"

	"github.com/slayer-engine/scrith/maths"
)

// Trees kept between runs. A mesh grows its tree at its first ray, and a
// large one takes seconds: the seawall's meshes took about four minutes of
// processor time at every draw of the same set (2026-12-07). With a shelf
// turned on (KeepTreesOn), a mesh of fewestKept faces or more looks for
// its tree there first, and stores the tree it grows.
//
// A kept tree is checked whole before it is used: its own sha256, its
// counts, that its order names every face once, that every branch names
// two children after itself and every node is reached once, and that every
// box holds its children and its faces. A tree that passes is one a walk
// finds every face in. One that fails is grown again, stored over the bad
// one, and counted.

// fewestKept is the fewest faces worth keeping a tree for: a smaller mesh
// grows its tree in less time than a look at the shelf takes. picked: the
// gpu's tree cache keeps trees from the same size (fewestCached).
const fewestKept = 4096

// The sizes a packed tree is made of, in bytes.
const (
	countBytes = 8                             // defined: a count is a uint64
	boundBytes = 8                             // defined: a bound is a float64
	placeBytes = 8                             // defined: a node's first and count are each an int64
	orderBytes = 4                             // defined: a face's place is an int32, as a face's corners are
	headBytes  = sha256.Size + pair*countBytes // defined: the sum, then the counts of nodes and of faces
	nodeBytes  = boundEnds*axes*boundBytes + pair*placeBytes
)

// treeDomain begins every key, so a mesh's tree can never be taken for
// another kind of thing kept under the same hash.
const treeDomain = "slayer mesh tree\x00"

// shelved is the shelf trees are kept on, nil when keeping is off.
var shelved atomic.Pointer[keeping]

// keeping is a shelf and the tally of what it has done.
type keeping struct {
	on    Shelf
	guard sync.Mutex
	tally KeptTally
}

// KeptTally is what the shelf has done since KeepTreesOn: trees read from
// it, trees grown and stored, and trees grown past a failure, the first
// failure kept.
type KeptTally struct {
	Kept, Grown, Failed int
	First               error
}

// Used is whether the shelf did anything.
func (tally KeptTally) Used() bool {
	return tally.Kept+tally.Grown+tally.Failed > nought
}

// String is the tally in a line.
func (tally KeptTally) String() string {
	said := fmt.Sprintf("mesh trees: %d from the cache, %d grown and kept, "+
		"%d grown past it", tally.Kept, tally.Grown, tally.Failed)
	if tally.First != nil {
		said += fmt.Sprintf(", the first because: %v", tally.First)
	}
	return said
}

// KeepTreesOn keeps the trees of large meshes on a shelf between runs;
// nil turns keeping off. A tree grown before it is called is not stored.
func KeepTreesOn(on Shelf) {
	if on == nil {
		shelved.Store(nil)
		return
	}
	shelved.Store(&keeping{on: on})
}

// TreesKept is what the shelf has done since KeepTreesOn turned it on;
// nothing when keeping is off.
func TreesKept() KeptTally {
	kept := shelved.Load()
	if kept == nil {
		return KeptTally{}
	}
	kept.guard.Lock()
	defer kept.guard.Unlock()
	return kept.tally
}

// keptOrGrown is the tree over the faces: from the shelf when it holds a
// sound one, and otherwise grown, with spare as grownBy takes it, and
// stored. A shelf that cannot be read is not written either.
func keptOrGrown(points []maths.Vec, faces []face, spare chan struct{}) tree {
	kept := shelved.Load()
	if kept == nil || len(faces) < fewestKept {
		return grownBy(points, faces, spare)
	}
	key := treeKey(points, faces)
	packed, err := kept.on.Look(key)
	if err != nil {
		kept.note(false, fmt.Errorf("mesh: looking for tree %x: %w",
			key[:keyShown], err))
		return grownBy(points, faces, spare)
	}
	if packed != nil {
		made, bad := unpackTree(packed, points, faces)
		if bad == nil {
			kept.note(true, nil)
			return made
		}
		err = fmt.Errorf("mesh: kept tree %x: %w", key[:keyShown], bad)
	}
	made := grownBy(points, faces, spare)
	err = errors.Join(err, kept.on.Store(key, packTree(made)))
	kept.note(false, err)
	return made
}

// keyShown is how many bytes of a key an error names.
const keyShown = 4 // picked: enough to tell trees apart in a log line

// note counts a tree: read from the shelf, grown and stored, or grown
// past a failure.
func (kept *keeping) note(found bool, err error) {
	kept.guard.Lock()
	defer kept.guard.Unlock()
	switch {
	case found:
		kept.tally.Kept++
	case err != nil:
		kept.tally.Failed++
		if kept.tally.First == nil {
			kept.tally.First = err
		}
	default:
		kept.tally.Grown++
	}
}

// treeKey is the sha256 of the points and the faces, in order, as the tree
// is grown over them, after treeDomain and each count.
func treeKey(points []maths.Vec, faces []face) [sha256.Size]byte {
	hash := sha256.New()
	hash.Write([]byte(treeDomain))
	packed := make([]byte, nought, countBytes)
	hash.Write(binary.LittleEndian.AppendUint64(packed, uint64(len(points))))
	for _, point := range points {
		packed = packed[:nought]
		for _, part := range parts(point) {
			packed = binary.LittleEndian.AppendUint64(packed, math.Float64bits(part))
		}
		hash.Write(packed)
	}
	packed = packed[:nought]
	hash.Write(binary.LittleEndian.AppendUint64(packed, uint64(len(faces))))
	for _, each := range faces {
		packed = packed[:nought]
		for _, corner := range each {
			packed = binary.LittleEndian.AppendUint32(packed, uint32(corner))
		}
		hash.Write(packed)
	}
	var key [sha256.Size]byte
	hash.Sum(key[:nought])
	return key
}

// packTree is the tree as bytes: the sha256 of the rest, the counts of
// nodes and of faces, each node's bounds then its first and count, and the
// order of the faces.
func packTree(grown tree) []byte {
	body := make([]byte, nought, headBytes-sha256.Size+
		len(grown.nodes)*nodeBytes+len(grown.order)*orderBytes)
	body = binary.LittleEndian.AppendUint64(body, uint64(len(grown.nodes)))
	body = binary.LittleEndian.AppendUint64(body, uint64(len(grown.order)))
	for _, each := range grown.nodes {
		for _, end := range each.bounds {
			for _, part := range end {
				body = binary.LittleEndian.AppendUint64(body, math.Float64bits(part))
			}
		}
		body = binary.LittleEndian.AppendUint64(body, uint64(each.first))
		body = binary.LittleEndian.AppendUint64(body, uint64(each.count))
	}
	for _, place := range grown.order {
		body = binary.LittleEndian.AppendUint32(body, uint32(place))
	}
	sum := sha256.Sum256(body)
	return append(sum[:], body...)
}

// errKeptTree is a kept tree that is not one a walk can trust.
var errKeptTree = errors.New("not a sound tree")

// unpackTree is the tree packTree packed, over the points and faces, or
// what is wrong with it. See the top of this file for what is checked.
func unpackTree(packed []byte, points []maths.Vec, faces []face) (tree, error) {
	if len(packed) < headBytes {
		return tree{}, fmt.Errorf("%w: %d bytes", errKeptTree, len(packed))
	}
	body := packed[sha256.Size:]
	if sha256.Sum256(body) != [sha256.Size]byte(packed[:sha256.Size]) {
		return tree{}, fmt.Errorf("%w: its sum does not match", errKeptTree)
	}
	nodes := binary.LittleEndian.Uint64(body)
	places := binary.LittleEndian.Uint64(body[countBytes:])
	body = body[pair*countBytes:]
	if places != uint64(len(faces)) || nodes < unity ||
		nodes > uint64(pair*len(faces)) ||
		uint64(len(body)) != nodes*nodeBytes+places*orderBytes {
		return tree{}, fmt.Errorf("%w: %d nodes and %d faces in %d bytes, "+
			"for %d faces", errKeptTree, nodes, places, len(body), len(faces))
	}
	made := tree{nodes: make([]node, nodes), order: make([]int, places)}
	for at := range made.nodes {
		each := &made.nodes[at]
		for end := range each.bounds {
			for axis := range each.bounds[end] {
				each.bounds[end][axis] = math.Float64frombits(
					binary.LittleEndian.Uint64(body))
				body = body[boundBytes:]
			}
		}
		each.first = int(int64(binary.LittleEndian.Uint64(body)))
		each.count = int(int64(binary.LittleEndian.Uint64(body[placeBytes:])))
		body = body[pair*placeBytes:]
	}
	for at := range made.order {
		made.order[at] = int(binary.LittleEndian.Uint32(body))
		body = body[orderBytes:]
	}
	if err := made.sound(points, faces); err != nil {
		return tree{}, fmt.Errorf("%w: %w", errKeptTree, err)
	}
	return made, nil
}

// sound is what is wrong with a tree over the faces, or nil: see the top
// of this file.
func (grown tree) sound(points []maths.Vec, faces []face) error {
	named := make([]bool, len(faces))
	for _, place := range grown.order {
		if place < nought || place >= len(faces) || named[place] {
			return fmt.Errorf("the order names face %d twice or past the end",
				place)
		}
		named[place] = true
	}
	reached := make([]bool, len(grown.nodes))
	covered := make([]bool, len(grown.order))
	reached[nought] = true
	for at := range grown.nodes {
		each := &grown.nodes[at]
		if !reached[at] {
			return fmt.Errorf("node %d is no node's child", at)
		}
		box := span{low: each.bounds[low], high: each.bounds[high]}
		if !box.sound() {
			return fmt.Errorf("node %d's box is not a box", at)
		}
		switch {
		case each.count > nought:
			if each.first < nought || each.first > len(grown.order)-each.count {
				return fmt.Errorf("leaf %d holds faces past the order", at)
			}
			for run := each.first; run < each.first+each.count; run++ {
				if covered[run] {
					return fmt.Errorf("leaf %d holds a face another holds", at)
				}
				covered[run] = true
				if !box.holds(spanOf(points, faces[grown.order[run]])) {
					return fmt.Errorf("leaf %d's box does not hold its face %d",
						at, grown.order[run])
				}
			}
		case each.count == nought:
			if each.first <= at || each.first > len(grown.nodes)-pair {
				return fmt.Errorf("branch %d names children at %d", at, each.first)
			}
			for child := each.first; child < each.first+pair; child++ {
				if reached[child] {
					return fmt.Errorf("node %d is the child of two", child)
				}
				reached[child] = true
				near := &grown.nodes[child]
				if !box.holds(span{low: near.bounds[low], high: near.bounds[high]}) {
					return fmt.Errorf("branch %d's box does not hold child %d", at, child)
				}
			}
		default:
			return fmt.Errorf("node %d holds %d faces", at, each.count)
		}
	}
	for run, held := range covered {
		if !held {
			return fmt.Errorf("no leaf holds place %d of the order", run)
		}
	}
	return nil
}

// sound is whether a box is finite with each low end at or below its high.
func (box span) sound() bool {
	for axis := range axes {
		if math.IsNaN(box.low[axis]) || math.IsNaN(box.high[axis]) ||
			math.IsInf(box.low[axis], nought) || math.IsInf(box.high[axis], nought) ||
			box.low[axis] > box.high[axis] {
			return false
		}
	}
	return true
}

// holds is whether a box holds another, ends included.
func (box span) holds(inner span) bool {
	for axis := range axes {
		if inner.low[axis] < box.low[axis] || inner.high[axis] > box.high[axis] {
			return false
		}
	}
	return true
}
