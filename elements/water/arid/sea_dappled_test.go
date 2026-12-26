package arid

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/elements/water/dapple"
	"github.com/slayer-engine/scrith/maths"
)

// afternoon is a sun some way up in the south-east, and slowed how many times
// slower light goes in the water of these tests.
var afternoon = dapple.Sun{Toward: maths.V(0.5, 0.8, 0.3).Unit(), Size: 0.0093}

// slowed is how many times slower light goes in the water of these tests.
const slowed = 1.333

// litBy is a sea with a barge on it that goes east and leans a little, and the
// light it gathers there from the afternoon's sun, of which so much shows.
func litBy(t *testing.T, sea *Sea, amount float64) (*Sea, Passage) {
	t.Helper()
	going := barge(t, 6, 2, 0.5, 1.5)
	going.East, going.South, going.Heading = 30, -12, math.Pi/2
	going.Pose = maths.Subspace{Origin: maths.V(0, 0.1, 0),
		Orientation: maths.Rotation(maths.V(1, 0, 0), 0.1)}
	made := crossedBy(t, sea, going).Dappled(Dappling{
		Suns: []dapple.Sun{afternoon}, Index: slowed, Amount: amount,
		Squares: 40000})
	return made, going
}

// breezy is a real sea under a light breeze.
func breezy(t *testing.T) *Sea {
	t.Helper()
	sea, err := NewSea(oceantex.Sea{Wind: 4, Fetch: 20000, Toward: 1}, 4, 7)
	if err != nil {
		t.Fatal(err)
	}
	return sea
}

// beside is the light at places over a square metre of water at the barge's
// starboard side, so high over the sea there: its mean, and how much it varies
// as a share of that.
func beside(sea *Sea, up float64, falls func(maths.Vec,
	dapple.Sun) dapple.Falls) (mean, varies float64) {
	const count = 20
	var squared float64
	for at := range count * count {
		east, south := 29+2*float64(at%count)/count,
			-10.5+float64(at/count)/count
		share := falls(maths.V(east, sea.Height(east, south)+up, south),
			afternoon).Share
		mean += share / (count * count)
		squared += share * share / (count * count)
	}
	return mean, math.Sqrt(squared-mean*mean) / mean
}

// TestAStillSeaLightsABodyBothWays
//
//	tests: Sea.Dappled, Sea.Dapples, Sea.Pack, Sea.Under, Sea.Over, Sea.round, Dappling.about, Passage.gathers, Passage.room, lying.Height, lying.Climbs, lying.Ripples, goingOn
//	behaviour: the barge receives flat-water transmission and reflection from the expected directions
//	anti-test of: TestFarFromAnyBodyTheLightIsEven
//	added: 2026-12-24
func TestAStillSeaLightsABodyBothWays(t *testing.T) {
	sea, going := litBy(t, stillSea(t), 1)
	if !sea.Dapples() || sea.Passages()[0].Dapples == nil {
		t.Fatal("nothing is said of the light round the barge")
	}
	if packed := sea.Capped(nil).Pack().Live.Dapples; packed == nil ||
		packed.Index != slowed || len(packed.Suns) != 1 {
		t.Errorf("a device is told %+v of it", packed)
	}
	flat := dapple.Flat(afternoon, slowed)
	// a metre to starboard of her side, which faces south
	at := going.Out(maths.V(0.4, 0, 2))
	under := sea.Under(maths.V(at.X, -0.6, at.Z), afternoon)
	over := sea.Over(maths.V(at.X, 0.6, at.Z), afternoon)
	mirrored := afternoon.Toward
	mirrored.Y = -mirrored.Y
	if !under.From.Near(flat.From, 1e-9) || !over.From.Near(mirrored, 1e-9) {
		t.Errorf("it comes from %v under and %v over", under.From, over.From)
	}
	for name, each := range map[string][2]float64{
		"under":    {under.Share, flat.Share},
		"how far":  {under.Far, 0.6 / flat.From.Y},
		"over":     {over.Share, maths.Fresnel(afternoon.Toward.Y, slowed)},
		"how high": {over.Far, 0.6 / afternoon.Toward.Y},
	} {
		if math.Abs(each[0]-each[1]) > 0.03*each[1] {
			t.Errorf("%s: %.4f, not %.4f", name, each[0], each[1])
		}
	}
}

