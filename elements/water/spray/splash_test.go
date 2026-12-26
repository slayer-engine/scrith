package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// round is how far a test's ball reaches from its middle, in metres.
const round = 0.25

// filmed is what a test's ball does whose middle stands so high at each time:
// its splash, how it stands at a time, and what it did in each while up to
// then, on flat water.
func filmed(t *testing.T, high func(seconds float64) float64,
	until float64) (*Splash, Stance, []Stirred) {
	t.Helper()
	const rate = 24
	splash, err := NewSplash(ballAt(maths.Vec{}, round), wake.Seawater(0))
	if err != nil {
		t.Fatal(err)
	}
	back := int(math.Ceil(splash.Back()*rate)) + 1
	whiles := int(math.Ceil(splash.Follows() * rate))
	stances := make([]Stance, back+whiles+1)
	inParallel(len(stances), func(index int) {
		at := until - float64(len(stances)-1-index)/rate
		stances[index] = splash.Stance(at,
			ballAt(maths.V(0, high(at), 0), round), flat(0))
	})
	did := make([]Stirred, whiles)
	inParallel(whiles, func(index int) {
		did[index] = splash.Stirs(stances[index+1 : index+back+2])
	})
	return splash, stances[len(stances)-1], did
}

// falling is a ball let fall from two metres and a half up, that touches the
// water at nought at seven metres a second and is stopped by it.
func falling(seconds float64) float64 {
	const enters, stops, falls = 7.0, 1.6, 0.4
	if seconds > 0 {
		return round - stops*(1-math.Exp(-seconds*enters/stops))
	}
	// it hangs there until it is let go of
	seconds = math.Max(seconds, -falls)
	return round - enters*seconds - gravity/2*seconds*seconds
}

// aloftOf is how much area of drops some whiles sent up that keep the rule, and
// how fast the highest of them go up.
func aloftOf(did []Stirred, keep func(Jet) bool) (faces, up float64) {
	for _, each := range did {
		for _, one := range each.Jets {
			if keep(one) {
				faces, up = faces+one.faces, math.Max(up, one.way.Y)
			}
		}
	}
	return faces, up
}

// every keeps all jets there are.
func every(Jet) bool { return true }

// column keeps what stands up where a hole has shut: no skin pushes that.
func column(one Jet) bool {
	return one.air.draws == rooted && one.pushes == maths.Vec{}
}

// TestABallLetFallMakesACrownAHoleAndAColumn
//
//	tests: NewSplash, Splash.Stance, Splash.Stirs, Splash.Stands, Splash.throws, Splash.crowned, Splash.presses, Splash.hole, Splash.shuts, Splash.spurts, laid, Jet.spans
//	behaviour: entry raises a bounded crown and the trailing cavity closes into a column
//	anti-test of: TestABallLoweredInMakesNoSplash
//	added: 2026-12-24
func TestABallLetFallMakesACrownAHoleAndAColumn(t *testing.T) {
	splash, now, did := filmed(t, falling, 0.25)
	faces, up := aloftOf(did, every)
	if most := math.Sqrt(2 * gravity * crowns * round); faces < 0.3 ||
		up < 0.7*most || up > 1.05*most {
		t.Errorf("%.2f square metres of drops go up, at %.2f metres a "+
			"second at the most, of %.2f", faces, up, most)
	}
	if deep := splash.Stands(now, did).At(0, 0).Height; deep > -0.1 {
		t.Errorf("over the ball the water stands at %.3f", deep)
	}
	splash, now, did = filmed(t, falling, 0.75)
	if faces, up = aloftOf(did, column); faces == 0 || up < 2 || up > 6 {
		t.Errorf("a column of %.3f square metres stands up at %.2f metres "+
			"a second", faces, up)
	}
	if high := splash.Stands(now, did).At(0, 0).Height; high < 0.05 {
		t.Errorf("where the hole shut the water stands at %.3f", high)
	}
}

