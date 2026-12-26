package dapple

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"pgregory.net/rapid"
)

// choppy is two waters laid one on the other with ripples on them, and by how
// much the climbs of those vary.
type choppy struct {
	both
	varies float64
}

// Ripples is how much they vary.
func (waves choppy) Ripples() float64 { return waves.varies }

// crossing is waves that cross, with ripples on them.
var crossing = choppy{both{{high: 0.03, long: 1.3, goes: 0.5},
	{high: 0.02, long: 0.9, goes: 2}}, 0.02}

// inAStrip is whether a place so far ahead of a strip's own, and so far to
// starboard, is in the strip or within a margin of it.
func (from strip) inAStrip(ahead, starboard, margin float64) bool {
	on := ahead*from.ahead + starboard*from.across
	aside := starboard*from.ahead - ahead*from.across
	return on >= from.near-margin && on <= from.far+margin &&
		math.Abs(aside) <= from.wide+margin
}

// litBy is the light at a place by each square whose middle lies in its strip or
// the margin of that, each asked by itself. Past the sheet's edge is flat water
// for light that goes in, and none for light that is thrown up.
func litBy(sheet *Sheet, place maths.Vec, bend bend) Falls {
	from := sheet.stripOf(place, bend)
	level, step := sheet.level(from)
	squares, wide := sheet.Level(level)
	long := len(squares) / wide
	aft := sheet.Aft + (step-sheet.Step)*half - place.X
	port := sheet.Port + (step-sheet.Step)*half - place.Z
	var sum gathered
	for at := range 9 * len(squares) {
		column, row := at%(3*wide)-wide, at/(3*wide)-long
		ahead, starboard := aft+float64(column)*step, port+float64(row)*step
		one, held := squareBy(squares, wide, column, row)
		if from.inAStrip(ahead, starboard, numbers.Margin*step) &&
			(held || !bend.thrown) {
			sum.takes(one, maths.V(-ahead, place.Y-one.high(), -starboard),
				step, bend)
		}
	}
	return sum.falls()
}

// squareBy is a square of some, so many in a row, by its column and its row, and
// whether there is one: where there is none it is flat water, as high as the
// nearest there is.
func squareBy(squares []Square, wide, column, row int) (one Square,
	held bool) {
	long := len(squares) / wide
	nearest := squares[max(0, min(row, long-1))*wide+
		max(0, min(column, wide-1))]
	if column >= 0 && row >= 0 && column < wide && row < long {
		return nearest, true
	}
	return Square{Height: nearest.Height, Open: 1}, false
}

// TestAPlaceIsLitByItsStripAndNoMore
//
//	tests: Sheet.falls, run, Sheet.near, strip.broader, strip.rows, strip.columns, inside
//	behaviour: only centres within the padded strip contribute even at sheet boundaries
//	anti-test of: TestLightGoesOnAndNotBack
//	added: 2026-12-24
func TestAPlaceIsLitByItsStripAndNoMore(t *testing.T) {
	sheet := NewSheet([2]float64{-1.1, -0.6}, [2]float64{0.9, 0.8}, 0.05,
		crossing)
	for _, sun := range append([]Sun{overhead}, suns...) {
		for _, at := range [][2]float64{{0.3, 0.1}, {-1.08, -0.55},
			{2.05, 0.95}, {-1.08, 0.95}, {-1.3, 0.2}, {0.2, -0.9}} {
			for _, up := range []float64{-0.9, -0.2, 0.2, 0.5} {
				litByItsStrip(t, sheet, maths.V(at[0], up, at[1]), sun)
			}
		}
	}
	rapid.Check(t, func(t *rapid.T) {
		litByItsStrip(t, sheet, maths.V(
			rapid.Float64Range(-1.6, 2.6).Draw(t, "ahead"),
			rapid.Float64Range(-0.6, 0.6).Draw(t, "up"),
			rapid.Float64Range(-0.9, 1.3).Draw(t, "to starboard")),
			anySun(t, 0.5))
	})
}

