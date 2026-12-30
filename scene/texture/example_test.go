package texture_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture"
)

// From how far away can you see the gaps between paving stones? The further off you look, the
// more street there is in one pixel, and the gap gets only its share of it. If it didn't, the
// street would glitter as you walked along it.
func ExampleSample() {
	pavement := texture.Slabs{Slab: maths.Grey(0.4), Size: 0.6, Joint: 0.01, Seed: 7} // metres
	gap, stone := maths.V(0.1, 0, 0), maths.V(0.3, 0, 0.3)
	for _, away := range []float64{10, 100, 1000} {
		pixel := away / 1000 // how much street is in it
		fmt.Printf("%v metres: gap %.2f, stone %.2f\n", away,
			texture.Sample(pavement, gap, pixel).G, texture.Sample(pavement, stone, pixel).G)
	}
	// Output:
	// 10 metres: gap 0.19, stone 0.42
	// 100 metres: gap 0.39, stone 0.42
	// 1000 metres: gap 0.41, stone 0.41
}
