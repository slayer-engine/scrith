// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestVoluteBuildsExpandingSpiralAndReportsDistance
//
//	tests: NewVolute, Volute.Bounds, Volute.Distance, Volute.Surface
//	behaviour: valid volute spec produces a bounded expanding scroll with finite distance and feature
//	ft:id=warp.volute.builds_spiral
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-19
func TestVoluteBuildsExpandingSpiralAndReportsDistance(t *testing.T) {
	v, err := NewVolute(VoluteSpec{
		InnerRadius:  0.04,
		TongueRadius: 0.012,
		InletRadius:  0.028,
		ExitLength:   0.05,
	})
	if err != nil {
		t.Fatalf("NewVolute: %v", err)
	}
	b := v.Bounds()
	if b.Max.X <= b.Min.X || b.Max.Y <= b.Min.Y {
		t.Fatalf("degenerate volute bounds: %+v", b)
	}
	far := v.Distance(maths.V(1, 0, 0))
	if !(far > 0.5) {
		t.Fatalf("expected positive far distance, got %v", far)
	}
	frame, err := v.Curve().AtParameter(0.5)
	if err != nil {
		t.Fatalf("AtParameter: %v", err)
	}
	if s := v.Surface(frame.Origin); s.Feature == "" {
		t.Fatal("expected non-empty volute surface feature")
	}
}

// TestVoluteRefusesInvalidDimensionsOrSweep
//
//	tests: NewVolute
//	behaviour: nonpositive radii, shrinking inlet, bad sweep angle, or out-of-range segments are refused
//	anti-test of: TestVoluteBuildsExpandingSpiralAndReportsDistance
//	added: 2026-12-19
func TestVoluteRefusesInvalidDimensionsOrSweep(t *testing.T) {
	bad := []VoluteSpec{
		{InnerRadius: 0, TongueRadius: 0.01, InletRadius: 0.02},
		{InnerRadius: 0.04, TongueRadius: 0, InletRadius: 0.02},
		{InnerRadius: 0.04, TongueRadius: 0.03, InletRadius: 0.02},
		{InnerRadius: 0.04, TongueRadius: 0.01, InletRadius: 0.02, SweepAngle: 3 * math.Pi},
		{InnerRadius: 0.04, TongueRadius: 0.01, InletRadius: 0.02, ExitLength: -0.1},
		{InnerRadius: 0.04, TongueRadius: 0.01, InletRadius: 0.02, Segments: 2},
	}
	for i, spec := range bad {
		if _, err := NewVolute(spec); !errors.Is(err, ErrInvalidVolute) {
			t.Errorf("case %d: got %v, want ErrInvalidVolute", i, err)
		}
	}
}

// TestSelfOverlapRefusesMidCurveCrossingDespiteEndJunction
//
//	tests: checkSelfOverlap, arcJunction
//	behaviour: a junction at the curve ends does not excuse spans that cross mid-curve
//	anti-test of: TestVoluteBuildsExpandingSpiralAndReportsDistance
//	ft:id=warp.volute.junction_midcurve_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
//
// No VoluteSpec reaches this case: the spiral only widens, so its exit
// stays beside the tongue and throat. So the curve has a long lead in and
// lead out, middle arms 0.1 m apart, and ends 6 m apart.
func TestSelfOverlapRefusesMidCurveCrossingDespiteEndJunction(t *testing.T) {
	curve, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, -3), Tangent: maths.V(0, 0, 3)},
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 3)},
		{Point: maths.V(1.5, 0, 1.5), Tangent: maths.V(3, 0, 0)},
		{Point: maths.V(3, 0, 0), Tangent: maths.V(0, 0, -3)},
		{Point: maths.V(1.5, 0, -1.5), Tangent: maths.V(-3, 0, 0)},
		{Point: maths.V(0.1, 0, 0), Tangent: maths.V(0, 0, 3)},
		{Point: maths.V(0.1, 0, 3), Tangent: maths.V(0, 0, 3)},
	}, maths.Up)
	if err != nil {
		t.Fatalf("NewCurve: %v", err)
	}
	const outerRadius = 0.15
	const endStretch = 1.0
	junction := arcJunction{
		startArc: endStretch,
		endFrom:  curve.Length() - endStretch,
	}
	if err := checkSelfOverlap(curve, outerRadius, junction); !errors.Is(err, ErrSelfOverlap) {
		t.Fatalf("got %v, want ErrSelfOverlap", err)
	}
}

