// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestASweepIsStillCutFlatAtItsMouths
//
//	tests: NewProfileSweep, ProfileSweep.Distance, ProfileSweep.Surface, Volute.Distance
//	behaviour: just past either end of a line that turns back is outside, on the flat end face
//	anti-test of: TestEverySweepHoldsItsOwnLine
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.mouths_stay_flat
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASweepIsStillCutFlatAtItsMouths(t *testing.T) {
	t.Parallel()
	// The stick turns back behind its start and the crook behind its end. The short line is a hairpin
	// with raked mouths, each tilted over the other leg.
	short := lineThrough(t, maths.ZAxis,
		Knot{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0.12, 0)},
		Knot{Point: maths.V(0.06, 0, 0), Tangent: maths.V(0, -0.12, 0)})
	stick := walkingStick(t)
	crook := lineThrough(t, maths.ZAxis,
		Knot{Point: maths.V(0.2, -0.2, 0), Tangent: maths.V(0, 0.2, 0)},
		Knot{Point: maths.V(0.2, 0, 0), Tangent: maths.V(0, 0.2, 0)},
		Knot{Point: maths.V(0.1, 0.2, 0), Tangent: maths.V(-0.2, 0, 0)},
		Knot{Point: maths.V(0, 0, 0), Tangent: maths.V(0, -0.2, 0)})
	for name, spec := range map[string]ProfileSweepSpec{
		"stick": {Curve: stick, StartProfile: round(0.02)},
		"crook": {Curve: crook, StartProfile: round(0.02)},
		"taper": {Curve: stick, StartProfile: round(0.02), EndProfile: round(0.01)},
		"swell": {Curve: crook, StartProfile: round(0.01), EndProfile: round(0.02)},
		"short": {Curve: short, StartProfile: round(0.024), StartRake: maths.V(0.574, -0.819, 0),
			EndRake: maths.V(-0.574, -0.819, 0)},
	} {
		solid, err := NewProfileSweep(spec)
		if err != nil {
			t.Fatal(name, err)
		}
		if share, d, out := outsideOwnLine(t, solid, spec.Curve); out {
			t.Errorf("%s: %.0f%% along is %+.1f mm from it", name, share*100, d*1000)
		}
		for _, end := range []struct {
			at      float64
			out     float64
			feature Feature
		}{{0, -1, FeatureStartCap}, {1, 1, FeatureEndCap}} {
			frame, err := spec.Curve.AtParameter(end.at)
			if err != nil {
				t.Fatal(err)
			}
			past := frame.Origin.Add(frame.Axes.Z.Scale(end.out * 0.004))
			// A raked mouth faces its rake, and the same place is nearer to it.
			facing, rake := frame.Axes.Z.Scale(end.out), spec.StartRake
			if end.at == 1 {
				rake = spec.EndRake
			}
			if rake != (maths.Vec{}) {
				facing = rake.Unit()
			}
			if d := solid.Distance(past); math.Abs(d-past.Sub(frame.Origin).Dot(facing)) > 1e-6 {
				t.Errorf("%s: 4 mm past the end at %g gives %g", name, end.at, d)
			}
			if got := solid.Surface(past); got.Feature != end.feature ||
				!got.Normal.Near(facing, 1e-9) {
				t.Errorf("%s: past the end at %g is %q facing %v", name, end.at, got.Feature,
					got.Normal)
			}
		}
		mid, err := spec.Curve.AtParameter(0.5)
		if err != nil {
			t.Fatal(err)
		}
		if got := solid.Surface(mid.Origin.Add(mid.Axes.X.Scale(0.03))); got.Feature !=
			FeatureOuter || math.Abs(got.Normal.Len()-1) > 1e-9 {
			t.Errorf("%s: beside the middle is %+v", name, got)
		}
	}
}

// TestATurningSweepIsTheBallsAlongItsLine
//
//	tests: ProfileSweep.Distance, NewSweep
//	behaviour: away from its ends a round sweep is as far off as the nearest ball along its line
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.balls_along_the_line
//	ft:role=correctness
//	ft:inputs=generated
//	ft:constraints=deterministic
//	ft:objective=none
func TestATurningSweepIsTheBallsAlongItsLine(t *testing.T) {
	t.Parallel()
	stick := walkingStick(t)
	const places = 4000
	for _, radii := range [][2]float64{{0.02, 0.02}, {0.02, 0.006}, {0.006, 0.025}} {
		solid, err := NewProfileSweep(ProfileSweepSpec{Curve: stick,
			StartProfile: round(radii[0]), EndProfile: round(radii[1])})
		if err != nil {
			t.Fatal(err)
		}
		centres := make([]maths.Vec, places+1)
		sizes := make([]float64, places+1)
		// A ball that touches a taper from inside is this much smaller than the section.
		lean := math.Hypot(1, (radii[1]-radii[0])/stick.Length())
		for i := range centres {
			frame, err := stick.AtLength(float64(i) / places * stick.Length())
			if err != nil {
				t.Fatal(err)
			}
			centres[i] = frame.Origin
			sizes[i] = (radii[0] + (radii[1]-radii[0])*float64(i)/places) / lean
		}
		random := rand.New(rand.NewPCG(3, 4))
		for range 500 {
			at := centres[places/20+random.IntN(places*9/10)].Add(maths.V(
				random.Float64()-0.5, random.Float64()-0.5, random.Float64()-0.5).Scale(0.08))
			want := math.Inf(1)
			nearEnd := false
			for i := range centres {
				if d := at.Sub(centres[i]).Len() - sizes[i]; d < want {
					want, nearEnd = d, i < places/20 || i > places*19/20
				}
			}
			if got := solid.Distance(at); !nearEnd && (got > want+1e-9 || want-got > 1e-5) {
				t.Fatalf("radii %v at %v: distance %g, the balls say %g", radii, at, got, want)
			}
		}
	}
}
