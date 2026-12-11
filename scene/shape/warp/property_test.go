package warp

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"pgregory.net/rapid"
)

// TestPropertySweepDistanceIsOneLipschitzAndBounded
//
//	tests: Sweep.Distance, Sweep.Bounds
//	behaviour: on random pairs near the duct, |d(p)-d(q)| <= |p-q| and points outside Bounds are positive
//	added: 2026-12-11
func TestPropertySweepDistanceIsOneLipschitzAndBounded(t *testing.T) {
	duct := ductFixture(t)
	box := duct.Bounds()

	rapid.Check(t, func(rt *rapid.T) {
		p := maths.V(
			rapid.Float64Range(-1.0, 2.0).Draw(rt, "px"),
			rapid.Float64Range(-1.0, 1.5).Draw(rt, "py"),
			rapid.Float64Range(-1.0, 3.0).Draw(rt, "pz"),
		)
		q := maths.V(
			rapid.Float64Range(-1.0, 2.0).Draw(rt, "qx"),
			rapid.Float64Range(-1.0, 1.5).Draw(rt, "qy"),
			rapid.Float64Range(-1.0, 3.0).Draw(rt, "qz"),
		)
		dp := duct.Distance(p)
		dq := duct.Distance(q)
		step := p.Sub(q).Len()
		if math.Abs(dp-dq) > step+1e-10 {
			rt.Fatalf("1-Lipschitz violated: |%g - %g| = %g > %g",
				dp, dq, math.Abs(dp-dq), step)
		}
		outside := p.X < box.Min.X || p.X > box.Max.X ||
			p.Y < box.Min.Y || p.Y > box.Max.Y ||
			p.Z < box.Min.Z || p.Z > box.Max.Z
		if outside && dp <= 0 {
			rt.Fatalf("point %v outside Bounds %+v has nonpositive dist %g",
				p, box, dp)
		}
	})
}

// TestPropertyBooleanDifferencePreservesOneLipschitz
//
//	tests: Difference.Distance, Sweep.Distance
//	behaviour: subtracting a sphere from the S-bend duct preserves the 1-Lipschitz bound across random point pairs
//	anti-test of: TestPropertySweepDistanceIsOneLipschitzAndBounded
//	added: 2026-12-11
func TestPropertyBooleanDifferencePreservesOneLipschitz(t *testing.T) {
	duct := ductFixture(t)
	cutter, err := FromShape(shape.Sphere{Radius: 0.15}, "cut")
	if err != nil {
		t.Fatal(err)
	}
	carved, err := NewDifference(duct, cutter, "port")
	if err != nil {
		t.Fatal(err)
	}
	rapid.Check(t, func(rt *rapid.T) {
		p := maths.V(
			rapid.Float64Range(-0.5, 1.2).Draw(rt, "px"),
			rapid.Float64Range(-0.5, 0.8).Draw(rt, "py"),
			rapid.Float64Range(-0.5, 2.5).Draw(rt, "pz"),
		)
		q := maths.V(
			rapid.Float64Range(-0.5, 1.2).Draw(rt, "qx"),
			rapid.Float64Range(-0.5, 0.8).Draw(rt, "qy"),
			rapid.Float64Range(-0.5, 2.5).Draw(rt, "qz"),
		)
		dp := carved.Distance(p)
		dq := carved.Distance(q)
		step := p.Sub(q).Len()
		if math.Abs(dp-dq) > step+1e-10 {
			rt.Fatalf("difference 1-Lipschitz violated: |%g - %g| > %g",
				dp, dq, step)
		}
	})
}

// TestPropertyFramesAreOrthonormalAcrossDomain
//
//	tests: Curve.AtParameter, Curve.AtLength
//	behaviour: random parameter and arc-length samples on the S-bend curve produce orthonormal right-handed frames
//	added: 2026-12-11
func TestPropertyFramesAreOrthonormalAcrossDomain(t *testing.T) {
	curve := sBendDuctCurve(t)
	rapid.Check(t, func(rt *rapid.T) {
		param := rapid.Float64Range(0, 1).Draw(rt, "t")
		frame, err := curve.AtParameter(param)
		if err != nil {
			rt.Fatal(err)
		}
		assertOrthonormal(t, frame.Axes)

		arc := rapid.Float64Range(0, curve.Length()).Draw(rt, "s")
		arcFrame, err := curve.AtLength(arc)
		if err != nil {
			rt.Fatal(err)
		}
		assertOrthonormal(t, arcFrame.Axes)
	})
}

// TestPropertyNearestNeverExceedsSampledCurvePoint
//
//	tests: Curve.Nearest
//	behaviour: Curve.Nearest distance never exceeds the distance to any randomly sampled point on the curve
//	anti-test of: TestPropertyFramesAreOrthonormalAcrossDomain
//	added: 2026-12-11
func TestPropertyNearestNeverExceedsSampledCurvePoint(t *testing.T) {
	curve := sBendDuctCurve(t)
	rapid.Check(t, func(rt *rapid.T) {
		probe := maths.V(
			rapid.Float64Range(-1.0, 2.0).Draw(rt, "px"),
			rapid.Float64Range(-1.0, 1.5).Draw(rt, "py"),
			rapid.Float64Range(-1.0, 3.0).Draw(rt, "pz"),
		)
		sampleT := rapid.Float64Range(0, 1).Draw(rt, "sampleT")
		sampleFrame, err := curve.AtParameter(sampleT)
		if err != nil {
			rt.Fatal(err)
		}
		got := curve.Nearest(probe)
		sampleDist := sampleFrame.Origin.Sub(probe).Len()
		if got.Distance > sampleDist+1e-10 {
			rt.Fatalf("nearest %g > sampled %g at t=%g",
				got.Distance, sampleDist, sampleT)
		}
	})
}
