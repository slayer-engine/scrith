package wet

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestWaterGoesOffAWallEverFaster
//
//	tests: Drying.Falls
//	behaviour: its top sinks as fast as it says at first, and each second further than the last
//	anti-test of: TestThereIsAnEndToAFilm
//	added: 2026-12-24
func TestWaterGoesOffAWallEverFaster(t *testing.T) {
	for _, each := range []Drying{Films, Damps} {
		if first := each.Falls(1e-6) / 1e-6; math.Abs(first-each.Sinks) >
			1e-4*each.Sinks {
			t.Errorf("%+v begins to sink at %g", each, first)
		}
		second := each.Lasts / 10
		var last, sank float64
		for at := 1.0; at < 10; at++ {
			falls := each.Falls(at * second)
			if !(falls-last > sank) {
				t.Errorf("%+v sinks %g in tenth %g, and %g in the one before",
					each, falls-last, at, sank)
			}
			last, sank = falls, falls-last
		}
	}
}

// TestThereIsAnEndToAFilm
//
//	tests: Drying.Falls, Drying.Over
//	behaviour: once its time is over none of it is left, however high it was
//	anti-test of: TestWaterGoesOffAWallEverFaster
//	added: 2026-12-24
func TestThereIsAnEndToAFilm(t *testing.T) {
	for _, over := range []float64{0, 1, 1e6} {
		if falls := Films.Falls(Films.Lasts + over); !math.IsInf(falls, 1) {
			t.Errorf("%g seconds after its end it is down %g", over, falls)
		}
	}
	bare := []Height{{0.1, 0.2}}
	Films.Over(bare, []Height{{100, 100}}, Films.Lasts)
	if bare[0] != (Height{0.1, 0.2}) {
		t.Errorf("a film that is gone stands at %v", bare[0])
	}
}

// TestOfTwoWavesTheHigherIsLeft
//
//	tests: Drying.Over, Dry, Highest
//	behaviour: on each side by itself, less what the older has come down
//	anti-test of: TestADryBodyHasNoHeight
//	added: 2026-12-24
func TestOfTwoWavesTheHigherIsLeft(t *testing.T) {
	heights := Dry(2)
	Films.Over(heights, []Height{{1, 0}, {0.5, 3}}, 0)
	Films.Over(heights, []Height{{1, 2}, {0.5, 1}}, 1)
	falls := Films.Falls(1)
	want := []Height{{1, 2 - falls}, {0.5, 3}}
	if !slices.Equal(heights, want) {
		t.Errorf("they stand at %v, not %v", heights, want)
	}
	if got := Highest(heights); got != 3 {
		t.Errorf("the highest is %g", got)
	}
	if got := Highest([]Height{{1, 2}, {5, 3}}); got != 5 {
		t.Errorf("the highest is %g, and it is to port", got)
	}
}

// uneven is a body six metres long and four broad, on which the water stands
// otherwise at each of its five stations and on each of its sides.
func uneven() *Reach {
	return &Reach{Aft: -3, Step: 1.5, Half: 2, Amount: 1,
		Film: []Height{{1, 4}, {2, 0.5}, {0.3, 3}, {2.5, 1}, {0.7, 2}},
		Damp: []Height{{1.5, 4.1}, {3, 1.5}, {0.9, 3.3}, {2.6, 2}, {0.8, 5}}}
}

// between is how high water stands so far on from a station to the next one, or
// at the last one past that, and so much of the way from port to starboard.
func between(heights []Height, at int, on, starboard float64) float64 {
	next := heights[min(at+1, len(heights)-1)]
	port := heights[at][0]*(1-on) + next[0]*on
	other := heights[at][1]*(1-on) + next[1]*on
	return port*(1-starboard) + other*starboard
}

// TestBetweenItsStationsABodyIsWetByBoth
//
//	tests: Reach.under
//	behaviour: heights interpolate between neighbouring stations and across the centreline
//	anti-test of: TestPastItsEndsABodyIsWetByTheLast
//	added: 2026-12-24
func TestBetweenItsStationsABodyIsWetByBoth(t *testing.T) {
	const up, hair = 0.25, 1e-12
	reach := uneven()
	for name, each := range map[string]struct{ beside, starboard float64 }{
		"to port": {-1.5, 0}, "in the middle": {0, 0.5},
		"a little over": {0.5, 0.84375}, "to starboard": {1, 1}} {
		for at := range reach.Film {
			for _, on := range []float64{0, 0.25} {
				film, damp := reach.under(maths.V(reach.Aft+
					(float64(at)+on)*reach.Step, up, each.beside))
				if !(math.Abs(film+up-between(reach.Film, at, on,
					each.starboard)) <= hair && math.Abs(damp+up-between(
					reach.Damp, at, on, each.starboard)) <= hair) {
					t.Errorf("%s, %g on from station %d, the film is %g over "+
						"it and what is damp %g", name, on, at, film, damp)
				}
			}
		}
	}
}

// TestPastItsEndsABodyIsWetByTheLast
//
//	tests: Reach.under
//	behaviour: end heights extend less than one station with a small lateral margin
//	anti-test of: TestBetweenItsStationsABodyIsWetByBoth
//	added: 2026-12-24
func TestPastItsEndsABodyIsWetByTheLast(t *testing.T) {
	reach := uneven()
	for name, each := range map[string]struct{ ahead, beside, film float64 }{
		"astern": {-3.75, -1.5, 1}, "ahead": {3.75, -1.5, 0.7},
		"beside": {0, reach.Half + beside, 3}} {
		if film, _ := reach.under(maths.V(each.ahead, 0,
			each.beside)); film != each.film {
			t.Errorf("a little %s the film is %g over it", name, film)
		}
	}
	for name, place := range map[string]maths.Vec{
		"a station astern": maths.V(-4.5, 0, 0),
		"a station ahead":  maths.V(4.5, 0, 0),
		"further beside":   maths.V(0, 0, -reach.Half-beside-0.01)} {
		if film, damp := reach.under(place); !math.IsInf(film, -1) ||
			!math.IsInf(damp, -1) {
			t.Errorf("%s the film is %g over it, and what is damp %g", name,
				film, damp)
		}
	}
}

