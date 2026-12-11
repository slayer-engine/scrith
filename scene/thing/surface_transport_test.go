package thing

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/materials/tissue"
	"github.com/slayer-engine/scrith/maths"
)

// TestSubsurfaceKeepsAuthoredWidths
//
//	tests: Subsurface
//	behaviour: channel diffusion widths survive construction; zero share is off
//	added: 2026-12-03
func TestSubsurfaceKeepsAuthoredWidths(t *testing.T) {
	profile := SubsurfaceProfile{Radius: [3]float64{.01, .02, .03}, Share: .25}
	made, err := NewSubsurface(profile)
	if err != nil || !made.Enabled() || made.Profile() != profile {
		t.Fatalf("authored subsurface = %+v, %v", made.Profile(), err)
	}
	profile.Share = 0
	made, err = NewSubsurface(profile)
	if err != nil || made.Enabled() || made.Profile() != (SubsurfaceProfile{}) {
		t.Fatalf("disabled subsurface = %+v, %v", made.Profile(), err)
	}
}

// TestSubsurfaceRejectsInvalidProfiles
//
//	tests: Subsurface
//	behaviour: a share or width out of bounds is refused before the search
//	anti-test of: TestSubsurfaceKeepsAuthoredWidths
//	added: 2026-12-03
func TestSubsurfaceRejectsInvalidProfiles(t *testing.T) {
	for _, profile := range []SubsurfaceProfile{
		{Radius: [3]float64{1, 1, 1}, Share: 1.1},
		{Radius: [3]float64{1, 0, 1}, Share: .25},
		{Radius: [3]float64{1, 1, math.MaxFloat64}, Share: .25},
	} {
		if made, err := NewSubsurface(profile); made.Enabled() || err == nil {
			t.Errorf("accepted invalid subsurface %+v", profile)
		}
	}
}

// TestThinTissueScalesAnIndependentLayerStack
//
//	tests: ThinTissue
//	behaviour: a two-layer pure absorber passes Beer attenuation at half depth
//	added: 2026-12-03
func TestThinTissueScalesAnIndependentLayerStack(t *testing.T) {
	layers := []tissue.Layer{
		{Thickness: .125, Absorption: maths.RGB(2, 4, 6)},
		{Thickness: .375, Absorption: maths.RGB(2, 0, 2)},
	}
	made, err := NewThinTissue(layers, .25)
	if err != nil || !made.Enabled() || made.Share() != .25 || made.MaxThickness() != .5 {
		t.Fatalf("authored tissue: enabled %t, share %g, depth %g, error %v",
			made.Enabled(), made.Share(), made.MaxThickness(), err)
	}
	layers[0].Absorption = maths.Grey(0)
	through := made.Transmittance(.25)
	want := maths.RGB(math.Exp(-.5), math.Exp(-.25), math.Exp(-.75))
	const tolerance = 1e-15
	if !nearly(through.R, want.R, tolerance) ||
		!nearly(through.G, want.G, tolerance) ||
		!nearly(through.B, want.B, tolerance) {
		t.Errorf("half-depth tissue transmittance = %v, want %v", through, want)
	}
	for _, depth := range []float64{-1, 0, .51, math.NaN()} {
		if got := made.Transmittance(depth); got != (maths.Light{}) {
			t.Errorf("unsupported depth %g transmitted %v", depth, got)
		}
	}
}

// TestThinTissueRequiresARepresentableEnabledSlab
//
//	tests: ThinTissue
//	behaviour: a disabled response differs from a slab with a bad layer or depth
//	anti-test of: TestThinTissueScalesAnIndependentLayerStack
//	added: 2026-12-03
func TestThinTissueRequiresARepresentableEnabledSlab(t *testing.T) {
	invalidLayer := []tissue.Layer{{Thickness: -1}}
	made, err := NewThinTissue(invalidLayer, 0)
	if err != nil || made.Enabled() || made.Share() != 0 || made.MaxThickness() != 0 ||
		made.Transmittance(.1) != (maths.Light{}) {
		t.Fatalf("disabled tissue enabled transport or rejected unused layers: %v", err)
	}
	for _, check := range []struct {
		layers []tissue.Layer
		share  float64
	}{
		{nil, math.NaN()},
		{invalidLayer, .5},
		{nil, .5},
		{[]tissue.Layer{{Thickness: math.MaxFloat64}, {Thickness: math.MaxFloat64}}, .5},
	} {
		if made, err := NewThinTissue(check.layers, check.share); made.Enabled() || err == nil {
			t.Errorf("accepted invalid slab %+v at share %g", check.layers, check.share)
		}
	}
}
