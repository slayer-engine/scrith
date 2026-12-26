package wake

import (
	"math"
	"slices"
	"testing"
)

// pan is the bottom of a flat square pan as water feels it, that is so broad
// and so far under at a place, in eighty-one pieces.
func pan(ahead, across, broad, deep float64) []Press {
	const along = 9
	var made []Press
	for piece := range along * along {
		aside := func(index int) float64 {
			return broad * ((float64(index)+0.5)/along - 0.5)
		}
		made = append(made, Press{Ahead: ahead + aside(piece%along),
			Across: across + aside(piece/along), Deep: deep,
			Below: broad * broad / (along * along)})
	}
	return made
}

// poolOf is a pool of still water about a body so long.
func poolOf(t *testing.T, long float64) *Pool {
	t.Helper()
	pool, err := NewPool(long, Seawater(0))
	if err != nil {
		t.Fatal(err)
	}
	return pool
}

// lifted is the water of a pool some seconds after a pan was lifted out of its
// middle, all at once.
func lifted(pool *Pool, broad, deep, seconds float64) *Raised {
	const blink = 0.001
	return pool.Stands(seconds, 0, 0, 10, []Taken{
		pool.Takes(-blink, 0, 0, pan(0, 0, broad, deep), nil),
		pool.Takes(blink, 0, 0, nil, nil)})
}

// foremost is how far from the middle the first crest is that a look from the
// outside in meets, one way or the other, and not a mere hair of one.
func foremost(raised *Raised, across bool) float64 {
	const step, hair = 0.01, 0.02
	height := func(far float64) float64 {
		if across {
			return raised.At(0, far).Height
		}
		return raised.At(far, 0).Height
	}
	for far := 5.5; far > step; far -= step {
		if here := height(far); here > hair*raised.Reach() &&
			here > height(far+step) && here >= height(far-step) {
			return far
		}
	}
	return 0
}

// TestAHoleRunsOutInRingsAsWaterCarriesThem
//
//	tests: NewPool, Pool.Takes, Pool.room, Pool.Stands, Pool.sums, Pool.heights
//	behaviour: its rings are round, and in twice the time the first is four times as far, by Cauchy and Poisson
//	anti-test of: TestABodyThatStandsStillRaisesNothing
//	added: 2026-12-24
func TestAHoleRunsOutInRingsAsWaterCarriesThem(t *testing.T) {
	pool := poolOf(t, 1)
	// a pan is broader than a point, which the law is for, and that tells while
	// the ring is near it
	const broad, deep, soon = 0.15, 0.1, 1.25
	near, far := lifted(pool, broad, deep, soon),
		lifted(pool, broad, deep, 2*soon)
	one, other := foremost(near, false), foremost(far, false)
	if times := other / one; math.Abs(times-4) > 0.2 {
		t.Errorf("the first ring is %.2f and then %.2f metres out, %.2f "+
			"times as far", one, other, times)
	}
	if aside := foremost(far, true); math.Abs(aside-other) > 0.05 {
		t.Errorf("it is %.2f metres out one way and %.2f the other", other,
			aside)
	}
	if near.Reach() < far.Reach() {
		t.Errorf("it stands %.4f high and then %.4f", near.Reach(),
			far.Reach())
	}
}

// driven is a pool some seconds after a pan was driven down into it at three
// metres a second for a quarter of one, with the water open behind it, and then
// taken away: how high the water stands in the middle, and highest round it.
func driven(t *testing.T, seconds float64) (middle, round float64) {
	t.Helper()
	const rate, pace, goes, broad = 24, 3, 6, 0.5
	pool := poolOf(t, 1)
	past := []Taken{pool.Takes(0, 0, 0, nil, nil)}
	for moment := 1; moment <= int(math.Round(seconds*rate)); moment++ {
		at := float64(moment) / rate
		if moment > goes {
			past = append(past, pool.Takes(at, 0, 0, nil, nil))
			continue
		}
		down := pan(0, 0, broad, pace*at)
		past = append(past, pool.Takes(at, 0, 0, down, down))
	}
	raised := pool.Stands(seconds, 0, 0, pace, past)
	for far := broad; far < 2; far += 0.01 {
		round = math.Max(round, raised.At(far, 0).Height)
	}
	return raised.At(0, 0).Height, round
}

