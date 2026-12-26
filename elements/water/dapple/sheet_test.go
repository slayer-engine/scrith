package dapple

import (
	"math"
	"runtime"
	"testing"
)

// bowl is water that is hollowed alike all over: how high it stands about the
// middle of its frame, how far it climbs there each way, how it is hollowed each
// way and between them, and how much its climbs vary by ripples besides.
type bowl struct {
	high, ahead, across                   float64
	aheadAhead, aheadAcross, acrossAcross float64
	varies                                float64
}

// Height is how high it stands at a place.
func (bowl bowl) Height(ahead, across float64) (float64, bool) {
	return bowl.high + bowl.ahead*ahead + bowl.across*across +
		bowl.aheadAhead*ahead*ahead/2 + bowl.aheadAcross*ahead*across +
		bowl.acrossAcross*across*across/2, true
}

// Climbs is how far it climbs there in a metre each way.
func (bowl bowl) Climbs(ahead, across float64) (onAhead, onAcross float64) {
	return bowl.ahead + bowl.aheadAhead*ahead + bowl.aheadAcross*across,
		bowl.across + bowl.aheadAcross*ahead + bowl.acrossAcross*across
}

// Ripples is how much its climbs vary by ripples.
func (bowl bowl) Ripples() float64 { return bowl.varies }

// sides is how many squares lie next to one along a row or a column of so many.
func sides(at, count int) (beside float64) {
	if at > 0 {
		beside++
	}
	if at < count-1 {
		beside++
	}
	return beside
}

// squareAt is what a square of a sheet of it is, by where its middle lies, how
// long its side is, how many of the first squares that is, and how many squares
// lie next to it each way: it is as hollowed as those say.
func (bowl bowl) squareAt(ahead, across, step float64, count int, onAhead,
	onAcross float64) Square {
	high, _ := bowl.Height(ahead, across)
	each := step / float64(count)
	// how much the squares of the first ones' places vary about the middle
	spread := each * each * (float64(count*count) - 1) / 12
	high += (bowl.aheadAhead + bowl.acrossAcross) * spread / 2
	climbs, aside := bowl.Climbs(ahead, across)
	return Square{Open: 1, Ahead: float32(climbs), Across: float32(aside),
		Height:       float32(high),
		AheadAhead:   float32(bowl.aheadAhead * onAhead / 2),
		AcrossAcross: float32(bowl.acrossAcross * onAcross / 2),
		AheadAcross:  float32(bowl.aheadAcross * (onAhead + onAcross) / 4),
		Rough:        float32(bowl.varies)}
}

// likeEach is how far one square is from another in whichever it is furthest.
func likeEach(one, other Square) (most float64) {
	for _, off := range []float32{one.Height - other.Height,
		one.Open - other.Open, one.Ahead - other.Ahead,
		one.Across - other.Across,
		one.AheadAhead - other.AheadAhead, one.AheadAcross - other.AheadAcross,
		one.AcrossAcross - other.AcrossAcross, one.Rough - other.Rough} {
		most = math.Max(most, math.Abs(float64(off)))
	}
	return most
}

// TestEverySquareIsAsTheWaterOverIt
//
//	tests: NewSheet, squares, squareOf, hollow, beside, halved, together, Sheet.Level
//	behaviour: every level follows local height, slope, curvature and ripple roughness
//	anti-test of: TestASheetEndsWhereItsSquaresDo
//	added: 2026-12-24
func TestEverySquareIsAsTheWaterOverIt(t *testing.T) {
	over := bowl{high: 2, ahead: 0.1, across: -0.07, aheadAhead: 0.3,
		aheadAcross: -0.4, acrossAcross: 0.2, varies: 0.003}
	const aft, port, step = -0.9, -0.1, 0.02
	sheet := NewSheet([2]float64{aft, port}, [2]float64{1, 0.3}, step, over)
	if sheet.Ahead != 96 || sheet.Across != 32 || len(sheet.levels) != 6 {
		t.Fatalf("it is %d by %d squares, on %d levels", sheet.Ahead,
			sheet.Across, len(sheet.levels))
	}
	for level := range Levels {
		squares, wide := sheet.Level(level)
		count, long := 1<<level, len(squares)/wide
		side := step * float64(count)
		for at, one := range squares {
			column, row := at%wide, at/wide
			onAhead, onAcross := sides(column, wide), sides(row, long)
			want := over.squareAt(aft+(float64(column)+half)*side,
				port+(float64(row)+half)*side, side, count, onAhead, onAcross)
			if onAhead < 2 || onAcross < 2 {
				// an edge is rough by the hollow that it does not know of
				want.Rough = one.Rough
			}
			if !(likeEach(one, want) <= 2e-5) {
				t.Fatalf("on level %d square %d, %d is %+v, not %+v", level,
					column, row, one, want)
			}
		}
	}
}

// TestASheetEndsWhereItsSquaresDo
//
//	tests: Sheet.Holds, NewSheet, inParallel
//	behaviour: the sheet includes its first corner, excludes its far edge and restores the thread count
//	anti-test of: TestEverySquareIsAsTheWaterOverIt
//	added: 2026-12-24
func TestASheetEndsWhereItsSquaresDo(t *testing.T) {
	const step, hair, threads = 1.0 / 32, 1e-9, 3
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(threads))
	sheet := NewSheet([2]float64{-1, -0.5}, [2]float64{1, 0.5}, step, calm)
	if got := runtime.GOMAXPROCS(0); got != threads {
		t.Errorf("there were %d threads, and now %d", threads, got)
	}
	for name, each := range map[string]struct {
		ahead, across float64
		held          bool
	}{
		"its first corner":        {-1, -0.5, true},
		"its first square":        {-1 + step/2, -0.5 + step/2, true},
		"a hair short of all":     {1 - hair, 0.5 - hair, true},
		"a hair before its start": {-1 - hair, 0, false},
		"a hair past one side":    {0, -0.5 - hair, false},
		"its end":                 {1, 0, false},
		"its other side":          {0, 0.5, false}} {
		if got := sheet.Holds(each.ahead, each.across); got != each.held {
			t.Errorf("it holds %s: %t", name, got)
		}
	}
}
