package warp

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// straightDuctCurve builds a straight centerline along +Z of length 2 m.
func straightDuctCurve(t *testing.T) *Curve {
	t.Helper()
	curve, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, -1), Tangent: maths.V(0, 0, 2)},
		{Point: maths.V(0, 0, 1), Tangent: maths.V(0, 0, 2)},
	}, maths.Up)
	if err != nil {
		t.Fatalf("straightDuctCurve: %v", err)
	}
	return curve
}

// sBendDuctCurve builds a two-segment S-bend centerline passing through an
// inflection at the midpoint, with gentle curvature well inside reach.
func sBendDuctCurve(t *testing.T) *Curve {
	t.Helper()
	curve, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 1.0)},
		{Point: maths.V(0.35, 0.08, 1.0), Tangent: maths.V(0.55, 0.12, 1.0)},
		{Point: maths.V(0.70, 0.16, 2.0), Tangent: maths.V(0, 0, 1.0)},
	}, maths.Up)
	if err != nil {
		t.Fatalf("sBendDuctCurve: %v", err)
	}
	return curve
}

// TestStraightCurveMeasuresExactLengthAndBounds
//
//	tests: NewCurve, Curve.Length, Curve.Segments, Curve.Bounds, Curve.MaxCurvature
//	behaviour: a 2 m straight cubic Hermite curve has exact length 2 m, zero curvature and tight bounds
//	added: 2026-12-11
func TestStraightCurveMeasuresExactLengthAndBounds(t *testing.T) {
	curve := straightDuctCurve(t)
	if curve.Segments() != 1 {
		t.Fatalf("segments = %d, want 1", curve.Segments())
	}
	if math.Abs(curve.Length()-2.0) > 1e-12 {
		t.Fatalf("length = %.15f, want 2.0", curve.Length())
	}
	if curve.MaxCurvature() > 1e-12 {
		t.Fatalf("max curvature = %g, want 0", curve.MaxCurvature())
	}
	wantBox := maths.NewBox(maths.V(0, 0, -1), maths.V(0, 0, 1))
	if curve.Bounds() != wantBox {
		t.Fatalf("bounds = %+v, want %+v", curve.Bounds(), wantBox)
	}
}

// TestDoubleReflectionFramesStayOrthonormalThroughInflection
//
//	tests: NewCurve, Curve.AtParameter, Curve.AtLength, Curve.FrameError
//	behaviour: transported frames stay right-handed, unit and continuous through an S-bend inflection
//	added: 2026-12-11
func TestDoubleReflectionFramesStayOrthonormalThroughInflection(t *testing.T) {
	curve := sBendDuctCurve(t)
	if !(curve.FrameError() > 0 && curve.FrameError() < 0.05) {
		t.Fatalf("frame error = %g rad, want small positive turn",
			curve.FrameError())
	}
	var prev Frame
	for i := 0; i <= 40; i++ {
		s := curve.Length() * float64(i) / 40.0
		frame, err := curve.AtLength(s)
		if err != nil {
			t.Fatalf("AtLength(%g): %v", s, err)
		}
		assertOrthonormal(t, frame.Axes)
		if i > 0 && frame.Axes.X.Dot(prev.Axes.X) < 0.95 {
			t.Fatalf("frame X jumped at step %d: dot=%g", i,
				frame.Axes.X.Dot(prev.Axes.X))
		}
		prev = frame
	}
}

// TestParameterAndArcLengthDifferOnNonUniformSpeedCurve
//
//	tests: Curve.AtParameter, Curve.AtLength
//	behaviour: on unequal end tangents, midpoint parameter and midpoint arc length differ
//	added: 2026-12-11
func TestParameterAndArcLengthDifferOnNonUniformSpeedCurve(t *testing.T) {
	curve, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 0.4)},
		{Point: maths.V(0, 0, 2), Tangent: maths.V(0, 0, 4.0)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}
	byParam, err := curve.AtParameter(0.5)
	if err != nil {
		t.Fatal(err)
	}
	byLen, err := curve.AtLength(curve.Length() * 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(byLen.Origin.Z-1.0) > 1e-9 {
		t.Fatalf("arc-length midpoint Z = %.12f, want 1.0", byLen.Origin.Z)
	}
	if math.Abs(byParam.Origin.Z-byLen.Origin.Z) < 0.1 {
		t.Fatalf("param midpoint Z=%g too close to arc midpoint Z=%g",
			byParam.Origin.Z, byLen.Origin.Z)
	}
}

// TestCurveNearestMatchesDenseReferenceOnSBend
//
//	tests: Curve.Nearest
//	behaviour: Curve.Nearest finds the global closest point on an S-bend within 1e-10 m of dense search
//	added: 2026-12-11
func TestCurveNearestMatchesDenseReferenceOnSBend(t *testing.T) {
	curve := sBendDuctCurve(t)
	probes := []maths.Vec{
		maths.V(0.35, 0.08, 1.0),
		maths.V(-0.4, 0.5, 0.6),
		maths.V(1.2, -0.3, 1.7),
		maths.V(0.1, 0.2, -0.5),
		maths.V(0.8, 0.1, 2.6),
	}
	for _, probe := range probes {
		got := curve.Nearest(probe)
		refDist := denseNearestDistance(curve, probe, 4000)
		if got.Distance > refDist+1e-10 {
			t.Errorf("probe %v: got dist %.12f > brute-force %.12f",
				probe, got.Distance, refDist)
		}
		if math.Abs(got.Point.Sub(probe).Len()-got.Distance) > 1e-12 {
			t.Errorf("probe %v: distance %g disagrees with point %v",
				probe, got.Distance, got.Point)
		}
	}
}

