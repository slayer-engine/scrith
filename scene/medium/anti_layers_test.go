package medium_test

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/medium"
)

// antiLayersHigher is how much higher than the fixture's a deck's base is
// raised, to put the same profile at other heights.
const antiLayersHigher = 1

// antiLayersBeyond is how far past a clipped box's face a point is taken.
const antiLayersBeyond = 1

// TestADeckOfAnotherBaseDoesNotHaveTheSameProfileAtTheSameHeights
//
//	tests: NewDeck
//	behaviour: a deck whose base is raised is not the fixture's at its sample heights
//	anti-test of: TestDeckKeepsALevelProfileAndClipsTheLandscape
//	added: 2026-12-10
func TestADeckOfAnotherBaseDoesNotHaveTheSameProfileAtTheSameHeights(
	test *testing.T) {
	data := readLayerData(test)
	fixture := readDeckFixture(test)
	deck, err := medium.NewDeck(data.Weather, data.Bounds,
		fixture.Ground.height, fixture.Base+antiLayersHigher)
	if err != nil {
		test.Fatal(err)
	}
	for _, sample := range fixture.Samples {
		if math.Abs(deck.Density(sample.At)-sample.Density) >
			data.Tolerance {
			return
		}
	}
	test.Error("a deck of another base has the fixture's every density")
}

// TestADeckHasNoDensityBeyondTheFacesItWasClippedAt
//
//	tests: NewDeck
//	behaviour: a deck clipped to a box has no density a unit past its side faces
//	anti-test of: TestDeckRetainsDensityAtClippedSupportFaces
//	added: 2026-12-10
func TestADeckHasNoDensityBeyondTheFacesItWasClippedAt(test *testing.T) {
	data := readLayerData(test)
	fixture := readDeckFixture(test)
	deck, err := medium.NewDeck(data.Weather, fixture.Clipped,
		fixture.Ground.height, fixture.Base)
	if err != nil {
		test.Fatal(err)
	}
	middle := (fixture.Clipped.Min.Y + fixture.Clipped.Max.Y) / 2
	for _, past := range []maths.Vec{
		maths.V(fixture.Clipped.Max.X+antiLayersBeyond, middle, 0),
		maths.V(fixture.Clipped.Min.X-antiLayersBeyond, middle, 0),
		maths.V(0, middle, fixture.Clipped.Max.Z+antiLayersBeyond),
		maths.V(0, middle, fixture.Clipped.Min.Z-antiLayersBeyond)} {
		if got := deck.Density(past); got != layerNothing {
			test.Errorf("a clipped deck has %v at %v", got, past)
		}
	}
}

// TestALayerWithNoWindIsNotCarriedByTime
//
//	tests: Layer.Tick
//	behaviour: a layer with no wind has the same density at every probe after a tick as before it
//	anti-test of: TestLayerAdvectsWithoutChangingTheOriginalFrame
//	added: 2026-12-10
func TestALayerWithNoWindIsNotCarriedByTime(test *testing.T) {
	data := readLayerData(test)
	weather := data.Weather
	weather.Coverage = data.Advection.Coverage
	weather.Wind = maths.V(layerNothing, layerNothing, layerNothing)
	var flat layerFloor
	layer, err := medium.NewLayer(weather, data.Bounds, flat.height)
	if err != nil {
		test.Fatal(err)
	}
	elapsed := time.Duration(data.Advection.Seconds * float64(time.Second))
	moved := layer.Tick(elapsed)
	for _, probe := range data.Advection.Probes {
		if moved.Density(probe) != layer.Density(probe) {
			test.Fatalf("a layer with no wind moved at %v", probe)
		}
	}
}
