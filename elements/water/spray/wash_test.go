package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// deck is how high a raft's deck is over its frame, in metres.
const deck = 0.3

// raft is a closed box four metres long and two broad, a third of it over the
// water, with a deck that lies level.
func raft() []wake.Face {
	at := func(ahead, up, starboard float64) maths.Vec {
		return maths.V(2*ahead, deck*up, starboard)
	}
	var faces []wake.Face
	square := func(one, two, three, four maths.Vec) {
		faces = append(faces, wake.Face{one, two, three},
			wake.Face{one, three, four})
	}
	for _, up := range []float64{-2, 1} {
		square(at(-1, up, -1), at(1, up, -1), at(1, up, 1), at(-1, up, 1))
	}
	for _, side := range []float64{-1, 1} {
		square(at(-1, -2, side), at(1, -2, side), at(1, 1, side),
			at(-1, 1, side))
		square(at(side, -2, -1), at(side, 1, -1), at(side, 1, 1),
			at(side, -2, 1))
	}
	return faces
}

// washedBy is the foam left in a quarter of a second, up to ten seconds, on a
// raft ten metres east that stays where it is, as the water goes from one
// height to another over all of it.
func washedBy(t *testing.T, was, is float64) []wake.Spot {
	t.Helper()
	return washedUnder(t, flat(was), flat(is))
}

// washedUnder is washedBy of any water.
func washedUnder(t *testing.T, stood, stands func(east,
	south float64) float64) []wake.Spot {
	t.Helper()
	at := maths.Subspace{Origin: maths.V(10, 0, 0)}
	return skinOf(t, raft()).Washed(
		Moment{When: 9.75, Body: at, Stands: stood},
		Moment{When: 10, Body: at, Stands: stands})
}

// fromTheNorth is water that stands so high at a raft's middle, and climbs so
// many metres in a metre to the north, where the wave is that comes at it.
func fromTheNorth(high, climbs float64) func(east, south float64) float64 {
	return func(_, south float64) float64 { return high - climbs*south }
}

// parted is the spots of foam that lie over that raft, and those that lie on the
// water round it.
func parted(spots []wake.Spot) (aboard, round []wake.Spot) {
	for _, one := range spots {
		if math.Abs(one.Ahead) > 1 || math.Abs(one.Across-10) > 2 {
			round = append(round, one)
			continue
		}
		aboard = append(aboard, one)
	}
	return aboard, round
}

// layersOf is how many square metres some spots of foam would cover in one layer.
func layersOf(spots []wake.Spot) (area float64) {
	for _, one := range spots {
		area += one.Layers * one.Wide * one.Wide
	}
	return area
}

// TestASeaThatRunsOverADeckLeavesItWhite
//
//	tests: Skin.Washed, sweep.over, sweep.crossed, Skin.Lather, Lathers
//	behaviour: waves leave foam across the deck on arrival and again as water drains
//	anti-test of: TestASeaThatLapsOrStaysLeavesNone
//	added: 2026-12-24
func TestASeaThatRunsOverADeckLeavesItWhite(t *testing.T) {
	const level = 4 * 2.0
	comes, _ := parted(washedBy(t, deck-0.1, deck+0.2))
	goes, beside := parted(washedBy(t, deck+0.2, deck-0.1))
	first, last := math.Inf(1), 0.0
	for _, one := range comes {
		first, last = math.Min(first, one.When), math.Max(last, one.When)
	}
	// a skin leaves out what is too near an edge to tell which side it is of
	near(t, "all of it", layersOf(comes), washes*level, 0.1)
	near(t, "when it begins", first, 10-0.25*2/3, 0.002)
	near(t, "when the last comes up", last-first,
		closings[len(closings)-1].after, 1e-9)
	if len(goes)*len(closings) != len(comes) || len(beside) > 0 {
		t.Errorf("%d spots are left as it runs off and %d beside, and %d as "+
			"it comes", len(goes), len(beside), len(comes))
	}
	white := func(when float64) (all float64) {
		for _, each := range skinOf(t, raft()).Lather(when, comes,
			wake.Seawater(0)) {
			all += each.Whitens()
		}
		return all
	}
	if soon := white(10.2); soon < 0.4*level || soon > 1.5*level {
		t.Errorf("%.2f square metres are white over a deck of %.2f", soon,
			level)
	}
	if late := white(10 + Lathers(wake.Seawater(0))); late > 0 {
		t.Errorf("%.2f square metres are white when all of it is gone", late)
	}
}

// TestASeaThatLapsOrStaysLeavesNone
//
//	tests: Skin.Washed, sweep.over
//	behaviour: none on a deck where it comes up slowly, or stays over it or under it
//	anti-test of: TestASeaThatRunsOverADeckLeavesItWhite
//	added: 2026-12-24
func TestASeaThatLapsOrStaysLeavesNone(t *testing.T) {
	for name, stands := range map[string][2]float64{
		"slowly":   {deck - 0.02, deck + 0.02},
		"over it":  {deck + 0.1, deck + 0.6},
		"under it": {deck - 0.1, deck - 0.4},
	} {
		if white := washedBy(t, stands[0], stands[1]); len(white) > 0 {
			t.Errorf("%s: it leaves %d spots", name, len(white))
		}
	}
}

// TestASeaThatSlapsASideLeavesItsFoamThere
//
//	tests: Skin.Washed, sweep.against, sweep.crossed
//	behaviour: side foam follows the volume of fast rising water and peaks on the incident side
//	anti-test of: TestASeaThatOnlySwingsUpASideLeavesNone
//	added: 2026-12-24
func TestASeaThatSlapsASideLeavesItsFoamThere(t *testing.T) {
	const from, to = -0.4, deck - 0.2
	aboard, round := parted(washedUnder(t, flat(from), fromTheNorth(to, 0.16)))
	if len(aboard) > 0 {
		t.Errorf("%d spots lie inside the raft", len(aboard))
	}
	var north, south []wake.Spot
	for _, one := range round {
		if one.When < 9.75 || one.When > 10 {
			t.Fatalf("some is made at %.3f seconds", one.When)
		}
		switch {
		case one.Ahead > 1:
			north = append(north, one)
		case one.Ahead < -1:
			south = append(south, one)
		}
	}
	// how high it comes up each of the two long sides, a metre from the middle
	near(t, "where it comes", layersOf(north), slapped*4*(to+0.16-from), 0.2)
	near(t, "in the lee", layersOf(south), slapped*sheltered*4*(to-0.16-from),
		0.2)
}

// TestASeaThatOnlySwingsUpASideLeavesNone
//
//	tests: Skin.Washed, sweep.against
//	behaviour: none beside a side where the water comes up slowly, or long and low, or goes down however fast
//	anti-test of: TestASeaThatSlapsASideLeavesItsFoamThere
//	added: 2026-12-24
func TestASeaThatOnlySwingsUpASideLeavesNone(t *testing.T) {
	for name, one := range map[string]struct{ from, to, climbs float64 }{
		"slowly":       {-0.02, 0.01, 0.16},
		"long and low": {-0.4, deck - 0.2, 0.02},
		"down":         {deck - 0.2, -0.4, 0.16},
	} {
		if white := washedUnder(t, fromTheNorth(one.from, one.climbs),
			fromTheNorth(one.to, one.climbs)); len(white) > 0 {
			t.Errorf("%s: it leaves %d spots", name, len(white))
		}
	}
}
