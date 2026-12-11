package skylight

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

// The planet of the band's reach tests: an earth's ground and a top a
// hundred kilometres above it, in metres.
const (
	reachGround = 6.371e6 // the mean radius of the earth
	reachTop    = 6.471e6 // a hundred kilometres above it
)

// TestASunSpanBelowTheHorizonReachesNotTheWholeTop
//
//	tests: bandOf
//	behaviour: a span of suns well up reaches the top by the sine of its farthest sun, from the axis
//	anti-test of: TestEverySunsBandIsTheDisc, TestASunSpanToTheHorizonReachesTheWholeTop
//	added: 2026-12-10
func TestASunSpanBelowTheHorizonReachesNotTheWholeTop(t *testing.T) {
	made := &air{radius: reachGround, top: reachTop}
	arc := math.Acos(reachGround / reachTop)
	got := bandOf(made, Suns{From: 0, To: 0.3})
	if want := reachTop * math.Sin(0.3+arc); math.Abs(got.outer-want) > 1 {
		t.Errorf("outer %v, wanted %v", got.outer, want)
	}
	if got.inner != 0 {
		t.Errorf("inner %v, wanted nought", got.inner)
	}
}

// TestASunSpanToTheHorizonReachesTheWholeTop
//
//	tests: bandOf
//	behaviour: a span that reaches the horizon takes the top's whole radius
//	anti-test of: TestASunSpanBelowTheHorizonReachesNotTheWholeTop
//	added: 2026-12-10
func TestASunSpanToTheHorizonReachesTheWholeTop(t *testing.T) {
	made := &air{radius: reachGround, top: reachTop}
	got := bandOf(made, Suns{From: 0, To: math.Pi / 2})
	if got.outer != reachTop {
		t.Errorf("outer %v, wanted the top %v", got.outer, reachTop)
	}
}

// TestAPhotonRefusalIsItsWordsAndKept
//
//	tests: check
//	behaviour: a call with no photons is refused by errPhotons in its words, not the shell's refusal
//	anti-test of: TestAShellRefusalIsItsWordsAndKept
//	added: 2026-12-10
//
// the refusal is kept under the count.
func TestAPhotonRefusalIsItsWordsAndKept(t *testing.T) {
	err := fmt.Errorf("%w: %d", errPhotons, 0)
	if !errors.Is(err, errPhotons) || errors.Is(err, ErrShells) {
		t.Errorf("the refusal reads %q", err)
	}
	if errPhotons.Error() != "skylight: photons must be one or more" {
		t.Errorf("the refusal says %q", errPhotons.Error())
	}
}

// TestAShellRefusalIsItsWordsAndKept
//
//	tests: refusal.Error
//	behaviour: the constant refusal says its words and is found by errors.Is
//	anti-test of: TestAPhotonRefusalIsItsWordsAndKept
//	added: 2026-12-10
func TestAShellRefusalIsItsWordsAndKept(t *testing.T) {
	var wrapped error = ErrShells
	if wrapped.Error() != "skylight: a column needs a shell" ||
		!errors.Is(wrapped, ErrShells) {
		t.Errorf("the refusal reads %q", wrapped.Error())
	}
	if errors.Is(errPhotons, ErrShells) {
		t.Error("another refusal was taken for the shell's")
	}
}
