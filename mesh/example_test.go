package mesh_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// A tent is five corners and six triangles. Each triangle goes round its corners against
// the clock as you see it from outside, and that's how the mesh knows where the rain is.
func ExampleNew() {
	corners := []maths.Vec{
		maths.V(-1, 0, 1), maths.V(1, 0, 1), maths.V(1, 0, -1), maths.V(-1, 0, -1), // four pegs
		maths.V(0, 1.5, 0), // and the top of the pole
	}
	faces := [][3]int{
		{0, 1, 4}, {1, 2, 4}, {2, 3, 4}, {3, 0, 4}, // the walls, the front one first
		{0, 3, 2}, {0, 2, 1}, // the groundsheet
	}
	tent, err := mesh.New(corners, faces, nil, false)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("shut: %t, with %.2f metres from your head to the canvas\n",
		tent.Closed(), -tent.Distance(maths.V(0, 0.9, 0)))

	open, err := mesh.New(corners, faces[1:], nil, false)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("without the front, shut: %t\n", open.Closed())

	faces[0] = [3]int{1, 0, 4} // the front again, inside out
	_, err = mesh.New(corners, faces, nil, false)
	fmt.Println(err)
	// Output:
	// shut: true, with 0.33 metres from your head to the canvas
	// without the front, shut: false
	// mesh: two faces run an edge the same way: faces 0 and 1, {0 1.5 0} to {1 0 1}
}
