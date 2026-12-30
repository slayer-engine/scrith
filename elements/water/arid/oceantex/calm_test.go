package oceantex

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"math"
	"testing"
)

// TestACalmSeaNeedsNoTransform
//
//	tests: Sea.Calm, CalmCascades, Glance.At
//	behaviour: a sea is taken for flat where the sums of its waves come to nought, and only there
//	added: 2026-12-28
//
//	ft:id=oceantex.calm.needs_no_transform
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACalmSeaNeedsNoTransform(t *testing.T) {
	t.Parallel()
	swell, err := NewSwell(1, 8, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, each := range []struct {
		sea  Sea
		calm bool
	}{
		{Sea{}, true}, {Sea{Wind: 9}, true}, {Sea{Fetch: 2000}, true},
		{Sea{Wind: 9, Fetch: 2000}, false}, {Sea{Swell: swell}, false},
	} {
		if each.sea.Calm() != each.calm {
			t.Errorf("%+v is calm: %t", each.sea, !each.calm)
		}
		if _, err := CalmCascades(each.sea, 3); (err == nil) != each.calm {
			t.Errorf("%+v is made flat: %t", each.sea, !each.calm)
		}
		band, err := newBand(each.sea, plainGrid, plainExtent, plainSeed, 0, .25)
		if err != nil {
			t.Fatal(err)
		}
		whole := band.At(3)
		for at, height := range whole.Height {
			if each.calm && (height != 0 || whole.PushX[at] != 0 ||
				whole.PushY[at] != 0) {
				t.Fatalf("%+v stands %v high at %d", each.sea, height, at)
			}
		}
		glance, err := NewGlance(each.sea, plainSeed)
		if err != nil {
			t.Fatal(err)
		}
		stands := glance.At(3)
		if flat := len(stands.bands) == 0; flat != each.calm ||
			each.calm && stands.Height(5, 9) != 0 {
			t.Errorf("%+v stands flat: %t", each.sea, flat)
		}
	}
	for _, seconds := range []float64{-1, math.NaN()} {
		if _, err := CalmCascades(Sea{}, seconds); err == nil {
			t.Errorf("a calm sea is made at %v", seconds)
		}
	}
	if _, err := CalmCascades(Sea{Depth: -1}, 0); err == nil {
		t.Error("a sea of no depth that can be is made")
	}
}
