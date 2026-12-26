package wake

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestASternIsSharedOutOverItsHulls
//
//	tests: Body.Stern, Body.astern
//	behaviour: its end, its depth and its breadth are the hulls' own, and each place on it has its due to port
//	anti-test of: TestABodyClearOfTheWaterHasNoStern
//	added: 2026-12-24
func TestASternIsSharedOutOverItsHulls(t *testing.T) {
	// a hull a metre broad and one of two metres, two metres apart, and a
	// long fin far ahead of their ends that is no part of the stern
	two := append(box(-4, 1, -3, -2, -0.5, 1),
		box(-4, 1, 0, 2, -0.4, 1)...)
	two = append(two, box(-1, 0, -1.2, -1, -2, 0.5)...)
	for name, each := range map[string]struct {
		faces       []Face
		deep, broad float64
		across      []float64
	}{"one hull": {box(-4, 1, -1, 1, -0.5, 1), 0.5, 2, []float64{0}},
		"shared by two": {box(-4, 1, -1, 1, -0.5, 1), 0.5, 2,
			[]float64{-0.5, 0.5}},
		"two hulls": {two, 0.5, 3, []float64{-2.5, 0.5, 1.5}}} {
		stern := bodyOf(t, each.faces).Stern(len(each.across))
		if stern.Aft != -4 || stern.Deep != each.deep ||
			math.Abs(stern.Broad-each.broad) > 0.12 {
			t.Errorf("%s: its stern is %+v", name, stern)
		}
		for index, want := range each.across {
			if got := stern.Across[index]; math.Abs(got-want) > 0.1 {
				t.Errorf("%s: place %d is at %.2f, not %.2f", name, index,
					got, want)
			}
		}
	}
}

// TestABodyClearOfTheWaterHasNoStern
//
//	tests: Body.Stern
//	behaviour: a body in the air has no breadth, no depth and no places
//	anti-test of: TestASternIsSharedOutOverItsHulls
//	added: 2026-12-24
func TestABodyClearOfTheWaterHasNoStern(t *testing.T) {
	stern := bodyOf(t, box(-4, 1, -1, 1, 0.5, 1)).Stern(2)
	if stern.Aft != 0 || stern.Deep != 0 || stern.Broad != 0 ||
		len(stern.Across) != 0 {
		t.Errorf("it has %+v", stern)
	}
}

// churner is a thing on a body that churns three layers thick a lane a metre
// broad, three metres to starboard of it, as fast as the body goes.
type churner struct{ at maths.Vec }

// Churned is its lane.
func (one churner) Churned(speed float64) []Churn {
	return []Churn{{At: one.at, Long: 2, Wide: 1, Gives: 3 * speed}}
}

// TestWhatChurnsTheWaterLeavesItWhite
//
//	tests: Body.Churning, Window.churned, NewVoyage, Voyage.churned
//	behaviour: a lane beside a body is as thick as it was churned, for one going steadily and on a voyage alike
//	anti-test of: TestABodyWithNothingOnItChurnsNone
//	added: 2026-12-24
func TestWhatChurnsTheWaterLeavesItWhite(t *testing.T) {
	const speed = 5.0
	beside := churner{at: maths.V(-3, 0, 3)}
	raised, err := bodyOf(t, skiff()).Churning(beside.Churned(speed)...).
		Raise(speed, Seawater(0))
	if err != nil {
		t.Fatal(err)
	}
	// right where it ends no more than half a second has gone by
	lies := raised.White(-4.2, 3).Layers()
	if lies < 1.8 || lies > 3 {
		t.Errorf("%.2f layers lie there", lies)
	}
	// posed three metres to port, the same thing churns the middle
	pose := maths.Subspace{Origin: maths.V(0, 0, -3)}
	voyage, err := NewVoyage(skiff(), eastward(0, 1, same(speed),
		func(float64) maths.Subspace { return pose }), Seawater(0), beside)
	if err != nil {
		t.Fatal(err)
	}
	if moved := roundAt(t, voyage, 0).White(-4.2, 0).Layers(); math.Abs(
		moved-lies) > 0.25 {
		t.Errorf("on a voyage %.2f layers lie there", moved)
	}
}

// TestABodyWithNothingOnItChurnsNone
//
//	tests: Body.Churning, Voyage.churned
//	behaviour: a body with nothing that churns leaves that lane clear, and the body churning was asked of too
//	anti-test of: TestWhatChurnsTheWaterLeavesItWhite
//	added: 2026-12-24
func TestABodyWithNothingOnItChurnsNone(t *testing.T) {
	body := bodyOf(t, skiff())
	body.Churning(churner{at: maths.V(-3, 0, 3)}.Churned(5)...)
	raised, err := body.Raise(5, Seawater(0))
	if err != nil {
		t.Fatal(err)
	}
	if lies := raised.White(-4.2, 3).Layers(); lies > 0.01 {
		t.Errorf("%.3f layers lie there", lies)
	}
}
