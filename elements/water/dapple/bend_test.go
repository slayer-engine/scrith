package dapple

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"pgregory.net/rapid"
)

// tester is a test, or one draw of a test that draws its own cases.
type tester interface {
	Helper()
	Errorf(format string, values ...any)
}

// suns are some places for a sun to stand, over no axis of the water's.
var suns = []Sun{slanting(0.3, 0.9, 0.1), slanting(-0.2, 0.5, -0.4),
	slanting(0.6, 0.5, -0.7)}

// anySun draws a sun that stands at least so high, before it is made one long.
func anySun(t *rapid.T, least float64) Sun {
	aside := rapid.Float64Range(-1, 1)
	return slanting(aside.Draw(t, "the sun, ahead"),
		rapid.Float64Range(least, 1).Draw(t, "the sun, up"),
		aside.Draw(t, "the sun, to starboard"))
}

// keepsTheLaws fails the test where what leaves water that climbs so is not what
// Snell, Fresnel and a mirror have leave it. The way out of the water is found by
// two ways that lie in it.
func keepsTheLaws(t tester, bend bend, climbs [2]float64) {
	t.Helper()
	out := maths.V(0, climbs[1], 1).Cross(maths.V(1, climbs[0], 0))
	much, out := out.Len(), out.Unit()
	beam, faces := bend.off(climbs[0], climbs[1]), bend.toward.Dot(out)
	slower, share, goes := 1.0, maths.Fresnel(faces, bend.index),
		beam.way.Dot(out)
	if !bend.thrown {
		slower, share, goes = bend.index, 1-share, -goes
	}
	near(t, "what leaves it", beam.light, faces*much*share, 1e-12)
	along := func(way maths.Vec) maths.Vec {
		return way.Sub(out.Scale(way.Dot(out)))
	}
	if !along(beam.way).Scale(slower).Near(along(bend.toward).Neg(), 1e-12) ||
		!(math.Abs(beam.way.Len()-1) <= 1e-12 && goes > 0) {
		t.Errorf("off water that climbs %v light of %v goes %v", climbs,
			bend.toward, beam.way)
	}
}

// changesAsItClimbs fails the test where the way light goes off water that
// climbs so does not change as a little more climb, and a little less, change it.
func changesAsItClimbs(t tester, bend bend, climbs [2]float64) {
	t.Helper()
	const little = 1e-5
	beam := bend.off(climbs[0], climbs[1])
	for which, changes := range []maths.Vec{beam.byAhead, beam.byAcross} {
		more, less := climbs, climbs
		more[which], less[which] = more[which]+little, less[which]-little
		got := bend.off(more[0], more[1]).way.Sub(
			bend.off(less[0], less[1]).way).Scale(half / little)
		if !got.Near(changes, 1e-7) {
			t.Errorf("off water that climbs %v light of %v changes %v, not %v",
				climbs, bend.toward, got, changes)
		}
	}
}

// TestLightOffWaterThatLeansKeepsTheLaws
//
//	tests: bend.off, turned
//	behaviour: refraction, Fresnel weights and directional changes follow the local slope
//	anti-test of: TestWaterSendsNoLightOfASunThatHasSet
//	added: 2026-12-24
func TestLightOffWaterThatLeansKeepsTheLaws(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		climb := rapid.Float64Range(-1, 1)
		climbs := [2]float64{climb.Draw(t, "climbs, ahead"),
			climb.Draw(t, "climbs, to starboard")}
		bend := turned(anySun(t, 0.05), rapid.Float64Range(1.1, 2.4).
			Draw(t, "index"), rapid.Bool().Draw(t, "thrown back"))
		if bend.toward.Dot(maths.V(-climbs[0], 1, -climbs[1])) < 0.02 {
			t.Skip("the water hardly faces the sun")
		}
		keepsTheLaws(t, bend, climbs)
		changesAsItClimbs(t, bend, climbs)
	})
}

// TestWaterSendsNoLightOfASunThatHasSet
//
//	tests: bend.off, Flat, Sheet.falls
//	behaviour: nor of one that stands on the horizon, though a steep wave faces it
//	anti-test of: TestLightOffWaterThatLeansKeepsTheLaws
//	added: 2026-12-24
func TestWaterSendsNoLightOfASunThatHasSet(t *testing.T) {
	// a quarter of a wave on from its crest the water faces ahead
	steep, facing := sheetOf(0.02, swell{high: 0.05, long: 1}), 0.25
	for _, up := range []float64{0, -0.01} {
		sun := slanting(1, up, 0)
		if turned(sun, water, false).off(-0.3, 0).light == 0 {
			t.Error("the wave does not face it")
		}
		for name, got := range map[string]Falls{"flat": Flat(sun, water),
			"steep":      steep.Under(maths.V(facing, -0.01, 0), sun, water),
			"over steep": steep.Over(maths.V(facing, 0.01, 0), sun, water)} {
			if got != (Falls{}) {
				t.Errorf("%g up it lights %s water: %+v", up, name, got)
			}
		}
		if got := turned(sun, water, true).off(0, 0); got != (beam{}) {
			t.Errorf("%g up flat water throws back %+v", up, got)
		}
	}
}

