package arid

import (
	"math"
	"sync"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// plankBody is a sharp-ended plank three metres long, half a metre deep and
// off its middle line. It is worked out once.
var plankBody = sync.OnceValues(func() (*wake.Body, error) {
	outline := []maths.Vec{{X: 1.5}, {X: 0, Z: 0.3}, {X: -1.5},
		{X: 0, Z: -0.1}}
	var faces []wake.Face
	for index, one := range outline {
		other := outline[(index+1)%len(outline)]
		low, high := maths.V(0, -0.5, 0), maths.V(0, 0.5, 0)
		faces = append(faces,
			wake.Face{one.Add(low), other.Add(low), other.Add(high)},
			wake.Face{one.Add(low), other.Add(high), one.Add(high)},
			wake.Face{outline[0].Add(low), one.Add(low), other.Add(low)})
	}
	return wake.NewBody(faces)
})

// planked is the plank's pattern at two and a half metres a second, with no
// foam. It is worked out once.
var planked = sync.OnceValues(func() (*wake.Raised, error) {
	body, err := plankBody()
	if err != nil {
		return nil, err
	}
	return body.Raise(2.5, wake.Water{})
})

// plank is the plank's pattern, for a test that needs one.
func plank(t *testing.T) *wake.Raised {
	t.Helper()
	raised, err := planked()
	if err != nil {
		t.Fatal(err)
	}
	return raised
}

// stillSea is a sea with no waves of its own.
func stillSea(t *testing.T) *Sea {
	t.Helper()
	field := &oceantex.Field{N: 2, Extent: 8, Height: make([]float64, 4),
		SlopeX: make([]float64, 4), SlopeY: make([]float64, 4)}
	sea, err := seaOf([]oceantex.WaveCascade{{Field: field, Reach: 1}})
	if err != nil {
		t.Fatal(err)
	}
	return sea
}

// crossedBy is a sea with one passage laid on it.
func crossedBy(t *testing.T, sea *Sea, passage Passage) *Sea {
	t.Helper()
	made, err := sea.Crossed(passage)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestSeaCarriesABodysWavesTheWayItGoes
//
//	tests: Sea.Crossed, Sea.Passages, Passage.rise, Passage.course
//	behaviour: going east or north, ahead and starboard fall where they should
//	anti-test of: TestSeaFarFromABodyIsAsItWas
//	added: 2026-12-23
func TestSeaCarriesABodysWavesTheWayItGoes(t *testing.T) {
	raised, sea := plank(t), fixtureSea(t)
	const east, south = 40.0, -25.0
	for name, each := range map[string]struct {
		heading     float64
		east, south func(ahead, starboard float64) float64
	}{
		"north": {0, func(_, starboard float64) float64 { return starboard },
			func(ahead, _ float64) float64 { return -ahead }},
		"east": {math.Pi / 2,
			func(ahead, _ float64) float64 { return ahead },
			func(_, starboard float64) float64 { return starboard }},
	} {
		crossed := crossedBy(t, sea, Passage{Raised: raised, East: east,
			South: south, Heading: each.heading})
		if len(crossed.Passages()) != 1 {
			t.Fatalf("%s: %d passages", name, len(crossed.Passages()))
		}
		for index := range 60 {
			ahead, starboard := 2-0.4*float64(index), 0.8+0.05*float64(index)
			at, on := east+each.east(ahead, starboard),
				south+each.south(ahead, starboard)
			got := crossed.height(at, on) - sea.height(at, on)
			want := raised.At(ahead, starboard).Height
			if math.Abs(got-want) > 1e-9 {
				t.Fatalf("%s: %.1f ahead and %.1f to starboard stands "+
					"%.5f, not %.5f", name, ahead, starboard, got, want)
			}
		}
	}
}

// TestSeaFarFromABodyIsAsItWas
//
//	tests: Sea.Crossed, Sea.raised
//	behaviour: beyond the pattern's edge heights and slopes are the sea's own
//	anti-test of: TestSeaCarriesABodysWavesTheWayItGoes
//	added: 2026-12-23
func TestSeaFarFromABodyIsAsItWas(t *testing.T) {
	sea := fixtureSea(t)
	crossed := crossedBy(t, sea, Passage{Raised: plank(t), Heading: 1})
	for index := range 50 {
		east, south := 900+17.3*float64(index), -400-31.1*float64(index)
		point := maths.V(east, 0, south)
		if crossed.height(east, south) != sea.height(east, south) ||
			crossed.Normal(point) != sea.Normal(point) {
			t.Fatalf("at %.1f, %.1f the sea is changed", east, south)
		}
	}
}

// TestCrossedSeaLeansAsItsHeightClimbs
//
//	tests: Sea.Normal, Sea.Seen, Sea.slopeWithin, Sea.whole
//	behaviour: over still water the normal is the pattern's own slope
//	anti-test of: TestCrossedRefusesWhatItCannotLay
//	added: 2026-12-23
func TestCrossedSeaLeansAsItsHeightClimbs(t *testing.T) {
	sea := crossedBy(t, stillSea(t), Passage{Raised: plank(t), East: 3,
		South: 4, Heading: 0.7})
	const reach = 1e-5
	for index := range 80 {
		east, south := 3-0.31*float64(index), 4+0.23*float64(index)+0.6
		eastward := (sea.height(east+reach, south) -
			sea.height(east-reach, south)) / (2 * reach)
		southward := (sea.height(east, south+reach) -
			sea.height(east, south-reach)) / (2 * reach)
		want := maths.V(-eastward, 1, -southward).Unit()
		point := above(sea, east, south)
		seen, _ := sea.Seen(point, point.Sub(down), seenNear)
		if !sea.Normal(point).Near(want, 1e-4) || !seen.Near(want, 1e-4) {
			t.Fatalf("at %.2f, %.2f it leans %v, seen %v, and climbs as "+
				"%v", east, south, sea.Normal(point), seen, want)
		}
	}
}

// TestCrossedRefusesWhatItCannotLay
//
//	tests: Sea.Crossed, Passage.sound
//	behaviour: no pattern, a place that is no number and a surf are refused
//	anti-test of: TestCrossedSeaLeansAsItsHeightClimbs
//	added: 2026-12-23
func TestCrossedRefusesWhatItCannotLay(t *testing.T) {
	raised := plank(t)
	for name, passage := range map[string]Passage{"no pattern": {},
		"no place": {Raised: raised, East: math.NaN()},
		"no way":   {Raised: raised, Heading: math.Inf(1)}} {
		if _, err := fixtureSea(t).Crossed(passage); err == nil {
			t.Errorf("a passage with %s was laid", name)
		}
	}
	surfed := fixtureSea(t)
	surfed.surf = &surf{}
	if _, err := surfed.Crossed(); err == nil {
		t.Error("a passage was laid on a surf")
	}
}

// TestCrossedSeaIsMetWhereSteppingMeetsIt
//
//	tests: Sea.Crossed, Sea.Hit
//	behaviour: rays skimming in over the pattern meet it no later than steps do
//	anti-test of: TestCrossedSeaSteppedByTheOpenSeasBoundIsCrossed
//	added: 2026-12-23
func TestCrossedSeaIsMetWhereSteppingMeetsIt(t *testing.T) {
	sea := crossedBy(t, stillSea(t), Passage{Raised: plank(t)})
	var met int
	for index := range 60 {
		turn := 0.1 * float64(index)
		ray := maths.Ray{At: maths.V(-9*math.Cos(turn), 0.3,
			4-9*math.Sin(turn)),
			Dir: maths.V(math.Cos(turn), -0.03, math.Sin(turn))}
		wanted, found := brute(sea, ray, 30, 0.002)
		along, hit := sea.Hit(ray, 0, 1e3)
		if found && (!hit || along > wanted+0.002) {
			t.Fatalf("ray %d: met %t at %.4f, stepping at %.4f", index,
				hit, along, wanted)
		}
		if found && math.Abs(ray.Point(wanted).Y) > 0.002 {
			met++
		}
	}
	if met == 0 {
		t.Fatal("no ray met a wave")
	}
}

// TestPackedSeaSaysWhatGoesOnInIt
//
//	tests: Sea.Pack, Sea.climbs, Sea.parts, bandReach, Passage.In
//	behaviour: with a body it packs the passage, and reaches and climbs by band
//	anti-test of: TestPackedSeaOfWavesAloneSaysNothingMore
//	added: 2026-12-23
func TestPackedSeaSaysWhatGoesOnInIt(t *testing.T) {
	sea := crossedBy(t, fixtureSea(t), Passage{Raised: plank(t), East: 5,
		South: 6, Heading: math.Pi / 2})
	packed := sea.Pack()
	if packed.Live == nil || len(packed.Live.Passages) != 1 ||
		packed.Reach != sea.reach || packed.Steepest != sea.steepest {
		t.Fatalf("packed %+v", packed.Live)
	}
	reach := plank(t).Reach()
	for _, each := range packed.Live.Reaches {
		reach += each
	}
	if math.Abs(reach-packed.Reach) > 1e-9 {
		t.Errorf("the bands and the body reach %.4f, the sea %.4f", reach,
			packed.Reach)
	}
	if climb := packed.Live.Climb; climb < 0.2 || climb > sea.steepest/2 {
		t.Errorf("a sea in a breeze climbs %.3f, its bound is %.3f", climb,
			sea.steepest)
	}
	var climbs float64
	for index, each := range packed.Live.Climbs {
		if each > packed.Live.Climb*1.5 || !(each > 0) {
			t.Errorf("band %d alone climbs %.3f, all of them %.3f", index,
				each, packed.Live.Climb)
		}
		climbs += each
	}
	if climbs < packed.Live.Climb {
		t.Errorf("the bands climb %.3f together and %.3f one by one",
			packed.Live.Climb, climbs)
	}
	at := packed.Live.Passages[0].In(maths.V(9, 1, 8))
	if !at.Near(maths.V(4, 1, 2), 1e-12) {
		t.Errorf("four east and two south of a body going east is %v", at)
	}
}

// TestPackedSeaOfWavesAloneSaysNothingMore
//
//	tests: Sea.Pack
//	behaviour: with nothing on it the sea is packed as it always was
//	anti-test of: TestPackedSeaSaysWhatGoesOnInIt
//	added: 2026-12-23
func TestPackedSeaOfWavesAloneSaysNothingMore(t *testing.T) {
	if packed := fixtureSea(t).Pack(); packed.Live != nil {
		t.Fatalf("packed %+v beside the waves", packed.Live)
	}
}

// TestCrossedSeaSteppedByTheOpenSeasBoundIsCrossed
//
//	tests: Sea.Crossed
//	behaviour: with the pattern left out of the bound, a ray passes a crest
//	anti-test of: TestCrossedSeaIsMetWhereSteppingMeetsIt
//	added: 2026-12-23
func TestCrossedSeaSteppedByTheOpenSeasBoundIsCrossed(t *testing.T) {
	sea := crossedBy(t, stillSea(t), Passage{Raised: plank(t)})
	sea.steepest = 0
	var late int
	for index := range 60 {
		turn := 0.1 * float64(index)
		ray := maths.Ray{At: maths.V(-9*math.Cos(turn), 0.1,
			4-9*math.Sin(turn)),
			Dir: maths.V(math.Cos(turn), -0.01, math.Sin(turn))}
		wanted, found := brute(sea, ray, 30, 0.002)
		along, hit := sea.Hit(ray, 0, 1e3)
		if found && (!hit || along > wanted+0.002) {
			late++
		}
	}
	if late == 0 {
		t.Fatal("no ray passed through a crest")
	}
}

// TestASeaCrossedAgainHasEachBodyOnce
//
//	tests: Sea.Crossed, Sea.Passages
//	behaviour: a body laid on a sea that has one adds its own waves, and the first's stay as they were
//	anti-test of: TestCrossingASeaLeavesItAsItWas
//	added: 2026-12-24
func TestASeaCrossedAgainHasEachBodyOnce(t *testing.T) {
	first := Passage{Raised: plank(t)}
	second := Passage{Raised: plank(t), East: 3, South: 2, Heading: 1}
	alone, other := crossedBy(t, stillSea(t), first),
		crossedBy(t, stillSea(t), second)
	both := crossedBy(t, alone, second)
	if bodies := len(both.Passages()); bodies != 2 {
		t.Fatalf("two bodies are %d", bodies)
	}
	var stood float64
	for index := range 60 {
		east, south := 0.11*float64(index)-3, 0.07*float64(index)-1
		want := alone.height(east, south) + other.height(east, south)
		if got := both.height(east, south); math.Abs(got-want) > 1e-12 {
			t.Fatalf("at %.2f, %.2f both stand %.5f, not %.5f", east, south,
				got, want)
		}
		stood = math.Max(stood, math.Abs(want))
	}
	if stood < 0.01 {
		t.Errorf("no wave stood over %g metres", stood)
	}
}

// TestCrossingASeaLeavesItAsItWas
//
//	tests: Sea.Crossed
//	behaviour: two bodies laid each on the same sea do not write over one another
//	anti-test of: TestASeaCrossedAgainHasEachBodyOnce
//	added: 2026-12-24
func TestCrossingASeaLeavesItAsItWas(t *testing.T) {
	raised := plank(t)
	sea := crossedBy(t, stillSea(t), Passage{Raised: raised})
	one := crossedBy(t, sea, Passage{Raised: raised, East: 10})
	other := crossedBy(t, sea, Passage{Raised: raised, East: -10})
	if len(sea.Passages()) != 1 || one.Passages()[1].East != 10 ||
		other.Passages()[1].East != -10 {
		t.Errorf("the sea has %d bodies, and the ones laid on it are at "+
			"%g and %g", len(sea.Passages()), one.Passages()[1].East,
			other.Passages()[1].East)
	}
}

// TestBodysWavesDieAsTheSeasDoOverAShore
//
//	tests: Sea.Crossed, coast.lifted, Sea.stepAt
//	behaviour: over land they are gone, and nothing climbs past its bound
//	anti-test of: TestBodysWavesAreWholeOverDeepWater
//	added: 2026-12-23
func TestBodysWavesDieAsTheSeasDoOverAShore(t *testing.T) {
	shored, _ := ashore(t, fixtureSea(t), shaped(30, 30, 4, planeHeight))
	crossed := crossedBy(t, shored, Passage{Raised: plank(t), East: 40,
		South: 40, Heading: 2})
	const apart = 0.05
	for index := range 4000 {
		turn := float64(index) * 2.399
		east := 20 + math.Mod(float64(index)*7.31, 40)
		south := 20 + math.Mod(float64(index)*3.17, 40)
		here := crossed.height(east, south)
		share, _, _ := crossed.coast.meet(east, south)
		if share == 0 && here != 0 {
			t.Fatalf("over land at %.1f, %.1f stands %.4f", east, south,
				here)
		}
		change := math.Abs(crossed.height(east+apart*math.Cos(turn),
			south+apart*math.Sin(turn)) - here)
		if change > crossed.steepest*apart*(1+1e-9) {
			t.Fatalf("at %.1f, %.1f it climbs %.4f in %v metres, past %.4f",
				east, south, change, apart, crossed.steepest)
		}
		rate, _ := crossed.stepAt(maths.V(east, 0, south), 0, 1)
		if change > rate*apart*(1+1e-9) {
			t.Fatalf("at %.1f, %.1f it climbs %.4f, past the step's %.4f",
				east, south, change, rate*apart)
		}
	}
}

// TestBodysWavesAreWholeOverDeepWater
//
//	tests: Sea.Crossed, Sea.height
//	behaviour: over ground deep under them they stand as on the open sea
//	anti-test of: TestBodysWavesDieAsTheSeasDoOverAShore
//	added: 2026-12-23
func TestBodysWavesAreWholeOverDeepWater(t *testing.T) {
	raised := plank(t)
	floor := func(int, int) float64 { return -200 }
	shored, _ := ashore(t, stillSea(t), shaped(30, 30, 4, floor))
	crossed := crossedBy(t, shored, Passage{Raised: raised, East: 60,
		South: 60, Heading: math.Pi / 2})
	for index := range 40 {
		ahead := -2 - 0.5*float64(index)
		got := crossed.height(60+ahead, 61)
		if want := raised.At(ahead, 1).Height; math.Abs(got-want) > 1e-9 {
			t.Fatalf("%.1f ahead stands %.5f, not %.5f", ahead, got, want)
		}
	}
}
