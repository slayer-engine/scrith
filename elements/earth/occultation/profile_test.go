package occultation

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// row is a table's row in the pds's columns for a radius in km and a
// median depth, its other columns plausible.
func row(km, depth float64) string {
	return fmt.Sprintf("%9.2f, 10.000, 1.000,%7.4f, 0.0000, 1.0000\r\n", km,
		depth)
}

// table is a profile read from rows, or the test stops.
func table(t *testing.T, rows ...string) Profile {
	t.Helper()
	joined := strings.Join(rows, "")
	profile, err := Read(strings.NewReader(joined))
	if err != nil {
		t.Fatal(err)
	}
	return profile
}

// TestATableIsBinsAboutEachRadius
//
//	tests: Read, Profile.Inner, Profile.Outer, Profile.Seen
//	behaviour: a row's radius is its bin's middle, in km, so the profile spans half a bin either side
//	added: 2026-11-01
func TestATableIsBinsAboutEachRadius(t *testing.T) {
	profile := table(t, row(100, 0.5), row(101, 1), row(102, 2))
	if profile.Inner() != 99.5e3 || profile.Outer() != 102.5e3 {
		t.Errorf("from %g to %g m, want 99500 to 102500", profile.Inner(),
			profile.Outer())
	}
	for _, x := range []struct{ at, want float64 }{
		{99.6e3, 0.5}, {100.9e3, 1}, {102.4e3, 2},
	} {
		if got := profile.Seen(x.at, 0); got != x.want {
			t.Errorf("at %g m, depth %g, want %g", x.at, got, x.want)
		}
	}
}

// TestARowsRadiusIsNotItsBinsEdge
//
//	tests: Read, Profile.Seen
//	behaviour: a radius a little either side of a row's bin edge reads that bin's depth, not the next
//	anti-test of: TestATableIsBinsAboutEachRadius
//	added: 2026-12-10
func TestARowsRadiusIsNotItsBinsEdge(t *testing.T) {
	profile := table(t, row(100, 0.5), row(101, 1), row(102, 2))
	if got := profile.Seen(100.4e3, 0); got != 0.5 {
		t.Errorf("just before the edge, depth %g, want 0.5", got)
	}
	if got := profile.Seen(100.6e3, 0); got != 1 {
		t.Errorf("just after the edge, depth %g, want 1", got)
	}
}

// TestTheTablesMarksAreRead
//
//	tests: Read, Profile.Seen
//	behaviour: 99 is opaque, read as six, and a depth less than zero is an empty gap's noise, read as zero
//	added: 2026-11-01
func TestTheTablesMarksAreRead(t *testing.T) {
	profile := table(t, row(1, 99), row(2, -0.02), row(3, 0.3))
	if got := profile.Seen(1e3, 0); got != opaque {
		t.Errorf("99 read as %g, want %g", got, float64(opaque))
	}
	if got := profile.Seen(2e3, 0); got != 0 {
		t.Errorf("-0.02 read as %g, want nought", got)
	}
}

// TestADepthUnderNinetyNineIsReadAsItIs
//
//	tests: Read, Profile.Seen
//	behaviour: a depth short of 99, however deep, is read as measured and is not made opaque
//	anti-test of: TestTheTablesMarksAreRead
//	added: 2026-12-10
func TestADepthUnderNinetyNineIsReadAsItIs(t *testing.T) {
	profile := table(t, row(1, 0.3), row(2, 98), row(3, 98.99))
	for _, x := range []struct{ at, want float64 }{
		{1e3, 0.3}, {2e3, 98}, {3e3, 98.99},
	} {
		if got := profile.Seen(x.at, 0); got != x.want {
			t.Errorf("at %g m, depth %g, want %g", x.at, got, x.want)
		}
	}
}

