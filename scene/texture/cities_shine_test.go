package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

var cityGlow = maths.RGB(1, 0.5, 0.25)

// shineSpecs is the rungs of a world with n of them: the coarse rung, a
// metro's heart and open sea, at n-2 or none, and the fine rung at n,
// whose one tile has the id given and is in a town at 35 degrees. a rung
// that is neither is junk.
//
// the fine rung is 0.5 across and a tenth from every edge, so a point is
// 0.1 / (0.5 * 0.5) = 0.4 of the way in, where Smooth(0, 0.6, 0.4) is
// (4/9)(3 - 4/3) = 20/27.
func shineSpecs(count, coarseNearest int, around map[int][]int, fineID int) []rungSpec {
	specs := make([]rungSpec, count+1)
	for i := range specs {
		specs[i] = junk
	}
	specs[max(0, count-2)] = coarseSpecs(1.2, coarseNearest, around)
	specs[count] = rungSpec{spacing: 0.5, edge: 0.1, nearest: fineID,
		centres: map[int]maths.Vec{fineID: town}}
	return specs
}

// cityWant is the light of a lit tile worked by hand: the glow, times the
// boost of a metro's heart (1 + 3*core) or 1, times a size of 0.4 +
// 0.6*hash, times the 20/27 of the edge, times the clump.
//
// the clump is 0.5 plus fractal noise at the point times three over the
// fine spacing of 0.5, which is 6, and not less than 0.2.
func cityWant(boost float64, id int64, p maths.Vec) maths.Light {
	size := 0.4 + 0.6*noise.Hash(citySeed+1, id)
	clump := 0.5 + noise.Fractal(citySeed+3, p.X*6, p.Y*6, p.Z*6, 2)
	return cityGlow.Scale(boost * size * (20.0 / 27) * math.Max(0.2, clump))
}

// cityWorld is a world of two rungs with the cities of these tests.
func cityWorld(t *testing.T, specs []rungSpec, rungsN int, share float64) Cities {
	t.Helper()
	return Cities{Tiling: rungsOf(t, specs), Land: inland, Rungs: rungsN,
		Share: share, Metro: 10, Glow: cityGlow, Seed: citySeed}
}

// shineCase is one tile whose light is worked: where the coarse rung puts
// the point, the tile's id, the share of tiles lit, the bounds its hash is
// picked to lie between, whether it is lit and by how much more than a
// town.
type shineCase struct {
	why    string
	coarse int
	around map[int][]int
	id     int
	share  float64
	lo, hi float64 // the hash is between these
	lit    bool
	boost  float64
}

// shineCases are the tiles in a metro's heart, next to a metro and away from
// one. each id is picked so its hash is between the bounds a changed sum
// would use.
var shineCases = []shineCase{
	{"heart: core squared over three shares", 0, map[int][]int{}, 108, 0.05, 0.15, 0.3787, true, 37.0 / 13},
	{"heart: three shares over core squared", 0, map[int][]int{}, 119, 0.2, 0.3787, 0.6, true, 37.0 / 13},
	{"heart: past three shares", 0, map[int][]int{}, 143, 0.2, 0.6, 0.8, false, 0},
	{"next to a metro: over a third of three shares", 1, map[int][]int{1: {0}}, 106, 0.1, 0.0334, 0.3, true, 1},
	{"next to a metro: past three shares", 1, map[int][]int{1: {0}}, 103, 0.1, 0.3, 0.4, false, 0},
	{"apart: past the share", 1, map[int][]int{1: {2}}, 100, 0.1, 0.1, 0.3, false, 0},
	{"apart: under the share", 1, map[int][]int{1: {2}}, 101, 0.1, 0, 0.1, true, 1},
}

// shineLight is the light of a case's tile at the point, after checking the
// hash is where the case says and the town's weight is one.
func shineLight(t *testing.T, c shineCase) maths.Light {
	t.Helper()
	if h := noise.Hash(citySeed, int64(c.id)); !(h > c.lo && h < c.hi) {
		t.Fatalf("%s: the hash of %d is %v, not between %v and %v", c.why, c.id, h, c.lo, c.hi)
	}
	w := cityWorld(t, shineSpecs(2, c.coarse, c.around, c.id), 2, c.share)
	if got := (Cities{}).weight(town); got != 1 {
		t.Fatalf("the weight of the town was meant to be one and is %v", got)
	}
	return w.At(pointOfThem)
}