// TestABallLoweredInMakesNoSplash
//
//	tests: Splash.throws, Splash.hole, Splash.presses, Splash.spurts, Splash.Stands, Splash.washed
//	behaviour: slow entry displaces water without spray, foam or a cavity
//	anti-test of: TestABallLetFallMakesACrownAHoleAndAColumn
//	added: 2026-12-24
func TestABallLoweredInMakesNoSplash(t *testing.T) {
	const slowly = 0.15
	splash, now, did := filmed(t, func(seconds float64) float64 {
		return round - slowly*seconds
	}, 3.6)
	if faces, _ := aloftOf(did, every); faces > 0 {
		t.Errorf("%.4f square metres of drops go up", faces)
	}
	raised := splash.Stands(now, did)
	if raised == nil || raised.Flat() || raised.Reach() > 0.02 {
		t.Fatalf("the water about it is %+v", raised)
	}
	if white := whitened(did); len(white) > 0 {
		t.Errorf("%d spots of it are white", len(white))
	}
}

// whitened is all the foam that was made in some whiles.
func whitened(did []Stirred) (white []wake.Spot) {
	for _, each := range did {
		white = append(white, each.Foam...)
	}
	return white
}

// TestFoamStaysWhereABodySplashed
//
//	tests: Splash.Lather, Splash.Lathers, Splash.Stirs, froth
//	behaviour: a ball that goes on east after it fell in leaves its foam where that was, for longer than its rings
//	anti-test of: TestABodyThatStaysUnderLeavesNoFoam
//	added: 2026-12-24
func TestFoamStaysWhereABodySplashed(t *testing.T) {
	splash, _, did := filmed(t, falling, 0.75)
	if splash.Lathers() <= splash.Follows() {
		t.Errorf("foam is followed for %v seconds, and rings for %v",
			splash.Lathers(), splash.Follows())
	}
	covers := func(when float64) (white, off float64) {
		for _, each := range splash.Lather(when, whitened(did)) {
			box := each.Bounds()
			off = math.Max(off, math.Max(-box.Min.X, box.Max.X))
			white += each.Whitens()
		}
		return white, off
	}
	soon, off := covers(0.8)
	if soon < 1 || off > 3 {
		t.Errorf("%.2f square metres are white, no further off than %.2f",
			soon, off)
	}
	later, _ := covers(6)
	gone, _ := covers(0.8 + splash.Lathers())
	if later == 0 || later >= soon || gone > 0 {
		t.Errorf("%.2f of %.2f square metres are left later, and then %.2f",
			later, soon, gone)
	}
}

// TestABodyThatStaysUnderLeavesNoFoam
//
//	tests: Splash.Lather, Splash.washed
//	behaviour: one that goes up and down a metre under the water whitens none of it
//	anti-test of: TestFoamStaysWhereABodySplashed
//	added: 2026-12-24
func TestABodyThatStaysUnderLeavesNoFoam(t *testing.T) {
	splash, now, did := filmed(t, func(seconds float64) float64 {
		return -1 - round + 0.5*math.Sin(6*seconds)
	}, 1)
	if white := splash.Lather(now.When, whitened(did)); len(white) > 0 {
		t.Errorf("there is foam in %d windows", len(white))
	}
}

// comingUp is a ball that comes up out of the water at three metres a second,
// with its top through it at nought, and stays two metres up.
func comingUp(seconds float64) float64 {
	return math.Min(3*seconds-round, 2)
}

