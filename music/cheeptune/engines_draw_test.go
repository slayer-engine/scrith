//go:build draw

package cheeptune

import (
	"math"
	"strings"
	"testing"
)

// pluckCents is how far a plucked string may be from its note, and
// decayTolerance how far a measured decay may be from the stated one, as a
// share.
const (
	pluckCents     = 3
	decayTolerance = 0.15
)

// analogSaw is a lead of one saw through a filter, held.
func analogSaw(filter string) string {
	return `{"kind": "analog", "role": "lead", ` + held + `,
		"analog": {"oscillators": [{"shape": "saw"}]` + filter + `}}`
}

// sawTop is how far the top of a held c3 saw, from four to eight
// kilohertz, is under its own note once it is through the filter text
// given, in decibels.
func sawTop(t *testing.T, filter string) float64 {
	t.Helper()
	sc := slow(`{"role": "lead", "bars": ["c3:4"]}`)
	p := render(t, sc, studioVoicing(analogSaw(filter), ""))
	s := newSpectrum(seconds(p, 1, 2), p.Rate)
	own, _ := s.near(hz(48, 0), 5)
	return decibels(s.most(4000, 8000) / own)
}

// TestTheFiltersCutoffMovesTheSpectrumAsStated
//
//	tests: filter.cutoff, Render
//	behaviour: a 500 Hz cutoff takes thirty decibels off a saw's top and follows the note and envelope
//	added: 2026-11-14
//
// The cutoff follows the note and the envelope as stated.
func TestTheFiltersCutoffMovesTheSpectrumAsStated(t *testing.T) {
	open := sawTop(t, "")
	shut := sawTop(t, `, "filter": {"cutoff": 500, "resonance": 0}`)
	// a two-pole filter falls twelve decibels an octave: three octaves
	// above 500 Hz the saw's top is about thirty-six down.
	if open-shut < 30 {
		t.Errorf("a 500 Hz cutoff takes %.1f dB off the top", open-shut)
	}
	// following the note: the same filter on a note two octaves up
	// opens two octaves with follow at one; and c3, an octave under
	// middle c, closes an octave.
	follows := `, "filter": {"cutoff": 500, "resonance": 0, "follow": 1}`
	f := filter{Cutoff: 500, Follow: 1}
	if got := f.cutoff(middleC+24, 0); math.Abs(got-2000) > 1 {
		t.Errorf("following, two octaves up the cutoff is %v", got)
	}
	if sawTop(t, follows) > shut-3 {
		t.Errorf("following a note an octave under middle c did not " +
			"close the filter")
	}
	// and its envelope opens it by its amount, in octaves.
	f = filter{Cutoff: 500}
	if got := f.cutoff(middleC, 3); math.Abs(got-4000) > 1 {
		t.Errorf("opened three octaves the cutoff is %v", got)
	}
}

// TestACutoffFarAboveTheBandLeavesTheSpectrumAlone
//
//	tests: filter.cutoff, Render
//	behaviour: a 20 kHz cutoff leaves a saw's top within three decibels of the unfiltered saw
//	anti-test of: TestTheFiltersCutoffMovesTheSpectrumAsStated
//	added: 2026-12-10
func TestACutoffFarAboveTheBandLeavesTheSpectrumAlone(t *testing.T) {
	open := sawTop(t, "")
	wide := sawTop(t, `, "filter": {"cutoff": 20000, "resonance": 0}`)
	if math.Abs(open-wide) > 3 {
		t.Errorf("a 20 kHz cutoff moves the top by %.1f dB", open-wide)
	}
}

// string is a lead on a plucked string.
func plucked(extra string) string {
	return `{"kind": "pluck", "role": "lead"` + extra + `, "pluck":
		{"brightness": 0.8, "damping": 0.3, "position": 0.2, "decay": 6,
		 "release": 2}}`
}

// cents is how far a frequency is from a wanted one.
func cents(got, want float64) float64 {
	return centsAnOctave * math.Log2(got/want)
}

