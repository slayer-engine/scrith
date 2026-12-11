// Package optics propagates a monochromatic scalar field by its angular
// spectrum, with the longitudinal carrier factored out.
package optics

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/simulation/spectral"
)

// Config describes a periodic field grid and its physical length and
// wavelength, all in metres.
type Config struct {
	Shape            spectral.Shape
	WidthMetres      float64
	HeightMetres     float64
	WavelengthMetres float64
}

// Field is one immutable scalar field at a single wavelength.
type Field struct {
	config       Config
	plan         *spectral.Plan
	initial      []complex128
	spectrum     []complex128
	coefficients []modeCoefficient
	initialized  bool
}

type modeCoefficient struct {
	phaseRate  float64
	decayRate  float64
	evanescent bool
}

// New copies samples and prepares the field for propagation at its
// configured wavelength. Invalid units, grid, or samples return no field.
func New(config Config, samples []complex128) (*Field, error) {
	if !fieldFinite(config.WidthMetres) || config.WidthMetres <= 0 {
		return nil, fmt.Errorf("width must be finite and positive: %g",
			config.WidthMetres)
	}
	if !fieldFinite(config.HeightMetres) || config.HeightMetres <= 0 {
		return nil, fmt.Errorf("height must be finite and positive: %g",
			config.HeightMetres)
	}
	if !fieldFinite(config.WavelengthMetres) || config.WavelengthMetres <= 0 {
		return nil, fmt.Errorf("wavelength must be finite and positive: %g",
			config.WavelengthMetres)
	}

	// A finite positive wavelength gives a positive wavenumber, or
	// infinity when the wavelength is too small to invert.
	wavenumber := twoPi / config.WavelengthMetres
	if !fieldFinite(wavenumber) {
		return nil, fmt.Errorf("wavelength gives a non-finite wavenumber")
	}
	plan, err := spectral.NewPlan(config.Shape)
	if err != nil {
		return nil, fmt.Errorf("grid: %w", err)
	}
	if err := plan.Check(samples); err != nil {
		return nil, fmt.Errorf("initial field: %w", err)
	}
	spectrum := plan.Forward(samples)
	if err := plan.Check(spectrum); err != nil {
		return nil, fmt.Errorf("initial field spectrum overflows: %w", err)
	}

	widthFrequency := twoPi / config.WidthMetres
	heightFrequency := twoPi / config.HeightMetres
	if !fieldFinite(widthFrequency) || !fieldFinite(heightFrequency) {
		return nil, fmt.Errorf("grid periods give non-finite transverse wavenumbers")
	}
	coefficients := make([]modeCoefficient, len(spectrum))
	for y := range config.Shape.Height {
		ky := heightFrequency * float64(signedMode(y, config.Shape.Height))
		if !fieldFinite(ky) {
			return nil, fmt.Errorf("row %d has a non-finite transverse wavenumber", y)
		}
		for x := range config.Shape.Width {
			kx := widthFrequency * float64(signedMode(x, config.Shape.Width))
			transverse := math.Hypot(kx, ky)
			if !fieldFinite(kx) || !fieldFinite(transverse) {
				return nil, fmt.Errorf("mode (%d,%d) has a non-finite transverse wavenumber", x, y)
			}
			coefficients[y*config.Shape.Width+x] = modeCoefficientFor(transverse, wavenumber)
		}
	}

	return &Field{
		config: config, plan: plan,
		initial: append([]complex128(nil), samples...), spectrum: spectrum,
		coefficients: coefficients, initialized: true,
	}, nil
}