// TestASkinThatComesOutDragsWaterUpAndDrips
//
//	tests: Splash.drags, Splash.strings, gathering, level, froth, Splash.Stirs, Splash.Back
//	behaviour: a rising skin sheds slower water, thinning strands and delayed foam
//	anti-test of: TestASkinThatStaysInOrOutLetsGoOfNothing
//	added: 2026-12-24
func TestASkinThatComesOutDragsWaterUpAndDrips(t *testing.T) {
	_, _, did := filmed(t, comingUp, 2)
	var early, late float64
	for _, each := range did {
		for _, one := range each.Jets {
			switch {
			case len(one.air.breaks()) > 1:
				if each.Began > 0.2 || one.from.Y > 0.05 ||
					one.from.Y < -0.05 || one.way.Y > 0.7*3 {
					t.Fatalf("at %.2f seconds it drags up %+v", each.Began,
						one)
				}
			case each.Ended < 0.4:
				early += one.faces
			default:
				late += one.faces
			}
		}
		if each.Began > 0.2+drips+0.1 && len(each.Jets) > 0 {
			t.Fatalf("it still drips at %.2f seconds", each.Began)
		}
	}
	if early < 1.5*late || late == 0 {
		t.Errorf("its strings have %.4f square metres and then %.4f", early,
			late)
	}
	soon, later := 0, 0
	for _, each := range did {
		for _, spot := range each.Foam {
			if spot.When == each.Ended {
				soon++
			} else if spot.When > each.Ended {
				later++
			}
		}
	}
	if soon == 0 || later == 0 {
		t.Errorf("%d spots of foam are there at once and %d later", soon,
			later)
	}
}

// TestASkinThatStaysInOrOutLetsGoOfNothing
//
//	tests: Splash.drags, Splash.strings, Splash.Stands, Splash.presses
//	behaviour: a ball that hangs over the water never touches it, and one that hangs under it leaves it flat
//	anti-test of: TestASkinThatComesOutDragsWaterUpAndDrips
//	added: 2026-12-24
func TestASkinThatStaysInOrOutLetsGoOfNothing(t *testing.T) {
	for _, high := range []float64{2, -2} {
		splash, now, did := filmed(t, func(float64) float64 { return high },
			0)
		if faces, _ := aloftOf(did, every); faces > 0 {
			t.Errorf("%v metres up it lets go of %.3f square metres", high,
				faces)
		}
		raised := splash.Stands(now, did)
		if (raised == nil) != (high > 0) || raised != nil &&
			raised.Reach() > 0 {
			t.Errorf("%v metres up the water about it is %+v", high, raised)
		}
	}
}

// TestASplashIsOfAnyClosedSkin
//
//	tests: NewSplash, Splash.Back, Splash.tears, Splash.Follows, Splash.Apart
//	behaviour: larger skins need fewer samples and leave longer cavities with bounded spray width
//	anti-test of: TestABodyOfNoSizeMakesNoSplash
//	added: 2026-12-24
func TestASplashIsOfAnyClosedSkin(t *testing.T) {
	var backs, tears, aparts []float64
	for _, wide := range []float64{0.03, 1, 40} {
		splash, err := NewSplash(ballAt(maths.Vec{}, wide), wake.Seawater(0))
		if err != nil {
			t.Fatal(err)
		}
		if splash.fine.grain < leastGrain || splash.Follows() < Lives {
			t.Errorf("%v metres round it is of patches %v across, followed "+
				"for %v seconds", wide, splash.fine.grain, splash.Follows())
		}
		backs = append(backs, splash.Back())
		tears = append(tears, splash.tears().fine)
		aparts = append(aparts, splash.Apart())
	}
	if aparts[0] < 1.0/24 || aparts[2] < 4*aparts[0] {
		t.Errorf("they are looked at every %v seconds", aparts)
	}
	if backs[0] != drips || backs[1] != drips || backs[2] < 2*drips {
		t.Errorf("their stances are looked at for %v seconds", backs)
	}
	for index, want := range []float64{0.2, 0.2, 1} {
		near(t, "how large its tears are", tears[index], want, 1e-9)
	}
}

