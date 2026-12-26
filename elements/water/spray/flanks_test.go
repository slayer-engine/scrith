package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/elements/water/wet"
	"github.com/slayer-engine/scrith/maths"
)

// TestTheSeaStandsAgainstEachSideOfABody
//
//	tests: Skin.Flanks, Flanks.filled, Flanks.station, Flanks.Stands, sideOf
//	behaviour: how high it stands beside each, over how high the body has been lifted
//	anti-test of: TestABodyOnItsSideHasNoHeightsToSpeakOf
//	added: 2026-12-24
func TestTheSeaStandsAgainstEachSideOfABody(t *testing.T) {
	flanks := skinOf(t, raft()).Flanks()
	near(t, "how far aft it begins", flanks.aft, -2, 0.03)
	near(t, "how long it is", flanks.step*(stations-1), 4, 0.03)
	near(t, "half its breadth", flanks.half, 1, 0.03)
	stood := flanks.Stands(Moment{Body: maths.Subspace{
		Origin: maths.V(10, 0.05, 0)},
		Stands: func(east, south float64) float64 {
			return 0.1*south + 0.02*(east-10)
		}})
	if len(stood) != stations {
		t.Fatalf("there are %d stations", len(stood))
	}
	for at, each := range stood {
		along := 0.02 * (flanks.aft + float64(at)*flanks.step)
		for side, across := range [2]float64{-0.1, 0.1} {
			want := across*(1+offSide) + along - 0.05
			if math.Abs(each[side]-want) > 0.005 {
				t.Fatalf("at station %d it stands %g on side %d, not %g", at,
					each[side], side, want)
			}
		}
	}
}

// TestABodyOnItsSideHasNoHeightsToSpeakOf
//
//	tests: Flanks.Stands, Flanks.filled
//	behaviour: none is more than five times how high the sea stands, and a side with no skin is the middle
//	anti-test of: TestTheSeaStandsAgainstEachSideOfABody
//	added: 2026-12-24
func TestABodyOnItsSideHasNoHeightsToSpeakOf(t *testing.T) {
	over := maths.Subspace{Orientation: maths.Rotation(maths.V(1, 0, 0),
		math.Pi/2)}
	// one side is a metre and a tenth over the middle, and the other under it
	for at, each := range skinOf(t, raft()).Flanks().Stands(Moment{
		Body: over, Stands: flat(0.3)}) {
		if highest := math.Max(each[0], each[1]); !(highest < 1.41/
			uprights) {
			t.Fatalf("at station %d it stands at %v", at, each)
		}
	}
	aside := make([]wake.Face, 0, len(raft()))
	for _, face := range raft() {
		for corner := range face {
			face[corner] = face[corner].Add(maths.V(0, 0, -3))
		}
		aside = append(aside, face)
	}
	flanks := skinOf(t, aside).Flanks()
	for at, out := range flanks.out {
		if out[1] != 0 || !(out[0] < -2) {
			t.Fatalf("at station %d its sides are at %v", at, out)
		}
	}
}

// bowWave is how high a skiff has wetted itself by a time with what its bow
// threw up in a twenty-fourth of a second, at five metres a second, up to
// nought; and where its stations are.
func bowWave(t *testing.T, now float64) ([]wet.Height, *Flanks) {
	t.Helper()
	skin := skinOf(t, skiff())
	flanks, heights := skin.Flanks(), wet.Dry(stations)
	flanks.Thrown(heights, []While{{Began: -1.0 / 24,
		Jets: goingOn(skin, maths.V(5, 0, 0))}}, wet.Films, now)
	return heights, flanks
}

// TestABowWetsTheHullBehindIt
//
//	tests: Flanks.Thrown, Flanks.splashed
//	behaviour: bow spray wets both sides aft of the bow and drains away
//	anti-test of: TestWaterThatIsNotUpYetWetsNothing
//	added: 2026-12-24
func TestABowWetsTheHullBehindIt(t *testing.T) {
	const now = 0.4
	heights, flanks := bowWave(t, now)
	climbs := now * (5 - gravity*now/2)
	if highest := wet.Highest(heights); highest > wetted*climbs ||
		highest < 0.8*wetted*climbs {
		t.Errorf("it is wet %g up, and the sheet has climbed %g", highest,
			climbs)
	}
	for at, each := range heights {
		ahead := flanks.aft + float64(at)*flanks.step
		if ahead < -0.2 && !math.IsInf(math.Max(each[0], each[1]), -1) {
			t.Errorf("%g ahead it is wet already: %v", ahead, each)
		}
		if ahead > 0.5 && ahead < 0.8 && !(math.Min(each[0], each[1]) > 0.3) {
			t.Errorf("%g ahead it is wet %v up", ahead, each)
		}
	}
	gone, _ := bowWave(t, 2+wet.Films.Lasts)
	if highest := wet.Highest(gone); !math.IsInf(highest, -1) {
		t.Errorf("when it has run off it is wet %g up", highest)
	}
}

