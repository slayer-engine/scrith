package shape

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// bump is three by three samples over two across, level but for a metre-high
// peak at the middle: a field whose cells are not all one plane.
func bump(t *testing.T) *HeightField {
	t.Helper()
	heights := make([]float64, 9)
	heights[4] = 1
	field, err := NewHeightField(heights, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	return field
}

// TestAFlatFieldKeepsTheWholeDistanceAbove
//
//	tests: HeightField.Distance
//	behaviour: over a level field the distance is the whole height above it, since its slant is one
//	anti-test of: TestADiagonalPlaneIsNotOverstated
//	added: 2026-12-10
func TestAFlatFieldKeepsTheWholeDistanceAbove(t *testing.T) {
	if got := flat(t, 0).Distance(maths.V(0, 5, 0)); math.Abs(got-5) > 1e-12 {
		t.Errorf("five over a level field the distance is %v", got)
	}
}

// TestASlopedFieldsDistanceIsLessThanTheHeightAboveIt
//
//	tests: HeightField.Distance
//	behaviour: three metres over a diagonal plane's foot the distance is three over root three, under the three
//	anti-test of: TestDistanceNeverExceedsTheSampledTruth
//	added: 2026-12-10
func TestASlopedFieldsDistanceIsLessThanTheHeightAboveIt(t *testing.T) {
	field := planeField(t, 5, 2, 0)
	got := field.Distance(maths.V(0, 3, 0))
	if !(got < 3) || math.Abs(got-3/math.Sqrt(3)) > 1e-9 {
		t.Errorf("over a diagonal plane the distance is %v", got)
	}
}

// TestARayLiftedWellOffTheSurfaceAndAimedDownMeetsIt
//
//	tests: HeightField.Hit
//	behaviour: a ray started a metre over level ground and aimed down meets it a metre along
//	anti-test of: TestHeightFieldHitLeavesTheSurfaceItStandsOn
//	added: 2026-12-10
func TestARayLiftedWellOffTheSurfaceAndAimedDownMeetsIt(t *testing.T) {
	ray := maths.Ray{At: maths.V(0, 1, 0), Dir: maths.V(0, -1, 0)}
	if along, hit := flat(t, 0).Hit(ray, 0, 10); !hit ||
		math.Abs(along-1) > 1e-9 {
		t.Errorf("met at %v, %t, want a metre", along, hit)
	}
}

// TestARayStartedBeyondTheDepartureMeetsTheSurface
//
//	tests: HeightField.Hit
//	behaviour: a ray started five over a diagonal plane's foot and aimed straight down meets it five along
//	anti-test of: TestARayStartedWithinTheDepartureLeavesTheSurface
//	added: 2026-12-10
func TestARayStartedBeyondTheDepartureMeetsTheSurface(t *testing.T) {
	ray := maths.Ray{At: maths.V(0, 5, 0), Dir: maths.V(0, -1, 0)}
	if along, hit := planeField(t, 5, 40, 0).Hit(ray, 0, 50); !hit ||
		math.Abs(along-5) > 1e-9 {
		t.Errorf("met at %v, %t, want five", along, hit)
	}
}

// TestARayOverTheSquareMeetsTheFieldInsideIt
//
//	tests: HeightField.Hit
//	behaviour: a ray whose hit is inside the square is met there, where one whose hit is past the edge is not
//	anti-test of: TestHeightFieldHitLeavingOverTheEdgeIsAMiss
//	added: 2026-12-10
func TestARayOverTheSquareMeetsTheFieldInsideIt(t *testing.T) {
	ray := maths.Ray{At: maths.V(1, 5, 1), Dir: maths.V(0, -1, 0)}
	if along, hit := planeField(t, 5, 40, 0).Hit(ray, 0, 50); !hit ||
		math.Abs(along-3) > 1e-9 {
		t.Errorf("met at %v, %t, want three", along, hit)
	}
}

// TestAnUnboundedRangeFromAboveMeetsTheFieldAtItsHeight
//
//	tests: HeightField.Hit
//	behaviour: a valid ray with a range from nought to infinity meets level ground a metre down
//	anti-test of: TestHeightFieldHitClipsUnboundedRangesAndRejectsInvalidRays
//	added: 2026-12-10
func TestAnUnboundedRangeFromAboveMeetsTheFieldAtItsHeight(t *testing.T) {
	ray := maths.Ray{At: maths.V(0, 1, 0), Dir: maths.V(0, -1, 0)}
	if along, hit := flat(t, 0).Hit(ray, 0, math.Inf(1)); !hit ||
		math.Abs(along-1) > 1e-9 {
		t.Errorf("met at %v, %t, want a metre", along, hit)
	}
}

// TestSpectralSlopesOfTheWrongLengthAreRefused
//
//	tests: HeightField.WithApproximateSpectralNormals
//	behaviour: slopes that are not one for each height are refused, where one for each is taken
//	anti-test of: TestApproximateSpectralNormalsAreShadingOnlyAndValidateSlopes
//	added: 2026-12-10
func TestSpectralSlopesOfTheWrongLengthAreRefused(t *testing.T) {
	field := flat(t, 0)
	if made, err := field.WithApproximateSpectralNormals(nil, nil); made != nil ||
		err == nil {
		t.Errorf("no slopes made %v, %v", made, err)
	}
	slopes := make([]float64, len(field.heights))
	if made, err := field.WithApproximateSpectralNormals(slopes,
		slopes); made == nil || err != nil {
		t.Errorf("one slope a height made %v, %v", made, err)
	}
}

// TestSmoothNormalsAreNotExactOnABump
//
//	tests: HeightField.WithApproximateSmoothNormals
//	behaviour: on a peaked field the smoothed shading normal is not the cell's exact geometric normal
//	anti-test of: TestApproximateSmoothNormalsAreExactForAPlane
//	added: 2026-12-10
func TestSmoothNormalsAreNotExactOnABump(t *testing.T) {
	field := bump(t)
	smooth, err := field.WithApproximateSmoothNormals()
	if err != nil {
		t.Fatal(err)
	}
	at := maths.V(0.25, field.height(0.25, 0.25), 0.25)
	if got, exact := smooth.Normal(at), field.GeometricNormal(at); got.Near(
		exact, 1e-6) {
		t.Errorf("the smoothed normal %v is the exact %v", got, exact)
	}
}

// TestDefaultNormalsJumpAcrossACellEdge
//
//	tests: HeightField.Normal
//	behaviour: without smoothing, the normals either side of the edge through the peak differ by more than a tenth
//	anti-test of: TestApproximateSmoothNormalsAreContinuousAcrossCells
//	added: 2026-12-10
func TestDefaultNormalsJumpAcrossACellEdge(t *testing.T) {
	field := bump(t)
	level := field.height(0, 0.5)
	before := field.Normal(maths.V(-1e-9, level, 0.5))
	after := field.Normal(maths.V(1e-9, level, 0.5))
	if before.Sub(after).Len() < 0.1 {
		t.Errorf("the normals %v and %v are alike across the edge", before,
			after)
	}
}
