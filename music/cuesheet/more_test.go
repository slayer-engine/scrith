package cuesheet_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/music/cuesheet"
)

// TestACueAtASecondHolds
//
//	tests: Read, Sheet.At
//	behaviour: a cue at a second holds from that second, and a later cue on the same channel takes over
//	added: 2026-11-14
func TestACueAtASecondHolds(t *testing.T) {
	read := sheet(t, `cues:
  - {at_sec: 1.5, star: 2}
  - {at: "2.1", star: 3}`)
	is(t, read, "star", time.Second, 1)
	is(t, read, "star", 1500*time.Millisecond, 2)
	is(t, read, "star", bar, 3)
}

// TestTheSheetKeepsItsChannels
//
//	tests: Sheet.Channels
//	behaviour: the sheet gives back the channels it was read against
//	added: 2026-11-14
func TestTheSheetKeepsItsChannels(t *testing.T) {
	read := sheet(t, `cues: []`)
	if got := read.Channels(); len(got) != len(channels) ||
		got[0] != channels[0] {
		t.Errorf("the sheet's channels are %v", got)
	}
	is(t, read, "beam", bar, 6)
}

// TestCuesWrittenWrongAreRefused
//
//	tests: Read
//	behaviour: a moment before the music, a backwards ramp, a bad flash, follow or quiet, or no clock is refused
//	anti-test of: TestACueAtASecondHolds
//	added: 2026-11-14
//
// A malformed number is refused too, each by name.
func TestCuesWrittenWrongAreRefused(t *testing.T) {
	for _, wrong := range []struct {
		cues string
		is   error
	}{
		{`cues: [{at_sec: -1, star: 2}]`, cuesheet.ErrWhen},
		{`cues: [{at: "3.1", until: "2.1", star: 2}]`, cuesheet.ErrWhen},
		{`cues: [{at: "1.1", flash: {star: 2}, decay: 1}]`, cuesheet.ErrCue},
		{`cues: [{at: "1.1", flash: {star: 2}, pulse: "x-x-", decay: 1}]`,
			cuesheet.ErrCue},
		{`cues: [{at: "1.1", flash: {star: 2}, pulse: x, decay: 0}]`,
			cuesheet.ErrCue},
		{`cues: [{at: "1.1", flash: [star], pulse: x, decay: 1}]`,
			cuesheet.ErrCue},
		{`cues: [{at: "1.1", follow: lead}]`, cuesheet.ErrCue},
		{`cues: [{at: "1.1", quiet: star}]`, cuesheet.ErrCue},
		{`cues: [{at: "1.1", quiet: [stars]}]`, cuesheet.ErrChannel},
		{`cues: [star]`, cuesheet.ErrCue},
		{`cues: [{at: "1.1", star: bright}]`, cuesheet.ErrCue},
		{`cues: [{at: "one", star: 2}]`, cuesheet.ErrCue},
		{`cues: [{at: "1.1", fade: soon, star: 2}]`, cuesheet.ErrCue},
		{`cues: {at: 1}`, cuesheet.ErrCue},
		{`cues: [{at_sec: soon, star: 2}]`, cuesheet.ErrCue},
		{`cues: [{at: "1.1", until: "x", star: 2}]`, cuesheet.ErrCue},
		{`cues: [{at: "1.1", flash: {star: 2}, pulse: x, decay: soon}]`,
			cuesheet.ErrCue},
		{`cues: [{at: "1.1", follow: lead, up: star}]`, cuesheet.ErrCue},
	} {
		_, err := cuesheet.Read([]byte(wrong.cues), channels, clock(t))
		if !errors.Is(err, wrong.is) {
			t.Errorf("%s: %v; want %v", wrong.cues, err, wrong.is)
		}
	}
	if _, err := cuesheet.Read([]byte(`cues: []`), channels,
		nil); !errors.Is(err, cuesheet.ErrClock) {
		t.Errorf("no clock: %v; want ErrClock", err)
	}
}

// TestAStepCountsItsStrikes
//
//	tests: Read, Sheet.At
//	behaviour: a step moves its channel on at each strike and it stays there, and a quiet stops the steps
//	added: 2026-11-14
func TestAStepCountsItsStrikes(t *testing.T) {
	read := sheet(t, `cues:
  - {at: "1.1", step: {star: 0.5}, on: drums, hit: k}
  - {at: "3.1", quiet: [star]}`)
	is(t, read, "star", beat, 1.5)
	is(t, read, "star", bar+beat, 2)
	is(t, read, "star", 3*bar, 2)
}

