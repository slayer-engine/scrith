package wet

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// washedTo is a body ten metres long and four broad, its film so high on each
// side and what is damp a metre over that, that goes ahead so its water runs a
// metre aft for two metres down.
func washedTo(port, starboard float64) *Reach {
	made := &Reach{Aft: -5, Step: 1, Half: 2, Slants: 0.5, Amount: 1}
	for range 11 {
		made.Film = append(made.Film, Height{port, starboard})
		made.Damp = append(made.Damp, Height{port + 1, starboard + 1})
	}
	return made
}

// toStarboard is the way out of a wall on a body's starboard side.
var toStarboard = maths.V(0, 0, 1)

// TestABodyIsAsWetAsTheWaterCameUpIt
//
//	tests: Reach.On, Reach.under, Reach.shows, Known
//	behaviour: film and all under its line, damp alone over that, and dry over both
//	anti-test of: TestNothingBesideABodyIsWet
//	added: 2026-12-24
func TestABodyIsAsWetAsTheWaterCameUpIt(t *testing.T) {
	reach, ragged := washedTo(3, 1), Known().Frays+Known().Soft
	for ahead := -5.0; ahead <= 5; ahead += 0.7 {
		for name, each := range map[string]struct{ up, film, damp float64 }{
			"under water":        {-2, 1, 1},
			"just under":         {1 - ragged, 1, 1},
			"over the film":      {1 + ragged, 0, 1},
			"just under the dry": {2 - ragged, 0, 1},
			"over all of it":     {2 + ragged, 0, 0}} {
			got := reach.On(maths.V(ahead, each.up, 2), toStarboard, 0)
			if got.Film != each.film || got.Damp != each.damp {
				t.Errorf("%s, %g ahead: %+v", name, ahead, got)
			}
		}
	}
	// the port side is two metres wetter, and amidships is between the two
	port := reach.On(maths.V(0, 2, -1.5), toStarboard.Neg(), 0)
	middle := reach.On(maths.V(0, 1.5, 0), maths.Up, 0)
	if port.Film != 1 || middle.Film != 1 ||
		reach.On(maths.V(0, 2.5, 0), maths.Up, 0).Film != 0 {
		t.Errorf("to port %+v, and in the middle %+v", port, middle)
	}
}

// TestNothingBesideABodyIsWet
//
//	tests: Reach.On, Reach.under
//	behaviour: past its bow, its stern and either side a place at the water is dry
//	anti-test of: TestABodyIsAsWetAsTheWaterCameUpIt
//	added: 2026-12-24
func TestNothingBesideABodyIsWet(t *testing.T) {
	reach := washedTo(3, 3)
	for name, place := range map[string]maths.Vec{
		"ahead": maths.V(6.1, 0, 0), "astern": maths.V(-6.1, 0, 0),
		"to starboard": maths.V(0, 0, 2.4), "to port": maths.V(0, 0, -2.4),
		"nowhere": maths.V(math.NaN(), 0, 0)} {
		if got := reach.On(place, toStarboard, 0); got != (Look{}) {
			t.Errorf("%s it is %+v", name, got)
		}
	}
	// one that dried before is as dry
	reach.Film, reach.Damp = Dry(11), Dry(11)
	if got := reach.On(maths.V(0, -1, 2), toStarboard, 0); got != (Look{}) {
		t.Errorf("a dry body is %+v", got)
	}
}

// TestWaterRunsDownAndAft
//
//	tests: Reach.On, Reach.runs
//	behaviour: what it leans by at a place it leans by a metre further down its way when it has run a metre
//	anti-test of: TestWaterThatStandsLooksTheSame
//	added: 2026-12-24
func TestWaterRunsDownAndAft(t *testing.T) {
	before, after := washedTo(8, 8), washedTo(8, 8)
	after.Slid = 1
	down := maths.V(-0.5, -1, 0).Unit()
	for index := range 50 {
		place := maths.V(float64(index)/10-2, 3-float64(index)/20, 2)
		one := before.On(place, toStarboard, 0)
		other := after.On(place.Add(down), toStarboard, 0)
		if !one.Tilts.Near(other.Tilts, 1e-9) {
			t.Fatalf("at %v it leans %v, and then %v", place, one.Tilts,
				other.Tilts)
		}
	}
}

// TestWaterThatStandsLooksTheSame
//
//	tests: Reach.On
//	behaviour: a place that is asked twice leans the same, and another place otherwise
//	anti-test of: TestWaterRunsDownAndAft
//	added: 2026-12-24
func TestWaterThatStandsLooksTheSame(t *testing.T) {
	reach, place := washedTo(8, 8), maths.V(1.03, 2.11, 2)
	one := reach.On(place, toStarboard, 0)
	if one != reach.On(place, toStarboard, 0) {
		t.Error("it is another each time")
	}
	aside := reach.On(place.Add(maths.V(0.05, 0, 0)), toStarboard, 0)
	if one.Tilts.Near(aside.Tilts, 1e-3) {
		t.Errorf("five centimetres on it leans %v too", aside.Tilts)
	}
}

