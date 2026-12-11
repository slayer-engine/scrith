package tissue

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// agree reports whether two light values agree to a small tolerance.
func agree(first, second maths.Light) bool {
	return math.Abs(first.R-second.R) < 1e-9 && math.Abs(first.G-second.G) < 1e-9 &&
		math.Abs(first.B-second.B) < 1e-9
}

// TestSolveSlabKeepsAndSplitsDiffuseFlux
//
//	tests: SolveSlab, SolveScaledSlab
//	behaviour: an empty stack transmits all, a scatterer's flux sums to one, two layers match a double
//	added: 2026-12-10
//
// A scattering layer keeps reflection plus transmission at one, and two
// layers match one of double thickness.
func TestSolveSlabKeepsAndSplitsDiffuseFlux(t *testing.T) {
	empty, err := SolveSlab(nil)
	if err != nil || empty.Transmittance != maths.Grey(1) || empty.FrontReflectance != (maths.Light{}) {
		t.Fatalf("an empty stack gives %+v, %v", empty, err)
	}
	milk := Layer{Thickness: .002, Backscatter: maths.Grey(300)}
	got, err := SolveSlab([]Layer{milk})
	if err != nil {
		t.Fatal(err)
	}
	if sum := got.FrontReflectance.R + got.Transmittance.R; math.Abs(sum-1) > 1e-9 || got.Transmittance.R <= 0 {
		t.Errorf("a clear scatterer gives reflect %v transmit %v", got.FrontReflectance.R, got.Transmittance.R)
	}
	pair, err := SolveSlab([]Layer{milk, milk})
	if err != nil {
		t.Fatal(err)
	}
	double := milk
	double.Thickness *= 2
	whole, _ := SolveSlab([]Layer{double})
	if !agree(pair.FrontReflectance, whole.FrontReflectance) || !agree(pair.Transmittance, whole.Transmittance) {
		t.Errorf("two layers give %+v, one of double thickness %+v", pair, whole)
	}
	scaled, _ := SolveScaledSlab([]Layer{milk}, 2)
	if !agree(scaled.Transmittance, whole.Transmittance) {
		t.Errorf("a scale of two gives %+v, want %+v", scaled, whole)
	}
}

// TestSolveSlabLosesLightToAbsorptionAndOpacity
//
//	tests: SolveSlab
//	behaviour: absorption takes flux out, a thick absorber transmits none, one behind a reflector adds nothing
//	anti-test of: TestSolveSlabKeepsAndSplitsDiffuseFlux
//	added: 2026-12-10
//
// An absorber behind a reflector matches the reflector's face.
func TestSolveSlabLosesLightToAbsorptionAndOpacity(t *testing.T) {
	tint := Layer{Thickness: .001, Absorption: maths.RGB(200, 0, 0), Backscatter: maths.Grey(100)}
	got, err := SolveSlab([]Layer{tint})
	if err != nil {
		t.Fatal(err)
	}
	if !(got.Transmittance.R < got.Transmittance.G) || got.FrontReflectance.R+got.Transmittance.R >= 1 {
		t.Errorf("an absorbing band keeps its flux: %+v", got)
	}
	opaque := Layer{Thickness: 10, Absorption: maths.Grey(1000), Backscatter: maths.Grey(100)}
	shut, err := SolveSlab([]Layer{tint, opaque, tint})
	if err != nil || shut.Transmittance.R != 0 || shut.FrontReflectance.R <= 0 {
		t.Errorf("a thick absorber behind a layer gives %+v, %v", shut, err)
	}
}

// TestSolveSlabRefusesLayersThatCannotBeSolved
//
//	tests: SolveSlab, SolveScaledSlab
//	behaviour: a negative or NaN scale, thickness or coefficient, and a thickness that overflows, are refused
//	anti-test of: TestSolveSlabKeepsAndSplitsDiffuseFlux
//	added: 2026-12-10
func TestSolveSlabRefusesLayersThatCannotBeSolved(t *testing.T) {
	good := Layer{Thickness: .001, Absorption: maths.Grey(10), Backscatter: maths.Grey(10)}
	if _, err := SolveScaledSlab([]Layer{good}, -1); err == nil {
		t.Error("a negative scale was solved")
	}
	if _, err := SolveScaledSlab([]Layer{good}, math.NaN()); err == nil {
		t.Error("a NaN scale was solved")
	}
	thick := Layer{Thickness: 1e200}
	if _, err := SolveScaledSlab([]Layer{thick}, 1e200); err == nil {
		t.Error("a thickness that overflows when scaled was solved")
	}
	deep := Layer{Thickness: 1e200, Absorption: maths.Grey(1e200)}
	if _, err := SolveSlab([]Layer{deep}); err == nil {
		t.Error("an optical depth that overflows was solved")
	}
	for name, spoil := range map[string]func(*Layer){
		"thickness":   func(l *Layer) { l.Thickness = -1 },
		"absorption":  func(l *Layer) { l.Absorption.G = math.NaN() },
		"backscatter": func(l *Layer) { l.Backscatter.B = -1 },
	} {
		layer := good
		spoil(&layer)
		if _, err := SolveSlab([]Layer{good, layer}); err == nil {
			t.Errorf("a layer with bad %s was solved", name)
		}
	}
}
