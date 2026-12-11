package biome_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/earth/biome"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
)

// lights is the test world's three city lights, dim to bright.
func lights(test testing.TB) []maths.Light {
	test.Helper()
	return []maths.Light{glow(test, "amber"), glow(test, "white"),
		glow(test, "blue")}
}

// TestLavaAndCitiesGlowAndNothingElse
//
//	tests: Glow.Paint
//	behaviour: with no sprawl and no lights given, lava glows as lava, a city as sodium, nothing else glows
//	added: 2026-11-01
func TestLavaAndCitiesGlowAndNothingElse(t *testing.T) {
	world, _ := made(t, nought)
	shine, stone := world.Shine(), glow(t, "stone")
	for _, tile := range tiles(world) {
		want := dark()
		switch world.Paint(tile) {
		case terran(lava):
			want = glow(t, "lava")
		case stone:
			want = glow(t, "sodium")
		}
		if got := shine.Paint(tile); got != want {
			t.Errorf("%v, painted %v, gives off %v, not %v", tile,
				world.Paint(tile), got, want)
		}
	}
}

// TestTheSeaGivesOffNothing
//
//	tests: Glow.Paint
//	behaviour: a world all under the sea gives off nothing anywhere
//	anti-test of: TestLavaAndCitiesGlowAndNothingElse
//	added: 2026-11-01
func TestTheSeaGivesOffNothing(t *testing.T) {
	world, _ := made(t, picked(t, "drowned"))
	for _, tile := range tiles(world) {
		if got := world.Shine().Paint(tile); got != dark() {
			t.Errorf("drowned, %v gives off %v", tile, got)
		}
	}
}

// TestACityGlowsOneOfItsLights
//
//	tests: Glow.Paint
//	behaviour: with lights given and no sprawl, every city glows one of them, and with three not all the same one
//	added: 2026-11-01
func TestACityGlowsOneOfItsLights(t *testing.T) {
	world, _ := made(t, nought)
	stone := glow(t, "stone")
	for _, colours := range [][]maths.Light{lights(t), {glow(t, "amber")}} {
		world.Lights = colours
		used := map[maths.Light]bool{}
		for _, tile := range tiles(world) {
			if world.Paint(tile) != stone {
				continue
			}
			got := world.Shine().Paint(tile)
			used[got] = true
			if !given(got, colours) {
				t.Errorf("a city at %v glows %v, which it was not given",
					tile, got)
			}
		}
		one, many := len(colours) == unity, len(colours) > unity
		if one && len(used) != unity || many && len(used) <= unity {
			t.Errorf("%d cities glow %d of %d lights", world.Cities,
				len(used), len(colours))
		}
	}
}

// given is whether a light is one of some lights.
func given(light maths.Light, lights []maths.Light) bool {
	for _, each := range lights {
		if each == light {
			return true
		}
	}
	return false
}

// TestACityGivenLightsIsNotSodium
//
//	tests: Glow.Paint
//	behaviour: with lights given, no city glows sodium
//	anti-test of: TestACityGlowsOneOfItsLights
//	added: 2026-11-01
func TestACityGivenLightsIsNotSodium(t *testing.T) {
	world, _ := made(t, nought)
	world.Lights = lights(t)
	stone, sodium := glow(t, "stone"), glow(t, "sodium")
	for _, tile := range tiles(world) {
		if world.Paint(tile) == stone && world.Shine().Paint(tile) == sodium {
			t.Errorf("a city at %v given lights glows sodium", tile)
		}
	}
}

// ring is the test ring's fields, the inside of a ring world, as the
// orbital scene paints, its cities sprawling so far.
func ring(test reporter, sprawl float64) biome.Fields {
	test.Helper()
	//ninja:vow stranger hexes makes no tiling; a Band is a plain value
	tiling := hexes.Band{Radius: picked(test, "band-radius"),
		Width: picked(test, "band-width"), Around: int(picked(test,
			"band-around"))}
	return biome.Fields{Tiling: tiling,
		Seed:  uint64(picked(test, "band-seed")),
		Scale: picked(test, "scale"), Sprawl: sprawl}
}

// sprawled is the test ring with its cities' lights spreading, in some
// colours.
func sprawled(test testing.TB, colours []maths.Light) *biome.World {
	test.Helper()
	spread := ring(test, picked(test, "sprawl"))
	world := biome.Make(spread)
	world.Lights = colours
	return world
}

// darkCities is how many of a world's cities give off nothing, and how
// many give off something.
func darkCities(test reporter, world *biome.World) (dim, lit int) {
	stone := glow(test, "stone")
	for _, tile := range tiles(world) {
		switch {
		case world.Paint(tile) != stone:
		case world.Shine().Paint(tile) == dark():
			dim++
		default:
			lit++
		}
	}
	return dim, lit
}

