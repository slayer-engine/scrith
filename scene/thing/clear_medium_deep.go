package thing

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
)

// WithDeepLight is the medium sending back a share of the light that falls on
// it, spread as a matt surface spreads what it sends back: so much out of
// water too deep to see the floor of, and so much out of the same water where
// it is milky with bubbles. The medium returned is a copy.
//
// It is for a medium that takes light itself, since it is by the light a
// stretch of it takes that a tracer knows how much of the share is there. One
// that scatters its lamps' light by steps has this light already, and is
// refused.
func (medium *ClearMedium) WithDeepLight(back,
	milky maths.Light) (*ClearMedium, error) {
	if !medium.Defined() || medium.HasScattering() {
		return nil, fmt.Errorf("thing: deep light needs a defined clear " +
			"medium that does not scatter by steps")
	}
	for _, each := range [...]struct{ back, milky, takes float64 }{
		{back.R, milky.R, medium.extinction.R},
		{back.G, milky.G, medium.extinction.G},
		{back.B, milky.B, medium.extinction.B}} {
		if !share(each.back) || !share(each.milky) ||
			each.back > clearNone && each.takes == clearNone {
			return nil, fmt.Errorf("thing: clear medium %q sends back %v of "+
				"the light, and %v where it is milky, which must be from "+
				"none to all of it, and none out of the deep of a light it "+
				"takes none of", medium.name, back, milky)
		}
	}
	configured := *medium
	configured.back, configured.milky = back, milky
	return &configured, nil
}

// share is whether a number is a share of a light: from none of it to all.
func share(number float64) bool {
	return number >= clearNone && number <= clearWhole
}

// DeepLight is the share of the light falling on the medium that comes up out
// of it where it is deep. It is none for one that was not given any.
func (medium *ClearMedium) DeepLight() maths.Light {
	if medium == nil {
		return maths.Grey(clearNone)
	}
	return medium.back
}

// MilkyLight is the share of the light falling on the medium that bubbles in
// it turn back, where it is full of them. It is none for one not given any.
func (medium *ClearMedium) MilkyLight() maths.Light {
	if medium == nil {
		return maths.Grey(clearNone)
	}
	return medium.milky
}
