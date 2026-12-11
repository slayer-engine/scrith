package embers

import (
	"math"
	"math/big"
	"testing"
	"time"
)

// distantSnapshot is a seed-zero source of the rate and life, sampled at
// the far time, which must finish within a second.
func distantSnapshot(t *testing.T, now time.Duration, rate float64, life time.Duration) []Particle {
	t.Helper()
	spec := fixture()
	spec.Seed, spec.Rate, spec.Life = 0, rate, life
	source, err := New(spec)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan []Particle, 1)
	go func() { done <- source.At(now) }()
	select {
	case particles := <-done:
		return particles
	case <-time.After(time.Second):
		t.Fatal("distant snapshot did not finish within one second")
	}
	return nil
}

// TestADistantBirthStillInItsLifeIsAdmitted
//
//	tests: emitter.At
//	behaviour: the birth refused at a life of 6641796 ns is admitted when the life is a microsecond past its age
//	anti-test of: TestDistantBirthWindowDoesNotAdmitAnAlreadyExpiredCandidate
//	added: 2026-12-10
func TestADistantBirthStillInItsLifeIsAdmitted(t *testing.T) {
	// The id and clock are those of the test this contrasts; the life is
	// that birth's exact age, 6642036 ns, and a microsecond.
	const id int64 = 4934013240334081
	const now time.Duration = 4934013240340724605
	const aliveFor time.Duration = 6642036 + 1000
	for _, particle := range distantSnapshot(t, now, math.Nextafter(1e6, 0), aliveFor) {
		if particle.ID() == id {
			return
		}
	}
	t.Fatal("a birth still inside its life was left out")
}

// TestDistantBirthWindowDoesNotAdmitAnAlreadyExpiredCandidate
//
//	tests: emitter.At
//	behaviour: at a clock past 4.9e18 ns a birth already a few ns past its life is left out and a later one is kept
//	added: 2026-11-09
//
// At long clocks, rounding a birth through floating nanoseconds can move an
// expired candidate into the apparent lifetime. The independent rational
// calculation below holds this actual boundary without copying the window.
func TestDistantBirthWindowDoesNotAdmitAnAlreadyExpiredCandidate(t *testing.T) {
	const id int64 = 4934013240334081
	const now time.Duration = 4934013240340724605
	const lifetime time.Duration = 6641796
	const phaseBits int64 = 8962399066576436
	rate := math.Nextafter(1e6, 0)
	phase := new(big.Rat).SetFrac64(phaseBits, 1<<53)
	birth := new(big.Rat).Add(new(big.Rat).SetInt64(id), phase)
	birth.Quo(birth, new(big.Rat).SetFloat64(rate))
	birth.Mul(birth, big.NewRat(1_000_000_000, 1))
	exactNanoseconds := new(big.Int).Quo(birth.Num(), birth.Denom()).Int64()
	exactAge := now - time.Duration(exactNanoseconds)
	if exactAge != 6642036 || exactAge < lifetime {
		t.Fatalf("independent expired-birth control age %d", exactAge)
	}
	// The phase is from the retained C finalizer producer, not share().
	if got := share(0, id, 0) * (1 << 53); got != float64(phaseBits) {
		t.Fatalf("large birth phase %.0f, independent C result %d", got, phaseBits)
	}
	particles := distantSnapshot(t, now, rate, lifetime)
	laterFound := false
	for _, particle := range particles {
		if particle.ID() == id {
			t.Fatal("window admitted a birth already expired in exact arithmetic")
		}
		if particle.ID() == id+4 {
			laterFound = true
		}
	}
	if !laterFound {
		t.Fatal("positive control: later living birth was omitted")
	}
}