// TestWaterThatIsNotUpYetWetsNothing
//
//	tests: Flanks.Thrown, Flanks.splashed
//	behaviour: descending, edgeless and out-of-range sheets leave the hull dry
//	anti-test of: TestABowWetsTheHullBehindIt
//	added: 2026-12-24
func TestWaterThatIsNotUpYetWetsNothing(t *testing.T) {
	heights, flanks := bowWave(t, 0)
	along := maths.V(0.1, 0, 0)
	flanks.Thrown(heights, []While{{Began: -1, Jets: []Jet{
		{way: maths.V(0, -5, 0), along: along, faces: 1},
		{way: maths.V(0, 5, 0), faces: 1},
		{way: maths.V(0, 5, 0), along: along, faces: 1,
			own: maths.V(90, 0, 0)}}}}, wet.Films, 0.5)
	if highest := wet.Highest(heights); !math.IsInf(highest, -1) {
		t.Errorf("it is wet %g up", highest)
	}
}

// TestWhatIsUnderAFilmIsDamp
//
//	tests: Flanks.Wets
//	behaviour: damp covers the film and faster motion increases aft drift up to its limit
//	anti-test of: TestABodyThatLiesStillHasItsWaterRunStraightDown
//	added: 2026-12-24
func TestWhatIsUnderAFilmIsDamp(t *testing.T) {
	flanks := skinOf(t, raft()).Flanks()
	film, damp := make([]wet.Height, stations), make([]wet.Height, stations)
	film[10], damp[40] = wet.Height{2, 1}, wet.Height{0, 3}
	made := flanks.Wets(film, damp, 10, slantsAt/2, 0.7)
	for at := range made.Film {
		for side := range 2 {
			if !(made.Damp[at][side] >= made.Film[at][side]) {
				t.Fatalf("station %d is damp to %v under a film to %v", at,
					made.Damp[at], made.Film[at])
			}
		}
	}
	if made.Slants != 0.5 || made.Slid != 10*runsDown || made.Amount != 0.7 ||
		made.Aft != flanks.aft || made.Step != flanks.step ||
		made.Half != flanks.half {
		t.Errorf("it is %+v", made)
	}
	if fast := flanks.Wets(film, damp, 10, 90, 1); fast.Slants != slantsMost {
		t.Errorf("at ninety metres a second it slants %g", fast.Slants)
	}
}

// TestAFilmIsAsHighAsItComesUpABody
//
//	tests: Flanks.Highest, Skin.Flanks
//	behaviour: the highest of it at any station, for a body that goes up further than that
//	anti-test of: TestAFilmIsNoHigherThanTheBodyIs
//	added: 2026-12-24
func TestAFilmIsAsHighAsItComesUpABody(t *testing.T) {
	flanks, film := skinOf(t, raft()).Flanks(), wet.Dry(stations)
	if got := flanks.Highest(film); !math.IsInf(got, -1) {
		t.Errorf("dry it has a film up to %g", got)
	}
	film[3], film[70] = wet.Height{-0.2, -0.1}, wet.Height{-0.05, -0.3}
	near(t, "how high its film is", flanks.Highest(film), -0.05, 1e-12)
}

// TestAFilmIsNoHigherThanTheBodyIs
//
//	tests: Flanks.Highest, Skin.Flanks
//	behaviour: thrown up ten metres it wets a body up to where that ends, whatever part of it is there
//	anti-test of: TestAFilmIsAsHighAsItComesUpABody
//	added: 2026-12-24
func TestAFilmIsNoHigherThanTheBodyIs(t *testing.T) {
	film, top := wet.Dry(stations), math.Inf(-1)
	for _, face := range raft() {
		for _, corner := range face {
			top = math.Max(top, corner.Y)
		}
	}
	film[20][1] = 10
	near(t, "how high its film is", skinOf(t, raft()).Flanks().Highest(film),
		top, 0.03)
}

// TestABodyThatLiesStillHasItsWaterRunStraightDown
//
//	tests: Flanks.Wets
//	behaviour: it slants nowhere, and heights that are level stay as they were given
//	anti-test of: TestWhatIsUnderAFilmIsDamp
//	added: 2026-12-24
func TestABodyThatLiesStillHasItsWaterRunStraightDown(t *testing.T) {
	film, damp := make([]wet.Height, stations), make([]wet.Height, stations)
	for at := range film {
		film[at], damp[at] = wet.Height{0.1, 0.2}, wet.Height{0.5, 0.1}
	}
	made := skinOf(t, raft()).Flanks().Wets(film, damp, 0, 0, 1)
	if made.Slants != 0 || made.Slid != 0 {
		t.Errorf("it slants %g and has run %g", made.Slants, made.Slid)
	}
	for at := range made.Film {
		if math.Abs(made.Film[at][1]-0.2) > 1e-12 ||
			math.Abs(made.Damp[at][0]-0.5) > 1e-12 ||
			math.Abs(made.Damp[at][1]-0.2) > 1e-12 {
			t.Fatalf("station %d has a film to %v and is damp to %v", at,
				made.Film[at], made.Damp[at])
		}
	}
}
