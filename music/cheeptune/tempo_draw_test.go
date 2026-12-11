//go:build draw

package cheeptune

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"
)

// TestTheStudioPlaysAMarkedNoteLouderOrSofterByItsGain
//
//	tests: Render, strikes
//	behaviour: a note marked in the studio is as loud as an unmarked one times its mark's gain, within a hundredth
//	added: 2026-11-14
func TestTheStudioPlaysAMarkedNoteLouderOrSofterByItsGain(t *testing.T) {
	loud := func(bar string) float64 {
		p := render(t, marked(bar), studioVoicing(fmPair("2"), ""))
		return rms(seconds(p, 0.5, 1.5))
	}
	plain := loud("a4:4")
	for mark, gain := range marks {
		got := loud("a4:4@"+mark) / plain
		if math.Abs(got-gain) > 0.01 {
			t.Errorf("a note marked %s is %.3f of an unmarked one, "+
				"want %v", mark, got, gain)
		}
	}
}

// TestTheGameBoyPlaysAMarkedScoreExactlyAsAnUnmarkedOne
//
//	tests: Render
//	behaviour: the Game Boy plays a score marked pp and ff byte for byte as the unmarked score
//	anti-test of: TestTheStudioPlaysAMarkedNoteLouderOrSofterByItsGain
//	added: 2026-11-14
func TestTheGameBoyPlaysAMarkedScoreExactlyAsAnUnmarkedOne(t *testing.T) {
	plain := render(t, marked("a4:2 c5:2"), voicing(lead, ""))
	loud := render(t, marked("a4:2@pp c5:2@ff"), voicing(lead, ""))
	if !bytes.Equal(pcmBytes(plain.Left), pcmBytes(loud.Left)) {
		t.Errorf("the marks changed what the Game Boy played")
	}
}

// TestADifferentNoteChangesWhatTheGameBoyPlays
//
//	tests: Render
//	behaviour: a score with d5 where another has c5 renders as different bytes on the Game Boy
//	anti-test of: TestTheGameBoyPlaysAMarkedScoreExactlyAsAnUnmarkedOne
//	added: 2026-12-10
//
// So the marked comparison can tell.
func TestADifferentNoteChangesWhatTheGameBoyPlays(t *testing.T) {
	plain := render(t, marked("a4:2 c5:2"), voicing(lead, ""))
	other := render(t, marked("a4:2 d5:2"), voicing(lead, ""))
	if bytes.Equal(pcmBytes(plain.Left), pcmBytes(other.Left)) {
		t.Errorf("two different scores compare as the same")
	}
}

// bothMachines is the Game Boy and the studio each playing turning.
var bothMachines = map[string][]byte{
	"gameboy": voicing(lead+`, {"kind": "noise", "role": "perc",
		"hits": {"k": {"shift": 3, "divisor": 2, "decay": 0.1}}}`, ""),
	"studio": studioVoicing(fmPair("2")+`,`+click(`"reverb": 0`), ""),
}

// TestBothMachinesThePlayheadAndTheSheetHonourATempoChange
//
//	tests: Render, Piece.At, parseCuts, Score.SecondsAt
//	behaviour: with tempo doubled at bar 3 both machines sound bar 4 at ten seconds, playhead and cut sheet agree
//	added: 2026-11-14
//
// The playhead says beat ten at nine seconds, and a cut sheet is held to the
// changed second.
func TestBothMachinesThePlayheadAndTheSheetHonourATempoChange(
	t *testing.T) {
	for name, v := range bothMachines {
		p := render(t, turning(doubled), v)
		// the fourth bar's hit is at ten seconds, not twelve.
		if at := rms(seconds(p, 10, 10.05)); at < 0.001 {
			t.Errorf("%s: nothing at 10 s, where bar 4 begins", name)
		}
		if quiet := rms(seconds(p, 9.8, 9.95)); quiet >
			rms(seconds(p, 10, 10.05))/5 {
			t.Errorf("%s: sound just before bar 4", name)
		}
		// the lead's note in bar 3 is two fast beats, eight to nine.
		s := newSpectrum(seconds(p, 8.2, 8.9), p.Rate)
		if _, at := s.near(440, 30); math.Abs(at-440) > 5 {
			t.Errorf("%s: the lead is not sounding at eight and a half seconds", name)
		}
		// the playhead: nine seconds is beat ten, half way into the
		// third beat of bar three.
		_, bar, beats, _, ok := p.At(9 * time.Second)
		if !ok || math.Abs(beats-10) > 1e-9 || math.Abs(bar-0.5) > 1e-9 {
			t.Errorf("%s: at 9 s the playhead says beat %v, bar %v",
				name, beats, bar)
		}
		if p.Score.Seconds() != 12 {
			t.Errorf("%s: the piece is %v s", name, p.Score.Seconds())
		}
	}
	s, err := ParseScore(turning(doubled))
	if err != nil {
		t.Fatal(err)
	}
	sheet := func(second string) []byte {
		return []byte(`{"group": "g", "mood": "two words", "feeling": "f",
			"intent": "i", "listen_for": "l", "voicing": "@dmg-pad",
			"tempo": 60, "meter": 4, "seconds": 12, "parts": [
			{"name": "a", "bar": 1, "second": 0, "change": "c",
			 "feels": "f"},
			{"name": "b", "bar": 4, "second": ` + second + `,
			 "change": "c", "feels": "f"}]}`)
	}
	if _, err := parseCuts(sheet("10"), s); err != nil {
		t.Errorf("a sheet with the changed second: %v", err)
	}
	_, err = parseCuts(sheet("12"), s)
	wantErr(t, err, "bar 4 starts at 10.00 s")
}

