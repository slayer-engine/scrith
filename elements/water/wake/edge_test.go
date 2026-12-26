package wake

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// lineOf is a body's line on the water, on a plan as fine as Raise makes for
// it, and how long the line is.
func lineOf(t *testing.T, faces []Face) (line []edge, grid plan,
	long float64) {
	t.Helper()
	body := bodyOf(t, faces)
	planned := windowsOver(body.wet)
	grid = planOver(body.wet, planned[len(planned)-1].Step/finer)
	line = body.edges(grid, body.shut(grid, 0))
	for _, one := range line {
		long += one.long
	}
	return line, grid, long
}

// TestABodysLineGoesRoundIt
//
//	tests: Body.edges, Face.upright, edge.cut, plan.marks
//	behaviour: a box has its four sides, in short pieces that all look outward
//	anti-test of: TestASkinInsideABodyIsNoneOfItsLine
//	added: 2026-12-23
func TestABodysLineGoesRoundIt(t *testing.T) {
	// whichever way round its faces are given
	for name, faces := range map[string][]Face{
		"one way":   box(-2, 2, -0.5, 0.5, -0.4, 0.4),
		"the other": box(2, -2, -0.5, 0.5, -0.4, 0.4)} {
		line, grid, long := lineOf(t, faces)
		if math.Abs(long-10) > 0.1 {
			t.Errorf("%s, the line is %g metres long", name, long)
		}
		for _, one := range line {
			if one.out.Dot(one.at) <= 0 || math.Abs(one.out.Len()-1) > 1e-9 ||
				one.upright != 1 || one.long > grid.step+1e-9 {
				t.Fatalf("%s, a piece is %+v", name, one)
			}
		}
	}
	slope := Face{{}, {X: 1}, {Y: 1, Z: 1}}
	if got := slope.upright(); math.Abs(got-math.Sqrt2/2) > 1e-12 {
		t.Errorf("a face that leans half over is %g upright", got)
	}
}

// TestASkinInsideABodyIsNoneOfItsLine
//
//	tests: Body.edges, plan.single
//	behaviour: a wall within, a loose sheet and a stripe on the side add no line
//	anti-test of: TestABodysLineGoesRoundIt
//	added: 2026-12-23
func TestASkinInsideABodyIsNoneOfItsLine(t *testing.T) {
	hull := box(-2, 2, -0.5, 0.5, -0.4, 0.4)
	sheet := func(oneX, oneZ, otherX, otherZ float64) []Face {
		return quad(maths.V(oneX, -0.2, oneZ), maths.V(otherX, -0.2, otherZ),
			maths.V(otherX, 0.2, otherZ), maths.V(oneX, 0.2, oneZ))
	}
	for name, more := range map[string][]Face{
		"a wall across it":   sheet(0, -0.4, 0, 0.4),
		"a sheet off by it":  sheet(-1, 2, 1, 2),
		"a stripe on a side": sheet(-1, 0.501, 1, 0.501)} {
		_, _, long := lineOf(t, append(append([]Face{}, hull...), more...))
		// a stripe may count as a slanting line does, and no more
		if long > 10+2*(math.Sqrt2-1)+0.1 {
			t.Errorf("%s makes the line %g metres long", name, long)
		}
	}
}

// TestAnEdgeTwiceAsFastThrowsFourTimesAsFar
//
//	tests: edge.thrown
//	behaviour: what is thrown goes by the speed squared, lower from a flat skin
//	anti-test of: TestASideThrowsNothing
//	added: 2026-12-23
func TestAnEdgeTwiceAsFastThrowsFourTimesAsFar(t *testing.T) {
	half := maths.V(0.5, 0, math.Sqrt(3)/2)
	wall := edge{out: half, long: 1, upright: 1}
	slow, fast := wall.thrown(6), wall.thrown(12)
	for name, part := range map[string]float64{"out": fast.out / slow.out,
		"aft": fast.aft / slow.aft, "gives": fast.gives / slow.gives} {
		if math.Abs(part-4) > 1e-9 {
			t.Errorf("twice as fast, %s is %g times as much", name, part)
		}
	}
	flat := edge{out: half, long: 1, upright: 0.3}.thrown(6)
	if flat.aft >= slow.aft || flat.out/flat.aft <= slow.out/slow.aft {
		t.Errorf("a flat skin throws %+v and a wall %+v", flat, slow)
	}
}

// TestASideThrowsNothing
//
//	tests: edge.thrown
//	behaviour: a side, an after end and a slow bow throw nothing white
//	anti-test of: TestAnEdgeTwiceAsFastThrowsFourTimesAsFar
//	added: 2026-12-23
func TestASideThrowsNothing(t *testing.T) {
	for name, one := range map[string]edge{
		"a side":       {out: maths.V(0, 0, 1), upright: 1},
		"an after end": {out: maths.V(-1, 0, 0), upright: 1},
		"a slow bow":   {out: maths.V(0.05, 0, 1), upright: 1}} {
		if got := one.thrown(9); got.gives != 0 {
			t.Errorf("%s throws %+v", name, got)
		}
	}
}