// TestFarFromAnyBodyTheLightIsEven
//
//	tests: Sea.Under, Sea.Over, Sea.round, Sea.Dapples
//	behaviour: far from the surface or a hull the underwater light is even and no reflection reaches above
//	anti-test of: TestAStillSeaLightsABodyBothWays
//	added: 2026-12-24
func TestFarFromAnyBodyTheLightIsEven(t *testing.T) {
	open := breezy(t)
	if open.Dapples() {
		t.Error("a sea that was not asked says how light falls in it")
	}
	sea, going := litBy(t, open, 1)
	flat := dapple.Flat(afternoon, slowed)
	place := maths.V(200, sea.Height(200, 90)-2, 90)
	deep := maths.V(going.East, sea.Height(going.East, going.South)-40,
		going.South)
	for _, each := range []struct {
		at   maths.Vec
		down float64
	}{{place, 2}, {deep, 40}} {
		under := sea.Under(each.at, afternoon)
		if under.Share != flat.Share || under.From != flat.From ||
			math.Abs(under.Far-each.down/flat.From.Y) > 1e-9 {
			t.Errorf("%g m under it %+v, and under flat water %+v", each.down,
				under, flat)
		}
	}
	if over := sea.Over(place.Add(maths.V(0, 3, 0)),
		afternoon); over != (dapple.Falls{}) {
		t.Errorf("it throws up %+v", over)
	}
	asks := Dappling{Suns: []dapple.Sun{afternoon}, Index: slowed, Amount: 1,
		Squares: 1000}
	for name, up := range map[string]float64{"far under": -30,
		"far over": 30} {
		away := going
		away.Pose.Origin.Y = up
		if open.round(away, away.room(), asks) != nil {
			t.Errorf("light is gathered for a body %s the water", name)
		}
	}
	going.Berth = nil
	if made := crossedBy(t, open, going).Dappled(asks).Passages(); len(
		made) != 1 || made[0].Dapples != nil {
		t.Error("light is gathered for a body that shuts no water out")
	}
}

// swims is the room of something two metres long, north to south, less than a
// metre under a breezy sea, and litRound the light which that sea gathers round
// some rooms.
var swims = maths.Box{Min: maths.V(59.6, -0.9, 19), Max: maths.V(60.4, -0.3,
	21)}

// litRound is a breezy sea with nothing on it that is asked for that light.
func litRound(t *testing.T, rooms ...maths.Box) *Sea {
	t.Helper()
	return breezy(t).Dappled(Dappling{Suns: []dapple.Sun{afternoon},
		Index: slowed, Amount: 1, Squares: 30000, Rooms: rooms})
}

// TestWhatShutsNoWaterOutIsLitThroughTheWaves
//
//	tests: Sea.Dappled, alone, Sea.round
//	behaviour: the light on it varies by more than a third along it, both over it and under, and it is no body
//	anti-test of: TestWhatIsFarFromTheWaterIsNot
//	added: 2026-12-24
func TestWhatShutsNoWaterOutIsLitThroughTheWaves(t *testing.T) {
	sea := litRound(t, swims)
	original := sea.passages[0].Dapples
	settings := *sea.dapples
	settings.Squares /= 4
	again := sea.Dappled(settings)
	if len(again.passages) != 1 || again.passages[0].Dapples.Step <= original.Step {
		t.Fatal("old room retained")
	}
	crossed, err := sea.Crossed(Passage{Raised: plank(t)})
	if err != nil || len(crossed.passages) != 2 || crossed.passages[1].Dapples == original || crossed.passages[1].Dapples == nil {
		t.Fatalf("room after crossing: %v", err)
	}
	if count := len(sea.Passages()); count != 1 {
		t.Fatalf("there are %d on the sea", count)
	}
	for name, falls := range map[string]func(maths.Vec,
		dapple.Sun) dapple.Falls{"under": sea.Under, "over": sea.Over} {
		up := map[string]float64{"under": -0.7, "over": 0.4}[name]
		var mean, squared float64
		for at := range 200 {
			east, south := 60+0.4*math.Sin(float64(at)),
				19+2*float64(at)/200
			share := falls(maths.V(east, sea.Height(east, south)+up, south),
				afternoon).Share
			mean, squared = mean+share/200, squared+share*share/200
		}
		if varies := math.Sqrt(squared-mean*mean) / mean; varies < 0.33 {
			t.Errorf("%s the water it varies by %.2f", name, varies)
		}
	}
	middle := swims.Min.Add(swims.Max).Scale(0.5)
	if sea.Sheltered(middle, maths.Up) || !sea.Sunk(middle, maths.Up) {
		t.Error("it shuts the water out")
	}
}

