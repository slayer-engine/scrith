package foam

import (
	"math"
	"testing"
)

// strolled calls look at places spread over a wide water, so many each way
// and none on a line of any net.
func strolled(count int, look func(east, south float64)) {
	for down := range count {
		for over := range count {
			look(1.7319*float64(over)+0.31*float64(down),
				1.4143*float64(down)-0.27*float64(over))
		}
	}
}

// pierced is the share of a place that is foam once the holes of every size
// have opened in a cover.
func pierced(east, south, width, cover, old float64) float64 {
	shown := Shown{Share: 1}
	for size := range holes {
		shown.pierced(size, east, south, width, cover, old)
	}
	return shown.Share
}

// TestTheLaceIsAsWhiteAsWasAsked
//
//	tests: Shown.pierced, whole, nearer
//	behaviour: over a wide water the share that is foam is the cover asked for
//	anti-test of: TestTheLaceHasHoles
//	added: 2026-12-23
func TestTheLaceIsAsWhiteAsWasAsked(t *testing.T) {
	const count = 160
	for _, old := range []float64{0, 0.5, 1} {
		for _, cover := range []float64{0.9, 0.5, 0.15} {
			var sum float64
			strolled(count, func(east, south float64) {
				sum += pierced(east, south, 0.001, cover, old)
			})
			near(t, "the share that is foam", sum/count/count, cover,
				0.03)
		}
	}
}

// TestTheLaceHasHoles
//
//	tests: Shown.pierced, whole
//	behaviour: a place is foam or it is not, and hardly any is between
//	anti-test of: TestTheLaceIsAsWhiteAsWasAsked
//	added: 2026-12-23
func TestTheLaceHasHoles(t *testing.T) {
	const count = 100
	white, bare := 0, 0
	strolled(count, func(east, south float64) {
		switch share := pierced(east, south, 0.0001, 0.5, 0.7); {
		case share > 0.95:
			white++
		case share < 0.05:
			bare++
		}
	})
	if white < 0.35*count*count || bare < 0.3*count*count {
		t.Errorf("%d places are foam and %d bare of %d", white, bare,
			count*count)
	}
}

// TestAWidePixelSeesNoHoles
//
//	tests: Shown.pierced
//	behaviour: a pixel wider than every hole has the cover, and no lumps
//	anti-test of: TestAHoleThatHasOpenedOnlyGrows
//	added: 2026-12-23
func TestAWidePixelSeesNoHoles(t *testing.T) {
	shown := Shown{Share: 1}
	for size := range holes {
		shown.pierced(size, 12.3, -4.5, 5, 0.4, 0.6)
	}
	near(t, "the share", shown.Share, 0.4, 1e-9)
	if shown.East != 0 || shown.South != 0 {
		t.Errorf("it leans %g and %g", shown.East, shown.South)
	}
}

// TestAHoleThatHasOpenedOnlyGrows
//
//	tests: Shown.pierced, whole
//	behaviour: as the cover falls no place gains foam
//	anti-test of: TestAWidePixelSeesNoHoles
//	added: 2026-12-23
func TestAHoleThatHasOpenedOnlyGrows(t *testing.T) {
	strolled(30, func(east, south float64) {
		before := 1.0
		for cover := 0.98; cover > 0; cover -= 0.02 {
			share := pierced(east, south, 0.01, cover, 0.5)
			if share > before+1e-9 {
				t.Fatalf("at %g, %g it goes from %g to %g", east, south,
					before, share)
			}
			before = share
		}
	})
}

// TestPlacesAreRankedEvenly
//
//	tests: web, nearer, drawn
//	behaviour: a tenth of all places is ranked in every tenth
//	anti-test of: TestAPlaceFurtherFromAnEdgeRanksHigher
//	added: 2026-12-23
func TestPlacesAreRankedEvenly(t *testing.T) {
	const count, parts = 200, 10
	var held [parts]int
	strolled(count, func(east, south float64) {
		held[min(int(parts*nearer(web(east, south, 7))), parts-1)]++
	})
	for part, places := range held {
		near(t, "a tenth", parts*float64(places)/count/count, 1, 0.06)
		if places == 0 {
			t.Errorf("no place ranks in tenth %d", part)
		}
	}
}

// TestAPlaceFurtherFromAnEdgeRanksHigher
//
//	tests: nearer
//	behaviour: the edge ranks nought, further in ranks higher, the middle one
//	anti-test of: TestPlacesAreRankedEvenly
//	added: 2026-12-23
func TestAPlaceFurtherFromAnEdgeRanksHigher(t *testing.T) {
	near(t, "the edge", nearer(0), 0, 0)
	before := 0.0
	for far := 0.01; far < 0.96; far += 0.01 {
		rank := nearer(far)
		if !(rank > before) {
			t.Fatalf("%g from an edge ranks %g, after %g", far, rank, before)
		}
		before = rank
	}
	near(t, "the middle of the widest cell", nearer(1.4), 1, 0)
}

