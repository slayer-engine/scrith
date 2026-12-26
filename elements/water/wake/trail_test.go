package wake

import (
	"math"
	"testing"
)

// cameTo is where the after end of a body, so far aft of its frame's origin,
// was at a time, in its frame at another, and off to starboard of the way it
// was going by there.
func cameTo(way Way, now, then, aft, off float64) (ahead, across float64) {
	at := func(when float64) (float64, float64) {
		stood := way.At(when)
		sin, cos := math.Sincos(stood.Heading)
		return stood.East + aft*sin, stood.South - aft*cos
	}
	const moment = 1e-3
	east, south := at(then)
	nextEast, nextSouth := at(then + moment)
	went := math.Hypot(nextEast-east, nextSouth-south)
	// to starboard of going north is east, and of going east is south
	east, south = east-off*(nextSouth-south)/went,
		south+off*(nextEast-east)/went
	here := way.At(now)
	sin, cos := math.Sincos(here.Heading)
	east, south = east-here.East, south-here.South
	return east*sin - south*cos, east*cos + south*sin
}

// mostApart is how far a voyage's pattern on a way stands from a steady one,
// behind a body whose after end is aft of its origin, at the worst and as a
// share of the most the steady one stands. Each place is taken as lies says.
func mostApart(raised, steady *Raised, aft float64,
	lies func(back, off float64) (ahead, across float64)) float64 {
	var apart, most float64
	for back := 2.0; back < 26; back += 0.23 {
		for _, off := range []float64{-2, -1, 0, 1, 2} {
			ahead, across := lies(back, off)
			want := steady.At(aft-back, off).Height
			apart = math.Max(apart,
				math.Abs(raised.At(ahead, across).Height-want))
			most = math.Max(most, math.Abs(want))
		}
	}
	return apart / most
}

// TestATrailLiesAlongTheWayTheBodyCame
//
//	tests: Voyage.cameBy, Stand.sees, track.each, track.closed, trail.lying
//	behaviour: round a bend, port and starboard, the waves are as going straight
//	anti-test of: TestNoWakeLiesStraightBehindABodyThatTurned
//	added: 2026-12-23
func TestATrailLiesAlongTheWayTheBodyCame(t *testing.T) {
	const wide, speed, now, aft = 80, 3, 7, -4
	leaning := tilted(skiff(), 0.3)
	steady := raisedBy(t, leaning, speed)
	way := roundabout(wide, speed)
	raised := roundAt(t, voyageOf(t, leaning, way), now)
	// the after end goes round a little further out than the origin does
	pace := speed * math.Hypot(wide, aft) / wide
	if apart := mostApart(raised, steady, aft,
		func(back, off float64) (float64, float64) {
			return cameTo(way, now, now-back/pace, aft, off)
		}); apart > 0.15 {
		t.Errorf("along the bend it is %.3f of the waves out", apart)
	}
}

// TestNoWakeLiesStraightBehindABodyThatTurned
//
//	tests: trail.height, track.each
//	behaviour: straight astern of a body going round the waves are not its own
//	anti-test of: TestATrailLiesAlongTheWayTheBodyCame
//	added: 2026-12-23
func TestNoWakeLiesStraightBehindABodyThatTurned(t *testing.T) {
	const wide, speed, now, aft = 80, 3, 7, -4
	leaning := tilted(skiff(), 0.3)
	steady := raisedBy(t, leaning, speed)
	raised := roundAt(t, voyageOf(t, leaning, roundabout(wide, speed)), now)
	if apart := mostApart(raised, steady, aft,
		func(back, off float64) (float64, float64) {
			return aft - back, off
		}); apart < 0.4 {
		t.Errorf("astern it is only %.3f of the waves out", apart)
	}
}

// slowly is a way whose speed goes from three to 3.6 metres a second so
// slowly that it is as good as steady all along its wake, and the time at
// which it goes at 3.26.
func slowly() (way Way, at float64) {
	return eastward(0, 6000, func(at float64) float64 {
		return 3 + at/10000
	}, level), 2600
}

// TestAPatternBetweenTwoSpeedsIsThatSpeedsOwn
//
//	tests: lane.drawn, trail.lanes, trail.height
//	behaviour: between two stations' speeds it is within a sixth of its own
//	anti-test of: TestTwoSpeedsWavesLaidAsTheyAreDoNotAgree
//	added: 2026-12-23
func TestAPatternBetweenTwoSpeedsIsThatSpeedsOwn(t *testing.T) {
	way, at := slowly()
	voyage := voyageOf(t, skiff(), way)
	raised, own := roundAt(t, voyage, at), raisedBy(t, skiff(), 3.26)
	if goes := voyage.between(at); goes.share < 0.3 || goes.share > 0.7 {
		t.Fatalf("it is not between two stations: %+v", goes)
	}
	if apart := mostApart(raised, own, -4,
		func(back, off float64) (float64, float64) {
			return -4 - back, off
		}); apart > 0.16 {
		t.Errorf("it is %.3f of the waves out", apart)
	}
}

