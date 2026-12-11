package maths_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"pgregory.net/rapid"
)

// nearestSamples is how many places along a segment a measure is checked
// against, as a stand-in for every place.
const nearestSamples = 32

// nearestTolerance is the relative slack a distance is held to, for the
// rounding of its arithmetic.
const nearestTolerance = 1e-9

// nearestMeasure is a way to measure a point against a segment.
type nearestMeasure func(p, a, b maths.Vec) (distance, t float64)

// nearestFault is what a measure gets wrong about a point and a segment,
// or the empty string where it gets nothing wrong. It holds a measure to
// the three things the brief names, and to the foot of its own t.
func nearestFault(measure nearestMeasure, p, a, b maths.Vec) string {
	distance, t := measure(p, a, b)
	slack := nearestTolerance * (1 + p.Sub(a).Len() + b.Sub(a).Len())
	switch {
	case math.IsNaN(distance) || math.IsNaN(t):
		return "a measure is not a number"
	case t < 0 || t > 1:
		return fmt.Sprintf("t %v is outside [0, 1]", t)
	case distance > p.Sub(a).Len()+slack || distance > p.Sub(b).Len()+slack:
		return fmt.Sprintf("distance %v is more than to an end", distance)
	}
	foot := a.Add(b.Sub(a).Scale(t))
	if math.Abs(p.Sub(foot).Len()-distance) > slack {
		return fmt.Sprintf("distance %v is not to the foot at t %v", distance, t)
	}
	if a == b && (t != 0 || math.Abs(distance-p.Sub(a).Len()) > slack) {
		return "a segment of no length is not measured to its point"
	}
	for step := 0; step <= nearestSamples; step++ {
		share := float64(step) / nearestSamples
		there := a.Add(b.Sub(a).Scale(share))
		if distance > p.Sub(there).Len()+slack {
			return fmt.Sprintf("a place at %v is nearer than %v", share, distance)
		}
	}
	return ""
}

// TestNearestOnSegmentKeepsItsBounds
//
//	tests: NearestOnSegment
//	behaviour: for drawn points and segments the measure holds every property nearestFault checks
//	added: 2026-12-07
func TestNearestOnSegmentKeepsItsBounds(test *testing.T) {
	rapid.Check(test, func(test *rapid.T) {
		p, a, b := anyVec(test, "p"), anyVec(test, "a"), anyVec(test, "b")
		if fault := nearestFault(maths.NearestOnSegment, p, a, b); fault != "" {
			test.Fatal(fault)
		}
	})
}

// TestNearestOnSegmentOfNoLengthIsItsPoint
//
//	tests: NearestOnSegment
//	behaviour: for a segment with the same end twice, the nearest place is that end
//	anti-test of: TestNearestOnSegmentKnownPlaces
//	added: 2026-12-07
func TestNearestOnSegmentOfNoLengthIsItsPoint(test *testing.T) {
	rapid.Check(test, func(test *rapid.T) {
		p, a := anyVec(test, "p"), anyVec(test, "a")
		distance, t := maths.NearestOnSegment(p, a, a)
		// the last bit of a length is the machine's, as fused_arm64_test has it
		if t != 0 || math.Abs(distance-p.Sub(a).Len()) >
			nearestTolerance*(1+distance) {
			test.Fatalf("got %v, %v for a segment of no length", distance, t)
		}
	})
}

// TestNearestOnSegmentKnownPlaces
//
//	tests: NearestOnSegment
//	behaviour: a point nearest the start, the middle or the end gives the worked distance and place
//	added: 2026-12-07
//
// The three places are before the start, beside the middle and past the end.
func TestNearestOnSegmentKnownPlaces(test *testing.T) {
	a, b := maths.V(0, 0, 0), maths.V(4, 0, 0)
	for _, each := range []struct {
		name        string
		p           maths.Vec
		distance, t float64
	}{
		{"before", maths.V(-3, 4, 0), 5, 0},
		{"beside", maths.V(1, 3, 0), 3, 0.25},
		{"past", maths.V(7, 0, 4), 5, 1},
	} {
		distance, t := maths.NearestOnSegment(each.p, a, b)
		if distance != each.distance || t != each.t {
			test.Errorf("%s: got %v, %v, want %v, %v", each.name, distance, t,
				each.distance, each.t)
		}
	}
}

// unclamped is a planted wrong measure: the distance to the whole line.
func unclamped(p, a, b maths.Vec) (float64, float64) {
	along := b.Sub(a)
	t := p.Sub(a).Dot(along) / along.Dot(along)
	return p.Sub(a.Add(along.Scale(t))).Len(), t
}

// unguarded is a planted wrong measure that divides by the length of a
// segment of no length.
func unguarded(p, a, b maths.Vec) (float64, float64) {
	along := b.Sub(a)
	t := math.Min(math.Max(p.Sub(a).Dot(along)/along.Dot(along), 0), 1)
	return p.Sub(a.Add(along.Scale(t))).Len(), t
}

// middling is a planted wrong measure that always answers for the middle.
func middling(p, a, b maths.Vec) (float64, float64) {
	return p.Sub(a.Add(b.Sub(a).Scale(0.5))).Len(), 0.5
}

// TestNearestFaultCatchesWrongMeasures
//
//	tests: NearestOnSegment
//	behaviour: the property check fails against each of three planted wrong measures of distance
//	anti-test of: TestNearestOnSegmentKeepsItsBounds
//	added: 2026-12-07
//
// The wrong measures are the line without its ends, the divided-by-nothing
// segment, and the middle always.
func TestNearestFaultCatchesWrongMeasures(test *testing.T) {
	a, b := maths.V(0, 0, 0), maths.V(4, 0, 0)
	for _, each := range []struct {
		name    string
		measure nearestMeasure
		p, a, b maths.Vec
	}{
		{"unclamped", unclamped, maths.V(9, 2, 0), a, b},
		{"unguarded", unguarded, maths.V(1, 1, 1), a, a},
		{"middling", middling, maths.V(0, 1, 0), a, b},
	} {
		if nearestFault(each.measure, each.p, each.a, each.b) == "" {
			test.Errorf("%s passed the check", each.name)
		}
	}
}
