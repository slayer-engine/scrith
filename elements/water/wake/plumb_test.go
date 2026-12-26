package wake

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// lidded is a box with its lid on.
func lidded(aft, fore, port, starboard, bottom, top float64) []Face {
	return append(box(aft, fore, port, starboard, bottom, top),
		quad(maths.V(aft, top, port), maths.V(fore, top, port),
			maths.V(fore, top, starboard), maths.V(aft, top, starboard))...)
}

// TestABodyIsAsHighAsItsFacesAre
//
//	tests: Heights, Face.height
//	behaviour: bottom, deck and the roof of a house on it, from the lowest up, and a slope as high as it is there
//	anti-test of: TestAPlaceClearOfABodyHasNoHeight
//	added: 2026-12-24
func TestABodyIsAsHighAsItsFacesAre(t *testing.T) {
	housed := append(lidded(-4, 4, -1, 1, -0.5, 1),
		lidded(-1, 1, -0.4, 0.4, 1, 3)...)
	for ahead, want := range map[float64][]float64{3.3: {-0.5, 1},
		0.3: {-0.5, 1, 1, 3}} {
		got := Heights(housed, ahead, 0.21)
		if len(got) != len(want) {
			t.Fatalf("%v ahead its faces are at %v, not %v", ahead, got, want)
		}
		for index, high := range want {
			if math.Abs(got[index]-high) > 1e-12 {
				t.Errorf("%v ahead its faces are at %v, not %v", ahead, got,
					want)
			}
		}
	}
	slope := quad(maths.V(-4, -1, 0), maths.V(4, -1, 0), maths.V(4, 3, 8),
		maths.V(-4, 3, 8))
	if got := Heights(slope, 1, 3); len(got) != 1 ||
		math.Abs(got[0]-0.5) > 1e-12 {
		t.Errorf("three metres out a slope is at %v", got)
	}
}

// TestAPlaceClearOfABodyHasNoHeight
//
//	tests: Heights, Face.height
//	behaviour: none beside the body, nor where only a side on edge is
//	anti-test of: TestABodyIsAsHighAsItsFacesAre
//	added: 2026-12-24
func TestAPlaceClearOfABodyHasNoHeight(t *testing.T) {
	if got := Heights(lidded(-4, 4, -1, 1, -0.5, 1), 0.3, 1.2); got != nil {
		t.Errorf("beside it there are faces at %v", got)
	}
	side := quad(maths.V(-4, -1, 1), maths.V(4, -1, 1), maths.V(4, 1, 1),
		maths.V(-4, 1, 1))
	if got := Heights(side, 0.3, 1); got != nil {
		t.Errorf("a side on edge is at %v", got)
	}
}
