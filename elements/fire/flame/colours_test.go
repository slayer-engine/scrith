package flame

import (
	"math"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/observer"
)

// TestThermalColoursRetainTheirPhysicalEndpointsAndScale
//
//	tests: Colours, glowing.At
//	behaviour: the table's ends are the black body at the coolest and hottest temperatures, scaled by the exposure
//	added: 2026-11-09
func TestThermalColoursRetainTheirPhysicalEndpointsAndScale(t *testing.T) {
	spec := ColourSpec{Coolest: measure.Kelvin(700), Hottest: measure.Kelvin(1700), Exposure: 2}
	table, err := Colours(spec)
	if err != nil {
		t.Fatal(err)
	}
	for _, heat := range []measure.Temperature{spec.Coolest, spec.Hottest} {
		light := blackBody(heat).Scale(spec.Exposure)
		r, g, b := srgb.Light(observer.Swatch(light))
		want := maths.RGB(max(0, r), max(0, g), max(0, b))
		got := table.At(heat)
		if !(got.R > 0) || math.Abs(got.R-want.R)+math.Abs(got.G-want.G)+math.Abs(got.B-want.B) > 1e-10*max(1, want.Luminance()) {
			t.Fatal("black-body endpoint changed")
		}
	}
	spec.Exposure *= 2
	doubled, _ := Colours(spec)
	if doubled.At(measure.Kelvin(1200)) != table.At(measure.Kelvin(1200)).Scale(2) {
		t.Fatal("lookup changed exposure scaling")
	}
	if table.At(measure.Kelvin(500)) != table.At(spec.Coolest) || table.At(measure.Kelvin(2000)) != table.At(spec.Hottest) {
		t.Fatal("lookup escaped its temperature range")
	}
}

// TestThermalColoursRejectInvalidRangesAndExposure
//
//	tests: Colours
//	behaviour: a coolest above the hottest, no exposure or a NaN temperature makes no table
//	anti-test of: TestThermalColoursRetainTheirPhysicalEndpointsAndScale
//	added: 2026-11-09
func TestThermalColoursRejectInvalidRangesAndExposure(t *testing.T) {
	for _, spec := range []ColourSpec{
		{Coolest: measure.Kelvin(900), Hottest: measure.Kelvin(800), Exposure: 1},
		{Coolest: measure.Kelvin(900), Hottest: measure.Kelvin(1800)},
		{Coolest: measure.Kelvin(math.NaN()), Hottest: measure.Kelvin(1800), Exposure: 1},
	} {
		if _, err := Colours(spec); err == nil {
			t.Fatal("invalid thermal table accepted")
		}
	}
}