// TestWhatIsFarFromTheWaterIsNot
//
//	tests: Sea.Dappled, alone, Sea.round, Sea.Pack
//	behaviour: empty and distant rooms add no sheets and leave the underwater light even
//	anti-test of: TestWhatShutsNoWaterOutIsLitThroughTheWaves
//	added: 2026-12-24
func TestWhatIsFarFromTheWaterIsNot(t *testing.T) {
	under, over := swims, swims
	under.Min.Y, under.Max.Y = -40, -39
	over.Min.Y, over.Max.Y = 39, 40
	sea := litRound(t, under, over, maths.EmptyBounds())
	if count := len(sea.Passages()); count != 0 {
		t.Errorf("there are %d on the sea", count)
	}
	if live := sea.Pack().Live; live == nil || live.Dapples == nil {
		t.Error("a device is not told that the sun gets into it")
	}
}

// TestWavesGatherTheLightRoundABody
//
//	tests: Sea.Dappled, Sea.Under, Sea.Over, Sea.round
//	behaviour: light varies by over a third at one metre depth and smoothing preserves the mean
//	anti-test of: TestAnAmountOfNoneLeavesTheLightEven
//	added: 2026-12-24
func TestWavesGatherTheLightRoundABody(t *testing.T) {
	flat := dapple.Flat(afternoon, slowed).Share
	sea, _ := litBy(t, breezy(t), 1)
	mean, varies := beside(sea, -0.7, sea.Under)
	if math.Abs(mean-flat) > 0.2*flat || varies < 0.33 {
		t.Errorf("under it %.3f of %.3f, and varies by %.2f", mean, flat,
			varies)
	}
	if _, over := beside(sea, 0.4, sea.Over); over < 0.33 {
		t.Errorf("over it varies by %.2f", over)
	}
	little, _ := litBy(t, breezy(t), 0.5)
	if _, less := beside(little, -0.7, little.Under); less > 0.6*varies ||
		less < 0.4*varies {
		t.Errorf("asked for half it varies by %.2f, and whole by %.2f", less,
			varies)
	}
}

// TestAnAmountOfNoneLeavesTheLightEven
//
//	tests: Sea.Dappled, Sea.Under, Sea.Over, Sea.round
//	behaviour: under waves the sun is let in as by flat water, and none is thrown up, and so with no sun
//	anti-test of: TestWavesGatherTheLightRoundABody
//	added: 2026-12-24
func TestAnAmountOfNoneLeavesTheLightEven(t *testing.T) {
	sea, going := litBy(t, breezy(t), 0)
	mean, varies := beside(sea, -0.7, sea.Under)
	if flat := dapple.Flat(afternoon,
		slowed).Share; math.Abs(mean-flat) > 1e-9 || varies > 1e-6 {
		t.Errorf("under it %.3f of %.3f, and varies by %g", mean, flat, varies)
	}
	if over, _ := beside(sea, 0.4, sea.Over); over != 0 {
		t.Errorf("it throws up %.3f", over)
	}
	set := dapple.Sun{Toward: maths.V(1, -0.1, 0).Unit()}
	night := crossedBy(t, breezy(t), going).Dappled(Dappling{
		Suns: []dapple.Sun{set}, Index: slowed, Amount: 1, Squares: 1000})
	if night.Passages()[0].Dapples != nil || night.Under(
		maths.V(200, -3, 0), set) != (dapple.Falls{}) {
		t.Error("light is gathered from a sun that has set")
	}
}

