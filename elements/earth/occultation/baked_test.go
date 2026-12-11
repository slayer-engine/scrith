package occultation

import (
	"math"
	"testing"
)

// striped is eight 1 km bins, empty and opaque by turns, from 0.5 km.
func striped(t *testing.T) Profile {
	t.Helper()
	var rows []string
	for k := range 8 {
		depth := 0.0
		if k%2 == 1 {
			depth = 99
		}
		number := float64(k + 1)
		rows = append(rows, row(number, depth))
	}
	return table(t, rows...)
}

// TestATableHalvesToOneBin
//
//	tests: Profile.Baked, Baked.Levels
//	behaviour: eight bins bake to four levels of eight, four, two and one bin, each the mean of the two below
//	added: 2026-11-01
func TestATableHalvesToOneBin(t *testing.T) {
	levels := striped(t).Baked().Levels()
	if len(levels) != 4 {
		t.Fatalf("%d levels, want 4", len(levels))
	}
	for k, want := range []int{8, 4, 2, 1} {
		if len(levels[k]) != want {
			t.Errorf("level %d has %d bins, want %d", k, len(levels[k]), want)
		}
	}
	half := float32((1 + math.Exp(-opaque)) / 2)
	if levels[3][0] != half {
		t.Errorf("the top bin keeps %g, want %g", levels[3][0], half)
	}
}

// TestAnOddTableCarriesItsLoneBinUpAsItself
//
//	tests: Profile.Baked, Baked.Levels
//	behaviour: three bins bake to levels of three, two and one, the last bin carried up unchanged
//	anti-test of: TestATableHalvesToOneBin
//	added: 2026-12-10
func TestAnOddTableCarriesItsLoneBinUpAsItself(t *testing.T) {
	levels := table(t, row(1, 0), row(2, 0), row(3, 99)).Baked().Levels()
	for k, want := range []int{3, 2, 1} {
		if len(levels[k]) != want {
			t.Fatalf("level %d has %d bins, want %d", k, len(levels[k]), want)
		}
	}
	if levels[1][1] != levels[0][2] {
		t.Errorf("the lone bin is %g above, %g below", levels[1][1],
			levels[0][2])
	}
}

// TestTheFinestLevelIsTheProfile
//
//	tests: Baked.Seen
//	behaviour: read at a bin's middle across one bin, the table gives the bin's depth, as the profile does
//	added: 2026-11-01
func TestTheFinestLevelIsTheProfile(t *testing.T) {
	profile := striped(t)
	baked := profile.Baked()
	for k := range 8 {
		middle := float64(k)*1e3 + 1e3
		want := profile.Seen(middle, 0)
		narrow := float32(middle)
		got := float64(baked.Seen(narrow, 1e3))
		if !(math.Abs(got-want) <= 1e-5) {
			t.Errorf("bin %d: %g, want %g", k, got, want)
		}
	}
}

// TestACoarseLevelIsNotTheFinestBins
//
//	tests: Baked.Seen
//	behaviour: read across two bins at an empty bin's middle, the table reads the mean light, not the empty bin
//	anti-test of: TestTheFinestLevelIsTheProfile
//	added: 2026-12-10
func TestACoarseLevelIsNotTheFinestBins(t *testing.T) {
	baked := striped(t).Baked()
	if got := baked.Seen(1e3, 2e3); !(got > 0.5) {
		t.Errorf("across two bins, %g, the empty bin's depth is nought", got)
	}
}

// TestAWideRayReadsTheMeanLight
//
//	tests: Baked.Seen
//	behaviour: read across four bins at their middle, the table gives what light sees across them, the gaps' light
//	added: 2026-11-01
func TestAWideRayReadsTheMeanLight(t *testing.T) {
	profile := striped(t)
	baked := profile.Baked()
	want := profile.Seen(2.5e3, 4e3)
	got := float64(baked.Seen(2.5e3, 4e3))
	if !(math.Abs(got-want) <= 1e-5) {
		t.Errorf("%g, want %g", got, want)
	}
	if want > 1 {
		t.Errorf("seen %g across a striped stretch, deeper than its gaps "+
			"allow", want)
	}
}

