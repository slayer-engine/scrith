package flow

import (
	"math"
	"testing"
)

// TestMetalFlowCoefficientsHoldTheModesOfAValidConfig
//
//	tests: metalFlowCoefficients
//	behaviour: a retained mode holds its two wavenumbers, its decay and a one, and a cut mode zeros
//	added: 2026-12-10
func TestMetalFlowCoefficientsHoldTheModesOfAValidConfig(test *testing.T) {
	config := testConfig()
	got, err := metalFlowCoefficients(config)
	if err != nil || len(got) != 4*64 {
		test.Fatalf("got %d coefficients and %v, want 256 and none", len(got), err)
	}
	kx := 2 * math.Pi / config.WidthMetres
	square := kx * kx
	want := [4]float32{float32(kx), 0, float32(config.Viscosity * square), 1}
	// Mode (1, 0) is the second cell of the first row; mode 3 is cut.
	if [4]float32(got[4:8]) != want {
		test.Fatalf("mode (1, 0) holds %v, want %v", got[4:8], want)
	}
	if [4]float32(got[4*3:4*3+4]) != [4]float32{} {
		test.Fatalf("a cut mode holds %v, want zeros", got[4*3:4*3+4])
	}
}

// TestMetalFlowCoefficientsRefuseAWavenumberSquarePastTheHeadroom
//
//	tests: metalFlowCoefficients
//	behaviour: a wavenumber whose square is finite in float32 but leaves no room to add is refused
//	anti-test of: TestMetalFlowCoefficientsHoldTheModesOfAValidConfig
//	added: 2026-12-10
//
// A width of 1e-18 metres on four cells gives a wavenumber near 6e18, whose
// square, 4e37, is below the float32 limit and above a sixteenth of it.
func TestMetalFlowCoefficientsRefuseAWavenumberSquarePastTheHeadroom(test *testing.T) {
	config := testConfig()
	config.Shape.Width, config.Shape.Height = 4, 4
	config.WidthMetres, config.Viscosity = 1e-18, 0
	got, err := metalFlowCoefficients(config)
	if err == nil || got != nil {
		test.Fatalf("got (%d coefficients, %v), want an error", len(got), err)
	}
}