// TestTheSunsBreadthBlursItsLight
//
//	tests: turned, Numbers
//	behaviour: the sun disc produces the expected spread in reflected and refracted directions
//	anti-test of: TestASunThatIsAPointIsNotBlurred
//	added: 2026-12-24
func TestTheSunsBreadthBlursItsLight(t *testing.T) {
	const looks, wide = 100, 0.02
	for _, thrown := range []bool{false, true} {
		var varies, count float64
		for at := range looks * looks {
			ahead := (float64(at%looks)+half)/looks - half
			starboard := (float64(at/looks)+half)/looks - half
			if math.Hypot(ahead, starboard) > half {
				continue
			}
			way := turned(slanting(ahead*wide, 1, starboard*wide), water,
				thrown).off(0, 0).way
			varies += (way.X*way.X + way.Z*way.Z) * half
			count++
		}
		near(t, "how much its ways vary", turned(Sun{Toward: maths.Up,
			Size: wide}, water, thrown).blurs, varies/count, 0.01)
	}
}

// TestASunThatIsAPointIsNotBlurred
//
//	tests: turned, spread.at
//	behaviour: a point sun gives the strongest focus and wider suns progressively soften it
//	anti-test of: TestTheSunsBreadthBlursItsLight
//	added: 2026-12-24
func TestASunThatIsAPointIsNotBlurred(t *testing.T) {
	sheet, last := sheetOf(0.02, ripple), math.Inf(1)
	for _, wide := range []float64{0, disc, 5 * disc} {
		sun := Sun{Toward: maths.Up, Size: wide}
		if (turned(sun, water, false).blurs == 0) != (wide == 0) {
			t.Errorf("a sun %g wide is blurred or not", wide)
		}
		got := sheet.Under(maths.V(0, -focus(1-1/water), 0), sun, water).Share
		if !(got < last) {
			t.Errorf("a sun %g wide comes to %g, and a narrower to %g", wide,
				got, last)
		}
		last = got
	}
}

// parting are some ways that light parts along, none of them along another or
// across it.
var parting = []maths.Vec{maths.V(0.02, 0.01, 0), maths.V(-0.01, 0.005, 0.03),
	maths.V(0.004, -0.02, 0.01)}

// going are some ways for light to go, along each axis and between them.
var going = []maths.Vec{maths.XAxis, maths.ZAxis, maths.Up.Neg(),
	maths.V(0.8, -0.5, 0.33).Unit(), maths.V(0.2, -0.9, 0.4).Unit()}

// lying is light that goes a way and parts along each of parting, and besides
// every way by so much, as it is found on the plane across that way: all of it,
// and how it varies along two ways in the plane, square to each other, and
// between them. How it is told by those two ways should be is by their own dots.
func lying(way maths.Vec, more float64) (all float64, got, want [3]float64) {
	const looks, wide = 121, 0.3
	lies, one := across(way), way.Cross(maths.V(0.31, 0.2, -0.7)).Unit()
	other, each := way.Cross(one), 2*wide/looks
	for _, along := range parting {
		lies.takes(along)
		want[0] += along.Dot(one) * along.Dot(one)
		want[1] += along.Dot(one) * along.Dot(other)
		want[2] += along.Dot(other) * along.Dot(other)
	}
	want[0], want[2] = want[0]+more, want[2]+more
	for at := range looks * looks {
		on := (float64(at%looks)+half)*each - wide
		beside := (float64(at/looks)+half)*each - wide
		light := lies.at(one.Scale(on).Add(other.Scale(beside)), more) *
			each * each
		all += light
		got[0] += on * on * light
		got[1] += on * beside * light
		got[2] += beside * beside * light
	}
	return all, got, want
}

// TestLightPartsAsFarAsItIsTold
//
//	tests: across, spread.takes, spread.at
//	behaviour: the projected variance follows the specified spread along both axes and between them
//	anti-test of: TestNoneOfTheLightIsLostAsItParts
//	added: 2026-12-24
func TestLightPartsAsFarAsItIsTold(t *testing.T) {
	for _, way := range going {
		_, got, want := lying(way, 1e-4)
		for which := range got {
			if !(math.Abs(got[which]-want[which]) <= 1e-9) {
				t.Errorf("going %v it varies %v, not %v", way, got, want)
			}
		}
	}
}

// TestNoneOfTheLightIsLostAsItParts
//
//	tests: across, spread.at
//	behaviour: all of it lies on the plane, whichever way it goes, and it is the same however far on along its way
//	anti-test of: TestLightPartsAsFarAsItIsTold
//	added: 2026-12-24
func TestNoneOfTheLightIsLostAsItParts(t *testing.T) {
	for _, way := range going {
		all, _, _ := lying(way, 1e-4)
		near(t, "all of it", all, 1, 1e-9)
		lies := across(way)
		lies.takes(parting[0])
		lies.takes(parting[1])
		off := maths.V(0.01, 0.02, -0.015)
		near(t, "three metres on", lies.at(off.Add(way.Scale(3)), 0),
			lies.at(off, 0), 1e-9)
	}
}
