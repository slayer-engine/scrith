// Package spectrum samples light by wavelength and converts it to linear RGB.
package spectrum

import (
	"encoding/binary"
	"maps"
	"math"
	"slices"

	"github.com/janearc/celestial/bands"
	"github.com/janearc/celestial/length"
	"github.com/janearc/celestial/measure"
	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/observer"
	"github.com/slayer-engine/scrith/radiance"
)

// Spectrum is spectral light density indexed by whole nanometres.
type Spectrum map[int]float64

const (
	nanometre    = 1e-9
	float64Bytes = 8
)

// Sunlight is the sun's light at the earth's distance, above the air: a
// black body at the sun's temperature, from its luminosity and radius,
// seen as a disc of its radius an astronomical unit off, pi times its
// radiance times its radius over the distance, squared.
func Sunlight() Spectrum {
	sun := measure.Sun()
	heat := measure.SurfaceTemperature(sun.Luminosity(),
		measure.Sphere(sun.Radius()))
	size := sun.Radius().Over(measure.Metres(length.AU))
	disc := math.Pi * size * size
	lo, hi := swatch.Observed()
	light := make(Spectrum, hi-lo+1)
	for nm := lo; nm <= hi; nm++ {
		wavelength := measure.Metres(float64(nm) * nanometre)
		glow := radiance.Planck(heat, wavelength)
		light[nm] = glow.InWattsPerNanometre() * disc
	}
	return light
}

// Total is the light's whole power, watts a square metre.
func (light Spectrum) Total() float64 {
	sum := 0.0
	for _, power := range light {
		sum += power
	}
	return sum
}

// Picture is the light as the tracer's three channels at an exposure, what a
// watt a square metre is in the picture: srgb's reading of it, zero where a
// channel would fall below.
func (light Spectrum) Picture(exposure float64) maths.Light {
	lines := make(map[float64]float64, len(light))
	for nm, power := range light {
		lines[float64(nm)] = power * exposure
	}
	red, green, blue := srgb.Light(observer.Swatch(bands.Lines(lines)))
	return maths.RGB(math.Max(0, red), math.Max(0, green),
		math.Max(0, blue))
}

// Bytes is the spectrum as bytes, for a key: each nanometre it has, in
// order, and its light there, each as eight bytes, little-endian. Two
// spectra are the same bytes only where every number is the same.
func (light Spectrum) Bytes() []byte {
	waves := slices.Sorted(maps.Keys(light))
	made := make([]byte, 0, len(waves)*2*float64Bytes)
	for _, nm := range waves {
		made = binary.LittleEndian.AppendUint64(made, uint64(nm))
		made = binary.LittleEndian.AppendUint64(made,
			math.Float64bits(light[nm]))
	}
	return made
}
