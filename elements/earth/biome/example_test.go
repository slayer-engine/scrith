package biome_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"

	"github.com/slayer-engine/scrith/elements/earth/biome"
	"github.com/slayer-engine/scrith/maths/hexes"
)

// What have you made? A number makes a world, and the same number always makes the same
// one. Nobody put the rivers in these two. They run downhill from where the hills are.
func ExampleMake() {
	globe := hexes.Sphere{Splits: 40} // sixteen thousand tiles
	for _, number := range []uint64{7, 8} {
		world := biome.Make(biome.Fields{Tiling: globe, Seed: number, Scale: 0.8})
		tiles, wet := globe.Tiles(), 0
		for _, tile := range tiles {
			if world.WaterAt(globe.Centre(tile)) {
				wet++
			}
		}
		fmt.Printf("world %d is %d%% water, with %d rivers and %d volcanoes\n",
			number, 100*wet/len(tiles), world.Rivers, world.Volcanoes)
	}
	// Output:
	// world 7 is 63% water, with 12 rivers and 8 volcanoes
	// world 8 is 44% water, with 10 rivers and 25 volcanoes
}
