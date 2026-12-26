package dapple

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// looksUp is how many looks these tests take at a sky.
const looksUp = 4000

// leaning is the way so far from upright, in radians.
func leaning(by float64) maths.Vec {
	return maths.V(0.6*math.Sin(by), math.Cos(by), 0.8*math.Sin(by))
}

// TestTheWholeSkyIsSeenThroughAWindow
//
//	tests: Opens, Enters, Dims
//	behaviour: outgoing directions reverse incoming rays and the window transmits the expected sky energy
//	anti-test of: TestPastTheWindowTheWaterIsAMirror
//	added: 2026-12-24
func TestTheWholeSkyIsSeenThroughAWindow(t *testing.T) {
	var lands, letIn float64
	for look := range looksUp {
		// as many looks each way as a level surface has use for
		by := math.Asin(math.Sqrt((float64(look) + 0.5) / looksUp))
		enters := Enters(leaning(by), water)
		letIn += enters.Share / looksUp
		if back := Opens(enters.Way, water); !back.Way.Near(leaning(by),
			1e-9) || math.Abs(back.Share-enters.Share) > 1e-9 {
			t.Fatalf("light from %v comes in by %+v, and a look back goes %+v",
				leaning(by), enters, back)
		}
		opens := Opens(leaning(by), water)
		lands += opens.Share / looksUp
		if opens.Share == 0 {
			continue
		}
		if from := Flat(Sun{Toward: opens.Way}, water).From; !from.Near(
			leaning(by), 1e-9) {
			t.Fatalf("a look along %v goes out %v, and a sun there comes by %v",
				leaning(by), opens.Way, from)
		}
	}
	near(t, "what lands on a level stone", lands, letIn*Dims(water), 0.002)
	// a fifteenth of an even sky is mirrored
	near(t, "what is let in of an even sky", letIn, 0.934, 0.002)
}

// TestPastTheWindowTheWaterIsAMirror
//
//	tests: Opens, Enters
//	behaviour: downward and grazing views miss the sky and transmission fades at the window edge
//	anti-test of: TestTheWholeSkyIsSeenThroughAWindow
//	added: 2026-12-24
func TestPastTheWindowTheWaterIsAMirror(t *testing.T) {
	edge := math.Asin(1 / water)
	for name, by := range map[string]float64{"down": math.Pi,
		"down and aside": math.Pi - 0.3, "past its edge": edge + 1e-6} {
		if opens := Opens(leaning(by), water); opens != (Window{}) {
			t.Errorf("a look %s finds %+v", name, opens)
		}
	}
	if opens := Opens(maths.XAxis, water); opens != (Window{}) {
		t.Errorf("a look along the level finds %+v", opens)
	}
	// in what slows light to a half the edge is just at a half
	if opens := Opens(maths.V(half, math.Sqrt(1-half*half), 0),
		2); opens != (Window{}) {
		t.Errorf("a look just along its edge finds %+v", opens)
	}
	inside := Opens(leaning(edge-1e-6), water)
	if !(inside.Share > 0 && inside.Share < 0.02) || !(inside.Way.Y > 0 &&
		inside.Way.Y < 0.01) {
		t.Errorf("a look just inside it finds %+v", inside)
	}
	if along := Enters(leaning(math.Pi/2), water); along.Share > 1e-12 ||
		!along.Way.Near(leaning(edge), 1e-9) {
		t.Errorf("light along the water comes in by %+v", along)
	}
}
