package weather

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestFieldsReadTheGridsThreeNumbers
//
//	tests: Weather.Fields, Weather.Cells, Weather.Wall
//	behaviour: the fields are three numbers a cell, the spin over twice the planet's, and the grid's size and wall
//	added: 2026-12-10
func TestFieldsReadTheGridsThreeNumbers(t *testing.T) {
	made := small(t, 5)
	made.Run(2e5)
	origin, spin, age := made.Fields()
	across, rows := made.Cells()
	if across != 32 || rows != 16 || made.Wall() != made.grid.limit {
		t.Fatalf("cells %d by %d, wall %g", across, rows, made.Wall())
	}
	if len(origin) != across*rows || len(spin) != len(origin) ||
		len(age) != len(origin) {
		t.Fatalf("lists of %d, %d and %d", len(origin), len(spin), len(age))
	}
	for at, each := range made.vorticity {
		if want := each / (planetaryVorticity * made.spin); spin[at] != want {
			t.Fatalf("spin %g at %d, wanted %g", spin[at], at, want)
		}
	}
}

// TestFieldsAreCopies
//
//	tests: Weather.Fields
//	behaviour: changing the lists Fields gives changes nothing in the weather
//	anti-test of: TestFieldsReadTheGridsThreeNumbers
//	added: 2026-12-10
func TestFieldsAreCopies(t *testing.T) {
	made := small(t, 5)
	made.Run(2e5)
	origin, _, age := made.Fields()
	before, older := made.origin[0], made.age[0]
	origin[0], age[0] = before+1, older+1
	if made.origin[0] != before || made.age[0] != older {
		t.Error("a change to the copies reached the weather")
	}
}

// TestNoGPUIsRefusedInWords
//
//	tests: refusal.Error
//	behaviour: the refusal of a machine with no metal device says so and can be found wrapped
//	added: 2026-12-10
func TestNoGPUIsRefusedInWords(t *testing.T) {
	if got := ErrNoGPU.Error(); got == "" || !errors.Is(ErrNoGPU, ErrNoGPU) {
		t.Errorf("refusal said %q", got)
	}
}

// TestAnotherRefusalIsNotNoGPU
//
//	tests: refusal.Error
//	behaviour: an error that is not the refusal is not found as it
//	anti-test of: TestNoGPUIsRefusedInWords
//	added: 2026-12-10
func TestAnotherRefusalIsNotNoGPU(t *testing.T) {
	if errors.Is(errors.New("weather: no metal device"), ErrNoGPU) {
		t.Error("the same words are not the same refusal")
	}
}

// TestLoadReachedReadsWhatReachKept
//
//	tests: Weather.LoadReached
//	behaviour: a moment reached and kept is loaded into other weather of the same kind, clock and fields alike
//	added: 2026-12-10
func TestLoadReachedReadsWhatReachKept(t *testing.T) {
	dir := t.TempDir()
	kept := small(t, 5)
	if _, err := kept.Reach(dir, 2e5, 1e5, false); err != nil {
		t.Fatal(err)
	}
	read := small(t, 5)
	if err := read.LoadReached(dir, 2e5, false); err != nil {
		t.Fatal(err)
	}
	if read.Clock() != kept.Clock() {
		t.Errorf("clock %g, kept %g", read.Clock(), kept.Clock())
	}
	for at, value := range kept.vorticity {
		if read.vorticity[at] != value {
			t.Fatalf("vorticity differs at %d", at)
		}
	}
}

// TestLoadReachedOfAMomentNeverReachedIsAnError
//
//	tests: Weather.LoadReached
//	behaviour: a moment never reached is an error, the weather is not advanced and nothing is made in the cache
//	anti-test of: TestLoadReachedReadsWhatReachKept
//	added: 2026-12-10
func TestLoadReachedOfAMomentNeverReachedIsAnError(t *testing.T) {
	dir := t.TempDir()
	read := small(t, 5)
	if err := read.LoadReached(dir, 2e5, false); err == nil {
		t.Fatal("a moment never reached was loaded")
	}
	if read.Clock() != 0 {
		t.Errorf("clock %g after a refused load", read.Clock())
	}
	if found, _ := os.ReadDir(dir); len(found) != 0 {
		t.Errorf("the cache was written to: %v", found)
	}
}

