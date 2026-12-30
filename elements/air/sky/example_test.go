package sky_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"
	"math"
	"os"

	"github.com/slayer-engine/scrith/elements/air/sky"
	"github.com/slayer-engine/scrith/maths"
)

// Why is the sky red where the sun comes up? That light has come a long way through the air,
// and the air has sent most of the blue in it somewhere else. It's what's blue overhead.
//
// A sky is worth keeping, for New takes some seconds to work one out. Write its Bytes to a
// file, and the next time read them back. This one has the sun six degrees up in the east.
func ExampleFromBytes() {
	raw, err := os.ReadFile("testdata/morning.sky")
	if err != nil {
		log.Fatal(err)
	}
	morning, err := sky.FromBytes(raw)
	if err != nil {
		log.Fatal(err)
	}
	overhead := morning.Light(maths.YAxis)
	under := morning.Light(maths.V(math.Sin(1.8), 0, -math.Cos(1.8))) // the horizon, under the sun
	fmt.Printf("overhead: %.1f times as much blue as red\n", overhead.B/overhead.R)
	fmt.Printf("under the sun: %.1f times as much red as blue\n", under.R/under.B)
	// Output:
	// overhead: 1.4 times as much blue as red
	// under the sun: 4.9 times as much red as blue
}
