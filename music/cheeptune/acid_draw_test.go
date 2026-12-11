//go:build draw

package cheeptune

import (
	"bytes"
	"math"
	"testing"
)

// acidVoice is a four-pole saw bass whose filter takes the accent given.
func acidVoice(accent string) string {
	return `{"kind": "analog", "role": "bass", ` + held + `,
		"analog": {"oscillators": [{"shape": "saw"}],
		"filter": {"poles": 4, "cutoff": 300, "resonance": 0.5,
		"amount": 2` + accent + `, "envelope": {"attack": 0,
		"decay": 0.3, "sustain": 0, "release": 0.1}}}}`
}

// acidTop is how far the first tenth of a second of a bar through a
// channel has its top over its bottom, in decibels.
func acidTop(t *testing.T, channel, bar string) float64 {
	t.Helper()
	p := render(t, slow(`{"role": "bass", "bars": ["`+bar+`"]}`),
		studioVoicing(channel, ""))
	s := newSpectrum(seconds(p, 0.01, 0.1), p.Rate)
	return power(s, 2000, 6000) - power(s, 80, 400)
}

// TestAnAccentOpensTheFilterAndShortensItsDecay
//
//	tests: filter.opening, accent
//	behaviour: a marked note opens an accented filter further and shortens its decay, and the heard top rises
//	added: 2026-11-14
func TestAnAccentOpensTheFilterAndShortensItsDecay(t *testing.T) {
	f := &filter{Cutoff: 500, Amount: 3, Accent: 1.5, Snap: 0.5,
		Envelope: &envelope{Decay: 0.2}}
	_, plain := f.opening(strike{loud: 1, gate: 1})
	run, loud := f.opening(strike{loud: marks["ff"], gate: 1})
	_, soft := f.opening(strike{loud: marks["pp"], gate: 1})
	if plain != 3 || math.Abs(loud-4.5) > 1e-9 || soft != 1.5 {
		t.Errorf("amounts: plain %v, ff %v, pp %v", plain, loud, soft)
	}
	if got := run.envelope.Decay; math.Abs(got-0.1) > 1e-9 {
		t.Errorf("an ff note's decay is %v, want half of 0.2", got)
	}
	if accent(0) != 0 || accent(1) != 0 || accent(0.001) != -1 {
		t.Errorf("accents: %v %v %v", accent(0), accent(1), accent(0.001))
	}
	if f.Envelope.Decay != 0.2 {
		t.Errorf("the accent changed the voicing's own envelope")
	}
	// heard: the same note marked ff has more top in its first tenth
	// of a second than its gain alone gives.
	with := acidVoice(`, "accent": 2`)
	gain := acidTop(t, with, "a2:4@ff") - acidTop(t, with, "a2:4")
	if gain < 6 {
		t.Errorf("an accent brightens the note by %.1f dB", gain)
	}
}

// TestAMarkWithNoAccentSetIsGainAndNothingElse
//
//	tests: filter.opening, accent
//	behaviour: with no accent set a mark is gain only, and the balance of top to bottom does not move
//	anti-test of: TestAnAccentOpensTheFilterAndShortensItsDecay
//	added: 2026-12-10
func TestAMarkWithNoAccentSetIsGainAndNothingElse(t *testing.T) {
	without := acidVoice("")
	gain := acidTop(t, without, "a2:4@ff") - acidTop(t, without, "a2:4")
	if math.Abs(gain) > 1 {
		t.Errorf("with no accent a mark moved the top by %.1f dB", gain)
	}
}

// sliding is a bass of one plain saw whose level falls to a fifth while
// a note is held, so a note that restarts is heard to.
const sliding = `{"kind": "analog", "role": "bass",
	"envelope": {"attack": 0.002, "decay": 0.3, "sustain": 0.2,
	"release": 0.05}, "analog": {"oscillators": [{"shape": "triangle"}]}}`

// slidBass plays a bar of the bass part through the sliding channel.
func slidBass(t *testing.T, bar string) *Piece {
	t.Helper()
	return render(t, slow(`{"role": "bass", "bars": ["`+bar+`"]}`),
		studioVoicing(sliding, ""))
}

// heardPitch is the frequency of a piece between two moments.
func heardPitch(p *Piece, from, to float64) float64 {
	return frequency(seconds(p, from, to), p.Rate)
}

// TestASlideGlidesToTheNextNoteWithoutStartingItAgain
//
//	tests: strike.slideAt, Render
//	behaviour: a slid note glides to the next pitch over sixty milliseconds and the next note does not attack again
//	added: 2026-11-14
func TestASlideGlidesToTheNextNoteWithoutStartingItAgain(t *testing.T) {
	slid := slidBass(t, "a2:1> a3:1 -:2")
	if got := heardPitch(slid, 0.5, 0.9); math.Abs(got-110) > 1 {
		t.Errorf("before the slide the note is %.1f Hz", got)
	}
	// thirty milliseconds into a sixty millisecond glide it is between.
	if got := heardPitch(slid, 1.02, 1.04); got < 125 || got > 200 {
		t.Errorf("half way through the glide the note is %.1f Hz", got)
	}
	if got := heardPitch(slid, 1.3, 1.9); math.Abs(got-220) > 1 {
		t.Errorf("after the slide the note is %.1f Hz", got)
	}
	// it did not start again: it is as quiet after as before.
	before, after := rms(seconds(slid, 0.8, 0.95)), rms(seconds(slid, 1.1, 1.2))
	if after > before*1.2 {
		t.Errorf("the slid note started again: %.4f then %.4f", before,
			after)
	}
}