// TestNewCurveRefusesInvalidInputs
//
//	tests: NewCurve
//	behaviour: NewCurve rejects too few knots, nonfinite vectors, zero tangents and collinear up seeds
//	added: 2026-12-11
func TestNewCurveRefusesInvalidInputs(t *testing.T) {
	cases := []struct {
		name  string
		knots []Knot
		up    maths.Vec
		want  error
	}{
		{
			name:  "one knot",
			knots: []Knot{{Point: maths.V(0, 0, 0), Tangent: maths.ZAxis}},
			up:    maths.Up,
			want:  ErrTooFewKnots,
		},
		{
			name: "nan knot",
			knots: []Knot{
				{Point: maths.V(math.NaN(), 0, 0), Tangent: maths.ZAxis},
				{Point: maths.V(0, 0, 1), Tangent: maths.ZAxis},
			},
			up:   maths.Up,
			want: ErrInvalidKnot,
		},
		{
			name: "zero tangent",
			knots: []Knot{
				{Point: maths.V(0, 0, 0), Tangent: maths.Vec{}},
				{Point: maths.V(0, 0, 1), Tangent: maths.ZAxis},
			},
			up:   maths.Up,
			want: ErrDegenerateTurn,
		},
		{
			name: "zero up",
			knots: []Knot{
				{Point: maths.V(0, 0, 0), Tangent: maths.ZAxis},
				{Point: maths.V(0, 0, 1), Tangent: maths.ZAxis},
			},
			up:   maths.Vec{},
			want: ErrInvalidUp,
		},
		{
			name: "collinear up",
			knots: []Knot{
				{Point: maths.V(0, 0, 0), Tangent: maths.Up},
				{Point: maths.V(0, 1, 0), Tangent: maths.Up},
			},
			up:   maths.Up,
			want: ErrInvalidUp,
		},
		{
			name: "midpoint stationary tangent",
			knots: []Knot{
				{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 3)},
				{Point: maths.V(0, 0, 1), Tangent: maths.V(0, 0, 3)},
			},
			up:   maths.Up,
			want: ErrDegenerateTurn,
		},
		{
			name: "interior stationary tangent",
			knots: []Knot{
				{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 3)},
				{Point: maths.V(0, 0, 0.5), Tangent: maths.V(0, 0, 3)},
			},
			up:   maths.Up,
			want: ErrDegenerateTurn,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewCurve(tc.knots, tc.up); !errors.Is(err, tc.want) {
				t.Fatalf("got err %v, want %v", err, tc.want)
			}
		})
	}
}

// assertOrthonormal checks unit length, orthogonality and right-handedness.
func assertOrthonormal(t *testing.T, axes maths.Orientation) {
	t.Helper()
	for name, vec := range map[string]maths.Vec{
		"X": axes.X, "Y": axes.Y, "Z": axes.Z,
	} {
		if math.Abs(vec.Len()-1) > 1e-12 {
			t.Fatalf("axis %s length = %.15f, want 1", name, vec.Len())
		}
	}
	if math.Abs(axes.X.Dot(axes.Y)) > 1e-12 ||
		math.Abs(axes.Y.Dot(axes.Z)) > 1e-12 ||
		math.Abs(axes.Z.Dot(axes.X)) > 1e-12 {
		t.Fatalf("axes not orthogonal: %+v", axes)
	}
	if !axes.X.Cross(axes.Y).Near(axes.Z, 1e-12) {
		t.Fatalf("axes not right-handed: XxY=%v Z=%v",
			axes.X.Cross(axes.Y), axes.Z)
	}
}

// denseNearestDistance evaluates the minimum distance over n uniform samples.
func denseNearestDistance(curve *Curve, probe maths.Vec, n int) float64 {
	best := math.Inf(1)
	for i := 0; i <= n; i++ {
		f, _ := curve.AtParameter(float64(i) / float64(n))
		if d := f.Origin.Sub(probe).Len(); d < best {
			best = d
		}
	}
	return best
}

// TestFrameTableNeighbours
//
//	tests: Curve.AtParameter, doubleReflect
//	behaviour: both transverse axes stay continuous one float either side of a short curve's samples
//	added: 2026-12-27
func TestFrameTableNeighbours(t *testing.T) {
	// Short petal ribs expose tangent roundoff on either side of a stored frame.
	const bends = 12
	const step = .02 / bends
	way := func(u float64) maths.Vec {
		s, c := math.Sincos(1.4 + .38*u)
		a, b := math.Sincos(2.7 - .11*u)
		return maths.V(a*s, b*s, -c)
	}
	var at maths.Vec
	knots := []Knot{{Point: at, Tangent: way(0).Scale(step)}}
	for i := range bends {
		at = at.Add(way((float64(i) + .5) / bends).Scale(step))
		knots = append(knots, Knot{Point: at, Tangent: way(float64(i+1) / bends).Scale(step)})
	}
	curve, err := NewCurve(knots, maths.V(.3, .2, .9))
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range curve.frames[1 : len(curve.frames)-1] {
		for _, toward := range []float64{0, 1} {
			u := math.Nextafter(sample.param, toward)
			got, err := curve.AtParameter(u)
			if err != nil || !(got.Axes.X.Dot(sample.axes.X) > 1-1e-12 && got.Axes.Y.Dot(sample.axes.Y) > 1-1e-12) {
				t.Fatalf("frame discontinuity at %.17g: %+v, %v", u, got, err)
			}
		}
	}
}
