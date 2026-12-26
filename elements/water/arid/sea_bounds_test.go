package arid

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// racing is how fast a plain racer swings, in radians a second, and raced how
// fast it goes, in metres a second.
const racing, raced = 8.0, 40.0

// laid is some water at each of a body's looks.
func (bounding Bounding) laid(lay func(seconds float64) Swing) []Swing {
	lies := make([]Swing, len(bounding.Moments))
	for index, moment := range bounding.Moments {
		lies[index] = lay(moment)
	}
	return lies
}

// boundOver is how a body that swings so fast stands at a moment, over water
// that lies so under it at each.
func boundOver(seconds, swings float64,
	lay func(seconds float64) Swing) Swing {
	over := BoundingTo(seconds, swings, raced)
	lies := over.laid(lay)
	return lies[len(lies)-1].plus(over.Off(lies))
}

// rough is how a steep sea lies under a body that crosses it fast: waves half
// a metre high and less that come more than once a second, no two in step.
func rough(seconds float64) Swing {
	var lies Swing
	for _, each := range [][3]float64{{0.5, 7.1, 0}, {0.3, 11.3, 1},
		{0.35, 4.7, 2}, {0.12, 15.9, 3}} {
		sin, cos := math.Sincos(each[1]*seconds + each[2])
		lies.High += each[0] * sin
		lies.Trim += each[0] * each[1] / raced * cos
		lies.Heel += each[0] / 20 * sin
	}
	return lies
}

// near is whether two swings are no further apart than so much, in metres and
// in metres a metre.
func (one Swing) near(other Swing, apart float64) bool {
	off := one.less(other)
	return math.Abs(off.High) <= apart && math.Abs(off.Trim) <= apart &&
		math.Abs(off.Heel) <= apart
}

// TestALongSwellIsFollowed
//
//	tests: BoundingTo, Bounding.Off, Bounding.flown, Bounding.given
//	behaviour: the hull follows a ten-second swell within two centimetres and matches still water
//	anti-test of: TestASteepSeaThrowsABodyClear
//	added: 2026-12-24
func TestALongSwellIsFollowed(t *testing.T) {
	swell := func(seconds float64) Swing {
		sin, cos := math.Sincos(2 * math.Pi / 10 * seconds)
		return Swing{High: sin, Trim: 0.1 * cos, Heel: -0.05 * cos}
	}
	for at := -3.0; at < 10; at += 0.37 {
		if got := boundOver(at, racing, swell); !got.near(swell(at), 0.02) {
			t.Errorf("at %.2f it stands %+v on %+v", at, got, swell(at))
		}
	}
	slant := Swing{High: 0.4, Trim: 0.1, Heel: -0.2}
	if got := boundOver(5, racing, func(float64) Swing {
		return slant
	}); !got.near(slant, 1e-12) {
		t.Errorf("on water that lies %+v it stands %+v", slant, got)
	}
}

// TestASteepSeaThrowsABodyClear
//
//	tests: BoundingTo, Bounding.Off, Bounding.flown, Bounding.given
//	behaviour: over a steep sea it is clear of the water a good part of the time, and never driven deep into it
//	anti-test of: TestALongSwellIsFollowed
//	added: 2026-12-24
func TestASteepSeaThrowsABodyClear(t *testing.T) {
	const frames = 480
	// how far its own weight presses it into the water, and how far the sea's
	// crests stand over its troughs
	const pressed, high = gravity / (racing * racing), 2.54
	var clear int
	for frame := range frames {
		at := float64(frame) / lookRate
		stands := boundOver(at, racing, rough)
		over := stands.High - rough(at).High
		if over > pressed {
			clear++
		}
		if over < -3*pressed-1e-9 || over > 1.5*high ||
			math.Abs(stands.Trim) > 0.35 {
			t.Errorf("at %.2f it stands %+v, %.2f over the water", at, stands,
				over)
		}
	}
	if clear < frames/5 || clear > frames*4/5 {
		t.Errorf("it is clear of the water in %d frames of %d", clear, frames)
	}
}

