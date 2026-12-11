package materials

import (
	"math"
	"testing"
)

// somewhere is a source read from somewhere, for the tests
func somewhere(t *testing.T) Source {
	t.Helper()
	where, err := newSource("a release", "a material", "a paper", "a row")
	if err != nil {
		t.Fatal(err)
	}
	return where
}

// TestASourceKeepsItsFourParts
//
//	tests: newSource
//	behaviour: a source of a release, a material, a paper and a row answers each of them and is not estimated
//	added: 2026-12-10
func TestASourceKeepsItsFourParts(t *testing.T) {
	where := somewhere(t)
	if where.Release() != "a release" || where.Material() != "a material" ||
		where.Paper() != "a paper" || where.Row() != "a row" || where.Estimated() {
		t.Errorf("the source says %q %q %q %q", where.Release(), where.Material(), where.Paper(), where.Row())
	}
}

// TestASourceRefusesANamelessPart
//
//	tests: newSource
//	behaviour: a source with no release, no material, no paper or no row is refused
//	anti-test of: TestASourceKeepsItsFourParts
//	added: 2026-11-14
func TestASourceRefusesANamelessPart(t *testing.T) {
	refused := map[string][4]string{
		"no release":  {"", "gold", "a paper", "a row"},
		"no material": {"a release", "", "a paper", "a row"},
		"no paper":    {"a release", "gold", "", "a row"},
		"no row":      {"a release", "gold", "a paper", ""},
	}
	for name, parts := range refused {
		if _, err := newSource(parts[0], parts[1], parts[2], parts[3]); err == nil {
			t.Errorf("%s: a source was made", name)
		}
	}
}

// TestAReadingKeepsItsWavelengthIndexAndExtinction
//
//	tests: newReading
//	behaviour: a reading answers its wavelength, index, extinction and source, and an extinction of nought is taken
//	added: 2026-12-10
func TestAReadingKeepsItsWavelengthIndexAndExtinction(t *testing.T) {
	where := somewhere(t)
	read, err := newReading(616.8, 0.21, 3.272, where)
	if err != nil {
		t.Fatal(err)
	}
	if read.Wavelength() != 616.8 || read.N() != 0.21 || read.K() != 3.272 || read.Where() != where {
		t.Errorf("the reading says %v %v %v", read.Wavelength(), read.N(), read.K())
	}
	// a k of nought is a clear material, and is not refused
	if _, err := newReading(617, 1, 0, where); err != nil {
		t.Errorf("a reading of k nought was refused: %v", err)
	}
}

// TestAReadingRefusesNonsenseOptics
//
//	tests: newReading
//	behaviour: a reading with a wavelength, index or extinction that cannot be, or read nowhere, is refused
//	anti-test of: TestAReadingKeepsItsWavelengthIndexAndExtinction
//	added: 2026-11-14
func TestAReadingRefusesNonsenseOptics(t *testing.T) {
	where := somewhere(t)
	refused := map[string][3]float64{
		"a wavelength of nought":    {0, 1, 1},
		"a wavelength below nought": {-617, 1, 1},
		"a wavelength of NaN":       {math.NaN(), 1, 1},
		"a wavelength past numbers": {math.Inf(1), 1, 1},
		"an n below nought":         {617, -0.1, 1},
		"an n of NaN":               {617, math.NaN(), 1},
		"a k below nought":          {617, 1, -1},
		"a k of NaN":                {617, 1, math.NaN()},
		"a k past numbers":          {617, 1, math.Inf(1)},
	}
	for name, bad := range refused {
		if _, err := newReading(bad[0], bad[1], bad[2], where); err == nil {
			t.Errorf("%s: a reading was made", name)
		}
	}
	if _, err := newReading(617, 1, 1, Source{}); err == nil {
		t.Error("a reading read nowhere was made")
	}
}

// TestOpticsKeepTheBandsTheyWereGiven
//
//	tests: newOptics, Optics.Has, Optics.At
//	behaviour: optics of a red reading have red and answer a reading never made for green
//	added: 2026-12-10
func TestOpticsKeepTheBandsTheyWereGiven(t *testing.T) {
	read, err := newReading(616.8, 0.21, 3.272, somewhere(t))
	if err != nil {
		t.Fatal(err)
	}
	sight, err := newOptics(map[Band]Reading{Red: read})
	if err != nil {
		t.Fatal(err)
	}
	if sight.Has(Green) {
		t.Error("the optics say they have a green reading")
	}
	if green := sight.At(Green); green.wavelength != 0 || green.N() != 0 || green.K() != 0 {
		t.Errorf("a green reading never made answers %v", green)
	}
}

// TestOpticsRefuseNoBandsAndAReadingNeverMade
//
//	tests: newOptics
//	behaviour: optics with no bands, or a reading that was never made, are refused
//	anti-test of: TestOpticsKeepTheBandsTheyWereGiven
//	added: 2026-11-14
func TestOpticsRefuseNoBandsAndAReadingNeverMade(t *testing.T) {
	if _, err := newOptics(nil); err == nil {
		t.Error("optics of no bands were made")
	}
	if _, err := newOptics(map[Band]Reading{Red: {}}); err == nil {
		t.Error("optics of a reading never made were made")
	}
}

