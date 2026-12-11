package cuesheet_test

import (
	"errors"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/music/beats"
	"github.com/slayer-engine/scrith/music/cuesheet"
)

// irregularGrid is four beats at uneven moments in four seconds.
func irregularGrid() *beats.Grid {
	return &beats.Grid{Score: beats.Score{Duration: 4, Meter: 4,
		Status: "estimated", Beats: beats.Pulse{
			Times: []float64{1, 1.5, 2.25, 3}, Measured: []int{1, 1, 0, 1}}}}
}

// TestMeasuredClockKeepsOriginalBars
//
//	tests: Measured
//	behaviour: trimmed playback time follows the audio's irregular grid, and later grid edits leave the clock alone
//	added: 2026-11-14
func TestMeasuredClockKeepsOriginalBars(t *testing.T) {
	grid := irregularGrid()
	clock, err := cuesheet.Measured(grid, 1500*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	grid.Score.Beats.Times[2] = 99 // Editor changes cannot change this clock.
	if clock.Meter() != 4 || clock.Bars() != 1 ||
		clock.Beats(375*time.Millisecond) != 1.5 ||
		clock.Moment(2) != 750*time.Millisecond {
		t.Fatal("trim or original bar position was lost")
	}
	notes, err := clock.Notes("beat")
	if err != nil || len(notes) != 3 || notes[0].On != 0 {
		t.Fatalf("trimmed beat voice: %v, %v", notes, err)
	}
}

// TestMeasuredClockRefusesWhatItCannotPlay
//
//	tests: Measured, Clock
//	behaviour: an invented instrument, an absent grid and a trim before the audio or at its end are refused
//	anti-test of: TestMeasuredClockKeepsOriginalBars
//	added: 2026-11-14
func TestMeasuredClockRefusesWhatItCannotPlay(t *testing.T) {
	grid := irregularGrid()
	clock, err := cuesheet.Measured(grid, 1500*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := clock.Notes("bass"); !errors.Is(err, cuesheet.ErrVoice) {
		t.Fatalf("invented an instrument: %v", err)
	}
	if _, err := cuesheet.Measured(nil, 0); err == nil {
		t.Fatal("accepted absent grid")
	}
	for _, from := range []time.Duration{-time.Second, 4 * time.Second} {
		if _, err := cuesheet.Measured(grid, from); !errors.Is(err,
			cuesheet.ErrClock) {
			t.Errorf("trim at %v: %v; want ErrClock", from, err)
		}
	}
}
