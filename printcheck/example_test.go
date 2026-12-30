package printcheck_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/printcheck"
)

// Will a visiting card print, standing on its edge? Not on this printer. One that's two
// millimetres thick will. Everything is in millimetres, and up is z, as it is on a printer.
func ExampleCheckMesh() {
	for _, thick := range []float64{0.3, 2} {
		corners := make([]maths.Vec, 8)
		for i := range corners { // one bit of i for each way across the card
			corners[i] = maths.V(85*float64(i&1), thick*float64(i>>1&1), 55*float64(i>>2&1))
		}
		card, err := mesh.New(corners, [][3]int{
			{0, 2, 3}, {0, 3, 1}, {4, 5, 7}, {4, 7, 6}, {0, 1, 5}, {0, 5, 4},
			{2, 6, 7}, {2, 7, 3}, {0, 4, 6}, {0, 6, 2}, {1, 3, 7}, {1, 7, 5},
		}, nil, false)
		if err != nil {
			log.Fatal(err)
		}
		report, err := printcheck.CheckMesh(card, printcheck.Options{Profile: printcheck.FDM04PLA()})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%v mm: %t\n", thick, report.OK())
		for _, finding := range report.Findings() {
			fmt.Println(finding.Message)
		}
	}
	// Output:
	// 0.3 mm: false
	// sampled minimum wall 0.300 mm is below 1.200 mm
	// 2 mm: true
}
