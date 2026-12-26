package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// moved is some faces with each corner so many times as far along each axis,
// and then taken so far along each.
func moved(faces []wake.Face, times, by maths.Vec) []wake.Face {
	made := make([]wake.Face, len(faces))
	for index, face := range faces {
		for corner, at := range face {
			made[index][corner] = maths.V(at.X*times.X, at.Y*times.Y,
				at.Z*times.Z).Add(by)
		}
	}
	return made
}

// TestVentsStandAlongTheTopOnEitherSide
//
//	tests: Skin.Shoulders, shoulder, Skin.deck, Skin.deep, Skin.mostly, patch.high
//	behaviour: vents alternate sides along the deck even when submerged
//	anti-test of: TestABodyWithNoTopHasNoVents
//	added: 2026-12-24
func TestVentsStandAlongTheTopOnEitherSide(t *testing.T) {
	for _, down := range []float64{0, 1} {
		places := skinOf(t, moved(raft(), maths.V(1, 1, 1),
			maths.V(0, -down, 0))).Shoulders(4)
		if len(places) != 4 {
			t.Fatalf("there are %d of them", len(places))
		}
		for index, at := range places {
			side := float64(1 - 2*(index%2))
			if math.Abs(at.X-(float64(index)-1.5)) > 0.15 ||
				math.Abs(at.Z-0.5*side) > 0.15 {
				t.Errorf("%v metres down, vent %d is at %v", down, index, at)
			}
			near(t, "how high up it is", at.Y, deck-down, 1e-6)
		}
	}
}

// TestABodyWithNoTopHasNoVents
//
//	tests: Skin.Shoulders, Skin.deck, Skin.mostly, Skin.Vents
//	behaviour: an open hull has no place for any
//	anti-test of: TestVentsStandAlongTheTopOnEitherSide
//	added: 2026-12-24
func TestABodyWithNoTopHasNoVents(t *testing.T) {
	skin := skinOf(t, skiff())
	places := skin.Shoulders(3)
	if places != nil || len(skin.Vents(places, 0)) > 0 {
		t.Errorf("an open hull has %d of them", len(places))
	}
}

// TestVentsKeepOffWhatIsNoHull
//
//	tests: Skin.deck, Skin.deep, Skin.mostly, patch.high, shoulder
//	behaviour: with a house on the raft, broad fins at its ends and a lattice ahead of it all are still on its deck
//	anti-test of: TestVentsAreWhereTheyAreSaid
//	added: 2026-12-24
func TestVentsKeepOffWhatIsNoHull(t *testing.T) {
	// a house a metre long, more than half as broad as the deck and over a metre
	// high, and at each end a fin of a third of a metre, twice as broad as the
	// raft
	house := moved(raft(), maths.V(0.25, 1.4, 0.6), maths.V(0, 3*deck, 0))
	whole := append(raft(), house...)
	for _, end := range []float64{-1.5, 1.5} {
		whole = append(whole, moved(raft(), maths.V(0.15, 0.35, 2.2),
			maths.V(end, -0.2, 0))...)
	}
	// and bars over and under each other, as far apart as they are thick
	for bar := range 6 {
		for _, up := range []float64{-0.5, 0.6} {
			whole = append(whole, moved(raft(), maths.V(0.06, 0.3, 1),
				maths.V(2.3+0.4*float64(bar), up, 0))...)
		}
	}
	for index, at := range skinOf(t, whole).Shoulders(9) {
		if math.Abs(at.Y-deck) > 1e-6 || math.Abs(at.Z) > 1 ||
			math.Abs(at.X) > 2 {
			t.Errorf("vent %d is at %v", index, at)
		}
	}
}

// TestVentsAreWhereTheyAreSaid
//
//	tests: Skin.Vents
//	behaviour: vent position and size follow explicit settings or the local immersion
//	anti-test of: TestVentsKeepOffWhatIsNoHull
//	added: 2026-12-24
func TestVentsAreWhereTheyAreSaid(t *testing.T) {
	const deep = 3 * deck
	skin := skinOf(t, raft())
	places := []maths.Vec{maths.V(1, deck, 0.3), maths.V(-1, deck, 7)}
	for index, one := range skin.Vents(places, 0) {
		if one.At != places[index] {
			t.Errorf("vent %d is at %v", index, one.At)
		}
		near(t, "how high it blows", one.High, deep, 0.05)
		near(t, "how wide it is", one.Across, vented*deep, 0.05)
		if !(one.From >= 0 && one.From < staggers) || one.For != 0 {
			t.Errorf("vent %d blows at %v for %v", index, one.From, one.For)
		}
	}
	if said := skin.Vents(places[:1], 7); said[0].High != 7 {
		t.Errorf("one of seven metres is %+v", said[0])
	}
}
