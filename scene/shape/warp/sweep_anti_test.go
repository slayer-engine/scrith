package warp

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAxialRayThroughOpenStraightBoreMissesWallCompletely
//
//	tests: NewSweep, Sweep.Distance, Sweep.Bounds, Sweep.WallThickness
//	behaviour: a ray shot straight down the open centerline of a hollow tube passes cleanly through without hitting
//	anti-test of: TestStraightHollowSweepMatchesAnalyticTubeControl
//	added: 2026-12-11
func TestAxialRayThroughOpenStraightBoreMissesWallCompletely(t *testing.T) {
	sweep, err := NewSweep(SweepSpec{
		Curve:       straightDuctCurve(t),
		OuterRadius: 0.20,
		InnerRadius: 0.14,
		Ends:        OpenEnds,
	})
	if err != nil {
		t.Fatal(err)
	}
	ray := maths.NewRay(maths.V(0, 0, -3), maths.ZAxis)
	if hitT, ok := sphereTrace(sweep, ray, 0, 10); ok {
		t.Fatalf("axial ray through open bore hit at t=%g", hitT)
	}
}

// TestRayPassingWideOfSBendDuctMisses
//
//	tests: NewSweep, Sweep.Distance, Sweep.Normal, Sweep.GeometricNormal, Sweep.Surface
//	behaviour: a ray passing clear of the S-bend duct bounds misses and nonfinite queries return +Inf distance
//	anti-test of: TestSBendHollowDuctTracingAndFeatureAttribution
//	added: 2026-12-11
func TestRayPassingWideOfSBendDuctMisses(t *testing.T) {
	duct := ductFixture(t)
	ray := maths.NewRay(maths.V(3, 3, -1), maths.ZAxis)
	if hitT, ok := sphereTrace(duct, ray, 0, 10); ok {
		t.Fatalf("wide ray hit duct at t=%g", hitT)
	}
	if !math.IsInf(duct.Distance(maths.V(math.NaN(), 0, 0)), 1) {
		t.Fatal("NaN query must return +Inf distance")
	}
}

// TestSolidRodWithClosedEndsHasNoInteriorVoid
//
//	tests: NewSweep, Sweep.Distance, Sweep.Surface, Sweep.Ends
//	behaviour: a solid ClosedEnds rod (InnerRadius == 0) is strictly negative on the centerline
//	anti-test of: TestClosedEndsHollowSweepClosesBothCapsAtWallThickness
//	added: 2026-12-11
func TestSolidRodWithClosedEndsHasNoInteriorVoid(t *testing.T) {
	rod, err := NewSweep(SweepSpec{
		Curve:       straightDuctCurve(t),
		OuterRadius: 0.20,
		InnerRadius: 0,
		Ends:        ClosedEnds,
	})
	if err != nil {
		t.Fatal(err)
	}
	if d := rod.Distance(maths.V(0, 0, 0)); math.Abs(d+0.20) > 1e-12 {
		t.Fatalf("solid rod centerline distance = %g, want -0.20", d)
	}
}

