package thing

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The tables the audit tests read, each row named in its name column.
const (
	auditLinesFile       = "testdata/audit-lines.csv"
	auditExcitationsFile = "testdata/audit-excitations.csv"
	auditCosinesFile     = "testdata/audit-cosines.csv"
)

// auditPick is a number the audit tests chose, by its name in numbers.yaml
// after the stem audit.
func auditPick(t *testing.T, name string) float64 {
	t.Helper()
	return picked(t, "audit-"+name)
}

// auditLines is the lines of the excited gas, each wavelength with its
// strength.
func auditLines(t *testing.T) map[float64]float64 {
	t.Helper()
	lines := map[float64]float64{}
	for _, row := range readSheet(t, auditLinesFile) {
		lines[cell(t, row, "wavelength")] = cell(t, row, "strength")
	}
	return lines
}

// auditExcitations is the excitation each of the two lines wants, by its
// wavelength.
func auditExcitations(t *testing.T) map[float64]float64 {
	t.Helper()
	excitations := map[float64]float64{}
	for _, row := range readSheet(t, auditExcitationsFile) {
		excitations[cell(t, row, "wavelength")] = cell(t, row, "excitation")
	}
	return excitations
}

// auditTieLines is a line of full strength at each wavelength that wants
// an excitation: two lines, so that a band midway between them is a tie.
func auditTieLines(t *testing.T) map[float64]float64 {
	t.Helper()
	lines := map[float64]float64{}
	for wavelength := range auditExcitations(t) {
		lines[wavelength] = unity
	}
	return lines
}

// TestExcitedGasIsTheSameEveryTime
//
//	tests: Excited.Emits, Excited.Excitation
//	behaviour: overlapping lines give one answer, ties the shorter line
//	added: 2026-11-01
//
// excited gas gives the same light every time it is asked: three lines
// that overlap at a band, asked two hundred times, give one answer, and
// a band as near two lines takes the shorter's excitation.
func TestExcitedGasIsTheSameEveryTime(t *testing.T) {
	gas := Excited{Lines: auditLines(t), Width: auditPick(t, "width"),
		Excitations: auditExcitations(t)}
	repeats := int(auditPick(t, "repeats"))
	band := maths.NewBand(auditPick(t, "band"))
	first := gas.Emits(band)
	for range repeats {
		got := gas.Emits(band)
		if math.Float64bits(got) != math.Float64bits(first) {
			t.Fatalf("the gas gave %v and then %v", first, got)
		}
	}
	tie := Excited{Lines: auditTieLines(t), Excitations: auditExcitations(t)}
	midway := maths.NewBand(auditPick(t, "midway"))
	shorter := readSheet(t, auditExcitationsFile).row(t,
		auditExcitationsFile, "shorter")
	want := cell(t, shorter, "excitation")
	for range repeats {
		if got := tie.Excitation(midway); got != want {
			t.Fatalf("midway between 500 and 502 the excitation is %v, "+
				"not 500's 2", got)
		}
	}
}

// auditExpectRefusal asks for the period of an orbit and holds it to be
// refused with a message that names the 292 years a Duration holds.
func auditExpectRefusal(t *testing.T, mass, radius float64) {
	t.Helper()
	defer auditRefusedWithYears(t, radius)
	Period(mass, radius)
}

// auditRefusedWithYears is deferred: it reads the refusal and holds it to
// name 292.
func auditRefusedWithYears(t *testing.T, radius float64) {
	t.Helper()
	got, _ := recover().(string)
	if !strings.Contains(got, "292") {
		t.Errorf("an orbit of %v m: %q", radius, got)
	}
}

// TestAnOrbitPastADurationIsRefused
//
//	tests: Period
//	behaviour: an orbit past 292 years or of endless radius is refused
//	added: 2026-11-01
//
// an orbit longer than a Duration holds, or of no number, is refused by
// name: worked by hand, Sedna at 506 au round the sun is some 11,400
// years, and would have been 292.
func TestAnOrbitPastADurationIsRefused(t *testing.T) {
	sun := auditPick(t, "sun-mass")
	astronomicalUnit := auditPick(t, "astronomical-unit")
	sedna := auditPick(t, "sedna-aphelion-au") * astronomicalUnit
	for _, radius := range []float64{sedna, math.Inf(unity)} {
		auditExpectRefusal(t, sun, radius)
	}
}

