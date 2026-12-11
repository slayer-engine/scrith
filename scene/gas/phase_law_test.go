package gas

import (
	"math"
	"testing"

	"github.com/janearc/celestial/radiation"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestRayleighsLobeIsWorkedByHand
//
//	tests: Gas.PhaseAt
//	behaviour: with no asymmetry the lobe is 3/(16 pi) times one plus the cosine squared, alike forward and back
//	added: 2026-11-01
//
// Rayleigh's lobe is three over sixteen pi times one plus the cosine
// squared, worked at three angles: square on, 3/(16 pi); along the line
// either way, twice that; and at a cosine of a half, 1.25 times the first.
// The sum to one over the sphere cannot tell this lobe from an even one.
func TestRayleighsLobeIsWorkedByHand(t *testing.T) {
	side := 3 / (16 * math.Pi)
	for _, g := range []Gas{Air(), {}, {Name: "bare"}} {
		wantClose(t, "square on", g.PhaseAt(0), side)
		wantClose(t, "along, forward", g.PhaseAt(1), 2*side)
		wantClose(t, "along, back", g.PhaseAt(-1), 2*side)
		wantClose(t, "at a half", g.PhaseAt(0.5), 1.25*side)
	}
}

// TestHenyeyAndGreensteinsLobeIsWorkedByHand
//
//	tests: Gas.PhaseAt
//	behaviour: at a half the lobe is worked forward, back and square on; a negative asymmetry turns it about
//	added: 2026-11-01
//
// Henyey and greenstein's lobe at an asymmetry of a half, worked: head on
// forward it is (1+g)/(4 pi (1-g)^2), 1.5/pi; straight back it is
// (1-g)/(4 pi (1+g)^2), 1/(18 pi); square on, 0.75/(4 pi 1.25^1.5). A
// negative asymmetry is the same lobe turned about.
func TestHenyeyAndGreensteinsLobeIsWorkedByHand(t *testing.T) {
	fwd := Gas{Name: "half", Phase: 0.5}
	wantClose(t, "forward", fwd.PhaseAt(1), 1.5/math.Pi)
	wantClose(t, "back", fwd.PhaseAt(-1), 1/(18*math.Pi))
	wantClose(t, "square on", fwd.PhaseAt(0), 0.75/(4*math.Pi*math.Pow(1.25, 1.5)))
	back := Gas{Name: "minus half", Phase: -0.5}
	wantClose(t, "turned about, forward", back.PhaseAt(1), 1/(18*math.Pi))
	wantClose(t, "turned about, back", back.PhaseAt(-1), 1.5/math.Pi)
}

// TestInscatterIsTheProductOfThreeThings
//
//	tests: Gas.Inscatter
//	behaviour: in-scattered light is the lamp's light times the scattering per metre times the phase at the angle
//	added: 2026-11-01
//
// Air at 450 nm scatters 1.16e-5 times (550/450)^4 a metre, that being
// (11/9)^4, 14641/6561; its phase at a cosine of a half is 1.25 times
// 3/(16 pi). The absorption has no part in it.
func TestInscatterIsTheProductOfThreeThings(t *testing.T) {
	scatter := 1.16e-5 * 14641.0 / 6561
	phase := 1.25 * 3 / (16 * math.Pi)
	got := Air().Inscatter(maths.Band{Nanometres: 450}, maths.RGB(2, 3, 5), 0.5)
	wantLight(t, "air at 450", got, maths.RGB(2*scatter*phase, 3*scatter*phase,
		5*scatter*phase))
}

// TestInscatterTakesTheScatteringAndNotTheAbsorption
//
//	tests: Gas.Inscatter
//	behaviour: haze forward in-scatters its scattering times the lobe, the absorption taking no part
//	added: 2026-11-01
//
// A gas that scatters and absorbs different amounts, here haze's table
// figures (1e-4 and 1e-5 a metre, held so nothing moves, not measured
// values) and its asymmetry of 0.7, forward at a cosine of one: the
// scattering only, times 1.7/(4 pi 0.09).
func TestInscatterTakesTheScatteringAndNotTheAbsorption(t *testing.T) {
	forward := 1.7 / (4 * math.Pi * 0.09)
	got := Haze().Inscatter(maths.Band{Nanometres: 550}, maths.Grey(1), 1)
	wantLight(t, "haze forward", got, maths.Grey(1e-4*forward))
}

// TestNoLightInscattersNothing
//
//	tests: Gas.Inscatter
//	behaviour: a lamp of no light gives no in-scattered light
//	anti-test of: TestInscatterIsTheProductOfThreeThings
//	added: 2026-12-10
//
// No light in is no light out, however the gas scatters and at whatever
// angle: a factor of nought makes the product nought.
func TestNoLightInscattersNothing(t *testing.T) {
	for _, cos := range []float64{-1, 0, 0.5, 1} {
		got := Air().Inscatter(maths.Band{Nanometres: 450}, maths.Light{}, cos)
		if got != (maths.Light{}) {
			t.Errorf("no light at a cosine of %v gave %v", cos, got)
		}
	}
}

// TestAGasThatOnlyAbsorbsInscattersNothing
//
//	tests: Gas.Inscatter
//	behaviour: a gas with absorption and no scattering gives no in-scattered light
//	anti-test of: TestInscatterTakesTheScatteringAndNotTheAbsorption
//	added: 2026-12-10
//
// A gas that only absorbs scatters nothing toward the eye, however much
// it takes: the absorption has no part in what is sent.
func TestAGasThatOnlyAbsorbsInscattersNothing(t *testing.T) {
	soot := Gas{Ranges: map[radiation.Range]Optics{
		thing.Visible(): {Absorb: 5}}}
	got := soot.Inscatter(maths.Band{Nanometres: 550}, maths.Grey(1), 1)
	if got != (maths.Light{}) {
		t.Errorf("a gas that only absorbs in-scattered %v", got)
	}
}

// TestAnAsymmetricGasIsNotRayleighs
//
//	tests: Gas.PhaseAt
//	behaviour: a gas with an asymmetry gives neither rayleigh's figure square on nor the same forward as back
//	anti-test of: TestRayleighsLobeIsWorkedByHand
//	added: 2026-12-10
//
// The lobe of an asymmetry of a half is not rayleigh's: square on it is
// not 3/(16 pi), and forward it is not what it is back.
func TestAnAsymmetricGasIsNotRayleighs(t *testing.T) {
	half := Gas{Name: "half", Phase: 0.5}
	if got := half.PhaseAt(0); got == 3/(16*math.Pi) {
		t.Errorf("a half's lobe square on is rayleigh's %v", got)
	}
	if fwd, back := half.PhaseAt(1), half.PhaseAt(-1); fwd == back {
		t.Errorf("a half's lobe is %v forward and the same back", fwd)
	}
}
