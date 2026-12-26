package dapple

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// water is how many times slower light goes in the water of these tests, and
// disc how wide their sun looks, in radians.
const water, disc = 1.333, 0.0093

// swell is water with waves one way: how high they stand over the mean, how
// long they are, both in metres, and which way they go, in radians from ahead
// toward starboard. Over shut, ahead, there is no water.
type swell struct{ high, long, goes, shut float64 }

// at is where in its wave a place is, in radians from a crest.
func (waves swell) at(ahead, across float64) float64 {
	return 2 * math.Pi / waves.long * (ahead*math.Cos(waves.goes) +
		across*math.Sin(waves.goes))
}

// Height is how high the water stands at a place.
func (waves swell) Height(ahead, across float64) (float64, bool) {
	return waves.high * math.Cos(waves.at(ahead, across)),
		waves.shut == 0 || ahead < waves.shut
}

// Climbs is how far it climbs there in a metre each way.
func (waves swell) Climbs(ahead, across float64) (onAhead, onAcross float64) {
	climbs := -waves.high * 2 * math.Pi / waves.long *
		math.Sin(waves.at(ahead, across))
	return climbs * math.Cos(waves.goes), climbs * math.Sin(waves.goes)
}

// Ripples is that there are none so short that Climbs has not got them.
func (swell) Ripples() float64 { return 0 }

// rippled is waves with ripples on them that only Ripples tells of, and by how
// much the climbs of those vary.
type rippled struct {
	swell
	varies float64
}

// Ripples is how much they vary.
func (waves rippled) Ripples() float64 { return waves.varies }

// both is two waters laid one on the other.
type both [2]swell

// Ripples is that neither has any that Climbs has not got.
func (both) Ripples() float64 { return 0 }

// Height is how high both stand together.
func (waves both) Height(ahead, across float64) (float64, bool) {
	one, open := waves[0].Height(ahead, across)
	other, _ := waves[1].Height(ahead, across)
	return one + other, open
}

// Climbs is how far both climb together.
func (waves both) Climbs(ahead, across float64) (onAhead, onAcross float64) {
	one, other := waves[0].Climbs(ahead, across)
	more, further := waves[1].Climbs(ahead, across)
	return one + more, other + further
}

// calm is flat water.
var calm = swell{long: 1}

// ripple is a wave a metre long that stands two centimetres over the mean, and
// focus how far under it, or over it, light from straight above comes together
// that its crests bend, or its troughs throw back: one over how far a metre of
// it turns the light, by the laws of a lens and of a mirror.
var ripple = swell{high: 0.02, long: 1}

// focus is that, for light that is turned so many times as far as the water.
func focus(turns float64) float64 {
	return 1 / (turns * ripple.high * 4 * math.Pi * math.Pi)
}

// sheetOf is some water six metres long and two broad about the middle, in
// squares of so many metres.
func sheetOf(step float64, water Water) *Sheet {
	return NewSheet([2]float64{-3, -1}, [2]float64{3, 1}, step, water)
}

// overhead is a sun straight up.
var overhead = Sun{Toward: maths.V(0, 1, 0), Size: disc}

// slanting is a sun at some height, toward an ahead and a starboard.
func slanting(ahead, up, starboard float64) Sun {
	return Sun{Toward: maths.V(ahead, up, starboard).Unit(), Size: disc}
}

// near fails the test where a number is off what it should be by more than a
// share of that.
func near(t tester, name string, got, want, within float64) {
	t.Helper()
	if !(math.Abs(got-want) <= within*math.Abs(want)) {
		t.Errorf("%s: %.5g, not %.5g", name, got, want)
	}
}

// along is the light at a hundred places along a metre of the water, so high
// over the mean level.
func along(up float64, falls func(maths.Vec, Sun,
	float64) Falls) (mean, least, most float64) {
	least = math.Inf(1)
	for at := range 100 {
		share := falls(maths.V(float64(at)/100, up, 0), overhead,
			water).Share
		mean += share / 100
		least, most = math.Min(least, share), math.Max(most, share)
	}
	return mean, least, most
}