// litByItsStrip fails the test where a sheet lights a place by a sun otherwise
// than the squares do that lie in the place's strip.
func litByItsStrip(t tester, sheet *Sheet, place maths.Vec, sun Sun) {
	t.Helper()
	bend := turned(sun, water, place.Y > 0)
	got, want := sheet.falls(place, bend), litBy(sheet, place, bend)
	if !(math.Abs(got.Share-want.Share) <= 1e-12*want.Share &&
		got.From.Near(want.From, 1e-12) &&
		math.Abs(got.Far-want.Far) <= 1e-12) {
		t.Errorf("at %v by a sun at %v: %+v, not %+v", place, sun.Toward, got,
			want)
	}
}

// TestLightGoesOnAndNotBack
//
//	tests: gathered.takes
//	behaviour: transmission and reflection stay on their own sides and scale with openness
//	anti-test of: TestAPlaceIsLitByItsStripAndNoMore
//	added: 2026-12-24
func TestLightGoesOnAndNotBack(t *testing.T) {
	const step = 1.0 / 32
	sheet, bend := sheetOf(step, calm), turned(suns[0], water, false)
	near(t, "a square over it", sheet.Under(maths.V(0, step, 0), overhead,
		water).Share, Flat(overhead, water).Share, 0.012)
	for _, off := range []float64{1.01 * step, 0.3} {
		over := sheet.Under(maths.V(0, off, 0), overhead, water)
		under := sheet.Over(maths.V(0, -off, 0), overhead, water)
		if over != (Falls{}) || under != (Falls{}) {
			t.Errorf("%g off it %+v goes back up, and %+v down", off, over,
				under)
		}
	}
	var whole, part gathered
	one, off := Square{Open: 1, Ahead: 0.1, Across: -0.05},
		maths.V(0.02, -0.1, 0.01)
	whole.takes(one, off, step, bend)
	one.Open = quarter
	part.takes(one, off, step, bend)
	near(t, "a quarter open", part.falls().Share, whole.falls().Share/4, 1e-12)
}

// TestNoneOfTheLightIsLostUnderSteepWaves
//
//	tests: Sheet.falls, gathered.takes, bend.off
//	behaviour: flux below steep waves matches the light admitted from a low sun
//	anti-test of: TestWavesThatFaceAwayLeaveShade
//	added: 2026-12-24
func TestNoneOfTheLightIsLostUnderSteepWaves(t *testing.T) {
	const looks = 50
	steep := swell{high: 0.05, long: 0.5}
	sheet := sheetOf(0.0125, steep)
	for _, sun := range []Sun{slanting(-0.9, 0.25, 0.2),
		slanting(0.3, 0.25, 0.9)} {
		var goes, letIn float64
		for look := range looks {
			ahead := steep.long * float64(look) / looks
			got := sheet.Under(maths.V(ahead, -0.2, 0), sun, water)
			goes += got.Share * got.From.Y / looks
			letIn += turned(sun, water, false).off(
				steep.Climbs(ahead, 0)).light / looks
		}
		near(t, "what goes down", goes, letIn, 0.02)
	}
}

// TestWavesThatFaceAwayLeaveShade
//
//	tests: bend.off, gathered.takes
//	behaviour: just under the back of a steep wave there is far less light of a low sun than just under its face
//	anti-test of: TestNoneOfTheLightIsLostUnderSteepWaves
//	added: 2026-12-24
func TestWavesThatFaceAwayLeaveShade(t *testing.T) {
	steep := swell{high: 0.05, long: 0.5}
	sheet, sun := sheetOf(0.0125, steep), slanting(-0.9, 0.25, 0)
	face := sheet.Under(maths.V(0.375, -0.03, 0), sun, water).Share
	back := sheet.Under(maths.V(0.125, -0.03, 0), sun, water).Share
	if !(face > 0 && back >= 0 && back < face/4) {
		t.Errorf("under its face there is %g, and under its back %g", face,
			back)
	}
}

