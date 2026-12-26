package wake

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestBodyKnowsWhatOfItIsUnderWater
//
//	tests: NewBody, Body.Wet, Body.Wetted, Face.under, crossing
//	behaviour: a leaning side is wet only as far out as the level reaches it
//	anti-test of: TestBodyRefusesACornerThatIsNoPlace
//	added: 2026-12-23
func TestBodyKnowsWhatOfItIsUnderWater(t *testing.T) {
	body := bodyOf(t, quad(maths.V(-4, -1, 0), maths.V(4, -1, 0),
		maths.V(4, 3, 8), maths.V(-4, 3, 8)))
	want := maths.NewBox(maths.V(-4, -1, 0), maths.V(4, 0, 2))
	if got := body.Wetted(); !got.Min.Near(want.Min, 1e-12) ||
		!got.Max.Near(want.Max, 1e-12) || !body.Wet() {
		t.Fatalf("wet over %v, not %v", got, want)
	}
	dry := bodyOf(t, box(-1, 1, -1, 1, 0.5, 2))
	if dry.Wet() {
		t.Fatalf("a body half a metre up is wet over %v", dry.Wetted())
	}
}

// TestBodyRefusesACornerThatIsNoPlace
//
//	tests: NewBody
//	behaviour: a face with a corner that is no number or has no end is refused
//	anti-test of: TestBodyKnowsWhatOfItIsUnderWater
//	added: 2026-12-23
func TestBodyRefusesACornerThatIsNoPlace(t *testing.T) {
	for _, wrong := range []float64{math.NaN(), math.Inf(1)} {
		faces := box(-1, 1, -1, 1, -1, 1)
		faces[3][1].Z = wrong
		if _, err := NewBody(faces); err == nil {
			t.Errorf("a corner at %v was taken", wrong)
		}
	}
}

// TestAShortFastHullSkims
//
//	tests: Body.Skims
//	behaviour: four metres on the water skim at seven metres a second, whatever of the body is dry
//	anti-test of: TestASlowALongOrADryHullDoesNotSkim
//	added: 2026-12-24
func TestAShortFastHullSkims(t *testing.T) {
	hull := append(box(-2, 2, -0.5, 0.5, -0.2, 0.6),
		box(2, 9, -0.5, 0.5, 0.1, 0.6)...)
	if !bodyOf(t, hull).Skims(7) {
		t.Error("a hull of four metres does not skim at seven a second")
	}
}

// TestASlowALongOrADryHullDoesNotSkim
//
//	tests: Body.Skims
//	behaviour: four metres at six a second do not, nor twelve at seven, nor a hull in the air at any speed
//	anti-test of: TestAShortFastHullSkims
//	added: 2026-12-24
func TestASlowALongOrADryHullDoesNotSkim(t *testing.T) {
	for name, each := range map[string]struct{ long, foot, speed float64 }{
		"slow": {4, -0.2, 6}, "long": {12, -0.2, 7}, "dry": {4, 0.2, 90}} {
		body := bodyOf(t, box(0, each.long, -0.5, 0.5, each.foot, 1))
		if body.Skims(each.speed) {
			t.Errorf("a %s hull skims", name)
		}
	}
}

// shutArea is how many square metres a body shuts at a level, over squares
// of a centimetre.
func shutArea(t *testing.T, faces []Face, level float64) float64 {
	t.Helper()
	const step = 0.01
	body := bodyOf(t, faces)
	var count int
	for _, is := range body.shut(planOver(body.Wetted(), step), level) {
		if is {
			count++
		}
	}
	return float64(count) * step * step
}

// TestBodyShutsWhatItsSkinEncloses
//
//	tests: Body.shut, plan.draw, plan.grown, plan.poured, Face.cut
//	behaviour: a hull with no lid shuts its whole inside, over a narrow seam
//	anti-test of: TestSkinWithAWideGapShutsOnlyItself
//	added: 2026-12-23
func TestBodyShutsWhatItsSkinEncloses(t *testing.T) {
	hull := box(-1, 1, -0.5, 0.5, -1, 1)
	seamed := append(append([]Face(nil), hull[:3]...),
		quad(maths.V(1, -1, -0.47), maths.V(1, -1, 0.5),
			maths.V(1, 1, 0.5), maths.V(1, 1, -0.47))...)
	seamed = append(seamed, hull[5:]...)
	for name, faces := range map[string][]Face{"whole": hull,
		"seamed": seamed} {
		if got := shutArea(t, faces, -0.5); math.Abs(got-2) > 0.05 {
			t.Errorf("a %s hull of 2 square metres shuts %.3f", name, got)
		}
	}
}

