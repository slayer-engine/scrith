package maths_test

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestLocalIsTheZeroSubspace
//
//	tests: Local
//	behaviour: Local is the frame with nothing set, whose scale reads as one
//	added: 2026-11-18
func TestLocalIsTheZeroSubspace(test *testing.T) {
	if got := maths.Local(); got != (maths.Subspace{}) {
		test.Fatalf("Local()=%+v, want the zero Subspace", got)
	}
}

// TestNewSubspaceKeepsWhatItIsGiven
//
//	tests: NewSubspace
//	behaviour: the origin, orientation and scale, including a scale of zero, are stored as given
//	anti-test of: TestLocalIsTheZeroSubspace
//	added: 2026-11-18
func TestNewSubspaceKeepsWhatItIsGiven(test *testing.T) {
	origin, scale := vector(test, "a"), picked(test, "subspace-scale")
	got := maths.NewSubspace(origin, maths.Orientation{}, scale)
	if got.Origin != origin || got.Orientation != (maths.Orientation{}) ||
		got.Scale != scale {
		test.Errorf("got %+v", got)
	}
	if zero := maths.NewSubspace(origin, maths.Orientation{}, nought); zero.Scale != nought {
		test.Errorf("a scale of zero was changed to %v", zero.Scale)
	}
}
