package warp

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// ductFixture builds the Slice 1 civilian hollow ventilation duct: an S-bend
// through an inflection with open rims and distinguishable features.
func ductFixture(t *testing.T) *Sweep {
	t.Helper()
	sweep, err := NewSweep(SweepSpec{
		Curve:        sBendDuctCurve(t),
		OuterRadius:  0.14,
		InnerRadius:  0.11,
		Ends:         OpenEnds,
		OuterFeature: "duct-outer",
		InnerFeature: "duct-inner",
		StartFeature: "duct-start-rim",
		EndFeature:   "duct-end-rim",
	})
	if err != nil {
		t.Fatalf("ductFixture: %v", err)
	}
	return sweep
}

// sphereTrace marches ray against solid using only Bounds and Distance.
// It fails the test if a step would skip across a sign change on a fine probe.
func sphereTrace(solid shape.Shape, ray maths.Ray, near, far float64) (float64,
	bool) {
	ray.Dir = ray.Dir.Unit()
	enter, leave, ok := solid.Bounds().Hit(ray, near, far)
	if !ok {
		return 0, false
	}
	const (
		hitTol   = 1e-6
		maxSteps = 512
	)
	t := enter
	for range maxSteps {
		if t > leave {
			return 0, false
		}
		d := solid.Distance(ray.Point(t))
		if math.Abs(d) <= hitTol {
			return t, true
		}
		step := math.Abs(d)
		if step < hitTol*0.5 {
			step = hitTol * 0.5
		}
		t += step
	}
	return 0, false
}

// TestStraightHollowSweepMatchesAnalyticTubeControl
//
//	tests: NewSweep, Sweep.Distance, Sweep.Bounds, Sweep.WallThickness
//	behaviour: a straight open hollow sweep agrees with shape.Tube's signed distance and zero set
//	added: 2026-12-11
func TestStraightHollowSweepMatchesAnalyticTubeControl(t *testing.T) {
	curve, err := NewCurve([]Knot{
		{Point: maths.V(0, -0.5, 0), Tangent: maths.V(0, 1, 0)},
		{Point: maths.V(0, 0.5, 0), Tangent: maths.V(0, 1, 0)},
	}, maths.XAxis)
	if err != nil {
		t.Fatal(err)
	}
	const outer, inner = 0.20, 0.14
	sweep, err := NewSweep(SweepSpec{
		Curve:       curve,
		OuterRadius: outer,
		InnerRadius: inner,
		Ends:        OpenEnds,
	})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(sweep.WallThickness()-(outer-inner)) > 1e-12 {
		t.Fatalf("wall thickness = %g, want %g",
			sweep.WallThickness(), outer-inner)
	}
	control := shape.Tube{
		Radius: 0.5 * (outer + inner),
		Thick:  outer - inner,
		Height: 1.0,
	}

	probes := []maths.Vec{
		maths.V(0.20, 0.0, 0.0),   // outer wall
		maths.V(0.14, 0.0, 0.0),   // inner wall
		maths.V(0.17, 0.0, 0.0),   // mid wall (inside)
		maths.V(0.0, 0.0, 0.0),    // bore center (void)
		maths.V(0.17, 0.5, 0.0),   // top rim
		maths.V(0.17, -0.5, 0.0),  // bottom rim
		maths.V(0.0, 0.6, 0.0),    // above open mouth
		maths.V(0.35, 0.2, 0.1),   // exterior
		maths.V(0.05, -0.2, 0.02), // inside bore
	}
	for _, p := range probes {
		got := sweep.Distance(p)
		want := control.Distance(p)
		// Sign and zero set must match exactly; conservative bound <= |want|.
		if (got < -1e-9) != (want < -1e-9) ||
			(math.Abs(want) < 1e-9 && math.Abs(got) > 1e-9) {
			t.Errorf("probe %v: got %.9f, analytic control %.9f",
				p, got, want)
		}
		if math.Abs(got) > math.Abs(want)+1e-9 {
			t.Errorf("probe %v: |got|=%.9f oversteps |control|=%.9f",
				p, math.Abs(got), math.Abs(want))
		}
	}
}

