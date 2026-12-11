package texture

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestACoverWithReliefInItsBaseOrALayerHasRelief
//
//	tests: Cover.HasRelief
//	behaviour: a cover whose base mottle, or whose layer's mottle, has relief says it has relief
//	anti-test of: TestACoverWithNoReliefHasNone
//	added: 2026-12-10
func TestACoverWithReliefInItsBaseOrALayerHasRelief(t *testing.T) {
	all := NewRange(math.Inf(-1), math.Inf(1), 1)
	relief := Mottle{Span: 1, ReliefM: 0.1}
	base := NewCover(coveredGrass, 0).WithMottle(relief, maths.Vec{})
	layered := NewCover(coveredGrass, 0).
		OverMottle(coveredSand, all, all, relief)
	if !base.HasRelief() || !layered.HasRelief() {
		t.Errorf("relief in the base %v, in a layer %v; want both",
			base.HasRelief(), layered.HasRelief())
	}
}

// TestACoverWithNoReliefHasNone
//
//	tests: Cover.HasRelief
//	behaviour: a cover with no mottle, or with mottles of no relief, says it has none
//	anti-test of: TestACoverWithReliefInItsBaseOrALayerHasRelief
//	added: 2026-12-10
func TestACoverWithNoReliefHasNone(t *testing.T) {
	all := NewRange(math.Inf(-1), math.Inf(1), 1)
	flat := Mottle{Span: 1}
	for name, cover := range map[string]Cover{
		"plain": NewCover(coveredGrass, 0),
		"flat base": NewCover(coveredGrass, 0).
			WithMottle(flat, maths.Vec{}),
		"flat layer": NewCover(coveredGrass, 0).
			OverMottle(coveredSand, all, all, flat),
	} {
		if cover.HasRelief() {
			t.Errorf("the %s cover says it has relief", name)
		}
	}
}

// TestAReliefWithNoSpanHasNoSlope
//
//	tests: Cover.FinishAt
//	behaviour: a mottle that asks for relief but has no span perturbs no normal
//	anti-test of: TestAReliefWithASpanHasASlope
//	added: 2026-12-10
func TestAReliefWithNoSpanHasNoSlope(t *testing.T) {
	spanless := NewCover(coveredGrass, 0).
		WithMottle(Mottle{ReliefM: 0.1}, maths.Vec{})
	if slope, _ := spanless.FinishAt(maths.V(1, 0, 1), 0); slope != (maths.Vec{}) {
		t.Errorf("a mottle of no span has the slope %v", slope)
	}
}

// TestAReliefWithASpanHasASlope
//
//	tests: Cover.FinishAt
//	behaviour: the same relief with a span of a metre perturbs the normal at a near pixel
//	anti-test of: TestAReliefWithNoSpanHasNoSlope
//	added: 2026-12-10
func TestAReliefWithASpanHasASlope(t *testing.T) {
	spanned := NewCover(coveredGrass, 0).
		WithMottle(Mottle{Span: 1, ReliefM: 0.1}, maths.Vec{})
	if slope, _ := spanned.FinishAt(maths.V(1.3, 0, 1.7), 0); slope == (maths.Vec{}) {
		t.Error("a mottle with a span and a relief has no slope")
	}
}

// TestAStripLongerThanTheCellsHoldsIsStillACover
//
//	tests: Cover.OverStrips
//	behaviour: a ground strip two kilometres long covers its own centre line with its colour
//	anti-test of: TestGroundBesideOrBeyondALongStripIsTheBase
//	added: 2026-12-10
func TestAStripLongerThanTheCellsHoldsIsStillACover(t *testing.T) {
	all := NewRange(math.Inf(-1), math.Inf(1), 1)
	cover := NewCover(coveredGrass, 0).OverStrips(coveredSand, all, all,
		Mottle{}, []GroundStrip{{From: maths.Vec{}, To: maths.V(2000, 0, 0),
			Width: 2}})
	for _, along := range []float64{0, 700, 1400, 2000} {
		if got := cover.At(maths.V(along, 0, 0)); !sameLight(got, coveredSand) {
			t.Errorf("%g m along the strip the cover is %v; want sand", along, got)
		}
	}
}

// TestGroundBesideOrBeyondALongStripIsTheBase
//
//	tests: Cover.OverStrips
//	behaviour: ground a few metres beside a long strip, or past either end, is the base colour
//	anti-test of: TestAStripLongerThanTheCellsHoldsIsStillACover
//	added: 2026-12-10
func TestGroundBesideOrBeyondALongStripIsTheBase(t *testing.T) {
	all := NewRange(math.Inf(-1), math.Inf(1), 1)
	cover := NewCover(coveredGrass, 0).OverStrips(coveredSand, all, all,
		Mottle{}, []GroundStrip{{From: maths.Vec{}, To: maths.V(2000, 0, 0),
			Width: 2}})
	for _, point := range []maths.Vec{maths.V(1000, 0, 6), maths.V(1000, 0, -6),
		maths.V(2010, 0, 0), maths.V(-10, 0, 0)} {
		if got := cover.At(point); !sameLight(got, coveredGrass) {
			t.Errorf("at %v the cover is %v; want grass", point, got)
		}
	}
}

