package research

import (
	"testing"

	"github.com/janearc/puzzlemouth/numbers"
)

// TestAStoppedObserverSeesNothingMore
//
//	tests: Observe
//	behaviour: after its stop is called an observer is told of no more reads
//	anti-test of: TestObserveSeesEachReadUntilStopped
//	added: 2026-12-10
func TestAStoppedObserverSeesNothingMore(t *testing.T) {
	var seen int
	stop := Observe(func(numbers.Number) { seen++ })
	stop()
	Value("hubble-primary-diameter-metres")
	if seen != 0 {
		t.Errorf("a stopped observer saw %d reads", seen)
	}
}

// TestObserveSeesEachReadUntilStopped
//
//	tests: Observe
//	behaviour: an observer is told each number Value reads; a second replaces it and stopping restores the first
//	added: 2026-11-18
func TestObserveSeesEachReadUntilStopped(t *testing.T) {
	const name = "hubble-primary-diameter-metres"
	want := Value(name)
	var first, second []numbers.Number
	stopFirst := Observe(func(number numbers.Number) { first = append(first, number) })
	Value(name)
	stopSecond := Observe(func(number numbers.Number) { second = append(second, number) })
	Value(name)
	stopSecond()
	Value(name)
	stopFirst()
	if got := Value(name); got != want {
		t.Errorf("observing changed the value: %v, want %v", got, want)
	}
	if len(first) != 2 || len(second) != 1 {
		t.Fatalf("the first observer saw %d reads and the second %d, want 2 and 1", len(first), len(second))
	}
	seen := second[0]
	if seen.Name() != name || seen.Value() != want || seen.Kind() != numbers.Measured || seen.From() == nil {
		t.Errorf("the observer was told %+v", seen)
	}
	if observer.Load() != nil {
		t.Error("an observer is still set after both were stopped")
	}
}