// TestSBendHollowDuctTracingAndFeatureAttribution
//
//	tests: NewSweep, Sweep.Distance, Sweep.Normal, Sweep.GeometricNormal, Sweep.Surface
//	behaviour: sphere tracing hits outer wall, inner wall and open rim with matching normals and features
//	added: 2026-12-11
func TestSBendHollowDuctTracingAndFeatureAttribution(t *testing.T) {
	duct := ductFixture(t)

	// 1. Exterior oblique ray hits outer wall with outward normal.
	mid, err := duct.Curve().AtLength(duct.Curve().Length() * 0.5)
	if err != nil {
		t.Fatal(err)
	}
	outRay := maths.NewRay(mid.Origin.Add(mid.Axes.X.Scale(0.6)),
		mid.Axes.X.Neg())
	hitT, ok := sphereTrace(duct, outRay, 0, 5)
	if !ok {
		t.Fatal("exterior ray missed S-bend duct")
	}
	hitPt := outRay.Point(hitT)
	if math.Abs(duct.Curve().Nearest(hitPt).Distance-duct.OuterRadius()) >
		1e-4 {
		t.Fatalf("outer hit radial error: dist=%g want=%g",
			duct.Curve().Nearest(hitPt).Distance, duct.OuterRadius())
	}
	outerSample := duct.Surface(hitPt)
	if outerSample.Feature != "duct-outer" || !outerSample.HasUV {
		t.Fatalf("outer sample = %+v, want duct-outer with UV", outerSample)
	}
	if outerSample.Normal.Dot(mid.Axes.X) < 0.99 {
		t.Fatalf("outer normal %v does not face outward along %v",
			outerSample.Normal, mid.Axes.X)
	}
	if !duct.Normal(hitPt).Near(outerSample.Normal, 1e-12) ||
		!duct.GeometricNormal(hitPt).Near(outerSample.Normal, 1e-12) {
		t.Fatalf("Normal / GeometricNormal disagree with Surface normal")
	}

	// 2. Ray starting inside the hollow bore hits inner wall with inward normal.
	boreRay := maths.NewRay(mid.Origin, mid.Axes.X)
	boreT, ok := sphereTrace(duct, boreRay, 0, 1)
	if !ok {
		t.Fatal("bore ray missed inner wall")
	}
	borePt := boreRay.Point(boreT)
	innerSample := duct.Surface(borePt)
	if innerSample.Feature != "duct-inner" {
		t.Fatalf("inner sample feature = %q, want duct-inner",
			innerSample.Feature)
	}
	if innerSample.Normal.Dot(mid.Axes.X.Neg()) < 0.99 {
		t.Fatalf("inner normal %v does not face inward toward centerline",
			innerSample.Normal)
	}

	// 3. Axial ray aimed at the start rim hits the flat start rim with -T(0).
	startFrame, _ := duct.Curve().AtParameter(0)
	rimTarget := startFrame.Origin.Add(startFrame.Axes.X.Scale(0.125))
	rimRay := maths.NewRay(rimTarget.Add(startFrame.Axes.Z.Scale(-0.5)),
		startFrame.Axes.Z)
	rimT, ok := sphereTrace(duct, rimRay, 0, 2)
	if !ok || math.Abs(rimT-0.5) > 1e-4 {
		t.Fatalf("start rim hit = (%g, %v), want (0.5, true)", rimT, ok)
	}
	rimSample := duct.Surface(rimRay.Point(rimT))
	if rimSample.Feature != "duct-start-rim" {
		t.Fatalf("rim feature = %q, want duct-start-rim", rimSample.Feature)
	}
	if rimSample.Normal.Dot(startFrame.Axes.Z.Neg()) < 0.999 {
		t.Fatalf("start rim normal = %v, want %v",
			rimSample.Normal, startFrame.Axes.Z.Neg())
	}

	// 4. Ray starting inside the solid wall reaches the nearest boundary cleanly.
	wallStart := mid.Origin.Add(mid.Axes.X.Scale(0.125))
	if !(duct.Distance(wallStart) < 0) {
		t.Fatalf("wall midpoint distance = %g, want < 0",
			duct.Distance(wallStart))
	}
	wallRay := maths.NewRay(wallStart, mid.Axes.X)
	wallT, ok := sphereTrace(duct, wallRay, 0, 1)
	if !ok || math.Abs(wallT-0.015) > 1e-4 {
		t.Fatalf("ray from wall interior hit = (%g, %v), want (~0.015, true)",
			wallT, ok)
	}
}

