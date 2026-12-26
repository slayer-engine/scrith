package wake

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// skiff is a wedge four metres long that raises plain waves, for a voyage.
func skiff() []Face { return wedge(0.25, 1.6, 4, 0.4) }

// voyageOf is a voyage of some faces on a way through still water.
func voyageOf(t *testing.T, faces []Face, way Way) *Voyage {
	t.Helper()
	voyage, err := NewVoyage(faces, way, Water{})
	if err != nil {
		t.Fatal(err)
	}
	return voyage
}

// roundAt is a voyage's pattern at a time.
func roundAt(t *testing.T, voyage *Voyage, seconds float64) *Raised {
	t.Helper()
	raised, err := voyage.At(seconds)
	if err != nil {
		t.Fatal(err)
	}
	return raised
}

// eastward is a way east at a speed that comes of the time, from first to
// last, posed as the time has it.
func eastward(first, last float64, speed func(float64) float64,
	pose func(float64) maths.Subspace) Way {
	return Way{First: first, Last: last, At: func(at float64) Stand {
		// the way gone is summed finely enough for a test
		held, east := math.Max(first, math.Min(last, at)), 0.0
		const parts = 200
		for part := range parts {
			one := first + (held-first)*(float64(part)+0.5)/parts
			east += speed(one) * (held - first) / parts
		}
		return Stand{East: east + speed(held)*(at-held),
			Heading: math.Pi / 2, Speed: speed(held), Pose: pose(held)}
	}}
}

// level is the pose of a body that never moves in its frame.
func level(float64) maths.Subspace { return maths.Subspace{} }

// same is a speed that never changes.
func same(speed float64) func(float64) float64 {
	return func(float64) float64 { return speed }
}

// TestAVoyageStraightOnRaisesTheSteadyPattern
//
//	tests: Voyage.At, trail.steady, NewVoyage, track.turned
//	behaviour: at any time it is the pattern of its speed, weight for weight
//	anti-test of: TestAVoyageThatTurnsRaisesAnother
//	added: 2026-12-23
func TestAVoyageStraightOnRaisesTheSteadyPattern(t *testing.T) {
	voyage := voyageOf(t, skiff(), eastward(0, 0, same(3), level))
	want := raisedBy(t, skiff(), 3)
	for _, at := range []float64{-50, 0, 1000} {
		got := roundAt(t, voyage, at)
		for index, window := range got.Windows() {
			if !slices.Equal(window.Weights, want.Windows()[index].Weights) {
				t.Errorf("at %v window %d is another's", at, index)
			}
		}
	}
	rest := voyageOf(t, skiff(), eastward(0, 0, same(0), level))
	if got := roundAt(t, rest, 4); len(got.Windows()) != 0 {
		t.Errorf("at rest it raises %d windows", len(got.Windows()))
	}
}

// roundabout is the way of a body that has gone round to starboard for ever,
// on a circle so wide, at a speed.
func roundabout(wide, speed float64) Way {
	return Way{At: func(at float64) Stand {
		turned := speed * at / wide
		sin, cos := math.Sincos(turned)
		return Stand{East: wide * (1 - cos), South: -wide * sin,
			Heading: turned, Speed: speed}
	}}
}

// TestAVoyageThatTurnsRaisesAnother
//
//	tests: trail.steady, track.turned, trail.pattern
//	behaviour: going round it raises a pattern of its own, the same each time
//	anti-test of: TestAVoyageStraightOnRaisesTheSteadyPattern
//	added: 2026-12-23
func TestAVoyageThatTurnsRaisesAnother(t *testing.T) {
	voyage := voyageOf(t, skiff(), roundabout(40, 3))
	once, again := roundAt(t, voyage, 5), roundAt(t, voyage, 5)
	want := raisedBy(t, skiff(), 3)
	for index, window := range once.Windows() {
		if slices.Equal(window.Weights, want.Windows()[index].Weights) {
			t.Errorf("window %d is that of going straight", index)
		}
		if !slices.Equal(window.Weights, again.Windows()[index].Weights) {
			t.Errorf("window %d is another the second time", index)
		}
	}
	if once.Worn() != want.Worn() {
		t.Errorf("it is worn %v, not %v", once.Worn(), want.Worn())
	}
}

// TestNearABodyIsAsItGoesNow
//
//	tests: Voyage.Near
//	behaviour: going round or straight on, it is the steady pattern of the speed it goes at then
//	anti-test of: TestNearABodyIsNothingOfTheWayItCame
//	added: 2026-12-24
func TestNearABodyIsAsItGoesNow(t *testing.T) {
	want := raisedBy(t, skiff(), 3)
	for name, way := range map[string]Way{"round": roundabout(40, 3),
		"on": eastward(0, 0, same(3), level)} {
		got, err := voyageOf(t, skiff(), way).Near(5)
		if err != nil {
			t.Fatal(err)
		}
		for index, window := range got.Windows() {
			if !slices.Equal(window.Weights, want.Windows()[index].Weights) {
				t.Errorf("going %s, window %d is another's", name, index)
			}
		}
	}
}

