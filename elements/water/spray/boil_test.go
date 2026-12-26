package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// boiledBy is a boil over a geyser on still water so deep over its mouth, by a
// time in seconds, on a body that goes north so fast: the boil, how the body
// stands then, and what came up in all the quarters of a second before.
func boiledBy(when, deep, speed float64) (*Boil, Moment, []Boiled) {
	const rate = 4
	at := func(when float64) Moment {
		north := maths.V(0, 0, -1)
		return Moment{When: when, Goes: north.Scale(speed), Stands: flat(deep),
			Body: maths.Subspace{Origin: north.Scale(speed * when),
				Orientation: maths.Orientation{X: north, Y: maths.Up,
					Z: maths.XAxis}}}
	}
	boil := NewBoil([]Spout{geyser()}, wake.Seawater(0))
	var did []Boiled
	for number := 1; float64(number)/rate <= when; number++ {
		did = append(did, boil.Boils(at(float64(number-1)/rate),
			at(float64(number)/rate)))
	}
	return boil, at(when), did
}

// middling is the middle of some foam, ahead to the north, by how much of it
// there is at each place, and all of that in layers of a square metre.
func middling(did []Boiled) (ahead, all float64) {
	for _, each := range did {
		for _, one := range each.Foam {
			much := one.Layers * one.Wide * one.Wide
			ahead, all = ahead+much*one.Ahead, all+much
		}
	}
	return ahead / all, all
}

// TestAirFromUnderHeapsTheSeaUpAndWhitensIt
//
//	tests: NewBoil, Boil.Boils, Boil.heaps, Boil.Stands, Boil.Lather, Spout.upwells, Spout.whitens, upwelling.lump
//	behaviour: a submerged spout raises a bounded mound covered with foam
//	anti-test of: TestASpoutOverTheWaterHeapsNone
//	added: 2026-12-24
func TestAirFromUnderHeapsTheSeaUpAndWhitensIt(t *testing.T) {
	const deep = 4.0
	boil, now, did := boiledBy(5, deep, 0)
	raised := boil.Stands(now, did)
	if raised == nil {
		t.Fatal("nothing comes up")
	}
	// the spout is three metres to the north, and one to the east
	wide := geyser().Across/2 + opening*deep
	if high := raised.At(3, 1).Height; high < 0.2*crests*wide ||
		high > 2.5*crests*wide {
		t.Errorf("over the spout it stands at %.3f, and it is %.2f wide", high,
			wide)
	}
	if far := raised.At(3+8*wide, 1).Height; math.Abs(far) > 0.1*wide {
		t.Errorf("far off it stands at %.3f", far)
	}
	var white float64
	for _, each := range boil.Lather(now.When, did) {
		white += each.Whitens()
	}
	if across := math.Pi * wide * wide; white < across || white > 12*across {
		t.Errorf("%.2f square metres are white over a boil of %.2f", white,
			across)
	}
}

// TestASpoutOverTheWaterHeapsNone
//
//	tests: Spout.upwells, Boil.Boils, Boil.Stands, Boil.heaps
//	behaviour: the sea does not stand up under a plume, and is white only from what falls back
//	anti-test of: TestAirFromUnderHeapsTheSeaUpAndWhitensIt
//	added: 2026-12-24
func TestASpoutOverTheWaterHeapsNone(t *testing.T) {
	boil, now, did := boiledBy(4, -1, 0)
	if raised := boil.Stands(now, did); raised != nil {
		t.Errorf("it stands up to %.3f high", raised.Reach())
	}
	falls := 0
	for _, each := range did {
		for _, one := range each.Foam {
			falls++
			if one.When <= each.ended {
				t.Fatalf("at %.2f there is some that has not fallen yet",
					one.When)
			}
		}
	}
	if falls == 0 {
		t.Error("nothing that is blown up whitens the sea")
	}
}

