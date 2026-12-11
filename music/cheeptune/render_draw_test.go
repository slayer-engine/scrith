//go:build draw

package cheeptune

import (
	"encoding/json"
	"math"
	"testing"
	"time"
)

func render(t *testing.T, sc, vc []byte) *Piece {
	t.Helper()
	s, err := ParseScore(sc)
	if err != nil {
		t.Fatal(err)
	}
	v, err := ParseVoicing(vc)
	if err != nil {
		t.Fatal(err)
	}
	p, err := Render(s, v)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// frequency counts upward zero crossings in a stretch of samples.
func frequency(x []float32, rate int) float64 {
	first, last, n := -1, -1, 0
	for i := 1; i < len(x); i++ {
		if x[i-1] < 0 && x[i] >= 0 {
			if first < 0 {
				first = i
			} else {
				n++
			}
			last = i
		}
	}
	return float64(n) / (float64(last-first) / float64(rate))
}

func rms(x []float32) float64 {
	var s float64
	for _, v := range x {
		s += float64(v) * float64(v)
	}
	return math.Sqrt(s / float64(len(x)))
}

func seconds(p *Piece, a, b float64) []float32 {
	return p.Left[int(a*float64(p.Rate)):int(b*float64(p.Rate))]
}

// TestPitchIsWhereTheRegisterPutsIt
//
//	tests: Render, quantise
//	behaviour: a4 on the pulse register plays at 131072 over 298 Hz and a3 on the wave register at 65536 over 298
//	added: 2026-11-14
func TestPitchIsWhereTheRegisterPutsIt(t *testing.T) {
	// a4 is 440 Hz on paper. the pulse register holds 2048 less 131072
	// over 440, rounded: 1750, and that plays 131072 / 298.
	p := render(t,
		score(4, false, `{"role": "lead", "bars": ["a4:4"]}`),
		voicing(lead, ""))
	want := 131072.0 / 298
	if got := frequency(seconds(p, 0.2, 1.8), p.Rate); math.Abs(got-want) > 0.05 {
		t.Errorf("a4 on the pulse plays %.2f Hz, want %.2f", got, want)
	}
	// the wave register counts a whole 32-step cycle, so its top is
	// half the pulse's: a3 is 65536 / (2048 - 1750).
	p = render(t,
		score(4, false, `{"role": "bass", "bars": ["a3:4"]}`),
		voicing(`{"kind": "wave", "role": "bass", "table": "triangle"}`,
			""))
	want = 65536.0 / 298
	if got := frequency(seconds(p, 0.2, 1.8), p.Rate); math.Abs(got-want) > 0.05 {
		t.Errorf("a3 on the wave plays %.2f Hz, want %.2f", got, want)
	}
}

// TestANoteBeyondTheRegistersTopIsRefusedNotPlayed
//
//	tests: Render, gameboy.fits
//	behaviour: a note a semitone above the pulse register's top, c#8, is refused naming the range, not played
//	anti-test of: TestPitchIsWhereTheRegisterPutsIt
//	added: 2026-12-10
//
// It is not played at a made-up pitch.
func TestANoteBeyondTheRegistersTopIsRefusedNotPlayed(t *testing.T) {
	s, err := ParseScore(score(4, false,
		`{"role": "lead", "bars": ["c#8:4"]}`))
	if err != nil {
		t.Fatal(err)
	}
	v, err := ParseVoicing(voicing(lead, ""))
	if err != nil {
		t.Fatal(err)
	}
	_, err = Render(s, v)
	wantErr(t, err, "c#8 is outside the pulse range c2 to c8")
}

// echoed is a lead on the left and its echo on the right half a beat
// late at the gain given, one short note, at 120 a minute.
func echoed(t *testing.T, gain string) *Piece {
	t.Helper()
	return render(t,
		score(4, false, `{"role": "lead", "bars": ["c5:1/4 -:15/4"]}`),
		voicing(`{"kind": "pulse", "role": "lead", "duty": 0.5,
			"pan": "left"},
			{"kind": "pulse", "echo": "lead", "delay": "1/2",
			"gain": `+gain+`, "duty": 0.5, "pan": "right"}`, ""))
}

// onset is the second a channel's samples first pass a twentieth of full
// scale.
func onset(p *Piece, x []float32) float64 {
	for i, v := range x {
		if math.Abs(float64(v)) > 0.05 {
			return float64(i) / float64(p.Rate)
		}
	}
	return -1
}

// echoLoudness is how loud a piece's echo is against its lead.
func echoLoudness(p *Piece) float64 {
	l, r := onset(p, p.Left), onset(p, p.Right)
	lead := rms(p.Left[int(l*44100)+500 : int(l*44100)+4000])
	echo := rms(p.Right[int(r*44100)+500 : int(r*44100)+4000])
	return echo / lead
}

// TestAnEchoIsLaterQuieterAndWhereItIsPanned
//
//	tests: Render, bindVoicing
//	behaviour: an echo at half gain starts a quarter second after its lead, on the right, at 8/15 of its level
//	added: 2026-11-14
func TestAnEchoIsLaterQuieterAndWhereItIsPanned(t *testing.T) {
	// the lead left, its echo right, half a beat late at half the
	// volume. at 120 a beat is half a second.
	p := echoed(t, "0.5")
	l, r := onset(p, p.Left), onset(p, p.Right)
	tick := 1 / tickRate
	if math.Abs(l) > tick {
		t.Errorf("the lead starts at %.4f s, want within a tick of 0", l)
	}
	if math.Abs(r-0.25) > tick {
		t.Errorf("the echo starts at %.4f s, want within a tick of 0.25",
			r)
	}
	// half of fifteen is seven and a half, which the four-bit volume
	// rounds to eight.
	if got := echoLoudness(p); math.Abs(got-8.0/15) > 0.03 {
		t.Errorf("echo is %.3f of the lead, want 8/15", got)
	}
}

// TestAnEchoAtFullGainIsAsLoudAsItsSource
//
//	tests: Render, bindVoicing
//	behaviour: an echo at a gain of one is as loud as its lead, not the eight fifteenths of a half gain
//	anti-test of: TestAnEchoIsLaterQuieterAndWhereItIsPanned
//	added: 2026-12-10
func TestAnEchoAtFullGainIsAsLoudAsItsSource(t *testing.T) {
	if got := echoLoudness(echoed(t, "1")); math.Abs(got-1) > 0.03 {
		t.Errorf("an echo at full gain is %.3f of the lead, want 1", got)
	}
}

// loopedTail is the piece of one note in the last bar, ringing for a
// second past it, played once or looped as asked.
func loopedTail(t *testing.T, loop bool) *Piece {
	t.Helper()
	parts := `{"role": "lead", "bars": ["-:4", "c5:4"]}`
	vc := voicing(`{"kind": "pulse", "role": "lead", "duty": 0.5,
		"envelope": {"attack": 0, "decay": 0, "sustain": 1,
		"release": 1}}`, "")
	return render(t, score(4, loop, parts), vc)
}

// TestALoopCarriesItsTailIntoItsStart
//
//	tests: Render, decimate
//	behaviour: a looping piece whose last note rings a second past its end has that ring at its start
//	added: 2026-11-14
//
// The render ends where the loop ends.
func TestALoopCarriesItsTailIntoItsStart(t *testing.T) {
	loop := loopedTail(t, true)
	if got := rms(seconds(loop, 0.1, 0.5)); got < 0.05 {
		t.Errorf("a loop's start does not carry the release from its "+
			"end: rms %.4f", got)
	}
	if once := loopedTail(t, false); once.Duration() <= loop.Duration() {
		t.Errorf("the piece that does not loop (%v) should outlast the "+
			"loop (%v) by its release", once.Duration(), loop.Duration())
	}
}

// TestAPieceThatPlaysOnceIsSilentAtItsStart
//
//	tests: Render, decimate
//	behaviour: the same piece not looped is silent where the loop carries the ring of its last note
//	anti-test of: TestALoopCarriesItsTailIntoItsStart
//	added: 2026-12-10
func TestAPieceThatPlaysOnceIsSilentAtItsStart(t *testing.T) {
	once := loopedTail(t, false)
	if got := rms(seconds(once, 0.1, 0.5)); got > 0.001 {
		t.Errorf("a piece that does not loop is not silent at its start: "+
			"rms %.4f", got)
	}
}

// mixOf is the error from rendering three channels of the duty, table
// and volume text given, on notes that put their brief highs together.
func mixOf(t *testing.T, duty, table, volume string) error {
	t.Helper()
	s, err := ParseScore(score(4, false,
		`{"role": "lead", "bars": ["c2:4"]},
		 {"role": "pad", "bars": ["c2:4"]},
		 {"role": "bass", "bars": ["c1:4"]}`))
	if err != nil {
		t.Fatal(err)
	}
	v, err := ParseVoicing(voicing(`
		{"kind": "pulse", "role": "lead", "duty": `+duty+volume+`},
		{"kind": "pulse", "role": "pad", "duty": `+duty+volume+`},
		{"kind": "wave", "role": "bass", "table": "`+table+`"`+volume+`}`,
		""))
	if err != nil {
		t.Fatal(err)
	}
	_, err = Render(s, v)
	return err
}

// TestAMixThatClipsIsRefused
//
//	tests: Render, settle
//	behaviour: narrow pulses in phase and a wave nearly all low mix past full scale and are refused as clipping
//	added: 2026-11-14
func TestAMixThatClipsIsRefused(t *testing.T) {
	// narrow pulses in phase, and a wave that is nearly all low: the
	// output filter takes the offset away and the brief highs rise past
	// full scale.
	wantErr(t, mixOf(t, "0.125", "f0000000000000000000000000000000", ""),
		"clips")
}

// TestTheSameMixWithEachChannelLoweredIsRendered
//
//	tests: Render, settle
//	behaviour: the clipping mix with each channel's volume at two fifths mixes under full scale and renders
//	anti-test of: TestAMixThatClipsIsRefused
//	added: 2026-12-10
func TestTheSameMixWithEachChannelLoweredIsRendered(t *testing.T) {
	err := mixOf(t, "0.125", "f0000000000000000000000000000000",
		`, "volume": 0.4`)
	if err != nil {
		t.Errorf("a mix under full scale: %v", err)
	}
}

// TestTheSameScoreThroughTwoVoicingsIsTheSameTune
//
//	tests: Render
//	behaviour: dusk through the two dmg voicings lasts its bars, with the same pitch on each lead tick both sound
//	added: 2026-11-14
func TestTheSameScoreThroughTwoVoicingsIsTheSameTune(t *testing.T) {
	s, err := ReadScore("@dusk")
	if err != nil {
		t.Fatal(err)
	}
	var leads [][]Tick
	for _, path := range []string{"@dmg-echo",
		"@dmg-pad"} {
		v, err := ReadVoicing(path)
		if err != nil {
			t.Fatal(err)
		}
		p, err := Render(s, v)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		// a loop is exactly its bars: eight of four at 92.
		want := 8 * 4 * 60 / 92.0
		if d := p.Duration().Seconds() - want; math.Abs(d) > 0.001 {
			t.Errorf("%s lasts %v s, want %v", path,
				p.Duration().Seconds(), want)
		}
		for i, l := range p.Labels {
			if l == "lead" {
				leads = append(leads, p.Ticks[i])
			}
		}
	}
	// the lead is voiced differently in each, and plays the same notes at
	// the same moments in both: which pitch sounds on every tick is the
	// score's, and nothing a voicing does can move it.
	a, b := leads[0], leads[1]
	if len(a) != len(b) {
		t.Fatalf("lead ticks %d and %d", len(a), len(b))
	}
	for i := range a {
		if (a[i].Vol > 0) != (b[i].Vol > 0) {
			continue // the envelopes differ, and so do the tails
		}
		if a[i].Vol > 0 && math.Round(a[i].Pitch) != math.Round(b[i].Pitch) {
			t.Fatalf("tick %d at %.3f s: %s in one voicing, %s in the "+
				"other", i, a[i].At, noteName(int(math.Round(a[i].Pitch))),
				noteName(int(math.Round(b[i].Pitch))))
		}
	}
}

// TestTwoDifferentScoresAreNotTheSameTune
//
//	tests: Render
//	behaviour: a lead of c4 and a lead of d4 through one voicing do not sound the same pitch on their ticks
//	anti-test of: TestTheSameScoreThroughTwoVoicingsIsTheSameTune
//	added: 2026-12-10
func TestTwoDifferentScoresAreNotTheSameTune(t *testing.T) {
	tune := func(note string) float64 {
		p := render(t, score(4, false,
			`{"role": "lead", "bars": ["`+note+`:4"]}`), voicing(lead, ""))
		return math.Round(p.Ticks[0][0].Pitch)
	}
	if tune("c4") == tune("d4") {
		t.Errorf("c4 and d4 sound the same pitch on their ticks")
	}
}

// TestALoopsSeamIsNoWorseThanContinuousPlay
//
//	tests: Render, seam
//	behaviour: a loop's step from its last sample to its first is within two thousandths of a straight play's
//	added: 2026-11-14
//
// The comparison is with the same score played straight through.
func TestALoopsSeamIsNoWorseThanContinuousPlay(t *testing.T) {
	// the same score with every part's bars twice, rendered straight
	// through, is what the loop's seam would be if it were continuous.
	// the join between its two halves is the yardstick; the step from a
	// one-pass file's last sample to its first may not exceed it by more
	// than a hair. before the seam fade this was 0.086 against 0.0001.
	b, err := readDoc("@dusk")
	if err != nil {
		t.Fatal(err)
	}
	once, err := ParseScore(b)
	if err != nil {
		t.Fatal(err)
	}
	var doc Score
	if err := decodeStrict(b, &doc); err != nil {
		t.Fatal(err)
	}
	for i := range doc.Parts {
		bars := doc.Parts[i].Bars
		doc.Parts[i].Bars = append(append([]string{}, bars...), bars...)
	}
	doc.Loop = false
	j, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	twice, err := ParseScore(j)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"@dmg-echo",
		"@dmg-pad"} {
		v, err := ReadVoicing(path)
		if err != nil {
			t.Fatal(err)
		}
		p1, err := Render(once, v)
		if err != nil {
			t.Fatal(err)
		}
		p2, err := Render(twice, v)
		if err != nil {
			t.Fatal(err)
		}
		n := len(p1.Left)
		for _, ch := range []struct {
			name      string
			one, both []float32
		}{{"left", p1.Left, p2.Left}, {"right", p1.Right, p2.Right}} {
			join := math.Abs(float64(ch.both[n] - ch.both[n-1]))
			file := math.Abs(float64(ch.one[0] - ch.one[n-1]))
			if file > join+0.002 {
				t.Errorf("%s %s: the loop seam steps %.5f; played "+
					"straight through the same place steps %.5f",
					path, ch.name, file, join)
			}
		}
	}
}

