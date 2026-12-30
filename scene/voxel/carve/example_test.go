package carve_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/scene/voxel/carve"
)

// How many blocks of snow are there in an igloo? Heap up a dome of them, scoop out the
// middle, and cut a way in. Up is z here, as it is in the files that this makes.
func ExampleSpec_Carve() {
	igloo, err := carve.Read([]byte(`
dims: [24, 24, 12]
palette: {1: [235, 242, 250]}
ops:
  - fill: {paint: 1, ellipsoid: {centre: [12, 12, 0], radii: [11, 11, 11]}}
  - carve: {ellipsoid: {centre: [12, 12, 0], radii: [9, 9, 9]}}
  - carve: {box: {min: [10, 0, 0], max: [14, 6, 5]}}
`))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(igloo.Carve().Models[0].Voxels), "blocks")
	// Output:
	// 1212 blocks
}
