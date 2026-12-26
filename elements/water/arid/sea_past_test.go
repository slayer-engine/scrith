package arid

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/maths"
)

// moment is the wind sea at nought with a barge under way on it, over a coast
// where one is wanted, both whole and as it stood at some seconds.
func moment(t *testing.T, over bool, seconds float64) (*Sea, *Past,
	Passage) {
	t.Helper()
	sea := fixtureSea(t)
	if over {
		sea, _ = ashore(t, sea, shaped(60, 60, 4, planeHeight))
	}
	glance, err := oceantex.NewGlance(windSea, 7)
	if err != nil {
		t.Fatal(err)
	}
	going := barge(t, 6, 2, 0.5, 0.8)
	going.Raised = plank(t)
	going.East, going.South, going.Heading = 21, -8, 1.1
	past, err := sea.Once(glance.At(seconds)).Crossed(going)
	if err != nil {
		t.Fatal(err)
	}
	return crossedBy(t, sea, going), past, going
}

// astray is how far a sea at another time stands from a whole one, as a share
// of how high that stands: root mean squares over some places.
func astray(sea *Sea, past *Past) float64 {
	var apart, high float64
	for index := range 900 {
		east := 40 * (float64(index%30)/30 - 0.1)
		south := 30 * (float64(index/30)/30 - 0.6)
		want := sea.height(east, south)
		apart += math.Pow(past.Height(east, south)-want, 2)
		high += want * want
	}
	return math.Sqrt(apart / high)
}

// TestASeaOnceStandsAsTheWholeSeaDid
//
//	tests: Sea.Once, Past.Crossed, Past.Height, Past.Ridden, raisedBy, ridden, Passage.Body
//	behaviour: at the same time it is near as high as the whole sea, coast, bodies and all, and carries one so
//	anti-test of: TestASeaAtAnotherTimeIsAnotherSea
//	added: 2026-12-24
func TestASeaOnceStandsAsTheWholeSeaDid(t *testing.T) {
	for _, over := range []bool{false, true} {
		sea, past, going := moment(t, over, 0)
		// the shortest waves are left out, and the rest read more coarsely
		if apart := astray(sea, past); !(apart < 0.06) {
			t.Errorf("over a coast %t: it is off by %.3g of the sea's "+
				"height", over, apart)
		}
		want, got := sea.Ridden(going, Swing{}), past.Ridden(going, Swing{})
		place := maths.V(3, 0.8, -1)
		if off := got.Body().Out(place).Sub(want.Body().
			Out(place)).Len(); off > 0.05 {
			t.Errorf("over a coast %t: a body rides %.3f metres off", over,
				off)
		}
		if lies := want.Level().Out(want.Pose.Out(place)); lies.Sub(
			want.Body().Out(place)).Len() > 1e-9 {
			t.Errorf("a body's frame has its corner at %v, not %v",
				want.Body().Out(place), lies)
		}
	}
}

// lookedDown is what a look straight down on a sea with a barge on it meets at
// some places, over a coast where one is wanted: how high the sea says it
// stands there, how high the look has it, and the sea.
func lookedDown(t *testing.T, over bool,
	take func(place maths.Vec, met float64, sea *Sea)) {
	t.Helper()
	const above, places = 10.0, 100
	sea, _, _ := moment(t, over, 0)
	looks := 0
	for index := range places {
		east := 40 * (float64(index%10)/10 - 0.1)
		south := 30 * (float64(index/10)/10 - 0.6)
		place := maths.V(east, sea.Height(east, south), south)
		along, met := sea.Hit(maths.Ray{At: maths.V(east, above, south),
			Dir: maths.V(0, -1, 0)}, 0, 2*above)
		if met {
			looks++
			take(place, above-along, sea)
		}
	}
	// some look down on the barge or on dry land
	if looks < places/2 {
		t.Errorf("over a coast %t: only %d looks meet water", over, looks)
	}
}

// TestASeaSaysHowHighItIsDrawn
//
//	tests: Sea.Height
//	behaviour: over a coast or none, with a body's waves on it, a look straight down meets it that high
//	anti-test of: TestWhatIsLowerThanASeaIsInIt
//	added: 2026-12-24
func TestASeaSaysHowHighItIsDrawn(t *testing.T) {
	for _, over := range []bool{false, true} {
		lookedDown(t, over, func(place maths.Vec, met float64, _ *Sea) {
			if math.Abs(place.Y-met) > 2*seaTouch {
				t.Errorf("over a coast %t: at %v a look meets it at %.4f",
					over, place, met)
			}
		})
	}
}

// TestWhatIsLowerThanASeaIsInIt
//
//	tests: Sea.Height, Sea.Distance
//	behaviour: a hair under that height a place is inside the sea's shape, and a hair over it outside
//	anti-test of: TestASeaSaysHowHighItIsDrawn
//	added: 2026-12-24
func TestWhatIsLowerThanASeaIsInIt(t *testing.T) {
	const hair = 1e-9
	lookedDown(t, false, func(place maths.Vec, _ float64, sea *Sea) {
		under := sea.Distance(place.Add(maths.V(0, -hair, 0)))
		over := sea.Distance(place.Add(maths.V(0, hair, 0)))
		if under >= 0 || over <= 0 {
			t.Errorf("round %v it is %g and %g off", place, under, over)
		}
	})
}

// TestASeaAtAnotherTimeIsAnotherSea
//
//	tests: Sea.Once, Past.Crossed
//	behaviour: two seconds on it stands otherwise, and a body with no pattern or nowhere is refused
//	anti-test of: TestASeaOnceStandsAsTheWholeSeaDid
//	added: 2026-12-24
func TestASeaAtAnotherTimeIsAnotherSea(t *testing.T) {
	sea, past, going := moment(t, false, 2)
	if apart := astray(sea, past); !(apart > 0.4) {
		t.Errorf("two seconds move it by %.3g of its height", apart)
	}
	nowhere := going
	nowhere.South = math.Inf(1)
	for name, each := range map[string]Passage{"nowhere": nowhere,
		"no pattern": {Berth: going.Berth}} {
		if _, err := past.Crossed(going, each); err == nil {
			t.Errorf("a body %s is taken", name)
		}
	}
}
