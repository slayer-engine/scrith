package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// thrownBy is the drops' area some jets have between them, and the mean of
// where they leave and of how they go, by that.
func thrownBy(jets []Jet) (faces float64, from, way maths.Vec) {
	for _, one := range jets {
		faces += one.faces
		from = from.Add(one.from.Scale(one.faces))
		way = way.Add(one.way.Scale(one.faces))
	}
	return faces, from.Scale(1 / faces), way.Scale(1 / faces)
}

// TestASharpBowThrowsWaterUpAndOut
//
//	tests: Skin.Throws, Jet.thrown
//	behaviour: at five metres a second both sides of the stem throw, up and out and a little on, and no other skin
//	anti-test of: TestAWallThatIsSlowOrPushesAHillThrowsNone
//	added: 2026-12-24
func TestASharpBowThrowsWaterUpAndOut(t *testing.T) {
	const speed = 5.0
	jets := goingOn(skinOf(t, skiff()), maths.V(speed, 0, 0))
	faces, from, way := thrownBy(jets)
	// each side is as long as a square metre's diagonal, and faces half
	// ahead; the last of the stem is too thin to be told from a loose sheet
	comes := speed / math.Sqrt2
	near(t, "its drops", faces, gives*comes*whole*2*math.Sqrt2/24, 0.25)
	if math.Abs(from.X-1.5+speed/24) > 0.1 || math.Abs(from.Y) > 0.05 ||
		math.Abs(from.Z) > 0.05 {
		t.Errorf("they leave it at %v", from)
	}
	near(t, "how fast they go up", way.Y, speed, 0.05)
	near(t, "how fast they go on", way.X, speed*(0.5+carried), 0.05)
	for _, one := range jets {
		out := one.pushes.Unit()
		if math.Abs(out.X-1/math.Sqrt2) > 0.05 || out.Z*one.from.Z < 0 {
			t.Fatalf("skin at %v that faces %v throws some", one.own, out)
		}
		near(t, "how fast it goes out", math.Abs(one.way.Z), speed/2, 0.05)
	}
}

// TestAWallThatIsSlowOrPushesAHillThrowsNone
//
//	tests: Skin.Throws, Jet.thrown
//	behaviour: at a walk, under water, over it, or square on to it for good, skin throws none
//	anti-test of: TestASharpBowThrowsWaterUpAndOut
//	added: 2026-12-24
func TestAWallThatIsSlowOrPushesAHillThrowsNone(t *testing.T) {
	skin := skinOf(t, skiff())
	if jets := goingOn(skin, maths.V(begins*1.3, 0, 0)); len(jets) > 0 {
		t.Errorf("at a walk %d patches throw", len(jets))
	}
	fast := maths.V(6, 0, 0)
	for name, high := range map[string]float64{"over": 1.5, "under": -1} {
		at := Moment{Stands: flat(high), Comes: flat(high)}
		before := at
		before.When = -1.0 / 24
		before.Body.Origin = fast.Scale(before.When)
		if jets := skin.Throws(before, at); len(jets) > 0 {
			t.Errorf("with the water %s it %d patches throw", name,
				len(jets))
		}
	}
	box := skinOf(t, punt())
	if jets := goingOn(box, fast); len(jets) > 0 {
		t.Errorf("square on for good %d patches throw", len(jets))
	}
	// as it falls into a wave the same bow meets new water
	if jets := goingOn(box, fast.Add(maths.V(0, -2, 0))); len(jets) == 0 {
		t.Error("square on and falling none throw")
	}
}

// TestAHullThatFallsThrowsWaterOutBothWays
//
//	tests: Skin.Throws, Jet.thrown
//	behaviour: sides that lean out throw as much to port as to starboard, and as much where the water comes up
//	anti-test of: TestSkinThatRisesOrLiesBackThrowsNone
//	added: 2026-12-24
func TestAHullThatFallsThrowsWaterOutBothWays(t *testing.T) {
	const falls = 5.0
	skin := skinOf(t, keeled())
	sides := map[bool][]Jet{}
	for _, one := range goingOn(skin, maths.V(0, -falls, 0)) {
		starboard := one.from.Z > 0
		sides[starboard] = append(sides[starboard], one)
	}
	port, _, left := thrownBy(sides[false])
	starboard, _, right := thrownBy(sides[true])
	near(t, "port's drops", port, starboard, 0.02)
	near(t, "how fast port's go out", -left.Z, right.Z, 0.02)
	if right.Z < falls || right.Y <= 0 {
		t.Errorf("to starboard they go %v", right)
	}
	// water that comes up under it is as good as falling
	still := Moment{Stands: flat(0), Comes: flat(0)}
	was := Moment{When: -1.0 / 24, Stands: flat(0), Comes: flat(-falls / 24)}
	risen, _, _ := thrownBy(skin.Throws(was, still))
	near(t, "drops off rising water", risen, port+starboard, 0.02)
}

// TestSkinThatRisesOrLiesBackThrowsNone
//
//	tests: Skin.Throws, Jet.thrown
//	behaviour: a hull lifted out throws none, nor a round back however fast it goes under the water's edge
//	anti-test of: TestAHullThatFallsThrowsWaterOutBothWays
//	added: 2026-12-24
func TestSkinThatRisesOrLiesBackThrowsNone(t *testing.T) {
	if jets := goingOn(skinOf(t, keeled()), maths.V(0, 5, 0)); len(jets) > 0 {
		t.Errorf("%d patches throw as it is lifted out", len(jets))
	}
	// a back whose sides lie in by three metres for each metre up, shut on
	// top, which goes to starboard and falls
	back := append(trough(6, [2]float64{0.5, -0.2}, [2]float64{-0.4, -2.9},
		[2]float64{-0.4, 2.9}, [2]float64{0.5, 0.2}),
		trough(6, [2]float64{0.5, -0.2}, [2]float64{0.5, 0.2})...)
	for _, one := range goingOn(skinOf(t, back), maths.V(0, -1, 8)) {
		if math.Abs(one.own.X) < 2.9 {
			t.Fatalf("its back at %v throws", one.own)
		}
	}
}

// TestWaterIsReadBetweenTheCornersOfItsSheet
//
//	tests: sheet.at, sheet.corner, sheetOf
//	behaviour: water that lies in a slope stands at every place as the slope does
//	anti-test of: TestWaterIsAskedOnceForEachCorner
//	added: 2026-12-24
func TestWaterIsReadBetweenTheCornersOfItsSheet(t *testing.T) {
	slope := func(east, south float64) float64 {
		return 0.3 + 0.1*east - 0.2*south
	}
	water := sheetOf(slope)
	for _, place := range []maths.Vec{{}, {X: 0.1, Z: 0.2}, {X: -3.21, Z: 7.7},
		{X: 0.25, Y: 9, Z: -0.5}} {
		near(t, "the slope", water.at(place), slope(place.X, place.Z), 1e-9)
	}
}

// TestWaterIsAskedOnceForEachCorner
//
//	tests: sheet.at, sheet.corner
//	behaviour: a hundred places in one square of the sheet ask for its four corners alone
//	anti-test of: TestWaterIsReadBetweenTheCornersOfItsSheet
//	added: 2026-12-24
func TestWaterIsAskedOnceForEachCorner(t *testing.T) {
	asked := 0
	water := sheetOf(func(float64, float64) float64 {
		asked++
		return 1
	})
	for index := range 100 {
		water.at(maths.V(meshed*float64(index)/101, 0,
			meshed*float64(100-index)/101))
	}
	if asked != 4 {
		t.Errorf("the sea was asked %d times", asked)
	}
}