// TestADryBodyHasNoHeight
//
//	tests: Dry, Highest
//	behaviour: every station is under any place there is, on both sides
//	anti-test of: TestOfTwoWavesTheHigherIsLeft
//	added: 2026-12-24
func TestADryBodyHasNoHeight(t *testing.T) {
	dry := Dry(3)
	if len(dry) != 3 {
		t.Fatalf("there are %d stations", len(dry))
	}
	if highest := Highest(dry); !math.IsInf(highest, -1) {
		t.Errorf("one of them stands at %g", highest)
	}
}

// TestHeightsGoFromOneMomentToTheNext
//
//	tests: Toward
//	behaviour: a quarter of the way there each side is a quarter of the way
//	anti-test of: TestAtItsEndsAMomentIsItself
//	added: 2026-12-24
func TestHeightsGoFromOneMomentToTheNext(t *testing.T) {
	got := Toward([]Height{{0, 1}, {2, 2}}, []Height{{4, 1}, {2, -2}}, 0.25)
	if want := []Height{{1, 1}, {2, 1}}; !slices.Equal(got, want) {
		t.Errorf("they stand at %v, not %v", got, want)
	}
}

// TestAtItsEndsAMomentIsItself
//
//	tests: Toward
//	behaviour: none of the way there is the one, and all of it the other
//	anti-test of: TestHeightsGoFromOneMomentToTheNext
//	added: 2026-12-24
func TestAtItsEndsAMomentIsItself(t *testing.T) {
	ones, others := []Height{{0.3, 1}, Dry(1)[0]}, []Height{{4, -0.7}, {1, math.Inf(-1)}}
	if got := Toward(ones, others, 0.5); got[1] != Dry(1)[0] {
		t.Errorf("mixed dry heights %v", got)
	}
	if got := Toward(ones, others, 0); !slices.Equal(got, ones) {
		t.Errorf("at its beginning it is %v", got)
	}
	if got := Toward(ones, others, 1); !slices.Equal(got, others) {
		t.Errorf("at its end it is %v", got)
	}
}

// TestAJetWetsTheStationsBesideIt
//
//	tests: Smoothed
//	behaviour: one high station has half its height and gives each neighbour a quarter
//	anti-test of: TestALevelReachStaysLevel
//	added: 2026-12-24
func TestAJetWetsTheStationsBesideIt(t *testing.T) {
	got := Smoothed([]Height{{}, {}, {4, 0}, {}, {0, 8}})
	want := []Height{{}, {1, 0}, {2, 0}, {1, 2}, {0, 6}}
	if !slices.Equal(got, want) {
		t.Errorf("they stand at %v, not %v", got, want)
	}
}

// TestALevelReachStaysLevel
//
//	tests: Smoothed
//	behaviour: heights that are all alike, or only one of them, are left as they are
//	anti-test of: TestAJetWetsTheStationsBesideIt
//	added: 2026-12-24
func TestALevelReachStaysLevel(t *testing.T) {
	for _, level := range [][]Height{{{2, 3}}, {{2, 3}, {2, 3}, {2, 3}}} {
		if got := Smoothed(level); !slices.Equal(got, level) {
			t.Errorf("%v became %v", level, got)
		}
	}
}

// TestFilmDriesBeforeTheMaterial
//
//	tests: Drying.Over, Reach.On, Look.Coats
//	behaviour: expired film leaves finite gloss and a flat normal on still damp material
//	anti-test of: TestFreshFilmStillCoversTheMaterial
//	added: 2026-12-25
func TestFilmDriesBeforeTheMaterial(t *testing.T) {
	reach := uneven()
	stood := reach.Film
	reach.Film, reach.Damp = Dry(len(stood)), Dry(len(stood))
	Films.Over(reach.Film, stood, Films.Lasts)
	Damps.Over(reach.Damp, stood, Films.Lasts)
	look := reach.On(maths.Vec{}, aslant, 0)
	gloss, index := look.Coats(0.5, 0)
	if look.Film != 0 || look.Damp != 1 || look.Tilts.Len() != 0 || !maths.V(gloss, index, look.Lost).Finite() {
		t.Fatalf("damp surface %+v with gloss %g and index %g", look, gloss, index)
	}
}

// TestFreshFilmStillCoversTheMaterial
//
//	tests: Reach.On, Reach.under
//	behaviour: a wet station retains its film beside a dry neighbour while the interval stays film-free
//	anti-test of: TestFilmDriesBeforeTheMaterial
//	added: 2026-12-25
func TestFreshFilmStillCoversTheMaterial(t *testing.T) {
	reach := uneven()
	reach.Film[3] = Dry(1)[0]
	at := reach.On(maths.Vec{}, aslant, 0)
	between := reach.On(maths.V(reach.Step/2, 0, 0), aslant, 0)
	if at.Film != 1 || between.Film != 0 || between.Damp != 1 {
		t.Fatalf("at station %+v, between stations %+v", at, between)
	}
}