// TestAPluckedStringIsInTuneLowMiddleAndHigh
//
//	tests: pluckEngine.sound, Render
//	behaviour: a plucked string sounds within three cents of e2, a4 and c7
//	added: 2026-11-14
func TestAPluckedStringIsInTuneLowMiddleAndHigh(t *testing.T) {
	for _, note := range []string{"e2", "a4", "c7"} {
		m, _ := pitch(note)
		p := render(t, slow(`{"role": "lead", "bars": ["`+note+`:4"]}`),
			studioVoicing(plucked(""), ""))
		s := newSpectrum(seconds(p, 0.2, 1.6), p.Rate)
		_, at := s.near(hz(m, 0), hz(m, 0)*0.03)
		if off := cents(at, hz(m, 0)); math.Abs(off) > pluckCents {
			t.Errorf("%s on a string is %.2f cents off", note, off)
		}
	}
}

// TestAStringMovedTenCentsMeasuresTenCentsOff
//
//	tests: pluckEngine.sound, Render
//	behaviour: a string detuned ten cents measures ten cents off, so the tuning measure sees a mistuned loop
//	anti-test of: TestAPluckedStringIsInTuneLowMiddleAndHigh
//	added: 2026-12-10
func TestAStringMovedTenCentsMeasuresTenCentsOff(t *testing.T) {
	p := render(t, slow(`{"role": "lead", "bars": ["a4:4"]}`),
		studioVoicing(plucked(`, "detune": 10`), ""))
	s := newSpectrum(seconds(p, 0.2, 1.6), p.Rate)
	_, at := s.near(440, 15)
	if off := cents(at, 440); math.Abs(off-10) > pluckCents {
		t.Errorf("a string moved 10 cents measures %.2f", off)
	}
}

// pluckedAt is the strength of a string's first three harmonics of a2
// when it is plucked at the position given.
func pluckedAt(t *testing.T, position string) (first, second, third float64) {
	t.Helper()
	at := strings.Replace(plucked(""), `"position": 0.2`,
		`"position": `+position, 1)
	p := render(t, slow(`{"role": "lead", "bars": ["a2:4"]}`),
		studioVoicing(at, ""))
	s := newSpectrum(seconds(p, 0.05, 0.6), p.Rate)
	first, _ = s.near(110, 5)
	second, _ = s.near(220, 5)
	third, _ = s.near(330, 5)
	return first, second, third
}

// TestAStringPluckedInTheMiddleHasNoEvenOvertones
//
//	tests: pluckEngine.burst, Render
//	behaviour: a string plucked at its middle has a second harmonic a tenth of its first, a third above it
//	added: 2026-11-14
func TestAStringPluckedInTheMiddleHasNoEvenOvertones(t *testing.T) {
	first, second, third := pluckedAt(t, "0.5")
	if second > first/10 || third < second {
		t.Errorf("plucked in the middle: overtones %.3f %.3f %.3f",
			first, second, third)
	}
}

// TestAStringPluckedNearItsEndHasItsEvenOvertones
//
//	tests: pluckEngine.burst, Render
//	behaviour: a string plucked a fifth along has a second harmonic over a tenth of its first
//	anti-test of: TestAStringPluckedInTheMiddleHasNoEvenOvertones
//	added: 2026-12-10
func TestAStringPluckedNearItsEndHasItsEvenOvertones(t *testing.T) {
	first, second, _ := pluckedAt(t, "0.2")
	if second <= first/10 {
		t.Errorf("plucked a fifth along: second %.3f against first %.3f",
			second, first)
	}
}

// struck is a lead on a struck object.
func struck(modal string) string {
	return `{"kind": "modal", "role": "lead", "modal": ` + modal + `}`
}

// ringing is how strong the partial at a frequency is over a tenth of a
// second from a moment.
func ringing(p *Piece, at, hertz float64) float64 {
	s := newSpectrum(seconds(p, at, at+0.1), p.Rate)
	strength, _ := s.near(hertz, 15)
	return strength
}

// threeModes is a struck object of three modes of our own, hit on a3, so
// the stated numbers are in the test.
func threeModes(t *testing.T) *Piece {
	t.Helper()
	return render(t, slow(`{"role": "lead", "bars": ["a3:4"]}`),
		studioVoicing(struck(`{"hardness": 1, "modes": [
			{"ratio": 1, "decay": 2, "level": 1},
			{"ratio": 2.76, "decay": 1, "level": 0.8},
			{"ratio": 5.4, "decay": 0.5, "level": 0.6}]}`), ""))
}

