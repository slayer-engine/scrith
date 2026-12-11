package warp

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// benchSBendKnots is the fixed S-bend ventilation duct centerline for
// repeatable construction, query and contour baselines.
var benchSBendKnots = []Knot{
	{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0, 1.0)},
	{Point: maths.V(0.35, 0.08, 1.0), Tangent: maths.V(0.55, 0.12, 1.0)},
	{Point: maths.V(0.70, 0.16, 2.0), Tangent: maths.V(0, 0, 1.0)},
}

// BenchmarkNewSweepDuct measures checked curve + sweep construction cost.
func BenchmarkNewSweepDuct(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		curve, err := NewCurve(benchSBendKnots, maths.Up)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := NewSweep(SweepSpec{
			Curve:       curve,
			OuterRadius: 0.14,
			InnerRadius: 0.11,
			Ends:        OpenEnds,
		}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkSweepDistance measures hot-path scalar Distance latency and allocs.
func BenchmarkSweepDistance(b *testing.B) {
	curve, err := NewCurve(benchSBendKnots, maths.Up)
	if err != nil {
		b.Fatal(err)
	}
	duct, err := NewSweep(SweepSpec{
		Curve:       curve,
		OuterRadius: 0.14,
		InnerRadius: 0.11,
		Ends:        OpenEnds,
	})
	if err != nil {
		b.Fatal(err)
	}
	probe := maths.V(0.45, 0.12, 1.05)
	b.ReportAllocs()
	b.ResetTimer()
	var sink float64
	for range b.N {
		sink += duct.Distance(probe)
	}
	if sink == -1e99 {
		b.Fatal("unreachable")
	}
}

// BenchmarkSweepSurface measures off-hot-path Surface metadata lookup cost.
func BenchmarkSweepSurface(b *testing.B) {
	curve, err := NewCurve(benchSBendKnots, maths.Up)
	if err != nil {
		b.Fatal(err)
	}
	duct, err := NewSweep(SweepSpec{
		Curve:       curve,
		OuterRadius: 0.14,
		InnerRadius: 0.11,
		Ends:        OpenEnds,
	})
	if err != nil {
		b.Fatal(err)
	}
	probe := maths.V(0.49, 0.08, 1.0)
	b.ReportAllocs()
	b.ResetTimer()
	var sink SurfaceSample
	for range b.N {
		sink = duct.Surface(probe)
	}
	if !sink.HasUV {
		b.Fatal("expected UV")
	}
}

// BenchmarkDuctVoxelContour measures voxel.Grid.FieldSurfaceWith cost and
// output triangle count on the fixed S-bend ventilation duct.
func BenchmarkDuctVoxelContour(b *testing.B) {
	curve, err := NewCurve(benchSBendKnots, maths.Up)
	if err != nil {
		b.Fatal(err)
	}
	duct, err := NewSweep(SweepSpec{
		Curve:       curve,
		OuterRadius: 0.14,
		InnerRadius: 0.11,
		Ends:        OpenEnds,
	})
	if err != nil {
		b.Fatal(err)
	}
	field, err := SurfaceField(duct, func(f Feature) voxel.Voxel {
		switch f {
		case FeatureOuter:
			return 1
		case FeatureInner:
			return 2
		default:
			return 3
		}
	}, 4)
	if err != nil {
		b.Fatal(err)
	}
	bounds := duct.Bounds()
	center := bounds.Min.Add(bounds.Max).Scale(0.5)
	centered := func(p maths.Vec) (float64, voxel.Voxel) {
		return field(p.Add(center))
	}

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		grid, err := voxel.New(maths.V(48, 32, 104), 0.025)
		if err != nil {
			b.Fatal(err)
		}
		parts, err := grid.FieldSurfaceWith(centered, voxel.FieldFinish{
			Tolerance: 0.004,
		})
		if err != nil {
			b.Fatal(err)
		}
		if len(parts) == 0 {
			b.Fatal("empty contour")
		}
	}
}
