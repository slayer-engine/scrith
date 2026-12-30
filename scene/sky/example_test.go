package sky_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/sky"
)

// What colour is snow in the shade? It gives back all the light it gets, and in the shade
// that's the sky's. Add up the whole sky, a square degree at a time, and it comes out blue.
func ExampleGradient() {
	over := sky.Gradient{Horizon: maths.RGB(0.75, 0.85, 1), Zenith: maths.RGB(0.2, 0.4, 1)}
	var snow maths.Light
	for up := 0.5; up < 90; up++ {
		for round := 0.5; round < 360; round++ {
			high, way := up*maths.Degree, round*maths.Degree
			toward := maths.V(math.Cos(high)*math.Cos(way), math.Sin(high), math.Cos(high)*math.Sin(way))
			// there's less sky in a square degree higher up, and light that comes in low is spread thin
			share := math.Cos(high) * math.Sin(high) * maths.Degree * maths.Degree / math.Pi
			snow = snow.Add(over.Light(toward).Scale(share))
		}
	}
	fmt.Printf("red %.2f, green %.2f, blue %.2f\n", snow.R, snow.G, snow.B)
	// Output:
	// red 0.38, green 0.55, blue 1.00
}
