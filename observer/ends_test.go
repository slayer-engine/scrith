package observer_test

import (
	"testing"
	"time"

	"github.com/janearc/celestial/bands"
	theme "github.com/janearc/libtheme-css/primitives/bands"
	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/slayer-engine/scrith/observer"
)

// patience is how long a swatch may take before the test says its loop
// does not end. Picked by the test author, 2026-11-17: a swatch of a few
// lines takes microseconds.
const patience = 10 * time.Second

// TestALightOfNoPowerIsNotALightOfPower
//
//	tests: Swatch
//	behaviour: a line of no power gives no colour, and a line of power gives one
//	anti-test of: TestASwatchComesBackAsLibthemesColour
//	added: 2026-12-10
func TestALightOfNoPowerIsNotALightOfPower(t *testing.T) {
	dark := observer.Swatch(bands.Lines(map[float64]float64{550: nought}))
	lit := observer.Swatch(bands.Lines(map[float64]float64{550: unity}))
	if dark == lit || dark != (swatch.Swatch{}) {
		t.Errorf("no power is %v and some power is %v", dark, lit)
	}
}

// TestASwatchComesBackAsLibthemesColour
//
//	tests: Swatch
//	behaviour: lines in one band, in three, at the visible's ends and with a band empty give libtheme's colour
//	added: 2026-11-18
//
// The loop ends.
func TestASwatchComesBackAsLibthemesColour(t *testing.T) {
	lo, hi := swatch.Observed()
	for name, spectrum := range map[string]map[float64]float64{
		"one band":        {550: unity},
		"three bands":     {450: 0.5, 550: unity, 650: 0.25},
		"the two ends":    {float64(lo): unity, float64(hi) - 1: unity},
		"a band is empty": {450: unity, 650: unity},
	} {
		done := make(chan swatch.Swatch, 1)
		go func() { done <- observer.Swatch(bands.Lines(spectrum)) }()
		select {
		case got := <-done:
			if want := theme.Lines(spectrum).Swatch(); got != want {
				t.Errorf("%s is %v, not %v", name, got, want)
			}
		case <-time.After(patience):
			t.Fatalf("%s did not come back in %v: a loop does not end",
				name, patience)
		}
	}
}
