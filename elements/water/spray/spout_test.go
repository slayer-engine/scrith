package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// geyser is a spout ten metres high that blows from two seconds on for eight.
func geyser() Spout {
	return Spout{At: maths.V(3, 0, 1), Across: 0.4, High: 10, From: 2, For: 8}
}

// spouted is what a spout throws in a twenty-fourth of a second up to a time,
// on a body that stands still with so much still water over the spout's mouth.
func spouted(one Spout, when, deep float64) []Jet {
	at := func(when float64) Moment {
		return Moment{When: when, Stands: flat(deep)}
	}
	return one.Throws(at(when-1.0/24), at(when))
}

// topOf is how fast the fastest of some jets goes up, and how much area of
// drops there is in all of them.
func topOf(jets []Jet) (up, faces float64) {
	for _, one := range jets {
		up, faces = math.Max(up, one.way.Y), faces+one.faces
	}
	return up, faces
}

// TestASpoutGoesAsHighAsItSays
//
//	tests: upward, Spout.Throws, Jet.gusting, Spout.gives, Spout.Lives
//	behaviour: the fastest jet reaches the specified height within a tenth and is tracked until landing
//	anti-test of: TestWaterOverASpoutHoldsItDown
//	added: 2026-12-24
func TestASpoutGoesAsHighAsItSays(t *testing.T) {
	for _, high := range []float64{0.5, 3, 10, 40} {
		quick, highest, down := upward(high), 0.0, 0.0
		for seconds := 0.0; seconds < 12; seconds += 0.05 {
			at := flown(0, maths.Vec{}, maths.V(0, quick, 0), maths.Vec{},
				blown.grips, 99, seconds)
			highest = math.Max(highest, at.Y)
			if at.Y > 0 {
				down = seconds
			}
		}
		near(t, "how high it goes", highest, high, 0.1)
		if lives := (Spout{High: high}).Lives(); lives < math.Min(down,
			lasting-0.1) {
			t.Errorf("%v metres: it is followed for %.2f seconds of %.2f",
				high, lives, down)
		}
	}
	one := geyser()
	one.For = math.Inf(1) // so that it blows alike all the time
	up, _ := topOf(spouted(one, 4, 0))
	near(t, "its fastest", up, upward(10), 0.1)
	const whiles = 4000
	var faces float64
	for index := range whiles {
		_, puff := topOf(spouted(one, 4+float64(index)/24, 0))
		faces += puff / whiles
	}
	near(t, "its drops on the mean", faces, laden*one.gives()/24, 0.05)
	if fast := upward(1e6); fast != (brakeSteps-1)*brakeStep {
		t.Errorf("no spout is so high, and it goes %v", fast)
	}
}

// TestWaterOverASpoutHoldsItDown
//
//	tests: Spout.Throws
//	behaviour: submergence broadens and slows a spout until it cannot break the surface
//	anti-test of: TestASpoutGoesAsHighAsItSays
//	added: 2026-12-24
func TestWaterOverASpoutHoldsItDown(t *testing.T) {
	one := geyser()
	free, _ := topOf(spouted(one, 4, 0))
	jets := spouted(one, 4, 1)
	held, _ := topOf(jets)
	if !(held > 0.3*free && held < 0.9*free) {
		t.Errorf("it goes up at %.2f metres a second, and free at %.2f", held,
			free)
	}
	for _, jet := range jets {
		near(t, "how high it leaves from", jet.from.Y, 1, 1e-9)
		near(t, "how wide", jet.along.Len(), one.Across+2*opening, 1e-9)
	}
	if deep := spouted(one, 4, through*one.High); len(deep) > 0 {
		t.Errorf("%d jets come through %.1f metres", len(deep),
			through*one.High)
	}
}

// TestASpoutBlowsForItsTime
//
//	tests: Spout.blows
//	behaviour: all it has soon after it begins, less and less till its time is up, and a last dribble
//	anti-test of: TestASpoutOutOfItsTimeThrowsNone
//	added: 2026-12-24
func TestASpoutBlowsForItsTime(t *testing.T) {
	one := geyser()
	soon, late, after := one.blows(2+wakens), one.blows(9.9), one.blows(11.5)
	if !(soon > 0.9 && late < 0.65 && late > 0.5 && after > 0 &&
		after < late) {
		t.Errorf("it blows %.2f, then %.2f and at last %.2f", soon, late, after)
	}
	first, _ := topOf(spouted(one, 3, 0))
	last, _ := topOf(spouted(one, 11.5, 0))
	if !(last > 0 && last < first) {
		t.Errorf("it goes up at %.2f metres a second, and at last at %.2f",
			first, last)
	}
}

// TestASpoutOutOfItsTimeThrowsNone
//
//	tests: Spout.blows, Spout.Throws
//	behaviour: none before it begins nor when the last has gone, and one that is told no time does not hang
//	anti-test of: TestASpoutBlowsForItsTime
//	added: 2026-12-24
func TestASpoutOutOfItsTimeThrowsNone(t *testing.T) {
	one := geyser()
	for _, when := range []float64{0, 2, 10 + dribbles, 60} {
		if jets := spouted(one, when, 0); len(jets) > 0 {
			t.Errorf("at %v seconds it throws %d jets", when, len(jets))
		}
	}
	one.For = 0
	if share := one.blows(3); !(share >= 0 && share <= 1) {
		t.Errorf("one with no time blows %v", share)
	}
}

