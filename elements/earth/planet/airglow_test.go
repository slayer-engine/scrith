package planet

import (
	"math"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/elements/earth/planet/mocks"
	"github.com/slayer-engine/scrith/maths"
)

// newSlopedFlow is a mock flow whose air came from so many times its
// latitude, everywhere still and fresh: one is unstirred air, zero air
// mixed flat, more air drawn steeply together.
func newSlopedFlow(t *testing.T, slope float64) Flow {
	t.Helper()
	flow := mocks.NewMockFlow(gomock.NewController(t))
	flow.EXPECT().At(gomock.Any(), gomock.Any()).DoAndReturn(
		func(latitude, _ float64) (origin, spin, age float64) {
			return slope * latitude, nothing, nothing
		}).AnyTimes()
	return flow
}

// glowing is a face glowing two watts over a band ten degrees either
// side of its equator, its pole up y and its eye along z, its steepest
// fifth its fronts and its calm read from its weather.
func glowing(flow Flow) *Face {
	face := &Face{airglow: 2, airband: 10, fronts: 0.2, flow: flow,
		ways: frameOf(maths.V(0, 1, 0), maths.V(0, 0, 1))}
	face.calm = face.calmness()
	return face
}

// newFrontedFlow is a mock flow unstirred but for one front across the
// equator, a degree either side of it, where its air's origin changes
// three degrees a degree.
func newFrontedFlow(t *testing.T) Flow {
	t.Helper()
	flow := mocks.NewMockFlow(gomock.NewController(t))
	flow.EXPECT().At(gomock.Any(), gomock.Any()).DoAndReturn(
		func(latitude, _ float64) (origin, spin, age float64) {
			held := math.Max(-maths.Degree, math.Min(maths.Degree, latitude))
			return latitude + 2*held, nothing, nothing
		}).AnyTimes()
	return flow
}

// TestTheAirglowIsSodiumsTwoLines
//
//	tests: Face.glowedAt
//	behaviour: the glow is sodium's d lines, full in the band, none past it
//	added: 2026-11-01
func TestTheAirglowIsSodiumsTwoLines(t *testing.T) {
	face := glowing(nil)
	if got := face.glowedAt(0, 1, heldIn(580, 600)); !(math.Abs(got-2) <= 1e-12) {
		t.Errorf("both lines: %g, want 2", got)
	}
	if got := face.glowedAt(-9.9, 1, heldIn(580, 600)); !(math.Abs(got-2) <= 1e-12) {
		t.Errorf("just inside the edge: %g, want 2", got)
	}
	if got := face.glowedAt(0, 1, heldIn(588, 589.2)); !(math.Abs(got-1) <= 1e-12) {
		t.Errorf("d2 alone: %g, want 1", got)
	}
	if got := face.glowedAt(0, 1, heldIn(600, 620)); got != 0 {
		t.Errorf("no line: %g", got)
	}
	if got := face.glowedAt(10, 1, heldIn(580, 600)); got != 0 {
		t.Errorf("at the band's edge: %g", got)
	}
	if got := face.glowedAt(-12, 1, heldIn(580, 600)); got != 0 {
		t.Errorf("past it: %g", got)
	}
}

// TestTheAirglowBrightensToTheLimb
//
//	tests: Face.glowedAt
//	behaviour: the glow brightens as the eye's way lengthens, finite at the limb
//	added: 2026-11-01
func TestTheAirglowBrightensToTheLimb(t *testing.T) {
	face := glowing(nil)
	down := face.glowedAt(0, 1, heldIn(580, 600))
	slant := face.glowedAt(0, 0.5, heldIn(580, 600))
	if !(math.Abs(slant-2*down) <= 1e-12) {
		t.Errorf("at half height %g, want twice %g", slant, down)
	}
	edge := face.glowedAt(0, 0, heldIn(580, 600))
	if math.IsInf(edge, 0) || !(math.Abs(edge-down/grazing) <= 1e-9) {
		t.Errorf("grazing: %g, want %g", edge, down/grazing)
	}
}

