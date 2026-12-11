package flame

import (
	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
	"testing"
	"time"
)

// TestCompositionAcceptsZeroPowerAndTheExactLineBudget
//
//	tests: NewComposition, composition.Lines
//	behaviour: one line and 32 lines, each of no power, are taken and keep their provenance
//	added: 2026-11-09
func TestCompositionAcceptsZeroPowerAndTheExactLineBudget(t *testing.T) {
	for _, count := range []int{1, 32} {
		profile, err := NewComposition(zeroPowerLines(count))
		if err != nil {
			t.Fatalf("%d zero-power lines refused: %v", count, err)
		}
		if len(profile.Lines()) != count {
			t.Fatal("line provenance lost")
		}
	}
}

// zeroPowerLines is a composition of count lines that each give no power.
func zeroPowerLines(count int) CompositionSpec {
	line := LineSpec{Species: "fixture", Source: "authored boundary test", Convention: "vacuum", Wavelength: measure.Metres(589e-9), Radiance: 0}
	lines := make([]LineSpec, count)
	for i := range lines {
		lines[i] = line
	}
	return CompositionSpec{Reference: measure.Kelvin(1800), Continuum: 1, Lines: lines}
}

// TestCompositionRefusesALinePastTheBudget
//
//	tests: NewComposition
//	behaviour: a 33rd line is refused, and so is a composition of 100
//	anti-test of: TestCompositionAcceptsZeroPowerAndTheExactLineBudget
//	added: 2026-12-10
func TestCompositionRefusesALinePastTheBudget(t *testing.T) {
	for _, count := range []int{33, 100} {
		if _, err := NewComposition(zeroPowerLines(count)); err == nil {
			t.Fatalf("%d lines accepted", count)
		}
	}
}

// TestFieldKeepsItsExactCapacityAndNanosecondWindows
//
//	tests: NewField, Field.Pieces, Field.Tick, Field.Density, Field.Shine, Field.Sources
//	behaviour: 64 patches are taken, a nanosecond window and fade are kept, and an unlit field emits nothing
//	added: 2026-11-09
func TestFieldKeepsItsExactCapacityAndNanosecondWindows(t *testing.T) {
	cells := make([]Ignition, 64)
	for i := range cells {
		cells[i] = Ignition{Fire: campfire}
	}
	full, err := NewField(cells, 1)
	if err != nil || len(full.Pieces()) != 64 {
		t.Fatalf("64 patches refused: %v", err)
	}
	field, err := NewField([]Ignition{{Fire: campfire, Start: time.Second, Duration: time.Nanosecond}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(field.Tick(time.Second).(*Field).Pieces()) != 1 || len(field.Tick(time.Second+time.Nanosecond).(*Field).Pieces()) != 0 {
		t.Fatal("nanosecond window endpoints changed")
	}
	fading, err := NewField([]Ignition{{Fire: campfire, Start: time.Second, Duration: 4 * time.Nanosecond, Fade: time.Nanosecond}}, 1)
	if err != nil {
		t.Fatal(err)
	}
	point := maths.V(0, .05, 0)
	if got := fading.Tick(time.Second).(*Field).Density(point); got != 0 {
		t.Fatalf("nanosecond fade begins at opacity %g", got)
	}
	if got := fading.Tick(time.Second + time.Nanosecond).(*Field).Density(point); !(got > 0) {
		t.Fatal("nanosecond fade lost its plateau")
	}
	if got := field.Shine().Tick(0).At(point); got != (maths.Light{}) {
		t.Fatal("inactive field emits before ignition")
	}
	if len(field.Sources(0)) != 0 || len(field.Sources(-1)) != 0 {
		t.Fatal("nonpositive quadrature produces sources")
	}
}

// TestFieldRefusesAPatchPastItsCapacity
//
//	tests: NewField
//	behaviour: a 65th patch is refused, and so is a field of 200
//	anti-test of: TestFieldKeepsItsExactCapacityAndNanosecondWindows
//	added: 2026-12-10
func TestFieldRefusesAPatchPastItsCapacity(t *testing.T) {
	for _, count := range []int{65, 200} {
		cells := make([]Ignition, count)
		for i := range cells {
			cells[i] = Ignition{Fire: campfire}
		}
		if _, err := NewField(cells, 1); err == nil {
			t.Fatalf("%d patches accepted", count)
		}
	}
}

// TestIsothermalColourPaletteRemainsValid
//
//	tests: Colours
//	behaviour: a palette whose coolest equals its hottest still gives its source, and one colour at any heat
//	anti-test of: TestThermalColoursRetainTheirPhysicalEndpointsAndScale
//	added: 2026-11-09
func TestIsothermalColourPaletteRemainsValid(t *testing.T) {
	heat := measure.Kelvin(1000)
	palette, err := Colours(ColourSpec{Coolest: heat, Hottest: heat, Exposure: 1})
	if err != nil {
		t.Fatal(err)
	}
	value := palette.At(heat)
	if !(value.R+value.G+value.B > 0) {
		t.Fatal("isothermal palette lost its source")
	}
	for _, k := range []float64{1, 500, 1000, 2000} {
		if palette.At(measure.Kelvin(k)) != value {
			t.Fatal("isothermal palette changed with lookup temperature")
		}
	}
}