// TestAnEndCutSquareBoilsWhite
//
//	tests: edge.boiled, edge.stirred
//	behaviour: a square end boils most, and a side stirs more the further aft
//	anti-test of: TestASlowBodyTurnsNoWaterOver
//	added: 2026-12-23
func TestAnEndCutSquareBoilsWhite(t *testing.T) {
	square := edge{out: maths.V(-1, 0, 0), upright: 1}.boiled(9)
	drawn := edge{out: maths.V(-0.2, 0, 0.98), upright: 1}.boiled(9)
	// the water behind each metre of it, by how many layers lie there
	if math.Abs(square.gives-9*boiling) > 1e-9 || square.out != 0 ||
		math.Abs(square.aft-9*boils) > 1e-9 ||
		!(drawn.gives < square.gives/20) {
		t.Errorf("a square end boils %+v and a drawn one %+v", square, drawn)
	}
	near, far := edge{}.stirred(9, 10), edge{}.stirred(9, 20)
	if !(near.gives > 0) || math.Abs(far.gives-2*near.gives) > 1e-9 ||
		math.Abs(far.out-2*near.out) > 1e-9 {
		t.Errorf("ten metres aft it stirs %+v, and twenty %+v", near, far)
	}
}

// TestASlowBodyTurnsNoWaterOver
//
//	tests: edge.boiled, edge.stirred
//	behaviour: at three metres a second, and where it faces ahead, none boils
//	anti-test of: TestAnEndCutSquareBoilsWhite
//	added: 2026-12-23
func TestASlowBodyTurnsNoWaterOver(t *testing.T) {
	after := edge{out: maths.V(-1, 0, 0), upright: 1}
	if got := after.boiled(3).gives + after.stirred(3, 20).gives; got != 0 {
		t.Errorf("a slow body whitens %g", got)
	}
	if got := (edge{out: maths.V(1, 0, 0)}).boiled(9).gives; got != 0 {
		t.Errorf("a stem boils %g", got)
	}
}

// pond is a small window all about its frame's origin.
func pond() *Window { return windowAt(-10, -5, 0.1, 200, 100) }

// TestAllThatIsMadeIsLaidDown
//
//	tests: Window.lays, Window.drops
//	behaviour: what one piece makes is all there, out and aft of it in its belt
//	anti-test of: TestNothingIsLaidAheadOfAPieceOrOffTheWindow
//	added: 2026-12-23
func TestAllThatIsMadeIsLaidDown(t *testing.T) {
	window := pond()
	makes := make([]float64, window.Ahead*window.Across)
	one := edge{at: maths.V(1, 0, 0), out: maths.V(0.6, 0, 0.8), long: 0.5,
		upright: 1}
	window.lays(makes, one, belt{out: 1, aft: 3, gives: 2})
	var all, aft, out float64
	for index, much := range makes {
		ahead, across := window.place(index)
		all += much * window.Step * window.Step
		if much > 0 {
			aft, out = math.Min(aft, ahead), math.Max(out, across)
		}
		if much > 0 && (ahead > 1+window.Step || across < -window.Step) {
			t.Fatalf("some is laid at %g ahead and %g across", ahead, across)
		}
	}
	if math.Abs(all-1) > 1e-9 {
		t.Errorf("%g of the one made is there", all)
	}
	if aft < 1+0.6-3-window.Step || aft > 0 || out > 0.8+window.Step ||
		out < 0.6 {
		t.Errorf("it goes %g aft and %g out", aft, out)
	}
}

// TestNothingIsLaidAheadOfAPieceOrOffTheWindow
//
//	tests: Window.lays, Window.drops
//	behaviour: what a stem throws ahead falls at it; what misses is left out
//	anti-test of: TestAllThatIsMadeIsLaidDown
//	added: 2026-12-23
func TestNothingIsLaidAheadOfAPieceOrOffTheWindow(t *testing.T) {
	window := pond()
	makes := make([]float64, window.Ahead*window.Across)
	stem := edge{out: maths.V(1, 0, 0), long: 1, upright: 1}
	window.lays(makes, stem, belt{out: 5, aft: 1, gives: 1})
	for index, much := range makes {
		if ahead, _ := window.place(index); much > 0 && ahead > window.Step {
			t.Fatalf("some is laid %g ahead of the stem", ahead)
		}
	}
	clear(makes)
	window.lays(makes, stem, belt{out: 5, aft: 1})
	for _, place := range [][2]float64{{-10.1, 0}, {9.95, 0}, {0, -5.1},
		{0, 4.95}, {math.NaN(), 0}} {
		window.drops(makes, place[0], place[1], 1)
	}
	for index, much := range makes {
		if much != 0 {
			t.Fatalf("sample %d has %g", index, much)
		}
	}
}
