package oceantex

import (
	"math"

	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/slayer-engine/scrith/maths"
)

// Deep is what deep sea water does to light, in a picture's three lights.
type Deep struct {
	// Back is the share of the light falling on the sea that comes up out of
	// it again, spread as a matt surface spreads what it sends back.
	Back maths.Light
	// Absorbs is how much light a metre of it absorbs, and Takes how much of
	// a look's it takes: that, and what it scatters out of the way.
	Absorbs, Takes maths.Light
}

// tracerLights are the wavelengths in nanometres a tracer reads a clear
// medium's red, green and blue at (thing.ClearMedium).
var tracerLights = nums("tracer.lights")

// DeepWater is deep sea water with so much chlorophyll in it, in milligrams a
// cubic metre: under a tenth in the clear blue of the open ocean, and some
// milligrams off a coast.
//
// Back is reflectance over the whole of daylight, seen from straight above. A
// blue as pure as clear water's is past what the three lights can mix, and
// the red they would take away to reach it is let be nought.
func DeepWater(chlorophyll float64) Deep {
	sent := lightOf(water(swatch.D65(), chlorophyll))
	var absorbs, takes light
	for index, nm := range tracerLights {
		absorb, scatter, _ := inherent(nm, chlorophyll)
		absorbs[index], takes[index] = absorb, absorb+scatter
		sent[index] = math.Max(sent[index], 0)
	}
	return Deep{Back: maths.RGB(sent[0], sent[1], sent[2]),
		Absorbs: maths.RGB(absorbs[0], absorbs[1], absorbs[2]),
		Takes:   maths.RGB(takes[0], takes[1], takes[2])}
}
