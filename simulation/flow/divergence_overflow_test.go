package flow

import (
	"math"
	"testing"
)

// TestNewRefusesADivergenceNormThatOverflows
//
//	tests: New
//	behaviour: a finite velocity of a tiny domain whose divergence norm passes a float64 is refused
//	anti-test of: TestNewProjectsToSolenoidalFieldAndPreservesMeans
//	added: 2026-12-10
//
// Its energy fits: 1e100 squared is 1e200. The wavenumbers are near 1e151,
// so the roundoff left in the divergence after projection, a part in 1e16
// of a product near 1e252, squares past the largest float64.
func TestNewRefusesADivergenceNormThatOverflows(test *testing.T) {
	config := testConfig()
	config.WidthMetres, config.HeightMetres = 1e-150, 1e-150
	config.Viscosity = 0
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for y := range 8 {
		for x := range 8 {
			phaseX, phaseY := 2*math.Pi*float64(x)/8, 2*math.Pi*float64(y)/8
			initial.X[y*8+x] = 1e100 * (math.Sin(phaseX)*math.Cos(phaseY) +
				0.75*math.Cos(phaseX+2*phaseY))
			initial.Y[y*8+x] = -1e100 * (math.Cos(phaseX)*math.Sin(phaseY) +
				0.5*math.Cos(2*phaseX+phaseY))
		}
	}
	got, err := New(config, initial)
	if err == nil || got != nil {
		test.Fatalf("New returned (%v, %v), want no flow and an error", got, err)
	}
}
