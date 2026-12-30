// This file is the two places arid asks another package for something that
// can fail, as interfaces, so a generated mock can make each call fail.

package arid

//go:generate sh mocks/generate.sh

import (
	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/scene/shape"
)

// shaper makes height fields as the shape package does. It is an
// interface so that a generated mock can make one of the package's calls
// fail, which for the inputs arid gives them they never do.
type shaper interface {
	// Field is shape.NewHeightField.
	Field(heights []float64, samples int, extent float64) (
		*shape.HeightField, error)
	// Smooth is the field's WithApproximateSmoothNormals.
	Smooth(field *shape.HeightField) (*shape.HeightField, error)
	// Spectral is the field's WithApproximateSpectralNormals.
	Spectral(field *shape.HeightField, slopeX, slopeZ []float64) (
		*shape.HeightField, error)
}

// shapeFields is the shaper that asks the shape package.
type shapeFields struct{}

// Field makes a height field of heights, samples a side over an extent.
func (shapeFields) Field(heights []float64, samples int, extent float64) (
	*shape.HeightField, error) {
	return shape.NewHeightField(heights, samples, extent)
}

// Smooth is the field with its slopes interpolated for shading.
func (shapeFields) Smooth(field *shape.HeightField) (*shape.HeightField,
	error) {
	return field.WithApproximateSmoothNormals()
}

// Spectral is the field shaded by the spectral slopes it is given.
func (shapeFields) Spectral(field *shape.HeightField, slopeX,
	slopeZ []float64) (*shape.HeightField, error) {
	return field.WithApproximateSpectralNormals(slopeX, slopeZ)
}

// seaSource is an oceantex sea as arid asks of it: its wave bands, its slope
// budget and its wind. It is an interface so that a generated mock can make
// the sea's calls fail.
type seaSource interface {
	// Cascades is oceantex.WaveCascades of the sea.
	Cascades(seconds float64, seed uint64) ([]oceantex.WaveCascade, error)
	// Budget is the sea's BudgetOf.
	Budget(resolved, nyquist float64) (oceantex.SlopeBudget, error)
	// Wind is the sea's wind, in metres a second.
	Wind() float64
}

// oceanSource is the seaSource that asks the oceantex sea it holds.
type oceanSource struct{ sea oceantex.Sea }

// Cascades is the sea's wave bands at a time, from a seed. A calm sea's are
// flat water, which a Sea makes the same of as of the bands WaveCascades would
// work out, so they are not worked out.
func (source oceanSource) Cascades(seconds float64, seed uint64) (
	[]oceantex.WaveCascade, error) {
	if source.sea.Calm() {
		return oceantex.CalmCascades(source.sea, seconds)
	}
	return oceantex.WaveCascades(source.sea, seconds, seed)
}

// Budget is the sea's slope budget for the slope its bands resolve and
// the wave number its finest band stops at.
func (source oceanSource) Budget(resolved, nyquist float64) (
	oceantex.SlopeBudget, error) {
	return source.sea.BudgetOf(resolved, nyquist)
}

// Wind is the sea's wind, in metres a second.
func (source oceanSource) Wind() float64 { return source.sea.Wind }