// TestABoilLiesWhereTheAirWasLetGo
//
//	tests: Spout.upwells, Spout.whitens, Boil.middle, Boil.Stands
//	behaviour: over a body that goes on it comes up as far behind the spout as that went while it rose
//	anti-test of: TestABoilStaysOverABodyThatStands
//	added: 2026-12-24
func TestABoilLiesWhereTheAirWasLetGo(t *testing.T) {
	const speed, deep = 6.0, 8.0
	boil, now, did := boiledBy(6, deep, speed)
	one, up := geyser().upwells(now)
	spout := now.Body.Out(geyser().At)
	behind := one.at.Z - spout.Z
	if !up || behind < 0.3*speed || behind > 2*speed {
		t.Fatalf("it comes up %.2f metres behind", behind)
	}
	ahead, _ := middling(did[len(did)-1:])
	if math.Abs(-ahead-one.at.Z) > one.wide {
		t.Errorf("the last of the foam is %.2f ahead, and the boil %.2f", ahead,
			-one.at.Z)
	}
	raised := boil.Stands(now, did)
	over, at := raised.At(-one.at.Z, one.at.X).Height,
		raised.At(-spout.Z+one.wide, spout.X).Height
	if !(over > 2*math.Abs(at)) {
		t.Errorf("it stands at %.3f there and at %.3f ahead of the spout", over,
			at)
	}
}

// TestABoilStaysOverABodyThatStands
//
//	tests: Spout.upwells, Spout.whitens
//	behaviour: right over its spout, and all of its foam about that
//	anti-test of: TestABoilLiesWhereTheAirWasLetGo
//	added: 2026-12-24
func TestABoilStaysOverABodyThatStands(t *testing.T) {
	_, now, did := boiledBy(6, 8, 0)
	one, _ := geyser().upwells(now)
	if off := one.at.Sub(now.Body.Out(geyser().At)); math.Hypot(off.X,
		off.Z) != 0 {
		t.Errorf("it comes up %v off", off)
	}
	if ahead, all := middling(did); math.Abs(ahead-3) > one.wide || all == 0 {
		t.Errorf("%.2f of foam is about %.2f metres ahead, and not three", all,
			ahead)
	}
}

// TestABoilOutlastsItsSpout
//
//	tests: Spout.upwells, Boil.Boils, Boil.Lathers, Boil.Follows
//	behaviour: air continues rising after shutoff and foam persists after the last bubbles
//	anti-test of: TestTheSeaIsStillWhereABoilHasGone
//	added: 2026-12-24
func TestABoilOutlastsItsSpout(t *testing.T) {
	const done = 2 + 8 + dribbles
	boil, now, did := boiledBy(done, 20, 0)
	if geyser().blows(done) != 0 {
		t.Fatal("the spout still blows")
	}
	if _, up := geyser().upwells(now); !up {
		t.Error("nothing comes up any more")
	}
	if boil.Follows() <= 0 || boil.Lathers() < 20 {
		t.Errorf("waves are followed for %v seconds, and foam for %v",
			boil.Follows(), boil.Lathers())
	}
	if foam := boil.Lather(now.When+5, did); len(foam) == 0 {
		t.Error("five seconds on none of the foam is there")
	}
}

// TestTheSeaIsStillWhereABoilHasGone
//
//	tests: Boil.Boils, Boil.Stands, Boil.Lather
//	behaviour: before the spout begins and when its waves and its foam have gone there is none of either
//	anti-test of: TestABoilOutlastsItsSpout
//	added: 2026-12-24
func TestTheSeaIsStillWhereABoilHasGone(t *testing.T) {
	boil, now, did := boiledBy(1.75, 4, 0)
	if raised := boil.Stands(now, did); raised != nil {
		t.Errorf("before it begins the sea stands %.3f high", raised.Reach())
	}
	_, _, did = boiledBy(20, 4, 0)
	late := 20 + boil.Lathers()
	if foam := boil.Lather(late, did); len(foam) > 0 {
		t.Errorf("at %.1f seconds there are %d windows of foam", late, len(foam))
	}
	now.When = late
	if raised := boil.Stands(now, did[len(did)-4:]); raised != nil {
		t.Errorf("long after the sea stands %.3f high", raised.Reach())
	}
}
