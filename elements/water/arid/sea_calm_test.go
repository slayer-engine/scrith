package arid

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
)

// TestACalmSeaIsTheSameWorkedOutOrNot
//
//	tests: oceanSource.Cascades, crestedBand, oceantex.CalmCascades
//	behaviour: a calm sea made flat has every number of every band, to the bit, of one summed
//	added: 2026-12-28
//
//	ft:id=arid.sea.calm_is_the_same_worked_out_or_not
//	ft:role=regression
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACalmSeaIsTheSameWorkedOutOrNot(t *testing.T) {
	t.Parallel()
	calm := oceantex.Sea{Toward: 1}
	summed, err := oceantex.WaveCascades(calm, 3, 7)
	if err != nil {
		t.Fatal(err)
	}
	want, err := seaOf(summed)
	if err != nil {
		t.Fatal(err)
	}
	got, err := NewSea(calm, 3, 7)
	if err != nil {
		t.Fatal(err)
	}
	grids := func(field *oceantex.Field) [][]float64 {
		return [][]float64{field.Height, field.SlopeX, field.SlopeY,
			field.PushX, field.PushY, field.StretchXX, field.StretchXY,
			field.StretchYY}
	}
	for band, field := range got.bands {
		other := grids(want.bands[band])
		for grid, values := range grids(field) {
			for at, value := range values {
				if math.Float64bits(value) != math.Float64bits(other[grid][at]) {
					t.Fatalf("band %d, grid %d, at %d: %v, not %v", band, grid,
						at, value, other[grid][at])
				}
			}
		}
		if field.Extent != want.bands[band].Extent ||
			math.Float64bits(got.slopes[band]) !=
				math.Float64bits(want.slopes[band]) {
			t.Errorf("band %d is another band", band)
		}
	}
	if got.reach != want.reach || got.steepest != want.steepest ||
		got.period != want.period || got.finest != want.finest ||
		got.resolved != want.resolved {
		t.Errorf("the sea is %+v and not %+v", got, want)
	}
}
