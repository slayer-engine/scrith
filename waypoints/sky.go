package waypoints

import (
	"math"
	"time"

	"github.com/janearc/celestial/atmosphere"
	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// Pull is the pull of the body, as Gravity gives it: the field of the
// one body Sky is around.
func (sky Sky) Pull(at time.Duration, in frame.Frame,
	place maths.Vec) (maths.Vec, error) {
	return Gravity{Of: []frame.Body{sky.Around}}.Pull(at, in, place)
}

// Air is the standard atmosphere's density and speed of sound at the
// height of the place above the body's reference surface, as the type's
// comment says, and whether there is any. The height is read from the
// place carried to the body's Surface frame at the time asked. The speed of
// sound is the square root of airGamma times the pressure over the density.
func (sky Sky) Air(at time.Duration, in frame.Frame,
	place maths.Vec) (density, sound float64, there bool) {
	if sky.Around == nil || sky.Around.Name() != frame.Earth().Name() {
		return nought, nought, false
	}
	ground, err := frame.Surface(sky.Around)
	if err != nil {
		return nought, nought, false
	}
	carried, err := frame.Carry(at,
		frame.State{Place: place, Facing: maths.Identity}, in, ground)
	if err != nil {
		return nought, nought, false
	}
	height := frame.Geodesy(sky.Around, carried.Place).Height
	if height < nought && height >= -belowSea {
		height = nought
	}
	air, err := atmosphere.Standard(measure.Metres(height))
	if err != nil {
		return nought, nought, false
	}
	density = air.Density().InKilogramsPerCubicMetre()
	pressure := air.Pressure().InPascals()
	return density, math.Sqrt(airGamma * pressure / density), true
}
