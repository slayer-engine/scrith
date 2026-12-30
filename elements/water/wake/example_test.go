package wake_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"
	"math"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// How fast is that boat going? You can tell from the bank. The waves behind it keep up with
// it, and waves of one length only go at one speed. So measure one, from top to top.
func ExampleBody_Raise() {
	bow, stern, keel := maths.V(5, 0.5, 0), maths.V(-5, 0.5, 0), maths.V(0, -0.8, 0)
	port, starboard := maths.V(0, 0.5, -1.2), maths.V(0, 0.5, 1.2)
	boat, err := wake.NewBody([]wake.Face{
		{bow, port, keel}, {port, stern, keel}, {stern, starboard, keel}, {starboard, bow, keel},
	})
	if err != nil {
		log.Fatal(err)
	}
	waves, err := boat.Raise(4, wake.Water{}) // at four metres a second
	if err != nil {
		log.Fatal(err)
	}
	var tops []float64
	for back := 20.0; len(tops) < 2; back += 0.01 { // from twenty metres behind the boat
		if waves.At(-back, 0).Ahead < 0 && waves.At(-back-0.01, 0).Ahead >= 0 {
			tops = append(tops, back)
		}
	}
	long := tops[1] - tops[0]
	fmt.Printf("%.1f metres from top to top\n", long)
	fmt.Printf("so it's doing %.1f metres a second\n", math.Sqrt(9.81*long/(2*math.Pi)))
	// Output:
	// 10.3 metres from top to top
	// so it's doing 4.0 metres a second
}