// TestFlatWaterLetsLightInAndThrowsSomeBack
//
//	tests: Sheet.Under, Sheet.Over, Sheet.falls, Flat, turned, bend.off, across, spread.takes, spread.at, gathered.takes, gathered.falls, Square.spreads
//	behaviour: flat water follows Snell and Fresnel at every sampled height and depth
//	anti-test of: TestNoLightComesWhereThereIsNoWater
//	added: 2026-12-24
func TestFlatWaterLetsLightInAndThrowsSomeBack(t *testing.T) {
	sheet := sheetOf(0.03, calm)
	for _, sun := range []Sun{overhead, slanting(0.3, 0.9, 0.1),
		slanting(-0.2, 0.5, -0.4)} {
		flat, up := Flat(sun, water), sun.Toward.Y
		thrown := maths.Fresnel(up, water)
		bent := maths.V(sun.Toward.X, 0, sun.Toward.Z).Scale(1 / water)
		bent.Y = math.Sqrt(1 - bent.Dot(bent))
		near(t, "what flat water lets in", flat.Share, (1-thrown)*up/bent.Y,
			1e-12)
		for _, off := range []float64{0.02, 0.3, 0.8} {
			under := sheet.Under(maths.V(0.01, -off, 0.02), sun, water)
			near(t, "under", under.Share, flat.Share, 0.01)
			near(t, "how far down", under.Far, off/bent.Y, 0.05)
			over := sheet.Over(maths.V(0.01, off, 0.02), sun, water)
			near(t, "over", over.Share, thrown, 0.02)
			mirrored := maths.V(sun.Toward.X, -up, sun.Toward.Z)
			if !under.From.Near(bent, 1e-9) || !flat.From.Near(bent, 1e-9) ||
				!over.From.Near(mirrored, 1e-9) {
				t.Errorf("%v comes from %v under and %v over", sun.Toward,
					under.From, over.From)
			}
		}
	}
}

// TestNoLightComesWhereThereIsNoWater
//
//	tests: Sheet.Under, Sheet.Over, Sheet.near, Flat, gathered.takes, gathered.falls, bend.off
//	behaviour: closed, distant and back-facing water and a sun below the horizon contribute no light
//	anti-test of: TestFlatWaterLetsLightInAndThrowsSomeBack
//	added: 2026-12-24
func TestNoLightComesWhereThereIsNoWater(t *testing.T) {
	set, wavy := slanting(1, -0.01, 0), sheetOf(0.05, ripple)
	if wavy.Under(maths.V(0, -0.3, 0), set, water) != (Falls{}) ||
		wavy.Over(maths.V(0, 0.3, 0), set, water) != (Falls{}) ||
		Flat(set, water) != (Falls{}) {
		t.Error("a sun that has set lights the water")
	}
	shut := sheetOf(0.03, swell{long: 1, shut: -10})
	if got := shut.Under(maths.V(0, -0.3, 0), overhead,
		water); got != (Falls{}) {
		t.Errorf("under water that is shut: %+v", got)
	}
	sheet := sheetOf(0.03, calm)
	if got := sheet.Over(maths.V(9, 0.3, 0), overhead,
		water); got != (Falls{}) {
		t.Errorf("over what is not there: %+v", got)
	}
	// but past the edge the water lets light in as flat water does
	near(t, "under what is not there", sheet.Under(maths.V(9, -0.3, 0),
		overhead, water).Share, Flat(overhead, water).Share, 0.01)
	if got := turned(slanting(1, 0.1, 0), water, false).off(1,
		0); got != (beam{}) {
		t.Errorf("off water that faces away: %+v", got)
	}
}

