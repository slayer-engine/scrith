package whitecap

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/foam"
)

// This file's tests hold whitecaps to the way they were when they were looked at
// and counted. Much of what shapes one was picked by eye, so no law says when it
// is wrong: whoever changes it has to look again, and then write down here what
// they saw.

// TestWhitecapsAreTheOnesThatWereLookedAt
//
//	tests: Whitecaps.At, breaker.sheet, breaker.look, breaker.breaking, roughen, lay
//	behaviour: each gale band matches reference mean foam levels between history samples
//	anti-test of: TestFoamFadesAsItDidWhenItWasLookedAt
//	added: 2026-12-24
func TestWhitecapsAreTheOnesThatWereLookedAt(t *testing.T) {
	// a last bit of rounding may turn a few samples of a million over
	const near = 2e-5
	want := []foam.Foam{{Brief: 0.05570430, Lasting: 0.00419509},
		{Brief: 0.04786913, Lasting: 0.00436254}}
	for band, sheet := range capsOf(t, gale).At(galeAt).Sheets {
		var brief, lasting float64
		count := float64(len(sheet.Levels[0]))
		for _, word := range sheet.Levels[0] {
			lies := foam.FromWord(word)
			brief, lasting = brief+lies.Brief/count, lasting+lies.Lasting/count
		}
		if !(math.Abs(brief-want[band].Brief) <= near &&
			math.Abs(lasting-want[band].Lasting) <= near) {
			t.Errorf("on band %d %.8f and %.8f of a layer lie, not %+v", band,
				brief, lasting, want[band])
		}
	}
}

// TestFoamFadesAsItDidWhenItWasLookedAt
//
//	tests: left
//	behaviour: at once, as its air comes up, while it trails and as it goes, as much of each kind is left as was
//	anti-test of: TestWhitecapsAreTheOnesThatWereLookedAt
//	added: 2026-12-24
func TestFoamFadesAsItDidWhenItWasLookedAt(t *testing.T) {
	const near = 1e-9
	for _, each := range []struct {
		age  float64
		want foam.Foam
	}{
		{0, foam.Foam{Brief: 3.93, Lasting: 0.07}},
		{0.3, foam.Foam{Brief: 2.4354751156, Lasting: 0.0694769638}},
		{2, foam.Foam{Brief: 0.7152073037, Lasting: 0.0665860597}},
		{7, foam.Foam{Brief: 0.1245933661, Lasting: 0.0526507443}},
		{12, foam.Foam{Brief: 0.0059863963, Lasting: 0.0112011715}}} {
		got := left(each.age, 1)
		if !(math.Abs(got.Brief-each.want.Brief) <= near &&
			math.Abs(got.Lasting-each.want.Lasting) <= near) {
			t.Errorf("after %g s %+v is left, not %+v", each.age, got,
				each.want)
		}
	}
}
