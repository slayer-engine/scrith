package maths_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAVectorsArithmetic
//
//	tests: Vec.Add, Vec.Sub, Vec.Scale, Vec.Neg
//	behaviour: the arithmetic of a vector gives each answer worked by hand and kept in vectors.csv
//	added: 2026-11-01
func TestAVectorsArithmetic(test *testing.T) {
	first, second := vector(test, "a"), vector(test, "b")
	exactly(test, "add", first.Add(second), vector(test, "a plus b"))
	exactly(test, "sub", first.Sub(second), vector(test, "a minus b"))
	doubling := picked(test, "doubling")
	exactly(test, "scale", first.Scale(doubling), vector(test, "a doubled"))
	exactly(test, "neg", first.Neg(), vector(test, "a negated"))
	exactly(test, "cross", first.Cross(second), vector(test, "a cross b"))
}

// TestTheAxesCrossRightHanded
//
//	tests: Vec.Cross
//	behaviour: the cross products of the three axes taken in turn follow the right-hand rule
//	added: 2026-11-01
func TestTheAxesCrossRightHanded(test *testing.T) {
	exactly(test, "x cross y", maths.XAxis.Cross(maths.YAxis), maths.ZAxis)
	exactly(test, "y cross z", maths.YAxis.Cross(maths.ZAxis), maths.XAxis)
	exactly(test, "z cross x", maths.ZAxis.Cross(maths.XAxis), maths.YAxis)
}

// TestTheAxesAreWhatTheyAreNamed
//
//	tests: package
//	behaviour: up is the y axis, and each axis is the unit vector its name says
//	added: 2026-11-01
func TestTheAxesAreWhatTheyAreNamed(test *testing.T) {
	exactly(test, "x", maths.XAxis, vector(test, "one on x"))
	exactly(test, "y", maths.YAxis, vector(test, "one on y"))
	exactly(test, "z", maths.ZAxis, vector(test, "up from z"))
	exactly(test, "up", maths.Up, maths.YAxis)
}

// TestARayIsAtAPointAfterADistance
//
//	tests: Ray.Point
//	behaviour: a ray is at its start plus its direction times the distance, along its way
//	added: 2026-11-01
func TestARayIsAtAPointAfterADistance(test *testing.T) {
	ray := maths.Ray{At: vector(test, "ray start"), Dir: vector(test, "down")}
	point := ray.Point(picked(test, "doubling"))
	exactly(test, "point", point, vector(test, "ray end"))
}

// TestADotProductAndALength
//
//	tests: Vec.Dot, Vec.Len
//	behaviour: dot products and lengths of the vectors in vectors.csv are as worked by hand
//	added: 2026-11-01
func TestADotProductAndALength(test *testing.T) {
	first, second := vector(test, "a"), vector(test, "b")
	if got, want := first.Dot(second), picked(test, "dot-of-a-and-b"); got != want {
		test.Errorf("dot %v, want %v", got, want)
	}
	long := vector(test, "three four nought")
	if got, want := long.Len(), picked(test, "length-of-three-four-nought"); got != want {
		test.Errorf("len %v, want %v", got, want)
	}
}

// TestNearIsWithin
//
//	tests: Vec.Near
//	behaviour: two points are near when within a distance of each other, and the edge of within is in
//	added: 2026-11-01
func TestNearIsWithin(test *testing.T) {
	origin, along := vector(test, "origin"), vector(test, "a tenth along x")
	if !origin.Near(along, picked(test, "near-just-enough")) {
		test.Error("a point a tenth away is not near a tenth")
	}
}

// TestALengthAndADirectionAtEverySize
//
//	tests: Vec.Len, Vec.Unit
//	behaviour: lengths and directions hold from 1e-150 to 1e150, inside what a float can square, to 1e-12
//	added: 2026-11-01
//
// The size is inside what a float can square; the tolerance is one part in
// 1e-12.
func TestALengthAndADirectionAtEverySize(test *testing.T) {
	for _, row := range read(test, scalesFile) {
		scale := float(test, row, "scale")
		sized := vector(test, "three four nought").Scale(scale)
		want := picked(test, "length-of-three-four-nought") * scale
		if got := sized.Len(); !(math.Abs(got/want-unity) <= picked(test, "one-part-in")) {
			test.Errorf("%s: a vector of 3, 4, 0 times %v is %v long",
				row["name"], scale, got)
		}
		direction := vector(test, "three four nought as a direction")
		if !sized.Unit().Near(direction, picked(test, "tight")) {
			test.Errorf("%s: the direction is %v, want %v", row["name"],
				sized.Unit(), direction)
		}
	}
}

// TestADirectionIsAsItWasWorkedBefore
//
//	tests: Vec.Unit, Vec.Len
//	behaviour: the direction and length of the sample vectors are exactly as the arithmetic worked them
//	added: 2026-11-01
//
// The arithmetic worked before was the square root.
func TestADirectionIsAsItWasWorkedBefore(test *testing.T) {
	for _, name := range []string{"three four nought", "sample one", "sample two"} {
		first := vector(test, name)
		root := math.Sqrt(first.Dot(first))
		was := first.Scale(unity / root)
		exactly(test, name+" points", first.Unit(), was)
		if first.Len() != root {
			test.Errorf("%s is not as long as before", name)
		}
	}
}

// TestVectorFinitenessChecksEveryAxis
//
//	tests: Vec.Finite
//	behaviour: coordinates whose precise length is unmeasurable, and the zero vector, are finite
//	added: 2026-11-01
func TestVectorFinitenessChecksEveryAxis(test *testing.T) {
	large := maths.V(math.MaxFloat64, -math.MaxFloat64, 0)
	if !large.Finite() || !(maths.Vec{}).Finite() {
		test.Fatal("finite coordinates were rejected")
	}
}