// TestAWaveGathersLightWhereALensWould
//
//	tests: Sheet.Under, Sheet.Over, Sheet.stripOf, Sheet.between, Sheet.stands, bend.off, Square.spreads, Known
//	behaviour: many times over at the depth and the height of its focus, with as much taken from between
//	anti-test of: TestLightIsEvenWhereNoWaveHasGatheredItYet
//	added: 2026-12-24
func TestAWaveGathersLightWhereALensWould(t *testing.T) {
	sheet := sheetOf(0.02, ripple)
	in, back := Flat(overhead, water).Share, maths.Fresnel(1, water)
	mean, least, _ := along(-focus(1-1/water), sheet.Under)
	near(t, "all that comes in", mean, in, 0.01)
	if crest := sheet.Under(maths.V(0, -focus(1-1/water), 0), overhead,
		water).Share; crest < 8*in || least > 0.6*in {
		t.Errorf("under a crest %.2f, and %.2f at the least", crest, least)
	}
	_, least, most := along(focus(2), sheet.Over)
	if trough := sheet.Over(maths.V(0.5, focus(2), 0), overhead,
		water).Share; trough < 25*back || trough < most*0.999 ||
		least > 0.6*back {
		t.Errorf("over a trough %.3f of %.3f, and %.4f at the least", trough,
			most, least)
	}
	// whoever changes one of these has to look at the net and measure it again
	if Known() != (Numbers{Overlaps: 0.55, Disc: 1.0 / 16, Reaches: 2.5,
		Margin: 2, Lowest: 1.52, Most: 1600, Smooths: 3, Sinks: 0.01,
		Deepest: 12}) {
		t.Errorf("the net was not looked at with %+v", Known())
	}
}

// TestLightIsEvenWhereNoWaveHasGatheredItYet
//
//	tests: Sheet.Under, Sheet.Over
//	behaviour: just under the water, and just over it, it is nearly as from flat water all along a wave
//	anti-test of: TestAWaveGathersLightWhereALensWould
//	added: 2026-12-24
func TestLightIsEvenWhereNoWaveHasGatheredItYet(t *testing.T) {
	sheet := sheetOf(0.01, ripple)
	mean, least, most := along(-ripple.high-0.005, sheet.Under)
	near(t, "the least of it", least, mean, 0.03)
	near(t, "the most of it", most, mean, 0.03)
	mean, least, most = along(ripple.high+0.005, sheet.Over)
	near(t, "the least thrown up", least, mean, 0.08)
	near(t, "the most thrown up", most, mean, 0.08)
}

// TestRoughWaterBlursWhatAWaveGathers
//
//	tests: Sheet.Under, Square.spreads, squareOf, hollow
//	behaviour: unresolved ripples spread focused light while conserving energy
//	anti-test of: TestASheetCutFinerGathersTheSame
//	added: 2026-12-24
func TestRoughWaterBlursWhatAWaveGathers(t *testing.T) {
	small := swell{high: 0.0002, long: 0.013, goes: 1}
	varies := math.Pow(2*math.Pi*small.high/small.long, 2) / 2
	deep := -focus(1 - 1/water)
	_, _, sharp := along(deep, sheetOf(0.04, ripple).Under)
	for name, rough := range map[string]Water{"seen": both{ripple, small},
		"told of": rippled{ripple, varies}} {
		mean, _, dull := along(deep, sheetOf(0.04, rough).Under)
		near(t, "all of it", mean, Flat(overhead, water).Share, 0.02)
		if dull > sharp/2 {
			t.Errorf("water with ripples %s gathers %.2f, and smooth %.2f",
				name, dull, sharp)
		}
	}
}

// TestTheNetOfLightGoesDeepDown
//
//	tests: Shows
//	behaviour: all of it shows near the surface, less the deeper, and none at the deepest
//	anti-test of: TestTheNetOfLightIsWholeNearTheSurface
//	added: 2026-12-24
func TestTheNetOfLightGoesDeepDown(t *testing.T) {
	deepest := Known().Deepest
	if some := Shows(0.75 * deepest); math.Abs(some-half) > 1e-9 {
		t.Errorf("three quarters of the way down %.2f of it shows", some)
	}
	if some := Shows(deepest); some != 0 {
		t.Errorf("at the deepest %.2f of it shows", some)
	}
}

