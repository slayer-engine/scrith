package arid

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/wet"
	"github.com/slayer-engine/scrith/maths"
)

// wettedBarge is a barge six metres long and two broad, going east off the
// origin and leaning a little, whose sides are wet six tenths of a metre up.
func wettedBarge(t *testing.T) Passage {
	t.Helper()
	going := barge(t, 6, 2, 0.5, 1.5)
	going.East, going.South, going.Heading = 30, -12, math.Pi/2
	going.Pose = maths.Subspace{Origin: maths.V(0, 0.1, 0),
		Orientation: maths.Rotation(maths.V(1, 0, 0), 0.1)}
	high := []wet.Height{{0.6, 0.6}, {0.6, 0.6}}
	going.Wets = &wet.Reach{Aft: -3, Step: 6, Half: 1, Film: high, Damp: high,
		Slid: 3, Amount: 1}
	return going
}

// TestWhatTheSeaCameUpIsWet
//
//	tests: Sea.Clings, Sea.Wets, Passage.Clear
//	behaviour: water adheres to the same body point as the hull leans
//	anti-test of: TestWhatFacesIntoABodyIsDry
//	added: 2026-12-24
func TestWhatTheSeaCameUpIsWet(t *testing.T) {
	going := wettedBarge(t)
	sea := crossedBy(t, stillSea(t), going)
	if !sea.Wets() {
		t.Fatal("the sea says nothing on it is wet")
	}
	body, starboard := going.Body(), maths.V(0, 0, 1)
	for _, ahead := range []float64{-2, 0.3, 2.5} {
		own := maths.V(ahead, 0.2, 1)
		want := going.Wets.On(own, starboard, 0.01)
		got := sea.Clings(body.Out(own), body.Orientation.Out(starboard),
			0.01)
		if got.Film != 1 || got.Damp != 1 || !got.Tilts.Near(
			body.Orientation.Out(want.Tilts), 1e-9) || got.Tilts.Len() == 0 {
			t.Errorf("%g ahead it is %+v, and by itself %+v", ahead, got, want)
		}
		over := sea.Clings(body.Out(maths.V(ahead, 1.2, 1)),
			body.Orientation.Out(starboard), 0.01)
		if over != (wet.Look{}) {
			t.Errorf("%g ahead and over the water it is %+v", ahead, over)
		}
	}
}

// TestWhatFacesIntoABodyIsDry
//
//	tests: Sea.Clings, Sea.Wets, Passage.Clear
//	behaviour: the inner side of a wetted hull is dry, and so is all of a sea whose bodies have no water on them
//	anti-test of: TestWhatTheSeaCameUpIsWet
//	added: 2026-12-24
func TestWhatFacesIntoABodyIsDry(t *testing.T) {
	going := wettedBarge(t)
	sea, body := crossedBy(t, stillSea(t), going), going.Body()
	place, in := body.Out(maths.V(0, 0.2, 1)), body.Orientation.Out(
		maths.V(0, 0, -1))
	if got := sea.Clings(place, in, 0.01); got != (wet.Look{}) {
		t.Errorf("inside it is %+v", got)
	}
	going.Wets = nil
	dry := crossedBy(t, stillSea(t), going)
	if dry.Wets() || dry.Clings(place, in.Neg(), 0.01) != (wet.Look{}) {
		t.Error("a body with no water on it is wet")
	}
	// one that keeps no water out has no inside
	bare := wettedBarge(t)
	bare.Berth = nil
	if got := crossedBy(t, stillSea(t), bare).Clings(place, in,
		0.01); got.Film != 1 {
		t.Errorf("a body with no room of its own is %+v", got)
	}
}

// threeBarges is a sea with three barges on it, of which the last alone has
// water on it.
func threeBarges(t *testing.T) *Sea {
	t.Helper()
	dry, last := wettedBarge(t), wettedBarge(t)
	dry.Wets = nil
	sea, err := stillSea(t).Crossed(dry, dry, last)
	if err != nil {
		t.Fatal(err)
	}
	return sea
}

// TestASeaSoakedHasWaterOnItsBodies
//
//	tests: Sea.Soaked
//	behaviour: each body has the water said of it in its place, and one past the last said is as it was
//	anti-test of: TestTheSeaThatOneSoakedIsMadeFromStaysDry
//	added: 2026-12-24
func TestASeaSoakedHasWaterOnItsBodies(t *testing.T) {
	sea := threeBarges(t)
	reach := &wet.Reach{Amount: 1}
	made := sea.Soaked([]*wet.Reach{nil, reach}).Passages()
	if made[0].Wets != nil || made[1].Wets != reach ||
		made[2].Wets != sea.Passages()[2].Wets {
		t.Errorf("they have %v, %v and %v on them", made[0].Wets, made[1].Wets,
			made[2].Wets)
	}
}

// TestTheSeaThatOneSoakedIsMadeFromStaysDry
//
//	tests: Sea.Soaked
//	behaviour: its own bodies are as they were, and but for the water on them the two are the same sea
//	anti-test of: TestASeaSoakedHasWaterOnItsBodies
//	added: 2026-12-24
func TestTheSeaThatOneSoakedIsMadeFromStaysDry(t *testing.T) {
	sea := threeBarges(t)
	made := sea.Soaked([]*wet.Reach{{Amount: 1}, {Amount: 1}})
	if own := sea.Passages(); own[0].Wets != nil || own[1].Wets != nil {
		t.Error("the sea it was made from is wetted with it")
	}
	if made.open != sea.open || made.steepest != sea.steepest ||
		made.crossing != sea.crossing || made.Bounds() != sea.Bounds() ||
		len(made.passages) != len(sea.passages) {
		t.Errorf("it is %+v, and was %+v", made, sea)
	}
}