// TestWithNoTempoChangeBarFourBeginsAtTwelveSeconds
//
//	tests: Render, Score.SecondsAt
//	behaviour: the same score with no tempo change has its fourth bar's hit at twelve seconds, not ten, on both
//	anti-test of: TestBothMachinesThePlayheadAndTheSheetHonourATempoChange
//	added: 2026-12-10
func TestWithNoTempoChangeBarFourBeginsAtTwelveSeconds(t *testing.T) {
	// the lead's note in bar three is taken out, so only the hits sound.
	hitsOnly := []byte(strings.Replace(string(turning("[]")),
		`"a4:2 -:2"`, `"-:4"`, 1))
	for name, v := range bothMachines {
		p := render(t, hitsOnly, v)
		if at := rms(seconds(p, 12, 12.05)); at < 0.001 {
			t.Errorf("%s: nothing at 12 s, where bar 4 begins", name)
		}
		if early := rms(seconds(p, 10, 10.05)); early > rms(seconds(p, 12,
			12.05))/5 {
			t.Errorf("%s: a hit at 10 s with no tempo change", name)
		}
	}
}

// delayedTurning is the turning score with its hits only at the start of
// bars one and three and no lead, through the studio with a delay of one
// beat on the click, rendered, and a way to read its level at a second.
func delayedTurning(t *testing.T) func(float64) float64 {
	t.Helper()
	echo := `, "delay": {"beats": "1", "feedback": 0, "tone": 1,
		"level": 1}`
	sc := []byte(strings.Replace(string(turning(doubled)),
		`"k -:3", "k -:3", "k -:3", "k -:3"`,
		`"k -:3", "-:4", "k -:3", "-:4"`, 1))
	sc = []byte(strings.Replace(string(sc), `"a4:2 -:2"`, `"-:4"`, 1))
	v := studioVoicing(fmPair("2")+`,`+click(`"delay": 1`), echo)
	p := render(t, sc, v)
	return func(at float64) float64 {
		return rms(seconds(p, at, at+0.02))
	}
}

// TestTheDelaysRepeatsFollowATempoChange
//
//	tests: repeatsBank.step, newRepeatsBank
//	behaviour: a one-beat delay returns the hit at nought at one second, and the hit at eight at 8.5 s
//	added: 2026-11-14
//
// The hit at nought returns a slow beat later, the hit at eight a fast beat
// later.
func TestTheDelaysRepeatsFollowATempoChange(t *testing.T) {
	loud := delayedTurning(t)
	if loud(1) < loud(0)/2 || loud(8.5) < loud(8)/2 {
		t.Errorf("repeats at 1 s and 8.5 s are %.4f and %.4f", loud(1),
			loud(8.5))
	}
}

// TestTheDelaysRepeatsAreNotOffTheirOwnTemposBeat
//
//	tests: repeatsBank.step, newRepeatsBank
//	behaviour: the repeat of the hit at eight is not at nine, and the hit at nought has none at a half second
//	anti-test of: TestTheDelaysRepeatsFollowATempoChange
//	added: 2026-12-10
//
// Nine is a slow beat later.
func TestTheDelaysRepeatsAreNotOffTheirOwnTemposBeat(t *testing.T) {
	loud := delayedTurning(t)
	if loud(9) > loud(8.5)/50 || loud(0.5) > loud(1)/50 {
		t.Errorf("a repeat off its own tempo's beat")
	}
}