// TestClosedEndsHollowSweepClosesBothCapsAtWallThickness
//
//	tests: NewSweep, Sweep.Distance, Sweep.Surface, Sweep.Ends
//	behaviour: ClosedEnds encloses the interior bore with flat end caps of thickness OuterRadius - InnerRadius
//	added: 2026-12-11
func TestClosedEndsHollowSweepClosesBothCapsAtWallThickness(t *testing.T) {
	curve := straightDuctCurve(t)
	shell, err := NewSweep(SweepSpec{
		Curve:       curve,
		OuterRadius: 0.20,
		InnerRadius: 0.14,
		Ends:        ClosedEnds,
	})
	if err != nil {
		t.Fatal(err)
	}
	if shell.Ends() != ClosedEnds {
		t.Fatalf("ends = %v, want ClosedEnds", shell.Ends())
	}
	// Center of start cap wall (z = -0.97, 3 cm inside the 6 cm cap) is solid.
	if d := shell.Distance(maths.V(0, 0, -0.97)); !(d < 0) {
		t.Fatalf("start cap interior distance = %g, want < 0", d)
	}
	// Center of hollow cavity (z = 0) is void.
	if d := shell.Distance(maths.V(0, 0, 0)); !(d > 0) {
		t.Fatalf("hollow cavity center distance = %g, want > 0", d)
	}
	// Exterior cap face at z = -1 has FeatureStartCap and -Z normal.
	capSample := shell.Surface(maths.V(0, 0, -1.0))
	if capSample.Feature != FeatureStartCap ||
		capSample.Normal.Dot(maths.V(0, 0, -1)) < 0.999 {
		t.Fatalf("start cap sample = %+v, want FeatureStartCap facing -Z",
			capSample)
	}
	// Interior face of start cap at z = -0.94 faces +Z into the hollow cavity.
	innerCap := shell.Surface(maths.V(0, 0, -0.94))
	if innerCap.Feature != FeatureInner ||
		innerCap.Normal.Dot(maths.ZAxis) < 0.999 {
		t.Fatalf("interior start cap = %+v, want FeatureInner facing +Z",
			innerCap)
	}
	// Interior face of end cap at z = +0.94 faces -Z into the hollow cavity.
	innerEnd := shell.Surface(maths.V(0, 0, 0.94))
	if innerEnd.Feature != FeatureInner ||
		innerEnd.Normal.Dot(maths.ZAxis.Neg()) < 0.999 {
		t.Fatalf("interior end cap = %+v, want FeatureInner facing -Z",
			innerEnd)
	}
}

// TestSBendDuctContoursThroughVoxelFieldAcrossLatticePhases
//
//	tests: SurfaceField, Sweep.Distance, Sweep.Surface
//	behaviour: FieldSurfaceWith contours the S-bend duct with separate paint across shifted lattice phases
//	added: 2026-12-11
func TestSBendDuctContoursThroughVoxelFieldAcrossLatticePhases(t *testing.T) {
	duct := ductFixture(t)
	const (
		paintOuter = voxel.Voxel(1)
		paintInner = voxel.Voxel(2)
		paintRim   = voxel.Voxel(3)
		paintCore  = voxel.Voxel(4)
	)
	field, err := SurfaceField(duct, func(f Feature) voxel.Voxel {
		switch f {
		case "duct-outer":
			return paintOuter
		case "duct-inner":
			return paintInner
		case "duct-start-rim", "duct-end-rim":
			return paintRim
		default:
			return paintCore
		}
	}, paintCore)
	if err != nil {
		t.Fatal(err)
	}

	// Pitch 0.025 m gives >1 cell across the 0.03 m duct wall, tested at two
	// sub-cell lattice phases (0 and half-cell shift).
	const pitch = 0.025
	bounds := duct.Bounds()
	center := bounds.Min.Add(bounds.Max).Scale(0.5)
	for _, shift := range []float64{0, pitch * 0.5} {
		grid, err := voxel.New(maths.V(48, 32, 104), pitch)
		if err != nil {
			t.Fatal(err)
		}
		shifted := func(p maths.Vec) (float64, voxel.Voxel) {
			return field(p.Add(center).Add(maths.V(shift, shift, shift)))
		}
		parts, err := grid.FieldSurfaceWith(shifted, voxel.FieldFinish{
			Tolerance: 0.004,
		})
		if err != nil {
			t.Fatalf("phase shift %g: FieldSurfaceWith failed: %v",
				shift, err)
		}
		seen := map[voxel.Voxel]int{}
		for _, part := range parts {
			seen[part.Paint]++
		}
		if seen[paintOuter] == 0 || seen[paintInner] == 0 {
			t.Fatalf("phase shift %g: expected outer and inner paint, got %v",
				shift, seen)
		}
	}
}

