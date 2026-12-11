// These tests are in package materials_test, not materials, because they
// read scene/thing's metals to compare against, and an in-package test
// importing thing would cycle once thing imports materials.
package materials_test

import (
	"testing"

	"github.com/slayer-engine/scrith/materials"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestTheMetalsMatchWhatThingHas
//
//	tests: ByName, Optics.At
//	behaviour: gold, silver, aluminium and titanium carry the n and k of the things library's, band for band
//	added: 2026-11-14
//
// The two must carry the same numbers, exactly, until thing reads them from
// here.
func TestTheMetalsMatchWhatThingHas(t *testing.T) {
	for _, each := range []struct {
		name  string
		metal *thing.Metal
	}{
		{"gold", thing.Gold()},
		{"silver", thing.Silver()},
		{"aluminium", thing.Aluminium()},
		{"titanium", thing.Titanium()},
	} {
		made, err := materials.ByName(each.name)
		if err != nil {
			t.Fatalf("%s: %v", each.name, err)
		}
		for band, colour := range map[materials.Band]int{
			materials.Red: 0, materials.Green: 1, materials.Blue: 2,
		} {
			read := made.Optics().At(band)
			if read.N() != each.metal.N[colour] {
				t.Errorf("%s %s: n %v, thing has %v",
					each.name, band, read.N(), each.metal.N[colour])
			}
			if read.K() != each.metal.K[colour] {
				t.Errorf("%s %s: k %v, thing has %v",
					each.name, band, read.K(), each.metal.K[colour])
			}
		}
	}
}

// TestNoTwoMetalsCarryTheSameNumbers
//
//	tests: ByName, Optics.At
//	behaviour: gold, silver, aluminium and titanium each carry n and k that no other of them does
//	anti-test of: TestTheMetalsMatchWhatThingHas
//	added: 2026-12-10
//
// A lookup that gave one metal's page for every name would not pass.
func TestNoTwoMetalsCarryTheSameNumbers(t *testing.T) {
	seen := map[[6]float64]string{}
	for _, name := range []string{"gold", "silver", "aluminium", "titanium"} {
		made, err := materials.ByName(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var numbers [6]float64
		for index, band := range []materials.Band{materials.Red, materials.Green, materials.Blue} {
			read := made.Optics().At(band)
			numbers[index], numbers[index+3] = read.N(), read.K()
		}
		if other, twice := seen[numbers]; twice {
			t.Errorf("%s and %s carry the same numbers", name, other)
		}
		seen[numbers] = name
	}
}