// TestCitiesLightByTheHashAgainstTheShare
//
//	tests: Cities.At
//	behaviour: a fine tile whose hash is in its share is lit by glow, size, edge and clump, a heart's four times
//	anti-test of: TestCitiesAreDarkWhereTheHashIsPastTheShare
//	added: 2026-11-01
//
// Which tiles are lit, and by how much, in a metro's heart, next to a
// metro and away from one. a fine tile is lit when its hash at seed 63
// is not past its share.
//
// in the heart the share is the greater of three times the share and
// core squared (8/13 squared is 0.3787); next to a metro it is three
// times; elsewhere, the share itself.
//
// the clump at the point is held between 0.2 and 1.4, so that a change to
// either bound of it would show.
//
// Held in full: a fine tile whose hash is not past its share is lit by the
// glow, the size, the edge and the clump, a heart's tile four times as much.
func TestCitiesLightByTheHashAgainstTheShare(t *testing.T) {
	clump := 0.5 + noise.Fractal(citySeed+3, 0.3*6, 0.4*6, 1.2*6, 2)
	if !(clump > 0.2 && clump < 1.4) {
		t.Fatalf("the clump at the point is %v", clump)
	}
	for _, c := range shineCases {
		if !c.lit {
			continue
		}
		got := shineLight(t, c)
		want := cityWant(c.boost, int64(c.id), pointOfThem)
		if !near(got, want) {
			t.Errorf("%s: %v, want %v", c.why, got, want)
		}
	}
}

// TestCitiesAreDarkWhereTheHashIsPastTheShare
//
//	tests: Cities.At
//	behaviour: a fine tile whose hash is past its share, in a metro's heart, near one or away from one, is not lit
//	anti-test of: TestCitiesLightByTheHashAgainstTheShare
//	added: 2026-12-10
//
// Held in full: a fine tile whose hash is past its share, in a metro's heart,
// next to a metro or away from one, is not lit.
func TestCitiesAreDarkWhereTheHashIsPastTheShare(t *testing.T) {
	for _, c := range shineCases {
		if c.lit {
			continue
		}
		if got := shineLight(t, c); got != (maths.Light{}) {
			t.Errorf("%s: lit with %v", c.why, got)
		}
	}
}

// TestCitiesLightAtTheEdgeOfTheShare
//
//	tests: Cities.At
//	behaviour: a tile is lit when its hash equals the share, the town's weight being one
//	anti-test of: TestCitiesAreDarkAStepUnderTheShare
//	added: 2026-11-01
//
// A tile is lit when its hash is not past the share: a hash equal to the
// share is lit. the town's weight is one, so the share is the hash.
func TestCitiesLightAtTheEdgeOfTheShare(t *testing.T) {
	const id = 101
	h := noise.Hash(citySeed, id)
	specs := shineSpecs(2, 1, map[int][]int{1: {2}}, id)
	if got := cityWorld(t, specs, 2, h).At(pointOfThem); !near(got, cityWant(1, id, pointOfThem)) {
		t.Errorf("a share equal to the hash: %v", got)
	}
}

// TestCitiesAreDarkAStepUnderTheShare
//
//	tests: Cities.At
//	behaviour: a tile whose hash is one step past the share is not lit
//	anti-test of: TestCitiesLightAtTheEdgeOfTheShare
//	added: 2026-12-10
func TestCitiesAreDarkAStepUnderTheShare(t *testing.T) {
	const id = 101
	h := noise.Hash(citySeed, id)
	specs := shineSpecs(2, 1, map[int][]int{1: {2}}, id)
	if got := cityWorld(t, specs, 2, math.Nextafter(h, 0)).At(pointOfThem); got != (maths.Light{}) {
		t.Errorf("a share a step under the hash: %v", got)
	}
}

