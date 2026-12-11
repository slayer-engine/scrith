package texture

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
)

var a, b = maths.Grey(0.8), maths.Grey(0.25)

// TestCheckerCellsAlternateInThreeDimensionsAndScaleWithSize
//
//	tests: Checker
//	behaviour: checker cells alternate in each direction, and a size of two makes them two across
//	anti-test of: TestTheFloorIsNotOnABoundary
//	added: 2026-11-01
//
// It is three dimensional: going up a whole cell changes the colour, so a
// ball in a checker is checkered all the way round. Size scales the cells.
func TestCheckerCellsAlternateInThreeDimensionsAndScaleWithSize(t *testing.T) {
	for _, c := range []struct {
		why   string
		size  float64
		point maths.Vec
		want  maths.Light
	}{
		{"the origin cell", 1, maths.V(0, 0, 0), a},
		{"a cell along x", 1, maths.V(1, 0, 0), b},
		{"a cell along z", 1, maths.V(0, 0, 1), b},
		{"a cell along x and z", 1, maths.V(1, 0, 1), a},
		{"a cell up", 1, maths.V(0, 1, 0), b},
		{"under two across", 2, maths.V(0.9, 0, 0), a},
		{"two along", 2, maths.V(2, 0, 0), b},
	} {
		if got := Checker(c.size, a, b).At(c.point); got != c.want {
			t.Errorf("%s: %v, want %v", c.why, got, c.want)
		}
	}
}

// TestTheFloorIsNotOnABoundary
//
//	tests: Checker
//	behaviour: a floor at height zero is one colour per square on either side of zero, so never speckles
//	anti-test of: TestCheckerCellsAlternateInThreeDimensionsAndScaleWithSize
//	added: 2026-11-01
//
// Held in full: a floor at height zero is one colour per square whichever side
// of zero the arithmetic lands a point, so it never speckles.
func TestTheFloorIsNotOnABoundary(t *testing.T) {
	c := Checker(1, a, b)
	for _, y := range []float64{-1e-12, 0, 1e-12} {
		if c.At(maths.V(0.3, y, 0.3)) != a {
			t.Errorf("a point at height %v changed colour", y)
		}
	}
}

// TestWireIsBlackWithinATile
//
//	tests: Wire.At
//	behaviour: a wire is black in the middle of a tile
//	anti-test of: TestWireIsBrightOnTheEdgesOfATile
//	added: 2026-11-01
func TestWireIsBlackWithinATile(t *testing.T) {
	tl := hexes.Sphere{Splits: 4}
	w := Wire{Tiling: tl, Light: maths.Grey(1)}
	tile := tl.Nearest(maths.V(0.3, 0.9, 0.1).Unit())
	if l := w.At(tl.Centre(tile)); l.Luminance() > 0.01 {
		t.Errorf("the middle of a tile is lit: %v", l)
	}
}

// TestWireIsBrightOnTheEdgesOfATile
//
//	tests: Wire.At
//	behaviour: a wire is bright on a tiling's edges, half way between two neighbouring centres
//	anti-test of: TestWireIsBlackWithinATile
//	added: 2026-12-10
func TestWireIsBrightOnTheEdgesOfATile(t *testing.T) {
	tl := hexes.Sphere{Splits: 4}
	w := Wire{Tiling: tl, Light: maths.Grey(1)}
	tile := tl.Nearest(maths.V(0.3, 0.9, 0.1).Unit())
	n := tl.Neighbours(tile)[0]
	mid := tl.Centre(tile).Add(tl.Centre(n)).Unit()
	if l := w.At(mid); l.Luminance() < 0.9 {
		t.Errorf("the edge is dim: %v", l)
	}
}

// TestAThinDiscWindsWithTime
//
//	tests: Thin.Tick, Thin.At
//	behaviour: a disc with an orbital rate winds with time; a streak after a quarter turn follows the orbit
//	anti-test of: TestAThinDiscAtNoughtDoesNotWind
//	added: 2026-11-01
//
// A disc with an orbital rate winds with time: the streak at a point after a
// quarter turn's worth of time is where the orbit carries it, and at zero it is
// where it was.
//
// Prograde is from +X toward -Z, counterclockwise seen from up, the way
// thing.Orbit, celestial's hole's Circular and Beam.Boost all go, so the
// streaks run with the gas.
func TestAThinDiscWindsWithTime(t *testing.T) {
	d := Thin{Inner: 1, Outer: 10, Hot: 6000, Bright: 1, Streaks: 1, Seed: 3, Omega: 1}
	r := 4.0
	// at radius four the rate is one over eight: a quarter turn in
	// four pi seconds
	quarter := math.Pi / 2 * math.Pow(r, 1.5)
	elapsed := time.Duration(quarter * float64(time.Second))
	later := d.Tick(elapsed).(Thin)
	now := d.At(maths.V(r, 0, 0))
	arrived := later.At(maths.V(0, 0, -r))
	if moved := later.At(maths.V(r, 0, 0)); now == moved {
		t.Errorf("the disc did not move: %v", now)
	}
	if math.Abs(arrived.Luminance()-now.Luminance()) > 1e-6*math.Max(1, now.Luminance()) {
		t.Errorf("the streak at +X is %v; a quarter turn on, at -Z, it is %v", now, arrived)
	}
}

// TestAThinDiscAtNoughtDoesNotWind
//
//	tests: Thin.Tick
//	behaviour: a disc ticked by no time is where it was
//	anti-test of: TestAThinDiscWindsWithTime
//	added: 2026-12-10
func TestAThinDiscAtNoughtDoesNotWind(t *testing.T) {
	d := Thin{Inner: 1, Outer: 10, Hot: 6000, Bright: 1, Streaks: 1, Seed: 3, Omega: 1}
	at := maths.V(4, 0, 0)
	if still := d.Tick(0).(Thin).At(at); still != d.At(at) {
		t.Errorf("at nought the disc moved: %v vs %v", still, d.At(at))
	}
}