// TestNewSweepRefusesInvalidTopologyAndOverlap
//
//	tests: NewSweep
//	behaviour: NewSweep rejects nil curves, invalid radii, open solid rods, curvature pinch and self-overlap
//	added: 2026-12-11
func TestNewSweepRefusesInvalidTopologyAndOverlap(t *testing.T) {
	straight := straightDuctCurve(t)

	// Tight hairpin curve whose curvature exceeds 1 / R.
	tight, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 1.5)},
		{Point: maths.V(0.2, 0, 0), Tangent: maths.V(0, 0, -1.5)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}

	// Self-crossing loop with gentle curvature that returns to its own start.
	loop, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 2)},
		{Point: maths.V(0.8, 0, 1.0), Tangent: maths.V(2, 0, 0)},
		{Point: maths.V(1.6, 0, 0), Tangent: maths.V(0, 0, -2)},
		{Point: maths.V(0.8, 0, -1.0), Tangent: maths.V(-2, 0, 0)},
		{Point: maths.V(0.05, 0, 0), Tangent: maths.V(0, 0, 2)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}

	// Short curve too short for two closed-end wall thicknesses.
	shortCurve, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 0.1)},
		{Point: maths.V(0, 0, 0.1), Tangent: maths.V(0, 0, 0.1)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}

	// Curve that stays >= 2*R apart from itself yet intrudes on start mouth trim
	// while its own end mouth terminates far away at x = -1.2.
	startIntrude, err := NewCurve([]Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 2)},
		{Point: maths.V(1.0, 0, 1.0), Tangent: maths.V(2, 0, 0)},
		{Point: maths.V(2.0, 0, 0), Tangent: maths.V(0, 0, -2)},
		{Point: maths.V(1.0, 0, -0.75), Tangent: maths.V(-2, 0, 0)},
		{Point: maths.V(0.0, 0, -0.52), Tangent: maths.V(-2, 0, 0)},
		{Point: maths.V(-1.2, 0, -0.52), Tangent: maths.V(-2, 0, 0)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}

	// Reversed loop intrudes on the end mouth trim while starting far away.
	endIntrude, err := NewCurve([]Knot{
		{Point: maths.V(-1.2, 0, -0.52), Tangent: maths.V(2, 0, 0)},
		{Point: maths.V(0.0, 0, -0.52), Tangent: maths.V(2, 0, 0)},
		{Point: maths.V(1.0, 0, -0.75), Tangent: maths.V(2, 0, 0)},
		{Point: maths.V(2.0, 0, 0), Tangent: maths.V(0, 0, 2)},
		{Point: maths.V(1.0, 0, 1.0), Tangent: maths.V(-2, 0, 0)},
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, -2)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		spec SweepSpec
		want error
	}{
		{
			name: "nil curve",
			spec: SweepSpec{OuterRadius: 0.1, Ends: ClosedEnds},
			want: ErrNilCurve,
		},
		{
			name: "zero outer radius",
			spec: SweepSpec{Curve: straight, OuterRadius: 0, Ends: ClosedEnds},
			want: ErrInvalidRadius,
		},
		{
			name: "inner equals outer",
			spec: SweepSpec{
				Curve: straight, OuterRadius: 0.1, InnerRadius: 0.1,
				Ends: OpenEnds,
			},
			want: ErrInvalidRadius,
		},
		{
			name: "unknown end style",
			spec: SweepSpec{
				Curve: straight, OuterRadius: 0.1, InnerRadius: 0.05,
				Ends: EndStyle(99),
			},
			want: ErrInvalidEnds,
		},
		{
			name: "open ends with zero inner radius",
			spec: SweepSpec{
				Curve: straight, OuterRadius: 0.1, InnerRadius: 0,
				Ends: OpenEnds,
			},
			want: ErrInvalidEnds,
		},
		{
			name: "closed hollow curve shorter than two walls",
			spec: SweepSpec{
				Curve: shortCurve, OuterRadius: 0.1, InnerRadius: 0.02,
				Ends: ClosedEnds,
			},
			want: ErrInvalidEnds,
		},
		{
			name: "curvature pinch",
			spec: SweepSpec{
				Curve: tight, OuterRadius: 0.25, InnerRadius: 0.1,
				Ends: OpenEnds,
			},
			want: ErrCurvaturePinch,
		},
		{
			name: "global self-overlap",
			spec: SweepSpec{
				Curve: loop, OuterRadius: 0.15, InnerRadius: 0.10,
				Ends: OpenEnds,
			},
			want: ErrSelfOverlap,
		},
		{
			name: "start mouth interference",
			spec: SweepSpec{
				Curve: startIntrude, OuterRadius: 0.25, InnerRadius: 0.20,
				Ends: OpenEnds,
			},
			want: ErrMouthInterference,
		},
		{
			name: "end mouth interference",
			spec: SweepSpec{
				Curve: endIntrude, OuterRadius: 0.25, InnerRadius: 0.20,
				Ends: OpenEnds,
			},
			want: ErrMouthInterference,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewSweep(tc.spec); !errors.Is(err, tc.want) {
				t.Fatalf("got err %v, want %v", err, tc.want)
			}
		})
	}
}