// TestCitiesWithNoShareAreDark
//
//	tests: Cities.At
//	behaviour: with a share of zero or less the city is dark, even in a metro's heart where the core would light it
//	anti-test of: TestCitiesWithAShareLightTheSameTile
//	added: 2026-11-01
//
// Held in full: with a share of zero or less the city is dark, even in a
// metro's heart where the core alone would light the tile.
func TestCitiesWithNoShareAreDark(t *testing.T) {
	const id = 108
	if h := noise.Hash(citySeed, id); !(h > 0.15 && h < 0.3787) {
		t.Fatalf("the hash of %d is %v", id, h)
	}
	specs := shineSpecs(2, 0, map[int][]int{}, id)
	for _, share := range []float64{0, -0.5} {
		if got := cityWorld(t, specs, 2, share).At(pointOfThem); got != (maths.Light{}) {
			t.Errorf("a share of %v lit %v", share, got)
		}
	}
}

// TestCitiesWithAShareLightTheSameTile
//
//	tests: Cities.At
//	behaviour: the tile that is dark with no share is lit with a share of a twentieth
//	anti-test of: TestCitiesWithNoShareAreDark
//	added: 2026-12-10
func TestCitiesWithAShareLightTheSameTile(t *testing.T) {
	specs := shineSpecs(2, 0, map[int][]int{}, 108)
	if got := cityWorld(t, specs, 2, 0.05).At(pointOfThem); got == (maths.Light{}) {
		t.Error("the same tile with a share is dark")
	}
}

// TestCitiesNeedATilingAndLand
//
//	tests: Cities.At
//	behaviour: a world with no tiling, or with no land, is dark, either alone
//	anti-test of: TestCitiesWithATilingAndLandAreLit
//	added: 2026-11-01
//
// Without a tiling or without land there is nothing to stand on, either
// alone.
func TestCitiesNeedATilingAndLand(t *testing.T) {
	specs := shineSpecs(2, 0, map[int][]int{}, 108)
	noTiling := cityWorld(t, specs, 2, 0.05)
	noTiling.Tiling = nil
	noLand := cityWorld(t, specs, 2, 0.05)
	noLand.Land = nil
	for name, c := range map[string]Cities{"no tiling": noTiling, "no land": noLand} {
		if got := c.At(pointOfThem); got != (maths.Light{}) {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// TestCitiesWithATilingAndLandAreLit
//
//	tests: Cities.At
//	behaviour: the world that is dark without a tiling or without land is lit with both
//	anti-test of: TestCitiesNeedATilingAndLand
//	added: 2026-12-10
func TestCitiesWithATilingAndLandAreLit(t *testing.T) {
	specs := shineSpecs(2, 0, map[int][]int{}, 108)
	if got := cityWorld(t, specs, 2, 0.05).At(pointOfThem); got == (maths.Light{}) {
		t.Error("a world with a tiling and land is dark")
	}
}

// TestCitiesFewAndManyRungsFindTheSameHeart
//
//	tests: Cities.At
//	behaviour: the same heart is found with a world of one, two or three rungs, the coarse rung the world's own
//	anti-test of: TestCitiesFewAndManyRungsFindNoHeartAmongSea
//	added: 2026-11-01
//
// Held in full: the same heart is found with a world of one rung, where the
// coarse rung is the world's own, of two, and of three.
func TestCitiesFewAndManyRungsFindTheSameHeart(t *testing.T) {
	for _, n := range []int{1, 2, 3} {
		w := cityWorld(t, shineSpecs(n, 0, map[int][]int{}, 108), n, 0.05)
		want := cityWant(37.0/13, 108, pointOfThem)
		if got := w.At(pointOfThem); !near(got, want) {
			t.Errorf("rungs %d: %v, want %v", n, got, want)
		}
	}
}

// TestCitiesFewAndManyRungsFindNoHeartAmongSea
//
//	tests: Cities.At
//	behaviour: with open sea where the heart was, a world of one, two or three rungs lights nothing a heart lit
//	anti-test of: TestCitiesFewAndManyRungsFindTheSameHeart
//	added: 2026-12-10
//
// Held in full: with open sea where the heart was, a world of one, two or three
// rungs lights nothing in the tile a heart lit.
func TestCitiesFewAndManyRungsFindNoHeartAmongSea(t *testing.T) {
	for _, n := range []int{1, 2, 3} {
		w := cityWorld(t, shineSpecs(n, 1, map[int][]int{1: {2}}, 108), n, 0.05)
		if got := w.At(pointOfThem); got != (maths.Light{}) {
			t.Errorf("rungs %d: %v, want the tile dark", n, got)
		}
	}
}
