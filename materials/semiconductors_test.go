package materials

import (
	"math"
	"testing"
)

// TestGalliumArsenideMatchesThePublishedOptics
//
//	tests: ByName, NewFormula, Optics.At
//	behaviour: gallium arsenide weighs Ga plus As, and its n, k and row at each band are Aspnes's
//	added: 2026-11-18
func TestGalliumArsenideMatchesThePublishedOptics(t *testing.T) {
	made, err := ByName("gallium-arsenide")
	if err != nil {
		t.Fatal(err)
	}
	formula, err := NewFormula(map[string]float64{"Ga": 1, "As": 1})
	if err != nil || math.Abs(formula.Mass()-(69.723+74.921595)) > 1e-12 {
		t.Fatal("GaAs formula differs from CIAAW element weights", formula, err)
	}
	for band, wavelength := range map[Band]string{Red: "0.6199", Green: "0.5391", Blue: "0.4592"} {
		_, n, k, line := publishedRow(t, "main/GaAs/nk/Aspnes.yml", wavelength)
		got := made.Optics().At(band)
		if got.N() != n || got.K() != k || got.Where().Row() != line {
			t.Fatalf("%s differs from its source: n=%g k=%g", band, got.N(), got.K())
		}
	}
}

// TestGalliumArsenideReadsEachBandFromItsOwnRow
//
//	tests: ByName, Optics.At
//	behaviour: gallium arsenide's three bands are read from three wavelengths and three rows, not one
//	anti-test of: TestGalliumArsenideMatchesThePublishedOptics
//	added: 2026-12-10
func TestGalliumArsenideReadsEachBandFromItsOwnRow(t *testing.T) {
	made, err := ByName("gallium-arsenide")
	if err != nil {
		t.Fatal(err)
	}
	red, green, blue := made.Optics().At(Red), made.Optics().At(Green), made.Optics().At(Blue)
	if red.Wavelength() == green.Wavelength() || green.Wavelength() == blue.Wavelength() ||
		red.Where().Row() == green.Where().Row() || green.Where().Row() == blue.Where().Row() {
		t.Errorf("two bands read one row: %q %q %q", red.Where().Row(), green.Where().Row(), blue.Where().Row())
	}
}
