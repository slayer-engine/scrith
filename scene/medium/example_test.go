package medium_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/medium"
)

// How far can you see in this fog? About as far as it takes to lose all but a fiftieth of the
// light. It's thickest on the ground, so go upstairs.
func ExampleNewLayer() {
	weather := medium.NewWeather(0.03, 12, 1, 7, maths.Vec{}) // twelve metres deep, with no gaps
	field := maths.Box{Min: maths.V(-500, 0, -500), Max: maths.V(500, 12, 500)}
	fog, err := medium.NewLayer(weather, field, func(x, z float64) float64 { return 0 }) // flat
	if err != nil {
		log.Fatal(err)
	}
	for _, eye := range []float64{1.7, 5} {
		far, light := 0.0, 1.0
		for ; light > 1.0/50; far++ {
			light *= math.Exp(-fog.Density(maths.V(0, eye, -far)))
		}
		fmt.Printf("from %v metres up you can see %v metres\n", eye, far)
	}
	// Output:
	// from 1.7 metres up you can see 138 metres
	// from 5 metres up you can see 210 metres
}
