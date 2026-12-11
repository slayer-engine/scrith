package skyglow

import (
	"math"
	"reflect"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// powerTolerance is how far a power may be from the sum a test works: the
// rounding of a few products.
const powerTolerance = 1e-12

// upward is a triangle of area two in the plane at the height of
// its place, turning counterclockwise seen from above, so it faces up.
func upward(place maths.Vec) (a, b, c maths.Vec) {
	return place, place.Add(maths.V(0, 0, 2)), place.Add(maths.V(2, 0, 0))
}

// TestAPanelsPowerIsItsRadianceTimesItsArea
//
//	tests: Cluster.Panel, Cluster.Sources
//	behaviour: a panel's power is its radiance times its area, along the normal its corners turn to
//	anti-test of: TestWhatGivesNoLightIsLeftOut
//	added: 2026-11-19
func TestAPanelsPowerIsItsRadianceTimesItsArea(t *testing.T) {
	cluster := NewCluster(25)
	first, second, third := upward(maths.V(3, 10, 3))
	cluster.Panel(first, second, third, maths.Grey(3))
	made := cluster.Sources()
	if len(made) != 1 {
		t.Fatalf("one panel made %d sources", len(made))
	}
	if made[0].Power != maths.Grey(6) || made[0].Normal != maths.Up {
		t.Errorf("panel of area 2 at radiance 3: power %v, normal %v",
			made[0].Power, made[0].Normal)
	}
}

// TestAPanelShinesByLambertsLawFromItsFrontOnly
//
//	tests: Source.toward
//	behaviour: a flat emitter sends full intensity along its normal, the cosine off it, and none from back or edge
//	anti-test of: TestAPointShinesAlikeEveryWay
//	added: 2026-11-19
func TestAPanelShinesByLambertsLawFromItsFrontOnly(t *testing.T) {
	front := Source{Normal: maths.Up, Power: maths.Grey(8)}
	slant := maths.V(1, 1, 0).Unit()
	cases := map[string]struct {
		out  maths.Vec
		want maths.Light
	}{
		"along the normal": {maths.Up, maths.Grey(8)},
		"forty-five off":   {slant, maths.Grey(8 * math.Sqrt(0.5))},
		"along the face":   {maths.V(1, 0, 0), maths.Light{}},
		"out of the back":  {maths.Up.Neg(), maths.Light{}},
	}
	for name, one := range cases {
		got := front.toward(one.out)
		if math.Abs(got.R-one.want.R) > powerTolerance {
			t.Errorf("%s: %v, wanted %v", name, got, one.want)
		}
	}
}

// TestAPointShinesAlikeEveryWay
//
//	tests: Source.toward
//	behaviour: a point shines alike every way, whatever way is asked
//	anti-test of: TestAPanelShinesByLambertsLawFromItsFrontOnly
//	added: 2026-11-19
func TestAPointShinesAlikeEveryWay(t *testing.T) {
	point := Source{Power: maths.Grey(5)}
	for _, out := range []maths.Vec{maths.Up, maths.Up.Neg(),
		maths.V(1, 0, 0), maths.V(1, 1, 1).Unit()} {
		if got := point.toward(out); got != maths.Grey(5) {
			t.Errorf("a point sends %v out along %v", got, out)
		}
	}
}

// TestPanelsInOneBinFacingOneWayAreOneSource
//
//	tests: Cluster.Panel, Cluster.Sources
//	behaviour: panels in one bin facing one way are one source holding their power, at their weighted middle
//	anti-test of: TestTracedAndUntracedPointsAreKeptApart, TestPanelsFacingAwayFromEachOtherAreTwoSources
//	added: 2026-11-19
//
// the source sits at the panels' middle, weighted by power.
func TestPanelsInOneBinFacingOneWayAreOneSource(t *testing.T) {
	cluster := NewCluster(25)
	first, second, third := upward(maths.V(2, 10, 2))
	cluster.Panel(first, second, third, maths.Grey(1))
	first, second, third = upward(maths.V(12, 10, 2))
	cluster.Panel(first, second, third, maths.Grey(3))
	made := cluster.Sources()
	if len(made) != 1 || math.Abs(made[0].Power.R-8) > powerTolerance {
		t.Fatalf("two panels in a bin: %d sources, %v", len(made), made)
	}
	// the panels' middles are at 8/3 and 38/3 east, with powers 2 and 6
	weighted := (2*8.0/3 + 6*38.0/3) / 8
	if middle := made[0].At.X; math.Abs(middle-weighted) > powerTolerance {
		t.Errorf("the middle is %g east, wanted %g", middle, weighted)
	}
}

// TestPanelsFacingAwayFromEachOtherAreTwoSources
//
//	tests: Cluster.Panel, Cluster.Sources
//	behaviour: panels in one bin facing opposite ways are not mixed, each going its own way
//	anti-test of: TestPanelsInOneBinFacingOneWayAreOneSource
//	added: 2026-11-19
//
// their light would cancel in a mean normal.
func TestPanelsFacingAwayFromEachOtherAreTwoSources(t *testing.T) {
	cluster := NewCluster(25)
	first, second, third := upward(maths.V(2, 10, 2))
	cluster.Panel(first, second, third, maths.Grey(1))
	cluster.Panel(first, third, second, maths.Grey(1))
	if made := cluster.Sources(); len(made) != 2 {
		t.Errorf("panels facing up and down made %d sources", len(made))
	}
}

// TestTracedAndUntracedPointsAreKeptApart
//
//	tests: Cluster.Point, Cluster.Sources
//	behaviour: lamps the tracer scatters are kept apart from lamps it does not, as the glow adds only one
//	anti-test of: TestPanelsInOneBinFacingOneWayAreOneSource
//	added: 2026-11-19
//
// the glow adds one kind of lamp and not the other.
func TestTracedAndUntracedPointsAreKeptApart(t *testing.T) {
	cluster := NewCluster(25)
	cluster.Point(maths.V(1, 5, 1), maths.Grey(2), true)
	cluster.Point(maths.V(2, 5, 2), maths.Grey(2), false)
	made := cluster.Sources()
	if len(made) != 2 || made[0].Traced == made[1].Traced {
		t.Errorf("a traced and an untraced point: %v", made)
	}
}

// TestOtherEmittersMakeOtherSources
//
//	tests: Cluster.Sources
//	behaviour: emitters in other places make a list of other sources
//	anti-test of: TestSourcesComeOutInAFixedOrder
//	added: 2026-12-10
func TestOtherEmittersMakeOtherSources(t *testing.T) {
	here, there := NewCluster(25), NewCluster(25)
	first, second, third := upward(maths.V(2, 10, 2))
	here.Panel(first, second, third, maths.Grey(1))
	first, second, third = upward(maths.V(200, 10, 2))
	there.Panel(first, second, third, maths.Grey(1))
	if reflect.DeepEqual(here.Sources(), there.Sources()) {
		t.Error("emitters in other places made the same sources")
	}
}

// TestSourcesComeOutInAFixedOrder
//
//	tests: Cluster.Sources
//	behaviour: the same emitters found in any order make the same list
//	anti-test of: TestOtherEmittersMakeOtherSources
//	added: 2026-11-19
func TestSourcesComeOutInAFixedOrder(t *testing.T) {
	places := []maths.Vec{maths.V(2, 10, 2), maths.V(60, 30, 2),
		maths.V(-40, 5, 90), maths.V(2, 80, 2)}
	forward, backward := NewCluster(25), NewCluster(25)
	for index := range places {
		first, second, third := upward(places[index])
		forward.Panel(first, second, third, maths.Grey(1))
		first, second, third = upward(places[len(places)-1-index])
		backward.Panel(first, second, third, maths.Grey(1))
	}
	if !reflect.DeepEqual(forward.Sources(), backward.Sources()) {
		t.Error("the same emitters made different lists in two orders")
	}
}

// TestWhatGivesNoLightIsLeftOut
//
//	tests: Cluster.Point, Cluster.Panel, Cluster.Sources
//	behaviour: a point of no power or of power that is not a number, and a triangle of no area, are left out
//	anti-test of: TestAPanelsPowerIsItsRadianceTimesItsArea
//	added: 2026-11-19
func TestWhatGivesNoLightIsLeftOut(t *testing.T) {
	cluster := NewCluster(25)
	cluster.Point(maths.V(1, 1, 1), maths.Light{}, false)
	notANumber := maths.Grey(math.NaN())
	cluster.Point(maths.V(1, 1, 1), notANumber, false)
	endless := maths.Grey(math.Inf(1))
	cluster.Point(maths.V(1, 1, 1), endless, false)
	cluster.Panel(maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(2, 0, 0),
		maths.Grey(4))
	if made := cluster.Sources(); len(made) != 0 {
		t.Errorf("nothing shining made %d sources", len(made))
	}
}
