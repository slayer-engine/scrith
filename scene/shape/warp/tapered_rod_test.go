// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// taperedRod is a round rod whose radius goes evenly from first to last over its length.
type taperedRod struct{ first, last, long float64 }

// taperedRods are rods that narrow a lot: one each way round, a longer one, and one so short
// that it narrows by more than its own length.
var taperedRods = map[string]taperedRod{
	"50 to 10 over 100": {first: 0.050, last: 0.010, long: 0.100},
	"10 to 50 over 100": {first: 0.010, last: 0.050, long: 0.100},
	"60 to 5 over 200":  {first: 0.060, last: 0.005, long: 0.200},
	"60 to 5 over 40":   {first: 0.060, last: 0.005, long: 0.040},
}

// radius is the radius asked for at a share of the way along the rod.
func (rod taperedRod) radius(share float64) float64 {
	return rod.first + (rod.last-rod.first)*share
}

// slope is how much the radius grows per metre along the line the rod is on, which is a little
// longer than the rod when it bends.
func (rod taperedRod) slope(line *Curve) float64 { return (rod.last - rod.first) / line.Length() }

// bent makes the rod on a line along Y that leans over by bend at each end, a straight line
// when bend is nought, and returns the line with it.
func (rod taperedRod) bent(t testing.TB, bend float64) (*ProfileSweep, *Curve) {
	t.Helper()
	line := lineThrough(t, maths.ZAxis,
		Knot{Point: maths.V(0, 0, 0), Tangent: maths.V(bend*rod.long, rod.long, 0)},
		Knot{Point: maths.V(0, rod.long, 0), Tangent: maths.V(-bend*rod.long, rod.long, 0)})
	solid, err := NewProfileSweep(ProfileSweepSpec{Curve: line,
		StartProfile: round(rod.first), EndProfile: round(rod.last)})
	if err != nil {
		t.Fatal(err)
	}
	return solid, line
}

// nearlyAll are places along a rod, as shares of its length: just inside each cut, and three
// between them.
var nearlyAll = []float64{1e-6, 0.25, 0.5, 0.75, 1 - 1e-6}

// wallAt goes straight across line, at a share of the way along it and turned by angle, and
// returns the place where it comes out of solid, with how far that is from the line.
func wallAt(t testing.TB, solid Solid, line *Curve, share, angle float64) (maths.Vec, float64) {
	t.Helper()
	frame, err := line.AtLength(share * line.Length())
	if err != nil {
		t.Fatal(err)
	}
	way := frame.Axes.X.Scale(math.Cos(angle)).Add(frame.Axes.Y.Scale(math.Sin(angle)))
	far, _ := maths.Bisect(0, 0.2, 60, func(far float64) bool {
		return solid.Distance(frame.Origin.Add(way.Scale(far))) < 0
	})
	return frame.Origin.Add(way.Scale(far)), far
}

// TestABentTaperedRodIsAsThickAsAStraightOne
//
//	tests: NewProfileSweep, ProfileSweep.Distance
//	behaviour: half way along a slight bend a tapered rod is as thick as on a straight line
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.bent_taper_is_as_thick
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABentTaperedRodIsAsThickAsAStraightOne(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]float64{
		"50 to 10 over 100": 0.030, "10 to 50 over 100": 0.030,
		"60 to 5 over 200": 0.0325, "60 to 5 over 40": 0.0325,
	} {
		for _, bend := range []float64{0, 0.001, 0.01} {
			solid, line := taperedRods[name].bent(t, bend)
			if _, got := wallAt(t, solid, line, 0.5, math.Pi/2); math.Abs(got-want) > want/1000 {
				t.Errorf("%s, bent by %g: %.3f mm half way along, not %.3f", name, bend,
					got*1000, want*1000)
			}
		}
	}
}

// TestATaperedRodStraightensWithoutAJump
//
//	tests: NewProfileSweep, ProfileSweep.Distance
//	behaviour: as its bend goes to nought a tapered rod comes to the straight one, all along it
//	anti-test of: TestABentTaperedRodIsAsThickAsAStraightOne
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.bent_taper_has_no_jump
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestATaperedRodStraightensWithoutAJump(t *testing.T) {
	t.Parallel()
	for name, rod := range taperedRods {
		for _, bend := range []float64{0.1, 1e-2, 1e-3, 1e-5, 1e-7, 1e-9, 1e-11, 1e-13, 0} {
			solid, line := rod.bent(t, bend)
			for _, share := range nearlyAll {
				for turn := range 8 {
					want := rod.radius(share)
					_, got := wallAt(t, solid, line, share, float64(turn)*math.Pi/4)
					if math.Abs(got-want) > 3*bend*want+1e-9 {
						t.Fatalf("%s, bent by %g: %.6f mm at %g along, not %.6f", name, bend,
							got*1000, share, want*1000)
					}
				}
			}
		}
	}
}

