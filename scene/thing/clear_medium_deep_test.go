package thing

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAMediumSendsBackTheShareItIsGiven
//
//	tests: ClearMedium.WithDeepLight, ClearMedium.DeepLight, ClearMedium.MilkyLight
//	behaviour: the copy has the shares and is another medium; the first has none
//	anti-test of: TestDeepLightIsRefusedWhereNoneCanBe
//	added: 2026-12-23
func TestAMediumSendsBackTheShareItIsGiven(t *testing.T) {
	plain, err := NewClearMedium("sea", maths.RGB(0.3, 0.07, 0), 1)
	if err != nil {
		t.Fatal(err)
	}
	back, milky := maths.RGB(0, 0.02, 0), maths.RGB(0.2, 0.3, 0.3)
	deep, err := plain.WithDeepLight(back, milky)
	if err != nil {
		t.Fatal(err)
	}
	if deep.DeepLight() != back || deep.MilkyLight() != milky {
		t.Errorf("the copy sends back %v, and %v where it is milky",
			deep.DeepLight(), deep.MilkyLight())
	}
	for _, none := range []*ClearMedium{plain, nil} {
		if none.DeepLight() != (maths.Light{}) ||
			none.MilkyLight() != (maths.Light{}) {
			t.Errorf("%v sends back %v", none, none.DeepLight())
		}
	}
	if deep.SameOpticalIdentity(plain) ||
		deep.Extinction() != plain.Extinction() {
		t.Error("the copy is the first, or takes another light")
	}
}

// TestDeepLightIsRefusedWhereNoneCanBe
//
//	tests: ClearMedium.WithDeepLight, share
//	behaviour: no medium, one that scatters by steps, and no share of light
//	anti-test of: TestAMediumSendsBackTheShareItIsGiven
//	added: 2026-12-23
func TestDeepLightIsRefusedWhereNoneCanBe(t *testing.T) {
	plain, err := NewClearMedium("sea", maths.RGB(0.3, 0.07, 0), 1)
	if err != nil {
		t.Fatal(err)
	}
	stepped, err := NewClearMediumWithScattering("cloudy", maths.Grey(0.1),
		maths.Grey(0.1), 0, 1, 4, 10)
	if err != nil {
		t.Fatal(err)
	}
	for name, medium := range map[string]*ClearMedium{"no medium": nil,
		"one that scatters": stepped} {
		if _, err := medium.WithDeepLight(maths.Grey(0.01),
			maths.Grey(0.3)); err == nil {
			t.Errorf("%s was given deep light", name)
		}
	}
	// it takes no blue, so none of the blue is ever seen to come back
	for _, back := range []maths.Light{maths.RGB(0, 0, 0.01),
		maths.RGB(-0.1, 0, 0), maths.RGB(0, 1.1, 0),
		maths.RGB(math.NaN(), 0, 0)} {
		if _, err := plain.WithDeepLight(back, maths.Light{}); err == nil {
			t.Errorf("a medium sends back %v", back)
		}
	}
	for _, milky := range []maths.Light{maths.RGB(0, 0, -0.1),
		maths.RGB(1.1, 0, 0), maths.RGB(0, math.NaN(), 0)} {
		if _, err := plain.WithDeepLight(maths.Light{}, milky); err == nil {
			t.Errorf("a medium sends back %v where it is milky", milky)
		}
	}
}
