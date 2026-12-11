package skylight

import "math"

// henyeyCosine is the cosine of the turn particles of asymmetry lean
// give a photon, from a uniform draw from nought to one, by the usual
// inversion of the Henyey-Greenstein distribution: one plus lean
// squared, less the square of (1 - lean^2)/(1 - lean + 2 lean u), over
// twice lean. Under the faintest lean, the turn is alike every way.
func henyeyCosine(lean, draw float64) float64 {
	if math.Abs(lean) < faintestLean {
		return two*draw - one
	}
	square := lean * lean
	part := (one - square) / (one - lean + two*lean*draw)
	return (one + square - part*part) / (two * lean)
}
