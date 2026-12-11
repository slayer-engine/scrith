//go:build draw

package cheeptune

import (
	"bytes"
	"testing"
)

// noisy is a Game Boy noise channel with a low hit and a high one.
const noisy = `{"kind": "noise", "role": "perc", "hits": {
	"k": {"shift": 7, "divisor": 3, "decay": 0.2},
	"h": {"shift": 1, "divisor": 0, "decay": 0.2}}}`

// stackBands is how strong the first twentieth of a second from the
// sixtieth is in the kick's band, from 30 to 120 Hz, and in the hat's,
// from 9 to 15 kHz, for a bar through the studio kit.
func stackBands(t *testing.T, bar string) (low, high float64) {
	t.Helper()
	p := render(t, perc(bar), studioVoicing(kit, ""))
	s := newSpectrum(seconds(p, 0.06, 0.1), p.Rate)
	return power(s, 30, 120), power(s, 9000, 15000)
}

// TestTheStudioSoundsEveryHitOfAStack
//
//	tests: Render, studioChannel.render
//	behaviour: a kick and a hat struck together have the kick as strong as the kick alone, within a decibel
//	added: 2026-11-14
func TestTheStudioSoundsEveryHitOfAStack(t *testing.T) {
	low, _ := stackBands(t, "(k h) -:3")
	kick, _ := stackBands(t, "k -:3")
	if low < kick-1 {
		t.Errorf("the stack's kick is %.1f dB and alone it is %.1f", low,
			kick)
	}
}

// TestAKickAloneHasNoHatOverIt
//
//	tests: Render, studioChannel.render
//	behaviour: a kick alone is twenty decibels quieter in the hat's band than a kick and a hat together
//	anti-test of: TestTheStudioSoundsEveryHitOfAStack
//	added: 2026-12-10
func TestAKickAloneHasNoHatOverIt(t *testing.T) {
	_, high := stackBands(t, "(k h) -:3")
	_, hat := stackBands(t, "k -:3")
	if high < hat+20 {
		t.Errorf("the stack's top is %.1f dB and the kick's alone %.1f",
			high, hat)
	}
}

// TestTheGameBoyPlaysTheFirstHitWrittenInAStack
//
//	tests: Render, bindVoicing
//	behaviour: on the Game Boy the stacks (k h) and (h k) play byte for byte as k and as h, the first hit written
//	anti-test of: TestTheStudioSoundsEveryHitOfAStack
//	added: 2026-11-14
func TestTheGameBoyPlaysTheFirstHitWrittenInAStack(t *testing.T) {
	v := voicing(noisy, "")
	stack := render(t, perc("(k h) -:3"), v)
	first := render(t, perc("k -:3"), v)
	if !bytes.Equal(pcmBytes(stack.Left), pcmBytes(first.Left)) {
		t.Errorf("(k h) on the Game Boy is not k")
	}
	other := render(t, perc("(h k) -:3"), v)
	second := render(t, perc("h -:3"), v)
	if !bytes.Equal(pcmBytes(other.Left), pcmBytes(second.Left)) {
		t.Errorf("(h k) on the Game Boy is not h")
	}
}

// TestTheNoiseChannelsTwoHitsAreDifferentSounds
//
//	tests: Render
//	behaviour: the noise channel's k and h render as different bytes, so the stack check tells them apart
//	anti-test of: TestTheGameBoyPlaysTheFirstHitWrittenInAStack
//	added: 2026-12-10
//
// The stack comparison can tell which hit was played.
func TestTheNoiseChannelsTwoHitsAreDifferentSounds(t *testing.T) {
	v := voicing(noisy, "")
	first := render(t, perc("k -:3"), v)
	second := render(t, perc("h -:3"), v)
	if bytes.Equal(pcmBytes(first.Left), pcmBytes(second.Left)) {
		t.Errorf("k and h are the same sound")
	}
}

// TestAHitTheNoiseChannelLacksIsRefusedInAStack
//
//	tests: bindVoicing
//	behaviour: a stack with a hit the noise channel lacks, t, is refused naming the hits it has
//	anti-test of: TestTheGameBoyPlaysTheFirstHitWrittenInAStack
//	added: 2026-12-10
//
// The refusal names the hits the channel has, though t is not the one played.
func TestAHitTheNoiseChannelLacksIsRefusedInAStack(t *testing.T) {
	s, err := ParseScore(perc("(k t) -:3"))
	if err != nil {
		t.Fatal(err)
	}
	gb, err := ParseVoicing(voicing(noisy, ""))
	if err != nil {
		t.Fatal(err)
	}
	_, err = bindVoicing(s, gb)
	wantErr(t, err, `hit "t" is not one of h, k`)
}