// TestASwayIsAsStrongAsItSays
//
//	tests: sway, drawn, patched
//	behaviour: its mean square is Swaying, and patches keep the mean of the foam
//	anti-test of: TestTwoSwaysAreNotAlike
//	added: 2026-12-23
func TestASwayIsAsStrongAsItSays(t *testing.T) {
	const count = 300
	var mean, square, foam float64
	strolled(count, func(east, south float64) {
		one, other := sway(east, south, 3)
		if math.Abs(one) > 1 || math.Abs(other) > 1 {
			t.Fatalf("at %g, %g it sways %g and %g", east, south, one, other)
		}
		mean, square = mean+one+other, square+one*one+other*other
		foam += patched(60*east, 60*south, 1)
	})
	near(t, "its mean", mean/2/count/count, 0, 0.01)
	near(t, "its mean square", square/2/count/count, lace.Swaying, 0.005)
	near(t, "the foam in all patches", foam/count/count, 1, 0.03)
}

// TestTwoSwaysAreNotAlike
//
//	tests: sway, drawn
//	behaviour: another noise, and the other half of the same one, is another
//	anti-test of: TestASwayIsAsStrongAsItSays
//	added: 2026-12-23
func TestTwoSwaysAreNotAlike(t *testing.T) {
	const count = 200
	var halves, noises float64
	strolled(count, func(east, south float64) {
		one, other := sway(east, south, 3)
		next, _ := sway(east, south, 4)
		halves, noises = halves+one*other, noises+one*next
	})
	near(t, "what two halves share", halves/count/count/lace.Swaying, 0, 0.05)
	near(t, "what two noises share", noises/count/count/lace.Swaying, 0, 0.05)
}

// TestLacedFoamLeansAndFades
//
//	tests: Foam.Laced, Shown.pierced
//	behaviour: near by, fresh foam is lumpy, and old foam lies flatter
//	anti-test of: TestWaterWithNoFoamShowsNone
//	added: 2026-12-23
func TestLacedFoamLeansAndFades(t *testing.T) {
	const count = 60
	fresh := Foam{}.Made(2)
	old := fresh.Times(Left(60, 1))
	seen := func(lies Foam) (lean float64) {
		var shows, covers float64
		strolled(count, func(east, south float64) {
			one := lies.Laced(east, south, 0.001)
			lean += (one.East*one.East + one.South*one.South) / count / count
			shows += one.Share / count / count
			covers += Cover(lies.Layers()*
				patched(east, south, lies.Old())) / count / count
		})
		near(t, "what shows of what lies there", shows, covers, 0.03)
		return math.Sqrt(lean)
	}
	young, aged := seen(fresh), seen(old)
	if !(young > 0.3 && young < 0.8 && aged < young/2) {
		t.Errorf("fresh foam leans %g and old foam %g", young, aged)
	}
}

// TestWaterWithNoFoamShowsNone
//
//	tests: Foam.Laced
//	behaviour: no foam, and too little to see, shows as bare water
//	anti-test of: TestLacedFoamLeansAndFades
//	added: 2026-12-23
func TestWaterWithNoFoamShowsNone(t *testing.T) {
	for _, lies := range []Foam{{}, {Lasting: 1e-9}} {
		if shown := lies.Laced(3, 4, 0.01); shown != (Shown{}) {
			t.Errorf("%v shows %v", lies, shown)
		}
	}
}

// TestTheNumbersAreTheOnesInUse
//
//	tests: Lace, toward
//	behaviour: each four powers add to one, and the pairs run fresh to old
//	anti-test of: TestAnEdgeIsSoftOnlyWhereThereIsRoom
//	added: 2026-12-23
func TestTheNumbersAreTheOnesInUse(t *testing.T) {
	numbers := Lace()
	var fresh, aged float64
	for size := range numbers.Cells {
		fresh, aged = fresh+numbers.Fresh[size], aged+numbers.Aged[size]
	}
	near(t, "the powers of fresh foam", fresh, 1, 1e-12)
	near(t, "the powers of old foam", aged, 1, 1e-12)
	near(t, "fresh foam's lumps", toward(numbers.Lumps[0], numbers.Lumps[1],
		0), 0.5, 0)
	near(t, "old foam's", toward(numbers.Lumps[0], numbers.Lumps[1], 1),
		0.15, 1e-12)
}

// TestAnEdgeIsSoftOnlyWhereThereIsRoom
//
//	tests: whole
//	behaviour: all foam and no foam have no edge, and a half has a soft one
//	anti-test of: TestTheNumbersAreTheOnesInUse
//	added: 2026-12-23
func TestAnEdgeIsSoftOnlyWhereThereIsRoom(t *testing.T) {
	near(t, "all foam", whole(0.7, 1, 0.1), 1, 0)
	near(t, "no foam", whole(0.7, 0, 0.1), 0, 0)
	near(t, "on the edge", whole(0.5, 0.5, 0.1), 0.5, 1e-12)
	near(t, "inside it", whole(0.3, 0.5, 0.1), 1, 0)
	near(t, "past it", whole(0.7, 0.5, 0.1), 0, 0)
	// the place that goes first goes last of all, and is quite gone at once
	near(t, "the first place of none", whole(0, 0, 0.1), 0, 0)
	near(t, "the last place of all", whole(1, 1, 0.1), 1, 0)
	near(t, "the last of nearly all", whole(1, 0.97, 0.1), 0, 1e-12)
}
