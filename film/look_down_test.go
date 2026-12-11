package film

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestACameraLookingStraightDownHasNorthAtTheTop
//
//	tests: Look
//	behaviour: an eye over the origin looking down has north, minus z, at the top and east, plus x, at the right
//	regression of: the quarter-turn roll of straight-down frames measured on Caprica, 2026-11-26
//	added: 2026-11-26
//
// The eye is straight over the origin; north is at the top of the picture.
func TestACameraLookingStraightDownHasNorthAtTheTop(t *testing.T) {
	from := maths.V(0, 10, 0)
	eye := maths.Subspace{Origin: from,
		Orientation: maths.LookAt(from, maths.V(0, 0, 0))}
	const side = 101
	top := Look(eye, Pinhole{}, side/2, 0, side, side, maths.Band{}).Dir
	right := Look(eye, Pinhole{}, side-1, side/2, side, side,
		maths.Band{}).Dir
	if top.Z >= 0 || abs(top.X) > 1e-9 {
		t.Errorf("the top of the picture looks toward %v; want north, "+
			"minus z", top)
	}
	if right.X <= 0 || abs(right.Z) > 1e-9 {
		t.Errorf("the right of the picture looks toward %v; want east, "+
			"plus x", right)
	}
}

// TestACameraLookingDownOnASphereHasItsNorthAtTheTop
//
//	tests: Look
//	behaviour: an eye at forty-five degrees north looking at the centre has the pole up and east to the right
//	anti-test of: TestACameraLookingStraightDownHasNorthAtTheTop
//	added: 2026-11-26
//
// The eye is over a sphere, looking at its centre; the pole is toward the top
// of the picture.
func TestACameraLookingDownOnASphereHasItsNorthAtTheTop(t *testing.T) {
	from := maths.V(0, 10, -10)
	east := maths.Up.Cross(from).Unit()
	eye := maths.Subspace{Origin: from,
		Orientation: maths.LookAt(from, maths.V(0, 0, 0))}
	const side = 101
	middle := Look(eye, Pinhole{}, side/2, side/2, side, side,
		maths.Band{}).Dir
	top := Look(eye, Pinhole{}, side/2, 0, side, side, maths.Band{}).Dir
	right := Look(eye, Pinhole{}, side-1, side/2, side, side,
		maths.Band{}).Dir
	if up := top.Sub(middle); up.Y <= 0 {
		t.Errorf("the top of the picture leans %v from its middle; want "+
			"toward the pole, plus y", up)
	}
	if across := right.Sub(middle); across.Dot(east) <= 0 {
		t.Errorf("the right of the picture leans %v from its middle; want "+
			"east, %v", across, east)
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
