package materials_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/materials"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Why gold is yellow: it gives back nearly all of the red light that falls on it, and
// less than half of the blue. Nobody chose the colour. It comes of two measured numbers.
func ExampleByName() {
	gold, err := materials.ByName("gold")
	if err != nil {
		log.Fatal(err)
	}
	for _, band := range []materials.Band{materials.Red, materials.Green, materials.Blue} {
		read := gold.Optics().At(band)
		back := thing.Conductor(1, read.N(), read.K())
		fmt.Printf("%.0f nm: %.0f%%\n", read.Wavelength(), 100*back)
	}
	// Output:
	// 617 nm: 93%
	// 549 nm: 79%
	// 471 nm: 40%
}
