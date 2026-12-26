package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// stretched is how low and how high the flecks are of a jet that went up at
// four metres a second and out at one, some seconds later, and how far the
// longest of them is from its one end to its other.
func stretched(air airs, seconds float64) (low, high, long float64) {
	above := open()
	above.Now = seconds
	low = math.Inf(1)
	one := Jet{way: maths.V(1, 4, 0), air: air, faces: 1}
	for _, each := range (While{Jets: []Jet{one}, Ended: 1.0 / 24}).
		flecks(above, 0.01) {
		low = math.Min(low, math.Min(each.one.Y, each.other.Y))
		high = math.Max(high, math.Max(each.one.Y, each.other.Y))
		long = math.Max(long, each.one.Sub(each.other).Len())
	}
	return low, high, long
}

// TestACrownStandsOnTheWater
//
//	tests: Splash.crowned, flight.fleck, Jet.thread
//	behaviour: after a fifth of a second separate pieces span the crown from sea to rim
//	anti-test of: TestASheetOffAHullFliesClear
//	added: 2026-12-24
func TestACrownStandsOnTheWater(t *testing.T) {
	splash, _, _ := filmed(t, falling, 0)
	one := Jet{way: maths.V(3, 40, 4), air: thin, faces: 1}
	splash.crowned(&one)
	most := math.Sqrt(2 * gravity * crowns * splash.fine.thick)
	near(t, "how fast it goes up", one.way.Y, most, 1e-9)
	near(t, "how fast it opens", math.Hypot(one.way.X, one.way.Z),
		widens*most, 1e-9)
	near(t, "its drops", one.faces, fills, 1e-9)
	// a mist is one piece however far it is drawn out
	one.air.drops = one.air.drops[:2]
	low, high, long := stretched(one.air, 0.2)
	if low > 0.1 || high < 0.4 {
		t.Errorf("its water is from %.2f metres up to %.2f", low, high)
	}
	if long > 0.6*(high-low) {
		t.Errorf("one piece of it is %.2f metres long", long)
	}
}

// TestASheetOffAHullFliesClear
//
//	tests: flight.fleck, Jet.thread
//	behaviour: the sheet clears the sea and its length reflects the duration of ejection
//	anti-test of: TestACrownStandsOnTheWater
//	added: 2026-12-24
func TestASheetOffAHullFliesClear(t *testing.T) {
	low, high, long := stretched(thin, 0.2)
	if low < 0.25 || high < 0.4 {
		t.Errorf("its water is from %.2f metres up to %.2f", low, high)
	}
	if long > 0.25 {
		t.Errorf("one piece of it is %.2f metres long", long)
	}
}

// longest is how long the longest piece is, some seconds after it went up, of
// water that is in the air so.
func longest(air airs, seconds float64) float64 {
	air.drops = largest
	_, _, long := stretched(air, seconds)
	return long
}

// TestAStringComesApartIntoBeads
//
//	tests: airs.holds, flight.fleck, airs.breaks
//	behaviour: drops that run off a body are beads half a second on, and a crown's strings no longer lines
//	anti-test of: TestASheetOffAHullHasNoGaps
//	added: 2026-12-24
func TestAStringComesApartIntoBeads(t *testing.T) {
	splash, _, _ := filmed(t, falling, 0)
	crown := Jet{way: maths.V(3, 40, 4), air: splash.tears(), faces: 1}
	splash.crowned(&crown)
	for name, air := range map[string]airs{"off a skin": running,
		"in a crown": crown.air} {
		if air.holds(0) != 1 || air.holds(air.parts) > 0.5 {
			t.Errorf("%s a piece holds %.2f of its string, and later %.2f",
				name, air.holds(0), air.holds(air.parts))
		}
		whole := air
		whole.gaps = 0
		if bead, line := longest(air, air.parts), longest(whole,
			air.parts); bead > 0.5*line || line == 0 {
			t.Errorf("%s it is %.3f metres long, and with no gaps %.3f", name,
				bead, line)
		}
	}
}

// TestASheetOffAHullHasNoGaps
//
//	tests: airs.holds, flight.fleck
//	behaviour: however old it is a piece of it is all that left in the while
//	anti-test of: TestAStringComesApartIntoBeads
//	added: 2026-12-24
func TestASheetOffAHullHasNoGaps(t *testing.T) {
	for _, seconds := range []float64{0.1, 0.5, 1.5} {
		if holds := thin.holds(seconds); holds != 1 {
			t.Errorf("after %v seconds it holds %v of its string", seconds,
				holds)
		}
	}
	// the air has it going slower by then, and so what left in a while is shorter
	early, late := longest(thin, 0.1), longest(thin, 0.5)
	if early < 0.1 || late < 0.06 {
		t.Errorf("a piece is %.3f metres long, and later %.3f", early, late)
	}
}