// TestAModalSetsPartialsAreAtItsRatiosAndDieInTheirTimes
//
//	tests: buildModal, resonator.step, Render
//	behaviour: a modal set's partials sit within five cents of its ratios and fall sixty decibels as stated
//	added: 2026-11-14
//
// Each partial falls in its stated time.
func TestAModalSetsPartialsAreAtItsRatiosAndDieInTheirTimes(t *testing.T) {
	modes := []mode{{1, 2, 1}, {2.76, 1, 0.8}, {5.4, 0.5, 0.6}}
	p := threeModes(t)
	s := newSpectrum(seconds(p, 0.02, 0.4), p.Rate)
	for _, mode := range modes {
		want := 220 * mode.Ratio
		_, at := s.near(want, 20)
		if math.Abs(cents(at, want)) > 5 {
			t.Errorf("the mode at %v times the note is at %.1f Hz", mode.Ratio, at)
		}
		// between a tenth and four tenths of a second a mode falls by
		// sixty decibels times three tenths over its time.
		fell := decibels(ringing(p, 0.1, want) / ringing(p, 0.4, want))
		stated := 60 * 0.3 / mode.Decay
		if math.Abs(fell-stated) > decayTolerance*stated {
			t.Errorf("the mode at %v fell %.1f dB in 0.3 s, stated %.1f",
				mode.Ratio, fell, stated)
		}
	}
}

// TestAModalSetHasNothingAtTheWholeMultiplesAStringWould
//
//	tests: buildModal, Render
//	behaviour: a set of three modes has nothing within forty decibels at 440 or 660 Hz, a string's multiples
//	anti-test of: TestAModalSetsPartialsAreAtItsRatiosAndDieInTheirTimes
//	added: 2026-12-10
func TestAModalSetHasNothingAtTheWholeMultiplesAStringWould(t *testing.T) {
	p := threeModes(t)
	s := newSpectrum(seconds(p, 0.02, 0.4), p.Rate)
	for _, not := range []float64{440, 660} {
		if strongAt(s, not, -40) {
			t.Errorf("a partial at %v Hz, which the modes do not hold",
				not)
		}
	}
}

// blowAt is the first and fourth modes of a bar struck on a3 with the
// hardness given, against the first, in decibels, and where the first is.
func blowAt(t *testing.T, hardness string) (fourth, first float64) {
	t.Helper()
	p := render(t, slow(`{"role": "lead", "bars": ["a3:4"]}`),
		studioVoicing(struck(`{"set": "bar", "decay": 2,
			"hardness": `+hardness+`}`), ""))
	s := newSpectrum(seconds(p, 0, 0.2), p.Rate)
	own, at := s.near(220, 10)
	high, _ := s.near(220*barRatios(6, 0, 1)[3], 20)
	return decibels(high / own), at
}

// TestAHardBlowRingsTheHighModesAndASoftOneDoesNot
//
//	tests: modalEngine.blow, Render
//	behaviour: the bar's fourth mode is twelve decibels higher over its first for a hard blow than a soft one
//	added: 2026-11-14
func TestAHardBlowRingsTheHighModesAndASoftOneDoesNot(t *testing.T) {
	hard, _ := blowAt(t, "1")
	soft, _ := blowAt(t, "0")
	if hard-soft < 12 {
		t.Errorf("the fourth mode is %.1f dB hard and %.1f dB soft",
			hard, soft)
	}
}

// TestHardnessDoesNotMoveTheFirstMode
//
//	tests: modalEngine.blow, Render
//	behaviour: a hard blow and a soft one ring the bar's first mode at the same pitch, within five cents
//	anti-test of: TestAHardBlowRingsTheHighModesAndASoftOneDoesNot
//	added: 2026-12-10
func TestHardnessDoesNotMoveTheFirstMode(t *testing.T) {
	_, hard := blowAt(t, "1")
	_, soft := blowAt(t, "0")
	if math.Abs(cents(hard, soft)) > 5 {
		t.Errorf("the first mode is at %.1f Hz hard and %.1f Hz soft",
			hard, soft)
	}
}

