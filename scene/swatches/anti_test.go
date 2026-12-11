package swatches

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestACoolLabIsGreenAndBlue
//
//	tests: Lab
//	behaviour: a Lab with a green a* and a blue b* comes out green over red and blue over green
//	anti-test of: TestLabIsCIELAB
//	added: 2026-12-10
func TestACoolLabIsGreenAndBlue(t *testing.T) {
	cool := Light(Lab(50, -20, -30))
	if !(cool.G > cool.R && cool.B > cool.G) {
		t.Errorf("a green, blue Lab came out %v", cool)
	}
}

// TestALampMayGiveMoreThanItsShare
//
//	tests: Light
//	behaviour: the sun's white, a lamp and not a paint, has a channel past one
//	anti-test of: TestEveryPaintIsAShareOfTheLight
//	added: 2026-12-10
func TestALampMayGiveMoreThanItsShare(t *testing.T) {
	lamp := Light(SunWhite)
	if lamp.R <= 1 && lamp.G <= 1 && lamp.B <= 1 {
		t.Errorf("the sun's white is %v, a share", lamp)
	}
}

// TestASwatchIsNotTheLightOfAnother
//
//	tests: Light
//	behaviour: chalk is not the light clay was made from
//	anti-test of: TestSwatchesAreTheLightTheyWereMadeFrom
//	added: 2026-12-10
func TestASwatchIsNotTheLightOfAnother(t *testing.T) {
	if near(Light(Chalk), maths.RGB(0.70, 0.30, 0.20)) {
		t.Errorf("chalk %v is clay's light", Light(Chalk))
	}
}