// TestAHoleThrowsUpAHeap
//
//	tests: heaped, Splash.spurts
//	behaviour: jets vary in speed and direction within bounds across the patch
//	anti-test of: TestAHeapIsTheSameAgain
//	added: 2026-12-24
func TestAHoleThrowsUpAHeap(t *testing.T) {
	const count = 400
	slowest, fastest, sum, aside := math.Inf(1), 0.0, maths.Vec{}, maths.Vec{}
	for number := range count {
		way, along := heaped(number)
		slowest = math.Min(slowest, way.Y)
		fastest = math.Max(fastest, way.Y)
		sum = sum.Add(way.Scale(1.0 / count))
		aside = aside.Add(along.Scale(1.0 / count))
		if math.Hypot(way.X, way.Z) > math.Sqrt2*leans*way.Y ||
			along.Y != 0 || along.Len() > math.Sqrt2 {
			t.Fatalf("jet %d goes %v from %v", number, way, along)
		}
	}
	if slowest < 1-unruly || slowest > 1-0.9*unruly || fastest > 1 ||
		fastest < 0.95 {
		t.Errorf("it goes at %.3f to %.3f of the most", slowest, fastest)
	}
	if math.Hypot(sum.X, sum.Z) > 0.03 || aside.Len() > 0.1 {
		t.Errorf("all of it leans %v from %v", sum, aside)
	}
}

// TestAHeapIsTheSameAgain
//
//	tests: heaped
//	behaviour: one jet has one way whenever it is asked, and the next another
//	anti-test of: TestAHoleThrowsUpAHeap
//	added: 2026-12-24
func TestAHeapIsTheSameAgain(t *testing.T) {
	for number := range 20 {
		way, along := heaped(number)
		if again, place := heaped(number); again != way || place != along {
			t.Fatalf("jet %d goes two ways", number)
		}
		if next, _ := heaped(number + 1); next == way {
			t.Fatalf("jets %d and %d go one way", number, number+1)
		}
	}
}

// TestThrownWaterWhitensTheSeaWhereItFalls
//
//	tests: froth
//	behaviour: north by the way it went, when it is down again, and thinner there than where it was thrown
//	anti-test of: TestWaterThatRunsDownWhitensWhereItIs
//	added: 2026-12-24
func TestThrownWaterWhitensTheSeaWhereItFalls(t *testing.T) {
	const wide = 0.5
	spots := froth([]Jet{{from: maths.V(2, 0, -5), way: maths.V(0, 4, -2),
		faces: 1}}, wide, 10)
	falls, thrown := spots[0], spots[1]
	aloft := 2 * lands * 4 / gravity
	near(t, "when it falls", falls.When, 10+aloft, 1e-9)
	near(t, "how far on", falls.Ahead, 5+2*lands*aloft, 1e-9)
	if falls.Across != 2 || thrown.Ahead != 5 || thrown.Across != 2 ||
		thrown.When != 10 {
		t.Errorf("it falls at %+v and was thrown at %+v", falls, thrown)
	}
	if !(falls.Wide > wide && falls.Layers < thrown.Layers &&
		falls.Layers > 0) {
		t.Errorf("it is %.2f wide and %.3f thick there, and %.3f before",
			falls.Wide, falls.Layers, thrown.Layers)
	}
}

// TestWaterThatRunsDownWhitensWhereItIs
//
//	tests: froth
//	behaviour: what never went up is in the sea at once, right under it
//	anti-test of: TestThrownWaterWhitensTheSeaWhereItFalls
//	added: 2026-12-24
func TestWaterThatRunsDownWhitensWhereItIs(t *testing.T) {
	spots := froth([]Jet{{from: maths.V(2, 0, -5), way: maths.V(1, -4, -2),
		faces: 1}}, 0.5, 10)
	if falls := spots[0]; falls.When != 10 || falls.Ahead != 5 ||
		falls.Across != 2 {
		t.Errorf("it falls at %+v", falls)
	}
	if none := froth(nil, 0.5, 10); len(none) > 0 {
		t.Errorf("no water whitens %d spots", len(none))
	}
}
