//go:build draw

package cheeptune

import (
	"math"
	"strings"
	"testing"
)

// TestAStudioMixThatClipsIsRefusedWithItsPeakAndMaster
//
//	tests: Render, settle
//	behaviour: a studio mix with a master of three is refused as clipping, naming that master
//	added: 2026-11-14
func TestAStudioMixThatClipsIsRefusedWithItsPeakAndMaster(t *testing.T) {
	loud := []byte(`{"name": "v", "machine": "studio", "master": 3,
		"channels": [` + fmPair("2") + `]}`)
	s, _ := ParseScore(slow(`{"role": "lead", "bars": ["a4:4"]}`))
	v, err := ParseVoicing(loud)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Render(s, v)
	wantErr(t, err, "and clips; lower the voicing's master, which is 3")
}

// TestAStudioMixAtTheDefaultMasterIsNotRefused
//
//	tests: Render, settle
//	behaviour: the same note with no master set renders with a peak within five percent of the default master
//	anti-test of: TestAStudioMixThatClipsIsRefusedWithItsPeakAndMaster
//	added: 2026-12-10
func TestAStudioMixAtTheDefaultMasterIsNotRefused(t *testing.T) {
	s, _ := ParseScore(slow(`{"role": "lead", "bars": ["a4:4"]}`))
	quiet := []byte(`{"name": "v", "machine": "studio",
		"channels": [` + fmPair("2") + `]}`)
	v, _ := ParseVoicing(quiet)
	p, err := Render(s, v)
	if err != nil || p.Peak > masterDefault*1.05 {
		t.Errorf("at the default master: peak %v, %v", p, err)
	}
}

// bowlLow is how strong the bowl's 220 Hz is two to three seconds into a
// piece, for a bowl channel of the fields given playing the bar given.
func bowlLow(t *testing.T, fields, bar string) float64 {
	t.Helper()
	channel := studioChannelOf("modal", "lead", fields+`"modal":
		{"set": "bowl", "hardness": 0.5, "decay": 10}`)
	p := render(t, slow(`{"role": "lead", "bars": ["`+bar+`"]}`),
		studioVoicing(channel, ""))
	s := newSpectrum(seconds(p, 2, 3), p.Rate)
	strength, _ := s.near(220, 10)
	return strength
}

// TestATakenVoiceIsHeardToStop
//
//	tests: steal, victim, Render
//	behaviour: a one-voice bowl struck on a3 then a5 keeps under a hundredth of the 220 Hz a roomy bowl does
//	added: 2026-11-14
//
// The comparison is with a bowl that has voices to spare.
func TestATakenVoiceIsHeardToStop(t *testing.T) {
	// a ringing bowl with one voice: the second note takes the first.
	bar := "a3:1 a5:1 -:2"
	taken, kept := bowlLow(t, `"voices": 1, `, bar), bowlLow(t, "", bar)
	if taken > kept/100 {
		t.Errorf("the taken voice still rings: %v against %v", taken,
			kept)
	}
}

// TestAVoiceWithVoicesToSpareIsNotTaken
//
//	tests: steal, Render
//	behaviour: a bowl with voices to spare rings its first note on after a second as it does alone, within two
//	anti-test of: TestATakenVoiceIsHeardToStop
//	added: 2026-12-10
//
// The ring is within a factor of two of the note alone.
func TestAVoiceWithVoicesToSpareIsNotTaken(t *testing.T) {
	both := bowlLow(t, "", "a3:1 a5:1 -:2")
	alone := bowlLow(t, "", "a3:1 -:3")
	if both < alone/2 || both > alone*2 {
		t.Errorf("with a second note the first rings %v, alone %v", both,
			alone)
	}
}

// studioLoopBars is a bar of three beats of nothing and a hit, and a bar
// of nothing, in the studio with a reverb sent the click, played once or
// looped as asked.
func studioLoopBars(t *testing.T, loop bool) *Piece {
	t.Helper()
	room := `, "reverb": {"size": 0.8, "decay": 3, "damping": 0,
		"level": 1}`
	bars := string(slow(`{"role": "perc", "bars": ["-:3 k", "-:4"]}`))
	if loop {
		bars = strings.Replace(bars, `"loop": false`, `"loop": true`, 1)
	}
	return render(t, []byte(bars), studioVoicing(click(`"reverb": 1`),
		room))
}

// TestAStudioLoopCarriesItsTailIntoItsStart
//
//	tests: Render, studioChannel.ticks
//	behaviour: a studio loop is eight seconds, holds at its start the ring the piece has past eight, marks inside
//	added: 2026-11-14
//
// The ring is the one the piece played once has past eight seconds.
func TestAStudioLoopCarriesItsTailIntoItsStart(t *testing.T) {
	loop := studioLoopBars(t, true)
	// the loop is exactly its bars long.
	if got := loop.Duration().Seconds(); math.Abs(got-8) > 0.001 {
		t.Errorf("the loop is %v s, want 8", got)
	}
	// what played once rings past eight seconds; folded, that ring is
	// at the loop's start.
	once := studioLoopBars(t, false)
	tail := rms(once.Left[8*once.Rate:])
	if start := rms(seconds(loop, 0, 0.5)); start == 0 || tail == 0 {
		t.Errorf("the loop's start holds %v of a tail of %v", start, tail)
	}
	// and a loop's marks stay inside it.
	for _, tick := range loop.Ticks[0] {
		if tick.At < 0 || tick.At >= 8 {
			t.Fatalf("a mark at %v s in an 8 s loop", tick.At)
		}
	}
}

