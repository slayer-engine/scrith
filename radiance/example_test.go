package radiance_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/radiance"
)

// A poker in the fire is red because at that heat iron gives off a thousand times as much
// red light as blue. The sun is as hot as it is, and gives off nearly the same of both.
func ExamplePlanck() {
	for _, hot := range []struct {
		name   string
		kelvin float64
	}{{"a poker", 1100}, {"a lamp's filament", 2800}, {"the sun", 5772}} {
		red := radiance.Planck(measure.Kelvin(hot.kelvin), measure.Metres(650e-9))
		blue := radiance.Planck(measure.Kelvin(hot.kelvin), measure.Metres(450e-9))
		fmt.Printf("%s: %.1f times as much red as blue\n", hot.name,
			red.InWattsPerNanometre()/blue.InWattsPerNanometre())
	}
	// Output:
	// a poker: 1217.8 times as much red as blue
	// a lamp's filament: 5.3 times as much red as blue
	// the sun: 0.9 times as much red as blue
}
