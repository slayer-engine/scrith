package oceantex

import (
	"math"
	"testing"
)

// TestStirringIsAShareOfTheWavesOwnSpeed
//
//	tests: Sea.Stirring
//	behaviour: over a grown sea it is a tenth of height by peak, and rises
//	anti-test of: TestWaterUnderNoWindIsNotStirred
//	added: 2026-12-23
func TestStirringIsAShareOfTheWavesOwnSpeed(t *testing.T) {
	var before float64
	for _, wind := range []float64{4, 8, 14} {
		sea := Sea{Wind: wind, Fetch: 80000}
		orbital := sea.Height() / heightTimes * sea.Peak()
		got := sea.Stirring() / stirShare / orbital
		// the speeds of a spectrum's shorter waves put its root mean square
		// a third or so over that of its peak
		if got < 1.1 || got > 1.6 {
			t.Errorf("under %v the water moves at %.3f of its peak's speed",
				wind, got)
		}
		if !(sea.Stirring() > before) || sea.Stirring() > 0.1 {
			t.Errorf("under %v it is stirred at %.4f, before %.4f", wind,
				sea.Stirring(), before)
		}
		before = sea.Stirring()
	}
}

// TestWaterUnderNoWindIsNotStirred
//
//	tests: Sea.Stirring
//	behaviour: with no wind or no fetch it is nought, whatever the swell
//	anti-test of: TestStirringIsAShareOfTheWavesOwnSpeed
//	added: 2026-12-23
func TestWaterUnderNoWindIsNotStirred(t *testing.T) {
	swell, err := NewSwell(3, 11, math.Pi/3)
	if err != nil {
		t.Fatal(err)
	}
	for _, sea := range []Sea{{}, {Swell: swell}, {Wind: 8, Swell: swell},
		{Fetch: 1000}} {
		if got := sea.Stirring(); got != 0 {
			t.Errorf("%+v is stirred at %v", sea, got)
		}
	}
	windy := Sea{Wind: 8, Fetch: 80000}
	swelled := windy
	swelled.Swell = swell
	if windy.Stirring() != swelled.Stirring() {
		t.Errorf("a swell stirs it from %v to %v", windy.Stirring(),
			swelled.Stirring())
	}
}
