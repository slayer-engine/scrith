package warp

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestCurvedSplineReportsPositiveLengthAboveChordAndPositiveCurvature
//
//	tests: NewCurve, Curve.Length, Curve.Segments, Curve.Bounds, Curve.MaxCurvature
//	behaviour: an S-bend curve is strictly longer than its chord and has positive curvature
//	anti-test of: TestStraightCurveMeasuresExactLengthAndBounds
//	added: 2026-12-11
func TestCurvedSplineReportsPositiveLengthAboveChordAndPositiveCurvature(
	t *testing.T,
) {
	curve := sBendDuctCurve(t)
	chord := maths.V(0.70, 0.16, 2.0).Len()
	if curve.Segments() != 2 {
		t.Fatalf("segments = %d, want 2", curve.Segments())
	}
	if !(curve.Length() > chord) {
		t.Fatalf("S-bend length %g must exceed chord %g",
			curve.Length(), chord)
	}
	if !(curve.MaxCurvature() > 0.1) {
		t.Fatalf("S-bend max curvature = %g, want > 0.1",
			curve.MaxCurvature())
	}
	// Asymmetric speed-dip curve peaks in curvature at an interior speed minimum.
	dip, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0.3, 2.7)},
		{Point: maths.V(0, 0, 1), Tangent: maths.V(0, -0.3, 2.9)},
	}, maths.XAxis)
	if err != nil {
		t.Fatalf("speed-dip curve refused: %v", err)
	}
	if !(dip.MaxCurvature() > 10) {
		t.Fatalf("speed-dip max curvature = %g, want > 10", dip.MaxCurvature())
	}
}

// TestOutOfDomainCurveQueriesAreRefused
//
//	tests: Curve.AtParameter, Curve.AtLength
//	behaviour: parameters outside [0, 1] and arc lengths outside [0, Length()] return ErrOutOfDomain
//	anti-test of: TestDoubleReflectionFramesStayOrthonormalThroughInflection
//	added: 2026-12-11
func TestOutOfDomainCurveQueriesAreRefused(t *testing.T) {
	curve := sBendDuctCurve(t)
	for _, badT := range []float64{-0.01, 1.01, math.NaN(), math.Inf(1)} {
		if _, err := curve.AtParameter(badT); !errors.Is(err, ErrOutOfDomain) {
			t.Errorf("AtParameter(%v): err=%v, want ErrOutOfDomain",
				badT, err)
		}
	}
	for _, badS := range []float64{-0.01, curve.Length() + 0.01, math.NaN()} {
		if _, err := curve.AtLength(badS); !errors.Is(err, ErrOutOfDomain) {
			t.Errorf("AtLength(%v): err=%v, want ErrOutOfDomain", badS, err)
		}
	}
}

// TestUniformSpeedStraightCurveMatchesParameterAndArcLengthMidpoints
//
//	tests: Curve.AtParameter, Curve.AtLength
//	behaviour: on a constant-speed straight curve, midpoint parameter and midpoint arc length coincide
//	anti-test of: TestParameterAndArcLengthDifferOnNonUniformSpeedCurve
//	added: 2026-12-11
func TestUniformSpeedStraightCurveMatchesParameterAndArcLengthMidpoints(
	t *testing.T,
) {
	curve := straightDuctCurve(t)
	byParam, err := curve.AtParameter(0.5)
	if err != nil {
		t.Fatal(err)
	}
	byLen, err := curve.AtLength(curve.Length() * 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if !byParam.Origin.Near(byLen.Origin, 1e-12) {
		t.Fatalf("param origin %v != arc origin %v",
			byParam.Origin, byLen.Origin)
	}
}

// TestCurveNearestOnEndpointClampsOutsideRange
//
//	tests: Curve.Nearest
//	behaviour: a probe past the end of a straight curve clamps to the terminal knot rather than extrapolating
//	anti-test of: TestCurveNearestMatchesDenseReferenceOnSBend
//	added: 2026-12-11
func TestCurveNearestOnEndpointClampsOutsideRange(t *testing.T) {
	curve := straightDuctCurve(t)
	got := curve.Nearest(maths.V(0, 0, 5))
	if !got.Point.Near(maths.V(0, 0, 1), 1e-12) ||
		math.Abs(got.Distance-4.0) > 1e-12 || got.Parameter != 1 {
		t.Fatalf("got %+v, want clamped end at (0,0,1) dist 4", got)
	}
}

// TestValidVerticalCurveWithHorizontalUpIsAccepted
//
//	tests: NewCurve
//	behaviour: a vertical curve whose up seed is orthogonal to Y succeeds where up=Up is refused
//	anti-test of: TestNewCurveRefusesInvalidInputs
//	added: 2026-12-11
func TestValidVerticalCurveWithHorizontalUpIsAccepted(t *testing.T) {
	curve, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.Up},
		{Point: maths.V(0, 1, 0), Tangent: maths.Up},
	}, maths.XAxis)
	if err != nil {
		t.Fatalf("vertical curve with X up refused: %v", err)
	}
	if math.Abs(curve.Length()-1.0) > 1e-12 {
		t.Fatalf("length = %g, want 1", curve.Length())
	}
}

// TestFrameCannotUseOneReflection
//
//	tests: doubleReflect
//	behaviour: neither a tiny chord nor a vanished second normal can mirror the frame
//	anti-test of: TestFrameTableNeighbours
//	added: 2026-12-27
func TestFrameCannotUseOneReflection(t *testing.T) {
	for _, chord := range []maths.Vec{maths.V(1e-18, 0, 0), maths.XAxis} {
		tangent := maths.ZAxis
		if chord.X < 1 {
			tangent = maths.V(2e-15, 0, 1).Unit()
		}
		got := doubleReflect(maths.Vec{}, maths.Identity, chord, tangent)
		if !(got.X.X > 0 && got.Y.Y > 0 && got.Z == tangent && math.Abs(got.X.Dot(tangent)) < 1e-18) {
			t.Fatalf("isolated reflection at %v: %+v", chord, got)
		}
	}
}
