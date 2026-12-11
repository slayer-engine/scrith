package cheeptune

import "testing"

func voicing(channels string, drop string) []byte {
	return []byte(`{"name": "v", "machine": "gameboy", "channels": [` +
		channels + `], "drop": [` + drop + `]}`)
}

const lead = `{"kind": "pulse", "role": "lead", "duty": 0.5}`

// TestAGoodGameBoyVoicingIsAccepted
//
//	tests: ParseVoicing
//	behaviour: a lead pulse at the hardware's duty 0.125 and an echo of it, with delay and gain, parse
//	added: 2026-12-10
func TestAGoodGameBoyVoicingIsAccepted(t *testing.T) {
	_, err := ParseVoicing(voicing(
		`{"kind": "pulse", "role": "lead", "duty": 0.125},
		{"kind": "pulse", "echo": "lead", "delay": "1", "gain": 0.5,
		"duty": 0.5}`, ""))
	if err != nil {
		t.Errorf("a good voicing was refused: %v", err)
	}
}

// TestAGameBoyVoicingThatBreaksTheHardwareIsRefusedByName
//
//	tests: ParseVoicing
//	behaviour: a third pulse, a duty the hardware lacks, a vibrato on noise and a table named sine are refused
//	anti-test of: TestAGoodGameBoyVoicingIsAccepted
//	added: 2026-11-14
//
// Also refused by name: an echo without delay and gain, and a channel that
// plays and echoes. A duty on a wave is left to gaps_test's near-miss table.
func TestAGameBoyVoicingThatBreaksTheHardwareIsRefusedByName(t *testing.T) {
	cases := []struct {
		what     string
		channels string
		want     []string
	}{
		{"a third pulse", lead + `,
			{"kind": "pulse", "role": "bass", "duty": 0.5},
			{"kind": "pulse", "role": "pad", "duty": 0.5}`,
			[]string{"channel 3 (pulse): the gameboy has 2 pulse channels"}},
		{"a duty the hardware lacks",
			`{"kind": "pulse", "role": "lead", "duty": 0.3}`,
			[]string{"duty 0.3; the hardware has 0.125, 0.25, 0.5, 0.75"}},
		{"a vibrato on noise", `{"kind": "noise", "role": "perc",
			"hits": {"k": {"shift": 1, "divisor": 1, "decay": 0.1}},
			"vibrato": {"rate": 5, "depth": 10}}`,
			[]string{"envelope, vibrato, arp and detune are for pitched"}},
		{"an echo with no delay or gain", lead + `,
			{"kind": "pulse", "echo": "lead", "duty": 0.5}`,
			[]string{"an echo needs a delay", "an echo needs a gain"}},
		{"a channel that plays and echoes",
			`{"kind": "pulse", "role": "lead", "echo": "lead",
			"delay": "1", "gain": 0.5, "duty": 0.5}`,
			[]string{"plays lead and echoes lead; a channel does one"}},
		{"a wave table that is not a name",
			`{"kind": "wave", "role": "bass", "table": "sine"}`,
			[]string{`table "sine" is not triangle, saw, square`}},
	}
	for _, c := range cases {
		_, err := ParseVoicing(voicing(c.channels, ""))
		if err == nil {
			t.Errorf("%s was accepted", c.what)
			continue
		}
		wantErr(t, err, c.want...)
	}
}

// TestAWaveTableIsANameOrThirtyTwoHexDigits
//
//	tests: ParseVoicing
//	behaviour: a wave table of thirty-two hex digits is read, its sixteenth step being 15
//	added: 2026-11-14
func TestAWaveTableIsANameOrThirtyTwoHexDigits(t *testing.T) {
	v, err := ParseVoicing(voicing(`{"kind": "wave", "role": "bass",
		"table": "0123456789abcdeffedcba9876543210"}`, ""))
	if err != nil {
		t.Fatal(err)
	}
	if got := v.Channels[0].table[15]; got != 15 {
		t.Errorf("step 16 is %d, want 15", got)
	}
}

// TestAnArpIsTicksOrBeats
//
//	tests: ParseVoicing, arp.UnmarshalJSON
//	behaviour: an arp of "1/8" is an eighth of a beat and an arp of 2 is two ticks
//	added: 2026-11-14
func TestAnArpIsTicksOrBeats(t *testing.T) {
	v, err := ParseVoicing(voicing(`{"kind": "pulse", "role": "pad",
		"duty": 0.5, "arp": "1/8"}, {"kind": "pulse", "role": "lead",
		"duty": 0.5, "arp": 2}`, ""))
	if err != nil {
		t.Fatal(err)
	}
	if a := v.Channels[0].Arp; a.beats != (frac{1, 8}) {
		t.Errorf("arp \"1/8\" read as %s", a)
	}
	if a := v.Channels[1].Arp; a.ticks != 2 {
		t.Errorf("arp 2 read as %s", a)
	}
}

// TestAnArpOfTrueInAVoicingIsRefused
//
//	tests: ParseVoicing, arp.UnmarshalJSON
//	behaviour: an arp of true in a channel is refused, saying it is ticks or beats
//	anti-test of: TestAnArpIsTicksOrBeats
//	added: 2026-12-10
func TestAnArpOfTrueInAVoicingIsRefused(t *testing.T) {
	_, err := ParseVoicing(voicing(`{"kind": "pulse", "role": "pad",
		"duty": 0.5, "arp": true}`, ""))
	wantErr(t, err, "arp is ticks (3) or beats")
}

