package maths_test

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestSmoothIsTheStepWithNoCorner
//
//	tests: Smooth
//	behaviour: the step is zero to the start, one from the end, and a cubic between, for each smooth.csv case
//	added: 2026-11-01
//
// The cases include a step of no width.
func TestSmoothIsTheStepWithNoCorner(test *testing.T) {
	for _, row := range read(test, smoothFile) {
		start, end := float(test, row, "start"), float(test, row, "end")
		x, want := float(test, row, "x"), float(test, row, "want")
		if got := maths.Smooth(start, end, x); got != want {
			test.Errorf("%s: Smooth(%v, %v, %v) is %v, want %v", row["name"],
				start, end, x, got, want)
		}
	}
}
