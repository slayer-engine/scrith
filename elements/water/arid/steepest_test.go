package arid

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"math"
	"math/rand/v2"
	"testing"
)

// TestASteepestRiseIsThatOfItsTwoWaysNeighbours
//
//	tests: steepestOf
//	behaviour: the steepest rise is, to the bit, that found neighbour by neighbour, round the edges
//	added: 2026-12-28
//
//	ft:id=arid.sea.steepest_is_its_neighbours
//	ft:role=regression
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASteepestRiseIsThatOfItsTwoWaysNeighbours(t *testing.T) {
	t.Parallel()
	source := rand.New(rand.NewPCG(3, 5))
	for _, count := range []int{2, 7, 64} {
		values := make([]float64, count*count)
		for at := range values {
			values[at] = source.NormFloat64()
		}
		var east, north float64
		for at, here := range values {
			row, column := at/count, at%count
			east = math.Max(east, math.Abs(values[row*count+(column+1)%count]-here))
			north = math.Max(north, math.Abs(values[((row+1)%count)*count+column]-here))
		}
		want := math.Hypot(east, north) / (11 / float64(count))
		if got := steepestOf(values, count, 11); math.Float64bits(got) !=
			math.Float64bits(want) {
			t.Errorf("%d a side climbs %v, not %v", count, got, want)
		}
	}
}