// leansOver is how much water leans along its way down and across it, as the
// roots of the means of the squares, over many places on a body's side.
func leansOver(reach *Reach, width float64) (along, across, lost float64) {
	const looks = 40000
	down := maths.V(-reach.Slants, -1, 0).Unit()
	aside := down.Cross(toStarboard)
	for index := range looks {
		place := maths.V(8*noise.Hash(1, int64(index))-4,
			4*noise.Hash(2, int64(index)), 2)
		got := reach.On(place, toStarboard, width)
		along += got.Tilts.Dot(down) * got.Tilts.Dot(down) / looks
		across += got.Tilts.Dot(aside) * got.Tilts.Dot(aside) / looks
		lost += got.Lost / looks
	}
	return math.Sqrt(along), math.Sqrt(across), lost
}

// TestWaterRunsInThreads
//
//	tests: Reach.runs, sloped
//	behaviour: it leans six times as much across the way it runs as along it, by its slopes together
//	anti-test of: TestAWidePixelSeesNoThreads
//	added: 2026-12-24
func TestWaterRunsInThreads(t *testing.T) {
	along, across, lost := leansOver(washedTo(9, 9), 0)
	var want float64
	for _, slope := range numbers.Slopes {
		want += slope * slope * numbers.Spread
	}
	if want = math.Sqrt(want); math.Abs(across-want) > 0.05*want {
		t.Errorf("it leans %g across, not %g", across, want)
	}
	if times := across / along; math.Abs(times-numbers.Draws) >
		0.1*numbers.Draws {
		t.Errorf("it leans %g times as much across as along", times)
	}
	if math.Abs(lost-numbers.Fine) > 1e-9 {
		t.Errorf("a lone ray loses %g", lost)
	}
}

// TestAWidePixelSeesNoThreads
//
//	tests: Reach.runs
//	behaviour: one wider than all of them has no leaning, and the whole variance as lost
//	anti-test of: TestWaterRunsInThreads
//	added: 2026-12-24
func TestAWidePixelSeesNoThreads(t *testing.T) {
	reach := washedTo(9, 9)
	_, whole, _ := leansOver(reach, 0)
	along, across, lost := leansOver(reach, 1)
	if along != 0 || across != 0 {
		t.Errorf("it leans %g and %g", along, across)
	}
	if want := whole*whole + numbers.Fine; math.Abs(lost-want) > 0.1*want {
		t.Errorf("it loses %g, not %g", lost, want)
	}
}

// TestWaterIsThinAtItsEdgeAndOnALevelDeck
//
//	tests: Reach.On
//	behaviour: it leans less there than well down on a wall, and more of it leans more
//	anti-test of: TestAThinShowOfWaterHasNoSteeperRuns
//	added: 2026-12-24
func TestWaterIsThinAtItsEdgeAndOnALevelDeck(t *testing.T) {
	deep, thin, more := washedTo(9, 9), washedTo(2.4, 2.4), washedTo(9, 9)
	more.Amount = 2
	place := maths.V(0.31, 2.13, 2)
	wall := deep.On(place, toStarboard, 0).Tilts.Len()
	if edge := thin.On(place, toStarboard, 0).Tilts.Len(); !(edge < 0.7*wall) {
		t.Errorf("near its edge it leans %g, and deep %g", edge, wall)
	}
	level := deep.On(place, maths.Up, 0).Tilts.Len()
	if math.Abs(level-numbers.Level*wall) > 1e-9 {
		t.Errorf("on a deck it leans %g, and on a wall %g", level, wall)
	}
	if twice := more.On(place, toStarboard, 0).Tilts.Len(); math.Abs(
		twice-2*wall) > 1e-9 {
		t.Errorf("twice as much of it leans %g, and once %g", twice, wall)
	}
}

// TestAThinShowOfWaterHasNoSteeperRuns
//
//	tests: Reach.shows, Reach.On
//	behaviour: with half of it asked for a half shows, and with none it is dry
//	anti-test of: TestWaterIsThinAtItsEdgeAndOnALevelDeck
//	added: 2026-12-24
func TestAThinShowOfWaterHasNoSteeperRuns(t *testing.T) {
	reach, place := washedTo(9, 9), maths.V(0.31, 2.13, 2)
	whole := reach.On(place, toStarboard, 0)
	for _, amount := range []float64{0, 0.5} {
		reach.Amount = amount
		got := reach.On(place, toStarboard, 0)
		if got.Film != amount || got.Damp != amount ||
			!got.Tilts.Near(whole.Tilts.Scale(amount), 1e-12) {
			t.Errorf("%g of it is %+v", amount, got)
		}
	}
}

// TestTheNoiseSlopesAsMuchAsIsSaid
//
//	tests: sloped
//	behaviour: the variance of its slope one way is Spread, to a twentieth
//	anti-test of: TestTheNoiseIsLevelOnTheMean
//	added: 2026-12-24
func TestTheNoiseSlopesAsMuchAsIsSaid(t *testing.T) {
	const looks = 100000
	var varies float64
	for index := range looks {
		slope, _ := sloped(3, spreadOut(index))
		varies += slope.Dot(slope) / 3 / looks
	}
	if math.Abs(varies-numbers.Spread) > numbers.Spread/20 {
		t.Errorf("it is %g, not %g", varies, numbers.Spread)
	}
}