// TestNearABodyIsNothingOfTheWayItCame
//
//	tests: Voyage.Near
//	behaviour: past the middle of a spurt it is the faster pattern already, and a speed of none is refused
//	anti-test of: TestNearABodyIsAsItGoesNow
//	added: 2026-12-24
func TestNearABodyIsNothingOfTheWayItCame(t *testing.T) {
	voyage := voyageOf(t, skiff(), eastward(0, 80, spurt(50), level))
	last := voyage.solved(len(voyage.states) - 1).raised
	for at, faster := range map[float64]bool{49: false, 50.99: true,
		51: true} {
		got, err := voyage.Near(at)
		if err != nil {
			t.Fatal(err)
		}
		if (got == last) != faster {
			t.Errorf("at %v it is the last pattern: %t", at, got == last)
		}
	}
	none := voyageOf(t, skiff(), Way{At: func(float64) Stand {
		return Stand{Speed: math.NaN()}
	}})
	if _, err := none.Near(1); err == nil {
		t.Error("a body of no speed raises a pattern")
	}
}

// TestAStationIsSetWhereABodyChanges
//
//	tests: Voyage.stationed, Voyage.station, mark.less, mark.dot
//	behaviour: from one speed to seven times it each station has its state
//	anti-test of: TestARollingBodyComesBackToTheSameStates
//	added: 2026-12-23
func TestAStationIsSetWhereABodyChanges(t *testing.T) {
	voyage := voyageOf(t, skiff(), eastward(5, 65,
		func(at float64) float64 { return 1 + (at-5)/10 }, level))
	// 1+U/slow goes from 3 to 15, by quicker each time
	want := int(math.Log(5)/math.Log(quicker)) + 2
	if got := len(voyage.stations); got < want-1 || got > want+1 ||
		len(voyage.states) != got {
		t.Fatalf("%d stations of %d states, not %d", got,
			len(voyage.states), want)
	}
	last := voyage.stations[len(voyage.stations)-1]
	if voyage.stations[0].at != 5 || last.at != 65 {
		t.Errorf("they run from %v to %v", voyage.stations[0].at, last.at)
	}
}

// TestARollingBodyComesBackToTheSameStates
//
//	tests: Voyage.station, Voyage.mark
//	behaviour: over a minute's rolling hundreds of stations share few states
//	anti-test of: TestAStationIsSetWhereABodyChanges
//	added: 2026-12-23
func TestARollingBodyComesBackToTheSameStates(t *testing.T) {
	roll := func(at float64) maths.Subspace {
		return maths.Subspace{Orientation: maths.Rotation(maths.XAxis,
			0.14*math.Sin(at))}
	}
	voyage := voyageOf(t, box(-2, 2, -2, 2, -0.4, 0.6),
		eastward(0, 60, same(3), roll))
	// its side goes up and down by seven times as far as neighbours may be
	// apart, and states are no nearer than a quarter of that
	if len(voyage.stations) < 100 || len(voyage.states) > 2*7*4+1 {
		t.Errorf("%d stations of %d states", len(voyage.stations),
			len(voyage.states))
	}
}

// spurt is a speed of three until a time and of five from a second later.
func spurt(from float64) func(float64) float64 {
	return func(at float64) float64 {
		return 3 + 2*math.Max(0, math.Min(1, at-from))
	}
}

// TestABodyIsAtItsStationUntilItChanges
//
//	tests: Voyage.between
//	behaviour: a second before it spurts it is wholly as it was a minute ago
//	anti-test of: TestABodyPartOfTheWayThereIsABlendOfTwo
//	added: 2026-12-23
func TestABodyIsAtItsStationUntilItChanges(t *testing.T) {
	voyage := voyageOf(t, skiff(), eastward(0, 80, spurt(50), level))
	for _, at := range []float64{-9, 0, 1, 49} {
		if got := voyage.between(at); got.from != 0 || got.share != 0 {
			t.Errorf("at %v it is %+v", at, got)
		}
	}
	if got := voyage.between(90); got.from != got.to || got.from == 0 {
		t.Errorf("past the end it is %+v", got)
	}
}