// TestAStepWrittenWrongIsRefused
//
//	tests: Read
//	behaviour: a step of an unknown channel, by no number, or with nothing to strike it is refused
//	anti-test of: TestAStepCountsItsStrikes
//	added: 2026-11-14
func TestAStepWrittenWrongIsRefused(t *testing.T) {
	for _, wrong := range []struct {
		cues string
		is   error
	}{
		{`cues: [{at: "1.1", step: {stars: 1}, on: drums}]`,
			cuesheet.ErrChannel},
		{`cues: [{at: "1.1", step: {star: up}, on: drums}]`, cuesheet.ErrCue},
		{`cues: [{at: "1.1", step: [star], on: drums}]`, cuesheet.ErrCue},
		{`cues: [{at: "1.1", step: {star: 1}}]`, cuesheet.ErrCue},
	} {
		_, err := cuesheet.Read([]byte(wrong.cues), channels, clock(t))
		if !errors.Is(err, wrong.is) {
			t.Errorf("%s: %v; want %v", wrong.cues, err, wrong.is)
		}
	}
}

// TestAFollowBreathes
//
//	tests: Read, Sheet.At
//	behaviour: a follow with an attack and a release swells over the attack, holds, and falls over the release
//	added: 2026-11-14
func TestAFollowBreathes(t *testing.T) {
	read := sheet(t, `cues: [{at: "1.1", follow: lead, up: {beam: 16},
	  attack: 0.5, release: 1}]`)
	is(t, read, "beam", beat, 6)
	is(t, read, "beam", beat+beat/4, 11)
	is(t, read, "beam", beat+beat*3/4, 16)
	is(t, read, "beam", 2*beat+beat/2, 11)
	is(t, read, "beam", 3*beat+beat/2, 6)
}

// TestABreathWrittenWrongIsRefused
//
//	tests: Read
//	behaviour: an attack or release below nought beats, or not a number, is refused
//	anti-test of: TestAFollowBreathes
//	added: 2026-11-14
func TestABreathWrittenWrongIsRefused(t *testing.T) {
	for _, cues := range []string{
		`cues: [{at: "1.1", follow: lead, up: {beam: 9}, attack: -1}]`,
		`cues: [{at: "1.1", follow: lead, up: {beam: 9}, release: soon}]`,
	} {
		_, err := cuesheet.Read([]byte(cues), channels, clock(t))
		if !errors.Is(err, cuesheet.ErrCue) {
			t.Errorf("%s: %v; want ErrCue", cues, err)
		}
	}
}

// TestHotAndSoftSortNotesByLoudness
//
//	tests: Read, Sheet.At
//	behaviour: hot keeps only notes at least so loud and soft only quieter ones, so a flash strikes the loud kick
//	added: 2026-11-14
//
// A step counts the quiet note alone.
func TestHotAndSoftSortNotesByLoudness(t *testing.T) {
	made, err := cuesheet.Fixed(tempo, meter, bars,
		map[string][]cuesheet.Note{"drums": {
			{On: 0, Off: struck, Hit: "k", Loud: 1.58},
			{On: bar, Off: bar + struck, Hit: "k", Loud: 0.4}}})
	if err != nil {
		t.Fatal(err)
	}
	read, err := cuesheet.Read([]byte(`cues:
  - {at: "1.1", flash: {star: 4}, on: drums, hot: 1.5, decay: 0.25}
  - {at: "1.1", step: {beam: 1}, on: drums, soft: 1}`), channels, made)
	if err != nil {
		t.Fatal(err)
	}
	is(t, read, "star", 0, 4)
	is(t, read, "star", bar, 1+3*math.Exp(-16))
	is(t, read, "beam", 0, 6)
	is(t, read, "beam", bar, 7)
}

// TestALoudnessWrittenWrongIsRefused
//
//	tests: Read
//	behaviour: a hot or soft that is not a number is refused
//	anti-test of: TestHotAndSoftSortNotesByLoudness
//	added: 2026-11-14
func TestALoudnessWrittenWrongIsRefused(t *testing.T) {
	for _, key := range []string{"hot", "soft"} {
		_, err := cuesheet.Read([]byte(`cues: [{at: "1.1", flash: {star: 2},
	  on: drums, `+key+`: loud, decay: 1}]`), channels, clock(t))
		if !errors.Is(err, cuesheet.ErrCue) {
			t.Errorf("%s: loud: %v; want ErrCue", key, err)
		}
	}
}