// TestAWaveTableOfThirtyOneHexDigitsIsRefused
//
//	tests: ParseVoicing
//	behaviour: a wave table one hex digit short of thirty-two is refused
//	anti-test of: TestAWaveTableIsANameOrThirtyTwoHexDigits
//	added: 2026-12-10
func TestAWaveTableOfThirtyOneHexDigitsIsRefused(t *testing.T) {
	_, err := ParseVoicing(voicing(`{"kind": "wave", "role": "bass",
		"table": "0123456789abcdeffedcba987654321"}`, ""))
	if err == nil {
		t.Error("a table of thirty-one digits was accepted")
	}
}

// the pair, not either document alone.

func bind(t *testing.T, sc, vc []byte) error {
	t.Helper()
	s, err := ParseScore(sc)
	if err != nil {
		t.Fatal(err)
	}
	v, err := ParseVoicing(vc)
	if err != nil {
		t.Fatal(err)
	}
	_, err = bindVoicing(s, v)
	return err
}

// TestARoleNobodyPlaysMustBeDropped
//
//	tests: bindVoicing
//	behaviour: a pad no channel plays is refused until the voicing drops it, then the pair binds
//	added: 2026-11-14
func TestARoleNobodyPlaysMustBeDropped(t *testing.T) {
	sc := score(4, false, `{"role": "lead", "bars": ["c4:4"]},
		{"role": "pad", "bars": ["(c4 e4):4"]}`)
	unbound := bind(t, sc, voicing(lead, ""))
	wantErr(t, unbound,
		"pad: no channel plays it and it is not dropped")
	if err := bind(t, sc, voicing(lead, `"pad"`)); err != nil {
		t.Errorf("pad dropped, still refused: %v", err)
	}
}

// TestAPitchGoesToAPitchedChannelAndAHitToAPercussiveOne
//
//	tests: bindVoicing
//	behaviour: a note on a pulse lead and a known hit on a noise channel bind
//	added: 2026-12-10
func TestAPitchGoesToAPitchedChannelAndAHitToAPercussiveOne(t *testing.T) {
	noise := `{"kind": "noise", "role": "perc",
		"hits": {"k": {"shift": 1, "divisor": 1, "decay": 0.1}}}`
	if err := bind(t, score(4, false, `{"role": "lead", "bars": ["c4:4"]}`),
		voicing(lead, "")); err != nil {
		t.Errorf("a note on a pulse lead: %v", err)
	}
	if err := bind(t, score(4, false, `{"role": "perc", "bars": ["k:4"]}`),
		voicing(noise, "")); err != nil {
		t.Errorf("a hit on a noise channel: %v", err)
	}
}

// TestPitchesAndHitsGoWhereTheyCanSound
//
//	tests: bindVoicing
//	behaviour: a note on a noise channel, a hit on a pitched one and a hit it lacks are each refused by name
//	anti-test of: TestAPitchGoesToAPitchedChannelAndAHitToAPercussiveOne
//	added: 2026-11-14
func TestPitchesAndHitsGoWhereTheyCanSound(t *testing.T) {
	noise := `{"kind": "noise", "role": "perc",
		"hits": {"k": {"shift": 1, "divisor": 1, "decay": 0.1}}}`
	noteBound := bind(t,
		score(4, false, `{"role": "perc", "bars": ["c4:4"]}`),
		voicing(noise, ""))
	wantErr(t, noteBound,
		"a note on the noise channel")
	pitchedBound := bind(t,
		score(4, false, `{"role": "lead", "bars": ["k:4"]}`),
		voicing(lead, ""))
	wantErr(t, pitchedBound,
		`hit "k" on a pitched channel`)
	unknownBound := bind(t,
		score(4, false, `{"role": "perc", "bars": ["s:4"]}`),
		voicing(noise, ""))
	wantErr(t, unknownBound,
		`hit "s" is not one of k`)
}

// TestANoteOutsideTheRegisterIsRefused
//
//	tests: bindVoicing
//	behaviour: b1 on a pulse channel is refused, naming the range c2 to c8
//	anti-test of: TestPitchesAndHitsGoWhereTheyCanSound
//	added: 2026-11-14
func TestANoteOutsideTheRegisterIsRefused(t *testing.T) {
	outside := bind(t,
		score(4, false, `{"role": "lead", "bars": ["b1:4"]}`),
		voicing(lead, ""))
	wantErr(t, outside,
		"b1 is outside the pulse range c2 to c8")
}

// TestAnEchoOfADroppedRoleIsRefused
//
//	tests: bindVoicing
//	behaviour: an echo of the pad, which the voicing drops, is refused, naming it
//	anti-test of: TestARoleNobodyPlaysMustBeDropped
//	added: 2026-11-14
func TestAnEchoOfADroppedRoleIsRefused(t *testing.T) {
	echoed := bind(t,
		score(4, false, `{"role": "lead", "bars": ["c4:4"]},
			{"role": "pad", "bars": ["c4:4"]}`),
		voicing(lead+`, {"kind": "pulse", "echo": "pad", "delay": "1",
			"gain": 0.5, "duty": 0.5}`, `"pad"`))
	wantErr(t, echoed,
		"echoes pad, which is dropped")
}