// TestABentTaperedRodIsCutToTheSectionsAskedFor
//
//	tests: NewProfileSweep, ProfileSweep.Distance
//	behaviour: at its thick cut a bent tapered rod is just as asked, at its thin one very nearly
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.bent_taper_cuts
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABentTaperedRodIsCutToTheSectionsAskedFor(t *testing.T) {
	t.Parallel()
	for name, rod := range taperedRods {
		for _, bend := range []float64{0.001, 0.01, 0.1} {
			solid, line := rod.bent(t, bend)
			for _, share := range []float64{1e-6, 1 - 1e-6} {
				want, allowed := rod.radius(share), 1e-7
				// The ball that touches the thin cut is a little way back round the bend.
				if want < 0.02 {
					allowed += 1.2 * line.MaxCurvature() * math.Pow(rod.slope(line)*want, 2) / 2
				}
				for turn := range 12 {
					_, got := wallAt(t, solid, line, share, float64(turn)*math.Pi/6)
					if math.Abs(got-want) > allowed {
						t.Errorf("%s, bent by %g: the cut at %.0f is %.4f mm, not %.4f", name,
							bend, share, got*1000, want*1000)
					}
				}
			}
		}
	}
}

// TestNothingOfABentTaperedRodIsPastItsCuts
//
//	tests: ProfileSweep.Distance
//	behaviour: past either cut is as far outside as the cut is, though balls run on behind it
//	anti-test of: TestABentTaperedRodIsCutToTheSectionsAskedFor
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.bent_taper_nothing_past_the_cuts
//	ft:role=correctness
//	ft:inputs=generated
//	ft:constraints=deterministic
//	ft:objective=none
func TestNothingOfABentTaperedRodIsPastItsCuts(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(13, 14))
	for name, rod := range taperedRods {
		solid, line := rod.bent(t, 0.1)
		start, end := line.frameAtParam(0), line.frameAtParam(1)
		start.Axes.Z = start.Axes.Z.Neg()
		for range 2000 {
			for cut, frame := range map[Feature]Frame{FeatureStartCap: start, FeatureEndCap: end} {
				// Anywhere over the mouth, up to as far off as the rod is long.
				past, turn := random.Float64()*rod.long, random.Float64()*2*math.Pi
				aside := random.Float64() * rod.radius(map[Feature]float64{FeatureEndCap: 1}[cut])
				at := frame.Origin.Add(frame.Axes.Z.Scale(past)).
					Add(frame.Axes.X.Scale(aside * math.Cos(turn))).
					Add(frame.Axes.Y.Scale(aside * math.Sin(turn)))
				if got := solid.Distance(at); got < past-1e-12 {
					t.Fatalf("%s: %.3f mm past the %s is %.3f mm outside", name, past*1000, cut, got*1000)
				}
			}
		}
	}
}

// TestABentTaperedRodIsTheBallsThatTouchItsWall
//
//	tests: NewProfileSweep, ProfileSweep.Distance
//	behaviour: anywhere round a bent tapered rod the distance is to its nearest ball, or to a cut
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.bent_taper_balls
//	ft:role=correctness
//	ft:inputs=generated
//	ft:constraints=deterministic
//	ft:objective=none
func TestABentTaperedRodIsTheBallsThatTouchItsWall(t *testing.T) {
	t.Parallel()
	const places = 4000
	for name, rod := range taperedRods {
		solid, line := rod.bent(t, 0.1)
		start, end := line.frameAtParam(0), line.frameAtParam(1)
		thick, back := start, -1.0
		if rod.last > rod.first {
			thick, back = end, 1
		}
		steep := math.Abs(rod.slope(line))
		lean := math.Hypot(1, steep)
		var centres []maths.Vec
		var sizes []float64
		for i := range places + 1 {
			share := float64(i) / places
			frame, err := line.AtLength(share * line.Length())
			if err != nil {
				t.Fatal(err)
			}
			// The rod's own balls, and those from behind its thick cut.
			most := max(rod.first, rod.last)
			on := share * steep * most
			centres = append(centres, frame.Origin, thick.Origin.Add(thick.Axes.Z.Scale(back*on)))
			sizes = append(sizes, rod.radius(share)/lean, (most+steep*on)/lean)
		}
		random := rand.New(rand.NewPCG(7, 8))
		for range 400 {
			at := maths.V((random.Float64()-0.5)*4, random.Float64()*3-1, (random.Float64()-0.5)*4).
				Scale(rod.long)
			want := math.Inf(1)
			for i, centre := range centres {
				want = min(want, at.Sub(centre).Len()-sizes[i])
			}
			want = max(want, at.Sub(start.Origin).Dot(start.Axes.Z.Neg()),
				at.Sub(end.Origin).Dot(end.Axes.Z))
			if got := solid.Distance(at); got > want+1e-9 || want-got > 1e-5 {
				t.Fatalf("%s at %v: distance %g, the balls say %g", name, at, got, want)
			}
		}
	}
}