// TestWithoutASlideTheNextNoteStartsAgainAtOnce
//
//	tests: strike.slideAt, Render
//	behaviour: the same two notes with no slide start the second at its own pitch at once and loud
//	anti-test of: TestASlideGlidesToTheNextNoteWithoutStartingItAgain
//	added: 2026-12-10
func TestWithoutASlideTheNextNoteStartsAgainAtOnce(t *testing.T) {
	struck := slidBass(t, "a2:1 a3:1 -:2")
	if got := heardPitch(struck, 1.02, 1.06); math.Abs(got-220) > 8 {
		t.Errorf("with no slide the second note begins at %.1f Hz", got)
	}
	if rms(seconds(struck, 1.02, 1.1)) < 2*rms(seconds(struck, 0.8, 0.95)) {
		t.Errorf("with no slide the second note did not start again")
	}
}

// glideAfterOneBeat is the frequency of a slid bass two tenths of a
// second after its slide begins, through a channel.
func glideAfterOneBeat(t *testing.T, channel string) float64 {
	t.Helper()
	p := render(t, slow(`{"role": "bass", "bars": ["a2:1> a3:3"]}`),
		studioVoicing(channel, ""))
	return frequency(seconds(p, 1.18, 1.22), p.Rate)
}

// glideTriangle is a held triangle bass with the glide text given.
func glideTriangle(glide string) string {
	return `{"kind": "analog", "role": "bass", ` + glide + held +
		`, "analog": {"oscillators": [{"shape": "triangle"}]}}`
}

// TestAChannelsGlideIsHowLongItsSlidesTake
//
//	tests: strike.slideAt, Render
//	behaviour: a channel with a glide of four tenths of a second is still between notes two tenths in
//	added: 2026-11-14
func TestAChannelsGlideIsHowLongItsSlidesTake(t *testing.T) {
	long := glideTriangle(`"glide": 0.4, `)
	if got := glideAfterOneBeat(t, long); got < 140 || got > 175 {
		t.Errorf("half way through a long glide the note is %.1f Hz", got)
	}
}

// TestAChannelWithNoGlideSlidesInSixtyMilliseconds
//
//	tests: strike.slideAt, Render
//	behaviour: a channel with no glide has arrived at the next note long before two tenths of a second
//	anti-test of: TestAChannelsGlideIsHowLongItsSlidesTake
//	added: 2026-12-10
func TestAChannelWithNoGlideSlidesInSixtyMilliseconds(t *testing.T) {
	short := glideTriangle("")
	if got := glideAfterOneBeat(t, short); math.Abs(got-220) > 8 {
		t.Errorf("long after a short glide the note is %.1f Hz", got)
	}
}

// TestWhatCannotSlidePlaysASlidNoteAsANewOne
//
//	tests: Render
//	behaviour: the Game Boy and a plucked string play a slid note byte for byte as a new one
//	anti-test of: TestASlideGlidesToTheNextNoteWithoutStartingItAgain
//	added: 2026-11-14
func TestWhatCannotSlidePlaysASlidNoteAsANewOne(t *testing.T) {
	plain, slid := "a2:2 a3:2", "a2:2> a3:2"
	// the Game Boy: byte for byte the same.
	bass := `{"kind": "wave", "role": "bass", "table": "triangle"}`
	a := render(t, slow(`{"role": "bass", "bars": ["`+plain+`"]}`),
		voicing(bass, ""))
	b := render(t, slow(`{"role": "bass", "bars": ["`+slid+`"]}`),
		voicing(bass, ""))
	if !bytes.Equal(pcmBytes(a.Left), pcmBytes(b.Left)) {
		t.Errorf("a slide changed what the Game Boy played")
	}
	// a plucked string: the same.
	pluck := studioChannelOf("pluck", "bass", goodPluck)
	a = render(t, slow(`{"role": "bass", "bars": ["`+plain+`"]}`),
		studioVoicing(pluck, ""))
	b = render(t, slow(`{"role": "bass", "bars": ["`+slid+`"]}`),
		studioVoicing(pluck, ""))
	if !bytes.Equal(pcmBytes(a.Left), pcmBytes(b.Left)) {
		t.Errorf("a slide changed what a plucked string played")
	}
}

