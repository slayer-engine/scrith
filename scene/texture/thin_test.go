package texture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestThinDiscIsHotInsideAndCoolOutside
//
//	tests: Thin.At
//	behaviour: a thin disc: blue-white in, orange at its rim, brighter in, dark beyond, even all round unstreaked
//	anti-test of: TestAStreakedThinDiscDiffersRoundTheCircle
//	added: 2026-11-01
//
// Held in full: a thin disc is blue-white inside and orange at its rim, far
// brighter inside, dark beyond its edges, and the same all round with no
// streaks.
//
// A thin disc is hottest a little out from its inner edge, blue-white
// there and orange at a rim twenty-five inner radii out, far brighter
// inside than out; with no streaks it is the same all round. The
// temperatures are held by TestThinTemperatureIsTheShareOfHot.
func TestThinDiscIsHotInsideAndCoolOutside(t *testing.T) {
	d := Thin{Inner: 1, Outer: 25, Hot: 25000, Bright: 1}
	inner, rim := d.At(maths.V(1.4, 0, 0)), d.At(maths.V(24.5, 0, 0))
	if !(inner.B > inner.R) {
		t.Errorf("the inner disc is %v, not blue-white", inner)
	}
	if !(rim.R > rim.B) {
		t.Errorf("the rim is %v, not orange", rim)
	}
	if !(inner.Luminance() > 20*rim.Luminance()) {
		t.Errorf("the inner disc is %v bright, the rim %v", inner.Luminance(), rim.Luminance())
	}
	if d.At(maths.V(0.5, 0, 0)) != (maths.Light{}) || d.At(maths.V(26, 0, 0)) != (maths.Light{}) {
		t.Error("light beyond the disc")
	}
	a, b := d.At(maths.V(3, 0, 0)), d.At(maths.V(0, 0, 3))
	if a != b {
		t.Errorf("a smooth disc differs round the circle: %v and %v", a, b)
	}
}

// TestAStreakedThinDiscDiffersRoundTheCircle
//
//	tests: Thin.At
//	behaviour: a thin disc with streaks is not the same round the circle
//	anti-test of: TestThinDiscIsHotInsideAndCoolOutside
//	added: 2026-12-10
func TestAStreakedThinDiscDiffersRoundTheCircle(t *testing.T) {
	d := Thin{Inner: 1, Outer: 25, Hot: 25000, Bright: 1, Streaks: 0.6}
	if a, b := d.At(maths.V(3, 0, 0)), d.At(maths.V(0, 0, 3)); a == b {
		t.Error("a streaked disc is the same round the circle")
	}
}
