package flame_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"
	"math"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/elements/fire/flame"
	"github.com/slayer-engine/scrith/maths"
)

// Can you see somebody on the other side of a fire? A flame is hot soot, and it's thin.
// Across a campfire you can. A bonfire is no thicker, but there's a lot more of it.
func ExampleNewBody() {
	for _, fire := range []struct {
		name string
		wide float64
	}{{"a campfire", 0.5}, {"a bonfire", 6}} {
		body, err := flame.NewBody(flame.Fire{
			Radius: fire.wide / 2, Height: 1.5 * fire.wide, Absorption: 0.8,
			Hottest: measure.Kelvin(1300), Edge: measure.Kelvin(900), Seed: 7,
		}, 1)
		if err != nil {
			log.Fatal(err)
		}
		const step = 0.005
		light, box := 1.0, body.Bounds()
		for x := box.Min.X; x < box.Max.X; x += step { // straight across, a little way up
			light *= math.Exp(-step * body.Density(maths.V(x, 0.3*fire.wide, 0)))
		}
		fmt.Printf("%s: %.0f%% of the light gets across\n", fire.name, 100*light)
	}
	// Output:
	// a campfire: 80% of the light gets across
	// a bonfire: 7% of the light gets across
}