// comes is from how far toward a strip's way light comes to a place a metre
// under water, or over it, that climbs so far toward that way and so far to
// starboard of it, and from how far to starboard.
func (from strip) comes(bend bend, on, aside float64) (far, beside float64) {
	way := bend.off(on*from.ahead-aside*from.across,
		on*from.across+aside*from.ahead).way
	way = way.Scale(-1 / math.Abs(way.Y))
	return way.X*from.ahead + way.Z*from.across,
		way.Z*from.ahead - way.X*from.across
}

// reachesRight fails the test where a strip does not go from the nearest place to
// the furthest that light comes from by water that climbs so far, for a place
// that lies so deep at the least and at the most, or not as far to each side.
func (from strip) reachesRight(t *testing.T, bend bend, climbs, shallow,
	deep float64) {
	t.Helper()
	one, _ := from.comes(bend, climbs, 0)
	other, _ := from.comes(bend, -climbs, 0)
	_, beside := from.comes(bend, 0, climbs)
	least, most := math.Min(one, other), math.Max(one, other)
	near(t, "its near end", from.near, math.Min(least*shallow, least*deep), 0.1)
	near(t, "its far end", from.far, most*deep, 0.1)
	if wide := math.Abs(beside) * deep; !(from.wide >= 0.99*wide &&
		from.wide <= 2*wide) {
		t.Errorf("it is %g to each side, and light comes from %g", from.wide,
			wide)
	}
}

// TestAStripReachesAsFarAsSteepWavesBendTheLight
//
//	tests: Sheet.stripOf, Sheet.between, Numbers
//	behaviour: the strip spans the extremes of displacement for steep slopes in both directions
//	anti-test of: TestAPlaceLiesAsDeepAsTheWaterOverIt
//	added: 2026-12-24
func TestAStripReachesAsFarAsSteepWavesBendTheLight(t *testing.T) {
	const deep, varies = 0.5, 0.002
	flat := sheetOf(0.05, rippled{calm, varies})
	climbs := numbers.Reaches * math.Sqrt(varies/2)
	for _, sun := range append([]Sun{overhead}, suns...) {
		for _, up := range []float64{deep, -deep} {
			bend := turned(sun, water, up > 0)
			flat.stripOf(maths.V(0.1, up, 0.2), bend).reachesRight(t, bend,
				climbs, deep, deep)
		}
	}
	// where the water climbs toward the light a place lies deeper there
	bend := turned(suns[2], water, false)
	way := bend.off(0, 0).way.Neg()
	slope := bowl{ahead: 0.25 * way.X, across: 0.25 * way.Z}
	sheet := sheetOf(0.01, slope)
	rises := (slope.ahead*way.X + slope.across*way.Z) / way.Y
	sheet.stripOf(maths.V(0, -deep, 0), bend).reachesRight(t, bend,
		numbers.Reaches*math.Hypot(slope.ahead, slope.across)*math.Sqrt(half),
		deep, deep*(1+rises))
}

