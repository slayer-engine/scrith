package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// ballAt is a ball's skin about a middle, so far round it.
func ballAt(middle maths.Vec, round float64) []wake.Face {
	const stations, spokes = 16, 24
	place := func(station, spoke int) maths.Vec {
		sin, cos := math.Sincos(math.Pi * float64(station) / stations)
		south, east := math.Sincos(2 * math.Pi * float64(spoke%spokes) /
			spokes)
		return middle.Add(maths.V(sin*east, cos, sin*south).Scale(round))
	}
	var faces []wake.Face
	for station := range stations {
		for spoke := range spokes {
			one, two := place(station, spoke), place(station+1, spoke)
			three, four := place(station+1, spoke+1), place(station, spoke+1)
			faces = append(faces, wake.Face{one, two, three},
				wake.Face{one, three, four})
		}
	}
	return faces
}

// turnedOver is some faces that go round the other way.
func turnedOver(faces []wake.Face) []wake.Face {
	made := make([]wake.Face, len(faces))
	for index, face := range faces {
		made[index] = wake.Face{face[0], face[2], face[1]}
	}
	return made
}

// TestAPatchGoesWithItsFaces
//
//	tests: hideOf, hide.posed, roomOf, lying.on, facing, sheet.climbs, Stance.middle
//	behaviour: sphere patches follow pose and local water independently of winding
//	anti-test of: TestASkinShutToNothingIsStillThere
//	added: 2026-12-24
func TestAPatchGoesWithItsFaces(t *testing.T) {
	const round = 0.5
	over := maths.V(30, 2, -40)
	slope := func(east, south float64) float64 { return 0.1*east - 0.05*south }
	for _, turned := range []func([]wake.Face) []wake.Face{turnedOver,
		func(faces []wake.Face) []wake.Face { return faces }} {
		skin := hideOf(turned(ballAt(maths.Vec{}, round)), 0.1)
		near(t, "half its thickness", skin.thick, round, 0.03)
		patches := skin.posed(turned(ballAt(over, round)), sheetOf(slope))
		var area float64
		var looks maths.Vec
		for _, each := range patches {
			off := each.at.Sub(over)
			if off.Unit().Dot(each.out) < 0.97 {
				t.Fatalf("a patch at %v faces %v", off, each.out)
			}
			near(t, "the slope to the east", each.east, 0.1, 1e-6)
			near(t, "the slope to the south", each.south, -0.05, 1e-6)
			near(t, "how far it is over", each.over,
				each.at.Y-slope(each.at.X, each.at.Z), 1e-6)
			area, looks = area+each.area, looks.Add(each.looks)
		}
		near(t, "its area", area, 4*math.Pi*round*round, 0.03)
		if looks.Len() > 1e-9 {
			t.Errorf("its ways out come to %v", looks)
		}
		if middle := (Stance{coarse: patches}).middle(); middle.
			Sub(over).Len() > 1e-6 {
			t.Errorf("its middle is at %v", middle)
		}
	}
}

// TestASkinShutToNothingIsStillThere
//
//	tests: hideOf, hide.posed
//	behaviour: collapsed faces yield finite patches and a flat sheet has zero thickness
//	anti-test of: TestAPatchGoesWithItsFaces
//	added: 2026-12-24
func TestASkinShutToNothingIsStillThere(t *testing.T) {
	skin := hideOf(append(ballAt(maths.Vec{}, 1), wake.Face{}), 0.2)
	place := maths.V(1, 2, 3)
	for _, each := range skin.posed(append(ballAt(place, 0), wake.Face{}),
		sheetOf(flat(0))) {
		if each.at.Sub(place).Len() > 1e-9 || each.over != each.at.Y ||
			each.area > 1e-6 || each.out != (maths.Vec{}) {
			t.Fatalf("a patch of it is %+v", each)
		}
	}
	sheet := []wake.Face{{{}, maths.V(1, 0, 0), maths.V(0, 0, 1)}}
	if thick := hideOf(sheet, 0.2).thick; thick != least {
		t.Errorf("a sheet is %v metres thick", thick)
	}
}

// gone is one patch that stood so far over the water at moments a tenth of a
// second apart.
func gone(over ...float64) seen {
	var made seen
	for moment, high := range over {
		made.when = append(made.when, float64(moment)/10)
		made.patches = append(made.patches, []standing{{over: high,
			patch: patch{at: maths.V(0, high, 0)}}})
	}
	return made
}

// TestAPatchKnowsHowLongItHasBeenOut
//
//	tests: seen.since, seen.goes, seen.last
//	behaviour: out of the water or in it, from the moment it went through, wherever between two looks that was
//	anti-test of: TestAPatchThatNeverWentThroughHasNoTimeToTell
//	added: 2026-12-24
func TestAPatchKnowsHowLongItHasBeenOut(t *testing.T) {
	for name, one := range map[string]struct {
		seen    seen
		seconds float64
		first   int
	}{
		"just out":     {gone(-3, -1, 3), 0.075, 2},
		"out a while":  {gone(5, -1, 1, 4, 2), 0.25, 2},
		"in again":     {gone(-1, 3, -1, -2), 0.125, 2},
		"at its brink": {gone(1, 0), 0, 1},
	} {
		seconds, first, known := one.seen.since(0)
		if !known || math.Abs(seconds-one.seconds) > 1e-12 ||
			first != one.first {
			t.Errorf("%s: %v seconds, from moment %d, known %t", name,
				seconds, first, known)
		}
	}
	if goes := gone(1, 4).goes(1, 0); goes.Sub(maths.V(0, 30, 0)).
		Len() > 1e-9 {
		t.Errorf("it goes at %v", goes)
	}
}

// TestAPatchThatNeverWentThroughHasNoTimeToTell
//
//	tests: seen.since
//	behaviour: one that was out at every look, or in at every one, says so
//	anti-test of: TestAPatchKnowsHowLongItHasBeenOut
//	added: 2026-12-24
func TestAPatchThatNeverWentThroughHasNoTimeToTell(t *testing.T) {
	for name, one := range map[string]seen{"out": gone(1, 2, 1),
		"in": gone(-1, -3, 0), "one look": gone(1)} {
		if seconds, first, known := one.since(0); known || seconds != 0 ||
			first != 0 {
			t.Errorf("%s: %v seconds, from moment %d, known %t", name,
				seconds, first, known)
		}
	}
}
