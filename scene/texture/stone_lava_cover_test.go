package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// ashlar is white stone with black inclusions, no grain or veins, in
// panels half a metre by a quarter with a joint two centimetres wide.
func ashlar() DimensionStone {
	return DimensionStone{Pale: maths.Grey(1), Dark: maths.Grey(0),
		Panel: [2]float64{.5, .25}, Joint: .02, Seed: 7}
}

// TestStoneJointsDarkenTheEdgesOfEachPanelOnEveryFace
//
//	tests: DimensionStone.Facing, DimensionStone.joints
//	behaviour: on a face looking along x, y or z the stone is darker on a panel's edge than in its middle
//	anti-test of: TestStoneWithoutPanelsHasNoJoints
//	added: 2026-12-10
func TestStoneJointsDarkenTheEdgesOfEachPanelOnEveryFace(t *testing.T) {
	stone := ashlar()
	world := maths.V(.3, .2, .1)
	faces := map[string]struct {
		normal, edge, middle maths.Vec
	}{
		"along z": {maths.ZAxis, maths.V(.25, 0, 0), maths.V(.25, .125, 0)},
		"along x": {maths.XAxis, maths.V(0, 0, .25), maths.V(0, .125, .25)},
		"along y": {maths.YAxis, maths.V(.25, 0, 0), maths.V(.25, 0, .125)},
	}
	for name, face := range faces {
		edge := stone.Facing(face.edge, world, face.normal)
		middle := stone.Facing(face.middle, world, face.normal)
		if !(edge.R < middle.R) {
			t.Errorf("%s: the edge %v is not darker than the middle %v", name, edge.R, middle.R)
		}
	}
}

// TestStoneWithoutPanelsHasNoJoints
//
//	tests: DimensionStone.Facing, DimensionStone.Within, DimensionStone.At
//	behaviour: with no panel size or joint a point is as bright at an edge as a middle; grain and veins vary it
//	anti-test of: TestStoneJointsDarkenTheEdgesOfEachPanelOnEveryFace
//	added: 2026-12-10
//
// Held in full: with no panel size or joint the same point is the same light at
// an edge or a middle, and grain and veins still vary it.
func TestStoneWithoutPanelsHasNoJoints(t *testing.T) {
	plain := ashlar()
	plain.Panel = [2]float64{}
	world := maths.V(.3, .2, .1)
	if plain.Facing(maths.V(.25, 0, 0), world, maths.ZAxis) != plain.Facing(maths.V(.25, .125, 0), world, maths.ZAxis) {
		t.Error("a stone with no panels has joints")
	}
	veined := plain
	veined.Grain, veined.Vein = .05, .6
	varied := map[maths.Light]bool{}
	for step := range 40 {
		point := maths.V(float64(step)*.113, float64(step)*.071, float64(step)*.037)
		got := veined.At(point)
		if got.R < 0 || got.R > 1 {
			t.Fatalf("stone light %v is not between its pale and dark", got)
		}
		varied[got] = true
		if veined.Within(point, .01) != veined.Facing(point, point, maths.YAxis) && veined.Within(point, 0) != got {
			t.Fatal("At and Within disagree at a zero footprint")
		}
	}
	if len(varied) < 10 {
		t.Errorf("grained, veined stone gave only %d lights in 40 points", len(varied))
	}
}

// TestAMottledLavaIsNotTheSameLavaAsAPlatedOne
//
//	tests: NewMottledLava, Lava.At
//	behaviour: a mottled lava differs from a plated one of the same seed, is finite, and flashes bright
//	anti-test of: TestAPlatedLavaIsTheSameLavaAsItself
//	added: 2026-12-10
//
// Held in full: a mottled lava differs from a plated one of the same seed,
// stays finite and unnegative, and flashes bright somewhere.
func TestAMottledLavaIsNotTheSameLavaAsAPlatedOne(t *testing.T) {
	glow := maths.RGB(1, .5, .2)
	mottled, plated := NewMottledLava(5, 1, glow), NewLava(5, 1, glow)
	differs, brightest := false, 0.0
	for step := range 3000 {
		angle := float64(step) * 2.399963
		z := 1 - 2*(float64(step)+.5)/3000
		ring := math.Sqrt(1 - z*z)
		point := maths.V(ring*math.Cos(angle), ring*math.Sin(angle), z)
		got := mottled.At(point)
		if math.IsNaN(got.R+got.G+got.B) || got.R < 0 || got.G < 0 || got.B < 0 {
			t.Fatalf("mottled lava is %v at %v", got, point)
		}
		differs = differs || got != plated.At(point)
		brightest = math.Max(brightest, got.R)
	}
	if !differs || brightest < 3 {
		t.Errorf("mottled lava differs %t, brightest %v", differs, brightest)
	}
}

// TestLavaWithNoGlowGivesNoLight
//
//	tests: NewLava, Lava.At
//	behaviour: a lava of no glow has no mean to share, and gives no light at any point
//	anti-test of: TestALavaOfAGlowGivesLightSomewhere
//	added: 2026-12-10
func TestLavaWithNoGlowGivesNoLight(t *testing.T) {
	dark := NewLava(5, 1, maths.Light{})
	if got := dark.At(maths.V(1, 0, 0)); got != (maths.Light{}) {
		t.Errorf("a lava of no glow gives %v", got)
	}
}
