package moonlight

import (
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
	"golang.org/x/image/tiff"
)

// halves writes a mosaic of a western half at one level and an
// eastern half at another, 16-bit, and says where.
func halves(t *testing.T, west, east uint16) string {
	t.Helper()
	picture := image.NewRGBA64(image.Rect(0, 0, 8, 4))
	for y := range 4 {
		for x := range 8 {
			level := west
			if x >= 4 {
				level = east
			}
			picture.SetRGBA64(x, y, color.RGBA64{level, level, level, 65535})
		}
	}
	path := filepath.Join(t.TempDir(), "moon.tif")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := tiff.Encode(file, picture, nil); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestNewFaceRefusesWhatIsNotAMosaic
//
//	tests: NewFace
//	behaviour: a missing file, a file that is not a tiff and a mosaic with no light are each refused
//	anti-test of: TestTheFaceIsTheMosaicsPatternAtTheMoonsGlow
//	added: 2026-12-10
func TestNewFaceRefusesWhatIsNotAMosaic(t *testing.T) {
	notTiff := filepath.Join(t.TempDir(), "moon.txt")
	if err := os.WriteFile(notTiff, []byte("not a picture"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{
		"missing":  filepath.Join(t.TempDir(), "none.tif"),
		"not tiff": notTiff,
		"dark":     halves(t, 0, 0),
	} {
		if _, err := NewFace(path, maths.V(0, 0, -1), maths.RGB(1, 1, 1)); err == nil {
			t.Errorf("%s: a mosaic was read", name)
		}
	}
}

// ratioEastOverWest is how much brighter a face's east is than its west.
func ratioEastOverWest(face *Face) float64 {
	return face.At(maths.V(1, 0, 0.2)).R / face.At(maths.V(-1, 0, 0.2)).R
}

// TestADarkMosaicIsReadAsLinearLight
//
//	tests: NewFace
//	behaviour: samples in srgb's dark end are scaled straight, not by the curve
//	anti-test of: TestABrightMosaicIsReadThroughTheCurve
//	added: 2026-12-10
func TestADarkMosaicIsReadAsLinearLight(t *testing.T) {
	dark, err := NewFace(halves(t, 1000, 2000), maths.V(0, 0, -1),
		maths.RGB(1, 1, 1))
	if err != nil {
		t.Fatal(err)
	}
	if ratio := ratioEastOverWest(dark); math.Abs(ratio-2) > 1e-4 {
		t.Errorf("dark end east over west %v, wanted 2", ratio)
	}
}

// TestABrightMosaicIsReadThroughTheCurve
//
//	tests: NewFace
//	behaviour: samples above srgb's dark end go through the curve, so twice the sample is over twice the light
//	anti-test of: TestADarkMosaicIsReadAsLinearLight
//	added: 2026-12-10
func TestABrightMosaicIsReadThroughTheCurve(t *testing.T) {
	bright, err := NewFace(halves(t, 16000, 32000), maths.V(0, 0, -1),
		maths.RGB(1, 1, 1))
	if err != nil {
		t.Fatal(err)
	}
	if ratio := ratioEastOverWest(bright); math.Abs(ratio-2) < 0.1 {
		t.Errorf("bright end east over west %v, the curve is not applied",
			ratio)
	}
}

// TestSpectrumBytesAreTheSpectrumsBytes
//
//	tests: Spectrum.Bytes
//	behaviour: the encoding differs when the power differs
//	anti-test of: TestEqualSpectraHaveEqualBytes
//	added: 2026-12-10
func TestSpectrumBytesAreTheSpectrumsBytes(t *testing.T) {
	full, disc := Full().Bytes(), Disc().Bytes()
	if len(full) == 0 || string(full) == string(disc) {
		t.Errorf("full %d bytes, disc %d, same %v", len(full), len(disc),
			string(full) == string(disc))
	}
}

// TestEqualSpectraHaveEqualBytes
//
//	tests: Spectrum.Bytes
//	behaviour: two spectra of the same power, made twice, encode the same
//	anti-test of: TestSpectrumBytesAreTheSpectrumsBytes
//	added: 2026-12-10
func TestEqualSpectraHaveEqualBytes(t *testing.T) {
	first, second := Full(), Full()
	if string(first.Bytes()) != string(second.Bytes()) {
		t.Error("the full moon encoded twice gave other bytes")
	}
}

// TestASkyReadFromBytesOfTheRightLength
//
//	tests: SkyFromBytes
//	behaviour: the bytes of a sky read back as a sky
//	anti-test of: TestSkiesFromTheWrappersRefuseWhatTheyAreGiven
//	added: 2026-12-10
func TestASkyReadFromBytesOfTheRightLength(t *testing.T) {
	raw := new(Sky).Bytes()
	read, err := SkyFromBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	if string(read.Bytes()) != string(raw) {
		t.Error("the sky read from bytes wrote other bytes")
	}
}

// TestSkiesFromTheWrappersRefuseWhatTheyAreGiven
//
//	tests: NewSky, SkyFromBytes
//	behaviour: a light with no way and bytes of no sky are refused
//	anti-test of: TestASkyReadFromBytesOfTheRightLength
//	added: 2026-12-10
func TestSkiesFromTheWrappersRefuseWhatTheyAreGiven(t *testing.T) {
	if _, err := NewSky(measure.Metres(1222), maths.V(0, 0, 0), Full(), 1e5); err == nil {
		t.Error("a sky was made for a light from nowhere")
	}
	if _, err := SkyFromBytes(nil); err == nil {
		t.Error("no bytes were read as a sky")
	}
}

// TestThroughRefusesWhatTheAirCannotAnswer
//
//	tests: Spectrum.Through
//	behaviour: a height under the ground, or a wave of no air's, is refused
//	anti-test of: TestALowMoonIsDimmerAndRedder
//	added: 2026-12-10
func TestThroughRefusesWhatTheAirCannotAnswer(t *testing.T) {
	if _, err := Full().Through(measure.Metres(-1), measure.Radians(1)); err == nil {
		t.Error("a height under the ground was answered")
	}
	if _, err := (Spectrum{1: 1}).Through(measure.Metres(1222), measure.Radians(1)); err == nil {
		t.Error("a wave of one nanometre was answered")
	}
}

// TestMustDryAirPanicsOnAnAirTheAirRefuses
//
//	tests: mustDryAir
//	behaviour: a carbon dioxide below nought or past a million parts panics
//	anti-test of: TestTheShippedCarbonDioxideMakesAir
//	added: 2026-12-10
func TestMustDryAirPanicsOnAnAirTheAirRefuses(t *testing.T) {
	for _, parts := range []float64{-1, 1e6 + 1, math.NaN()} {
		panicked := func() (got bool) {
			defer func() { got = recover() != nil }()
			mustDryAir(parts)
			return false
		}()
		if !panicked {
			t.Errorf("%g parts of carbon dioxide made air", parts)
		}
	}
}

// TestTheShippedCarbonDioxideMakesAir
//
//	tests: mustDryAir, package
//	behaviour: the shipped carbon dioxide makes air, so the panic never fires at start
//	anti-test of: TestMustDryAirPanicsOnAnAirTheAirRefuses
//	added: 2026-12-10
func TestTheShippedCarbonDioxideMakesAir(t *testing.T) {
	defer func() {
		if recover() != nil {
			t.Error("the shipped carbon dioxide panicked")
		}
	}()
	if dryAir == nil || mustDryAir(co2) == nil {
		t.Error("the shipped carbon dioxide made no air")
	}
}