// TestTheNetOfLightIsWholeNearTheSurface
//
//	tests: Shows
//	behaviour: down to half of the deepest it shows whole, and so just over the water
//	anti-test of: TestTheNetOfLightGoesDeepDown
//	added: 2026-12-24
func TestTheNetOfLightIsWholeNearTheSurface(t *testing.T) {
	for _, deep := range []float64{-0.1, 0, Known().Deepest / 2} {
		if some := Shows(deep); some != 1 {
			t.Errorf("%g m down %.2f of it shows", deep, some)
		}
	}
}

// TestASheetCutFinerGathersTheSame
//
//	tests: NewSheet, squares, Sheet.level, Sheet.falls
//	behaviour: finer grids agree at and beyond the focus while coarse sampling softens it
//	anti-test of: TestRoughWaterBlursWhatAWaveGathers
//	added: 2026-12-24
func TestASheetCutFinerGathersTheSame(t *testing.T) {
	for _, deep := range []float64{-1, -5, -10} {
		fine := sheetOf(0.01, ripple).Under(maths.V(0.1, deep, 0), overhead,
			water).Share
		near(t, "in squares twice as long", sheetOf(0.02, ripple).
			Under(maths.V(0.1, deep, 0), overhead, water).Share, fine, 0.03)
		near(t, "and twice that", sheetOf(0.04, ripple).
			Under(maths.V(0.1, deep, 0), overhead, water).Share, fine, 0.1)
	}
}

// everySquare is the light at a place by every square there is of a sheet, cut as
// coarse as it is taken for that place.
func everySquare(sheet *Sheet, place maths.Vec, bend bend) Falls {
	var sum gathered
	level, step := sheet.level(sheet.stripOf(place, bend))
	squares, wide := sheet.Level(level)
	first := (step - sheet.Step) * half
	for at, one := range squares {
		sum.takes(one, place.Sub(maths.V(
			sheet.Aft+first+float64(at%wide)*step, one.high(),
			sheet.Port+first+float64(at/wide)*step)), step, bend)
	}
	return sum.falls()
}

// TestAStripHasAllTheLightThatComesToAPlace
//
//	tests: Sheet.falls, run, Sheet.stripOf, Sheet.between, strip.rows, strip.columns, strip.broader, inside, Sheet.level
//	behaviour: from any side, high and low, as much as by every square of the sheet, from fewer of them
//	anti-test of: TestAStripLeavesOutWhatSendsNoLight
//	added: 2026-12-24
func TestAStripHasAllTheLightThatComesToAPlace(t *testing.T) {
	sheet := NewSheet([2]float64{-4, -4}, [2]float64{4, 4}, 0.05,
		both{{high: 0.03, long: 1.3, goes: 0.5},
			{high: 0.02, long: 0.9, goes: 2}})
	for _, sun := range []Sun{overhead, slanting(1, 1, 0), slanting(0, 1, 1),
		slanting(-0.7, 0.8, 0.5), slanting(0.8, 0.5, -0.6)} {
		for _, up := range []float64{-0.7, -0.2, 0.2, 0.5} {
			place, bend := maths.V(0.3, up, -0.2), turned(sun, water, up > 0)
			near(t, "a strip's light", sheet.falls(place, bend).Share,
				everySquare(sheet, place, bend).Share, 0.05)
		}
	}
}

