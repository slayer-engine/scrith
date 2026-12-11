package texture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestARopeOfOneStrandColourIsOneColour
//
//	tests: Twist.At
//	behaviour: a rope whose two strands are one colour is that colour wherever it is looked at
//	anti-test of: TestARopeIsTwoStrandsWoundRoundEachOther
//	added: 2026-12-10
func TestARopeOfOneStrandColourIsOneColour(t *testing.T) {
	strand := maths.RGB(0.3, 0.25, 0.2)
	twist := Twist{A: strand, B: strand, Pitch: 0.06, Lay: 0.02}
	for _, point := range clothSamples() {
		if got := twist.At(point); !near(got, strand) {
			t.Fatalf("the rope at %v is %v, not its one colour %v", point, got, strand)
		}
	}
}

// TestABandOfOneColourIsOneColour
//
//	tests: Woven.At
//	behaviour: a woven band whose ground, ink and edge are one colour shows that colour and no other
//	anti-test of: TestABandIsGroundInkAndEdgeInChevrons
//	added: 2026-12-10
func TestABandOfOneColourIsOneColour(t *testing.T) {
	one := maths.RGB(0.6, 0.15, 0.1)
	woven := Woven{Ground: one, Ink: one, Edge: one, Cell: 0.08, Rise: 0.12}
	for _, point := range clothSamples() {
		if got := woven.At(point); got != one {
			t.Fatalf("the band at %v is %v, not its one colour %v", point, got, one)
		}
	}
}

// TestFeltWithAFleckOfItsWoolIsOneHue
//
//	tests: Fibre.At
//	behaviour: felt whose fleck is its wool's colour varies in shade only, green to red staying the wool's
//	anti-test of: TestFeltShowsItsFibreAndTheOddFleck
//	added: 2026-12-10
//
// Held in full: felt whose fleck is the colour of its wool varies in shade
// only, the ratio of green to red staying the wool's.
func TestFeltWithAFleckOfItsWoolIsOneHue(t *testing.T) {
	wool := maths.RGB(0.5, 0.45, 0.35)
	felt := Fibre{Wool: wool, Fleck: wool, Scale: 0.01}
	for index := 0; index < 600; index++ {
		point := maths.V(float64(index)*0.0037, float64(index)*0.0011,
			float64(index)*0.0023)
		got := felt.At(point)
		if !within(got.G/got.R, wool.G/wool.R, 1e-9) {
			t.Fatalf("the felt at %v is %v, of another hue than its wool", point, got)
		}
	}
}

// TestAStainOfNoCoverIsTheGrainAlone
//
//	tests: Stained.At
//	behaviour: paint with a cover of nought leaves the grain as it is
//	anti-test of: TestPaintOverGrainIsBetweenThePaintAndTheWood
//	added: 2026-12-10
func TestAStainOfNoCoverIsTheGrainAlone(t *testing.T) {
	grain := Wood{Early: maths.RGB(0.5, 0.35, 0.2), Late: maths.RGB(0.2, 0.1, 0.05),
		Along: maths.YAxis, Ring: 0.012}
	stained := Stained{Grain: grain, Paint: maths.RGB(0.7, 0.1, 0.05), Cover: 0}
	for _, point := range []maths.Vec{maths.V(0.31, 1, 0.07), maths.V(0.05, 2, 0.4)} {
		if got := stained.At(point); !near(got, grain.At(point)) {
			t.Errorf("at %v a stain of no cover is %v, not the grain %v", point, got,
				grain.At(point))
		}
	}
}