// spreadOut is one of many places strewn over a great cube.
func spreadOut(index int) maths.Vec {
	return maths.V(noise.Hash(1, int64(index)), noise.Hash(2, int64(index)),
		noise.Hash(3, int64(index))).Scale(1000)
}

// TestTheNoiseIsLevelOnTheMean
//
//	tests: sloped
//	behaviour: over many places it climbs no way, and is nought
//	anti-test of: TestTheNoiseSlopesAsMuchAsIsSaid
//	added: 2026-12-24
func TestTheNoiseIsLevelOnTheMean(t *testing.T) {
	const looks = 100000
	var slopes maths.Vec
	var stands float64
	for index := range looks {
		slope, here := sloped(3, spreadOut(index))
		slopes = slopes.Add(slope.Scale(1.0 / looks))
		stands += here / looks
	}
	if slopes.Len() > 0.02 || math.Abs(stands) > 0.01 {
		t.Errorf("it slopes %v and stands at %g", slopes, stands)
	}
}

// TestWhatIsMattShinesAndDarkensWet
//
//	tests: Look.Coats, Look.Spreads, Look.Keeps
//	behaviour: cloth takes water's own shine, and loses a third of its light, by how wet it is
//	anti-test of: TestAGlossyHullKeepsItsColourWet
//	added: 2026-12-24
func TestWhatIsMattShinesAndDarkensWet(t *testing.T) {
	soaked, half := Look{Film: 1, Damp: 1, Lost: 0.02},
		Look{Film: 0.5, Damp: 0.5, Lost: 0.02}
	if gloss, index := soaked.Coats(0, 0); gloss != 1 || math.Abs(
		index-numbers.Index) > 1e-12 {
		t.Errorf("its gloss is %g and its index %g", gloss, index)
	}
	if gloss, index := half.Coats(0.5, 1.4); gloss != 0.75 || math.Abs(
		index-(1.4+numbers.Index)/2) > 1e-12 {
		t.Errorf("half wet its gloss is %g and its index %g", gloss, index)
	}
	if keeps := soaked.Keeps(0); keeps != 1-numbers.Dark {
		t.Errorf("it keeps %g of its light", keeps)
	}
	for name, each := range map[string]struct{ got, want float64 }{
		"soaked":             {soaked.Spreads(0, 1), 0.02},
		"half, from satin":   {half.Spreads(0, 0.5), (0.0625 + 0.02) / 2},
		"half, as satin 1":   {half.Spreads(0, 3), 0.51},
		"half, from its own": {half.Spreads(0.04, 0.5), 0.03}} {
		if math.Abs(each.got-each.want) > 1e-12 {
			t.Errorf("%s its slopes vary %g, not %g", name, each.got, each.want)
		}
	}
}

// TestAGlossyHullKeepsItsColourWet
//
//	tests: Look.Keeps, Look.Coats, Look.Spreads
//	behaviour: under a clear coat the light it sends back is as when dry, and with no water nothing changes
//	anti-test of: TestWhatIsMattShinesAndDarkensWet
//	added: 2026-12-24
func TestAGlossyHullKeepsItsColourWet(t *testing.T) {
	for _, gloss := range []float64{1, 1.5} {
		if keeps := (Look{Film: 1, Damp: 1}).Keeps(gloss); keeps != 1 {
			t.Errorf("at gloss %g it keeps %g", gloss, keeps)
		}
	}
	var dry Look
	gloss, index := dry.Coats(0.4, 1.6)
	if gloss != 0.4 || index != 1.6 || dry.Spreads(0, 0.3) != 0 ||
		dry.Spreads(0.1, 0.3) != 0.1 || dry.Keeps(-1) != 1 {
		t.Errorf("dry it has gloss %g and index %g", gloss, index)
	}
	if _, index := dry.Coats(0.4, 1); index != 1 {
		t.Errorf("one that bends light no more than air does bends it by %g",
			index)
	}
}

// TestAFilmLeansItsSurface
//
//	tests: Tilted
//	behaviour: the way out turns against the lean, by its slope, and what lies along it does nothing
//	anti-test of: TestAFilmNeverTurnsAwayFromWhoLooks
//	added: 2026-12-24
func TestAFilmLeansItsSurface(t *testing.T) {
	got := Tilted(maths.Up, maths.Up, maths.V(0.75, 9, 0))
	if want := maths.V(-0.6, 0.8, 0); !got.Near(want, 1e-12) {
		t.Errorf("it faces %v, not %v", got, want)
	}
}

// TestAFilmNeverTurnsAwayFromWhoLooks
//
//	tests: Tilted
//	behaviour: a lean that would hide the surface from a low look leaves it as it was
//	anti-test of: TestAFilmLeansItsSurface
//	added: 2026-12-24
func TestAFilmNeverTurnsAwayFromWhoLooks(t *testing.T) {
	low := maths.V(1, 0.1, 0).Unit()
	if got := Tilted(maths.Up, low, maths.V(0.5, 0, 0)); got != maths.Up {
		t.Errorf("it faces %v", got)
	}
}
