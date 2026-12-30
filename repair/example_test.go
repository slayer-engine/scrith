package repair_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/repair"
)

// An STL file is a heap of triangles that have never met: each has three corners of its
// own, so everything is full of holes. Weld the corners that are in the same place, and
// this heap is a tent.
func ExampleWeld() {
	pegs := []maths.Vec{maths.V(-1, -1, 0), maths.V(1, -1, 0), maths.V(1, 1, 0), maths.V(-1, 1, 0)}
	corners := []maths.Vec{pegs[0], pegs[3], pegs[2], pegs[0], pegs[2], pegs[1]} // the groundsheet
	for i, peg := range pegs {
		corners = append(corners, peg, pegs[(i+1)%4], maths.V(0, 0, 1.5)) // and a wall from each peg
	}
	var faces [][3]uint32
	for i := range uint32(len(corners) / 3) {
		faces = append(faces, [3]uint32{3 * i, 3*i + 1, 3*i + 2})
	}
	heap, err := mesh.NewRawSurface(corners, faces, mesh.RawSurfaceOptions{})
	if err != nil {
		log.Fatal(err)
	}
	tent, _, err := repair.Weld(heap, 0.001) // closer than a millimetre is the same place
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(heap.PositionCount(), "corners and", len(heap.BoundaryLoops()), "holes")
	fmt.Println(tent.PositionCount(), "corners and", len(tent.BoundaryLoops()), "holes")
	// Output:
	// 18 corners and 6 holes
	// 5 corners and 0 holes
}