// TestAPlaceLiesAsDeepAsTheWaterOverIt
//
//	tests: Sheet.between, Sheet.stands
//	behaviour: depth follows long waves at the receiver and source and clamps at the boundary
//	anti-test of: TestAStripReachesAsFarAsSteepWavesBendTheLight
//	added: 2026-12-24
func TestAPlaceLiesAsDeepAsTheWaterOverIt(t *testing.T) {
	const low, high, step = -1.0, 1.5, 1.0 / 64
	slope := bowl{high: 2, ahead: 0.3, across: 0.2}
	sheet := NewSheet([2]float64{low, low}, [2]float64{high, high}, step, slope)
	// as far off as half of a longer square of the water, and that one's half
	long := step * float64(int(1)<<numbers.Smooths) * half
	most := (slope.ahead+slope.across)*long + 1e-6
	for at := range 90 * 90 {
		ahead, across := float64(at%90)*0.033-1.4, float64(at/90)*0.033-1.4
		want, _ := slope.Height(math.Max(low+long, math.Min(ahead, high-long)),
			math.Max(low+long, math.Min(across, high-long)))
		if got := sheet.stands(ahead, across); !(math.Abs(got-want) <= most) {
			t.Fatalf("at %g, %g it stands %g, not %g", ahead, across, got, want)
		}
	}
	over, _ := slope.Height(0.1, -0.2)
	for _, each := range []struct{ under, on, goes float64 }{{0.3, 1, 3},
		{0.5, -1, 1}} {
		there := each.under + each.under*each.goes*each.on*
			(slope.ahead*0.6+slope.across*0.8)
		shallow, deep := sheet.between(maths.V(0.1, over-each.under, -0.2),
			strip{ahead: 0.6 * each.on, across: 0.8 * each.on}, each.goes)
		if !(math.Abs(shallow-math.Min(each.under, there)) <= 2*most &&
			math.Abs(deep-math.Max(each.under, there)) <= 2*most) {
			t.Errorf("%g under it and %g it lies %g to %g deep", each.under,
				there, shallow, deep)
		}
	}
}

// TestNoMoreThanMostSquaresAreLookedAt
//
//	tests: Sheet.level, strip.columns, inside
//	behaviour: the budget selects coarser levels as needed and includes rows touching the edge
//	anti-test of: TestPastItsEdgeASheetIsFlat
//	added: 2026-12-24
func TestNoMoreThanMostSquaresAreLookedAt(t *testing.T) {
	const step = 1.0 / 32
	sheet, side := sheetOf(step, calm),
		math.Sqrt(float64(numbers.Most))-2*numbers.Margin
	for _, each := range []struct {
		long, wide float64
		level      int
	}{{side, side, 0}, {side + half, side, 1}, {side, side + half, 1},
		{1e6, 1e6, Levels - 1}} {
		level, long := sheet.level(strip{ahead: 1, near: 10 * step,
			far: (10 + each.long) * step, wide: each.wide * step / 2})
		if level != each.level || long != step*float64(int(1)<<level) {
			t.Errorf("%g by %g squares are taken on level %d, %g long",
				each.long, each.wide, level, long)
		}
	}
	for _, each := range []struct {
		from             strip
		row, first, last float64
	}{{strip{ahead: 1, near: 1, far: 2, wide: 0.5}, -0.5, 1, 2},
		{strip{ahead: 1, near: 1, far: 2, wide: 0.5}, 0.5, 1, 2},
		{strip{across: 1, near: 1, far: 2, wide: 0.5}, 1, -0.5, 0.5},
		{strip{across: 1, near: 1, far: 2, wide: 0.5}, 2, -0.5, 0.5}} {
		if first, last := each.from.columns(each.row); first != each.first ||
			last != each.last {
			t.Errorf("row %g of %+v goes from %g to %g", each.row, each.from,
				first, last)
		}
	}
}

// TestPastItsEdgeASheetIsFlat
//
//	tests: Sheet.near
//	behaviour: outside samples are flat open water at the nearest edge height on every level
//	anti-test of: TestNoMoreThanMostSquaresAreLookedAt
//	added: 2026-12-24
func TestPastItsEdgeASheetIsFlat(t *testing.T) {
	sheet := NewSheet([2]float64{-1, -0.5}, [2]float64{2, 1}, 0.05, crossing)
	for level := range Levels {
		squares, wide := sheet.Level(level)
		for row := -1; row <= len(squares)/wide; row++ {
			for column := -1; column <= wide; column++ {
				want, _ := squareBy(squares, wide, column, row)
				if got := sheet.near(level, column, row); got != want {
					t.Fatalf("on level %d square %d, %d is %+v, not %+v",
						level, column, row, got, want)
				}
			}
		}
	}
}
