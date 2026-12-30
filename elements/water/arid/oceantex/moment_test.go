package oceantex

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import "testing"

// TestAMomentIsKnownByAllThatDecidesIt
//
//	tests: MomentOf
//	behaviour: two moments are one only where wind, swell, seed and time are all the same
//	added: 2026-12-28
//
//	ft:id=oceantex.moment.known_by_all_that_decides_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMomentIsKnownByAllThatDecidesIt(t *testing.T) {
	t.Parallel()
	swell := func(height, period, toward float64) *Swell {
		made, err := NewSwell(height, period, toward)
		if err != nil {
			t.Fatal(err)
		}
		return made
	}
	base := Sea{Wind: 9, Fetch: 20000, Toward: 1, Depth: 30,
		Swell: swell(1, 8, 2)}
	want := MomentOf(base, 7, 3)
	same := base
	same.Swell = swell(1, 8, 2)
	if MomentOf(same, 7, 3) != want {
		t.Error("the same sea said twice is two moments")
	}
	for name, change := range map[string]func(*Sea){
		"wind":         func(sea *Sea) { sea.Wind++ },
		"fetch":        func(sea *Sea) { sea.Fetch++ },
		"toward":       func(sea *Sea) { sea.Toward++ },
		"depth":        func(sea *Sea) { sea.Depth++ },
		"no swell":     func(sea *Sea) { sea.Swell = nil },
		"swell height": func(sea *Sea) { sea.Swell = swell(2, 8, 2) },
		"swell period": func(sea *Sea) { sea.Swell = swell(1, 9, 2) },
		"swell toward": func(sea *Sea) { sea.Swell = swell(1, 8, 3) },
	} {
		other := base
		change(&other)
		if MomentOf(other, 7, 3) == want {
			t.Errorf("another %s is taken for the same moment", name)
		}
	}
	if MomentOf(base, 8, 3) == want {
		t.Error("another seed is taken for the same moment")
	}
	if MomentOf(base, 7, 4) == want {
		t.Error("another time is taken for the same moment")
	}
}