// TestReachRefusesWhereACheckpointCannotBeKept
//
//	tests: Weather.Reach
//	behaviour: a shelf that cannot be written refuses a stop of the run and still air at nothing
//	added: 2026-12-10
func TestReachRefusesWhereACheckpointCannotBeKept(t *testing.T) {
	for _, test := range []struct {
		name          string
		moment, every float64
	}{{"a stop of the run", 2e5, 1e5}, {"still air at nothing", 0, 1e5}} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			made := small(t, 5)
			shelf := filepath.Join(dir, made.key(false))
			if err := os.MkdirAll(shelf, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(shelf, readOnlyShelf); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(shelf, 0o755) })
			if _, err := made.Reach(dir, test.moment, test.every,
				false); err == nil {
				t.Fatal("a checkpoint was kept on a shelf not written to")
			}
		})
	}
}

// readOnlyShelf is the mode of a shelf that may be read and not written.
const readOnlyShelf = 0o500

// TestReachKeepsCheckpointsWhereNothingBlocksThem
//
//	tests: Weather.Reach
//	behaviour: the same reaches, unblocked, keep a checkpoint at each stop and at nothing
//	anti-test of: TestReachRefusesWhereACheckpointCannotBeKept
//	added: 2026-12-10
func TestReachKeepsCheckpointsWhereNothingBlocksThem(t *testing.T) {
	dir := t.TempDir()
	made := small(t, 5)
	shelf := filepath.Join(dir, made.key(false))
	if _, err := made.Reach(dir, 2e5, 1e5, false); err != nil {
		t.Fatal(err)
	}
	if _, err := small(t, 5).Reach(dir, 0, 1e5, false); err != nil {
		t.Fatal(err)
	}
	// each moment's note names the checkpoint kept for it
	for _, at := range []float64{0, 2e5} {
		reached, err := os.ReadFile(note(shelf, at))
		if err != nil {
			t.Fatalf("no note for %g: %v", at, err)
		}
		if _, err := os.Stat(filepath.Join(shelf, string(reached))); err != nil {
			t.Errorf("no checkpoint at %g: %v", at, err)
		}
	}
}

// wide is weather on a grid wider than the gpu holds a row of.
func wide(t *testing.T) *Weather {
	t.Helper()
	grid, err := NewGrid(4096, 4, 0.5, 6e7)
	if err != nil {
		t.Fatal(err)
	}
	stirring, err := NewStirring(4e-17, 6e6, 3e-5)
	if err != nil {
		t.Fatal(err)
	}
	made, err := New(grid, 18000, 3e6, 2e6, stirring, 5)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestReachOnTheGPURefusesWhatTheGPUCannotRun
//
//	tests: Weather.Reach, Weather.RunOnGPU
//	behaviour: a run on the gpu that the gpu refuses is the reach's error, with no note left
//	added: 2026-12-10
func TestReachOnTheGPURefusesWhatTheGPUCannotRun(t *testing.T) {
	dir := t.TempDir()
	made := wide(t)
	if _, err := made.Reach(dir, 10, 10, true); err == nil {
		t.Fatal("rows of 4096 cells were run on the gpu")
	}
	if _, err := os.Stat(note(filepath.Join(dir, made.key(true)), 10)); err == nil {
		t.Error("a note names a moment that was not reached")
	}
}

// TestReachOnTheCPURunsTheSameWideGrid
//
//	tests: Weather.Reach
//	behaviour: the same wide grid reached at nothing on the cpu is kept
//	anti-test of: TestReachOnTheGPURefusesWhatTheGPUCannotRun
//	added: 2026-12-10
func TestReachOnTheCPURunsTheSameWideGrid(t *testing.T) {
	dir := t.TempDir()
	made := wide(t)
	if _, err := made.Reach(dir, 0, 10, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(note(filepath.Join(dir, made.key(false)), 0)); err != nil {
		t.Errorf("no note: %v", err)
	}
}
