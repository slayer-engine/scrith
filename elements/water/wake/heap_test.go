package wake

import (
	"math"
	"testing"
)

// heapedUp is still water some seconds after a heap half a metre across to its
// half height and ten centimetres high was held up in its middle, and so many
// seconds after it was let go again, if it was.
func heapedUp(t *testing.T, held, free float64) *Raised {
	t.Helper()
	const rate = 24
	pool, heap := poolOf(t, 4), []Heap{{Wide: 0.5, High: 0.1}}
	var past []Taken
	for moment := range int((held+free)*rate) + 1 {
		at := float64(moment) / rate
		if moment == 0 || at > held {
			past = append(past, pool.Heaped(at, 0, 0, nil))
			continue
		}
		past = append(past, pool.Heaped(at, 0, 0, heap))
	}
	return pool.Stands(held+free, 0, 0, 10, past)
}

// TestWaterHeldUpStandsForAsLongAsItIsHeld
//
//	tests: Pool.Heaped, Pool.room
//	behaviour: a sustained mound holds its centre height and falls to half at its width
//	anti-test of: TestWaterLetGoRunsOutInRings
//	added: 2026-12-24
func TestWaterHeldUpStandsForAsLongAsItIsHeld(t *testing.T) {
	raised := heapedUp(t, 5, 0)
	middle := raised.At(0, 0).Height
	if math.Abs(middle-0.1) > 0.015 {
		t.Errorf("in the middle it stands at %.3f", middle)
	}
	for _, at := range [][2]float64{{0.5, 0}, {0, 0.5}, {-0.5, 0}} {
		if share := raised.At(at[0], at[1]).Height / middle; math.Abs(
			share-0.5) > 0.1 {
			t.Errorf("at %v it stands %.2f times as high", at, share)
		}
	}
	if far := raised.At(3, 0).Height; math.Abs(far) > 0.015 {
		t.Errorf("three metres out it stands at %.3f", far)
	}
}

// TestWaterLetGoRunsOutInRings
//
//	tests: Pool.Heaped, Pool.room
//	behaviour: released water forms a ring while undisturbed water remains flat
//	anti-test of: TestWaterHeldUpStandsForAsLongAsItIsHeld
//	added: 2026-12-24
func TestWaterLetGoRunsOutInRings(t *testing.T) {
	raised := heapedUp(t, 5, 0.75)
	middle, round := raised.At(0, 0).Height, 0.0
	for far := 0.5; far < 3; far += 0.05 {
		round = math.Max(round, raised.At(far, 0).Height)
	}
	if !(middle < round-0.01) {
		t.Errorf("in the middle it stands at %.3f, and round that at %.3f",
			middle, round)
	}
	pool := poolOf(t, 4)
	if still := pool.Stands(1, 0, 0, 10, []Taken{
		pool.Heaped(0, 0, 0, nil), pool.Heaped(1, 0, 0, nil)}); !still.Flat() {
		t.Errorf("water nothing holds up stands %.3f high", still.Reach())
	}
}
