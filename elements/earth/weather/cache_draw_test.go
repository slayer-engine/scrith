//go:build draw

package weather

import (
	"slices"
	"testing"
)

// TestResumedWeatherIsNotAnotherSeeds
//
//	tests: Weather.Reach
//	behaviour: weather of another seed reached in the same cache is not the weather resumed, but its own
//	anti-test of: TestTheCacheResumesToTheBit
//	added: 2026-12-10
func TestResumedWeatherIsNotAnotherSeeds(t *testing.T) {
	dir := t.TempDir()
	if _, err := small(t, 5).Reach(dir, 2e5, 1e5, false); err != nil {
		t.Fatal(err)
	}
	straight := small(t, 5)
	straight.Run(4e5)
	other := small(t, 6)
	if _, err := other.Reach(dir, 4e5, 1e5, false); err != nil {
		t.Fatal(err)
	}
	if slices.Equal(other.vorticity, straight.vorticity) {
		t.Error("another seed reached the first seed's weather")
	}
}

// TestTheCacheResumesToTheBit
//
//	tests: Weather.Reach, Weather.save, Weather.load
//	behaviour: weather reached from a halfway checkpoint is the weather run straight through, to the bit
//	added: 2026-11-01
//
// the bit-for-bit match covers the storms' draws and the air.
func TestTheCacheResumesToTheBit(t *testing.T) {
	dir := t.TempDir()
	straight := small(t, 5)
	straight.Run(4e5)
	first := small(t, 5)
	if _, err := first.Reach(dir, 2e5, 1e5, false); err != nil {
		t.Fatal(err)
	}
	second := small(t, 5)
	steps, err := second.Reach(dir, 4e5, 1e5, false)
	if err != nil {
		t.Fatal(err)
	}
	if steps == 0 {
		t.Fatal("took no steps past the checkpoint")
	}
	if second.clock != straight.clock ||
		!slices.Equal(second.vorticity, straight.vorticity) ||
		!slices.Equal(second.origin, straight.origin) {
		t.Error("the resumed weather is not the weather run straight")
	}
}