// TestAWideRayIsNotTheMeanDepth
//
//	tests: Baked.Seen
//	behaviour: across four bins the table reads under a depth of one, far from the bands' mean depth of three
//	anti-test of: TestAWideRayReadsTheMeanLight
//	added: 2026-12-10
func TestAWideRayIsNotTheMeanDepth(t *testing.T) {
	baked := striped(t).Baked()
	if got := baked.Seen(2.5e3, 4e3); !(got < 1) {
		t.Errorf("across four bins %g, the mean depth is %g", got,
			opaque/2.0)
	}
}

// TestAWiderRayThanTheTableReadsItsTopBin
//
//	tests: Baked.Seen
//	behaviour: a ray wider than the whole table reads its one top bin
//	added: 2026-11-01
func TestAWiderRayThanTheTableReadsItsTopBin(t *testing.T) {
	baked := striped(t).Baked()
	kept := math.Exp(-opaque)
	want := float32(-math.Log((1 + kept) / 2))
	if got := baked.Seen(4e3, 1e9); !(math.Abs(float64(got-want)) <= 1e-5) {
		t.Errorf("across everything, %g, want %g", got, want)
	}
}

// TestOutsideTheTableIsNothing
//
//	tests: Baked.Seen
//	behaviour: a radius beyond, below or at the table's outer edge reads nothing, and one just inside reads its bin
//	anti-test of: TestAWiderRayThanTheTableReadsItsTopBin
//	added: 2026-11-01
func TestOutsideTheTableIsNothing(t *testing.T) {
	baked := striped(t).Baked()
	for _, outside := range []float32{9e3, 400, 8500} {
		if got := baked.Seen(outside, 1); got != 0 {
			t.Errorf("at %g m, %g", outside, got)
		}
	}
	if got := baked.Seen(8499, 1e3); !(got > 1) {
		t.Errorf("just inside the outer edge, %g, want an opaque bin", got)
	}
}

// TestAnEvenTableIsItsDepthAtEveryWidth
//
//	tests: Baked.Seen
//	behaviour: an even profile reads as its depth at every width
//	added: 2026-11-01
func TestAnEvenTableIsItsDepthAtEveryWidth(t *testing.T) {
	baked := table(t, row(1, 0.4), row(2, 0.4), row(3, 0.4)).Baked()
	for _, across := range []float32{0, 500, 1e3, 1.7e3, 3e3, 1e6} {
		got := baked.Seen(1.8e3, across)
		if !(math.Abs(float64(got)-0.4) <= 1e-5) {
			t.Errorf("across %g m, %g, want 0.4", across, got)
		}
	}
}

// TestAnUnevenTableChangesWithWidth
//
//	tests: Baked.Seen
//	behaviour: a striped table reads differently across one bin and across four at an empty bin's middle
//	anti-test of: TestAnEvenTableIsItsDepthAtEveryWidth
//	added: 2026-12-10
func TestAnUnevenTableChangesWithWidth(t *testing.T) {
	baked := striped(t).Baked()
	narrow, wide := baked.Seen(1e3, 1e3), baked.Seen(1e3, 4e3)
	if !(wide-narrow > 0.5) {
		t.Errorf("across one bin %g, across four %g", narrow, wide)
	}
}

// TestATableKeepsTheProfilesStartAndStep
//
//	tests: Baked.Inner, Baked.Step, Baked.outer
//	behaviour: the table starts where the profile does, its finest bins the profile's, in metres
//	added: 2026-11-18
func TestATableKeepsTheProfilesStartAndStep(t *testing.T) {
	baked := striped(t).Baked()
	if baked.Inner() != 500 || baked.Step() != 1000 {
		t.Errorf("inner %g and step %g, want 500 and 1000", baked.Inner(),
			baked.Step())
	}
	if baked.outer() != 8500 {
		t.Errorf("outer %g, want 8500", baked.outer())
	}
}

// TestATablesOuterEdgeFollowsItsBinCount
//
//	tests: Baked.outer
//	behaviour: four bins end at 4500 m where eight end at 8500 m, the outer edge counting the bins
//	anti-test of: TestATableKeepsTheProfilesStartAndStep
//	added: 2026-12-10
func TestATablesOuterEdgeFollowsItsBinCount(t *testing.T) {
	baked := table(t, row(1, 0), row(2, 0), row(3, 0), row(4, 0)).Baked()
	if baked.outer() != 4500 {
		t.Errorf("outer %g, want 4500", baked.outer())
	}
}