// TestSweepSurfaceHandlesCenterlineAndNonFinitePoints
//
//	tests: Sweep.Surface
//	behaviour: Surface returns zero sample on nonfinite points and frame X fallback directly on the centerline
//	added: 2026-12-11
func TestSweepSurfaceHandlesCenterlineAndNonFinitePoints(t *testing.T) {
	rod, err := NewSweep(SweepSpec{
		Curve:       straightDuctCurve(t),
		OuterRadius: 0.2,
		Ends:        ClosedEnds,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := rod.Surface(maths.V(math.NaN(), 0, 0)); got != (SurfaceSample{}) {
		t.Fatalf("NaN Surface = %+v, want zero SurfaceSample", got)
	}
	mid, _ := rod.Curve().AtParameter(0.5)
	center := rod.Surface(mid.Origin)
	if !center.HasUV || !center.Normal.Near(mid.Axes.X, 1e-12) {
		t.Fatalf("centerline Surface = %+v, want normal %v",
			center, mid.Axes.X)
	}
}

// TestShortObliqueSweepAndTightBoundsAvoidFalseRefusal
//
//	tests: NewSweep, Sweep.Bounds
//	behaviour: short oblique sweeps and straight wheel barrels build without false mouth refusal or axial bloat
//	added: 2026-12-12
func TestShortObliqueSweepAndTightBoundsAvoidFalseRefusal(t *testing.T) {
	// Reproduces a short oblique tail-lamp core (70 mm long, 25 mm radius).
	axis := maths.V(0.29, 0, 1).Unit()
	start := axis.Scale(-0.028)
	end := axis.Scale(0.042)
	delta := end.Sub(start)
	oblique, err := NewCurve([]Knot{
		{Point: start, Tangent: delta},
		{Point: end, Tangent: delta},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}
	lampCore, err := NewSweep(SweepSpec{
		Curve:       oblique,
		OuterRadius: 0.025,
		Ends:        ClosedEnds,
	})
	if err != nil {
		t.Fatalf("short oblique sweep falsely refused: %v", err)
	}
	if lampCore.Distance(maths.V(0, 0, 0)) >= 0 {
		t.Fatal("center of short oblique sweep should be inside")
	}

	// Reproduces a turned wheel barrel along X: flat ends have zero axial bloat.
	barrelCurve, err := NewCurve([]Knot{
		{Point: maths.V(-0.10, 0, 0), Tangent: maths.V(0.20, 0, 0)},
		{Point: maths.V(0.10, 0, 0), Tangent: maths.V(0.20, 0, 0)},
	}, maths.Up)
	if err != nil {
		t.Fatal(err)
	}
	barrel, err := NewSweep(SweepSpec{
		Curve:       barrelCurve,
		OuterRadius: 0.20,
		InnerRadius: 0.17,
		Ends:        OpenEnds,
	})
	if err != nil {
		t.Fatal(err)
	}
	box := barrel.Bounds()
	if math.Abs(box.Min.X-(-0.10)) > 1e-12 || math.Abs(box.Max.X-0.10) > 1e-12 {
		t.Fatalf("straight wheel barrel bounds bloated axially: X in [%g, %g], want [-0.1, 0.1]",
			box.Min.X, box.Max.X)
	}
}
