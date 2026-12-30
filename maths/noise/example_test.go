package noise_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// How long is the coast of an island? That depends on your ruler: a shorter one goes into
// bays that a longer one steps across. This island has bays inside bays, twelve deep.
func ExampleFractal() {
	coast := func(turn float64) maths.Vec { // the shore of island number 7, in kilometres
		east, north := math.Cos(turn), math.Sin(turn)
		out := 100 * (1 + 0.6*noise.Fractal(7, 2*east, 2*north, 0, 12))
		return maths.V(out*east, 0, out*north)
	}
	for _, ruler := range []float64{100, 10, 1} {
		length, from := 0.0, coast(0)
		for turn := 0.0; turn < 2*math.Pi; turn += 1e-4 {
			if to := coast(turn); to.Sub(from).Len() >= ruler {
				length, from = length+ruler, to
			}
		}
		fmt.Printf("with a ruler %v km long: %v km\n", ruler, length)
	}
	// Output:
	// with a ruler 100 km long: 500 km
	// with a ruler 10 km long: 740 km
	// with a ruler 1 km long: 869 km
}
