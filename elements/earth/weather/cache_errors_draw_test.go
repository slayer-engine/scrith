//go:build draw

package weather

import (
	"testing"
)

// TestTheCPUDoesNotReadTheGPUsCache
//
//	tests: Weather.Reach, Weather.key
//	behaviour: weather reached on the cpu after the gpu kept the same moment is run, not read from the gpu's shelf
//	anti-test of: TestGPUCacheReusesTheActualStoredWeather
//	added: 2026-12-10
func TestTheCPUDoesNotReadTheGPUsCache(t *testing.T) {
	dir := t.TempDir()
	if _, err := small(t, 5).Reach(dir, 3600, 3600, true); err != nil {
		t.Fatal(err)
	}
	steps, err := small(t, 5).Reach(dir, 3600, 3600, false)
	if err != nil {
		t.Fatal(err)
	}
	if steps == 0 {
		t.Error("the cpu read the gpu's shelf")
	}
}

// TestGPUCacheReusesTheActualStoredWeather
//
//	tests: Weather.Reach, Weather.key
//	behaviour: the gpu's weather reached twice is run once, then read from its shelf, clock and vorticity kept
//	added: 2026-11-09
func TestGPUCacheReusesTheActualStoredWeather(t *testing.T) {
	dir := t.TempDir()
	first := small(t, 5)
	if _, err := first.Reach(dir, 3600, 3600, true); err != nil {
		t.Fatal(err)
	}
	second := small(t, 5)
	if n, err := second.Reach(dir, 3600, 3600, true); err != nil || n != 0 {
		t.Fatalf("%d %v", n, err)
	}
	if second.Clock() != first.Clock() {
		t.Fatal("cached clock changed")
	}
	for k, v := range first.vorticity {
		if second.vorticity[k] != v {
			t.Fatal("cached GPU vorticity changed")
		}
	}
}
