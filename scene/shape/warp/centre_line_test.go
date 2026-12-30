// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"pgregory.net/rapid"
)

// lineStations is how many places along a line are asked whether they are inside.
const lineStations = 200

// outsideOwnLine returns the first station of curve's own line, ends apart, that solid
// says is not inside it, as a share of the way along, and the distance it gave there.
func outsideOwnLine(t testing.TB, solid Solid, curve *Curve) (float64, float64, bool) {
	t.Helper()
	for i := 1; i < lineStations; i++ {
		share := float64(i) / lineStations
		frame, err := curve.AtLength(share * curve.Length())
		if err != nil {
			t.Fatal(err)
		}
		if d := solid.Distance(frame.Origin); d >= 0 {
			return share, d, true
		}
	}
	return 0, 0, false
}

// lineThrough builds a curve from points and the tangent at each.
func lineThrough(t testing.TB, up maths.Vec, knots ...Knot) *Curve {
	t.Helper()
	curve, err := NewCurve(knots, up)
	if err != nil {
		t.Fatal(err)
	}
	return curve
}

// walkingStick is a line that goes up, turns over and comes back down past its start.
func walkingStick(t testing.TB) *Curve {
	return lineThrough(t, maths.ZAxis,
		Knot{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0.2, 0)},
		Knot{Point: maths.V(0.1, 0.2, 0), Tangent: maths.V(0.2, 0, 0)},
		Knot{Point: maths.V(0.2, 0, 0), Tangent: maths.V(0, -0.2, 0)},
		Knot{Point: maths.V(0.2, -0.2, 0), Tangent: maths.V(0, -0.2, 0)})
}

// round is the section of a round rod of the given radius.
func round(radius float64) RoundedRect {
	return RoundedRect{HalfWidth: radius, HalfHeight: radius, CornerRadius: radius}
}

// antlerLines returns the five lines of the antler of the guide, with their radii at each end.
func antlerLines(t testing.TB) ([]*Curve, [][2]float64) {
	t.Helper()
	beam := lineThrough(t, maths.XAxis,
		Knot{Point: maths.V(0, 0, 0), Tangent: maths.V(-0.05, 0.40, -0.12)},
		Knot{Point: maths.V(0.10, 0.42, -0.10), Tangent: maths.V(0.18, 0.30, 0.02)},
		Knot{Point: maths.V(0.36, 0.60, 0.04), Tangent: maths.V(0.26, 0.10, 0.18)})
	lines := []*Curve{beam}
	radii := [][2]float64{{0.020, 0.004}}
	for _, tine := range []struct {
		from, thick     float64
		setsOff, to, in maths.Vec
	}{
		{0.05, 0.011, maths.V(-0.02, 0.02, 0.22), maths.V(-0.02, 0.18, 0.20), maths.V(0.02, 0.20, 0.03)},
		{0.20, 0.010, maths.V(-0.03, 0.02, 0.20), maths.V(0.00, 0.34, 0.16), maths.V(0.03, 0.20, 0.04)},
		{0.44, 0.010, maths.V(0.02, 0.10, 0.20), maths.V(0.13, 0.64, 0.10), maths.V(0.02, 0.22, 0.02)},
		{0.60, 0.008, maths.V(0.02, 0.16, 0.02), maths.V(0.25, 0.74, 0.02), maths.V(0.03, 0.18, 0.05)},
	} {
		start, err := beam.AtLength(tine.from)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, lineThrough(t, maths.XAxis,
			Knot{Point: start.Origin, Tangent: tine.setsOff},
			Knot{Point: tine.to, Tangent: tine.in}))
		radii = append(radii, [2]float64{tine.thick, 0.002})
	}
	return lines, radii
}

// reportedVolute is the volute that had nothing from 180 to 345 degrees round.
func reportedVolute(t testing.TB) *Volute {
	t.Helper()
	volute, err := NewVolute(VoluteSpec{InnerRadius: 0.045, TongueRadius: 0.012,
		InletRadius: 0.032, ExitLength: 0.07})
	if err != nil {
		t.Fatal(err)
	}
	return volute
}