// ironOptics is an iron formula and red-only optics, for the tests of
// what an optical material takes.
func ironOptics(t *testing.T) (formula, Optics) {
	t.Helper()
	fe, err := NewFormula(map[string]float64{"Fe": 1})
	if err != nil {
		t.Fatal(err)
	}
	read, err := newReading(617, 2.67, 3.72, somewhere(t))
	if err != nil {
		t.Fatal(err)
	}
	sight, err := newOptics(map[Band]Reading{Red: read})
	if err != nil {
		t.Fatal(err)
	}
	return fe, sight
}

// TestAnOpticalMaterialKeepsItsNameFormulaAndOptics
//
//	tests: newOpticalMaterial
//	behaviour: an optical material of a name, a formula and optics answers its name and its red reading
//	added: 2026-12-10
func TestAnOpticalMaterialKeepsItsNameFormulaAndOptics(t *testing.T) {
	fe, sight := ironOptics(t)
	made, err := newOpticalMaterial("iron", fe, sight)
	if err != nil {
		t.Fatal(err)
	}
	if made.Name() != "iron" || !made.Optics().Has(Red) || made.Optics().At(Red).N() != 2.67 {
		t.Errorf("the material is %q with red n %v", made.Name(), made.Optics().At(Red).N())
	}
}

// TestAnOpticalMaterialRefusesNoNameNoFormulaNoOptics
//
//	tests: newOpticalMaterial
//	behaviour: an optical material with no name, no formula or no optics is refused
//	anti-test of: TestAnOpticalMaterialKeepsItsNameFormulaAndOptics
//	added: 2026-11-14
func TestAnOpticalMaterialRefusesNoNameNoFormulaNoOptics(t *testing.T) {
	fe, sight := ironOptics(t)
	if _, err := newOpticalMaterial("", fe, sight); err == nil {
		t.Error("an optical material with no name was made")
	}
	if _, err := newOpticalMaterial("iron", formula{}, sight); err == nil {
		t.Error("an optical material of no formula was made")
	}
	if _, err := newOpticalMaterial("iron", fe, Optics{}); err == nil {
		t.Error("an optical material of no optics was made")
	}
}

// TestAMaterialMadeOfADensityHasNoOptics
//
//	tests: NewMaterial, Material.Optics
//	behaviour: a material made of only a density has no optics to give, and a reading never made answers nought
//	anti-test of: TestASoundPageIsMadeWithEveryRowItHolds
//	added: 2026-11-14
func TestAMaterialMadeOfADensityHasNoOptics(t *testing.T) {
	made, err := NewMaterial("ice", water(t), 0.92)
	if err != nil {
		t.Fatal(err)
	}
	if made.Optics().Has(Red) {
		t.Error("ice made of a density alone says it has red optics")
	}
	if read := made.Optics().At(Red); read.N() != 0 || read.K() != 0 {
		t.Errorf("a reading never made answers %v", read)
	}
}

// TestAClearReadingAbsorbsNothing
//
//	tests: Reading.Absorption
//	behaviour: a reading of extinction nought absorbs nothing whatever its index, and one of one absorbs
//	anti-test of: TestAbsorptionIsFourPiKOverTheWavelength
//	added: 2026-12-10
func TestAClearReadingAbsorbsNothing(t *testing.T) {
	for _, n := range []float64{0.5, 1, 1.5, 4} {
		transparent, err := newReading(1000, n, 0, somewhere(t))
		if err != nil {
			t.Fatal(err)
		}
		if got := transparent.Absorption(); got != 0 {
			t.Errorf("n %v, k 0 absorbs %v a metre", n, got)
		}
	}
	dark, err := newReading(1000, 1.5, 1, somewhere(t))
	if err != nil {
		t.Fatal(err)
	}
	if !(dark.Absorption() > 0) {
		t.Error("k 1 absorbs nothing")
	}
}

// TestAbsorptionIsFourPiKOverTheWavelength
//
//	tests: Reading.Absorption
//	behaviour: absorption is four pi times the extinction over the wavelength, at k 1 and for every metal
//	added: 2026-11-14
func TestAbsorptionIsFourPiKOverTheWavelength(t *testing.T) {
	// k 1 at a thousand nanometres takes four pi of it a metre
	read, err := newReading(1000, 1.5, 1, somewhere(t))
	if err != nil {
		t.Fatal(err)
	}
	// the arithmetic runs on variables, as the method's does, so it is
	// the same roundings and not a constant folded once
	wavelength, k := 1000.0, 1.0
	want := 4 * math.Pi * k / (wavelength * 1e-9)
	if got := read.Absorption(); got != want {
		t.Errorf("k 1 at 1000 nm absorbs %v a metre, not %v", got, want)
	}
	// and every committed metal's reading takes just what its own
	// stored k and wavelength say, four pi k over the wavelength
	for _, name := range []string{"gold", "silver", "beryllium", "titanium"} {
		made, err := ByName(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, band := range []Band{Red, Green, Blue} {
			read := made.Optics().At(band)
			want := 4 * math.Pi * read.K() / (read.Wavelength() * 1e-9)
			if got := read.Absorption(); got != want {
				t.Errorf("%s %s: absorbs %v a metre, not %v",
					name, band, got, want)
			}
		}
	}
}