// TestTwoSpeedsWavesLaidAsTheyAreDoNotAgree
//
//	tests: Raised.At
//	behaviour: half of each speed's pattern is far from the one between them
//	anti-test of: TestAPatternBetweenTwoSpeedsIsThatSpeedsOwn
//	added: 2026-12-23
func TestTwoSpeedsWavesLaidAsTheyAreDoNotAgree(t *testing.T) {
	slower, faster := raisedBy(t, skiff(), 3), raisedBy(t, skiff(), 3.55)
	own := raisedBy(t, skiff(), 3.26)
	var apart, most float64
	for back := 2.0; back < 26; back += 0.23 {
		half := (slower.At(-4-back, 0).Height +
			faster.At(-4-back, 0).Height) / 2
		want := own.At(-4-back, 0).Height
		apart = math.Max(apart, math.Abs(half-want))
		most = math.Max(most, math.Abs(want))
	}
	if apart < 0.35*most {
		t.Errorf("they are only %.3f of the waves out", apart/most)
	}
}

// TestABendTooTightForItsWakeShowsNoneInsideIt
//
//	tests: smoothly, trail.height
//	behaviour: at the middle of the circle it goes round there are no waves
//	anti-test of: TestABodyThatComesRoundMeetsItsOwnWaves
//	added: 2026-12-23
func TestABendTooTightForItsWakeShowsNoneInsideIt(t *testing.T) {
	const wide = 6
	// its after end half a metre before its origin, so that the middle of the
	// circle is astern of it
	faces := skiff()
	for index := range faces {
		for corner := range faces[index] {
			faces[index][corner].X += 4.5
		}
	}
	raised := roundAt(t, voyageOf(t, faces, roundabout(wide, 3)), 40)
	var most float64
	for back := 1.0; back < 6; back += 0.1 {
		most = math.Max(most, math.Abs(raised.At(-back, -1).Height))
	}
	// what is left there is the little that stands abeam of the body itself
	if got := raised.At(0, wide).Height; most < 0.05 ||
		math.Abs(got) > most/10 {
		t.Errorf("in the middle the water stands %v, and outside %v", got,
			most)
	}
}

// besides is every part of a track that a place lies beside.
func besides(came *track, ahead, across float64) []beside {
	var all []beside
	came.each(ahead, across, func(one beside) { all = append(all, one) })
	return all
}

// TestABodyThatComesRoundMeetsItsOwnWaves
//
//	tests: track.each, track.from, trail.height
//	behaviour: before a body a lap on, its track passes by a second time
//	anti-test of: TestABendTooTightForItsWakeShowsNoneInsideIt
//	added: 2026-12-23
func TestABodyThatComesRoundMeetsItsOwnWaves(t *testing.T) {
	const wide = 20
	voyage := voyageOf(t, skiff(), roundabout(wide, 3))
	lap := 2 * math.Pi * math.Hypot(wide, 4)
	came := voyage.cameBy(0, -4, 1.2*lap)
	// two metres before its origin, where its after end will be in time
	ahead, across := cameTo(roundabout(wide, 3), 0, 2, -4, 0)
	all := besides(came, ahead, across)
	if len(all) != 2 || all[0].back >= 0 || all[1].back < 0.8*lap ||
		math.Abs(all[1].off) > 0.01 {
		t.Fatalf("it lies beside %+v", all)
	}
	raised := roundAt(t, voyage, 0)
	alone := raisedBy(t, skiff(), 3).At(ahead, across).Height
	if with := raised.At(ahead, across).Height; math.Abs(with-alone) < 1e-4 {
		t.Errorf("the water there stands %v, as with no lap before it", with)
	}
}

// TestPastATracksEndItRunsStraightOn
//
//	tests: track.closed, track.mark, Voyage.cameBy, track.add, passing.toward
//	behaviour: past the furthest mark, places are as far on and as far out
//	anti-test of: TestBesideABodyItsTrackIsTheLineItPoints
//	added: 2026-12-23
func TestPastATracksEndItRunsStraightOn(t *testing.T) {
	way := roundabout(400, 3)
	came := voyageOf(t, skiff(), way).cameBy(0, -4, 30)
	last := len(came.when) - 1
	far := float64(last) * came.step
	if far < 29 || far > 30 {
		t.Fatalf("it is followed for %.2f metres", far)
	}
	const on, out = 5.0, 1.5
	ahead := came.ahead[last] + on*came.back[last] + out*came.out[last]
	across := came.across[last] + on*came.out[last] - out*came.back[last]
	all := besides(came, ahead, across)
	if len(all) != 1 || math.Abs(all[0].back-far-on) > 0.01 ||
		math.Abs(all[0].off-out) > 0.01 || math.Abs(all[0].room-1) > 0.01 {
		t.Errorf("past the end at %.3f it lies beside %+v", far, all)
	}
}

// TestBesideABodyItsTrackIsTheLineItPoints
//
//	tests: track.each, track.turned, track.eased
//	behaviour: on a bend a place beside it or before it is just where it is
//	anti-test of: TestPastATracksEndItRunsStraightOn
//	added: 2026-12-23
func TestBesideABodyItsTrackIsTheLineItPoints(t *testing.T) {
	came := voyageOf(t, skiff(), roundabout(60, 3)).cameBy(0, -4, 30)
	for _, ahead := range []float64{-3.99, -2, 0, 7} {
		for _, across := range []float64{-9, 0, 2.5} {
			all := besides(came, ahead, across)
			if want := (beside{-4 - ahead, across, 1}); len(all) != 1 ||
				all[0] != want {
				t.Errorf("%v, %v lies beside %+v", ahead, across, all)
			}
		}
	}
}