// TestWhatCannotBeAProfileIsRefused
//
//	tests: Read
//	behaviour: a row with no depth, the wrong shape, no number, uneven or falling radii, or one row is refused
//	added: 2026-11-01
func TestWhatCannotBeAProfileIsRefused(t *testing.T) {
	for name, rows := range map[string][]string{
		"no depth": {row(1, 1), "     2.00,  0.000,99.000, 0.0000,-9.0000," +
			" 0.0000\r\n", row(3, 1)},
		"five fields":  {row(1, 1), "2.00, 1, 1, 1, 1\r\n"},
		"not a number": {row(1, 1), "2.00, 1, 1, one, 1, 1\r\n"},
		"uneven":       {row(1, 1), row(2, 1), row(4, 1)},
		"falling":      {row(3, 1), row(2, 1)},
		"one row":      {row(1, 1)},
	} {
		joined := strings.Join(rows, "")
		_, err := Read(strings.NewReader(joined))
		if err == nil {
			t.Errorf("%s: read", name)
		}
	}
}

// TestAWellFormedTableIsRead
//
//	tests: Read
//	behaviour: even rows of six numbers read, even a row whose signal is zero but whose uncertainty is small
//	anti-test of: TestWhatCannotBeAProfileIsRefused
//	added: 2026-12-10
func TestAWellFormedTableIsRead(t *testing.T) {
	quiet := "     2.00,  0.000, 1.000, 0.5000,-9.0000, 0.0000\r\n"
	profile := table(t, row(1, 1), quiet, row(3, 1))
	if got := profile.Seen(2e3, 0); got != 0.5 {
		t.Errorf("the quiet row read as %g, want 0.5", got)
	}
}

// TestAnEvenStretchIsSeenAsItsDepth
//
//	tests: Profile.Seen
//	behaviour: across a stretch of one depth, the depth seen is that depth
//	added: 2026-11-01
func TestAnEvenStretchIsSeenAsItsDepth(t *testing.T) {
	profile := table(t, row(1, 0.7), row(2, 0.7), row(3, 0.7), row(4, 0.7))
	if got := profile.Seen(2.5e3, 2e3); !(math.Abs(got-0.7) <= 1e-12) {
		t.Errorf("seen %g, want 0.7", got)
	}
}

// TestAGapLetsItsLightThrough
//
//	tests: Profile.Seen
//	behaviour: half empty and half opaque lets light through, seen as -ln of the mean light, not the mean depth
//	anti-test of: TestAnEvenStretchIsSeenAsItsDepth
//	added: 2026-11-01
func TestAGapLetsItsLightThrough(t *testing.T) {
	profile := table(t, row(1, 0), row(2, 99))
	want := -math.Log((1 + math.Exp(-opaque)) / 2)
	if got := profile.Seen(1.5e3, 2e3); !(math.Abs(got-want) <= 1e-12) {
		t.Errorf("seen %g, want %g", got, want)
	}
}

// TestTheMeanIsTheDepthsOverTheWidth
//
//	tests: Profile.Mean
//	behaviour: the mean depth of a stretch is its depths summed over its width, part bins by the part
//	added: 2026-11-01
func TestTheMeanIsTheDepthsOverTheWidth(t *testing.T) {
	for name, x := range map[string]struct {
		rows     []string
		from, to float64
		want     float64
	}{
		"a gap beside an opaque band": {[]string{row(1, 0), row(2, 99)},
			0.5e3, 2.5e3, opaque / 2.0},
		"part of a bin by the part": {[]string{row(1, 0), row(2, 2)},
			0.75e3, 1.75e3, 0.5},
		"both bins": {[]string{row(1, 1), row(2, 3)}, 500, 2500, 2},
	} {
		got := table(t, x.rows...).Mean(x.from, x.to)
		if !(math.Abs(got-x.want) <= 1e-12) {
			t.Errorf("%s: mean %g, want %g", name, got, x.want)
		}
	}
}

// TestTheMeanOfAnEmptyStretchIsNought
//
//	tests: Profile.Mean
//	behaviour: a stretch that is empty, runs backward or lies past the profile has no mean depth
//	anti-test of: TestTheMeanIsTheDepthsOverTheWidth
//	added: 2026-11-18
func TestTheMeanOfAnEmptyStretchIsNought(t *testing.T) {
	profile := table(t, row(1, 1), row(2, 3))
	for _, stretch := range [][2]float64{{1.5e3, 1.5e3}, {2e3, 1e3},
		{3e3, 4e3}} {
		if got := profile.Mean(stretch[0], stretch[1]); got != 0 {
			t.Errorf("mean from %g to %g is %g, want 0", stretch[0],
				stretch[1], got)
		}
	}
}