// TestALowSunsLightComesFromFarOff
//
//	tests: Sea.round, goingOn
//	behaviour: the lower the sun the further toward it the water is cut that throws its light up
//	anti-test of: TestASunOnTheHorizonIsNotFollowedToIt
//	added: 2026-12-24
func TestALowSunsLightComesFromFarOff(t *testing.T) {
	if high, low := roundFor(t, 0.5), roundFor(t, 0.1); low < high+5 {
		t.Errorf("the water is cut %.1f m to a high sun and %.1f to a low one",
			high, low)
	}
}

// TestASunOnTheHorizonIsNotFollowedToIt
//
//	tests: Sea.round, goingOn
//	behaviour: past some thirty metres off none of the water is cut, however low the sun
//	anti-test of: TestALowSunsLightComesFromFarOff
//	added: 2026-12-24
func TestASunOnTheHorizonIsNotFollowedToIt(t *testing.T) {
	low, lower := roundFor(t, 0.01), roundFor(t, 0.001)
	if low > trailing+20 || math.Abs(low-lower) > 3 {
		t.Errorf("the water is cut %.1f m to a sun on the horizon, and %.1f "+
			"to one nearer it", low, lower)
	}
}

// roundFor is how many metres of water are cut to the north for the barge, for
// a sun there that stands so high.
func roundFor(t *testing.T, up float64) float64 {
	t.Helper()
	sea, going := litBy(t, stillSea(t), 0)
	sheet := sea.round(going, going.room(), Dappling{Index: slowed,
		Amount: 1, Squares: 4000, Suns: []dapple.Sun{{
			Toward: maths.V(0, up, -1).Unit()}}})
	// she goes east, so north is to port of her
	return -sheet.Port
}

// TestWhatIsUnderTheSeaIsSunk
//
//	tests: Sea.Sunk, Sea.Sheltered, Sea.Deep, Sea.Slows
//	behaviour: submerged exterior and open-water points are sunk to the local depth
//	anti-test of: TestWhatIsDryIsNotSunk
//	added: 2026-12-24
func TestWhatIsUnderTheSeaIsSunk(t *testing.T) {
	sea, going := litBy(t, stillSea(t), 1)
	body := going.Body()
	side, out := body.Out(maths.V(0, -0.4, 1)),
		body.Orientation.Out(maths.V(0, 0, 1))
	if !sea.Sunk(side, out) || sea.Sheltered(side, out) {
		t.Error("the side of a hull under the water is not in it")
	}
	if open := maths.V(200, -3, 0); !sea.Sunk(open, maths.Up) ||
		sea.Sheltered(open, maths.Up) {
		t.Error("a place in the open sea is not in it")
	}
	rough, _ := litBy(t, breezy(t), 1)
	for _, south := range [...]float64{40, 41, 43} {
		stands := rough.Height(200, south)
		if deep := rough.Deep(maths.V(200, stands-2, south)); math.Abs(
			deep-2) > 1e-9 {
			t.Errorf("two metres under a sea %.2f m up are %g deep", stands,
				deep)
		}
	}
	if slows := sea.Slows(); slows != slowed {
		t.Errorf("light goes %g times slower in it", slows)
	}
}

// TestWhatIsDryIsNotSunk
//
//	tests: Sea.Sunk, Sea.Sheltered, Sea.Deep
//	behaviour: the sheltered interior, exposed hull and water surface are dry
//	anti-test of: TestWhatIsUnderTheSeaIsSunk
//	added: 2026-12-24
func TestWhatIsDryIsNotSunk(t *testing.T) {
	sea, going := litBy(t, breezy(t), 1)
	body := going.Body()
	out := body.Orientation.Out(maths.V(0, 0, 1))
	if inner := body.Out(maths.V(0, -0.4, 1)); sea.Sunk(inner, out.Neg()) ||
		!sea.Sheltered(inner, out.Neg()) {
		t.Error("the inner side of a hull is in the water")
	}
	high := maths.V(200, 50, 0)
	if sea.Sunk(body.Out(maths.V(0, 1.4, 1)), out) ||
		sea.Sunk(high, maths.Up) || !(sea.Deep(high) < -40) {
		t.Error("what is over the water is in it")
	}
	if sea.Sunk(maths.V(200, sea.Height(200, 40), 40), maths.Up) {
		t.Error("the sea's own surface is in the water")
	}
}

