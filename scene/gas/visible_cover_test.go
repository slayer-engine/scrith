package gas

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// tableOver is a table of one absorbing, scattering sample at each end.
func tableOver(t *testing.T, low, high, absorb, scatter float64) VisibleTable {
	t.Helper()
	table, err := NewVisibleTable([]VisibleSample{
		{Nanometres: low, Absorb: absorb, Scatter: scatter},
		{Nanometres: high, Absorb: absorb, Scatter: scatter},
	}, .3)
	if err != nil {
		t.Fatal(err)
	}
	return table
}

// TestAWavelengthBetweenSamplesIsBlendedLinearly
//
//	tests: VisibleTable.At
//	behaviour: a wavelength a quarter of the way between two samples takes a quarter of the change
//	added: 2026-12-10
func TestAWavelengthBetweenSamplesIsBlendedLinearly(t *testing.T) {
	table, err := NewVisibleTable([]VisibleSample{
		{Nanometres: 400, Absorb: 1, Scatter: 2},
		{Nanometres: 800, Absorb: 3, Scatter: 4},
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	got, err := table.At(500)
	if err != nil || math.Abs(got.Absorb-1.5) > 1e-12 || math.Abs(got.Scatter-2.5) > 1e-12 {
		t.Errorf("a quarter of the way gives %+v, %v", got, err)
	}
}

// TestATableRefusesAWavelengthItDoesNotHold
//
//	tests: VisibleTable.At, VisibleTable.Gas
//	behaviour: an empty table and a wavelength outside the samples are refused by At, opaque to the Gas adapter
//	anti-test of: TestAWavelengthBetweenSamplesIsBlendedLinearly
//	added: 2026-12-10
func TestATableRefusesAWavelengthItDoesNotHold(t *testing.T) {
	if _, err := (VisibleTable{}).At(500); err == nil {
		t.Error("an empty table gave optics")
	}
	table := tableOver(t, 450, 650, .1, .2)
	if _, err := table.At(300); err == nil {
		t.Error("a wavelength below the table gave optics")
	}
	if absorb, _ := table.Gas("held").Visible(300); !math.IsInf(absorb, 1) {
		t.Errorf("outside the table the gas absorbs %v, want endless", absorb)
	}
}

// TestSingleScatterIsNothingWithoutAPathOrAScatterer
//
//	tests: VisibleTable.SingleScatter
//	behaviour: no distance, scattering or incident light gives none; a slab, even an endless one, gives some
//	anti-test of: TestVisibleTableIntegratesHomogeneousSingleScatterWithExplicitAssumptions
//	added: 2026-12-10
//
// None here is no in-scattered light.
func TestSingleScatterIsNothingWithoutAPathOrAScatterer(t *testing.T) {
	sun := maths.Grey(1)
	table := tableOver(t, 450, 650, .1, .2)
	for name, got := range map[string]func() (maths.Light, error){
		"no distance":  func() (maths.Light, error) { return table.SingleScatter(550, 0, sun, 0) },
		"no scatterer": func() (maths.Light, error) { return tableOver(t, 450, 650, .1, 0).SingleScatter(550, 5, sun, 0) },
		"no light":     func() (maths.Light, error) { return table.SingleScatter(550, 5, maths.Light{}, 0) },
	} {
		if light, err := got(); err != nil || light != (maths.Light{}) {
			t.Errorf("%s: gave %v, %v", name, light, err)
		}
	}
	if light, err := table.SingleScatter(550, 5, sun, 0); err != nil || !(light.G > 0) {
		t.Errorf("a slab of scatterers gave %v, %v", light, err)
	}
	if light, err := table.SingleScatter(550, math.Inf(1), sun, 0); err != nil || !(light.G > 0) {
		t.Errorf("an endless slab gave %v, %v", light, err)
	}
}

// TestTransmitAndSingleScatterRefuseWhatCannotBeMeasured
//
//	tests: VisibleTable.Transmit, VisibleTable.SingleScatter
//	behaviour: an unmeasurable wavelength, distance, cosine, incident light or result is refused
//	anti-test of: TestVisibleTableIntegratesHomogeneousSingleScatterWithExplicitAssumptions
//	added: 2026-12-10
//
// A wavelength out of the table, a negative distance, a cosine past one,
// a negative or NaN incident light, and a result past a float are refused.
func TestTransmitAndSingleScatterRefuseWhatCannotBeMeasured(t *testing.T) {
	table := tableOver(t, 450, 650, .1, .2)
	sun := maths.Grey(1)
	if _, err := table.Transmit(300, 1); err == nil {
		t.Error("transmission out of the table was given")
	}
	rows := map[string]func() (maths.Light, error){
		"a wavelength out of the table": func() (maths.Light, error) { return table.SingleScatter(300, 1, sun, 0) },
		"a negative distance":           func() (maths.Light, error) { return table.SingleScatter(550, -1, sun, 0) },
		"a cosine past one":             func() (maths.Light, error) { return table.SingleScatter(550, 1, sun, 2) },
		"a negative incident light":     func() (maths.Light, error) { return table.SingleScatter(550, 1, maths.RGB(0, -1, 0), 0) },
		"an incident light of NaN":      func() (maths.Light, error) { return table.SingleScatter(550, 1, maths.RGB(math.NaN(), 0, 0), 0) },
		"a result past a float": func() (maths.Light, error) {
			return tableOver(t, 450, 650, 0, 100).SingleScatter(550, 1, maths.Grey(math.MaxFloat64), 0)
		},
	}
	for name, got := range rows {
		if light, err := got(); err == nil {
			t.Errorf("%s: gave %v", name, light)
		}
	}
}

// TestAClearMediumNeedsAllThreeChannelsInTheTable
//
//	tests: VisibleTable.ClearMedium
//	behaviour: a table lacking the red, green or blue sample wavelength gives no medium; one with all three does
//	anti-test of: TestVisibleTableClearMediumSnapshotsRGBExtinction
//	added: 2026-12-10
func TestAClearMediumNeedsAllThreeChannelsInTheTable(t *testing.T) {
	if _, err := tableOver(t, 450, 600, .1, .2).ClearMedium("no red", 1); err == nil {
		t.Error("a medium was made without the red channel")
	}
	if _, err := tableOver(t, 560, 700, .1, .2).ClearMedium("no green", 1); err == nil {
		t.Error("a medium was made without the green channel")
	}
	if _, err := tableOver(t, 500, 700, .1, .2).ClearMedium("no blue", 1); err == nil {
		t.Error("a medium was made without the blue channel")
	}
	if _, err := tableOver(t, 450, 700, .1, .2).ClearMedium("whole", 1); err != nil {
		t.Errorf("a table with all three was refused: %v", err)
	}
}