// TestNoSurfaceMirrorsMoreThanLands
//
//	tests: Material.Mirrors
//	behaviour: a gloss of two mirrors what a gloss of one does, at every look
//	added: 2026-11-01
//
// a surface mirrors no more than lands on it: a Gloss of two is a Gloss
// of one, face on and grazing.
func TestNoSurfaceMirrorsMoreThanLands(t *testing.T) {
	index := auditPick(t, "index")
	over := &Material{Gloss: auditPick(t, "over-gloss"), Index: index}
	whole := &Material{Gloss: unity, Index: index}
	for _, row := range readSheet(t, auditCosinesFile) {
		cosine := cell(t, row, "cosine")
		got, want := over.Mirrors(cosine), whole.Mirrors(cosine)
		if got != want || got > unity {
			t.Errorf("a gloss of two at %v mirrors %v, want %v",
				cosine, got, want)
		}
	}
}

// What the audit anti-tests use, each defined here.
const (
	auditFarBand   = 600   // defined: a band many widths from every line
	auditHalfGloss = 0.5   // defined: half of a surface is glossed
	auditSlack     = 1e-12 // defined: far above rounding, below any share
)

// TestExcitedGasAnswersByTheBandItIsAskedAt
//
//	tests: Excited.Emits
//	behaviour: a band among the lines is lit and a band far from them is dark
//	anti-test of: TestExcitedGasIsTheSameEveryTime
//	added: 2026-12-10
func TestExcitedGasAnswersByTheBandItIsAskedAt(t *testing.T) {
	gas := Excited{Lines: auditLines(t), Width: auditPick(t, "width"),
		Excitations: auditExcitations(t)}
	near := gas.Emits(maths.NewBand(auditPick(t, "band")))
	far := gas.Emits(maths.NewBand(auditFarBand))
	if !(near > far) || far != nought {
		t.Errorf("among the lines %v, far from them %v", near, far)
	}
}

// TestAnOrbitWithinADurationIsNotRefused
//
//	tests: Period
//	behaviour: the earth's orbit round the sun is a year and is not refused
//	anti-test of: TestAnOrbitPastADurationIsRefused
//	added: 2026-12-10
func TestAnOrbitWithinADurationIsNotRefused(t *testing.T) {
	sun := auditPick(t, "sun-mass")
	got, did := refusal(sun, auditPick(t, "astronomical-unit"))
	if did {
		t.Fatalf("one astronomical unit round the sun was refused: %q", got)
	}
	year := periodKeplerJulianYear * periodKeplerDay
	seconds := Period(sun, auditPick(t, "astronomical-unit")).Seconds()
	if !nearly(seconds, year, periodKeplerDay) {
		t.Errorf("the earth's orbit takes %v s, want %v within a day",
			seconds, year)
	}
}

// TestAHalfGlossMirrorsHalfOfAWholeOne
//
//	tests: Material.Mirrors
//	behaviour: a gloss of a half mirrors half a gloss of one, every look
//	anti-test of: TestNoSurfaceMirrorsMoreThanLands
//	added: 2026-12-10
func TestAHalfGlossMirrorsHalfOfAWholeOne(t *testing.T) {
	index := auditPick(t, "index")
	half := &Material{Gloss: auditHalfGloss, Index: index}
	whole := &Material{Gloss: unity, Index: index}
	for _, row := range readSheet(t, auditCosinesFile) {
		cosine := cell(t, row, "cosine")
		got, full := half.Mirrors(cosine), whole.Mirrors(cosine)
		if !nearly(got, auditHalfGloss*full, auditSlack) {
			t.Errorf("at %v a half gloss mirrors %v of %v", cosine, got, full)
		}
	}
}
