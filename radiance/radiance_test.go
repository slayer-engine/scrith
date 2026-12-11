package radiance_test

import (
	"math"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/celestial/radiation"
	"github.com/slayer-engine/scrith/radiance"
)

// The numbers these tests use.
const (
	// glowing is a radiance picked by the test author, 2026-11-01, of no
	// meaning but its own.
	glowing = 3.25
	// halved is a share. Defined: a half.
	halved = 0.5
	// sunKelvin and greenNanometres are a black body as hot as the sun's
	// surface, 5772 K (IAU 2015 B3), at 500 nm, in the middle of what an
	// eye sees.
	sunKelvin       = 5772
	greenNanometres = 500
	// metresANanometre is the metres in a nanometre. Defined by the si.
	metresANanometre = 1e-9
	// relative is how near the typed law comes to celestial's plain one:
	// the wavelength goes to metres and back, which rounds in the last
	// bits. Measured on 2026-11-01 against slayer's own law over 360 to
	// 830 nm and 1000 to 10000 K: 1.4e-14 at worst.
	relative = 1e-12
)

// TestARadianceReadsBackAndScales
//
//	tests: WattsPerNanometre, Radiance.InWattsPerNanometre, Radiance.Times
//	behaviour: a radiance reads back as it was made, and scales by a share
//	added: 2026-11-01
func TestARadianceReadsBackAndScales(t *testing.T) {
	glow := radiance.WattsPerNanometre(glowing)
	if got := glow.InWattsPerNanometre(); got != glowing {
		t.Errorf("a radiance of %v reads back %v", glowing, got)
	}
	if got := glow.Times(halved).InWattsPerNanometre(); got != glowing*halved {
		t.Errorf("half of %v is %v", glowing, got)
	}
}

// TestPlanckIsCelestialsLawTyped
//
//	tests: Planck
//	behaviour: a sun-hot body at 500 nm, the wavelength in metres, is what celestial's Planck gives in nanometres
//	added: 2026-11-01
func TestPlanckIsCelestialsLawTyped(t *testing.T) {
	got := radiance.Planck(measure.Kelvin(sunKelvin),
		measure.Metres(greenNanometres*metresANanometre)).InWattsPerNanometre()
	want := radiation.Planck(greenNanometres, sunKelvin)
	if !(math.Abs(got-want) <= relative*want) {
		t.Errorf("planck at %v K and %v nm is %v, celestial's %v",
			float64(sunKelvin), float64(greenNanometres), got, want)
	}
}

// TestARadianceScaledByNothingIsNoLight
//
//	tests: Radiance.Times
//	behaviour: a radiance scaled by nought is none, and by one is itself
//	anti-test of: TestARadianceReadsBackAndScales
//	added: 2026-12-10
func TestARadianceScaledByNothingIsNoLight(t *testing.T) {
	glow := radiance.WattsPerNanometre(glowing)
	if got := glow.Times(0).InWattsPerNanometre(); got != 0 {
		t.Errorf("a radiance scaled by nothing is %v", got)
	}
	if got := glow.Times(1).InWattsPerNanometre(); got != glowing {
		t.Errorf("a radiance scaled by one is %v, not %v", got, glowing)
	}
}

// TestPlanckOfNothingIsNone
//
//	tests: Planck
//	behaviour: no heat, no wavelength, less of either, or no number gives no light
//	anti-test of: TestPlanckIsCelestialsLawTyped
//	added: 2026-11-01
func TestPlanckOfNothingIsNone(t *testing.T) {
	green := measure.Metres(greenNanometres * metresANanometre)
	sun := measure.Kelvin(sunKelvin)
	notANumber := measure.Kelvin(math.NaN())
	for name, glow := range map[string]radiance.Radiance{
		"no heat":         radiance.Planck(measure.Kelvin(0), green),
		"less than none":  radiance.Planck(measure.Kelvin(-sunKelvin), green),
		"heat no number":  radiance.Planck(notANumber, green),
		"no wavelength":   radiance.Planck(sun, measure.Metres(0)),
		"wavelength less": radiance.Planck(sun, measure.Metres(-1)),
	} {
		if got := glow.InWattsPerNanometre(); got != 0 {
			t.Errorf("%s gives %v", name, got)
		}
	}
}

// TestPlanckOfLessThanAUnitOfEitherStillGivesLight
//
//	tests: Planck
//	behaviour: a body of a kelvin or less, or a wavelength of a nanometre or less, glows as celestial's law says
//	anti-test of: TestPlanckOfNothingIsNone
//	added: 2026-11-18
func TestPlanckOfLessThanAUnitOfEitherStillGivesLight(t *testing.T) {
	for name, each := range map[string]struct{ kelvin, nanometres float64 }{
		"a kelvin, a millimetre":         {1, 1e6},
		"half a kelvin, a millimetre":    {0.5, 1e6},
		"a nanometre, a megakelvin":      {1e6, 1},
		"half a nanometre, a megakelvin": {1e6, 0.5},
	} {
		got := radiance.Planck(measure.Kelvin(each.kelvin),
			measure.Metres(each.nanometres*metresANanometre)).InWattsPerNanometre()
		want := radiation.Planck(each.nanometres, each.kelvin)
		if !(want > 0) {
			t.Fatalf("%s: celestial gives %v, so this is not a case", name, want)
		}
		if !(math.Abs(got-want) <= relative*want) {
			t.Errorf("%s: planck is %v, celestial's %v", name, got, want)
		}
	}
}
