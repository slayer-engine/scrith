package flame

import (
	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
	"math"
	"testing"
	"time"
)

func samplingBody(t *testing.T) *Body {
	t.Helper()
	body, err := NewBody(Fire{Radius: .8, Height: 1.8, Absorption: 2,
		Hottest: measure.Kelvin(1500), Edge: measure.Kelvin(900), Seed: 3}, 1e3)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// TestFlameScaleHeatAndTimedEmissionStayCoherent
//
//	tests: NewBody, Body.Finest, Body.Shine, Body.Tick
//	behaviour: the finest eddy is under the radius, the glow ticks with density, equal ends give one colour
//	added: 2026-11-14
//
// The finest eddy is between nought and the radius. An edge as hot as the
// middle gives one colour.
func TestFlameScaleHeatAndTimedEmissionStayCoherent(t *testing.T) {
	body := samplingBody(t)
	if body.Finest() <= 0 || body.Finest() >= body.fire.Radius {
		t.Fatal("unbounded eddy scale")
	}
	p := maths.V(.2, .7, .1)
	later := body.Tick(time.Second).(*Body)
	if body.Shine().Tick(time.Second).At(p) != later.Shine().At(p) {
		t.Fatal("emission time differs from density time")
	}
	fire := body.fire
	fire.Edge = fire.Hottest
	uniform, err := NewBody(fire, 1)
	if err != nil {
		t.Fatal(err)
	}
	if uniform.Shine().At(p) != uniform.Shine().At(maths.V(0, .2, 0)) {
		t.Fatal("uniform heat changed colour")
	}
}

// TestAFlameTooWideToPuffIsRefused
//
//	tests: NewBody
//	behaviour: a flame whose width overflows its puff period is refused, the same fire at a finite width is made
//	anti-test of: TestFlameScaleHeatAndTimedEmissionStayCoherent
//	added: 2026-12-10
func TestAFlameTooWideToPuffIsRefused(t *testing.T) {
	fire := samplingBody(t).fire
	fire.Edge = fire.Hottest
	if _, err := NewBody(fire, 1); err != nil {
		t.Fatalf("the finite fire was refused: %v", err)
	}
	fire.Radius = math.MaxFloat64
	if _, err := NewBody(fire, 1); err == nil {
		t.Fatal("overflowing period accepted")
	}
}