// TestOutsideTheProfileIsEmpty
//
//	tests: Profile.Seen
//	behaviour: outside the profile there is nothing, and a stretch reaching past it is read over the part inside
//	added: 2026-11-01
func TestOutsideTheProfileIsEmpty(t *testing.T) {
	profile := table(t, row(1, 1), row(2, 1))
	if got := profile.Seen(3e3, 0); got != 0 {
		t.Errorf("outside, %g", got)
	}
	if got := profile.Seen(2.4e3, 2e3); !(math.Abs(got-1) <= 1e-12) {
		t.Errorf("reaching past the edge, %g, want 1", got)
	}
}

// TestTheProfilesInnerEdgeIsInsideAndItsOuterIsNot
//
//	tests: Profile.Seen
//	behaviour: the inner radius reads its bin and the outer radius, the first one past, reads nothing
//	anti-test of: TestOutsideTheProfileIsEmpty
//	added: 2026-12-10
func TestTheProfilesInnerEdgeIsInsideAndItsOuterIsNot(t *testing.T) {
	profile := table(t, row(1, 1), row(2, 1))
	for _, x := range []struct{ at, want float64 }{
		{500, 1}, {2499, 1}, {2500, 0}, {499, 0},
	} {
		if got := profile.Seen(x.at, 0); got != x.want {
			t.Errorf("at %g m, depth %g, want %g", x.at, got, x.want)
		}
	}
}

// TestProfilesJoinOnlyEndToEnd
//
//	tests: Joined
//	behaviour: profiles joined where one starts as the last ends make one from first start to last end
//	added: 2026-11-01
func TestProfilesJoinOnlyEndToEnd(t *testing.T) {
	first := table(t, row(1, 1), row(2, 1))
	next := table(t, row(3, 2), row(4, 2))
	together, err := Joined(first, next)
	if err != nil {
		t.Fatal(err)
	}
	if together.Inner() != 0.5e3 || together.Outer() != 4.5e3 ||
		together.Seen(3.2e3, 0) != 2 {
		t.Errorf("joined from %g to %g m", together.Inner(), together.Outer())
	}
}

// TestProfilesThatDoNotMeetAreNotJoined
//
//	tests: Joined
//	behaviour: profiles with a gap between, in bins of two widths, or no profiles at all are refused
//	anti-test of: TestProfilesJoinOnlyEndToEnd
//	added: 2026-11-01
func TestProfilesThatDoNotMeetAreNotJoined(t *testing.T) {
	first := table(t, row(1, 1), row(2, 1))
	apart := table(t, row(5, 2), row(6, 2))
	if _, err := Joined(first, apart); err == nil {
		t.Errorf("joined with a gap between")
	}
	wider := table(t, row(3, 2), row(5, 2))
	if _, err := Joined(first, wider); err == nil {
		t.Errorf("joined bins of two widths")
	}
	if _, err := Joined(); err == nil {
		t.Errorf("joined nothing")
	}
}

// saturn is voyager 2's delta sco profile of saturn's rings from the
// shelf, or the test is skipped.
func saturn(t *testing.T) Profile {
	t.Helper()
	shelf := os.Getenv("SLAYER_SHELF")
	if shelf == "" {
		t.Skip("no shelf named in SLAYER_SHELF")
	}
	var parts []Profile
	for _, from := range []string{"072", "080", "090", "100", "110", "120",
		"130", "140"} {
		file, err := os.Open(filepath.Join(shelf,
			"vg2-pps-delta-sco-km001-"+from))
		if err != nil {
			t.Skip(err)
		}
		part, err := Read(file)
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		parts = append(parts, part)
	}
	whole, err := Joined(parts...)
	if err != nil {
		t.Fatal(err)
	}
	return whole
}

