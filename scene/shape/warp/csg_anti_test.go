package warp_test

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/shape/warp"
	"github.com/slayer-engine/scrith/scene/shape/warp/mocks"
	"github.com/slayer-engine/scrith/scene/voxel"
	"go.uber.org/mock/gomock"
)

// TestHardUnionAttributesCloserOperandBWhenStrictlyCloser
//
//	tests: NewUnion, Union.Surface, FromShape
//	behaviour: when operand B is strictly closer than operand A, Surface reports operand B's feature
//	anti-test of: TestHardUnionCombinesBoundsAndBreaksTiesDeterministically
//	added: 2026-12-11
func TestHardUnionAttributesCloserOperandBWhenStrictlyCloser(t *testing.T) {
	a, err := warp.FromShape(shape.Sphere{Radius: 1}, "feat-a")
	if err != nil {
		t.Fatal(err)
	}
	b, err := warp.FromShape(shape.Sphere{Radius: 2}, "feat-b")
	if err != nil {
		t.Fatal(err)
	}
	u, err := warp.NewUnion(a, b)
	if err != nil {
		t.Fatal(err)
	}
	if got := u.Surface(maths.V(2, 0, 0)).Feature; got != "feat-b" {
		t.Fatalf("closer B feature = %q, want feat-b", got)
	}
}

// TestDifferenceInheritsCutterFeatureWhenCutFeatureIsEmpty
//
//	tests: NewDifference, Difference.Surface
//	behaviour: leaving cutFeature empty attributes cut faces to the cutter's own feature rather than empty string
//	anti-test of: TestDifferenceReversesCutterNormalAndAttributesCutFace
//	added: 2026-12-11
func TestDifferenceInheritsCutterFeatureWhenCutFeatureIsEmpty(t *testing.T) {
	base, _ := warp.FromShape(shape.Sphere{Radius: 2}, "outer-shell")
	cutter, _ := warp.FromShape(shape.Sphere{Radius: 1}, "cutter-wall")
	diff, err := warp.NewDifference(base, cutter, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := diff.Surface(maths.V(1, 0, 0)).Feature; got != "cutter-wall" {
		t.Fatalf("inherited cut feature = %q, want cutter-wall", got)
	}
}

// TestDisjointIntersectionProducesZeroBoundsAndPositiveDistance
//
//	tests: NewIntersection, Intersection.Bounds, Intersection.Distance
//	behaviour: intersecting two disjoint sweeps yields zero bounds and positive distance everywhere
//	anti-test of: TestIntersectionKeepsOverlapAndTightBounds
//	added: 2026-12-11
func TestDisjointIntersectionProducesZeroBoundsAndPositiveDistance(
	t *testing.T,
) {
	c1, _ := warp.NewCurve([]warp.Knot{
		{Point: maths.V(-5, 0, 0), Tangent: maths.ZAxis},
		{Point: maths.V(-5, 0, 1), Tangent: maths.ZAxis},
	}, maths.Up)
	c2, _ := warp.NewCurve([]warp.Knot{
		{Point: maths.V(5, 0, 0), Tangent: maths.ZAxis},
		{Point: maths.V(5, 0, 1), Tangent: maths.ZAxis},
	}, maths.Up)
	s1, _ := warp.NewSweep(warp.SweepSpec{
		Curve: c1, OuterRadius: 0.2, Ends: warp.ClosedEnds,
	})
	s2, _ := warp.NewSweep(warp.SweepSpec{
		Curve: c2, OuterRadius: 0.2, Ends: warp.ClosedEnds,
	})
	inter, err := warp.NewIntersection(s1, s2)
	if err != nil {
		t.Fatal(err)
	}
	if inter.Bounds() != (maths.Box{}) {
		t.Fatalf("disjoint bounds = %+v, want zero box", inter.Bounds())
	}
	if !(inter.Distance(maths.V(-5, 0, 0.5)) > 0) {
		t.Fatal("disjoint intersection must be strictly positive")
	}
}

// TestSurfaceFieldSkipsSurfaceLookupOutsideViaMockSolid
//
//	tests: SurfaceField
//	behaviour: SurfaceField does not call Surface for exterior points and returns voxel.Empty paint
//	anti-test of: TestSurfaceFieldUsesInteriorFallbackViaMockSolid
//	added: 2026-12-11
func TestSurfaceFieldSkipsSurfaceLookupOutsideViaMockSolid(t *testing.T) {
	ctrl := gomock.NewController(t)
	mock := mocks.NewMockSolid(ctrl)
	pt := maths.V(3, 0, 0)
	mock.EXPECT().Distance(pt).Return(1.5)

	field, err := warp.SurfaceField(mock, func(warp.Feature) voxel.Voxel {
		return voxel.Voxel(2)
	}, voxel.Voxel(7))
	if err != nil {
		t.Fatal(err)
	}
	dist, paint := field(pt)
	if dist != 1.5 || paint != voxel.Empty {
		t.Fatalf("got (%g, %v), want (1.5, Empty)", dist, paint)
	}
}

// TestSurfaceFieldMapsActiveFeaturePaintWhenNonEmpty
//
//	tests: NewUnion, NewDifference, NewIntersection, FromShape, SurfaceField
//	behaviour: valid non-nil combinators and mapped features succeed and return mapped voxel paint
//	anti-test of: TestCombinatorsAndAdaptersRefuseNilAndEmptyPaint
//	added: 2026-12-11
func TestSurfaceFieldMapsActiveFeaturePaintWhenNonEmpty(t *testing.T) {
	solid, err := warp.FromShape(shape.Sphere{Radius: 1}, "ball")
	if err != nil {
		t.Fatal(err)
	}
	other, err := warp.FromShape(shape.Sphere{Radius: 0.5}, "core")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := warp.NewUnion(solid, other); err != nil {
		t.Fatalf("NewUnion valid operands failed: %v", err)
	}
	if _, err := warp.NewDifference(solid, other, "cut"); err != nil {
		t.Fatalf("NewDifference valid operands failed: %v", err)
	}
	if _, err := warp.NewIntersection(solid, other); err != nil {
		t.Fatalf("NewIntersection valid operands failed: %v", err)
	}
	field, err := warp.SurfaceField(solid, func(f warp.Feature) voxel.Voxel {
		if f == "ball" {
			return voxel.Voxel(3)
		}
		return voxel.Empty
	}, voxel.Voxel(9))
	if err != nil {
		t.Fatal(err)
	}
	dist, paint := field(maths.V(0, 0, 0))
	if !(dist < 0) || paint != voxel.Voxel(3) {
		t.Fatalf("got (%g, %v), want (<0, 3)", dist, paint)
	}
}

// TestSurfaceFieldReturnsInteriorPaintWhenFiniteAndPaintNil
//
//	tests: SurfaceField
//	behaviour: a finite negative distance with nil PaintFunc yields interior paint without calling Surface
//	anti-test of: TestSurfaceFieldReturnsEmptyPaintOnNonFiniteDistance
//	added: 2026-12-11
func TestSurfaceFieldReturnsInteriorPaintWhenFiniteAndPaintNil(t *testing.T) {
	ctrl := gomock.NewController(t)
	mock := mocks.NewMockSolid(ctrl)
	pt := maths.V(0, 0, 0)
	mock.EXPECT().Distance(pt).Return(-0.2)

	field, err := warp.SurfaceField(mock, nil, voxel.Voxel(5))
	if err != nil {
		t.Fatal(err)
	}
	if d, paint := field(pt); d != -0.2 || paint != voxel.Voxel(5) {
		t.Fatalf("got (%g, %v), want (-0.2, 5)", d, paint)
	}
}