// TestEverySweepHoldsItsOwnLine
//
//	tests: NewSweep, NewProfileSweep, NewVolute, ProfileSweep.Distance
//	behaviour: every point of a sweep's own centre line, bar the two ends, is inside the sweep
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.hold_their_own_line
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEverySweepHoldsItsOwnLine(t *testing.T) {
	t.Parallel()
	stick := walkingStick(t)
	plain, err := NewSweep(SweepSpec{Curve: stick, OuterRadius: 0.02, Ends: ClosedEnds})
	if err != nil {
		t.Fatal(err)
	}
	solids := map[string]Solid{"sweep": plain}
	lines := map[string]*Curve{"sweep": stick}
	for name, spec := range map[string]ProfileSweepSpec{
		"rod":    {StartProfile: round(0.02)},
		"taper":  {StartProfile: round(0.02), EndProfile: round(0.008)},
		"square": {StartProfile: RoundedRect{HalfWidth: 0.02, HalfHeight: 0.01, CornerRadius: 0.003}, Twist: 1},
		"raked":  {StartProfile: round(0.02), StartRake: maths.V(0.5, -1, 0), EndRake: maths.V(0.5, -1, 0)},
	} {
		spec.Curve = stick
		if solids[name], err = NewProfileSweep(spec); err != nil {
			t.Fatal(name, err)
		}
		lines[name] = stick
	}
	volute := reportedVolute(t)
	solids["volute"], lines["volute"] = volute, volute.Curve()
	beams, radii := antlerLines(t)
	for i, line := range beams {
		name := string(rune('a' + i))
		if solids[name], err = NewProfileSweep(ProfileSweepSpec{Curve: line,
			StartProfile: round(radii[i][0]), EndProfile: round(radii[i][1])}); err != nil {
			t.Fatal(err)
		}
		lines[name] = line
	}
	for name, solid := range solids {
		if share, d, out := outsideOwnLine(t, solid, lines[name]); out {
			t.Errorf("%s: %.0f%% along its own line is %+.1f mm from it", name, share*100, d*1000)
		}
	}
}

// TestRandomLinesThatTurnBackHoldTheirOwnLine
//
//	tests: NewProfileSweep, ProfileSweep.Distance
//	behaviour: a sweep along a random line that turns back holds every point of that line
//	anti-test of: TestEverySweepHoldsItsOwnLine
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.random_lines_hold
//	ft:role=correctness
//	ft:inputs=generated
//	ft:constraints=none
//	ft:objective=none
func TestRandomLinesThatTurnBackHoldTheirOwnLine(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		out := rapid.Float64Range(0.1, 0.4).Draw(rt, "out")
		across := rapid.Float64Range(0.08, 0.3).Draw(rt, "across")
		back := rapid.Float64Range(-0.3, 0.05).Draw(rt, "back")
		lift := rapid.Float64Range(-0.05, 0.05).Draw(rt, "lift")
		pull := rapid.Float64Range(0.15, 0.35).Draw(rt, "pull")
		curve, err := NewCurve([]Knot{
			{Point: maths.V(0, 0, 0), Tangent: maths.V(0, pull, 0)},
			{Point: maths.V(across/2, out, lift), Tangent: maths.V(pull, 0, 0)},
			{Point: maths.V(across, back, 0), Tangent: maths.V(0, -pull, 0)},
		}, maths.ZAxis)
		if err != nil {
			rt.Skip()
		}
		solid, err := NewProfileSweep(ProfileSweepSpec{Curve: curve,
			StartProfile: round(rapid.Float64Range(0.004, 0.025).Draw(rt, "thick")),
			EndProfile:   round(rapid.Float64Range(0.004, 0.025).Draw(rt, "thin"))})
		if err != nil {
			rt.Skip()
		}
		if share, d, outside := outsideOwnLine(t, solid, curve); outside {
			rt.Fatalf("%.0f%% along is %+.1f mm from it", share*100, d*1000)
		}
		if d := solid.Distance(maths.V(0, -0.2, 0.2)); !(d > 0) || math.IsInf(d, 0) {
			rt.Fatalf("a far place gives %g", d)
		}
	})
}