// TestOutsidePointInVoxelFieldGetsEmptyPaint
//
//	tests: SurfaceField, Sweep.Distance, Sweep.Surface
//	behaviour: points outside the duct or inside its hollow bore return positive distance and voxel.Empty paint
//	anti-test of: TestSBendDuctContoursThroughVoxelFieldAcrossLatticePhases
//	added: 2026-12-11
func TestOutsidePointInVoxelFieldGetsEmptyPaint(t *testing.T) {
	duct := ductFixture(t)
	field, err := SurfaceField(duct, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	mid, _ := duct.Curve().AtLength(duct.Curve().Length() * 0.5)
	for _, probe := range []maths.Vec{mid.Origin, maths.V(5, 5, 5)} {
		dist, paint := field(probe)
		if !(dist > 0) || paint != 0 {
			t.Fatalf("probe %v: got (%g, %v), want (>0, Empty)",
				probe, dist, paint)
		}
	}
}

// TestValidSweepWithDefaultFeaturesIsAccepted
//
//	tests: NewSweep
//	behaviour: a valid gentle hollow sweep with empty feature strings succeeds and assigns default feature names
//	anti-test of: TestNewSweepRefusesInvalidTopologyAndOverlap
//	added: 2026-12-11
func TestValidSweepWithDefaultFeaturesIsAccepted(t *testing.T) {
	sweep, err := NewSweep(SweepSpec{
		Curve:       sBendDuctCurve(t),
		OuterRadius: 0.14,
		InnerRadius: 0.11,
		Ends:        OpenEnds,
	})
	if err != nil {
		t.Fatalf("valid sweep refused: %v", err)
	}
	if sweep.OuterRadius() != 0.14 || sweep.InnerRadius() != 0.11 {
		t.Fatalf("radii = (%g, %g), want (0.14, 0.11)",
			sweep.OuterRadius(), sweep.InnerRadius())
	}
	startFrame, _ := sweep.Curve().AtParameter(0)
	rimPt := startFrame.Origin.Add(startFrame.Axes.X.Scale(0.125))
	if got := sweep.Surface(rimPt).Feature; got != FeatureStartRim {
		t.Fatalf("default start rim feature = %q, want %q",
			got, FeatureStartRim)
	}
	// Wide teardrop bend returning along a parallel 45-degree leg spaced 0.233 m
	// perpendicularly (> 2*R = 0.20 m) so sub-span boxes are within 2*R while
	// every curve sample clears both overlap and mouth-trim envelopes.
	uBend, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(2.0, 0, 2.0)},
		{Point: maths.V(2.0, 0, 2.0), Tangent: maths.V(2.0, 0, 2.0)},
		{Point: maths.V(3.2, 0, 3.2), Tangent: maths.V(2.0, 0, 0)},
		{Point: maths.V(4.4, 0, 2.2), Tangent: maths.V(0, 0, -2.0)},
		{Point: maths.V(2.33, 0, 2.0), Tangent: maths.V(-2.0, 0, -2.0)},
		{Point: maths.V(0.33, 0, 0.0), Tangent: maths.V(-2.0, 0, -2.0)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewSweep(SweepSpec{
		Curve:       uBend,
		OuterRadius: 0.10,
		InnerRadius: 0.06,
		Ends:        OpenEnds,
	}); err != nil {
		t.Fatalf("clean U-bend refused: %v", err)
	}
}

// TestSweepSurfaceOnOffAxisWallUsesRadialNormal
//
//	tests: Sweep.Surface
//	behaviour: a finite point offset along frame Y resolves radial normal +Y rather than centerline fallback X
//	anti-test of: TestSweepSurfaceHandlesCenterlineAndNonFinitePoints
//	added: 2026-12-11
func TestSweepSurfaceOnOffAxisWallUsesRadialNormal(t *testing.T) {
	rod, err := NewSweep(SweepSpec{
		Curve:       straightDuctCurve(t),
		OuterRadius: 0.2,
		Ends:        ClosedEnds,
	})
	if err != nil {
		t.Fatal(err)
	}
	mid, _ := rod.Curve().AtParameter(0.5)
	wallPt := mid.Origin.Add(mid.Axes.Y.Scale(0.2))
	sample := rod.Surface(wallPt)
	if !sample.HasUV || !sample.Normal.Near(mid.Axes.Y, 1e-12) {
		t.Fatalf("off-axis Surface = %+v, want radial normal %v",
			sample, mid.Axes.Y)
	}
}

// TestCurvedSweepRetainsConservativeBoundsAndAllowsValidElbow
//
//	tests: NewSweep, Sweep.Bounds
//	behaviour: curved sweeps pad beyond centerline endpoints conservatively and accept valid smooth elbows
//	anti-test of: TestShortObliqueSweepAndTightBoundsAvoidFalseRefusal
//	added: 2026-12-12
func TestCurvedSweepRetainsConservativeBoundsAndAllowsValidElbow(t *testing.T) {
	// Valid smooth 90-degree elbow (R_bend = 0.5 > R = 0.2) builds cleanly.
	elbow, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 0.8)},
		{Point: maths.V(0.5, 0, 0.5), Tangent: maths.V(0.8, 0, 0)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}
	sw, err := NewSweep(SweepSpec{
		Curve:       elbow,
		OuterRadius: 0.2,
		InnerRadius: 0.15,
		Ends:        OpenEnds,
	})
	if err != nil {
		t.Fatalf("valid 90-degree elbow refused: %v", err)
	}
	box := sw.Bounds()
	if box.Min.Z > -0.19 || box.Max.X < 0.69 {
		t.Fatalf("curved sweep bounds too narrow: %+v", box)
	}
}