// TestAFlyingBodyFallsAsAStoneDoes
//
//	tests: Bounding.flown
//	behaviour: airborne motion follows gravity and tends to pitch the bow up
//	anti-test of: TestASoftBodyCutsThroughTheChop
//	added: 2026-12-24
func TestAFlyingBodyFallsAsAStoneDoes(t *testing.T) {
	over := BoundingTo(7, racing, raced)
	water := over.laid(rough)
	flown := over.flown(water)
	var touches, falls int
	for look := 2; look < len(flown); look++ {
		now, last := flown[look], flown[look-1]
		if now.High < water[look].High {
			t.Errorf("at look %d it is under the water", look)
		}
		if now == water[look] {
			touches++
		}
		off := now.High - water[look].High
		if off < gravity/(racing*racing) || last.High == water[look-1].High {
			continue
		}
		falls++
		climbs := (now.High - last.High) * lookRate
		before := (last.High - flown[look-2].High) * lookRate
		if math.Abs(climbs-before+gravity/lookRate) > 1e-6 {
			t.Errorf("at look %d it goes from %.3f to %.3f a second", look,
				before, climbs)
		}
		want := math.Max(climbs, climbs/3) / raced
		if math.Abs(now.Trim-want) > 1e-9 || now.Heel != 0 {
			t.Errorf("at look %d it leans %+v, and climbs %.3f", look, now,
				climbs)
		}
	}
	if touches < 5 || falls < 5 {
		t.Errorf("it touches the water at %d looks, and falls at %d", touches,
			falls)
	}
}

// TestASoftBodyCutsThroughTheChop
//
//	tests: Bounding.Off, Bounding.flown, Bounding.given
//	behaviour: one that swings slowly, as on foils, keeps level to two fingers where chop of a foot goes by
//	anti-test of: TestAFlyingBodyFallsAsAStoneDoes
//	added: 2026-12-24
func TestASoftBodyCutsThroughTheChop(t *testing.T) {
	chop := func(seconds float64) Swing {
		sin, cos := math.Sincos(12 * seconds)
		return Swing{High: 0.3 * sin, Trim: 0.1 * cos}
	}
	for at := 0.0; at < 2; at += 0.13 {
		if got := boundOver(at, 2, chop); !got.near(Swing{}, 0.04) {
			t.Errorf("at %.2f it stands %+v", at, got)
		}
	}
}

// TestABodyIsToldHowMuchItFlew
//
//	tests: Bounding.Clear
//	behaviour: the reported flight time agrees with three seconds of individual samples within a tenth
//	anti-test of: TestABodyThatLiesOnTheWaterNeverFlew
//	added: 2026-12-24
func TestABodyIsToldHowMuchItFlew(t *testing.T) {
	const draught = gravity / (racing * racing)
	for _, seconds := range []float64{3, 8, 13} {
		over := BoundingTo(seconds, racing, raced)
		got := over.Clear(over.laid(rough), draught)
		var flew, looks float64
		for at := seconds; at > seconds-3; at -= 1.0 / lookRate {
			looks++
			if boundOver(at, racing, rough).High-rough(at).High > draught {
				flew++
			}
		}
		if want := flew / looks; math.Abs(got-want) > 0.1 || want < 0.1 {
			t.Errorf("up to %g it flew for %.2f of it, and by itself %.2f",
				seconds, got, want)
		}
	}
}

// TestABodyThatLiesOnTheWaterNeverFlew
//
//	tests: Bounding.Clear
//	behaviour: the hull stays afloat on long swells and when its draught exceeds the waves
//	anti-test of: TestABodyIsToldHowMuchItFlew
//	added: 2026-12-24
func TestABodyThatLiesOnTheWaterNeverFlew(t *testing.T) {
	over := BoundingTo(9, racing, raced)
	swell := over.laid(func(seconds float64) Swing {
		return Swing{High: math.Sin(2 * math.Pi / 10 * seconds)}
	})
	if got := over.Clear(swell, gravity/(racing*racing)); got != 0 {
		t.Errorf("on a swell it flew for %.2f of it", got)
	}
	if got := over.Clear(over.laid(rough), 5); got != 0 {
		t.Errorf("five metres deep it flew for %.2f of it", got)
	}
}

// TestHowABodyBeganIsForgotten
//
//	tests: BoundingTo, Bounding.Off, Bounding.flown
//	behaviour: with the water a metre higher at its first looks it stands the same to a hair, quick or slow
//	anti-test of: TestABodyGoesOnFromLookToLook
//	added: 2026-12-24
func TestHowABodyBeganIsForgotten(t *testing.T) {
	for _, swings := range []float64{2, racing} {
		for at := range 20 {
			over := BoundingTo(float64(at)*0.7, swings, raced)
			lies := over.laid(rough)
			want := over.Off(lies)
			for look := range 3 {
				lies[look].High++
			}
			if got := over.Off(lies); !got.near(want, 0.003) {
				t.Errorf("swinging by %g it is %+v off the water, not %+v",
					swings, got, want)
			}
		}
	}
}