// bowlLate is how far down the bowl struck on a3 is, from its first
// moments to two seconds on, in decibels, with the release text given.
func bowlLate(t *testing.T, release string) float64 {
	t.Helper()
	p := render(t, slow(`{"role": "lead", "bars": ["a3:1 -:3"]}`),
		studioVoicing(struck(`{"set": "bowl", "decay": 8,
			"hardness": 0.5`+release+`}`), ""))
	return decibels(rms(seconds(p, 2, 2.2)) / rms(seconds(p, 0.5, 0.7)))
}

// TestAHandOnAStruckThingStopsIt
//
//	tests: modalEngine.ring, Render
//	behaviour: a bowl with a release of three tenths of a second is sixty decibels down two seconds on
//	added: 2026-11-14
func TestAHandOnAStruckThingStopsIt(t *testing.T) {
	if damped := bowlLate(t, `, "release": 0.3`); damped > -60 {
		t.Errorf("damped, the bowl is only %.1f dB down", damped)
	}
}

// TestWithoutAHandAStruckThingRingsOn
//
//	tests: modalEngine.ring, Render
//	behaviour: a bowl left alone is less than fifteen decibels down a second after its note
//	anti-test of: TestAHandOnAStruckThingStopsIt
//	added: 2026-12-10
func TestWithoutAHandAStruckThingRingsOn(t *testing.T) {
	if free := bowlLate(t, ""); free < -15 {
		t.Errorf("left alone, the bowl is %.1f dB down a second on", free)
	}
}

// kit is a drum channel with a kick and a hat.
const kit = `{"kind": "drum", "role": "perc", "drums": {
	"k": {"tone": 50, "sweep": 24, "fall": 0.05, "decay": 0.4,
	      "click": 0.3},
	"h": {"noise": 1, "noise_decay": 0.05, "colour": 8000}}}`

// TestAKickFallsToItsToneAndAHatHasNoBottom
//
//	tests: drumEngine.sound, Render
//	behaviour: a kick lands on its 50 Hz tone after its fall, and a hat has nothing under a kilohertz
//	added: 2026-11-14
//
// The kick starts over 100 Hz.
func TestAKickFallsToItsToneAndAHatHasNoBottom(t *testing.T) {
	p := render(t, slow(`{"role": "perc", "bars": ["k:2 h:2"]}`),
		studioVoicing(kit, ""))
	// once the fall is over the kick is at its tone.
	s := newSpectrum(seconds(p, 0.1, 0.35), p.Rate)
	if _, at := s.near(50, 30); math.Abs(at-50) > 4 {
		t.Errorf("the kick lands on %.1f Hz, want 50", at)
	}
	// in its first hundredth it is well above: two octaves up at the
	// start, so most of that window is over 100 Hz.
	early := frequency(seconds(p, 0, 0.02), p.Rate)
	if early < 100 {
		t.Errorf("the kick starts at %.0f Hz, no higher than it ends",
			early)
	}
	// the hat, at two seconds, has nothing under a kilohertz.
	s = newSpectrum(seconds(p, 2, 2.05), p.Rate)
	if got := decibels(s.most(20, 1000) / s.most(6000, 16000)); got > -20 {
		t.Errorf("the hat's bottom is %.1f dB against its top", got)
	}
}

// kickStart is how far the first twentieth of a second of a kick
// through a channel has its band from 100 to 400 Hz over its tone's
// band from 30 to 70 Hz, in decibels.
func kickStart(t *testing.T, channel string) float64 {
	t.Helper()
	p := render(t, slow(`{"role": "perc", "bars": ["k:2 -:2"]}`),
		studioVoicing(channel, ""))
	s := newSpectrum(seconds(p, 0, 0.05), p.Rate)
	return power(s, 100, 400) - power(s, 30, 70)
}

// TestAKickWithNoSweepStartsAtItsTone
//
//	tests: drumEngine.sound, Render
//	behaviour: a kick with no sweep is ten decibels lower than a swept kick in the band above its tone
//	anti-test of: TestAKickFallsToItsToneAndAHatHasNoBottom
//	added: 2026-12-10
func TestAKickWithNoSweepStartsAtItsTone(t *testing.T) {
	flat := strings.Replace(kit, `"sweep": 24, "fall": 0.05, `, "", 1)
	if swept, still := kickStart(t, kit), kickStart(t, flat); swept-still <
		10 {
		t.Errorf("the first moments are %.1f dB above the tone swept "+
			"and %.1f dB with no sweep", swept, still)
	}
}
