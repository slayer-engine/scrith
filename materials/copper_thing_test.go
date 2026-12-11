package materials_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/materials"
	"github.com/slayer-engine/scrith/scene/thing"
)

// copperFaceOn is what copper mirrors face on, of red, green and blue,
// worked with awk from its three rows by ((n-1)^2+k^2)/((n+1)^2+k^2).
var copperFaceOn = [3]float64{0.8997, 0.6195, 0.5547}

// copperRounding is how near the tracer's shares must come to the
// worked ones: the four places they were worked to.
const copperRounding = .00005

// TestCopperIsThingsCopper
//
//	tests: ByName, thing.Copper, thing.Material
//	behaviour: the package's copper has the things library's n and k, mirroring 0.8997, 0.6195, 0.5547
//	added: 2026-12-02
//
// Polished copper mirrors face on what Fresnel's equations give for the
// numbers: most of red, least of blue.
func TestCopperIsThingsCopper(t *testing.T) {
	made, err := materials.ByName("copper")
	if err != nil {
		t.Fatal(err)
	}
	copper := thing.Copper()
	for band, colour := range map[materials.Band]int{
		materials.Red: 0, materials.Green: 1, materials.Blue: 2,
	} {
		read := made.Optics().At(band)
		if read.N() != copper.N[colour] || read.K() != copper.K[colour] {
			t.Errorf("copper %s: thing has %v %v, materials %v %v", band,
				copper.N[colour], copper.K[colour], read.N(), read.K())
		}
	}
	got := (&thing.Material{Gloss: 1, Metal: copper}).Reflects(1)
	for colour, share := range [3]float64{got.R, got.G, got.B} {
		if math.Abs(share-copperFaceOn[colour]) > copperRounding {
			t.Errorf("copper mirrors %v face on, want %v", got,
				copperFaceOn)
		}
	}
}

// TestCopperIsNotGold
//
//	tests: thing.Copper, thing.Gold
//	behaviour: the things library's copper is not gold's numbers, nor the package's copper gold's red n
//	anti-test of: TestCopperIsThingsCopper
//	added: 2026-12-10
func TestCopperIsNotGold(t *testing.T) {
	if *thing.Copper() == *thing.Gold() {
		t.Error("copper carries gold's numbers")
	}
	copper, err := materials.ByName("copper")
	if err != nil {
		t.Fatal(err)
	}
	gold, err := materials.ByName("gold")
	if err != nil {
		t.Fatal(err)
	}
	if copper.Optics().At(materials.Red).N() == gold.Optics().At(materials.Red).N() {
		t.Error("copper reads gold's red n")
	}
}

// TestCopperReadsEachBandFromItsOwnRow
//
//	tests: ByName, Optics.At
//	behaviour: copper's red, green and blue readings are of three wavelengths and three rows, not one
//	anti-test of: TestCopperMatchesItsPublishedRows
//	added: 2026-12-10
func TestCopperReadsEachBandFromItsOwnRow(t *testing.T) {
	made, err := materials.ByName("copper")
	if err != nil {
		t.Fatal(err)
	}
	red, green, blue := made.Optics().At(materials.Red), made.Optics().At(materials.Green), made.Optics().At(materials.Blue)
	if red.Wavelength() == green.Wavelength() || green.Wavelength() == blue.Wavelength() ||
		red.Where().Row() == green.Where().Row() || green.Where().Row() == blue.Where().Row() {
		t.Errorf("two bands of copper read one row: %q %q %q", red.Where().Row(), green.Where().Row(), blue.Where().Row())
	}
}