// TestAFrontGlowsByItsSteepnessOverTheCalm
//
//	tests: Face.front
//	behaviour: a front glows by how much steeper than the calm its air is
//	added: 2026-11-01
func TestAFrontGlowsByItsSteepnessOverTheCalm(t *testing.T) {
	up := frameOf(maths.V(0, 1, 0), maths.V(0, 0, 1)).toward(4, 30)
	for _, x := range []struct{ slope, want float64 }{
		{1, 0}, {2.5, 1.5}, {0, 0}, {40, mostFront},
	} {
		face := glowing(newSlopedFlow(t, x.slope))
		face.calm = 1
		if got := face.front(up, 0); !(math.Abs(got-x.want) <= 1e-6) {
			t.Errorf("slope %g: %g, want %g", x.slope, got, x.want)
		}
	}
	if got := glowing(nil).front(up, 0); got != 1 {
		t.Errorf("with no weather, %g", got)
	}
}

// TestAnEvenBandHasNoFronts
//
//	tests: Face.front, Face.calmness
//	behaviour: a band stirred evenly has no fronts and nowhere in it glows
//	anti-test of: TestAFrontGlowsByItsSteepnessOverTheCalm
//	added: 2026-11-01
func TestAnEvenBandHasNoFronts(t *testing.T) {
	face := glowing(newSlopedFlow(t, 2))
	if !(math.Abs(face.calm-2) <= 1e-6) {
		t.Errorf("calm %g, want 2", face.calm)
	}
	up := face.ways.toward(-6, 200)
	if got := face.front(up, 0); !(math.Abs(got) <= 1e-6) {
		t.Errorf("glows %g", got)
	}
}

// TestTheBandsInsideIsDarkAndItsFrontsGlow
//
//	tests: Face.front, Face.calmness
//	behaviour: a band's calm inside is dark and the one front across it glows
//	anti-test of: TestAnEvenBandHasNoFronts
//	added: 2026-11-01
func TestTheBandsInsideIsDarkAndItsFrontsGlow(t *testing.T) {
	face := glowing(newFrontedFlow(t))
	if !(math.Abs(face.calm-1) <= 1e-6) {
		t.Errorf("calm %g, want 1", face.calm)
	}
	if got := face.front(face.ways.toward(0, 40), 0); !(math.Abs(got-2) <= 1e-6) {
		t.Errorf("on the front, %g, want 2", got)
	}
	if got := face.front(face.ways.toward(5, 40), 0); !(math.Abs(got) <= 1e-6) {
		t.Errorf("inside the band, %g, want nought", got)
	}
}

// TestAnAirglowsFrontsAreAShare
//
//	tests: Body.Airglowing
//	behaviour: fronts are a share above nought and under one; others refused
//	added: 2026-11-01
func TestAnAirglowsFrontsAreAShare(t *testing.T) {
	for _, fronts := range []float64{0, 1, -0.1, 1.5, math.NaN()} {
		if _, err := (Body{}).Airglowing(2, 10, fronts); err == nil {
			t.Errorf("fronts the steepest %g", fronts)
		}
	}
	body, err := (Body{}).Airglowing(2, 10, 0.05)
	if err != nil || body.airfronts != 0.05 {
		t.Errorf("fronts %g, %v", body.airfronts, err)
	}
}

// TestAWidePixelReadsTheFrontAcrossIt
//
//	tests: Face.front
//	behaviour: a pixel wider than the front's step reads the front across it
//	added: 2026-11-01
func TestAWidePixelReadsTheFrontAcrossIt(t *testing.T) {
	up := frameOf(maths.V(0, 1, 0), maths.V(0, 0, 1)).toward(-3, 100)
	face := glowing(newSlopedFlow(t, 2.7))
	face.calm = 1
	if got := face.front(up, 3*maths.Degree); !(math.Abs(got-1.7) <= 1e-6) {
		t.Errorf("%g, want 1.7", got)
	}
}
