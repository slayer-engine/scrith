package maths_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// the box every hit is made against: the two corners of vectors.csv.
func unitBox(test reporter) maths.Box {
	test.Helper()
	return maths.Box{Min: vector(test, "box min"), Max: vector(test, "box max")}
}

// TestABoxIsMetWhereARayCrossesIt
//
//	tests: Box.Hit
//	behaviour: a box is met where a ray enters it and left where it leaves it, for each crossing ray of hits.csv
//	added: 2026-11-01
//
// The entry and exit lie between near and far.
func TestABoxIsMetWhereARayCrossesIt(test *testing.T) {
	for _, row := range read(test, hitsFile) {
		met, err := strconv.ParseBool(row["ok"])
		if err != nil {
			test.Fatal(err)
		}
		if !met {
			continue
		}
		enter, left, ok := hit(test, row)
		if !ok || enter != float(test, row, "enter") ||
			left != float(test, row, "left") {
			test.Errorf("%s: %v, %v, %v; want %v, %v, true", row["name"], enter,
				left, ok, row["enter"], row["left"])
		}
	}
}

// hit is the unit box's answer to the ray a row of hits.csv names.
func hit(test reporter, row map[string]string) (float64, float64, bool) {
	test.Helper()
	ray := maths.Ray{At: vector(test, row["at"]), Dir: vector(test, row["dir"])}
	return unitBox(test).Hit(ray, float(test, row, "near"), float(test, row, "far"))
}

// TestAnInfiniteReachMeetsNothing
//
//	tests: Box.Hit
//	behaviour: nothing is met where enter is plus infinity or leave minus infinity, each row naming its guard
//	added: 2026-11-01
func TestAnInfiniteReachMeetsNothing(test *testing.T) {
	inf := math.Inf(infinity)
	for _, row := range []struct {
		name      string
		box       maths.Box
		at, dir   maths.Vec
		near, far float64
	}{
		// the final guard on leave: Min clears the no-number far to minus infinity
		{"a nan far past a ray at infinity", unitBox(test),
			maths.V(inf, nought, nought), maths.XAxis, -inf, math.NaN()},
		// the early return: x leaves leave as no number
		{"a face at infinity on x, then a face on y", maths.Box{
			Min: maths.V(-inf, -unity, -unity), Max: maths.V(inf, unity, unity)},
			maths.V(inf, inf, nought), maths.V(unity, unity, nought), -inf, unity},
		// the final guard on leave: x's minus infinity clears y's no number
		{"a face at infinity on y, then a face on x", maths.Box{
			Min: maths.V(-unity, -inf, -unity), Max: maths.V(unity, inf, unity)},
			maths.V(inf, inf, nought), maths.V(unity, unity, nought), -inf, unity},
		// the final guard on leave: no no-number at all, both distances overflow
		{"a way too short to reach anything, pointing away", unitBox(test),
			vector(test, "high above"), vector(test, "tiny up"), -inf, inf},
		// the final guard on enter: no no-number at all, both distances overflow
		{"a way too short to reach anything, pointing in", unitBox(test),
			vector(test, "high above"), vector(test, "tiny down"), -inf, inf},
	} {
		enter, left, ok := row.box.Hit(maths.Ray{At: row.at, Dir: row.dir}, row.near, row.far)
		if ok || enter != nought || left != nought {
			test.Errorf("%s: %v, %v, %v; want nothing", row.name, enter, left, ok)
		}
	}
}

// TestTheSameReachFromNumbersIsMet
//
//	tests: Box.Hit
//	behaviour: the reaches of infinite-reaches.csv, made from numbers, are met as worked
//	anti-test of: TestAnInfiniteReachMeetsNothing
//	added: 2026-11-01
//
// The last reach is long enough to reach.
func TestTheSameReachFromNumbersIsMet(test *testing.T) {
	rows := read(test, infiniteReachesFile)
	if len(rows) == nought {
		test.Fatal("no reaches to meet")
	}
	for _, row := range rows {
		box := maths.Box{Min: vector(test, row["min"]), Max: vector(test, row["max"])}
		ray := maths.Ray{At: vector(test, row["at"]), Dir: vector(test, row["dir"])}
		enter, left, ok := box.Hit(ray, float(test, row, "near"), float(test, row, "far"))
		if !ok || enter != float(test, row, "enter") || left != float(test, row, "left") {
			test.Errorf("%s: %v, %v, %v; want %v, %v, true", row["name"], enter, left, ok,
				row["enter"], row["left"])
		}
	}
}

// TestAFlatBoxIsMetAtTheZerosItIsGiven
//
//	tests: Box.Hit
//	behaviour: a box flat in x, with minus and plus zero faces, is met at those zeros, signs never swapped
//	added: 2026-11-01
//
// The signs are never swapped, whichever way round the faces are given.
func TestAFlatBoxIsMetAtTheZerosItIsGiven(test *testing.T) {
	minus, plus := math.Copysign(nought, -unity), math.Copysign(nought, unity)
	ray := maths.Ray{At: maths.V(nought, nought, nought), Dir: maths.XAxis}
	for _, row := range []struct {
		name         string
		min, max     float64
		wantEnterNeg bool
		wantLeaveNeg bool
	}{
		{"minus face first", minus, plus, true, false},
		{"plus face first", plus, minus, false, true},
	} {
		box := maths.Box{Min: maths.V(row.min, nought, nought), Max: maths.V(row.max, nought, nought)}
		enter, left, ok := box.Hit(ray, minus, plus)
		if !ok || enter != nought || left != nought {
			test.Fatalf("%s: %v, %v, %v; want zeros", row.name, enter, left, ok)
		}
		if math.Signbit(enter) != row.wantEnterNeg || math.Signbit(left) != row.wantLeaveNeg {
			test.Errorf("%s: enter negative %v, left negative %v; want %v, %v", row.name,
				math.Signbit(enter), math.Signbit(left), row.wantEnterNeg, row.wantLeaveNeg)
		}
	}
}

// TestTheBoxOfNoEdgeReachesEveryWay
//
//	tests: Everywhere
//	behaviour: the corners of the box of no edge are at infinity on every axis, minus below and plus above
//	added: 2026-11-01
func TestTheBoxOfNoEdgeReachesEveryWay(test *testing.T) {
	everywhere := maths.Everywhere()
	for _, corner := range []maths.Vec{everywhere.Min, everywhere.Max} {
		for _, part := range []float64{corner.X, corner.Y, corner.Z} {
			if !math.IsInf(part, unity) && !math.IsInf(part, -unity) {
				test.Errorf("a corner %v is not at infinity", corner)
			}
		}
	}
	if everywhere.Min.X >= nought || everywhere.Max.X <= nought {
		test.Error("the corners are the wrong way round")
	}
}

// TestEmptyBoundsStartsWithInvertedCorners
//
//	tests: EmptyBounds
//	behaviour: the neutral bounds for a union have plus infinity for Min and minus infinity for Max on each axis
//	anti-test of: TestTheBoxOfNoEdgeReachesEveryWay
//	added: 2026-11-01
func TestEmptyBoundsStartsWithInvertedCorners(test *testing.T) {
	box := maths.EmptyBounds()
	minimum := maths.V(math.Inf(unity), math.Inf(unity), math.Inf(unity))
	maximum := minimum.Neg()
	if box.Min != minimum || box.Max != maximum {
		test.Fatalf("empty bounds = %+v, want min %v and max %v", box, minimum, maximum)
	}
}
