// Package rayleigh is the scattering of light by something much smaller
// than its wavelength: a molecule of gas.
//
// It holds the three things the engine asks of Rayleigh's law. The cross
// section of a molecule, from the refractive index of its gas, by
// Bodhaine and others 1999, equation 23. The phase function, three
// sixteenths of pi times one plus the cosine of the turn squared, and the
// same scaled to a mean of one over the sphere. And the cosine of the turn
// a photon takes, drawn from a uniform number by inverting that phase.
//
// The shaders cannot import this package; a test beside the kernel's
// source holds the number they are given to the one here.
//
// The molecule is isotropic: the depolarisation that makes the real
// phase a little flatter is not here.
package rayleigh

import "math"

// The parts of Rayleigh's cross section,
// sigma = 24 pi^3 / (lambda^4 N^2) ((n^2 - 1) / (n^2 + 2))^2 F.
const (
	crossScale    = 24   // defined: Rayleigh's 24 pi^3
	lorentzShift  = 2    // defined: the Lorentz-Lorenz n^2 + 2
	powerOfPi     = 3    // defined: Rayleigh's pi cubed
	powerOfLength = 4    // defined: Rayleigh's wavelength to the fourth
	nanometre     = 1e-9 // defined: a nanometre in metres
)

// CrossSection is a gas molecule's Rayleigh cross section at a wavelength
// in nanometres, square metres a molecule, from the gas's refractive index
// there, the number of molecules a cubic metre the index was measured at,
// and its King factor (which is one for an atom).
func CrossSection(nanometres, index, number, king float64) float64 {
	square := index * index
	lorentz := (square - 1) / (square + lorentzShift)
	metres := nanometres * nanometre
	return crossScale * math.Pow(math.Pi, powerOfPi) * lorentz * lorentz *
		king / (math.Pow(metres, powerOfLength) * number * number)
}

// Lobe is three over sixteen pi, the constant of Rayleigh's phase per
// steradian, which integrates to one over the sphere.
const Lobe = 3 / (16 * math.Pi)

// MeanScale is three quarters, the constant of Rayleigh's phase when it is
// scaled to a mean of one over the sphere: four pi times Lobe.
const MeanScale = 0.75

// Phase is how much of the scattered light goes at an angle whose cosine is
// cosine, per steradian.
func Phase(cosine float64) float64 {
	return Lobe * (1 + cosine*cosine)
}

// Mean is Rayleigh's phase scaled to a mean of one over the sphere: four pi
// times Phase.
func Mean(cosine float64) float64 {
	return MeanScale * (1 + cosine*cosine)
}

// SampleCosine is the cosine of the turn Rayleigh scattering gives a
// photon, from a uniform draw from nought to one, by inverting the
// phase's distribution exactly.
//
// The phase, three eighths of one and mu squared, sums from minus one to
// mu to (mu cubed + 3 mu + 4) over 8. Setting that to the draw u gives
// mu cubed + 3 mu + 4 - 8u = 0, a cubic with one real root.
//
// Cardano's formula: with zeta = 4u - 2, mu is the cube root of zeta +
// root(zeta^2 + 1) plus the cube root of zeta - root(zeta^2 + 1); their
// product is minus one, so mu is A - 1/A for the first, A. The sign is
// taken apart so that A is never the small difference of near equals.
func SampleCosine(draw float64) float64 {
	zeta := 4*draw - 2 // defined: the cubic's constant term, halved
	size := math.Abs(zeta)
	root := math.Cbrt(size + math.Sqrt(size*size+1))
	return math.Copysign(root-1/root, zeta)
}