// TestAStripLeavesOutWhatSendsNoLight
//
//	tests: Sheet.level, strip.columns, strip.rows, inside, Sheet.Holds
//	behaviour: the strip respects the square budget and skips rows outside it
//	anti-test of: TestAStripHasAllTheLightThatComesToAPlace
//	added: 2026-12-24
func TestAStripLeavesOutWhatSendsNoLight(t *testing.T) {
	sheet := sheetOf(0.02, ripple)
	last := -1
	for _, up := range []float64{0.05, 0.6, 2, 5} {
		from := sheet.stripOf(maths.V(0, up, 0), turned(slanting(0.4, 1, 0.3),
			water, true))
		level, step := sheet.level(from)
		from = from.broader(numbers.Margin * step)
		looked := 0
		first, end := from.rows()
		for starboard := first; starboard <= end; starboard += step {
			if one, other := from.columns(starboard); other > one {
				looked += int((other - one) / step)
			}
		}
		if level < last || looked > numbers.Most {
			t.Errorf("%g over it %d squares are looked at, at level %d", up,
				looked, level)
		}
		last = level
	}
	across := strip{ahead: 1, near: 1, far: 2, wide: 0.5}
	if first, end := across.columns(0.6); first <= end {
		t.Errorf("a row it does not cross is in it from %g to %g", first, end)
	}
	if sheet.Holds(3.7, 0) || sheet.Holds(0, -1.1) || !sheet.Holds(-2.9, 0.9) {
		t.Error("a sheet holds what is past its edge, or not all it has")
	}
}

// TestSquaresTakenTogetherLeanAsTheyDid
//
//	tests: NewSheet, Sheet.Level, halved, together, hollow, beside
//	behaviour: coarse squares preserve mean slope and curvature and include unresolved roughness
//	anti-test of: TestSquaresWithNoWaterCountForNothing
//	added: 2026-12-24
func TestSquaresTakenTogetherLeanAsTheyDid(t *testing.T) {
	sheet := sheetOf(0.02, ripple)
	near(t, "how its climbs vary", sheet.Leans,
		math.Pow(2*math.Pi*ripple.high, 2)/4, 0.03)
	for level, within := range []float64{0.01, 0.03, 0.06} {
		squares, wide := sheet.Level(level)
		step := sheet.Step * float64(int(1)<<level)
		crest := int(3 / step)
		one := squares[len(squares)/wide/2*wide+crest]
		near(t, "how it is hollowed", float64(one.AheadAhead),
			-ripple.high*4*math.Pi*math.Pi*
				math.Cos(ripple.at((float64(crest)+half)*step-3, 0)), within)
		if math.Abs(float64(one.AcrossAcross)) > 1e-5 ||
			math.Abs(float64(one.AheadAcross)) > 1e-5 || one.Rough > 5e-5 {
			t.Errorf("level %d is hollowed or rough across it: %+v", level,
				one)
		}
	}
	finest, _ := sheet.Level(0)
	if last, wide := sheet.Level(Levels - 1); len(last)<<(2*(Levels-1)) !=
		len(finest) || wide<<(Levels-1) != sheet.Ahead {
		t.Errorf("%d squares become %d", len(finest), len(last))
	}
}

// TestSquaresWithNoWaterCountForNothing
//
//	tests: squareOf, together, beside, Sheet.Level
//	behaviour: half shut a square lends half its light and leans as its open half, and one shut whole lends none
//	anti-test of: TestSquaresTakenTogetherLeanAsTheyDid
//	added: 2026-12-24
func TestSquaresWithNoWaterCountForNothing(t *testing.T) {
	// a quarter of a very long wave on, where it falls a tenth in a metre, and
	// the water ends a square past the middle
	slope := swell{high: 100 / (2 * math.Pi), long: 1000, shut: 250.02}
	sheet := NewSheet([2]float64{249, -1}, [2]float64{251, 1}, 0.02, slope)
	squares, wide := sheet.Level(1)
	row := squares[:wide]
	middle := int(math.Round(1 / 0.04))
	open, half, shut := row[middle-1], row[middle], row[middle+1]
	if open.Open != 1 || half.Open != 0.5 || shut.Open != 0 {
		t.Errorf("open, half shut and shut are open by %g, %g and %g",
			open.Open, half.Open, shut.Open)
	}
	near(t, "how it leans open", float64(open.Ahead), -0.1, 1e-3)
	near(t, "how it leans half shut", float64(half.Ahead), -0.1, 1e-3)
	if math.Abs(float64(half.AheadAhead)) > 1e-3 || shut.Ahead != 0 {
		t.Errorf("half shut it is %+v, and shut %+v", half, shut)
	}
}