// TestVoluteCutwaterStretchesNeverMeetOnAShortScroll
//
//	tests: voluteCutwater
//	behaviour: a quarter-turn scroll's wide angular gap is capped so the middle stays checked
//	ft:id=warp.volute.cutwater_capped
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-20
func TestVoluteCutwaterStretchesNeverMeetOnAShortScroll(t *testing.T) {
	spec := VoluteSpec{InnerRadius: 0.04, TongueRadius: 0.012,
		InletRadius: 0.028, SweepAngle: math.Pi / 2}
	volute, err := NewVolute(spec)
	if err != nil {
		t.Fatalf("NewVolute: %v", err)
	}
	junction := voluteCutwater(spec, volute.Curve())
	length := volute.Curve().Length()
	if !(junction.startArc > 0) || !(junction.startArc < junction.endFrom) ||
		junction.endFrom-junction.startArc < length/3-1e-12 {
		t.Fatalf("stretches [0, %g] and [%g, %g] leave less than a third checked",
			junction.startArc, junction.endFrom, length)
	}
}

// TestImpellerBuildsPeriodicBladesAndSeparatesFeatures
//
//	tests: NewImpeller, Impeller.Bounds, Impeller.Distance, Impeller.Surface
//	behaviour: valid impeller evaluates finite periodic blade distance and separates hub from blade
//	added: 2026-12-19
func TestImpellerBuildsPeriodicBladesAndSeparatesFeatures(t *testing.T) {
	w, err := NewImpeller(ImpellerSpec{
		HubRadius:      0.018,
		TipRadius:      0.048,
		AxialWidth:     0.028,
		BladeCount:     10,
		BladeThickness: 0.0025,
		SweepAngle:     0.55,
	})
	if err != nil {
		t.Fatalf("NewImpeller: %v", err)
	}
	if d := w.Distance(maths.V(0, 0, 0)); !(d < 0) {
		t.Fatalf("hub center should be inside impeller, got %v", d)
	}
	if d := w.Distance(maths.V(0.5, 0, 0)); !(d > 0.1) {
		t.Fatalf("far point should be outside impeller, got %v", d)
	}
	if got := w.Surface(maths.V(0, 0, -0.01)).Feature; got != FeatureHub {
		t.Fatalf("hub feature = %q, want %q", got, FeatureHub)
	}
}

// TestImpellerRefusesInvalidGeometryOrBladeCount
//
//	tests: NewImpeller
//	behaviour: invalid radii, axial width, blade count, thickness, or sweep angle are refused
//	anti-test of: TestImpellerBuildsPeriodicBladesAndSeparatesFeatures
//	added: 2026-12-19
func TestImpellerRefusesInvalidGeometryOrBladeCount(t *testing.T) {
	bad := []ImpellerSpec{
		{HubRadius: 0, TipRadius: 0.04, AxialWidth: 0.02, BladeCount: 8, BladeThickness: 0.002},
		{HubRadius: 0.05, TipRadius: 0.04, AxialWidth: 0.02, BladeCount: 8, BladeThickness: 0.002},
		{HubRadius: 0.02, TipRadius: 0.04, AxialWidth: 0, BladeCount: 8, BladeThickness: 0.002},
		{HubRadius: 0.02, TipRadius: 0.04, AxialWidth: 0.02, BladeCount: 2, BladeThickness: 0.002},
		{HubRadius: 0.02, TipRadius: 0.04, AxialWidth: 0.02, BladeCount: 8, BladeThickness: 0.05},
		{HubRadius: 0.02, TipRadius: 0.04, AxialWidth: 0.02, BladeCount: 8, BladeThickness: 0.002, SweepAngle: 4},
	}
	for i, spec := range bad {
		if _, err := NewImpeller(spec); !errors.Is(err, ErrInvalidImpeller) {
			t.Errorf("case %d: got %v, want ErrInvalidImpeller", i, err)
		}
	}
}