// TestASmallSprawlStillSprawls
//
//	tests: Glow.sprawled
//	behaviour: a sprawl under one still sprawls, a few cities hearts and lit and the rest, out of reach, dark
//	added: 2026-11-01
func TestASmallSprawlStillSprawls(t *testing.T) {
	small := ring(t, picked(t, "small-sprawl"))
	world := biome.Make(small)
	if dim, lit := darkCities(t, world); dim == nought || lit == nought {
		t.Errorf("a small sprawl leaves %d cities dark and %d lit", dim, lit)
	}
}

// TestNoSprawlLeavesNoCityDark
//
//	tests: Glow.sprawled
//	behaviour: with no sprawl no city is dark, each glowing on its own
//	anti-test of: TestASmallSprawlStillSprawls
//	added: 2026-11-01
func TestNoSprawlLeavesNoCityDark(t *testing.T) {
	world := biome.Make(ring(t, nought))
	if dim, lit := darkCities(t, world); dim != nought || lit == nought {
		t.Errorf("no sprawl leaves %d cities dark and %d lit", dim, lit)
	}
}

// brightestOf is the most any channel of some lights is.
func brightestOf(colours []maths.Light) float64 {
	var most float64
	for _, colour := range colours {
		for _, channel := range []float64{colour.R, colour.G, colour.B} {
			most = math.Max(most, channel)
		}
	}
	return most
}

// TestNoSprawlLightsNothingPastTheCities
//
//	tests: Glow.sprawled
//	behaviour: with no sprawl and lights given, no land past a city's own tile gives off light
//	anti-test of: TestASprawlLightsTheLandAndNeverTheSea
//	added: 2026-12-10
func TestNoSprawlLightsNothingPastTheCities(t *testing.T) {
	world := biome.Make(ring(t, nought))
	world.Lights = lights(t)
	stone := glow(t, "stone")
	for _, tile := range tiles(world) {
		paint, got := world.Paint(tile), world.Shine().Paint(tile)
		if paint != stone && paint != terran(lava) && got != dark() {
			t.Errorf("%v, painted %v, gives off %v with no sprawl", tile,
				paint, got)
		}
	}
}

// TestASprawlLightsTheLandAndNeverTheSea
//
//	tests: Glow.sprawled
//	behaviour: a sprawl lights the land round its cities' hearts, never the sea, no brighter than its brightest
//	added: 2026-11-01
func TestASprawlLightsTheLandAndNeverTheSea(t *testing.T) {
	world := sprawled(t, lights(t))
	stone := glow(t, "stone")
	most := brightestOf(world.Lights) * picked(t, "brightest")
	beyond := nought
	for _, tile := range tiles(world) {
		paint, got := world.Paint(tile), world.Shine().Paint(tile)
		if paint == terran(lava) {
			continue
		}
		lit := got != dark()
		if lit && water(paint) {
			t.Errorf("%v, painted as water, gives off %v", tile, got)
		}
		if lit && paint != stone {
			beyond++
		}
		if got.R > most || got.G > most || got.B > most {
			t.Errorf("%v gives off %v, past %v", tile, got, most)
		}
	}
	if beyond == nought {
		t.Error("no city's light reaches past its own tiles")
	}
}

// TestASprawlGivenLightsIsNotAllSodium
//
//	tests: Glow.sprawled
//	behaviour: a sprawl given three lights lights some land in a colour that is not sodium's
//	anti-test of: TestASprawlGivenNoLightsIsSodium
//	added: 2026-12-10
func TestASprawlGivenLightsIsNotAllSodium(t *testing.T) {
	world := sprawled(t, lights(t))
	sodium, within := glow(t, "sodium"), picked(t, "within")
	apart := nought
	for _, tile := range tiles(world) {
		got := world.Shine().Paint(tile)
		if world.Paint(tile) == terran(lava) || got == dark() {
			continue
		}
		share := got.R / sodium.R
		if !(math.Abs(got.G-share*sodium.G) <= within) ||
			!(math.Abs(got.B-share*sodium.B) <= within) {
			apart++
		}
	}
	if apart == nought {
		t.Error("a sprawl given three lights lights only in sodium's colour")
	}
}

// TestASprawlGivenNoLightsIsSodium
//
//	tests: Glow.sprawled
//	behaviour: a sprawl given no lights is sodium's colour wherever it lights, only dimmer or brighter
//	added: 2026-11-01
func TestASprawlGivenNoLightsIsSodium(t *testing.T) {
	world := sprawled(t, nil)
	sodium, within := glow(t, "sodium"), picked(t, "within")
	lit := nought
	for _, tile := range tiles(world) {
		got := world.Shine().Paint(tile)
		if world.Paint(tile) == terran(lava) || got == dark() {
			continue
		}
		lit++
		share := got.R / sodium.R
		if !(math.Abs(got.G-share*sodium.G) <= within) ||
			!(math.Abs(got.B-share*sodium.B) <= within) {
			t.Errorf("%v gives off %v, not sodium's colour", tile, got)
		}
	}
	if lit == nought {
		t.Error("a sprawl given no lights lights nothing")
	}
}