// TestSaturnsRingsAreWhereNasaSays
//
//	tests: Read, Joined, Profile.Mean
//	behaviour: voyager 2's profile has the c, b and a rings, the cassini division and encke gap at nasa's depths
//	added: 2026-11-01
func TestSaturnsRingsAreWhereNasaSays(t *testing.T) {
	// nasa's saturnian rings fact sheet: the c ring at 0.05 to 0.35, the
	// b ring at 0.4 to 2.5, the cassini division at 0 to 0.1, the a ring
	// at 0.4 to 1, the encke gap beyond 133,410 km. held loosely.
	saturn := saturn(t)
	for _, x := range []struct {
		name               string
		from, to, low, top float64
	}{
		{"the c ring", 76e3, 90e3, 0.02, 0.4},
		{"the b ring", 95e3, 115e3, 0.8, opaque},
		{"the cassini division", 118.5e3, 121.5e3, 0, 0.2},
		{"the a ring", 123e3, 133e3, 0.3, 1.2},
		{"the encke gap", 133.48e3, 133.68e3, 0, 0.1},
	} {
		mean := saturn.Mean(x.from*1e3, x.to*1e3)
		if mean < x.low || mean > x.top {
			t.Errorf("%s: mean depth %g, want %g to %g", x.name, mean,
				x.low, x.top)
		}
	}
}

// TestTheCassiniDivisionIsThinnerThanTheRingsEitherSide
//
//	tests: Profile.Mean
//	behaviour: the cassini division reads shallower than the b ring inside it and the a ring outside it
//	anti-test of: TestSaturnsRingsAreWhereNasaSays
//	added: 2026-12-10
func TestTheCassiniDivisionIsThinnerThanTheRingsEitherSide(t *testing.T) {
	saturn := saturn(t)
	division := saturn.Mean(118.5e6, 121.5e6)
	for name, ring := range map[string]float64{
		"the b ring": saturn.Mean(95e6, 115e6),
		"the a ring": saturn.Mean(123e6, 133e6),
	} {
		if !(division < ring) {
			t.Errorf("the division is %g deep, %s %g", division, name, ring)
		}
	}
}

// TestBlankLinesInATableAreSkipped
//
//	tests: Read
//	behaviour: blank lines between rows are skipped and do not move the bins
//	added: 2026-11-18
func TestBlankLinesInATableAreSkipped(t *testing.T) {
	profile := table(t, "\r\n", row(1, 0.5), "   \r\n", row(2, 1.5), "\r\n")
	if profile.Inner() != 500 || profile.Outer() != 2500 {
		t.Errorf("from %g to %g m, want 500 to 2500", profile.Inner(),
			profile.Outer())
	}
	if got := profile.Seen(1.5e3, 0); got != 1.5 {
		t.Errorf("second bin %g, want 1.5", got)
	}
}

// TestALineOfSpacesAndACommaIsNotBlank
//
//	tests: Read
//	behaviour: a line that is not empty after trimming is a row, refused for its fields and named by its place
//	anti-test of: TestBlankLinesInATableAreSkipped
//	added: 2026-12-10
func TestALineOfSpacesAndACommaIsNotBlank(t *testing.T) {
	text := row(1, 1) + "  ,\r\n" + row(2, 1)
	_, err := Read(strings.NewReader(text))
	if err == nil || !strings.Contains(err.Error(), "row 2") {
		t.Errorf("a line of a comma read, or refused as %v", err)
	}
}

// TestALineTooLongToScanIsRefused
//
//	tests: Read
//	behaviour: a line longer than the scanner's limit is an error, not a short table
//	added: 2026-11-18
func TestALineTooLongToScanIsRefused(t *testing.T) {
	long := strings.Repeat("1", 70000) + "\n"
	text := row(1, 1) + long
	if _, err := Read(strings.NewReader(text)); err == nil {
		t.Error("a line of 70000 characters was read")
	}
}

// TestALongLineUnderTheLimitIsRefusedAsARow
//
//	tests: Read
//	behaviour: a line of a thousand characters scans and is refused as a row, named by its place
//	anti-test of: TestALineTooLongToScanIsRefused
//	added: 2026-12-10
func TestALongLineUnderTheLimitIsRefusedAsARow(t *testing.T) {
	text := row(1, 1) + strings.Repeat("1", 1000) + "\n"
	_, err := Read(strings.NewReader(text))
	if err == nil || !strings.Contains(err.Error(), "row 2") {
		t.Errorf("a line of 1000 characters, refused as %v", err)
	}
}
