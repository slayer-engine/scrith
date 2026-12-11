package arid

import (
	"math"
	"sync"
	"testing"

	"pgregory.net/rapid"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// the numbers the walk's property uses
const (
	// walkSamples and walkExtent are the core's samples a side and its side
	// in metres. Picked: small enough that every check builds its sea fast,
	// and under the largest period the cascades have at any wind drawn.
	walkSamples, walkExtent = 17, 64.0
	// walkSteps is the walk's step limit in the property: a grazing ray
	// closes on the surface for as long as it is let, and the sign of what
	// it has walked is the same at any limit.
	walkSteps = 2000
	// walkReach is how far along a ray the walk may go, in ray lengths.
	walkReach = 400.0
)

// walkSeas is how many seas the property draws from: winds from a breeze
// to a storm, each with its own fetch, heading, time and seed. Picked: a
// sea costs seconds to make, so ten thousand checks cannot each make one,
// and a dozen make the steepest the generator does with a wind of 30.
const walkSeas = 12

// walkCores are the cores of the property's seas, made once.
var walkCores = sync.OnceValue(func() []*shape.HeightField {
	cores := make([]*shape.HeightField, walkSeas)
	for index := range cores {
		made, err := NewHeightField(HeightFieldConfig{
			Sea: oceantex.Sea{Wind: 3 + 27*float64(index)/(walkSeas-1),
				Fetch:  5000 * math.Pow(10, float64(index%3)),
				Toward: float64(index)},
			Extent: walkExtent, Samples: walkSamples,
			Seed: uint64(index)*7919 + 1, Seconds: float64(index) * 9,
		})
		if err != nil {
			panic(err)
		}
		cores[index] = made
	}
	return cores
})

// walked is what a collar walk did: how many times the sign of the gap
// changed between two of its places without the walk stopping at the second,
// and whether it stopped on the surface.
type walked struct {
	crossings int
	stopped   bool
}

// walkOf is the collar walk of a surface along a ray, from its start to
// reach, watched at every place it measures.
func walkOf(surface *InfiniteMeanContinuation, ray maths.Ray, reach float64,
	steps int) walked {
	var places []float64
	watched := *surface
	watched.steps = steps
	watched.visit = func(along float64) { places = append(places, along) }
	_, stopped := watched.conservativeCollarBound(ray, -1, 0, reach,
		ray.Dir.Len())
	result := walked{stopped: stopped}
	for index := 1; index < len(places); index++ {
		point := ray.Point(places[index])
		gap, before := surface.Distance(point),
			surface.Distance(ray.Point(places[index-1]))
		onIt := math.Abs(gap) <= continuationResidualTolerance(point, gap)
		if (gap < 0) != (before < 0) && !onIt {
			result.crossings++
		}
	}
	return result
}

// TestTheCollarWalkNeverStepsOverTheSurface
//
//	tests: InfiniteMeanContinuation.conservativeCollarBound
//	behaviour: over a dozen seas the gap's sign changes between two steps of the walk only where it stops
//	anti-test of: TestAWalkOfDoubleStridesStepsOverTheSurface
//	added: 2026-12-10
//
// The seas run from a breeze to a storm, with collars, edges and rays
// picked rapidly.
func TestTheCollarWalkNeverStepsOverTheSurface(t *testing.T) {
	var onTheSurface, steepest float64
	rapid.Check(t, func(t *rapid.T) {
		core := walkCores()[rapid.IntRange(0, walkSeas-1).Draw(t, "sea")]
		collar := rapid.Float64Range(1, walkExtent).Draw(t, "collar")
		build := NewInfiniteMeanContinuation
		if rapid.Bool().Draw(t, "bounded") {
			build = NewBoundedInfiniteMeanContinuation
		}
		surface, err := build(core, 0, collar)
		if err != nil {
			t.Skip(err)
		}
		span := rapid.Float64Range(-1, 1)
		ray := maths.Ray{
			At: maths.V(rapid.Float64Range(-150, 150).Draw(t, "east"),
				rapid.Float64Range(-3, 12).Draw(t, "height"),
				rapid.Float64Range(-150, 150).Draw(t, "south")),
			Dir: maths.V(span.Draw(t, "dx"), span.Draw(t, "dy"),
				span.Draw(t, "dz")),
		}
		if !(ray.Dir.Len() > 1e-3) {
			t.Skip("no direction")
		}
		got := walkOf(surface, ray, walkReach, walkSteps)
		if got.crossings != 0 {
			t.Fatalf("the walk stepped over the surface %d times along %v",
				got.crossings, ray)
		}
		if got.stopped {
			onTheSurface++
		}
		steepest = math.Max(steepest, 1/surface.finite.slant)
	})
	if onTheSurface == 0 {
		t.Fatal("no walk came to the surface: the property showed nothing")
	}
	t.Logf("%g walks stopped on a surface; the steepest bound was %g a metre",
		onTheSurface, steepest)
}

// TestAWalkOfDoubleStridesStepsOverTheSurface
//
//	tests: InfiniteMeanContinuation.conservativeCollarBound
//	behaviour: a walk whose steps are two gaps long is found stepping over a flat surface
//	anti-test of: TestTheCollarWalkNeverStepsOverTheSurface
//	added: 2026-12-10
//
// It is the same check as for the walk of one gap, which does not step over.
func TestAWalkOfDoubleStridesStepsOverTheSurface(t *testing.T) {
	const doubled, plenty = 2, 50
	whole := flatInfinite(t)
	if got := walkOf(whole, downward(), walkReach, plenty); got.crossings != 0 ||
		!got.stopped {
		t.Errorf("a walk of one gap per step: %+v, want it stopped on the "+
			"surface having crossed none", got)
	}
	long := flatInfinite(t)
	long.stride = doubled
	if got := walkOf(long, downward(), walkReach, plenty); got.crossings == 0 {
		t.Errorf("a walk of two gaps per step crossed nothing: %+v", got)
	}
}
