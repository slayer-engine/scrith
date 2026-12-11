package moonlight

import (
	"github.com/janearc/celestial/measure"
	airsky "github.com/slayer-engine/scrith/elements/air/sky"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/spectrum"
)

// Sky is a single-source atmospheric sky. Its implementation is in air/sky.
type Sky = airsky.Sky

// Skies adds the contributions of several atmospheric skies.
type Skies = airsky.Skies

// NewSky builds a single-source sky. Use air/sky.New in new callers.
func NewSky(height measure.Length, source maths.Vec, light Spectrum,
	exposure float64) (*Sky, error) {
	return airsky.New(height, source, spectrum.Spectrum(light), exposure)
}

// SkyFromBytes reads a sky serialized by Sky.Bytes.
func SkyFromBytes(raw []byte) (*Sky, error) { return airsky.FromBytes(raw) }