// askedIn is a box of a level frame that the tests of near ask a sea in.
var askedIn = maths.Box{Min: maths.V(-4, -2, -3), Max: maths.V(4, 2, 3)}

// shutAlike is at how many places of that box a sea has a body, having found that
// another stands and leans as it does at all of them, to the last bit, and has
// one at the same.
func shutAlike(t *testing.T, sea, other *Sea, level maths.Subspace) (shut int) {
	t.Helper()
	const count = 40
	for at := range count * count {
		place := level.Out(maths.V(-4+8*float64(at%count)/count, 0,
			-3+6*float64(at/count)/count))
		place.Y = sea.height(place.X, place.Z)
		held := sea.berthed(place)
		if other.height(place.X, place.Z) != place.Y || other.Normal(
			place) != sea.Normal(place) || other.berthed(place) != held {
			t.Fatalf("at %v they are not the same", place)
		}
		if held {
			shut++
		}
	}
	return shut
}

// TestASeaAskedInABoxHasOnlyWhatIsThere
//
//	tests: Sea.near, touches, Passage.rise
//	behaviour: local sampling preserves the surface while dropping distant wakes and berths
//	anti-test of: TestWhatComesIntoABoxByItsCornerIsThere
//	added: 2026-12-24
func TestASeaAskedInABoxHasOnlyWhatIsThere(t *testing.T) {
	own, still := barge(t, 6, 2, 0.5, 1.5), barge(t, 30, 2, 0.5, 1.5)
	own.Raised, own.Heading, still.Heading = plank(t), 0.7, 0.7
	level, far, ahead := own.Level(), own, own
	far.East = 5000
	first, second := level.Out(maths.V(12, 0, 0)), level.Out(maths.V(17, 0, 0))
	ahead.East, ahead.South = first.X, first.Z
	still.East, still.South = second.X, second.Z
	sea, err := breezy(t).Crossed(own, far, ahead, still)
	if err != nil {
		t.Fatal(err)
	}
	near := sea.near(level, askedIn)
	there := near.Passages()
	if len(there) != 3 {
		t.Fatalf("there are %d of them there", len(there))
	}
	for index, want := range [][2]bool{{true, true}, {false, true},
		{true, false}} {
		if one := there[index]; (one.Berth != nil) != want[0] ||
			one.Raised.Flat() == want[1] {
			t.Errorf("number %d has a berth: %t, and no waves: %t", index,
				one.Berth != nil, one.Raised.Flat())
		}
	}
	if shut := shutAlike(t, sea, near, level); shut == 0 {
		t.Error("no body is in the box")
	}
}

// TestWhatComesIntoABoxByItsCornerIsThere
//
//	tests: Sea.near, touches
//	behaviour: a corner inside the box preserves hull exclusion under rotation and translation
//	anti-test of: TestASeaAskedInABoxHasOnlyWhatIsThere
//	added: 2026-12-24
func TestWhatComesIntoABoxByItsCornerIsThere(t *testing.T) {
	level := Passage{East: 20, South: -7, Heading: 0.7}.Level()
	aslant, swayed := barge(t, 20, 4, 0.5, 1.5), barge(t, 6, 2, 0.5, 1.5)
	aslant.Heading, swayed.Heading = 0.7+math.Pi/4, 0.7
	corner := level.Out(maths.V(3, 0, 2)).Sub(aslant.Out(maths.V(-10, 0, -2)))
	aslant.East, aslant.South = corner.X, corner.Z
	beside := level.Out(maths.V(0, 0, 30))
	swayed.East, swayed.South = beside.X, beside.Z
	swayed.Pose = maths.Subspace{Origin: maths.V(0, 0, -30)}
	for name, one := range map[string]Passage{"aslant": aslant,
		"swayed": swayed} {
		sea := crossedBy(t, breezy(t), one)
		near := sea.near(level, askedIn)
		if len(near.Passages()) != 1 || shutAlike(t, sea, near, level) == 0 {
			t.Errorf("the one that is %s is not there", name)
		}
	}
}
