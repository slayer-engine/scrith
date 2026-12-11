package maths_test

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestNewRayKeepsItsStartAndDirection
//
//	tests: NewRay
//	behaviour: a ray made from two vectors has the first for its start and the second for its direction
//	added: 2026-11-20
//
// Nothing is done to either vector.
func TestNewRayKeepsItsStartAndDirection(test *testing.T) {
	start, along := vector(test, "a"), vector(test, "b")
	got := maths.NewRay(start, along)
	exactly(test, "start", got.At, start)
	exactly(test, "direction, not made a unit", got.Dir, along)
}

// TestNewRayOrderMatters
//
//	tests: NewRay
//	behaviour: a ray is not the same ray with its start and direction swapped
//	anti-test of: TestNewRayKeepsItsStartAndDirection
//	added: 2026-11-20
func TestNewRayOrderMatters(test *testing.T) {
	start, along := vector(test, "a"), vector(test, "b")
	if maths.NewRay(start, along) == maths.NewRay(along, start) {
		test.Errorf("a ray from %v along %v is the swapped ray", start, along)
	}
}

// TestNewBoxKeepsItsCornersAsGiven
//
//	tests: NewBox
//	behaviour: a box from two vectors has the first for Min and the second for Max; a swapped pair is kept
//	added: 2026-11-20
func TestNewBoxKeepsItsCornersAsGiven(test *testing.T) {
	lesser, greater := vector(test, "a"), vector(test, "b")
	got := maths.NewBox(lesser, greater)
	exactly(test, "min", got.Min, lesser)
	exactly(test, "max", got.Max, greater)
	swapped := maths.NewBox(greater, lesser)
	exactly(test, "min of a swapped pair", swapped.Min, greater)
	exactly(test, "max of a swapped pair", swapped.Max, lesser)
}

// TestNewBoxOrderMatters
//
//	tests: NewBox
//	behaviour: a box of the same corners in the other order is another box
//	anti-test of: TestNewBoxKeepsItsCornersAsGiven
//	added: 2026-11-20
func TestNewBoxOrderMatters(test *testing.T) {
	lesser, greater := vector(test, "a"), vector(test, "b")
	if maths.NewBox(lesser, greater) == maths.NewBox(greater, lesser) {
		test.Errorf("a box from %v to %v is the swapped box", lesser, greater)
	}
}

// TestNewBandKeepsItsWavelength
//
//	tests: NewBand
//	behaviour: a band made from a wavelength carries exactly that number, and zero is the band of every wavelength
//	added: 2026-11-20
func TestNewBandKeepsItsWavelength(test *testing.T) {
	wavelength := picked(test, "half")
	if got := maths.NewBand(wavelength); got.Nanometres != wavelength {
		test.Errorf("band of %v is %v", wavelength, got)
	}
	var every maths.Band
	if got := maths.NewBand(nought); got != every {
		test.Errorf("band of nought is %v, not the zero band", got)
	}
}

// TestNewBandDiffersByWavelength
//
//	tests: NewBand
//	behaviour: two different wavelengths are two different bands
//	anti-test of: TestNewBandKeepsItsWavelength
//	added: 2026-11-20
func TestNewBandDiffersByWavelength(test *testing.T) {
	if maths.NewBand(picked(test, "half")) == maths.NewBand(picked(test, "doubling")) {
		test.Errorf("two wavelengths made the same band")
	}
}

// TestCountBetweenIncludesBothEnds
//
//	tests: CountBetween
//	behaviour: the bucket boundaries are at their share and the end of an inclusive count range is closed
//	added: 2026-11-20
func TestCountBetweenIncludesBothEnds(test *testing.T) {
	for _, example := range []struct {
		share float64
		want  int
	}{
		{0, 3},
		{0.25, 4},
		{0.5, 5},
		{0.75, 6},
		{1, 6},
	} {
		if got := maths.CountBetween(3, 6, example.share); got != example.want {
			test.Errorf("share %g selected %d, want %d", example.share, got, example.want)
		}
	}
	if got := maths.CountBetween(7, 7, 0.5); got != 7 {
		test.Errorf("a range of one selected %d, want 7", got)
	}
}