// TestABodyPartOfTheWayThereIsABlendOfTwo
//
//	tests: Voyage.between
//	behaviour: as it spurts it goes on steadily from one state to the next
//	anti-test of: TestABodyIsAtItsStationUntilItChanges
//	added: 2026-12-23
func TestABodyPartOfTheWayThereIsABlendOfTwo(t *testing.T) {
	voyage := voyageOf(t, skiff(), eastward(0, 80, spurt(50), level))
	was, blended := -1.0, 0
	for at := 50.0; at <= 51; at += 0.01 {
		got := voyage.between(at)
		on := float64(got.from) + got.share*float64(got.to-got.from)
		if on < was {
			t.Fatalf("at %v it goes back from %.3f to %.3f", at, was, on)
		}
		if got.share > 0 && got.share < 1 {
			blended++
		}
		was = on
	}
	if blended < 50 {
		t.Errorf("it is a blend of two at %d of 100 moments", blended)
	}
}

// leaping is a pose that has a body in the water until ten seconds and two
// metres over it from a moment later.
func leaping(at float64) maths.Subspace {
	return maths.Subspace{Origin: maths.V(0,
		2*math.Max(0, math.Min(1, 5*(at-10))), 0)}
}

// TestABodyThatLeapsLeavesItsWakeBehind
//
//	tests: Voyage.lastWet, Voyage.At, lane.drawn, trail.lanes
//	behaviour: two seconds out of the water it raises none where it is now
//	anti-test of: TestABodyThatTouchedNoWaterRaisesNothing
//	added: 2026-12-23
func TestABodyThatLeapsLeavesItsWakeBehind(t *testing.T) {
	voyage := voyageOf(t, skiff(), eastward(0, 20, same(3), leaping))
	raised := roundAt(t, voyage, 12)
	stands := func(from, to float64) (most float64) {
		for back := from; back < to; back += 0.1 {
			most = math.Max(most, math.Abs(raised.At(-back, 0.8).Height))
		}
		return most
	}
	// its after end is four metres back, and left the water six before that
	if near, behind := stands(0, 8), stands(12, 20); near > 0.002 ||
		behind < 0.02 {
		t.Errorf("under it the water stands %.4f, and behind %.4f", near,
			behind)
	}
}

// TestABodyThatTouchedNoWaterRaisesNothing
//
//	tests: Voyage.lastWet
//	behaviour: over the water from the first it raises no window at all
//	anti-test of: TestABodyThatLeapsLeavesItsWakeBehind
//	added: 2026-12-23
func TestABodyThatTouchedNoWaterRaisesNothing(t *testing.T) {
	over := func(float64) maths.Subspace {
		return maths.Subspace{Origin: maths.V(0, 3, 0)}
	}
	voyage := voyageOf(t, skiff(), eastward(0, 20, same(3), over))
	if raised := roundAt(t, voyage, 12); len(raised.Windows()) != 0 {
		t.Errorf("it raises %d windows", len(raised.Windows()))
	}
}

// TestAVoyageRefusesWhatIsNoBodyOrNoWay
//
//	tests: NewVoyage
//	behaviour: no faces, a face nowhere, no way or one that ends first is refused
//	anti-test of: TestAVoyageTellsOfASpeedThatIsNone
//	added: 2026-12-23
func TestAVoyageRefusesWhatIsNoBodyOrNoWay(t *testing.T) {
	way := eastward(0, 1, same(3), level)
	nowhere := []Face{{maths.V(math.NaN(), 0, 0)}}
	for name, each := range map[string]struct {
		faces []Face
		way   Way
	}{"no faces": {nil, way}, "a face nowhere": {nowhere, way},
		"no way":     {skiff(), Way{}},
		"ends first": {skiff(), Way{At: way.At, First: 2, Last: 1}}} {
		if _, err := NewVoyage(each.faces, each.way, Water{}); err == nil {
			t.Errorf("%s: taken", name)
		}
	}
}

// TestAVoyageTellsOfASpeedThatIsNone
//
//	tests: Voyage.At, Voyage.stationed, Voyage.between, trail.lanes
//	behaviour: a speed that is no number, now or behind it, is refused
//	anti-test of: TestAVoyageRefusesWhatIsNoBodyOrNoWay
//	added: 2026-12-23
func TestAVoyageTellsOfASpeedThatIsNone(t *testing.T) {
	broken := func(at float64) float64 {
		if at > 1 && at < 2 {
			return math.NaN()
		}
		return 3
	}
	way := Way{First: 0, Last: 10, At: func(at float64) Stand {
		return Stand{East: 3 * at, Heading: math.Pi / 2, Speed: broken(at)}
	}}
	voyage := voyageOf(t, skiff(), way)
	for _, at := range []float64{1.5, 6} {
		if _, err := voyage.At(at); err == nil {
			t.Errorf("at %v it raises a pattern", at)
		}
	}
	if _, err := voyage.At(0.5); err != nil {
		t.Errorf("before that it is refused: %v", err)
	}
}