// TestABodyOfNoSizeMakesNoSplash
//
//	tests: NewSplash
//	behaviour: no faces, or faces all at one place, are refused
//	anti-test of: TestASplashIsOfAnyClosedSkin
//	added: 2026-12-24
func TestABodyOfNoSizeMakesNoSplash(t *testing.T) {
	for _, faces := range [][]wake.Face{nil,
		ballAt(maths.V(1, 2, 3), 0)} {
		if _, err := NewSplash(faces, wake.Seawater(0)); err == nil {
			t.Errorf("a body of %d faces of no size makes one", len(faces))
		}
	}
}

// TestASplashesDropsAreInItsCloud
//
//	tests: Splash.Cloud
//	behaviour: laid as finely as its skin is patched, with those left out that are where the body is said to be
//	anti-test of: TestAVeryFastBodysCloudIsCoarser
//	added: 2026-12-24
func TestASplashesDropsAreInItsCloud(t *testing.T) {
	splash, _, did := filmed(t, falling, 0.2)
	above := Round{Now: 0.2, Stands: flat(0), Amount: 1}
	cloud := splash.Cloud(did, above)
	if cloud.step != finer*splash.fine.grain || cloud.Faces() < 0.3 {
		t.Errorf("its cells are %v metres long and hold %.3f square metres",
			cloud.step, cloud.Faces())
	}
	above.Holds = func(maths.Vec) bool { return true }
	if inside := splash.Cloud(did, above).Faces(); inside > 0 {
		t.Errorf("%.3f square metres of drops are in the body", inside)
	}
}

// TestAVeryFastBodysCloudIsCoarser
//
//	tests: Splash.Cloud
//	behaviour: one that is sixty metres on by the time its drops are down has cells twice as long
//	anti-test of: TestASplashesDropsAreInItsCloud
//	added: 2026-12-24
func TestAVeryFastBodysCloudIsCoarser(t *testing.T) {
	splash, _, did := filmed(t, falling, 0.2)
	did[len(did)-1].fastest = 32
	cloud := splash.Cloud(did, Round{Now: 0.2, Stands: flat(0), Amount: 1})
	if cloud.step != 2*finer*splash.fine.grain {
		t.Errorf("its cells are %v metres long", cloud.step)
	}
}

// widths is how wide the flecks are of a jet let go of half a second ago, the
// broadest of them, by a body that went on at six metres a second.
func widths(one Jet) float64 {
	const seconds = 0.5
	above := open()
	above.Now = seconds
	var most float64
	for _, each := range (While{Jets: []Jet{one}, Ended: 1.0 / 24}).
		flecks(above, 0.01) {
		most = math.Max(most, each.wide)
	}
	return most
}

// TestWaterThatRunsOffABodyStaysInStrings
//
//	tests: thread.strays, airs.breaks, While.flecks, flight.fleck
//	behaviour: let go of at six metres a second it goes on beside the body, no wider than a finger
//	anti-test of: TestWaterThrownThroughTheAirSpreads
//	added: 2026-12-24
func TestWaterThatRunsOffABodyStaysInStrings(t *testing.T) {
	goes := maths.V(6, 0, 0)
	one := Jet{carries: goes, way: goes.Add(maths.V(0, -seeps, 0)),
		air: running, faces: 1}
	if wide := widths(one); wide == 0 || wide > 0.02 {
		t.Errorf("its strings are %.3f metres wide", wide)
	}
}

// TestWaterThrownThroughTheAirSpreads
//
//	tests: thread.strays, airs.breaks, flight.fleck
//	behaviour: a sheet with its mist thrown as fast by itself is some hands wide by then
//	anti-test of: TestWaterThatRunsOffABodyStaysInStrings
//	added: 2026-12-24
func TestWaterThrownThroughTheAirSpreads(t *testing.T) {
	one := Jet{way: maths.V(6, 0, 0), air: thin, faces: 1}
	one.air.drops = sizes[:]
	if wide := widths(one); wide < 0.1 {
		t.Errorf("its widest drops are %.3f metres across", wide)
	}
}
