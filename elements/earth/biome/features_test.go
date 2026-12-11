package biome_test

import (
	"reflect"
	"testing"

	"github.com/slayer-engine/scrith/elements/earth/biome"
	"github.com/slayer-engine/scrith/maths/hexes"
)

// TestADrownedWorldExposesNoFeatures
//
//	tests: World.Features
//	behaviour: a world all under the sea has no river, volcano, city or highland to expose
//	anti-test of: TestBiomeFeaturesExposeExistingWorldWithoutChangingItsPaint
//	added: 2026-12-10
func TestADrownedWorldExposesNoFeatures(t *testing.T) {
	world, _ := made(t, picked(t, "drowned"))
	if got := world.Features(); len(got) != nought {
		t.Errorf("a drowned world exposes %d features", len(got))
	}
}

// TestBiomeFeaturesExposeExistingWorldWithoutChangingItsPaint
//
//	tests: World.Features, World.Paint, Glow.Paint
//	behaviour: reading placement metadata neither regenerates nor recolours the map, and holds no shared storage
//	added: 2026-11-18
func TestBiomeFeaturesExposeExistingWorldWithoutChangingItsPaint(t *testing.T) {
	world := biome.Make(biome.Fields{Tiling: hexes.Sphere{Splits: 24}, Seed: 31,
		Sea: -.08, Scale: .8})
	features := world.Features()
	volcanoes, cities := 0, 0
	for _, feature := range features {
		if feature.Volcano {
			volcanoes++
		}
		if feature.City {
			cities++
		}
		if feature.At != world.Tiling.Centre(feature.Tile) || feature.HeightAboveSea != world.Height(feature.At)-world.Sea {
			t.Fatal("feature coordinates or relief diverged")
		}
	}
	if volcanoes != world.Volcanoes || cities != world.Cities {
		t.Fatal("feature source maps diverged")
	}
	if !reflect.DeepEqual(features, world.Features()) {
		t.Fatal("feature order changed")
	}
	if len(features) == 0 {
		t.Fatal("empty feature test fixture")
	}
	tile := features[0].Tile
	paint, glow := world.Paint(tile), world.Shine().Paint(tile)
	features[0].City = !features[0].City
	if reflect.DeepEqual(features, world.Features()) {
		t.Fatal("metadata exposes mutable storage")
	}
	if world.Paint(tile) != paint || world.Shine().Paint(tile) != glow {
		t.Fatal("metadata changed legacy output")
	}
}

// TestWaterAtFindsRiversAndLakes
//
//	tests: World.WaterAt
//	behaviour: mapped rivers and lakes are water where they lie
//	added: 2026-12-10
func TestWaterAtFindsRiversAndLakes(t *testing.T) {
	world := biome.Make(biome.Fields{Tiling: hexes.Sphere{Splits: 24}, Seed: 31,
		Sea: -.08, Scale: .8})
	rivers := 0
	for _, feature := range world.Features() {
		if feature.River {
			rivers++
			if !world.WaterAt(feature.At) {
				t.Errorf("the river at %v is not water", feature.At)
			}
		}
	}
	if rivers == 0 {
		t.Fatal("the fixture has no river")
	}
}

// TestWaterAtLeavesHighlandDry
//
//	tests: World.WaterAt
//	behaviour: highland away from a river is not water
//	anti-test of: TestWaterAtFindsRiversAndLakes
//	added: 2026-12-10
func TestWaterAtLeavesHighlandDry(t *testing.T) {
	world := biome.Make(biome.Fields{Tiling: hexes.Sphere{Splits: 24}, Seed: 31,
		Sea: -.08, Scale: .8})
	dry := 0
	for _, feature := range world.Features() {
		if feature.Highland && !feature.River {
			dry++
			if world.WaterAt(feature.At) {
				t.Errorf("the highland at %v is water", feature.At)
			}
		}
	}
	if dry == 0 {
		t.Fatal("the fixture has no highland away from a river")
	}
}
