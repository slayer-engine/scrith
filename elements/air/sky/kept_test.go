package sky

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// keptSky is the sky that the example reads.
func keptSky(t *testing.T) *Sky {
	t.Helper()
	raw, err := os.ReadFile("testdata/morning.sky")
	if err != nil {
		t.Fatal(err)
	}
	kept, err := FromBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	return kept
}

// unlike is the first point of the table where one sky isn't within a billionth of the other,
// or nothing.
func unlike(one, other *Sky) string {
	near := func(a, b float64) bool { return math.Abs(a-b) <= 1e-9*math.Abs(a) }
	alike := func(a, b maths.Light) bool { return near(a.R, b.R) && near(a.G, b.G) && near(a.B, b.B) }
	for rise := range skyRises {
		for round := range skyRounds {
			if a, b := one.table[rise][round], other.table[rise][round]; !alike(a, b) {
				return fmt.Sprintf("row %d, column %d: %v and %v", rise, round, a, b)
			}
		}
	}
	return ""
}

// TestTheKeptSkyIsTheOneNewMakes
//
//	tests: New, FromBytes
//	behaviour: the sky kept for the example is, point for point, what New makes of its sun
//	added: 2026-12-28
//
//	ft:id=elements.air.sky.the_kept_sky_is_the_one_new_makes
//	ft:role=correctness
//	ft:inputs=fixture:testdata/morning.sky
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheKeptSkyIsTheOneNewMakes(t *testing.T) {
	t.Parallel()
	if where := unlike(keptSky(t), tableSky(t)); where != "" {
		t.Fatal(where)
	}
}

// TestASkyAMillionthOffIsNotTheKeptOne
//
//	tests: FromBytes
//	behaviour: one colour of one point, a millionth brighter, is found
//	anti-test of: TestTheKeptSkyIsTheOneNewMakes
//	added: 2026-12-28
//
//	ft:id=elements.air.sky.a_sky_a_millionth_off_is_not_the_kept_one
//	ft:role=correctness
//	ft:inputs=fixture:testdata/morning.sky
//	ft:constraints=deterministic
//	ft:objective=none
func TestASkyAMillionthOffIsNotTheKeptOne(t *testing.T) {
	t.Parallel()
	kept := keptSky(t)
	other := *kept
	other.table[3][4].G *= 1 + 1e-6
	if unlike(kept, &other) == "" {
		t.Fatal("a sky with one point a millionth brighter was taken for the same")
	}
}
