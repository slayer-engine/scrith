package hexes

import (
	"math"
	"testing"
)

// a flat extent of a negative size has no tiles, rather than panicking.

// TestAFlatOfNoSizeHasNoTiles
//
//	tests: Flat.Tiles
//	behaviour: a flat extent of a negative size across or down has no tiles
//	anti-test of: TestFlatTilesAreRowByRowAndAllocateWhatTheyHold
//	added: 2026-11-01
func TestAFlatOfNoSizeHasNoTiles(t *testing.T) {
	for _, flat := range []Flat{{Step: 1, Across: -2, Down: 3},
		{Step: 1, Across: 3, Down: -1}} {
		if tiles := flat.Tiles(); len(tiles) != 0 {
			t.Errorf("%+v has %d tiles", flat, len(tiles))
		}
	}
}

// somewhere on a sphere is always on it: the middle of the cube the three
// numbers span is a direction too.

// TestSomewhereIsOnTheSphere
//
//	tests: Sphere.Somewhere
//	behaviour: three shares, the middle of the cube and a corner among them, give a direction of length one
//	added: 2026-11-01
func TestSomewhereIsOnTheSphere(t *testing.T) {
	for _, abc := range [][3]float64{{0.5, 0.5, 0.5}, {0, 0, 0},
		{0.9, 0.1, 0.5}} {
		point := (Sphere{Splits: 4}).Somewhere(abc[0], abc[1], abc[2])
		if !(math.Abs(point.Len()-1) <= 1e-12) {
			t.Errorf("somewhere %v is %v, %v long", abc, point, point.Len())
		}
	}
}

// a sphere for a spacing that is no number is the coarsest, and for one of zero
// or less, or so fine its tiles would not count, the finest that counts in an
// int64: never a count less than zero, nor one that differs between machines.

// TestASphereForAnySpacingCounts
//
//	tests: SphereFor
//	behaviour: no-number spacing gives the coarsest sphere; zero, negative or too fine gives the finest counted
//	added: 2026-11-01
//
// The finest is the finest that counts in an int64, and no count is ever
// under twelve.
func TestASphereForAnySpacingCounts(t *testing.T) {
	for _, radians := range []float64{math.NaN(), math.Inf(1), 0, -1, 1e-12,
		1e-300} {
		sphere := SphereFor(radians)
		if sphere.Splits < 1 || sphere.Splits > finest || sphere.count() < 12 {
			t.Errorf("for %v: N %d, %d tiles", radians, sphere.Splits, sphere.count())
		}
	}
	if SphereFor(math.NaN()).Splits != 1 || SphereFor(0).Splits != finest {
		nanSplits := SphereFor(math.NaN()).Splits
		noughtSplits := SphereFor(0).Splits
		t.Errorf("NaN is %d, nought is %d", nanSplits,
			noughtSplits)
	}
}

// TestASphereForAnOrdinarySpacingIsNotMoved
//
//	tests: SphereFor
//	behaviour: the edge over forty is forty splits, not clamped to the coarsest or the finest
//	anti-test of: TestASphereForAnySpacingCounts
//	added: 2026-11-01
func TestASphereForAnOrdinarySpacingIsNotMoved(t *testing.T) {
	if SphereFor(edge/40).Splits != 40 {
		t.Errorf("an ordinary spacing moved: %d", SphereFor(edge/40).Splits)
	}
}

// the rung below the finest is the finest, and every rung down to it counts its
// tiles: never a count less than zero.

// TestTheFinestHasNoFinerRung
//
//	tests: Sphere.Finer
//	behaviour: forty rungs down from one split is the finest, and every rung counts its tiles, never under twelve
//	anti-test of: TestTheFinestAndTheRungsToIt
//	added: 2026-11-01
func TestTheFinestHasNoFinerRung(t *testing.T) {
	sphere := Sphere{Splits: 1}
	for range 40 {
		sphere = sphere.Finer().(Sphere)
		if sphere.count() < 12 {
			t.Fatalf("%+v counts %d tiles", sphere, sphere.count())
		}
	}
	if sphere.Splits != finest {
		t.Errorf("forty rungs down is %+v, not the finest", sphere)
	}
}
