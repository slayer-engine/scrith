// Package moonlight computes full-moon illumination at Earth, including
// attenuation along its path through the atmosphere.
//
// The Sun is a black body at its measured temperature and angular size.
//
// At opposition, lunar geometric albedo gives reflected brightness relative to
// a white disc of the same apparent size. Irradiance above the atmosphere is
// solar irradiance times albedo times the squared lunar radius-to-distance
// ratio: about 3.3 mW/m^2 using 1361 W/m^2, 0.12, and 1737.4/384400.
//
// Wavelength samples follow the CIE 1931 observer's 1 nm table, so the result
// covers the wavelengths available to that observer and film models using it.
package moonlight

import (
	"math"

	"github.com/janearc/celestial/atmosphere"
	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/spectrum"
)

// A Spectrum is light arriving, in watts a square metre a nanometre, at
// each whole nanometre the observer has a row for.
type Spectrum map[int]float64

// co2 is the air's carbon dioxide in parts a million: picked round, at
// about mauna loa's measured yearly mean of 2023 and 2024 (noaa gml).
// rayleigh scattering barely moves with it.
const co2 = 420

// nanometre is a nanometre in metres
const nanometre = 1e-9

// Sunlight returns the modeled solar spectrum at Earth.
// Use spectrum.Sunlight when lunar attenuation is not needed.
func Sunlight() Spectrum { return Spectrum(spectrum.Sunlight()) }

// Full is the full moon's light at the earth, above the air: the sun's,
// times the moon's geometric albedo, times its radius over its
// distance, squared.
func Full() Spectrum {
	moon := Moon()
	size := moon.Radius().Over(moon.Distance())
	return Sunlight().scaled(moon.geometricAlbedo() * size * size)
}

// Disc is the full moon's own radiance, its face's light toward the
// earth in watts a square metre a steradian a nanometre.
//
// by geometric albedo's definition it is the albedo times the radiance
// of a white disc sending all the sun's light back alike every way: the
// sun's light over pi.
func Disc() Spectrum {
	return Sunlight().scaled(Moon().geometricAlbedo() / math.Pi)
}

// scaled is the light times a share.
func (light Spectrum) scaled(share float64) Spectrum {
	out := make(Spectrum, len(light))
	for nm, power := range light {
		out[nm] = power * share
	}
	return out
}

// dryAir is the air light goes through: dry air with the carbon dioxide
// of co2, made once, since its one number is a constant the air accepts.
var dryAir = mustDryAir(co2)

// mustDryAir is dry air of so many parts a million of carbon dioxide. It
// panics on a number the air refuses, which the constant never is.
func mustDryAir(parts float64) *atmosphere.Composition {
	air, err := atmosphere.DryAir(parts)
	if err != nil {
		panic(err)
	}
	return air
}

// Through is light after the air along a straight way down to a height,
// from an altitude above the horizon: each wavelength kept by rayleigh's
// optical depth along the way, so a low moon is dimmer and redder.
func (light Spectrum) Through(height measure.Length,
	altitude measure.Angle) (Spectrum, error) {
	column, err := atmosphere.Along(height, altitude)
	if err != nil {
		return nil, err
	}
	out := make(Spectrum, len(light))
	for nm, power := range light {
		kept, err := dryAir.Through(*column,
			measure.Metres(float64(nm)*nanometre))
		if err != nil {
			return nil, err
		}
		out[nm] = power * *kept
	}
	return out, nil
}

// Total is the light's whole power, watts a square metre.
func (light Spectrum) Total() float64 { return spectrum.Spectrum(light).Total() }

// Picture converts the spectrum to linear RGB at the given exposure.
func (light Spectrum) Picture(exposure float64) maths.Light {
	return spectrum.Spectrum(light).Picture(exposure)
}

// Bytes encodes the wavelength and power pairs in wavelength order.
func (light Spectrum) Bytes() []byte { return spectrum.Spectrum(light).Bytes() }
