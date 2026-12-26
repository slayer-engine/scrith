package wake

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// parabolic is a hull whose sections are parabolas and whose waterline is a
// parabola to a power, with straight topsides a metre high. To the power of
// one, a tenth as broad as long and a sixteenth as deep, it is Wigley's.
func parabolic(long, broad, deep, power float64) []Face {
	const along, down = 80, 16
	at := func(index, level int, side float64) maths.Vec {
		share := 2*float64(index)/along - 1
		under := float64(level) / down
		half := broad / 2 * math.Pow(1-share*share, power) *
			(1 - under*under)
		return maths.V(share*long/2, -deep*under, side*half)
	}
	top := maths.V(0, 1, 0)
	var faces []Face
	for index := range along {
		for _, side := range [...]float64{-1, 1} {
			for level := range down {
				faces = append(faces, quad(at(index, level, side),
					at(index+1, level, side), at(index+1, level+1, side),
					at(index, level+1, side))...)
			}
			one, other := at(index, 0, side), at(index+1, 0, side)
			faces = append(faces, quad(one, other, other.Add(top),
				one.Add(top))...)
		}
	}
	return faces
}

// behind is how high the water stands far behind a body at a speed, as a
// share of what theory alone gives there: the least and the most of it.
func behind(t *testing.T, body *Body, speed float64) (worn Worn, least,
	most float64) {
	t.Helper()
	raised, err := body.Raise(speed, Water{})
	if err != nil {
		t.Fatal(err)
	}
	planned := windowsOver(body.wet)
	window, finest := planned[0], planned[len(planned)-1].Step
	grid := planOver(body.wet, finest/finer)
	heights, err := window.heights(body.layers(grid, finest), grid,
		going{speed: speed}, 0)
	if err != nil {
		t.Fatal(err)
	}
	theory := &Raised{windows: []*Window{window.of(heights)}}
	least, most = math.Inf(1), math.Inf(-1)
	for back := 70.0; back < 110; back++ {
		whole := theory.At(-back, 0.2*back).Height
		if math.Abs(whole) > 0.01 {
			share := raised.At(-back, 0.2*back).Height / whole
			least, most = math.Min(least, share), math.Max(most, share)
		}
	}
	return raised.Worn(), least, most
}

// TestWavesBehindAFullHullStandAsTowed
//
//	tests: Body.raise, Body.worn, Worn.left, Window.mended, Raised.Worn
//	behaviour: behind a hull full as a yacht, the towed share of theory's
//	anti-test of: TestAThinHullKeepsTheorysWaves
//	added: 2026-12-23
func TestWavesBehindAFullHullStandAsTowed(t *testing.T) {
	const long, froude = 10, 0.4
	body := bodyOf(t, parabolic(long, long/3.17, long/3.17/3.99, 1.7))
	worn, least, most := behind(t, body, froude*math.Sqrt(gravity*long))
	if !worn.Towed || math.Abs(worn.Froude-froude) > 0.003 ||
		math.Abs(worn.Fullness-0.0094) > 0.0002 ||
		math.Abs(worn.Share-0.551) > 0.004 {
		t.Errorf("the hull is taken for %+v", worn)
	}
	if least < worn.Share-0.01 || most > worn.Share+0.01 {
		t.Errorf("behind it stand %.3f to %.3f of theory's waves, not %.3f",
			least, most, worn.Share)
	}
}

// TestAThinHullKeepsTheorysWaves
//
//	tests: Body.raise, Body.worn, Worn.left, wornBy
//	behaviour: behind Wigley's thin hull the waves are theory's own
//	anti-test of: TestWavesBehindAFullHullStandAsTowed
//	added: 2026-12-23
func TestAThinHullKeepsTheorysWaves(t *testing.T) {
	const long = 10
	body := bodyOf(t, parabolic(long, long/10.0, long/16.0, 1))
	worn, least, most := behind(t, body, 0.4*math.Sqrt(gravity*long))
	if worn.Share != 1 || !worn.Towed ||
		math.Abs(worn.Fullness-0.00278) > 0.0001 {
		t.Errorf("the hull is taken for %+v", worn)
	}
	if least < 0.99 || most > 1.01 {
		t.Errorf("behind it stand %.3f to %.3f of theory's waves", least,
			most)
	}
}

// TestShareIsWhatWasTowed
//
//	tests: wornBy, shareAt, passed, Worn.String
//	behaviour: at each speed and fullness towed it is the table's own
//	anti-test of: TestShareIsHeldWhereNothingWasTowed
//	added: 2026-12-23
func TestShareIsWhatWasTowed(t *testing.T) {
	for _, row := range towing {
		for index, full := range fullness {
			got := wornBy(row.froude, full)
			if math.Abs(got.Share-row.share[index]) > 1e-12 || !got.Towed {
				t.Errorf("at Froude %.2f and %.4f full it is %+v",
					row.froude, full, got)
			}
		}
	}
	if got := wornBy(0.425, 0.00755).Share; got < 0.64 || got > 0.68 {
		t.Errorf("between two speeds and two hulls it is %.3f", got)
	}
	if said := wornBy(0.4, 0.0091).String(); !strings.Contains(said,
		"0.55 of thin-ship theory's, as towed") {
		t.Errorf("it says %q", said)
	}
}

// TestShareIsHeldWhereNothingWasTowed
//
//	tests: wornBy, passed, Worn.String
//	behaviour: past the ends of the table it holds, and says none was towed
//	anti-test of: TestShareIsWhatWasTowed
//	added: 2026-12-23
func TestShareIsHeldWhereNothingWasTowed(t *testing.T) {
	last := len(fullness) - 1
	for name, each := range map[string]struct {
		froude, full, share float64
	}{"faster": {3, fullness[last], towing[4].share[last]},
		"slower": {0.05, fullness[last], towing[0].share[last]},
		"fuller": {0.3, 0.05, towing[1].share[last]}} {
		got := wornBy(each.froude, each.full)
		if got.Towed || math.Abs(got.Share-each.share) > 1e-12 {
			t.Errorf("%s: %+v", name, got)
		}
	}
	if got := wornBy(3, 0.001); !got.Towed || got.Share != 1 {
		t.Errorf("a thin hull, faster than any was towed, is %+v", got)
	}
	for want, worn := range map[string]Worn{"no tank here towed": wornBy(3,
		0.01), "theory's own": wornBy(3, 0.001), "raises no waves": {}} {
		if said := worn.String(); !strings.Contains(said, want) {
			t.Errorf("%+v says %q", worn, said)
		}
	}
}
