package flame_test

import (
	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/elements/fire/flame"
	"github.com/slayer-engine/scrith/maths"
	"math"
	"testing"
	"time"
)

// TestFieldStrengthChangesActualDensityAndRetainsPalette
//
//	tests: Field.WithStrengths
//	behaviour: an eighth of a strength thins the density by an eighth, nought drops the patch, the palette is kept
//	anti-test of: TestUnitFuelStrengthPreservesTheOriginalField
//	added: 2026-11-09
//
// The bounds are kept as well as the palette.
func TestFieldStrengthChangesActualDensityAndRetainsPalette(t *testing.T) {
	f := flame.Fire{Radius: 1, Height: 2, Absorption: 1, Hottest: measure.Kelvin(1700), Edge: measure.Kelvin(900), Seed: 7}
	field, e := flame.NewField([]flame.Ignition{{Fire: f}, {At: maths.V(3, 0, 0), Fire: f}}, 100)
	if e != nil {
		t.Fatal(e)
	}
	weighted, e := field.WithStrengths([]float64{.125, 0})
	if e != nil {
		t.Fatal(e)
	}
	pieces := weighted.Pieces()
	if len(pieces) != 1 {
		t.Fatal("extinguished source retained", len(pieces))
	}
	got, _, _, glow := pieces[0].Body.Samples()
	_, _, _, original := field.Pieces()[0].Body.Samples()
	if got.Absorption != .125 || !(math.Abs(got.Height-1) <= 1e-12) || glow[200] != original[200] {
		t.Fatal("strength not carried to GPU description")
	}
	if len(field.Pieces()) != 2 {
		t.Fatal("mutated original")
	}
	late := weighted.Tick(time.Second).(*flame.Field)
	if len(late.Pieces()) != 1 || late.Bounds() != field.Bounds() {
		t.Fatal("lost weights or bounds")
	}
}

// TestAFieldRefusesStrengthsThatCannotBe
//
//	tests: Field.WithStrengths
//	behaviour: strengths too few for the patches, below nought, NaN or above one are refused
//	anti-test of: TestUnitFuelStrengthPreservesTheOriginalField
//	added: 2026-12-10
func TestAFieldRefusesStrengthsThatCannotBe(t *testing.T) {
	f := flame.Fire{Radius: 1, Height: 2, Absorption: 1, Hottest: measure.Kelvin(1700), Edge: measure.Kelvin(900), Seed: 7}
	field, e := flame.NewField([]flame.Ignition{{Fire: f}, {At: maths.V(3, 0, 0), Fire: f}}, 100)
	if e != nil {
		t.Fatal(e)
	}
	for _, weights := range [][]float64{{1}, {1, -1}, {1, math.NaN()}, {1, 2}} {
		if _, e := field.WithStrengths(weights); e == nil {
			t.Fatal("invalid strength accepted")
		}
	}
}
