package hexes_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths/hexes"
)

// Can you cover a globe with hexagons? Very nearly. However small you make them, twelve
// of them have only five sides. That's why a football has twelve black patches.
func ExampleSphere() {
	for _, splits := range []int{3, 10, 40} {
		globe := hexes.Sphere{Splits: splits}
		tiles, odd := globe.Tiles(), 0
		for _, tile := range tiles {
			if len(globe.Neighbours(tile)) == 5 {
				odd++
			}
		}
		fmt.Printf("%d tiles, and %d of them have five sides\n", len(tiles), odd)
	}
	// Output:
	// 92 tiles, and 12 of them have five sides
	// 1002 tiles, and 12 of them have five sides
	// 16002 tiles, and 12 of them have five sides
}