// TestABodyGoesOnFromLookToLook
//
//	tests: BoundingTo, Bounding.Off
//	behaviour: over a look, or between two, it goes in two milliseconds no further than it can
//	anti-test of: TestHowABodyBeganIsForgotten
//	added: 2026-12-24
func TestABodyGoesOnFromLookToLook(t *testing.T) {
	const around = 0.001
	for half := range 200 {
		at := float64(half) / (2 * lookRate)
		one, other := boundOver(at-around, racing, rough),
			boundOver(at+around, racing, rough)
		if !one.near(other, 0.03) {
			t.Errorf("at %.3f it goes from %+v to %+v", at, one, other)
		}
	}
}

// TestFramesOfAFilmShareTheirLooks
//
//	tests: BoundingTo
//	behaviour: a frame on a look, or off it by the clock's nanosecond, is that look, the one after the last frame's
//	anti-test of: TestAMomentBetweenLooksIsLookedAtItself
//	added: 2026-12-24
func TestFramesOfAFilmShareTheirLooks(t *testing.T) {
	for _, look := range []int{-49, 0, 7, 95, 97, 1201} {
		want := float64(look) / lookRate
		for _, at := range []float64{want, want - 1e-9, want + 1e-9} {
			over := BoundingTo(at, racing, raced).Moments
			if over[len(over)-1] != want ||
				over[len(over)-2] != float64(look-1)/lookRate {
				t.Errorf("a frame at %v is looked at at %v", at,
					over[len(over)-2:])
			}
		}
	}
}

// TestAMomentBetweenLooksIsLookedAtItself
//
//	tests: BoundingTo
//	behaviour: between two looks the last is the moment, after some seconds of them, and more for a slower body
//	anti-test of: TestFramesOfAFilmShareTheirLooks
//	added: 2026-12-24
func TestAMomentBetweenLooksIsLookedAtItself(t *testing.T) {
	for _, at := range []float64{4.01, -1.3, 7.99} {
		for swings, back := range map[float64]float64{racing: 6.71,
			2: 14.83} {
			over := BoundingTo(at, swings, raced).Moments
			if over[len(over)-1] != at ||
				math.Abs(at-over[0]-back) > 0.1 {
				t.Errorf("up to %v it is looked at from %v to %v", at,
					over[0], over[len(over)-1])
			}
			for index, moment := range over[1:] {
				if apart := moment - over[index]; !(apart > hair) ||
					apart > 1.0/lookRate+hair {
					t.Errorf("up to %v two looks are %v apart", at, apart)
				}
			}
		}
	}
}

// TestASwingTakesABodyOffTheWater
//
//	tests: Past.Lies, Past.Ridden, ridden, liesUnder
//	behaviour: reversing the water tilt restores the pose and lifting it raises the body equally
//	anti-test of: TestWhatFloatsByNothingIsNotSwung
//	added: 2026-12-24
func TestASwingTakesABodyOffTheWater(t *testing.T) {
	_, past, going := moment(t, false, 1)
	lies := past.Lies(going)
	if math.Abs(lies.High)+math.Abs(lies.Trim) < 0.005 {
		t.Fatalf("the water lies %+v under it", lies)
	}
	level := past.Ridden(going, Swing{}.less(lies)).Pose
	for _, place := range []maths.Vec{{}, maths.V(3, 0.8, -1)} {
		if got := level.Out(place); !got.Near(place, 1e-9) {
			t.Errorf("swung level its %v is at %v", place, got)
		}
	}
	lain := past.Ridden(going, Swing{}).Pose.Out(maths.Vec{})
	up := past.Ridden(going, Swing{High: 1}).Pose.Out(maths.Vec{})
	if !up.Near(lain.Add(maths.Up), 1e-9) {
		t.Errorf("swung up a metre it goes from %v to %v", lain, up)
	}
}

// TestWhatFloatsByNothingIsNotSwung
//
//	tests: Past.Lies, liesUnder, ridden
//	behaviour: under a body with nothing on the water, or no berth, it lies level, and a swing leaves it alone
//	anti-test of: TestASwingTakesABodyOffTheWater
//	added: 2026-12-24
func TestWhatFloatsByNothingIsNotSwung(t *testing.T) {
	_, past, _ := moment(t, false, 1)
	dry := barge(t, 4, 1, -5, 6)
	for name, each := range map[string]Passage{"dry": dry,
		"with no berth": {Raised: dry.Raised}} {
		if lies := past.Lies(each); lies != (Swing{}) {
			t.Errorf("under a body %s the water lies %+v", name, lies)
		}
		if got := past.Ridden(each, Swing{High: 1}); got.Pose != each.Pose {
			t.Errorf("a body %s is swung to %v", name, got.Pose)
		}
	}
}
