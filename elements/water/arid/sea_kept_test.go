package arid

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
)

// TestASeaAskedForAgainIsNotMadeAgain
//
//	tests: NewSea, Sea.meeting
//	behaviour: one moment's seas share bands and nothing else, and another seed or time does not
//	added: 2026-12-28
//
//	ft:id=arid.sea.asked_again_is_not_made_again
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASeaAskedForAgainIsNotMadeAgain(t *testing.T) {
	sea := oceantex.Sea{Wind: 5, Fetch: 3000, Toward: .25}
	made := func(seconds float64, seed uint64) *Sea {
		t.Helper()
		got, err := NewSea(sea, seconds, seed)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	first := made(2, 91)
	first.onMean.Add(1)
	again := made(2, 91)
	if again == first || again.bands[0] != first.bands[0] ||
		again.onMean.Load() != 0 {
		t.Error("the same moment is not the same waves, counted apart")
	}
	if again.open != first.open || again.reach != first.reach ||
		again.unseen != first.unseen || again.resolved != first.resolved {
		t.Error("the sea asked for again says other things")
	}
	if made(2, 92).bands[0] == first.bands[0] ||
		made(3, 91).bands[0] == first.bands[0] {
		t.Error("another seed or time has the same waves")
	}
}