// TestTheSeamFadeTakesTheStepOutOfALoopsJoin
//
//	tests: seam
//	behaviour: a signal that ends at one level and begins at another has its join step faded to nought
//	anti-test of: TestALoopsSeamIsNoWorseThanContinuousPlay
//	added: 2026-12-10
func TestTheSeamFadeTakesTheStepOutOfALoopsJoin(t *testing.T) {
	x := make([]float32, outRate)
	for i := range x {
		x[i] = 0.5
	}
	x[len(x)-1] = -0.5
	before := math.Abs(float64(x[0] - x[len(x)-1]))
	seam(x)
	if after := math.Abs(float64(x[0] - x[len(x)-1])); before < 0.9 ||
		after > 1e-9 {
		t.Errorf("the join stepped %.3f before the fade and %.5f after",
			before, after)
	}
}

// TestOnlyALoopHasALoopPeriod
//
//	tests: Piece.LoopPeriod
//	behaviour: a two-second loop has a loop period equal to its duration
//	added: 2026-11-14
func TestOnlyALoopHasALoopPeriod(t *testing.T) {
	parts := `{"role": "lead", "bars": ["c4:4"]}`
	p := render(t, score(4, true, parts), voicing(lead, ""))
	if d := p.LoopPeriod(); d != p.Duration() || d < 1999*time.Millisecond {
		t.Errorf("a two-second loop has period %v, duration %v", d,
			p.Duration())
	}
}

// TestAPieceThatPlaysOnceHasNoLoopPeriod
//
//	tests: Piece.LoopPeriod
//	behaviour: the same piece not looped has a loop period of nought
//	anti-test of: TestOnlyALoopHasALoopPeriod
//	added: 2026-12-10
func TestAPieceThatPlaysOnceHasNoLoopPeriod(t *testing.T) {
	parts := `{"role": "lead", "bars": ["c4:4"]}`
	if d := render(t, score(4, false, parts), voicing(lead, "")).
		LoopPeriod(); d != 0 {
		t.Errorf("a piece that plays once has loop period %v", d)
	}
}