// TestASlideChangesWhatAnAnalogChannelPlays
//
//	tests: strike.slideAt, Render
//	behaviour: on a channel that slides, a slid note changes the sound where the Game Boy's does not
//	anti-test of: TestWhatCannotSlidePlaysASlidNoteAsANewOne
//	added: 2026-12-10
func TestASlideChangesWhatAnAnalogChannelPlays(t *testing.T) {
	a := slidBass(t, "a2:2 a3:2")
	b := slidBass(t, "a2:2> a3:2")
	if bytes.Equal(pcmBytes(a.Left), pcmBytes(b.Left)) {
		t.Errorf("a slide changed nothing on an analog channel")
	}
}

// shapedPlay is a held triangle bass through a studio voicing at master
// one with the shaping text given, playing one bar.
func shapedPlay(t *testing.T, extra string) *Piece {
	t.Helper()
	voice := `{"kind": "analog", "role": "bass", ` + held + `,
		"analog": {"oscillators": [{"shape": "triangle"}]` + extra +
		`}}`
	v := []byte(`{"name": "v", "machine": "studio", "master": 1,
		"channels": [` + voice + `]}`)
	return render(t, slow(`{"role": "bass", "bars": ["a2:4"]}`), v)
}

// shapedTop is the overtones of a shaped note from the third to the
// thirteenth against the note itself, in decibels. A soft clipper is
// smooth, so what it adds is here and not far up.
func shapedTop(p *Piece) float64 {
	s := newSpectrum(seconds(p, 1, 2), p.Rate)
	return power(s, 300, 1500) - power(s, 80, 150)
}

// TestFoldAndOverdriveDistortAndStayInsideFullScale
//
//	tests: folder, softClip.step, Render
//	behaviour: fold and overdrive each add six decibels of overtones to a triangle and stay inside full scale
//	added: 2026-11-14
func TestFoldAndOverdriveDistortAndStayInsideFullScale(t *testing.T) {
	plain := shapedPlay(t, "")
	for _, extra := range []string{`, "overdrive": 1`, `, "fold": 1`,
		`, "fold": 0.5, "overdrive": 0.5`} {
		p := shapedPlay(t, extra)
		// centred, a channel at full scale is 0.707 a side.
		if p.Peak > centre*1.02 {
			t.Errorf("%s peaks at %.3f, over a full-scale channel",
				extra, p.Peak)
		}
		if gain := shapedTop(p) - shapedTop(plain); gain < 6 {
			t.Errorf("%s adds %.1f dB of overtones to a triangle", extra,
				gain)
		}
	}
	// overdrive makes a quiet thing loud; that is what it is for.
	if over := shapedPlay(t, `, "overdrive": 1`); rms(seconds(over, 1, 2)) <
		1.2*rms(seconds(plain, 1, 2)) {
		t.Errorf("overdrive did not thicken the note")
	}
}

// TestNoughtOfFoldAndOverdriveChangesNothing
//
//	tests: folder, softClip.step, Render
//	behaviour: a fold and an overdrive of nought leave the channel byte for byte as it was
//	anti-test of: TestFoldAndOverdriveDistortAndStayInsideFullScale
//	added: 2026-12-10
func TestNoughtOfFoldAndOverdriveChangesNothing(t *testing.T) {
	a := shapedPlay(t, "")
	b := shapedPlay(t, `, "fold": 0, "overdrive": 0`)
	if !bytes.Equal(pcmBytes(a.Left), pcmBytes(b.Left)) {
		t.Errorf("nought of each changed the sound")
	}
}

// struckKit is a drum channel whose one drum is a tone of 400 Hz, struck
// as the text given says.
func struckKit(struck string) string {
	return `{"kind": "drum", "role": "perc", "drums": {
		"k": {"tone": 400, "decay": 0.5` + struck + `}}}`
}

// plateMode is how strong the plate's second mode is over the drum's own
// tone in the first fifth of a second, in decibels.
func plateMode(t *testing.T, channel string) float64 {
	t.Helper()
	p := render(t, slow(`{"role": "perc", "bars": ["k -:3"]}`),
		studioVoicing(channel, ""))
	s := newSpectrum(seconds(p, 0, 0.2), p.Rate)
	own, _ := s.near(400, 15)
	mode, _ := s.near(400*plateRatios[1], 15)
	return decibels(mode / own)
}

// TestAStruckDrumIsMetal
//
//	tests: drumEngine.sound, Render
//	behaviour: a drum struck as a plate has its second mode within fifteen decibels of its tone
//	added: 2026-11-14
func TestAStruckDrumIsMetal(t *testing.T) {
	got := plateMode(t, struckKit(`, "struck": "plate", "hardness": 0.9`))
	if got < -15 {
		t.Errorf("a struck plate's second mode is %.1f dB", got)
	}
}

// TestAPlainDrumIsATone
//
//	tests: drumEngine.sound, Render
//	behaviour: a drum not struck has nothing at the plate's second mode
//	anti-test of: TestAStruckDrumIsMetal
//	added: 2026-12-10
func TestAPlainDrumIsATone(t *testing.T) {
	if got := plateMode(t, struckKit("")); got > -40 {
		t.Errorf("a plain tone has something at the plate's mode: %.1f dB",
			got)
	}
}
