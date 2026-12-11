//go:build arm64

package maths_test

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestOutOfLineKeepsEveryBit
//
//	tests: Upright, LookAtUp
//	behaviour: the answers for three inputs are held bit for bit as recorded on arm64
//	mutation of: unmeasured inlined :: the directive that stops inlining is dropped and each recorded answer moves by a last bit
//	added: 2026-11-01
//
// Fused multiply-add makes the bits depend on inlining.
func TestOutOfLineKeepsEveryBit(test *testing.T) {
	origin := vector(test, "origin")
	for _, name := range []string{"moved 1", "moved 2", "moved 3"} {
		from := vector(test, name)
		upright := orientation(test, "upright on "+name)
		if got := maths.Upright(from); got != upright {
			test.Errorf("%s: standing on it is %v, recorded %v", name, got, upright)
		}
		looking := orientation(test, "looking from "+name)
		if got := maths.LookAtUp(from, origin, maths.Up); got != looking {
			test.Errorf("%s: looking from it is %v, recorded %v", name, got, looking)
		}
	}
}

// TestStandingOnOnePlaceIsNotTheRecordForAnother
//
//	tests: Upright
//	behaviour: standing on one place gives a different orientation from the one recorded for another
//	anti-test of: TestOutOfLineKeepsEveryBit
//	added: 2026-12-10
func TestStandingOnOnePlaceIsNotTheRecordForAnother(test *testing.T) {
	got := maths.Upright(vector(test, "moved 1"))
	if other := orientation(test, "upright on moved 2"); got == other {
		test.Errorf("standing on moved 1 is the answer recorded for moved 2, %v", other)
	}
}
