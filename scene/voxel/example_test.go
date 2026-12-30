package voxel_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// How much is a wall of eight hundred cubes to draw? Twelve triangles: the cubes that lie
// flat together are drawn as one. Then somebody knocks a door in it.
func ExampleGrid_Surface() {
	wall, err := voxel.New(maths.V(40, 10, 2), 0.1) // forty along, ten up, two thick
	if err != nil {
		log.Fatal(err)
	}
	lay := func(west, east, high int, what voxel.Voxel) {
		for x := west; x < east; x++ {
			for y := range high {
				wall.Set(x, y, 0, what)
				wall.Set(x, y, 1, what)
			}
		}
		surfaces, err := wall.Surface() // one for each paint that's in the wall
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(surfaces[0].Mesh.(*shape.MeshGroup).FaceCount(), "triangles")
	}
	lay(0, 40, 10, 1) // paint number 1
	lay(18, 22, 7, voxel.Empty)
	// Output:
	// 12 triangles
	// 28 triangles
}
