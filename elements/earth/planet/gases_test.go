package planet

import (
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

// TestMethaneScattersAsMeasured
//
//	tests: Methane
//	behaviour: methane's cross-section is the published one and the measured
//	added: 2026-11-01
func TestMethaneScattersAsMeasured(t *testing.T) {
	section := Methane(nil).section
	for _, row := range []struct{ nm, worked, measured float64 }{
		{532, 11.34e-31, 11.3e-31}, {660, 4.693e-31, 4.68e-31},
	} {
		got := section(row.nm)
		if !near(got, row.worked, 5e-3) || !near(got, row.measured, 2e-2) {
			t.Errorf("%g nm: %g, worked %g, measured %g", row.nm, got,
				row.worked, row.measured)
		}
	}
}

// TestTheNobleIndicesAreTheFormula
//
//	tests: Neon, Krypton, Xenon
//	behaviour: neon's index is the database's formula at its numbers
//	added: 2026-11-01
func TestTheNobleIndicesAreTheFormula(t *testing.T) {
	want := 0.00128145/(184.661-4) + 0.0220486/(376.840-4)
	if got := neonIndex(500); !near(got, want, 1e-12) ||
		!near(got, 6.623e-5, 1e-3) {
		t.Errorf("neon at 500 nm: %g, want %g", got, want)
	}
	for name, index := range map[string]func(float64) float64{
		"krypton": kryptonIndex, "xenon": xenonIndex} {
		if !(index(450) > index(650)) {
			t.Errorf("%s bends blue less than red", name)
		}
	}
}

// TestHeavierGasesScatterMore
//
//	tests: Neon, Krypton, Xenon
//	behaviour: a heavier noble gas scatters more, by its index squared over neon's
//	added: 2026-11-01
func TestHeavierGasesScatterMore(t *testing.T) {
	neon, krypton, xenon := Neon(), Krypton(), Xenon()
	ratio := xenon.section(550) / neon.section(550)
	want := math.Pow(xenonIndex(550)/neonIndex(550), 2)
	if !near(ratio, want, 1e-3) {
		t.Errorf("xenon over neon %g, want %g", ratio, want)
	}
	if !(krypton.section(550) > neon.section(550)) {
		t.Error("krypton scatters less than neon")
	}
	for _, gas := range []Gas{neon, krypton, xenon, Methane(nil)} {
		blue := gas.section(450) / gas.section(650)
		if !(blue > 4 && blue < 5) {
			t.Errorf("%s blue over red %g", gas.name, blue)
		}
	}
}

// TestMethaneAbsorbsByItsTable
//
//	tests: MethaneAbsorbing
//	behaviour: each band takes the mean of its rows, none where there are none
//	added: 2026-11-01
func TestMethaneAbsorbsByItsTable(t *testing.T) {
	table := "Vacuum Air Methane albedo\n(nm) (nm) (1/km-am)\n" +
		"600.0 599.8 .2000 .1\n600.4 600.2 .4000 .1\n" +
		"900.0 899.8 18.0 .1\n"
	absorbing, err := MethaneAbsorbing(strings.NewReader(table))
	if err != nil {
		t.Fatal(err)
	}
	if got := absorbing(600.2); !near(got, 0.3/kilometreAmagat, 1e-12) {
		t.Errorf("600 nm: %g", got)
	}
	if got := absorbing(400); got != 0 {
		t.Errorf("400 nm, no rows: %g", got)
	}
	if !near(kilometreAmagat, 2.6868e28, 1e-4) {
		t.Errorf("a kilometre-amagat of %g", kilometreAmagat)
	}
	for _, wrong := range []string{"", "a b c d\n",
		"600.0 599.8 -1 .1\n"} {
		if _, err := MethaneAbsorbing(strings.NewReader(wrong)); err == nil {
			t.Errorf("%q taken", wrong)
		}
	}
}

// TestTheMethaneTableHasItsBands
//
//	tests: MethaneAbsorbing
//	behaviour: on the pinned table the 619 nm band absorbs far more than 640 nm
//	added: 2026-11-01
func TestTheMethaneTableHasItsBands(t *testing.T) {
	shelf := os.Getenv("SLAYER_SHELF")
	if shelf == "" {
		t.Skip("no shelf named in SLAYER_SHELF")
	}
	file, err := os.Open(filepath.Join(shelf,
		"karkoschka-1994-methane.txt"))
	if err != nil {
		t.Skip(err)
	}
	defer file.Close()
	absorbing, err := MethaneAbsorbing(file)
	if err != nil {
		t.Fatal(err)
	}
	band, window, deep := absorbing(619), absorbing(640), absorbing(889)
	if !(band > 3*window) || !(deep > 10*band) {
		t.Errorf("619 nm %g, 640 nm %g, 889 nm %g", band, window, deep)
	}
}

// TestTheCrossSectionIsEquationOne
//
//	tests: scatters
//	behaviour: the cross-section is the published equation 1, bit for bit
//	added: 2026-11-01
func TestTheCrossSectionIsEquationOne(t *testing.T) {
	section := scatters(func(float64) float64 { return 3e-4 }, 2.5e25,
		1.05)
	lorentz := (1.0003*1.0003 - 1) / (1.0003*1.0003 + 2)
	want := 24 * math.Pi * math.Pi * math.Pi / (2.5e25 * 2.5e25 *
		math.Pow(500e-9, 4)) * lorentz * lorentz * 1.05
	if got := section(500); !near(got, want, 1e-12) {
		t.Errorf("%g, want %g", got, want)
	}
}

// TestTheStandardNumberIsLoschmidts
//
//	tests: package
//	behaviour: the standard number is loschmidt's, 2.686780e25 a cubic metre
//	added: 2026-11-01
func TestTheStandardNumberIsLoschmidts(t *testing.T) {
	if !near(standard, 2.6867801e25, 1e-7) {
		t.Errorf("%g", standard)
	}
}

// TestKryptonAndXenonAreTheirFormulas
//
//	tests: Krypton, Xenon
//	behaviour: krypton's and xenon's indices are the database's formulas
//	added: 2026-11-01
func TestKryptonAndXenonAreTheirFormulas(t *testing.T) {
	krypton := 0.00253637/(65.4742-4) + 0.00273649/(73.698-4) +
		0.0620802/(181.08-4)
	xenon := 0.00322869/(46.301-4) + 0.00355393/(59.578-4) +
		0.0606764/(112.74-4)
	if got := kryptonIndex(500); !near(got, krypton, 1e-12) {
		t.Errorf("krypton %g, want %g", got, krypton)
	}
	if got := xenonIndex(500); !near(got, xenon, 1e-12) {
		t.Errorf("xenon %g, want %g", got, xenon)
	}
	if got := Krypton().section(500); !near(got,
		scatters(kryptonIndex, standard, 1)(500), 1e-12) {
		t.Errorf("krypton's section %g", got)
	}
}

// TestTheMolarMasses
//
//	tests: Neon, Krypton, Xenon, Methane
//	behaviour: the molar masses are iupac's standard weights, kilograms a mole
//	added: 2026-11-01
func TestTheMolarMasses(t *testing.T) {
	for _, row := range []struct {
		gas  Gas
		want float64
	}{{Neon(), 0.0201797}, {Krypton(), 0.083798}, {Xenon(), 0.131293},
		{Methane(nil), 0.016043}} {
		if row.gas.molar != row.want {
			t.Errorf("%s: %g", row.gas.name, row.gas.molar)
		}
	}
}

// TestABandsEdgesAndItsColumn
//
//	tests: MethaneAbsorbing
//	behaviour: a band spans a forty-eighth octave each side, by vacuum wavelength
//	added: 2026-11-01
func TestABandsEdgesAndItsColumn(t *testing.T) {
	middle := 600.0
	low, high := middle/math.Pow(2, 1.0/48), middle*math.Pow(2, 1.0/48)
	table := tableRow(low, 1, 1) + tableRow(high, 1, 9) +
		tableRow(high-0.01, high+5, 3)
	absorbing, err := MethaneAbsorbing(strings.NewReader(table))
	if err != nil {
		t.Fatal(err)
	}
	if got := absorbing(middle) * kilometreAmagat; !near(got, 2, 1e-12) {
		t.Errorf("the band's mean %g, want 2", got)
	}
	_, err = MethaneAbsorbing(strings.NewReader("612.4 612.2 -3 .1\n"))
	if err == nil || !strings.Contains(err.Error(), "612.4") ||
		!strings.Contains(err.Error(), "-3") {
		t.Errorf("a bad row said as %v", err)
	}
	broken := io.MultiReader(strings.NewReader("600.0 599.8 .2 .1\n"),
		iotest.ErrReader(io.ErrUnexpectedEOF))
	if _, err := MethaneAbsorbing(broken); err == nil {
		t.Error("a table that failed partway was taken")
	}
}

// tableRow is a table row: a vacuum wavelength, an air one and a coefficient,
// each written so it reads back bit for bit.
func tableRow(vacuum, air, coefficient float64) string {
	return fmt.Sprintf("%v %v %v .1\n", vacuum, air, coefficient)
}
