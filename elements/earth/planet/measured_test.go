package planet

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/elements/earth/occultation"
)

// profileOf is a profile of 1 km bins from 1 km out, each of a depth,
// read from a table as the pds writes one, or the test stops.
func profileOf(t *testing.T, depths ...float64) occultation.Profile {
	t.Helper()
	var table strings.Builder
	for k, depth := range depths {
		fmt.Fprintf(&table, "%9.2f, 10.000, 1.000,%7.4f, 0.0000, 1.0000\r\n",
			float64(k+1), depth)
	}
	text := table.String()
	profile, err := occultation.Read(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return profile
}

// TestAMeasuredRingIsItsProfile
//
//	tests: Ring.Measured
//	behaviour: a measured ring has at each reach the depth its profile has there
//	anti-test of: TestAMeasuredRingNeedsItsStretch
//	added: 2026-11-01
func TestAMeasuredRingIsItsProfile(t *testing.T) {
	profile := profileOf(t, 0.2, 1.5, 0.05, 0.9)
	ring := mustRing(t, 100, 104, 0.3, 0.8, 0)
	ring, err := ring.Ringleted(9, 0.5, 1)
	if err != nil {
		t.Fatal(err)
	}
	ring, err = ring.Measured(profile, 500, 4500)
	if err != nil {
		t.Fatal(err)
	}
	if ring.ringlets.strength != 0 {
		t.Errorf("the made-up ringlets were kept")
	}
	for k, want := range []float64{0.2, 1.5, 0.05, 0.9} {
		reach := 100 + float64(k) + 0.5
		got := ring.depth * ring.share(reach, 0)
		if !(math.Abs(got-want) <= 1e-5) {
			t.Errorf("at %g m, depth %g, want %g", reach, got, want)
		}
	}
	whole := profile.Seen(2500, 4000)
	if !(math.Abs(ring.depth-whole) <= 1e-12) {
		t.Errorf("the ring's depth %g, want the stretch's %g", ring.depth,
			whole)
	}
}

// TestAMeasuredRingNeedsItsStretch
//
//	tests: Ring.Measured
//	behaviour: a stretch outside the profile, backward, or empty is refused
//	anti-test of: TestAMeasuredRingIsItsProfile
//	added: 2026-11-01
func TestAMeasuredRingNeedsItsStretch(t *testing.T) {
	profile := profileOf(t, 0, 0, 1)
	ring := mustRing(t, 100, 104, 0.3, 0.8, 0)
	for _, x := range []struct{ from, to float64 }{
		{0, 3500}, {500, 4000}, {2500, 1500}, {500, 2500},
	} {
		if _, err := ring.Measured(profile, x.from, x.to); err == nil {
			t.Errorf("measured over %g to %g m", x.from, x.to)
		}
	}
}