// At returns a new copy of the field propagated by a nonnegative distance in
// metres. A nil field, invalid distance, or mode that overflows is refused.
func (field *Field) At(distanceMetres float64) ([]complex128, error) {
	if field == nil || !field.initialized {
		return nil, fmt.Errorf("field is nil or uninitialized")
	}
	if !fieldFinite(distanceMetres) || distanceMetres < 0 {
		return nil, fmt.Errorf("distance must be finite and nonnegative: %g",
			distanceMetres)
	}
	if distanceMetres == 0 {
		return append([]complex128(nil), field.initial...), nil
	}

	factors, err := field.transfers(distanceMetres)
	if err != nil {
		return nil, err
	}
	values := append([]complex128(nil), field.spectrum...)
	for index, factor := range factors {
		values[index] *= factor
		if !fieldFiniteComplex(values[index]) {
			return nil, fmt.Errorf("mode %d overflowed during propagation", index)
		}
	}
	return field.plan.Inverse(values), nil
}

// transfers returns each mode's factor at a distance: the relative phase and,
// for an evanescent mode, its attenuation. The device plan uses the same
// factors, so the two cannot disagree on what is refused.
func (field *Field) transfers(distanceMetres float64) ([]complex128, error) {
	factors := make([]complex128, len(field.coefficients))
	for index, coefficient := range field.coefficients {
		transfer, err := phaseTransfer(coefficient.phaseRate, distanceMetres)
		if err != nil {
			return nil, fmt.Errorf("mode %d phase: %w", index, err)
		}
		if coefficient.evanescent {
			exponent := coefficient.decayRate * distanceMetres
			if !fieldFinite(exponent) {
				return nil, fmt.Errorf("mode %d attenuation exponent overflows", index)
			}
			transfer *= complex(math.Exp(-exponent), 0)
		}
		factors[index] = transfer
	}
	return factors, nil
}

// Intensity returns the squared magnitude of each sample. A non-finite input
// or an intensity that overflows is refused with no result.
func Intensity(samples []complex128) ([]float64, error) {
	result := make([]float64, len(samples))
	for index, sample := range samples {
		if !fieldFiniteComplex(sample) {
			return nil, fmt.Errorf("sample %d is not finite: %v", index, sample)
		}
		realPart, imaginaryPart := real(sample), imag(sample)
		realPower := realPart * realPart
		imaginaryPower := imaginaryPart * imaginaryPart
		if !fieldFinite(realPower) || !fieldFinite(imaginaryPower) {
			return nil, fmt.Errorf("sample %d intensity overflows", index)
		}
		power := realPower + imaginaryPower
		if !fieldFinite(power) {
			return nil, fmt.Errorf("sample %d intensity overflows", index)
		}
		result[index] = power
	}
	return result, nil
}

const twoPi = 2 * math.Pi

// modeCoefficientFor separates relative phase from evanescent attenuation.
// Both rates are bounded by the two finite wavenumbers, so neither can
// overflow.
func modeCoefficientFor(transverse, wavenumber float64) modeCoefficient {
	if transverse <= wavenumber {
		ratio := transverse / wavenumber
		root := math.Sqrt((1 - ratio) * (1 + ratio))
		// (kz-k) is written as the algebraically equivalent ratio to
		// avoid subtracting nearly equal wavenumbers at small angles.
		return modeCoefficient{phaseRate: -wavenumber * ratio * ratio / (1 + root)}
	}
	ratio := wavenumber / transverse
	root := math.Sqrt((1 - ratio) * (1 + ratio))
	return modeCoefficient{
		phaseRate: -wavenumber, decayRate: transverse * root, evanescent: true,
	}
}

// signedMode maps a Fourier bin to its signed periodic integer mode.
func signedMode(index, size int) int {
	if index > size/2 {
		return index - size
	}
	return index
}

// phaseTransfer checks the relative phase, then lets Sincos apply accurate
// large-argument reduction before either backend converts its factors.
func phaseTransfer(rate, distance float64) (complex128, error) {
	phase := rate * distance
	if !fieldFinite(phase) {
		return 0, fmt.Errorf("phase overflows float64")
	}
	sine, cosine := math.Sincos(phase)
	return complex(cosine, sine), nil
}

// fieldFinite excludes both infinities and NaN.
func fieldFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// fieldFiniteComplex requires both complex components to be finite.
func fieldFiniteComplex(value complex128) bool {
	return fieldFinite(real(value)) && fieldFinite(imag(value))
}
