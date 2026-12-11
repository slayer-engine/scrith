package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// citySeed is the seed of the cities worked here. it was picked so that
// the hashes below fall where the tests need them, and each test checks
// its own before it leans on it.
const citySeed = 63

// pointOfThem is the place asked about: it looks toward (3, 4, 12)/13,
// which is 6/13 from the heart of a metro.
var pointOfThem = maths.V(0.3, 0.4, 1.2)

// coarseSpecs is a coarse rung of the given spacing with a metro's
// heart as tile 0 and open sea as tile 1, naming the tile asked.
func coarseSpecs(spacing float64, nearest int, around map[int][]int) rungSpec {
	return rungSpec{spacing: spacing, nearest: nearest, around: around,
		centres: map[int]maths.Vec{0: heart, 1: deep, 2: deep}}
}

// TestCitiesMetroCoreIsOneLessTheDistanceOverTheSpacing
//
//	tests: Cities.metro
//	behaviour: a metro's core is one at its heart, falling to zero a coarse tile's width out, two rungs down
//	anti-test of: TestCitiesMetroCoreIsNoneAWidthOut
//	added: 2026-11-01
//
// A metro's heart is one and its edge is zero, a coarse tile's width out. the
// point is 6/13 from the heart, so with a spacing of 1.2 the share is 1 -
// (6/13)/1.2 = 8/13; with 2.4 it is 1 - (6/13)/2.4 = 10.5/13.
//
// the coarse rung is two below the world's, and none for a world with fewer
// than two rungs.
func TestCitiesMetroCoreIsOneLessTheDistanceOverTheSpacing(t *testing.T) {
	specs := []rungSpec{coarseSpecs(1.2, 0, nil), coarseSpecs(2.4, 0, nil), junk, junk}
	for _, c := range []struct {
		rungs int
		core  float64
	}{{-1, 8.0 / 13}, {0, 8.0 / 13}, {1, 8.0 / 13}, {2, 8.0 / 13}, {3, 10.5 / 13}} {
		m := Cities{Tiling: rungsOf(t, specs), Land: inland, Rungs: c.rungs,
			Metro: 10, Seed: citySeed}
		core, isNear := m.metro(pointOfThem)
		if !within(core, c.core, 1e-12) || !isNear {
			t.Errorf("rungs %d: the core is %v and near %v, want %v and true", c.rungs, core, isNear, c.core)
		}
	}
}

// TestCitiesMetroCoreIsNoneAWidthOut
//
//	tests: Cities.metro
//	behaviour: past a coarse tile's width from the heart the core is zero, not below, in the metro's tile
//	anti-test of: TestCitiesMetroCoreIsOneLessTheDistanceOverTheSpacing
//	added: 2026-11-01
//
// Held in full: past a coarse tile's width from the heart the core is zero and
// not below it, and the point is still in the metro's tile.
func TestCitiesMetroCoreIsNoneAWidthOut(t *testing.T) {
	m := Cities{Tiling: rungsOf(t, []rungSpec{coarseSpecs(0.4, 0, nil)}), Land: inland,
		Rungs: 2, Metro: 10, Seed: citySeed}
	if core, isNear := m.metro(pointOfThem); core != 0 || !isNear {
		t.Errorf("the core is %v and near %v, want 0 and true", core, isNear)
	}
}

// TestCitiesMetroIsNearWhenANeighbourIsOne
//
//	tests: Cities.metro
//	behaviour: a point in a coarse tile that is no metro is near one, with no core, when a neighbouring tile is
//	anti-test of: TestCitiesMetroIsNotNearWhenNoNeighbourIsOne
//	added: 2026-11-01
//
// Held in full: a point in a coarse tile that is not a metro is near one, with
// no core, when a neighbouring tile is a metro.
func TestCitiesMetroIsNearWhenANeighbourIsOne(t *testing.T) {
	for _, c := range []struct {
		why    string
		around map[int][]int
	}{
		{"a metro next door", map[int][]int{1: {0}}},
		{"a metro among the neighbours", map[int][]int{1: {2, 0}}},
	} {
		m := Cities{Tiling: rungsOf(t, []rungSpec{coarseSpecs(1.2, 1, c.around)}), Land: inland,
			Rungs: 2, Metro: 10, Seed: citySeed}
		if core, isNear := m.metro(pointOfThem); core != 0 || !isNear {
			t.Errorf("%s: the core is %v and near %v, want 0 and true", c.why, core, isNear)
		}
	}
}

// TestCitiesMetroIsNotNearWhenNoNeighbourIsOne
//
//	tests: Cities.metro
//	behaviour: a point in a coarse tile that is no metro is not near one when only sea is next door, or nothing
//	anti-test of: TestCitiesMetroIsNearWhenANeighbourIsOne
//	added: 2026-12-10
//
// Held in full: a point in a coarse tile that is not a metro is not near one
// when only sea is next door, or nothing is.
func TestCitiesMetroIsNotNearWhenNoNeighbourIsOne(t *testing.T) {
	for _, c := range []struct {
		why    string
		around map[int][]int
	}{
		{"only sea next door", map[int][]int{1: {2}}},
		{"no neighbours", nil},
	} {
		m := Cities{Tiling: rungsOf(t, []rungSpec{coarseSpecs(1.2, 1, c.around)}), Land: inland,
			Rungs: 2, Metro: 10, Seed: citySeed}
		if core, isNear := m.metro(pointOfThem); core != 0 || isNear {
			t.Errorf("%s: the core is %v and near %v, want 0 and false", c.why, core, isNear)
		}
	}
}

