package arid_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/elements/water/arid"
	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
)

// Say how hard the wind has blown and how far, and there's a sea. Ask it how high the
// water stands where you are, and ask again three seconds later.
func ExampleNewSea() {
	blown := oceantex.Sea{Wind: 9, Fetch: 80_000} // nine metres a second, over eighty kilometres
	fmt.Printf("waves of %.1f metres, %.0f metres from crest to crest\n",
		blown.Height(), blown.PeakWavelength())
	for _, seconds := range []float64{0, 3} {
		sea, err := arid.NewSea(blown, seconds, 7) // 7 says which sea
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("after %.0f seconds: %+.2f\n", seconds, sea.Height(0, 0))
	}
	// Output:
	// waves of 1.7 metres, 49 metres from crest to crest
	// after 0 seconds: -0.69
	// after 3 seconds: +0.59
}
