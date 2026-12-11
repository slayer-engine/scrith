package warp_test

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/shape/warp"
	"github.com/slayer-engine/scrith/scene/shape/warp/mocks"
	"github.com/slayer-engine/scrith/scene/voxel"
	"go.uber.org/mock/gomock"
)

// TestHardUnionCombinesBoundsAndBreaksTiesDeterministically
//
//	tests: NewUnion, Union.Bounds, Union.Distance, Union.Normal, Union.GeometricNormal, Union.Surface, FromShape, ShapeSolid.Normal, ShapeSolid.GeometricNormal
//	behaviour: hard union takes min distance, covers both boxes and awards tie points to operand A
//	added: 2026-12-11
func TestHardUnionCombinesBoundsAndBreaksTiesDeterministically(t *testing.T) {
	a, err := warp.FromShape(shape.Sphere{Radius: 1}, "feat-a")
	if err != nil {
		t.Fatal(err)
	}
	b, err := warp.FromShape(shape.Sphere{Radius: 1}, "feat-b")
	if err != nil {
		t.Fatal(err)
	}
	u, err := warp.NewUnion(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if u.Bounds() != a.Bounds() {
		t.Fatalf("bounds = %+v, want %+v", u.Bounds(), a.Bounds())
	}
	if d := u.Distance(maths.V(2, 0, 0)); math.Abs(d-1) > 1e-12 {
		t.Fatalf("distance = %g, want 1", d)
	}
	pt := maths.V(1, 0, 0)
	if got := u.Surface(pt).Feature; got != "feat-a" {
		t.Fatalf("tie feature = %q, want feat-a", got)
	}
	if !a.Normal(pt).Near(maths.XAxis, 1e-12) ||
		!a.GeometricNormal(pt).Near(maths.XAxis, 1e-12) {
		t.Fatalf("ShapeSolid normals disagree with +X")
	}
	if !u.Normal(pt).Near(maths.XAxis, 1e-12) ||
		!u.GeometricNormal(pt).Near(maths.XAxis, 1e-12) {
		t.Fatalf("Union normals disagree with +X")
	}
}

// TestDifferenceReversesCutterNormalAndAttributesCutFace
//
//	tests: NewDifference, Difference.Bounds, Difference.Distance, Difference.Normal, Difference.GeometricNormal, Difference.Surface
//	behaviour: subtracting a sphere exposes a cavity with inward normal and the explicit cut feature
//	added: 2026-12-11
func TestDifferenceReversesCutterNormalAndAttributesCutFace(t *testing.T) {
	base, err := warp.FromShape(shape.Sphere{Radius: 2}, "outer-shell")
	if err != nil {
		t.Fatal(err)
	}
	cutter, err := warp.FromShape(shape.Sphere{Radius: 1}, "cutter-wall")
	if err != nil {
		t.Fatal(err)
	}
	diff, err := warp.NewDifference(base, cutter, "cut-face")
	if err != nil {
		t.Fatal(err)
	}
	if diff.Bounds() != base.Bounds() {
		t.Fatalf("diff bounds = %+v, want %+v", diff.Bounds(), base.Bounds())
	}
	if d := diff.Distance(maths.Vec{}); math.Abs(d-1) > 1e-12 {
		t.Fatalf("cavity center distance = %g, want +1", d)
	}
	cutPt := maths.V(1, 0, 0)
	cutSample := diff.Surface(cutPt)
	if cutSample.Feature != "cut-face" {
		t.Fatalf("cut feature = %q, want cut-face", cutSample.Feature)
	}
	if !cutSample.Normal.Near(maths.V(-1, 0, 0), 1e-12) {
		t.Fatalf("cut normal = %v, want (-1, 0, 0)", cutSample.Normal)
	}
	if !diff.Normal(cutPt).Near(maths.V(-1, 0, 0), 1e-12) ||
		!diff.GeometricNormal(cutPt).Near(maths.V(-1, 0, 0), 1e-12) {
		t.Fatal("Normal or GeometricNormal disagrees with reversed cut normal")
	}
	outerSample := diff.Surface(maths.V(2, 0, 0))
	if outerSample.Feature != "outer-shell" ||
		!outerSample.Normal.Near(maths.V(1, 0, 0), 1e-12) {
		t.Fatalf("outer sample = %+v, want outer-shell facing +X", outerSample)
	}
}

// TestIntersectionKeepsOverlapAndTightBounds
//
//	tests: NewIntersection, Intersection.Bounds, Intersection.Distance, Intersection.Normal, Intersection.GeometricNormal, Intersection.Surface
//	behaviour: hard intersection takes max distance and shrinks bounds to the overlapping box
//	added: 2026-12-11
func TestIntersectionKeepsOverlapAndTightBounds(t *testing.T) {
	big, err := warp.FromShape(shape.Sphere{Radius: 2}, "big")
	if err != nil {
		t.Fatal(err)
	}
	small, err := warp.FromShape(shape.Sphere{Radius: 1}, "small")
	if err != nil {
		t.Fatal(err)
	}
	inter, err := warp.NewIntersection(big, small)
	if err != nil {
		t.Fatal(err)
	}
	if inter.Bounds() != small.Bounds() {
		t.Fatalf("bounds = %+v, want %+v", inter.Bounds(), small.Bounds())
	}
	if d := inter.Distance(maths.V(1.5, 0, 0)); math.Abs(d-0.5) > 1e-12 {
		t.Fatalf("distance at (1.5,0,0) = %g, want 0.5", d)
	}
	pt := maths.V(1, 0, 0)
	if got := inter.Surface(pt).Feature; got != "small" {
		t.Fatalf("limiting surface feature = %q, want small", got)
	}
	if !inter.Normal(pt).Near(maths.XAxis, 1e-12) ||
		!inter.GeometricNormal(pt).Near(maths.XAxis, 1e-12) {
		t.Fatalf("Intersection normals disagree with +X")
	}
	// Reversed order makes operand A the limiting face.
	rev, err := warp.NewIntersection(small, big)
	if err != nil {
		t.Fatal(err)
	}
	if got := rev.Surface(pt).Feature; got != "small" {
		t.Fatalf("reversed limiting feature = %q, want small", got)
	}
}

// TestSurfaceFieldUsesInteriorFallbackViaMockSolid
//
//	tests: SurfaceField
//	behaviour: SurfaceField falls back to interior paint when PaintFunc returns voxel.Empty for an inside point
//	added: 2026-12-11
func TestSurfaceFieldUsesInteriorFallbackViaMockSolid(t *testing.T) {
	ctrl := gomock.NewController(t)
	mock := mocks.NewMockSolid(ctrl)
	pt := maths.V(0.1, 0.2, 0.3)
	mock.EXPECT().Distance(pt).Return(-0.05)
	mock.EXPECT().Surface(pt).Return(warp.SurfaceSample{Feature: "unmapped"})

	field, err := warp.SurfaceField(mock, func(warp.Feature) voxel.Voxel {
		return voxel.Empty
	}, voxel.Voxel(7))
	if err != nil {
		t.Fatal(err)
	}
	dist, paint := field(pt)
	if dist != -0.05 || paint != voxel.Voxel(7) {
		t.Fatalf("got (%g, %v), want (-0.05, 7)", dist, paint)
	}
}

// TestCombinatorsAndAdaptersRefuseNilAndEmptyPaint
//
//	tests: NewUnion, NewDifference, NewIntersection, FromShape, SurfaceField
//	behaviour: nil Solid operands return ErrNilSolid and empty interior paint returns ErrEmptyPaint
//	added: 2026-12-11
func TestCombinatorsAndAdaptersRefuseNilAndEmptyPaint(t *testing.T) {
	valid, err := warp.FromShape(shape.Sphere{Radius: 1}, "ok")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := warp.FromShape(nil, "x"); !errors.Is(err, warp.ErrNilSolid) {
		t.Errorf("FromShape(nil) = %v, want ErrNilSolid", err)
	}
	if _, err := warp.NewUnion(nil, valid); !errors.Is(err, warp.ErrNilSolid) {
		t.Errorf("NewUnion(nil, _) = %v, want ErrNilSolid", err)
	}
	if _, err := warp.NewDifference(valid, nil, ""); !errors.Is(err,
		warp.ErrNilSolid) {
		t.Errorf("NewDifference(_, nil) = %v, want ErrNilSolid", err)
	}
	if _, err := warp.NewIntersection(nil, valid); !errors.Is(err,
		warp.ErrNilSolid) {
		t.Errorf("NewIntersection(nil, _) = %v, want ErrNilSolid", err)
	}
	if _, err := warp.SurfaceField(nil, nil, 1); !errors.Is(err,
		warp.ErrNilSolid) {
		t.Errorf("SurfaceField(nil) = %v, want ErrNilSolid", err)
	}
	if _, err := warp.SurfaceField(valid, nil, voxel.Empty); !errors.Is(err,
		warp.ErrEmptyPaint) {
		t.Errorf("SurfaceField(empty paint) = %v, want ErrEmptyPaint", err)
	}
}

// TestSurfaceFieldReturnsEmptyPaintOnNonFiniteDistance
//
//	tests: SurfaceField
//	behaviour: nonfinite distances from Solid yield voxel.Empty without calling Surface
//	added: 2026-12-11
func TestSurfaceFieldReturnsEmptyPaintOnNonFiniteDistance(t *testing.T) {
	ctrl := gomock.NewController(t)
	mock := mocks.NewMockSolid(ctrl)
	nanPt := maths.V(1, 0, 0)
	infPt := maths.V(2, 0, 0)
	mock.EXPECT().Distance(nanPt).Return(math.NaN())
	mock.EXPECT().Distance(infPt).Return(math.Inf(-1))

	field, err := warp.SurfaceField(mock, nil, voxel.Voxel(5))
	if err != nil {
		t.Fatal(err)
	}
	if d, paint := field(nanPt); !math.IsNaN(d) || paint != voxel.Empty {
		t.Fatalf("NaN distance gave (%g, %v), want (NaN, Empty)", d, paint)
	}
	if d, paint := field(infPt); !math.IsInf(d, -1) || paint != voxel.Empty {
		t.Fatalf("-Inf distance gave (%g, %v), want (-Inf, Empty)", d, paint)
	}
}
