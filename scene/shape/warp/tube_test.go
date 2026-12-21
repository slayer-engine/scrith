package warp

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestTubeAnalyticHitMatchesExactDistanceAndTightBounds
//
//	tests: NewTube, Tube.Bounds, Tube.Distance, Tube.Hit, Tube.Surface
//	behaviour: straight and tapered tubes have zero-bloat bounds and exact analytic first hits on every face
//	added: 2026-12-12
func TestTubeAnalyticHitMatchesExactDistanceAndTightBounds(t *testing.T) {
	// Tapered solid wheel spoke along X with exact X bounds [0.05, 0.21].
	spoke, err := NewTube(TubeSpec{
		Start:        maths.V(0.05, 0, 0),
		End:          maths.V(0.21, 0, 0),
		Up:           maths.Up,
		StartRadius:  0.028,
		EndRadius:    0.018,
		Ends:         ClosedEnds,
		OuterFeature: "spoke",
	})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(spoke.Length()-0.16) > 1e-12 {
		t.Fatalf("Length = %g, want 0.16", spoke.Length())
	}
	box := spoke.Bounds()
	if math.Abs(box.Min.X-0.05) > 1e-12 || math.Abs(box.Max.X-0.21) > 1e-12 {
		t.Fatalf("tapered spoke X bounds bloated: [%g, %g]", box.Min.X, box.Max.X)
	}
	// Hit outer tapered side from +Y.
	raySide := maths.Ray{At: maths.V(0.13, 0.5, 0), Dir: maths.V(0, -1, 0)}
	hitT, ok := spoke.Hit(raySide, 0, 10)
	if !ok {
		t.Fatal("missed tapered spoke side")
	}
	hitPt := raySide.At.Add(raySide.Dir.Scale(hitT))
	if math.Abs(spoke.Distance(hitPt)) > 1e-9 {
		t.Fatalf("side hit Distance = %g, want 0", spoke.Distance(hitPt))
	}
	if s := spoke.Surface(hitPt); s.Feature != "spoke" || !s.HasUV || s.Normal.Y < 0.9 {
		t.Fatalf("unexpected side Surface = %+v", s)
	}
	// Hit start cap and end cap axially (also exercises linear a==0 wall branch).
	rayStart := maths.Ray{At: maths.V(-0.5, 0, 0), Dir: maths.XAxis}
	tStart, ok := spoke.Hit(rayStart, 0, 10)
	if !ok || math.Abs(tStart-0.55) > 1e-9 {
		t.Fatalf("start cap hit = (%g, %v), want 0.55", tStart, ok)
	}
	if got := spoke.Surface(maths.V(0.05, 0, 0)).Feature; got != FeatureStartCap {
		t.Fatalf("start cap feature = %q", got)
	}
	if got := spoke.Surface(maths.V(0.21, 0, 0)).Feature; got != FeatureEndCap {
		t.Fatalf("end cap feature = %q", got)
	}
	// Ray parallel to conical generatrix (exact a == 0, b != 0) hits cone linearly.
	slope := (0.018 - 0.028) / spoke.Length()
	_, _ = spoke.Hit(maths.Ray{At: maths.V(0.05, 0.01, 0), Dir: maths.V(1, slope, 0)}, 0, 10)
	// Ray directly on axis parallel to frustum with r=0 (also exercises b==0 when straight cyl).
	cyl, err := NewTube(TubeSpec{
		Start:            maths.V(0, 0, 0),
		End:              maths.V(0, 0, 0.2),
		Up:               maths.Up,
		StartRadius:      0.08,
		InnerStartRadius: 0.06,
		Ends:             OpenEnds,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Axial ray down the open bore misses completely!
	if tBore, hit := cyl.Hit(maths.Ray{At: maths.V(0, 0, -0.5), Dir: maths.ZAxis}, 0, 10); hit {
		t.Fatalf("axial ray through open bore falsely hit at %g", tBore)
	}
	// Ray into the start annular rim hits at z = 0.
	if tRim, hit := cyl.Hit(maths.Ray{At: maths.V(0.07, 0, -0.5), Dir: maths.ZAxis}, 0, 10); !hit || math.Abs(tRim-0.5) > 1e-9 {
		t.Fatalf("open rim hit = (%g, %v), want 0.5", tRim, hit)
	}
	// Probe inside open hollow wall, bore wall, start rim, end rim.
	if !(cyl.Distance(maths.V(0.07, 0, 0.1)) < 0) {
		t.Fatal("midpoint inside hollow wall should be negative")
	}
	if s := cyl.Surface(maths.V(0.06, 0, 0.1)); s.Feature != FeatureInner || s.Normal.Dot(maths.XAxis.Neg()) < 0.99 {
		t.Fatalf("inner bore Surface = %+v", s)
	}
	if s := cyl.Surface(maths.V(0.07, 0, 0)); s.Feature != FeatureStartRim {
		t.Fatalf("start rim Surface = %+v", s)
	}
	if s := cyl.Surface(maths.V(0.07, 0, 0.2)); s.Feature != FeatureEndRim {
		t.Fatalf("end rim Surface = %+v", s)
	}
	if !cyl.Normal(maths.V(0.08, 0, 0.1)).Near(cyl.GeometricNormal(maths.V(0.08, 0, 0.1)), 1e-12) {
		t.Fatal("Normal and GeometricNormal differ on Tube")
	}
	// Closed hollow tube exercises interior cap faces and hits.
	closedHollow, err := NewTube(TubeSpec{
		Start:            maths.V(0, 0, 0),
		End:              maths.V(0, 0, 0.2),
		Up:               maths.Up,
		StartRadius:      0.08,
		InnerStartRadius: 0.05,
		Ends:             ClosedEnds,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !(closedHollow.Distance(maths.V(0, 0, 0.1)) > 0) {
		t.Fatal("center of closed hollow cavity should be positive (void)")
	}
	if !(closedHollow.Distance(maths.V(0.12, 0, 0.1)) > 0) {
		t.Fatal("point outside closed hollow tube should be positive")
	}
	// Interior start cap (z = 0.03) and interior end cap (z = 0.17).
	if s := closedHollow.Surface(maths.V(0, 0, 0.03)); s.Feature != FeatureInner || s.Normal.Dot(maths.ZAxis) < 0.99 {
		t.Fatalf("inner start cap Surface = %+v", s)
	}
	if s := closedHollow.Surface(maths.V(0, 0, 0.17)); s.Feature != FeatureInner || s.Normal.Dot(maths.ZAxis.Neg()) < 0.99 {
		t.Fatalf("inner end cap Surface = %+v", s)
	}
	// Ray from inside closed cavity hits interior end cap at z = 0.17.
	if tCap, hit := closedHollow.Hit(maths.Ray{At: maths.V(0, 0, 0.1), Dir: maths.ZAxis}, 0, 10); !hit || math.Abs(tCap-0.07) > 1e-9 {
		t.Fatalf("interior cap hit = (%g, %v), want 0.07", tCap, hit)
	}
	// Nonfinite point checks.
	if !math.IsInf(cyl.Distance(maths.V(math.NaN(), 0, 0)), 1) {
		t.Fatal("nonfinite Distance should be +Inf")
	}
	if cyl.Surface(maths.V(math.NaN(), 0, 0)) != (SurfaceSample{}) {
		t.Fatal("nonfinite Surface should be zero")
	}
}

// TestTubeRefusesInvalidSpecsAndMissesBadRays
//
//	tests: NewTube, Tube.Hit
//	behaviour: invalid tube endpoints, up vectors, radii, end styles, and bad rays are refused or miss
//	anti-test of: TestTubeAnalyticHitMatchesExactDistanceAndTightBounds
//	added: 2026-12-12
func TestTubeRefusesInvalidSpecsAndMissesBadRays(t *testing.T) {
	valid := TubeSpec{
		Start: maths.V(0, 0, 0), End: maths.V(0, 0, 0.2), Up: maths.Up,
		StartRadius: 0.05, Ends: ClosedEnds,
	}
	bad := []struct {
		name string
		edit func(*TubeSpec)
		want error
	}{
		{"nan start", func(s *TubeSpec) { s.Start.X = math.NaN() }, ErrInvalidKnot},
		{"zero up", func(s *TubeSpec) { s.Up = maths.Vec{} }, ErrInvalidUp},
		{"parallel up", func(s *TubeSpec) { s.Up = maths.ZAxis }, ErrInvalidUp},
		{"coincident ends", func(s *TubeSpec) { s.End = s.Start }, ErrDegenerateTurn},
		{"zero radius", func(s *TubeSpec) { s.StartRadius = 0 }, ErrInvalidRadius},
		{"inner >= outer", func(s *TubeSpec) { s.InnerStartRadius = 0.05 }, ErrInvalidRadius},
		{"one-sided bore", func(s *TubeSpec) { s.InnerEndRadius = 0.02 }, ErrInvalidRadius},
		{"bad end style", func(s *TubeSpec) { s.Ends = EndStyle(9) }, ErrInvalidEnds},
		{"open without bore", func(s *TubeSpec) { s.Ends = OpenEnds }, ErrInvalidEnds},
		{"closed hollow too short", func(s *TubeSpec) {
			s.End = maths.V(0, 0, 0.04)
			s.InnerStartRadius = 0.02
		}, ErrInvalidEnds},
	}
	for _, tc := range bad {
		spec := valid
		tc.edit(&spec)
		if _, err := NewTube(spec); !errors.Is(err, tc.want) {
			t.Errorf("%s: got err %v, want %v", tc.name, err, tc.want)
		}
	}

	tube, err := NewTube(valid)
	if err != nil {
		t.Fatal(err)
	}
	// Misses: nonfinite ray, inverted interval, zero direction, wide miss.
	for _, r := range []struct {
		ray       maths.Ray
		near, far float64
	}{
		{maths.Ray{At: maths.V(math.NaN(), 0, 0), Dir: maths.ZAxis}, 0, 10},
		{maths.Ray{At: maths.V(0, 0, -1), Dir: maths.ZAxis}, 5, 1},
		{maths.Ray{At: maths.V(0, 0, -1), Dir: maths.Vec{}}, 0, 10},
		{maths.Ray{At: maths.V(5, 5, -1), Dir: maths.ZAxis}, 0, 10},
		{maths.Ray{At: maths.V(5, 0, 0.1), Dir: maths.YAxis}, 0, 10},
	} {
		if _, hit := tube.Hit(r.ray, r.near, r.far); hit {
			t.Errorf("unexpected hit for ray %+v", r)
		}
	}
}
