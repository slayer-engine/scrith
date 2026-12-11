package footprint_test

import (
	"math"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/footprint"
)

// TestACentrePointIsInsideEveryPlane
//
//	tests: Perspective.Assess
//	behaviour: a point straight ahead is visible, and with no displacement has no pixel error
//	anti-test of: TestAllFiveFrustumPlanesRetainTheirBoundary
//	added: 2026-12-10
func TestACentrePointIsInsideEveryPlane(t *testing.T) {
	view := checkedView(t, readPinhole(t), 1, maths.Local())
	got, err := view.Assess(pointBox(maths.V(0, 0, -100)), measure.Metres(0))
	if err != nil || !got.Visible || got.Limited || got.Pixels != 0 {
		t.Errorf("a point straight ahead gave %+v, %v", got, err)
	}
}

// TestTheUnturnedCameraDoesNotSeeEast
//
//	tests: Perspective.Assess
//	behaviour: the point 100 metres east of the origin is behind a camera that looks down minus z
//	anti-test of: TestAChangedPoseKeepsTheIndependentCentreBound
//	added: 2026-12-10
func TestTheUnturnedCameraDoesNotSeeEast(t *testing.T) {
	view := checkedView(t, readPinhole(t), 1, maths.Local())
	got, err := view.Assess(pointBox(maths.V(100, 0, 0)), measure.Metres(1))
	if err != nil || got.Visible {
		t.Errorf("a point abeam the unturned camera gave %+v, %v", got, err)
	}
}

// TestMoreDisplacementBoundsMorePixels
//
//	tests: Perspective.Assess
//	behaviour: two metres of displacement bounds more pixels than one, so the bound is not a constant
//	anti-test of: TestPinholeBoundsMatchIndependentRationalFixtures
//	added: 2026-12-10
func TestMoreDisplacementBoundsMorePixels(t *testing.T) {
	view := checkedView(t, readPinhole(t), 1, maths.Local())
	box := pointBox(maths.V(0, 0, -100))
	one, _ := view.Assess(box, measure.Metres(1))
	two, _ := view.Assess(box, measure.Metres(2))
	if !(two.Pixels > one.Pixels && one.Pixels > 0) {
		t.Errorf("one metre bounds %v pixels, two metres %v", one.Pixels, two.Pixels)
	}
}

// TestAUsableFieldAndPoseAreAccepted
//
//	tests: New
//	behaviour: a quarter turn of field and the local pose make a view
//	anti-test of: TestInvalidFieldsAndPosesAreRefused
//	added: 2026-12-10
func TestAUsableFieldAndPoseAreAccepted(t *testing.T) {
	if _, err := footprint.New(maths.Local(), measure.Radians(math.Pi/2),
		1000, 500, 1, measure.Metres(1)); err != nil {
		t.Errorf("a usable view was refused: %v", err)
	}
}

// TestAUsableRasterIsAccepted
//
//	tests: New
//	behaviour: a raster with width, height, aspect and near distance all given makes a view
//	anti-test of: TestRasterAspectAndNearDistanceMustBeUsable
//	added: 2026-12-10
func TestAUsableRasterIsAccepted(t *testing.T) {
	if _, err := footprint.New(maths.Local(), measure.Radians(math.Pi/2),
		1, 1, 2, measure.Metres(0.001)); err != nil {
		t.Errorf("a usable raster was refused: %v", err)
	}
}

// TestACheckedViewAssessesAValidBox
//
//	tests: Perspective.Assess
//	behaviour: a checked view, an ordered box and a displacement of nothing are assessed without refusal
//	anti-test of: TestUncheckedViewsAndInvalidBoundsCannotCull
//	added: 2026-12-10
func TestACheckedViewAssessesAValidBox(t *testing.T) {
	view := checkedView(t, readPinhole(t), 1, maths.Local())
	if _, err := view.Assess(pointBox(maths.V(0, 0, -100)), measure.Metres(0)); err != nil {
		t.Errorf("a valid box was refused: %v", err)
	}
}