// TestAskingForANumberThePickedFileLacksStopsAndSaysWhich
//
//	tests: pickedNumber
//	behaviour: a name the picked numbers file does not hold stops the program with a message that names it
//	anti-test of: TestAPickedNumberTheFileHoldsIsGiven
//	added: 2026-12-10
func TestAskingForANumberThePickedFileLacksStopsAndSaysWhich(t *testing.T) {
	const missing = "no-such-picked-number"
	defer func() {
		if said := fmt.Sprint(recover()); !strings.Contains(said, missing) {
			t.Errorf("the stop said %q; want it to name %s", said, missing)
		}
	}()
	pickedNumber(missing)
	t.Error("a missing name did not stop the program")
}

// TestAPickedNumberTheFileHoldsIsGiven
//
//	tests: pickedNumber
//	behaviour: a name the picked numbers file holds gives its number
//	anti-test of: TestAskingForANumberThePickedFileLacksStopsAndSaysWhich
//	added: 2026-12-10
func TestAPickedNumberTheFileHoldsIsGiven(t *testing.T) {
	if got := pickedNumber("spot-detail-scale"); !(got > 0) || math.IsInf(got, 0) {
		t.Errorf("the picked scale is %v; want a finite number above nought", got)
	}
}

// TestATiledOfNoLinesWithinIsItsTilePaintAtAnyDistance
//
//	tests: Tiled.Within
//	behaviour: a tiled surface with no lines, or no paints, is as At gives it however wide the pixel
//	anti-test of: TestATiledOfLinesWithinFadesToTheAverageFarOff
//	added: 2026-12-10
func TestATiledOfNoLinesWithinIsItsTilePaintAtAnyDistance(t *testing.T) {
	paint := maths.RGB(0.8, 0.4, 0.2)
	plain := Tiled{Tiling: oneTileEdge(t, 1, 0.03), Paints: flatPaint(t, paint)}
	if got := plain.Within(maths.Up, 100); !near(got, paint) {
		t.Errorf("no lines gave %v far off; want the tile's paint %v", got, paint)
	}
	if got, want := (Tiled{}).Within(maths.Up, 100), (Tiled{}).At(maths.Up); got != want {
		t.Errorf("no paints gave %v; want %v", got, want)
	}
}

// TestATiledOfLinesWithinFadesToTheAverageFarOff
//
//	tests: Tiled.Within
//	behaviour: a tiled surface with lines, seen by a wide pixel, is its paint less the share its lines cover
//	anti-test of: TestATiledOfNoLinesWithinIsItsTilePaintAtAnyDistance
//	added: 2026-12-10
//
// Held in full: a tiled surface with lines, seen by a wide pixel, is its paint
// less the share its lines cover on average.
func TestATiledOfLinesWithinFadesToTheAverageFarOff(t *testing.T) {
	paint := maths.RGB(0.8, 0.4, 0.2)
	lined := Tiled{Tiling: oneTileEdge(t, 1, 0.03), Paints: flatPaint(t, paint),
		Lines: 1}
	// A line of no width is six hundredths of the spacing, and covers two
	// widths of itself a spacing: twelve hundredths.
	if got := lined.Within(maths.Up, 100); !near(got, paint.Scale(0.88)) {
		t.Errorf("far off the lined surface is %v; want %v", got,
			paint.Scale(0.88))
	}
}

// TestASwirlWithDetailBreaksUpItsTint
//
//	tests: Spot.swirl
//	behaviour: a spot with detail takes less tint than the same spot without it at places, and never more
//	anti-test of: TestASwirlWithNoDetailIsTheSmoothTint
//	added: 2026-12-10
func TestASwirlWithDetailBreaksUpItsTint(t *testing.T) {
	smooth, broken := 0, 0
	for seed := 1; seed <= 8; seed++ {
		plain := Spot{Lat: 0.6, Lon: 1, Size: 0.5, Stretch: 2, Turn: 1.5,
			Paint: stormPaint, Seed: uint64(seed)}
		streaked := plain
		streaked.Detail = 1
		_, _, _, flat := plain.swirl(0.9, 1.5, maths.Light{}, 0)
		_, _, _, with := streaked.swirl(0.9, 1.5, maths.Light{}, 0)
		switch {
		case with > flat+1e-12:
			t.Errorf("seed %d: detail raised the tint from %g to %g", seed, flat, with)
		case with < flat-1e-12:
			broken++
		default:
			smooth++
		}
	}
	if broken == 0 {
		t.Errorf("detail never broke the tint up in 8 seeds (%d unchanged)", smooth)
	}
}

// TestASwirlWithNoDetailIsTheSmoothTint
//
//	tests: Spot.swirl
//	behaviour: a spot with no detail, or a negative detail, takes the smooth tint whatever its seed
//	anti-test of: TestASwirlWithDetailBreaksUpItsTint
//	added: 2026-12-10
func TestASwirlWithNoDetailIsTheSmoothTint(t *testing.T) {
	for _, detail := range []float64{0, -1} {
		var tints []float64
		for seed := 1; seed <= 3; seed++ {
			spot := Spot{Lat: 0.6, Lon: 1, Size: 0.5, Stretch: 2, Turn: 1.5,
				Paint: stormPaint, Seed: uint64(seed), Detail: detail}
			_, _, _, tint := spot.swirl(0.9, 1.5, maths.Light{}, 0)
			tints = append(tints, tint)
		}
		if tints[0] != tints[1] || tints[1] != tints[2] {
			t.Errorf("detail %g gave tints %v that depend on the seed", detail, tints)
		}
	}
}
