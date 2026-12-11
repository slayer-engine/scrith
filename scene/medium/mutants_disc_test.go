package medium

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// mutantsDiscBase is the disc of these tests with no profile, no Dense and no
// grain: from Inner to Outer, Thick across, read from the chosen numbers.
func mutantsDiscBase(t *testing.T) Disc {
	t.Helper()
	return Disc{Inner: picked(t, "mutants-disc-inner"),
		Outer: picked(t, "mutants-disc-outer"),
		Thick: picked(t, "mutants-disc-thick")}
}

// mutantsDiscOut is the point at a radius out along x, in the middle of the
// disc's thickness.
func mutantsDiscOut(radius float64) maths.Vec {
	return maths.V(radius, nought, nought)
}

// TestADiscIncludesItsInnerAndOuterEdges
//
//	tests: Disc.Density
//	behaviour: a disc is in at both Inner and Outer, one on a circle at each, mid-thickness
//	added: 2026-11-01
//
// With no profile, no Dense and no grain, it is one on a circle at Inner and
// one on a circle at Outer, in the middle of its thickness.
func TestADiscIncludesItsInnerAndOuterEdges(t *testing.T) {
	disc := mutantsDiscBase(t)
	for _, radius := range []float64{disc.Inner, disc.Outer} {
		if got := disc.Density(mutantsDiscOut(radius)); got != unity {
			t.Errorf("at radius %v the disc is %v, want 1", radius, got)
		}
	}
}

// TestADiscOfDenseAHalfIsAHalf
//
//	tests: Disc.Density
//	behaviour: Dense is the density where the profile is one, so a Dense of a half thins the disc to a half
//	added: 2026-11-01
//
// Half of Dense is a half.
func TestADiscOfDenseAHalfIsAHalf(t *testing.T) {
	disc := mutantsDiscBase(t)
	disc.Dense = halfway
	middle := mutantsDiscOut(picked(t, "mutants-disc-middle"))
	if got := disc.Density(middle); got != halfway {
		t.Errorf("a disc of Dense a half is %v, want 0.5", got)
	}
}

// TestAProfileEndsAtItsLastEntry
//
//	tests: Disc.Density
//	behaviour: a profile is its first entry at Inner and its last at Outer, and the middle entry at the middle
//	added: 2026-11-01
//
// Of 1, 0.5, 0.25 that is 1, 0.5 and 0.25, at t of zero, a half and one.
func TestAProfileEndsAtItsLastEntry(t *testing.T) {
	disc := mutantsDiscBase(t)
	last := picked(t, "mutants-disc-profile-last")
	disc.Profile = []float64{unity, halfway, last}
	middle := picked(t, "mutants-disc-middle")
	wanted := map[float64]float64{disc.Inner: unity, middle: halfway,
		disc.Outer: last}
	for radius, want := range wanted {
		if got := disc.Density(mutantsDiscOut(radius)); got != want {
			t.Errorf("at radius %v the disc is %v, want %v", radius, got, want)
		}
	}
}

// TestRingletsScaleTheNoiseAcrossTheDisc
//
//	tests: Disc.Density
//	behaviour: the noise is read at the share times Ringlets, so one ringlet at 0.6 is sixty at 0.01
//	added: 2026-11-01
//
// A disc of one ringlet at t of 0.6 is the disc of the default sixty at t of
// 0.01: both read the noise at 0.6. The default is not one.
func TestRingletsScaleTheNoiseAcrossTheDisc(t *testing.T) {
	one := mutantsDiscBase(t)
	one.Grain, one.Ringlets = unity, unity
	one.Seed = uint64(pickedCount(t, "mutants-disc-ringlets-seed"))
	sixty := mutantsDiscBase(t)
	sixty.Grain = unity
	sixty.Seed = one.Seed
	// t of 0.6 is 2 + 0.6 * 4 out, t of 0.01 is 2 + 0.01 * 4
	oneRadius := picked(t, "mutants-disc-ringlet-one-radius")
	sixtyRadius := picked(t, "mutants-disc-ringlet-sixty-radius")
	got := one.Density(mutantsDiscOut(oneRadius))
	want := sixty.Density(mutantsDiscOut(sixtyRadius))
	if !closeTo(got, want, picked(t, "mutants-disc-tolerance")) {
		t.Errorf("one ringlet at 0.6 is %v, sixty at 0.01 is %v", got, want)
	}
}

// TestGrainPastOneIsOne
//
//	tests: Disc.Density
//	behaviour: a Grain past one is one, so the density is never less than zero
//	added: 2026-11-01
//
// Grain is a share from zero to one of how far the ringlets thin the disc:
// a Grain of three is the density of a Grain of one.
func TestGrainPastOneIsOne(t *testing.T) {
	whole := mutantsDiscBase(t)
	whole.Grain = unity
	whole.Seed = uint64(pickedCount(t, "mutants-disc-grain-seed"))
	over := whole
	over.Grain = picked(t, "mutants-disc-grain-over")
	span := picked(t, "mutants-disc-sweep-span")
	samples := pickedCount(t, "mutants-disc-sweep-samples")
	for i := range samples {
		at := maths.V(whole.Inner+span*float64(i)/float64(samples), nought,
			nought)
		density := over.Density(at)
		if density < nought || !closeTo(density, whole.Density(at),
			picked(t, "mutants-disc-grain-tolerance")) {
			t.Fatalf("at %v a Grain of three is %v, of one %v", at, density,
				whole.Density(at))
		}
	}
}