// TestAProperTurnIsAccepted
//
//	tests: New
//	behaviour: a quarter turn about the vertical axis, whose axes are unit and square, is accepted
//	anti-test of: TestPoseOrientationMustBeAProperTurn
//	added: 2026-12-10
func TestAProperTurnIsAccepted(t *testing.T) {
	turn := maths.Orientation{X: maths.V(0, 0, 1), Y: maths.V(0, 1, 0), Z: maths.V(-1, 0, 0)}
	_, err := footprint.New(maths.Subspace{Scale: 1, Orientation: turn},
		measure.Radians(math.Pi/2), 200, 100, 1, measure.Metres(0.1))
	if err != nil {
		t.Errorf("a proper turn was refused: %v", err)
	}
}

// pointNoise is the most a point box may span: the outward rounding of
// nothing is a few hundred-trillionths of a pixel, picked well under one.
const pointNoise = 1e-9

// TestABoxThatIsOnePointHasNoDiagonal
//
//	tests: Perspective.Span
//	behaviour: a box that is one point has a screen rectangle of no size, so it spans no pixels
//	anti-test of: TestSpanIsTheDiagonalOfTheScreenRectangle
//	added: 2026-12-10
func TestABoxThatIsOnePointHasNoDiagonal(t *testing.T) {
	got, err := spanView(t, maths.Local()).Span(pointBox(maths.V(1, 1, -10)))
	if err != nil || !got.Visible || got.Limited || got.Pixels > pointNoise {
		t.Errorf("a point box gave %+v, %v, want visible, not limited, no pixels", got, err)
	}
}

// TestAnOrdinaryBoxIsNotLimited
//
//	tests: Perspective.Span
//	behaviour: a box well beyond the near plane and of ordinary size is visible, not limited, with a finite span
//	anti-test of: TestSpanKeepsWhatItCannotBound
//	added: 2026-12-10
func TestAnOrdinaryBoxIsNotLimited(t *testing.T) {
	got, err := spanView(t, maths.Local()).Span(
		maths.Box{Min: maths.V(-1, -1, -20), Max: maths.V(1, 1, -10)})
	if err != nil || !got.Visible || got.Limited || got.Pixels >= math.MaxFloat64 {
		t.Errorf("an ordinary box gave %+v, %v", got, err)
	}
}

// TestAnOrdinaryBoxInCameraSpaceIsAssessed
//
//	tests: Perspective.Assess
//	behaviour: a box of ordinary size is assessed without refusal, where one that overflows camera space is refused
//	anti-test of: TestAssessRetainsWhatArithmeticCannotBound
//	added: 2026-12-10
func TestAnOrdinaryBoxInCameraSpaceIsAssessed(t *testing.T) {
	box := maths.Box{Min: maths.V(-1, -1, -50), Max: maths.V(1, 1, -40)}
	if _, err := spanView(t, maths.Local()).Assess(box, measure.Metres(0)); err != nil {
		t.Errorf("an ordinary box was refused: %v", err)
	}
}

// TestAnOrdinaryFieldWithLittleDepthLeftIsNotLimited
//
//	tests: Perspective.Assess
//	behaviour: a displacement leaving a millionth of the depth, under an ordinary field, has a finite bound
//	anti-test of: TestAssessRetainsAPixelBoundTooLargeToCount
//	added: 2026-12-10
//
// Held in full: a displacement that leaves a millionth of the depth,
// under an ordinary field, still has a finite pixel bound.
func TestAnOrdinaryFieldWithLittleDepthLeftIsNotLimited(t *testing.T) {
	view, err := footprint.New(maths.Local(), measure.Radians(math.Pi/2),
		200, 100, 1, measure.Metres(1e-20))
	if err != nil {
		t.Fatal(err)
	}
	point := pointBox(maths.V(0, 0, -1))
	got, err := view.Assess(point, measure.Metres(0.999999))
	if err != nil || !got.Visible || got.Limited || got.Pixels >= math.MaxFloat64 {
		t.Errorf("an ordinary field gave %+v, %v", got, err)
	}
}