// TestABentTaperedRodNeverSaysFurtherThanItIs
//
//	tests: ProfileSweep.Distance
//	behaviour: closer than its distance no place is on the other side of a bent rod's wall
//	anti-test of: TestABentTaperedRodIsTheBallsThatTouchItsWall
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.bent_taper_is_a_bound
//	ft:role=correctness
//	ft:inputs=generated
//	ft:constraints=deterministic
//	ft:objective=none
func TestABentTaperedRodNeverSaysFurtherThanItIs(t *testing.T) {
	t.Parallel()
	random := rand.New(rand.NewPCG(9, 10))
	place := func() maths.Vec {
		return maths.V(random.Float64()-0.5, random.Float64()-0.5, random.Float64()-0.5)
	}
	for name, rod := range taperedRods {
		solid, _ := rod.bent(t, 0.1)
		for range 20000 {
			at := place().Scale(3 * rod.long).Add(maths.V(0, rod.long/2, 0))
			far := solid.Distance(at)
			beside := at.Add(place().Unit().Scale(math.Abs(far) * random.Float64() * 0.999999))
			if other := solid.Distance(beside); (far > 0) != (other > 0) {
				t.Fatalf("%s: %v is %g away, and %v, which is closer to it, is %g", name, at, far,
					beside, other)
			}
		}
	}
}

// TestAPatternRunsAlongABentTaperedRodAsAlongAStraightOne
//
//	tests: ProfileSweep.Surface
//	behaviour: U runs from one cut of a bent tapered rod to the other, and its wall faces out
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.bent_taper_surface
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPatternRunsAlongABentTaperedRodAsAlongAStraightOne(t *testing.T) {
	t.Parallel()
	for name, rod := range taperedRods {
		solid, line := rod.bent(t, 0.01)
		for _, share := range []float64{0.02, 0.1, 0.25, 0.5, 0.75, 0.9, 0.98} {
			for turn := range 5 {
				on, _ := wallAt(t, solid, line, share, float64(turn)*math.Pi*2/5)
				got := solid.Surface(on)
				if math.Abs(got.U-share) > 0.01 || got.Feature != FeatureOuter {
					t.Errorf("%s: %g along is U %g of %q", name, share, got.U, got.Feature)
				}
				if steepest := outwards(solid, on); !got.Normal.Near(steepest, 1e-5) {
					t.Errorf("%s: %g along faces %v, not %v", name, share, got.Normal, steepest)
				}
			}
		}
	}
}

// TestTheCutsOfABentTaperedRodAreNotItsWall
//
//	tests: ProfileSweep.Surface
//	behaviour: a place on either cut is that end's, faces straight out, and takes none of the wall
//	anti-test of: TestAPatternRunsAlongABentTaperedRodAsAlongAStraightOne
//	added: 2026-12-28
//
//	ft:id=warp.sweeps.bent_taper_caps
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheCutsOfABentTaperedRodAreNotItsWall(t *testing.T) {
	t.Parallel()
	for name, rod := range taperedRods {
		solid, line := rod.bent(t, 0.1)
		for share, cut := range map[float64]Feature{0: FeatureStartCap, 1: FeatureEndCap} {
			frame := line.frameAtParam(share)
			faces := frame.Axes.Z.Scale(2*share - 1)
			for _, out := range []float64{0, 0.3, 0.6, 0.9, 0.98} {
				on := frame.Origin.Add(frame.Axes.X.Scale(out * rod.radius(share)))
				if got := solid.Surface(on); got.Feature != cut || !got.Normal.Near(faces, 1e-9) {
					t.Errorf("%s: %g of the way out on the %s is %q facing %v", name, out, cut,
						got.Feature, got.Normal)
				}
			}
		}
	}
}

// outwards is the way in which solid's distance grows fastest at a place.
func outwards(solid Solid, at maths.Vec) maths.Vec {
	const step = 1e-6
	along := func(axis maths.Vec) float64 {
		return solid.Distance(at.Add(axis.Scale(step))) - solid.Distance(at.Sub(axis.Scale(step)))
	}
	return maths.V(along(maths.XAxis), along(maths.YAxis), along(maths.ZAxis)).Unit()
}