// TestCitiesWithNoMetrosNeverAskTheLand
//
//	tests: Cities.metro
//	behaviour: a world with a metro share of zero or less has no core, is near no metro and is not asked its land
//	anti-test of: TestCitiesWithMetrosAskTheLand
//	added: 2026-11-01
//
// Held in full: a world with a metro share of zero or less has no core, is near
// no metro and is never asked about its land.
func TestCitiesWithNoMetrosNeverAskTheLand(t *testing.T) {
	for _, metro := range []float64{0, -1} {
		m := Cities{Tiling: rungsOf(t, []rungSpec{coarseSpecs(1.2, 0, nil)}),
			Land: func(maths.Vec) bool {
				t.Error("a world with no metros asked about its land")
				return true
			}, Rungs: 2, Metro: metro, Seed: citySeed}
		if core, isNear := m.metro(pointOfThem); core != 0 || isNear {
			t.Errorf("metro %v: the core is %v and near %v, want 0 and false", metro, core, isNear)
		}
	}
}

// TestCitiesWithMetrosAskTheLand
//
//	tests: Cities.metro
//	behaviour: a world with a metro share asks about the land under the heart and finds the heart's core
//	anti-test of: TestCitiesWithNoMetrosNeverAskTheLand
//	added: 2026-12-10
func TestCitiesWithMetrosAskTheLand(t *testing.T) {
	asked := 0
	m := Cities{Tiling: rungsOf(t, []rungSpec{coarseSpecs(1.2, 0, nil)}),
		Land: func(point maths.Vec) bool {
			asked++
			return inland(point)
		}, Rungs: 2, Metro: 10, Seed: citySeed}
	if core, isNear := m.metro(pointOfThem); !within(core, 8.0/13, 1e-12) || !isNear || asked == 0 {
		t.Errorf("the core is %v, near %v, land asked %d times", core, isNear, asked)
	}
}

// TestCitiesMetroIsAMetroByItsOwnHashBelowTheBound
//
//	tests: Cities.metro
//	behaviour: a coarse tile is a metro when its hash, seeded two past the world's, is under share times weight
//	anti-test of: TestCitiesMetroIsNotAMetroWhenItsHashIsPastTheBound
//	added: 2026-11-01
//
// A coarse tile is a metro when its hash, seeded two past the world's,
// is below the metro share times its weight: strictly below.
//
// the hash of tile 0 at seed 65 is 0.0877; at the other seeds a mutant
// might take, 61 and 66, it is 0.955 and 0.989. a bound half way
// between is passed by the first and by neither of the others.
//
// a bound of the hash itself is not passed. a metro share of one gives
// the heart, whose weight is 0.55, over the hash.
func TestCitiesMetroIsAMetroByItsOwnHashBelowTheBound(t *testing.T) {
	h := noise.Hash(citySeed+2, 0)
	other := math.Min(noise.Hash(citySeed-2, 0), noise.Hash(citySeed+3, 0))
	if !(h < 0.2 && other > h+0.25) {
		t.Fatalf("the hashes were meant to be small and far from the others: %v, %v", h, other)
	}
	w := (Cities{}).weight(heart)
	specs := []rungSpec{coarseSpecs(1.2, 0, nil)}
	ask := func(metro float64) (float64, bool) {
		m := Cities{Tiling: rungsOf(t, specs), Land: inland, Rungs: 2, Metro: metro, Seed: citySeed}
		return m.metro(pointOfThem)
	}
	if core, isNear := ask((h + other) / 2 / w); !within(core, 8.0/13, 1e-12) || !isNear {
		t.Errorf("a bound between the hashes: %v, %v", core, isNear)
	}
	if core, isNear := ask(1); !within(core, 8.0/13, 1e-12) || !isNear {
		t.Errorf("a metro share of one: %v, %v (weight %v, hash %v)", core, isNear, w, h)
	}
	metro := h / w
	for i := 0; metro*w != h && i < 8; i++ {
		metro = math.Nextafter(metro, math.Inf(1))
	}
	for i := 0; metro*w != h && i < 16; i++ {
		metro = math.Nextafter(metro, math.Inf(-1))
	}
	if metro*w != h {
		t.Fatalf("no metro share times %v gives the hash %v", w, h)
	}
	if core, isNear := ask(metro); core != 0 || isNear {
		t.Errorf("a bound of the hash itself: %v, %v, not nought and false", core, isNear)
	}
}

// TestCitiesMetroIsNotAMetroWhenItsHashIsPastTheBound
//
//	tests: Cities.metro
//	behaviour: a coarse tile whose hash is past share times weight is no metro, and nothing is near it
//	anti-test of: TestCitiesMetroIsAMetroByItsOwnHashBelowTheBound
//	added: 2026-12-10
//
// Held in full: a coarse tile whose hash is past the metro share times its
// weight is not a metro, and nothing is near it.
func TestCitiesMetroIsNotAMetroWhenItsHashIsPastTheBound(t *testing.T) {
	h := noise.Hash(citySeed+2, 0)
	w := (Cities{}).weight(heart)
	m := Cities{Tiling: rungsOf(t, []rungSpec{coarseSpecs(1.2, 0, nil)}), Land: inland,
		Rungs: 2, Metro: h / w / 2, Seed: citySeed}
	if core, isNear := m.metro(pointOfThem); core != 0 || isNear {
		t.Errorf("a bound of half the hash: %v, %v, not nought and false", core, isNear)
	}
}