// TestWaterStandsOpenBehindWhatIsDrivenIntoIt
//
//	tests: Pool.Takes, Pool.room, Pool.sums
//	behaviour: while a hole is held open the water has it in its middle, and stands up round it
//	anti-test of: TestWaterStandsUpWhereAHoleHasShut
//	added: 2026-12-24
func TestWaterStandsOpenBehindWhatIsDrivenIntoIt(t *testing.T) {
	if middle, round := driven(t, 0.25); middle > -0.1 || round < 0.005 {
		t.Errorf("in the middle it stands at %.3f, and round that at %.3f",
			middle, round)
	}
}

// TestWaterStandsUpWhereAHoleHasShut
//
//	tests: Pool.Takes, Pool.sums
//	behaviour: some tenths of a second after a hole has shut the water stands over the mean there
//	anti-test of: TestWaterStandsOpenBehindWhatIsDrivenIntoIt
//	added: 2026-12-24
func TestWaterStandsUpWhereAHoleHasShut(t *testing.T) {
	highest := 0.0
	for _, seconds := range []float64{0.5, 0.625, 0.75} {
		middle, _ := driven(t, seconds)
		highest = math.Max(highest, middle)
	}
	if highest < 0.05 {
		t.Errorf("it stands no higher than %.3f", highest)
	}
}

// TestABodyThatStandsStillRaisesNothing
//
//	tests: Pool.Stands, Pool.sums, Pool.heights, Pool.room
//	behaviour: stationary and airborne bodies leave the water flat
//	anti-test of: TestAHoleRunsOutInRingsAsWaterCarriesThem
//	added: 2026-12-24
func TestABodyThatStandsStillRaisesNothing(t *testing.T) {
	pool := poolOf(t, 1)
	var stood, flew []Taken
	for moment := range 5 {
		at := float64(moment) / 24
		stood = append(stood, pool.Takes(at, 0, 0, pan(0.4, -0.2, 1, 0.5),
			nil))
		flew = append(flew, pool.Takes(at, 0, 0, pan(3*at, 0, 1, -0.2), nil))
	}
	for name, past := range map[string][]Taken{"round it": stood,
		"under it": flew} {
		if raised := pool.Stands(4.0/24, 0, 0, 3, past); !raised.Flat() {
			t.Errorf("%s the water goes %v metres from the mean", name,
				raised.Reach())
		}
	}
}

// TestAHoleIsAsLargeAsWhatLeftIt
//
//	tests: Pool.Takes, Pool.room, Pool.Stands
//	behaviour: a lifted pan leaves a cavity matching its depth and volume without its lid
//	anti-test of: TestAPoolForgetsWhatWasLongAgoOrFarOff
//	added: 2026-12-24
func TestAHoleIsAsLargeAsWhatLeftIt(t *testing.T) {
	const broad, deep, step = 1.0, 0.1, 0.02
	pool := poolOf(t, 1)
	bare := pool.Takes(0, 0, 0, pan(0, 0, broad, deep), nil)
	lidded := pool.Takes(0, 0, 0, append(pan(0, 0, broad, -0.5),
		pan(0, 0, broad, deep)...), nil)
	if !slices.Equal(bare.parts, lidded.parts) {
		t.Error("with a lid over the water a pan takes up other room in it")
	}
	raised := lifted(pool, broad, deep, 0.001)
	if middle := raised.At(0, 0).Height; middle > -0.8*deep ||
		middle < -1.1*deep {
		t.Errorf("in its middle the water stands at %.3f", middle)
	}
	var room float64
	for ahead := -1.5; ahead < 1.5; ahead += step {
		for across := -1.5; across < 1.5; across += step {
			room -= raised.At(ahead, across).Height * step * step
		}
	}
	if want := broad * broad * deep; math.Abs(room-want) > 0.1*want {
		t.Errorf("the hole holds %.4f cubic metres, not %.4f", room, want)
	}
}

// TestAPoolForgetsWhatWasLongAgoOrFarOff
//
//	tests: Pool.sums, Pool.Follows
//	behaviour: old and boundary cavities contribute no returning waves
//	anti-test of: TestAHoleIsAsLargeAsWhatLeftIt
//	added: 2026-12-24
func TestAPoolForgetsWhatWasLongAgoOrFarOff(t *testing.T) {
	pool := poolOf(t, 1)
	if late := lifted(pool, 1, 0.1, pool.Follows()+0.1); late.Reach() > 0 {
		t.Errorf("past its time it stands %v high", late.Reach())
	}
	const off = 8.1
	past := []Taken{pool.Takes(-0.1, off, 0, pan(off, 0, 1, 0.1), nil),
		pool.Takes(0, off, 0, nil, nil)}
	if far := pool.Stands(0.3, 0, 0, 10, past); !far.Flat() {
		t.Errorf("%v metres off it stands %v high", off, far.Reach())
	}
	if there := pool.Stands(0.3, off, 0, 10, past); there.Flat() {
		t.Error("round the place itself it stands nowhere")
	}
}