// slice is how high each of the slices of a plume is that upright has, in
// metres.
const slice = 1.0

// upright is how much area of drops there is in each slice of what a spout has
// in the air at a time, from the water up, after so much is done to each of its
// jets.
func upright(one Spout, now float64, does func(*Jet)) []float64 {
	round := open()
	round.Now, round.Stands = now, flat(0)
	var whiles []While
	for age := range int(one.Lives() * 24) {
		when := now - float64(age)/24
		jets := spouted(one, when, 0)
		for index := range jets {
			does(&jets[index])
		}
		whiles = append(whiles, While{Jets: jets, Began: when - 1.0/24,
			Ended: when})
	}
	cloud := NewCloud(whiles, round, grain)
	made := make([]float64, int(1.3*one.High/slice))
	cell := cloud.step * cloud.step * cloud.step
	cloud.each(func(x, y, z int, thick float64) {
		at := int(cloud.middle(x, y, z).Y / slice)
		if at >= 0 && at < len(made) {
			made[at] += thick * cell
		}
	})
	return made
}

// ragged is how much more or less there is in a slice of a plume's middle than
// there is on the mean of many moments, as a share of that, after so much is
// done to each of its jets.
func ragged(does func(*Jet)) (off float64) {
	const moments, from, to = 12, 2, 8
	one := geyser()
	one.For = math.Inf(1) // so that it blows alike all the time
	var plumes [moments][]float64
	inParallel(moments, func(index int) {
		plumes[index] = upright(one, 5+0.31*float64(index), does)
	})
	for at := from; at < to; at++ {
		var mean float64
		for _, each := range plumes {
			mean += each[at] / moments
		}
		for _, each := range plumes {
			off += math.Abs(each[at]/mean-1) / (moments * (to - from))
		}
	}
	return off
}

// TestASpoutsPlumeIsInPuffs
//
//	tests: Jet.gusting, airs.sooner, airs.holds
//	behaviour: pulsed jets vary more in local density than identical jets
//	anti-test of: TestAPuffGoesOnFromFrameToFrame
//	added: 2026-12-24
func TestASpoutsPlumeIsInPuffs(t *testing.T) {
	puffs, steam := ragged(asItIs), ragged(func(one *Jet) {
		one.faces = 1
		one.air.ragged = 0
	})
	if puffs < 0.14 || puffs < 1.3*steam {
		t.Errorf("from moment to moment it differs by %.3f, and let go of "+
			"evenly by %.3f", puffs, steam)
	}
}

// asItIs does nothing to a jet.
func asItIs(*Jet) {}

// TestAPuffGoesOnFromFrameToFrame
//
//	tests: Jet.gusting, Spout.Throws
//	behaviour: a twenty-fourth of a second on the plume is much as it was, and half a second on another
//	anti-test of: TestASpoutsPlumeIsInPuffs
//	added: 2026-12-24
func TestAPuffGoesOnFromFrameToFrame(t *testing.T) {
	apart := func(one, other []float64) (sum float64) {
		for at := range one {
			sum += math.Abs(one[at] - other[at])
		}
		return sum
	}
	first := upright(geyser(), 5, asItIs)
	soon, later := apart(first, upright(geyser(), 5+1.0/24, asItIs)),
		apart(first, upright(geyser(), 5.5, asItIs))
	if soon == 0 || soon > 0.7*later {
		t.Errorf("in a frame it changes by %.2f square metres, and in half a "+
			"second by %.2f", soon, later)
	}
}

// TestBlownWaterIsMostlyMist
//
//	tests: airs.breaks
//	behaviour: the same drops as in a sheet and as much water, and more than twice as much of it in the smallest
//	anti-test of: TestWaterThatRunsOffIsNoMist
//	added: 2026-12-24
func TestBlownWaterIsMostlyMist(t *testing.T) {
	sheet, mist := thin.breaks(), blown.breaks()
	var all float64
	for index, one := range mist {
		all += one.share
		if one.across != sheet[index].across {
			t.Errorf("size %d is %v across, and %v in a sheet", index,
				one.across, sheet[index].across)
		}
	}
	near(t, "all of it", all, 1, 1e-9)
	if last := len(sheet) - 1; mist[last].share < 2*sheet[last].share {
		t.Errorf("%.2f of it is mist, and of a sheet %.2f", mist[last].share,
			sheet[last].share)
	}
}

// TestWaterThatRunsOffIsNoMist
//
//	tests: airs.breaks
//	behaviour: all of it is in the largest drops
//	anti-test of: TestBlownWaterIsMostlyMist
//	added: 2026-12-24
func TestWaterThatRunsOffIsNoMist(t *testing.T) {
	if sizes := running.breaks(); len(sizes) != 1 || sizes[0].share != 1 ||
		sizes[0].across != thin.breaks()[0].across {
		t.Errorf("it is in drops of %+v", sizes)
	}
}
