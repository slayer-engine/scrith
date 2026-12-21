package warp

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestProfileSweepSupportsTaperTwistAndRakedTrims
//
//	tests: NewProfileSweep, ProfileSweep.Distance, ProfileSweep.Surface, ProfileSweep.Bounds, ProfileSweep.Lipschitz
//	behaviour: rounded-rect sweeps with linear taper, twist, and raked trims obey conservative Lipschitz bounds
//	added: 2026-12-12
func TestProfileSweepSupportsTaperTwistAndRakedTrims(t *testing.T) {
	// Straight tapered, twisted, raked automotive wing/finisher blank.
	straight, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 0.4)},
		{Point: maths.V(0, 0, 0.4), Tangent: maths.V(0, 0, 0.4)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}
	raked, err := NewProfileSweep(ProfileSweepSpec{
		Curve:        straight,
		StartProfile: RoundedRect{HalfWidth: 0.12, HalfHeight: 0.06, CornerRadius: 0.02},
		EndProfile:   RoundedRect{HalfWidth: 0.08, HalfHeight: 0.04, CornerRadius: 0.015},
		Twist:        0.35,
		StartRake:    maths.V(0.25, 0, -1).Unit(),
		EndRake:      maths.V(-0.25, 0, 1).Unit(),
		OuterFeature: "wing",
		StartFeature: "root",
		EndFeature:   "tip",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !(raked.Lipschitz() > 1) {
		t.Fatalf("tapered twisted sweep Lipschitz = %g, want > 1", raked.Lipschitz())
	}
	if raked.Bounds().Min.Z >= 0 {
		t.Fatalf("raked bounds should pad conservatively past start: %+v", raked.Bounds())
	}
	if !(raked.Distance(maths.V(0, 0, 0.2)) < 0) {
		t.Fatal("interior center should have negative distance")
	}
	// Exercise outer wall (corner, X-side, Y-side, interior X-closer & Y-closer), start rake, and end rake.
	for _, pt := range []maths.Vec{
		maths.V(0.11, 0, 0.2),
		maths.V(0, 0.055, 0.2),
		maths.V(0.10, 0.05, 0.2),
		maths.V(-0.08, -0.005, 0.2),
		maths.V(0, 0.02, 0.2),
	} {
		s := raked.Surface(pt)
		if !s.HasUV || math.Abs(s.Normal.Len()-1) > 1e-9 {
			t.Fatalf("invalid Surface at %v: %+v", pt, s)
		}
	}
	if got := raked.Surface(maths.V(0, 0, -0.05)).Feature; got != "root" {
		t.Fatalf("start rake feature = %q, want root", got)
	}
	if got := raked.Surface(maths.V(0, 0, 0.45)).Feature; got != "tip" {
		t.Fatalf("end rake feature = %q, want tip", got)
	}
	if !raked.Normal(maths.V(0.1, 0, 0.2)).Near(raked.GeometricNormal(maths.V(0.1, 0, 0.2)), 1e-12) {
		t.Fatal("Normal and GeometricNormal differ on ProfileSweep")
	}
	// Verify <= 1-Lipschitz bound across sample pairs.
	pts := []maths.Vec{
		maths.V(0, 0, 0.2), maths.V(0.12, 0.06, 0.1),
		maths.V(-0.09, 0.03, 0.3), maths.V(0.05, -0.08, 0.38),
	}
	for i := range pts {
		for j := i + 1; j < len(pts); j++ {
			dd := math.Abs(raked.Distance(pts[i]) - raked.Distance(pts[j]))
			dist := pts[i].Sub(pts[j]).Len()
			if dd > dist+1e-9 {
				t.Fatalf("ProfileSweep Lipschitz violated: |dd|=%g > dist=%g", dd, dist)
			}
		}
	}
	// Unraked straight sweep with defaulted EndProfile gets exact tight Z bounds.
	tight, err := NewProfileSweep(ProfileSweepSpec{
		Curve:        straight,
		StartProfile: RoundedRect{HalfWidth: 0.1, HalfHeight: 0.05, CornerRadius: 0.02},
	})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(tight.Bounds().Min.Z) > 1e-12 || math.Abs(tight.Bounds().Max.Z-0.4) > 1e-12 {
		t.Fatalf("straight unraked bounds bloated in Z: %+v", tight.Bounds())
	}
	// Curved profile sweep exercises curve.nearestRaw path.
	bent, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 1)},
		{Point: maths.V(0.5, 0, 0.8), Tangent: maths.V(0.5, 0, 0.8)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}
	curved, err := NewProfileSweep(ProfileSweepSpec{
		Curve:        bent,
		StartProfile: RoundedRect{HalfWidth: 0.06, HalfHeight: 0.04, CornerRadius: 0.01},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !(curved.Distance(maths.V(0.25, 0, 0.4)) < 0.1) {
		t.Fatal("curved profile sweep far from expected centerline")
	}
	if !math.IsInf(curved.Distance(maths.V(math.NaN(), 0, 0)), 1) {
		t.Fatal("nonfinite Distance should return +Inf")
	}
	if curved.Surface(maths.V(math.NaN(), 0, 0)) != (SurfaceSample{}) {
		t.Fatal("nonfinite Surface should return zero")
	}
}

// TestProfileSweepRefusesInvalidProfilesCurvatureAndRake
//
//	tests: NewProfileSweep
//	behaviour: nil curve, invalid profile or twist, pinched bend, self-overlap, and steep rake are refused
//	anti-test of: TestProfileSweepSupportsTaperTwistAndRakedTrims
//	added: 2026-12-12
func TestProfileSweepRefusesInvalidProfilesCurvatureAndRake(t *testing.T) {
	straight, _ := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 0.5)},
		{Point: maths.V(0, 0, 0.5), Tangent: maths.V(0, 0, 0.5)},
	}, maths.Up)
	tight, _ := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 1.5)},
		{Point: maths.V(0.3, 0, 0.3), Tangent: maths.V(1.5, 0, 0)},
	}, maths.Up)
	// Wide gentle loop whose opposite arms pass within 0.1 m (< 2*Rmax) without pinching.
	loop, _ := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 3)},
		{Point: maths.V(1.5, 0, 1.5), Tangent: maths.V(3, 0, 0)},
		{Point: maths.V(3, 0, 0), Tangent: maths.V(0, 0, -3)},
		{Point: maths.V(1.5, 0, -1.5), Tangent: maths.V(-3, 0, 0)},
		{Point: maths.V(0.1, 0, 0), Tangent: maths.V(0, 0, 3)},
	}, maths.Up)

	goodProf := RoundedRect{HalfWidth: 0.05, HalfHeight: 0.03, CornerRadius: 0.01}
	cases := []struct {
		name string
		spec ProfileSweepSpec
		want error
	}{
		{"nil curve", ProfileSweepSpec{StartProfile: goodProf}, ErrNilCurve},
		{"nan twist", ProfileSweepSpec{Curve: straight, StartProfile: goodProf, Twist: math.NaN()}, ErrInvalidProfile},
		{"nonfinite profile", ProfileSweepSpec{Curve: straight, StartProfile: RoundedRect{HalfWidth: math.NaN(), HalfHeight: 0.1}}, ErrInvalidProfile},
		{"corner > min dim", ProfileSweepSpec{Curve: straight, StartProfile: RoundedRect{HalfWidth: 0.05, HalfHeight: 0.03, CornerRadius: 0.04}}, ErrInvalidProfile},
		{"pinched bend", ProfileSweepSpec{Curve: tight, StartProfile: RoundedRect{HalfWidth: 0.25, HalfHeight: 0.25, CornerRadius: 0.2}}, ErrCurvaturePinch},
		{"self overlap", ProfileSweepSpec{Curve: loop, StartProfile: RoundedRect{HalfWidth: 0.15, HalfHeight: 0.15, CornerRadius: 0.1}}, ErrSelfOverlap},
		{"nan start rake", ProfileSweepSpec{Curve: straight, StartProfile: goodProf, StartRake: maths.V(math.NaN(), 0, -1)}, ErrInvalidRake},
		{"steep start rake", ProfileSweepSpec{Curve: straight, StartProfile: goodProf, StartRake: maths.V(1, 0, -0.1)}, ErrInvalidRake},
		{"steep end rake", ProfileSweepSpec{Curve: straight, StartProfile: goodProf, EndRake: maths.V(1, 0, 0.1)}, ErrInvalidRake},
	}
	for _, tc := range cases {
		if _, err := NewProfileSweep(tc.spec); !errors.Is(err, tc.want) {
			t.Errorf("%s: got err %v, want %v", tc.name, err, tc.want)
		}
	}
}