// TestSkinWithAWideGapShutsOnlyItself
//
//	tests: Body.shut, plan.poured
//	behaviour: a hull with one side missing lets the water in
//	anti-test of: TestBodyShutsWhatItsSkinEncloses
//	added: 2026-12-23
func TestSkinWithAWideGapShutsOnlyItself(t *testing.T) {
	hull := box(-1, 1, -0.5, 0.5, -1, 1)
	open := append(append([]Face(nil), hull[:3]...), hull[6:]...)
	if got := shutArea(t, open, -0.5); got > 0.1 {
		t.Fatalf("a hull open at one end shuts %.3f square metres", got)
	}
}

// volume is the cubic metres a body's layers hold, over squares of two
// centimetres.
func volume(body *Body) float64 {
	const step = 0.02
	grid := planOver(body.Wetted(), step)
	var held float64
	for _, cut := range body.layers(grid, 4*step) {
		for _, share := range cut.share {
			held += float64(share) * (cut.top - cut.bottom) * step * step
		}
	}
	return held
}

// TestLayersHoldWhatTheBodyDisplaces
//
//	tests: Body.levels, Body.layers, Body.layer, Body.skin, plan.over, filled
//	behaviour: a hull with a sloping bottom and a slab under water keep volume
//	anti-test of: TestSheetUnderWaterDisplacesNothing
//	added: 2026-12-23
func TestLayersHoldWhatTheBodyDisplaces(t *testing.T) {
	const long, half, deep = 4.0, 1.0, 0.7
	keel := func(at float64) maths.Vec { return maths.V(at, -deep, 0) }
	side := func(at, across, up float64) maths.Vec {
		return maths.V(at, up, across)
	}
	vee := append(append(append(quad(keel(0), keel(long),
		side(long, half, 0.3), side(0, half, 0.3)),
		quad(keel(0), keel(long), side(long, -half, 0.3),
			side(0, -half, 0.3))...),
		Face{keel(0), side(0, half, 0.3), side(0, -half, 0.3)}),
		Face{keel(long), side(long, half, 0.3), side(long, -half, 0.3)})
	slab := box(0, 2, 0, 1, -1.05, -1)
	slab = append(slab, quad(maths.V(0, -1, 0), maths.V(2, -1, 0),
		maths.V(2, -1, 1), maths.V(0, -1, 1))...)
	for name, each := range map[string]struct {
		faces []Face
		want  float64
	}{"vee": {vee, long * deep * deep * half / (deep + 0.3)},
		"slab": {slab, 2 * 1 * 0.05}} {
		got := volume(bodyOf(t, each.faces))
		if math.Abs(got-each.want) > 0.03*each.want+0.002 {
			t.Errorf("the %s displaces %.4f cubic metres, its layers "+
				"hold %.4f", name, each.want, got)
		}
	}
}

// TestSheetUnderWaterDisplacesNothing
//
//	tests: Body.layer, filled
//	behaviour: a level sheet with no thickness under water has no volume
//	anti-test of: TestLayersHoldWhatTheBodyDisplaces
//	added: 2026-12-23
func TestSheetUnderWaterDisplacesNothing(t *testing.T) {
	sheet := bodyOf(t, append(quad(maths.V(0, -1, 0), maths.V(2, -1, 0),
		maths.V(2, -1, 1), maths.V(0, -1, 1)),
		Face{maths.V(0, -1, 0), maths.V(0.01, 0.01, 0), maths.V(0, 0.01, 0)}))
	if got := volume(sheet); got > 0.005 {
		t.Fatalf("a sheet displaces %.4f cubic metres", got)
	}
}

// TestLayerWithNoSkinBetweenItsLevelsIsHalfBody
//
//	tests: filled
//	behaviour: shut above and open below with no skin seen between is half
//	anti-test of: TestLayerIsBodyDownToItsSkin
//	added: 2026-12-23
func TestLayerWithNoSkinBetweenItsLevelsIsHalfBody(t *testing.T) {
	got := filled(true, false, -1, -2, math.Inf(1), math.Inf(-1))
	if got != halfway {
		t.Fatalf("the share is %v", got)
	}
}

// TestLayerIsBodyDownToItsSkin
//
//	tests: filled
//	behaviour: a layer is body from its shut level to the skin seen in it
//	anti-test of: TestLayerWithNoSkinBetweenItsLevelsIsHalfBody
//	added: 2026-12-23
func TestLayerIsBodyDownToItsSkin(t *testing.T) {
	for name, each := range map[string]struct{ got, want float64 }{
		"over the skin":  {filled(true, false, -1, -2, -1.2, -1.2), 0.2},
		"under the skin": {filled(false, true, -1, -2, -1.2, -1.2), 0.8},
		"both shut":      {filled(true, true, -1, -2, -1.2, -1.2), 1},
		"between skins":  {filled(false, false, -1, -2, -1.6, -1.5), 0.1},
	} {
		if math.Abs(each.got-each.want) > 1e-12 {
			t.Errorf("%s: %v of the layer is body, not %v", name,
				each.got, each.want)
		}
	}
}
