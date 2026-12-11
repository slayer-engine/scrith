package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
)

// TestCitiesWeightIsTheBellOfTheLatitude
//
//	tests: Cities.weight
//	behaviour: a place wants a city by the bell of its latitude, alike north and south, any vector length
//	anti-test of: TestCitiesWeightIsNeverMoreThanTheBellsHeight
//	added: 2026-11-01
//
// A place wants a city by the bell of its latitude, 0.15 + 0.85 *
// exp(-(lat - 35)^2 / 392), whatever the side of the equator and however
// long the vector.
//
// the values are bc's: 0.18734639 at the equator, 0.62878745 at 20 and
// at 50 (the bell is the same 15 either side of 35), 1 at 35,
// 0.32257788 at 60, 0.15037848 at the pole.
func TestCitiesWeightIsTheBellOfTheLatitude(t *testing.T) {
	c := Cities{}
	for _, w := range []struct{ lat, want float64 }{
		{0, 0.1873463935798963}, {20, 0.6287874479264054}, {35, 1},
		{50, 0.6287874479264054}, {60, 0.3225778768134672}, {90, 0.15037847684441713},
	} {
		for _, side := range []float64{1, -1} {
			rad := w.lat * maths.Degree
			p := maths.V(math.Cos(rad), side*math.Sin(rad), 0).Scale(3)
			if got := c.weight(p); !within(got, w.want, 1e-9) {
				t.Errorf("the weight at %v degrees (side %v) is %v, want %v", w.lat, side, got, w.want)
			}
		}
	}
}

// TestCitiesWeightIsNeverMoreThanTheBellsHeight
//
//	tests: Cities.weight
//	behaviour: no latitude off the bell's middle at 35 degrees weighs as much as the middle, and none more than one
//	anti-test of: TestCitiesWeightIsTheBellOfTheLatitude
//	added: 2026-12-10
//
// Held in full: no latitude off the bell's middle at 35 degrees weighs as much
// as the middle, and none weighs more than one.
func TestCitiesWeightIsNeverMoreThanTheBellsHeight(t *testing.T) {
	c := Cities{}
	at := func(degrees float64) float64 {
		rad := degrees * maths.Degree
		return c.weight(maths.V(math.Cos(rad), math.Sin(rad), 0))
	}
	for degrees := -90.0; degrees <= 90; degrees += 5 {
		if got := at(degrees); got > 1 || got <= 0 {
			t.Errorf("the weight at %v degrees is %v", degrees, got)
		}
	}
	if middle := at(35); !(at(34) < middle && at(36) < middle) {
		t.Errorf("a degree either side of 35 weighs %v and %v, the middle %v", at(34), at(36), middle)
	}
}

// TestCitiesWeightIsSixTenthsMoreOnACoast
//
//	tests: Cities.weight
//	behaviour: near water a place wants a city six tenths again
//	anti-test of: TestCitiesWeightIsNoMoreOffACoast
//	added: 2026-11-01
func TestCitiesWeightIsSixTenthsMoreOnACoast(t *testing.T) {
	p := maths.V(math.Cos(20*maths.Degree), math.Sin(20*maths.Degree), 0)
	got := (Cities{Coast: func(maths.Vec) bool { return true }}).weight(p)
	if want := 1.0060599166822487; !within(got, want, 1e-9) {
		t.Errorf("the weight at 20 degrees on a coast is %v, want %v", got, want)
	}
}

// TestCitiesWeightIsNoMoreOffACoast
//
//	tests: Cities.weight
//	behaviour: with no coast, or a coast that says no, a place wants a city no more than the bell says
//	anti-test of: TestCitiesWeightIsSixTenthsMoreOnACoast
//	added: 2026-12-10
func TestCitiesWeightIsNoMoreOffACoast(t *testing.T) {
	p := maths.V(math.Cos(20*maths.Degree), math.Sin(20*maths.Degree), 0)
	for name, coast := range map[string]func(maths.Vec) bool{
		"no coast": nil, "a coast that says no": func(maths.Vec) bool { return false },
	} {
		if got := (Cities{Coast: coast}).weight(p); !within(got, 0.6287874479264054, 1e-9) {
			t.Errorf("%s: the weight at 20 degrees is %v", name, got)
		}
	}
}

// TestCitiesWeightHoldsALatitudePastThePole
//
//	tests: Cities.weight
//	behaviour: a direction so short its unit vector measures past one in y is held to the pole, 90 degrees
//	anti-test of: TestCitiesWeightJustUnderThePoleIsNotThePoles
//	added: 2026-11-01
//
// A direction 1e-160 long has a Unit whose Y is past one (1.0000056,
// checked first), and the weight holds it to the pole, 90 degrees, and
// not past, where the arcsine would be no number.
func TestCitiesWeightHoldsALatitudePastThePole(t *testing.T) {
	if y := maths.V(0, 1e-160, 0).Unit().Y; !(y > 1) {
		t.Fatalf("the direction was meant to measure past 1, and is %v", y)
	}
	for _, y := range []float64{1e-160, -1e-160} {
		if got := (Cities{}).weight(maths.V(0, y, 0)); !within(got, 0.15037847684441713, 1e-9) {
			t.Errorf("the weight at a hair off the pole, %v, is %v", y, got)
		}
	}
}

// TestCitiesWeightJustUnderThePoleIsNotThePoles
//
//	tests: Cities.weight
//	behaviour: a latitude of 89 degrees, under the pole and not past it, is not held to the pole's weight
//	anti-test of: TestCitiesWeightHoldsALatitudePastThePole
//	added: 2026-12-10
func TestCitiesWeightJustUnderThePoleIsNotThePoles(t *testing.T) {
	rad := 89 * maths.Degree
	got := (Cities{}).weight(maths.V(math.Cos(rad), math.Sin(rad), 0))
	if within(got, 0.15037847684441713, 1e-9) {
		t.Errorf("the weight at 89 degrees is %v, the pole's", got)
	}
}

// TestCitiesRungIsThatManyFinerAndNoFewerThanNone
//
//	tests: Cities.rung
//	behaviour: the rungs count down that many from the world's tiling
//	anti-test of: TestCitiesRungOfLessThanNoneIsNone
//	added: 2026-11-01
func TestCitiesRungIsThatManyFinerAndNoFewerThanNone(t *testing.T) {
	chain := rungChain(t, []rungSpec{junk, junk, junk, junk, junk, junk})
	c := Cities{Tiling: chain[0]}
	for _, c2 := range []struct{ n, level int }{
		{0, 0}, {1, 1}, {2, 2}, {4, 4},
	} {
		if got := c.rung(c2.n); got != hexes.Tiling(chain[c2.level]) {
			t.Errorf("rung %d is not level %d of the chain", c2.n, c2.level)
		}
	}
}

// TestCitiesRungOfLessThanNoneIsNone
//
//	tests: Cities.rung
//	behaviour: a count below zero is zero, no rung being no rung
//	anti-test of: TestCitiesRungIsThatManyFinerAndNoFewerThanNone
//	added: 2026-12-10
func TestCitiesRungOfLessThanNoneIsNone(t *testing.T) {
	chain := rungChain(t, []rungSpec{junk, junk, junk})
	c := Cities{Tiling: chain[0]}
	for _, n := range []int{-3, -1} {
		if got := c.rung(n); got != hexes.Tiling(chain[0]) {
			t.Errorf("rung %d is not the world's own, level 0", n)
		}
	}
}
