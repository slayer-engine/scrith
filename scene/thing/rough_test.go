package thing

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// roughNear is how near a gloss read back must come to the one asked:
// picked, far under a tenth of a gloss unit.
const roughNear = 1e-9

// TestRoughSurfaceReadsItsGloss
//
//	tests: GlossRoughness, Material.Mirrors
//	behaviour: a surface of 2.85 gloss units reads back, mirroring more aslant
//	added: 2026-12-03
//
// TestRoughSurfaceReadsItsGloss makes the surface 2.85 gloss units asks
// for and reads it back on the meter: its mirror at 60 degrees over the
// black glass's. It mirrors more at a glancing look than face on, by more
// than Schlick alone.
func TestRoughSurfaceReadsItsGloss(t *testing.T) {
	roughness, err := GlossRoughness(2.85, 1.5)
	if err != nil {
		t.Fatal(err)
	}
	rough := &Material{Gloss: 1, Index: 1.5, Bumps: roughness}
	read := rough.Mirrors(glossCosine) /
		maths.Fresnel(glossCosine, glossStandard) * glossFull
	if math.Abs(read-2.85) > roughNear {
		t.Fatalf("roughness %v reads %v gloss units, not 2.85", roughness, read)
	}
	smooth := &Material{Gloss: 1, Index: 1.5}
	glancing := rough.Mirrors(0.1) / smooth.Mirrors(0.1)
	facing := rough.Mirrors(1) / smooth.Mirrors(1)
	if !(glancing > facing) {
		t.Fatalf("rough keeps %v of the mirror glancing and %v face on",
			glancing, facing)
	}
}

// TestASmoothSurfaceIsSchlicksMirrorAndNoGlossIsGivenARoughness
//
//	tests: GlossRoughness, Material.Mirrors
//	behaviour: nought roughness is Schlick's mirror; bad gloss is refused
//	anti-test of: TestRoughSurfaceReadsItsGloss
//	added: 2026-12-10
//
// Nought roughness is Schlick's mirror as before, 0.04 face on for glass,
// and no rough surface reads no gloss, a gloss below nought, or more than
// its index can mirror when smooth.
func TestASmoothSurfaceIsSchlicksMirrorAndNoGlossIsGivenARoughness(
	t *testing.T) {
	smooth := &Material{Gloss: 1, Index: 1.5}
	if got := smooth.Mirrors(1); math.Abs(got-0.04) > roughNear {
		t.Fatalf("a smooth glass mirrors %v face on, not Schlick's 0.04", got)
	}
	for _, units := range []float64{0, -1, 200} {
		if _, err := GlossRoughness(units, 1.5); err == nil {
			t.Errorf("%v gloss units was given a roughness", units)
		}
	}
}

// TestRoughnessNamesCalibrationAndMaterialEvidence
//
//	tests: RoughnessSource
//	behaviour: rough materials carry their calibration and evidence source
//	added: 2026-12-03
func TestRoughnessNamesCalibrationAndMaterialEvidence(t *testing.T) {
	source := RoughnessSource()
	for _, attribution := range []string{"Davies", "Bennett", "ISO 2813"} {
		if !strings.Contains(source, attribution) {
			t.Errorf("roughness source %q lacks %q", source, attribution)
		}
	}
}

// TestRoughnessNamesNoTheoryItDoesNotUse
//
//	tests: RoughnessSource
//	behaviour: the roughness source credits no theory it does not use
//	anti-test of: TestRoughnessNamesCalibrationAndMaterialEvidence
//	added: 2026-12-10
//
// The roughness is Davies's, read by the ISO meter; a source that
// credited Beckmann or Torrance would be naming a theory it is not
// worked from.
func TestRoughnessNamesNoTheoryItDoesNotUse(t *testing.T) {
	source := RoughnessSource()
	for _, other := range []string{"Beckmann", "Torrance"} {
		if strings.Contains(source, other) {
			t.Errorf("roughness source %q names %q", source, other)
		}
	}
}
