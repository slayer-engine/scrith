package warp

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// TestSmoothUnionBlendsOverlapAndPreservesLipschitz
//
//	tests: NewSmoothUnion, SmoothUnion.Distance, SmoothUnion.Surface, SmoothUnion.Bounds
//	behaviour: smooth union bulges across the fillet band, blends normals, expands bounds, and stays 1-Lipschitz
//	added: 2026-12-12
func TestSmoothUnionBlendsOverlapAndPreservesLipschitz(t *testing.T) {
	a, err := FromShape(shape.Sphere{Radius: 0.5}, "left")
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewTube(TubeSpec{
		Start:        maths.V(0.4, 0, 0),
		End:          maths.V(1.2, 0, 0),
		Up:           maths.Up,
		StartRadius:  0.3,
		Ends:         ClosedEnds,
		OuterFeature: "right",
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := NewSmoothUnion(a, b, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	if u.Radius() != 0.2 {
		t.Fatalf("Radius = %g, want 0.2", u.Radius())
	}
	// Bounds expand conservatively by k/4 = 0.05 beyond union of operands.
	box := u.Bounds()
	if box.Min.X > -0.54 || box.Max.X < 1.24 {
		t.Fatalf("SmoothUnion bounds not expanded: %+v", box)
	}
	// At the junction where da == db, smin is strictly less than hard min.
	mid := maths.V(0.35, 0.45, 0)
	hardMin := math.Min(a.Distance(mid), b.Distance(mid))
	if d := u.Distance(mid); !(d < hardMin) {
		t.Fatalf("smooth union %g not below hard min %g at blend junction", d, hardMin)
	}
	// Blend zone resolves blended unit normal and closer feature.
	sMid := u.Surface(mid)
	if math.Abs(sMid.Normal.Len()-1) > 1e-9 || sMid.Feature == "" {
		t.Fatalf("invalid blend Surface = %+v", sMid)
	}
	// Outside blend zone hits pure A and pure B branches.
	if got := u.Surface(maths.V(-0.5, 0, 0)).Feature; got != "left" {
		t.Fatalf("pure-A feature = %q, want left", got)
	}
	if got := u.Surface(maths.V(1.0, 0.3, 0)).Feature; got != "right" {
		t.Fatalf("pure-B feature = %q, want right", got)
	}
	// Both Normal and GeometricNormal agree with Surface.Normal.
	if !u.Normal(mid).Near(u.GeometricNormal(mid), 1e-12) {
		t.Fatal("Normal and GeometricNormal differ on SmoothUnion")
	}
	// Verify operand B wins inside blend band when strictly closer.
	nearB := maths.V(0.44, 0.36, 0)
	if got := u.Surface(nearB).Feature; got != "right" {
		t.Fatalf("blend-B feature = %q, want right", got)
	}
	// Verify 1-Lipschitz bound across sample pairs.
	pts := []maths.Vec{
		maths.V(-0.6, 0.1, 0), maths.V(0.35, 0.45, 0),
		maths.V(0.45, 0.35, 0.1), maths.V(1.1, -0.2, 0.1),
	}
	for i := range pts {
		for j := i + 1; j < len(pts); j++ {
			dd := math.Abs(u.Distance(pts[i]) - u.Distance(pts[j]))
			dist := pts[i].Sub(pts[j]).Len()
			if dd > dist+1e-9 {
				t.Fatalf("Lipschitz violated: |dd|=%g > dist=%g", dd, dist)
			}
		}
	}
	// Opposing-normal cancellation fallback in blendNormals.
	if got := blendNormals(maths.XAxis, maths.XAxis.Neg(), 0.5); !got.Near(maths.XAxis, 1e-12) {
		t.Fatalf("cancel fallback (w=0.5) = %v, want +X", got)
	}
	if got := blendNormals(maths.XAxis, maths.XAxis.Neg(), 0.5); got == (maths.Vec{}) {
		t.Fatal("blendNormals returned zero vector")
	}
	if got := blendNormals(maths.V(1, 0, 0), maths.V(-1, 0, 0), 0.75); !got.Near(maths.V(-1, 0, 0), 1e-12) {
		t.Fatalf("dominant B normal = %v, want -X", got)
	}
	// Force exact zero cancellation with weightB > 0.5 by scaled opposing vectors.
	if got := blendNormals(maths.V(3, 0, 0), maths.V(-1, 0, 0), 0.75); !got.Near(maths.V(-1, 0, 0), 1e-12) {
		t.Fatalf("cancel fallback (w=0.75) = %v, want -X", got)
	}
}

// TestSmoothUnionRefusesNilOrNonPositiveRadius
//
//	tests: NewSmoothUnion
//	behaviour: nil operands or nonpositive/nonfinite blend radii are refused
//	anti-test of: TestSmoothUnionBlendsOverlapAndPreservesLipschitz
//	added: 2026-12-12
func TestSmoothUnionRefusesNilOrNonPositiveRadius(t *testing.T) {
	a, _ := FromShape(shape.Sphere{Radius: 0.5}, "a")
	if _, err := NewSmoothUnion(nil, a, 0.1); !errors.Is(err, ErrNilSolid) {
		t.Fatalf("nil A err = %v, want ErrNilSolid", err)
	}
	if _, err := NewSmoothUnion(a, nil, 0.1); !errors.Is(err, ErrNilSolid) {
		t.Fatalf("nil B err = %v, want ErrNilSolid", err)
	}
	for _, r := range []float64{0, -0.1, math.NaN(), math.Inf(1)} {
		if _, err := NewSmoothUnion(a, a, r); !errors.Is(err, ErrInvalidBlendRadius) {
			t.Fatalf("radius %v err = %v, want ErrInvalidBlendRadius", r, err)
		}
	}
}

// TestSmoothDifferenceFilletsCutAndReversesNormal
//
//	tests: NewSmoothDifference, SmoothDifference.Distance, SmoothDifference.Surface, SmoothDifference.Bounds
//	behaviour: smooth subtraction rounds cut edges, reverses cutter normal, and assigns cut feature
//	added: 2026-12-12
func TestSmoothDifferenceFilletsCutAndReversesNormal(t *testing.T) {
	base, _ := FromShape(shape.Sphere{Radius: 0.6}, "body")
	cutter, err := NewTube(TubeSpec{
		Start:        maths.V(0, 0, -0.2),
		End:          maths.V(0, 0, 0.8),
		Up:           maths.Up,
		StartRadius:  0.25,
		Ends:         ClosedEnds,
		OuterFeature: "tool",
	})
	if err != nil {
		t.Fatal(err)
	}
	diff, err := NewSmoothDifference(base, cutter, 0.1, "socket")
	if err != nil {
		t.Fatal(err)
	}
	if diff.Radius() != 0.1 || diff.Bounds() != base.Bounds() {
		t.Fatalf("unexpected radius/bounds: %g, %+v", diff.Radius(), diff.Bounds())
	}
	// Pure base far from cutter.
	if got := diff.Surface(maths.V(0, 0, -0.6)).Feature; got != "body" {
		t.Fatalf("base face feature = %q, want body", got)
	}
	// Pure cutter wall inside the bore reverses normal inward toward Z axis.
	boreWall := maths.V(0.25, 0, 0.2)
	sWall := diff.Surface(boreWall)
	if sWall.Feature != "socket" || sWall.Normal.Dot(maths.XAxis.Neg()) < 0.99 {
		t.Fatalf("pure cut Surface = %+v, want socket with -X normal", sWall)
	}
	// Blend band where dBase and -dCut are within 0.1 m.
	lip := maths.V(0.27, 0, 0.54)
	if !(diff.Distance(lip) > math.Max(base.Distance(lip), -cutter.Distance(lip))) {
		t.Fatal("smooth difference should fillet strictly above hard max at lip")
	}
	if !diff.Normal(lip).Near(diff.GeometricNormal(lip), 1e-12) {
		t.Fatal("Normal and GeometricNormal differ on SmoothDifference")
	}
	// Blend band on both base-dominant and cut-dominant sides.
	_ = diff.Surface(maths.V(0.29, 0, 0.53))
	_ = diff.Surface(maths.V(0.24, 0, 0.55))
}

// TestSmoothDifferenceRefusesInvalidOperands
//
//	tests: NewSmoothDifference
//	behaviour: nil operands or nonpositive blend radius are refused on SmoothDifference
//	anti-test of: TestSmoothDifferenceFilletsCutAndReversesNormal
//	added: 2026-12-12
func TestSmoothDifferenceRefusesInvalidOperands(t *testing.T) {
	a, _ := FromShape(shape.Sphere{Radius: 0.5}, "a")
	if _, err := NewSmoothDifference(nil, a, 0.1, "cut"); !errors.Is(err, ErrNilSolid) {
		t.Fatalf("nil base err = %v", err)
	}
	if _, err := NewSmoothDifference(a, nil, 0.1, "cut"); !errors.Is(err, ErrNilSolid) {
		t.Fatalf("nil cutter err = %v", err)
	}
	if _, err := NewSmoothDifference(a, a, 0, "cut"); !errors.Is(err, ErrInvalidBlendRadius) {
		t.Fatalf("zero radius err = %v", err)
	}
}

// TestSmoothIntersectionRoundsOverlapEdges
//
//	tests: NewSmoothIntersection, SmoothIntersection.Distance, SmoothIntersection.Surface, SmoothIntersection.Bounds
//	behaviour: smooth intersection rounds the overlap seam and keeps conservative intersected bounds
//	added: 2026-12-12
func TestSmoothIntersectionRoundsOverlapEdges(t *testing.T) {
	a, _ := FromShape(shape.Sphere{Radius: 0.6}, "sphere")
	b, err := NewTube(TubeSpec{
		Start:        maths.V(-0.2, 0, 0),
		End:          maths.V(0.8, 0, 0),
		Up:           maths.Up,
		StartRadius:  0.4,
		Ends:         ClosedEnds,
		OuterFeature: "cyl",
	})
	if err != nil {
		t.Fatal(err)
	}
	inter, err := NewSmoothIntersection(a, b, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	if inter.Radius() != 0.1 || inter.Bounds() != intersectBoxes(a.Bounds(), b.Bounds()) {
		t.Fatalf("unexpected radius/bounds: %g, %+v", inter.Radius(), inter.Bounds())
	}
	// Pure A, pure B, and both sides of the blend seam.
	if got := inter.Surface(maths.V(0.58, 0, 0)).Feature; got != "sphere" {
		t.Fatalf("pure-A feature = %q, want sphere", got)
	}
	if got := inter.Surface(maths.V(0.1, 0.4, 0)).Feature; got != "cyl" {
		t.Fatalf("pure-B feature = %q, want cyl", got)
	}
	seamA := maths.V(0.46, 0.39, 0)
	seamB := maths.V(0.43, 0.41, 0)
	if !(inter.Distance(seamA) > math.Max(a.Distance(seamA), b.Distance(seamA))) {
		t.Fatal("smooth intersection should round strictly above hard max")
	}
	if !inter.Normal(seamA).Near(inter.GeometricNormal(seamA), 1e-12) {
		t.Fatal("Normal and GeometricNormal differ on SmoothIntersection")
	}
	_ = inter.Surface(seamB)
}

// TestSmoothIntersectionRefusesInvalidOperands
//
//	tests: NewSmoothIntersection
//	behaviour: nil operands or nonpositive blend radius are refused on SmoothIntersection
//	anti-test of: TestSmoothIntersectionRoundsOverlapEdges
//	added: 2026-12-12
func TestSmoothIntersectionRefusesInvalidOperands(t *testing.T) {
	a, _ := FromShape(shape.Sphere{Radius: 0.5}, "a")
	if _, err := NewSmoothIntersection(nil, a, 0.1); !errors.Is(err, ErrNilSolid) {
		t.Fatalf("nil A err = %v", err)
	}
	if _, err := NewSmoothIntersection(a, nil, 0.1); !errors.Is(err, ErrNilSolid) {
		t.Fatalf("nil B err = %v", err)
	}
	if _, err := NewSmoothIntersection(a, a, -0.05); !errors.Is(err, ErrInvalidBlendRadius) {
		t.Fatalf("negative radius err = %v", err)
	}
}