// gone is where a body was all along a way: four metres north, and then east
// as far as it has gone by now, a hand's breadth at a time.
func gone(far float64) (ahead, across float64, past []Taken) {
	const turns, hand = 4.0, 0.1
	for way := 0.0; way <= far+hand/2; way += hand {
		ahead, across = math.Min(way, turns), math.Max(0, way-turns)
		past = append(past, Taken{when: way, ahead: ahead, across: across})
	}
	return ahead, across, past
}

// TestAPoolTrailsTheBodyItIsOf
//
//	tests: Pool.behind, Pool.Stands
//	behaviour: its middle is a length and a half behind, on the way the body came, round a corner too
//	anti-test of: TestAPoolStaysAboutABodyThatStays
//	added: 2026-12-24
func TestAPoolTrailsTheBodyItIsOf(t *testing.T) {
	pool := poolOf(t, 2)
	for far, want := range map[float64][2]float64{8: {4, 1},
		5: {4 - math.Sqrt(8), 0}, 3.5: {0.5, 0}} {
		ahead, across, past := gone(far)
		aft, port := pool.behind(ahead, across, past)
		if math.Hypot(aft-want[0], port-want[1]) > 0.01 {
			t.Errorf("%v metres on it is at %.3f and %.3f, not at %.3f", far,
				aft, port, want)
		}
	}
}

// TestAPoolStaysAboutABodyThatStays
//
//	tests: Pool.behind, Pool.Stands
//	behaviour: the pool stays anchored until the body moves one and a half lengths
//	anti-test of: TestAPoolTrailsTheBodyItIsOf
//	added: 2026-12-24
func TestAPoolStaysAboutABodyThatStays(t *testing.T) {
	pool := poolOf(t, 2)
	ahead, across, past := gone(2.5)
	if aft, port := pool.behind(ahead, across, past); aft != 0 || port != 0 {
		t.Errorf("two and a half metres on it is at %v and %v", aft, port)
	}
	if aft, port := pool.behind(3, -7, nil); aft != 3 || port != -7 {
		t.Errorf("of a body at 3 and -7 it is at %v and %v", aft, port)
	}
}

// TestAPoolIsAsLargeAsItsBody
//
//	tests: NewPool, Pool.Follows, Pool.Apart
//	behaviour: pool size and history scale with the body subject to a minimum size
//	anti-test of: TestAPoolIsOfNoBodyWithoutALength
//	added: 2026-12-24
func TestAPoolIsAsLargeAsItsBody(t *testing.T) {
	stone, one, ten := poolOf(t, 0.1), poolOf(t, leastPool),
		poolOf(t, 10*leastPool)
	if stone.step != one.step || stone.Follows() != one.Follows() {
		t.Errorf("a stone's is %v metres a sample, not %v", stone.step,
			one.step)
	}
	longer := math.Sqrt(10)
	if math.Abs(ten.step/one.step-10) > 1e-9 ||
		math.Abs(ten.Follows()/one.Follows()-longer) > 1e-9 ||
		math.Abs(ten.Apart()/one.Apart()-longer) > 1e-9 {
		t.Errorf("ten times the body has %.2f of the pool, for %.2f of the "+
			"time, looked at every %.2f", ten.step/one.step,
			ten.Follows()/one.Follows(), ten.Apart()/one.Apart())
	}
	if apart := one.Apart(); apart < 1.0/24 || apart > 1.0/12 {
		t.Errorf("a dolphin's is looked at every %.4f seconds", apart)
	}
}

// TestAPoolIsOfNoBodyWithoutALength
//
//	tests: NewPool
//	behaviour: a length of nought, under it, without end or no number at all is refused
//	anti-test of: TestAPoolIsAsLargeAsItsBody
//	added: 2026-12-24
func TestAPoolIsOfNoBodyWithoutALength(t *testing.T) {
	for _, long := range []float64{0, -1, math.Inf(1), math.NaN()} {
		if _, err := NewPool(long, Seawater(0)); err == nil {
			t.Errorf("a body %v metres long has a pool", long)
		}
	}
}
