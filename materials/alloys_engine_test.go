package materials

import (
	"math"
	"testing"
)

// TestEngineAlloysCarryCompositionDensityAndOptics
//
//	tests: ByName
//	behaviour: every engine alloy resolves with positive density and red/green/blue optics
//	added: 2026-12-19
func TestEngineAlloysCarryCompositionDensityAndOptics(t *testing.T) {
	want := map[string]float64{
		"grey-cast-iron": 7.15,
		"steel-4340":     7.85,
		"stainless-304":  7.93,
		"aluminium-6061": 2.70,
		"aluminium-a356": 2.68,
		"brass-c36000":   8.49,
		"inconel-718":    8.19,
	}
	for name, density := range want {
		got, err := ByName(name)
		if err != nil {
			t.Fatalf("ByName(%q): %v", name, err)
		}
		if d := got.Density(); math.Abs(d-density) > 1e-6 {
			t.Errorf("%s density = %v, want %v", name, d, density)
		}
		opt := got.Optics()
		for _, band := range []Band{Red, Green, Blue} {
			if !opt.Has(band) {
				t.Errorf("%s missing %s band", name, band)
			}
		}
	}
}

// TestEngineAlloysRefuseUnknownOrBadComposition
//
//	tests: ByName, NewFormula
//	behaviour: unknown alloy names and zero-mass element shares are refused
//	anti-test of: TestEngineAlloysCarryCompositionDensityAndOptics
//	added: 2026-12-19
func TestEngineAlloysRefuseUnknownOrBadComposition(t *testing.T) {
	if _, err := ByName("unobtainium-999"); err == nil {
		t.Fatal("accepted unknown alloy name")
	}
	if _, err := NewFormula(map[string]float64{"Fe": 0}); err == nil {
		t.Fatal("accepted zero element share")
	}
}
