package weather

import (
	"math"
	"os"
	"testing"
)

// small is a small, quick weather for the cache's tests.
func small(t *testing.T, seed uint64) *Weather {
	t.Helper()
	grid, err := NewGrid(32, 16, 70*math.Pi/180, 6e7)
	if err != nil {
		t.Fatal(err)
	}
	stirring, err := NewStirring(4e-17, 6e6, 3e-5)
	if err != nil {
		t.Fatal(err)
	}
	made, err := New(grid, 18000, 3e6, 2e6, stirring, seed)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestAReachedMomentIsReadNotRun
//
//	tests: Weather.Reach
//	behaviour: a second reach of a moment the cache holds takes no step at all
//	anti-test of: TestReachReportsAReferencedBrokenCheckpointAndBlockedShelf
//	added: 2026-11-01
func TestAReachedMomentIsReadNotRun(t *testing.T) {
	dir := t.TempDir()
	if _, err := small(t, 5).Reach(dir, 2e5, 1e5, false); err != nil {
		t.Fatal(err)
	}
	steps, err := small(t, 5).Reach(dir, 2e5, 1e5, false)
	if err != nil {
		t.Fatal(err)
	}
	if steps != 0 {
		t.Errorf("%d steps for a moment the cache holds", steps)
	}
}

// TestAMomentNotYetReachedTakesSteps
//
//	tests: Weather.Reach
//	behaviour: a first reach of a moment the cache does not hold takes steps
//	anti-test of: TestAReachedMomentIsReadNotRun
//	added: 2026-12-10
func TestAMomentNotYetReachedTakesSteps(t *testing.T) {
	steps, err := small(t, 5).Reach(t.TempDir(), 2e5, 1e5, false)
	if err != nil {
		t.Fatal(err)
	}
	if steps == 0 {
		t.Error("a moment the cache did not hold took no step")
	}
}

// TestStillAirAtNothingIsReachedAgain
//
//	tests: Weather.Reach
//	behaviour: still air reached at nothing, which takes no step, is reached again from a checkpoint its note names
//	added: 2026-11-14
func TestStillAirAtNothingIsReachedAgain(t *testing.T) {
	dir := t.TempDir()
	for range 2 {
		if _, err := small(t, 5).Reach(dir, 0, 1e5, false); err != nil {
			t.Fatal(err)
		}
	}
}

// TestAMomentPastNothingIsStillRun
//
//	tests: Weather.Reach
//	behaviour: after nothing is reached and kept, a later moment is not read from it but run to
//	anti-test of: TestStillAirAtNothingIsReachedAgain
//	added: 2026-12-10
func TestAMomentPastNothingIsStillRun(t *testing.T) {
	dir := t.TempDir()
	if _, err := small(t, 5).Reach(dir, 0, 1e5, false); err != nil {
		t.Fatal(err)
	}
	steps, err := small(t, 5).Reach(dir, 1e5, 1e5, false)
	if err != nil {
		t.Fatal(err)
	}
	if steps == 0 {
		t.Error("a moment past nothing took no step")
	}
}

// TestTheSameWeatherSharesItsShelf
//
//	tests: Weather.key, Weather.Reach
//	behaviour: the same weather reached twice keeps to one shelf, under one key
//	anti-test of: TestOtherWeatherHasItsOwnShelf
//	added: 2026-12-10
func TestTheSameWeatherSharesItsShelf(t *testing.T) {
	dir := t.TempDir()
	for range 2 {
		if _, err := small(t, 5).Reach(dir, 1e5, 1e5, false); err != nil {
			t.Fatal(err)
		}
	}
	shelves, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(shelves) != 1 {
		t.Errorf("%d shelves for one weather", len(shelves))
	}
	first, again := small(t, 5), small(t, 5)
	if first.key(false) != again.key(false) {
		t.Error("one weather has two keys")
	}
}

// TestOtherWeatherHasItsOwnShelf
//
//	tests: Weather.key, Weather.Reach
//	behaviour: another seed is other weather on its own shelf, and the gpu's weather has a key apart from the cpu's
//	added: 2026-11-01
func TestOtherWeatherHasItsOwnShelf(t *testing.T) {
	dir := t.TempDir()
	if _, err := small(t, 5).Reach(dir, 1e5, 1e5, false); err != nil {
		t.Fatal(err)
	}
	if _, err := small(t, 6).Reach(dir, 1e5, 1e5, false); err != nil {
		t.Fatal(err)
	}
	shelves, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(shelves) != 2 {
		t.Errorf("%d shelves for two weathers", len(shelves))
	}
	if small(t, 5).key(false) == small(t, 5).key(true) {
		t.Error("the gpu's weather shares the cpu's key")
	}
}