// TestAStudioPieceThatPlaysOnceIsSilentAtItsStart
//
//	tests: Render
//	behaviour: the same studio piece not looped is silent in its first half second, where the loop has the tail
//	anti-test of: TestAStudioLoopCarriesItsTailIntoItsStart
//	added: 2026-12-10
//
// The loop holds the reverb's tail there.
func TestAStudioPieceThatPlaysOnceIsSilentAtItsStart(t *testing.T) {
	once := studioLoopBars(t, false)
	if rms(seconds(once, 0, 0.5)) != 0 {
		t.Errorf("played once, the start is not silent")
	}
}

// arpedChord is the pitches the ticks of a chord of c4, e4 and g4 hold
// through a plucked pad with the arp text given, and how many of them
// sound on the very first tick.
func arpedChord(t *testing.T, arp string) (pitches map[float64]bool,
	together int) {
	t.Helper()
	ch := `{"kind": "pluck", "role": "pad", ` + arp + goodPluck + `}`
	p := render(t, slow(`{"role": "pad", "bars": ["(c4 e4 g4):4"]}`),
		studioVoicing(ch, ""))
	pitches = map[float64]bool{}
	first := map[float64]bool{}
	for _, tick := range p.Ticks[0] {
		pitches[tick.Pitch] = true
		if tick.At == p.Ticks[0][0].At {
			first[tick.Pitch] = true
		}
	}
	return pitches, len(first)
}

// TestAnArpInTicksAndADefaultArpBreakTheChordToo
//
//	tests: arpStrikes, Render
//	behaviour: an arp of six ticks and one of a quarter beat each play all three pitches, one on the first tick
//	added: 2026-11-14
//
// The chord is the three pitches of a chord.
func TestAnArpInTicksAndADefaultArpBreakTheChordToo(t *testing.T) {
	for _, arp := range []string{`"arp": 6, `, `"arp": "1/4", `} {
		pitches, together := arpedChord(t, arp)
		if len(pitches) != 3 || together != 1 {
			t.Errorf("%s: the arp played %d pitches, %d on its first tick",
				arp, len(pitches), together)
		}
	}
}

// TestAChordWithNoArpStartsAllItsNotesTogether
//
//	tests: arpStrikes, Render
//	behaviour: the same chord on a pad with no arp sounds all three on its first tick, where an arp sounds one
//	anti-test of: TestAnArpInTicksAndADefaultArpBreakTheChordToo
//	added: 2026-12-10
//
// An arped chord sounds one pitch on that tick.
func TestAChordWithNoArpStartsAllItsNotesTogether(t *testing.T) {
	pitches, together := arpedChord(t, "")
	if len(pitches) != 3 || together != 3 {
		t.Errorf("with no arp: %d pitches, %d on the first tick, want 3 "+
			"and 3", len(pitches), together)
	}
}

// TestTheInstrumentSheetDrawsEveryInstrumentOfAStudioVoicing
//
//	tests: InstrumentSheet, drawPanel
//	behaviour: the glass bells and iron works sheet is five panels by two, the first inked and the empty fifth not
//	added: 2026-11-14
func TestTheInstrumentSheetDrawsEveryInstrumentOfAStudioVoicing(
	t *testing.T) {
	img, err := InstrumentSheet([]string{"@glass-bells", "@iron-works"})
	if err != nil {
		t.Fatal(err)
	}
	// iron-works has five playing channels, so the sheet is five wide
	// and two rows tall.
	wantWide := 2*sheetMargin + 5*(sheetPanelWide+sheetGap)
	wantTall := sheetTitle + sheetMargin +
		2*(sheetPanelTall+sheetLabel+sheetGap)
	if b := img.Bounds(); b.Dx() != wantWide || b.Dy() != wantTall {
		t.Errorf("the sheet is %v, want %d by %d", b, wantWide, wantTall)
	}
	// the first panel has something drawn in it brighter than its
	// ground, and the empty fifth place of the first row has nothing.
	bright := func(column, row int) int {
		x := sheetMargin + column*(sheetPanelWide+sheetGap)
		y := sheetTitle + row*(sheetPanelTall+sheetLabel+sheetGap) +
			sheetLabel
		count := 0
		for dy := range sheetPanelTall {
			for dx := range sheetPanelWide {
				if img.RGBAAt(x+dx, y+dy).R > 0x80 {
					count++
				}
			}
		}
		return count
	}
	if bright(0, 0) == 0 || bright(4, 0) != 0 {
		t.Errorf("panels: first %d, empty %d", bright(0, 0), bright(4, 0))
	}
}

// TestTheInstrumentSheetRefusesWhatItCannotDraw
//
//	tests: InstrumentSheet, panels
//	behaviour: a game boy voicing, no voicings, an unknown name and a score are each refused naming themselves
//	anti-test of: TestTheInstrumentSheetDrawsEveryInstrumentOfAStudioVoicing
//	added: 2026-12-10
func TestTheInstrumentSheetRefusesWhatItCannotDraw(t *testing.T) {
	_, err := InstrumentSheet([]string{"@dmg-pad"})
	wantErr(t, err, "@dmg-pad is on the gameboy machine")
	_, err = InstrumentSheet(nil)
	wantErr(t, err, "no studio voicings to draw")
	_, err = InstrumentSheet([]string{"@nope"})
	wantErr(t, err, `no built-in "@nope"`)
	_, err = InstrumentSheet([]string{"@crypt"})
	wantErr(t, err, "@crypt:")
}
