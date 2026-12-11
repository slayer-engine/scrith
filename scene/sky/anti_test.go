package sky

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
	"github.com/slayer-engine/scrith/scene/sky/skymock"
	"go.uber.org/mock/gomock"
)

// TestAnUpOnItsSideLeavesTheOldUpAtTheHorizon
//
//	tests: Gradient.Light
//	behaviour: with up turned to x, the old up is level, so the horizon
//	anti-test of: TestUpCanMove
//	added: 2026-12-10
func TestAnUpOnItsSideLeavesTheOldUpAtTheHorizon(t *testing.T) {
	tipped := g
	tipped.Up = maths.V(1, 0, 0)
	if got := tipped.Light(maths.V(0, 5, 0)); !near(got, g.Horizon, 1e-12) {
		t.Errorf("along the old up it is %v, want the horizon %v", got, g.Horizon)
	}
}

// TestACloudlessSkyIsItsBase
//
//	tests: Clouded.Light
//	behaviour: a clouded sky with no puffs is its base sky, even where a puff would be
//	anti-test of: TestCloudedGradientIsLocalToItsPuff
//	added: 2026-12-10
func TestACloudlessSkyIsItsBase(t *testing.T) {
	puff := NewPuff(30*maths.Degree, 18*maths.Degree, 6*maths.Degree, 31)
	clouded := Clouded{Base: g}
	if got, want := clouded.Light(puff.centre), g.Light(puff.centre); got != want {
		t.Errorf("with no puff the sky is %v, want the base %v", got, want)
	}
}

// TestAHeightIsNotTheNeighbouringBit
//
//	tests: Gradient.Light
//	behaviour: the ramp at 45 degrees is exactly root a half, not either neighbouring number
//	anti-test of: TestAHeightToTheLastBit
//	added: 2026-12-10
//
// The neighbours are the numbers on either side of root a half.
func TestAHeightIsNotTheNeighbouringBit(t *testing.T) {
	diagonal := math.Sqrt2 / 2
	got := ramp.Light(maths.V(3, 3, 0)).R
	if got != diagonal {
		t.Fatalf("the ramp at 45 degrees is %v, want %v", got, diagonal)
	}
	for _, other := range []float64{math.Nextafter(diagonal, 1),
		math.Nextafter(diagonal, 0)} {
		if got == other {
			t.Errorf("the ramp at 45 degrees is %v, the neighbour %v", got, other)
		}
	}
}

// TestAnUpOfAnotherWayIsNotTheSameUp
//
//	tests: Gradient.Light
//	behaviour: an up too long to measure along x leaves straight along y at the horizon, not the zenith
//	anti-test of: TestAnUpTooLongIsTheSameUp
//	added: 2026-12-10
func TestAnUpOfAnotherWayIsNotTheSameUp(t *testing.T) {
	sideways := ramp
	sideways.Up = maths.V(1e250, 0, 0)
	got, upright := sideways.Light(maths.V(0, 1, 0)), ramp.Light(maths.V(0, 1, 0))
	if got == upright || !near(got, ramp.Horizon, 1e-15) {
		t.Errorf("along y an up along x gives %v; an up along y gives %v", got, upright)
	}
}

// TestAGradientNotCompressedStillBlendsAtEightDegrees
//
//	tests: Gradient.Light
//	behaviour: without a zenith altitude, eight degrees up is neither the horizon nor the zenith
//	anti-test of: TestGradientCanConcentrateItsColourNearTheHorizon
//	added: 2026-12-10
func TestAGradientNotCompressedStillBlendsAtEightDegrees(t *testing.T) {
	horizon, zenith := maths.RGB(0.7, 0.2, 0.05), maths.RGB(0.05, 0.1, 0.25)
	plain := Gradient{Horizon: horizon, Zenith: zenith}
	angle := 8 * maths.Degree
	got := plain.Light(maths.V(math.Cos(angle), math.Sin(angle), 0))
	if got == horizon || got == zenith {
		t.Errorf("eight degrees up is %v, an end of the blend", got)
	}
}

// TestTheGradientBlendsBySineNotByAngle
//
//	tests: Gradient.Light
//	behaviour: at 30 degrees up the blend is a half, not the third an even blend by angle gives
//	anti-test of: TestTheGradientBlendsByTheSine
//	added: 2026-12-10
//
// The sine of 30 degrees is a half, where 30 of 90 degrees is a third.
func TestTheGradientBlendsBySineNotByAngle(t *testing.T) {
	angle := 30 * maths.Degree
	got := ramp.Light(maths.V(math.Cos(angle), math.Sin(angle), 0)).R
	if !near(maths.Grey(got), maths.Grey(0.5), 1e-12) {
		t.Errorf("at 30 degrees the ramp is %v, want a half", got)
	}
	if near(maths.Grey(got), maths.Grey(1.0/3), 1e-3) {
		t.Errorf("at 30 degrees the ramp is %v, the blend by angle", got)
	}
}

// TestAWayThatPointsSomewhereIsNumbersInEveryPart
//
//	tests: Sky
//	behaviour: a way with a direction gives a number in every part, for every kind of sky
//	anti-test of: TestAWayThatPointsNowhereIsNoNumberInEveryPart
//	added: 2026-12-10
func TestAWayThatPointsSomewhereIsNumbersInEveryPart(t *testing.T) {
	for name, sky := range someSkies() {
		got := sky.Light(maths.V(1, 2, 3))
		if math.IsNaN(got.R) || math.IsNaN(got.G) || math.IsNaN(got.B) {
			t.Errorf("%s toward (1, 2, 3) is %v", name, got)
		}
	}
}

// TestTinyWaysAlongDifferentAxesAreDifferentDirections
//
//	tests: Gradient.Light
//	behaviour: 5e-324 along y is the zenith and along x the horizon, not one and the same
//	anti-test of: TestAWayAsSmallAsANumberGetsIsADirection
//	added: 2026-12-10
func TestTinyWaysAlongDifferentAxesAreDifferentDirections(t *testing.T) {
	up, level := g.Light(maths.V(0, 5e-324, 0)), g.Light(maths.V(5e-324, 0, 0))
	if up == level {
		t.Errorf("tiny ways along y and x are both %v", up)
	}
}

// TestATurnedWayIsADifferentLight
//
//	tests: Gradient.Light
//	behaviour: doubling a way keeps its light, but tipping it toward the zenith does not
//	anti-test of: TestALightIsTheSameAtEveryPowerOfTwoOfAWay
//	added: 2026-12-10
func TestATurnedWayIsADifferentLight(t *testing.T) {
	way := maths.V(1, 1, 0)
	if ramp.Light(way) != ramp.Light(way.Scale(2)) {
		t.Errorf("a doubled way gave a different light")
	}
	if ramp.Light(way) == ramp.Light(maths.V(1, 2, 0)) {
		t.Errorf("a way tipped up gave the same light")
	}
}

// TestALevelWayAtAnySizeIsTheHorizon
//
//	tests: Gradient.Light
//	behaviour: a level way along z at 1e200, 1e-200 or 1 is the horizon, not the zenith
//	anti-test of: TestADirectionAtAnySizeAndNoneAtAll
//	added: 2026-12-10
func TestALevelWayAtAnySizeIsTheHorizon(t *testing.T) {
	for _, size := range []float64{1e200, 1e-200, 1} {
		if got := g.Light(maths.V(0, 0, size)); !near(got, g.Horizon, 1e-12) {
			t.Errorf("level at %v is %v, want the horizon %v", size, got, g.Horizon)
		}
	}
}

// TestHexedOfASkyIsNotNothing
//
//	tests: Hexed.Light
//	behaviour: a hexed sky with a sky and a tiling is the sky's light, not the dark
//	anti-test of: TestHexedNothingIsNothing
//	added: 2026-12-10
func TestHexedOfASkyIsNotNothing(t *testing.T) {
	if got := hexed.Light(maths.Up); got == (maths.Light{}) {
		t.Errorf("a hexed sky of a gradient gave the dark straight up")
	}
}

// TestHexedOffTheMiddleIsNotTheSkyThere
//
//	tests: Hexed.Light
//	behaviour: off a tile's middle the hexed sky is the tile's flat colour, not the sky there
//	anti-test of: TestHexedWithNoTilingIsTheSkyItself
//	added: 2026-12-10
func TestHexedOffTheMiddleIsNotTheSkyThere(t *testing.T) {
	tl := hexes.Sphere{Splits: 6}
	tile := tl.Tiles()[0]
	middle := tl.Centre(tile)
	off := middle.Add(maths.V(0.001, 0.0007, -0.0004)).Unit()
	if tl.Nearest(off) != tile || g.Light(off) == g.Light(middle) {
		t.Fatalf("the off point is not in the tile or has the middle's light")
	}
	if got := (Hexed{Of: g, Tiling: tl}).Light(off); got == g.Light(off) {
		t.Errorf("off the middle the hexed sky is the true sky %v", got)
	}
}

// TestHexedAsksOnlyForTheMiddleOffTheMiddle
//
//	tests: Hexed.Light
//	behaviour: a point inside a tile asks the sky once, for the tile's middle and nothing else
//	anti-test of: TestHexedAsksTheSkyOnceInsideATile
//	added: 2026-12-10
func TestHexedAsksOnlyForTheMiddleOffTheMiddle(t *testing.T) {
	tl := hexes.Sphere{Splits: 6}
	tile := tl.Tiles()[0]
	middle := tl.Centre(tile)
	off := middle.Add(maths.V(0.001, 0.0007, -0.0004)).Unit()
	if tl.Nearest(off) != tile {
		t.Fatal("the off point is not in the tile")
	}
	strict := skymock.NewMockSky(gomock.NewController(t))
	strict.EXPECT().Light(middle).Return(maths.Grey(1)).Times(1)
	(Hexed{Of: strict, Tiling: tl}).Light(off)
}

// TestAGreaterShareLightsMoreOfTheSky
//
//	tests: Stars.Light
//	behaviour: nine tenths of the tiles holding a star lights far more directions than a tenth
//	anti-test of: TestStars
//	added: 2026-12-10
func TestAGreaterShareLightsMoreOfTheSky(t *testing.T) {
	few := Stars{Seed: 1, Share: 0.1, Size: 0.3}
	many := Stars{Seed: 1, Share: 0.9, Size: 0.3}
	litFew, litMany := 0, 0
	for k := range 20000 {
		d := maths.V(math.Sin(float64(k)), math.Cos(float64(k)*1.7),
			math.Sin(float64(k)*0.3)).Unit()
		if few.Light(d) != (maths.Light{}) {
			litFew++
		}
		if many.Light(d) != (maths.Light{}) {
			litMany++
		}
	}
	if litMany < 2*litFew {
		t.Errorf("a share of 0.9 lit %d, a share of 0.1 lit %d", litMany, litFew)
	}
}

// TestALookAwayFromTheOnlyStarIsTheDark
//
//	tests: Catalogue.Light
//	behaviour: ninety degrees round from the only star, the sky is the dark and nothing more
//	anti-test of: TestACatalogueShowsAStarWhereItIs
//	added: 2026-12-10
func TestALookAwayFromTheOnlyStarIsTheDark(t *testing.T) {
	made, err := NewCatalogue([]Star{{way(40, 10), starlight}}, starSize, faint)
	if err != nil {
		t.Fatal(err)
	}
	if got := made.Light(way(130, 10)); !sameLight(got, faint) {
		t.Errorf("away from the star the sky is %+v, want the dark", got)
	}
}

// TestAPoleStarIsNotSeenFromTheEquator
//
//	tests: Catalogue.Light
//	behaviour: a star at the north pole and one at the south are not seen from the equator
//	anti-test of: TestACatalogueFindsStarsAcrossItsSeams
//	added: 2026-12-10
func TestAPoleStarIsNotSeenFromTheEquator(t *testing.T) {
	made, err := NewCatalogue([]Star{{way(0, 90), starlight},
		{way(10, -89.95), starlight}}, starSize, faint)
	if err != nil {
		t.Fatal(err)
	}
	for _, toward := range []maths.Vec{way(0, 0), way(90, 0), way(180, 0)} {
		if got := made.Light(toward); !sameLight(got, faint) {
			t.Errorf("toward %v the sky is %+v, want the dark", toward, got)
		}
	}
}

// TestALookBetweenTwoStarsIsTheDarkNotASum
//
//	tests: Catalogue.Light
//	behaviour: midway between two far-apart stars the sky is the dark, no light added off a disc
//	anti-test of: TestACatalogueIsTheSumOfItsStars
//	added: 2026-12-10
//
// No star's light is added where its disc is not.
func TestALookBetweenTwoStarsIsTheDarkNotASum(t *testing.T) {
	made, err := NewCatalogue([]Star{{way(0, 0), starlight},
		{way(90, 0), starlight}}, starSize, faint)
	if err != nil {
		t.Fatal(err)
	}
	if got := made.Light(way(45, 0)); !sameLight(got, faint) {
		t.Errorf("between the stars the sky is %+v, want the dark", got)
	}
}

// TestACatalogueThatCanBeDrawnIsMade
//
//	tests: NewCatalogue
//	behaviour: a star with a way and a light, and a size up to a degree, make a catalogue of one
//	anti-test of: TestACatalogueThatCannotBeDrawnIsRefused
//	added: 2026-12-10
func TestACatalogueThatCanBeDrawnIsMade(t *testing.T) {
	for _, size := range []float64{starSize, aDegree} {
		made, err := NewCatalogue([]Star{{way(0, 0), starlight}}, size, faint)
		if err != nil || made.Count() != 1 {
			t.Errorf("a size of %v: %v stars, %v", size, made, err)
		}
	}
}

// TestACatalogueRefusesAStarOfEndlessLight
//
//	tests: NewCatalogue
//	behaviour: a star whose light is endless is refused, as one of no number is
//	anti-test of: TestACatalogueTakesAnyLengthOfWayAndNoInfinity
//	added: 2026-12-10
func TestACatalogueRefusesAStarOfEndlessLight(t *testing.T) {
	endless := maths.RGB(math.Inf(1), 0, 0)
	if _, err := NewCatalogue([]Star{{way(0, 0), endless}}, starSize, faint); err == nil {
		t.Error("a star of endless light was drawn")
	}
}

// TestAStarsSecondsAreNotItsOtherSeconds
//
//	tests: BrightStars
//	behaviour: lines differing only in arc seconds, 58 and 8, read to ways more than 1e-4 apart
//	anti-test of: TestABrightStarsMinutesAndSecondsAreRead
//	added: 2026-12-10
func TestAStarsSecondsAreNotItsOtherSeconds(t *testing.T) {
	var ways []maths.Vec
	for _, seconds := range []int{58, 8} {
		line := brightLine(6, 45, 8.9, "-", 16, 42, seconds, "-1.46")
		stars, err := BrightStars(strings.NewReader(line), maths.Grey(1))
		if err != nil || len(stars) != 1 {
			t.Fatalf("read %d stars, %v", len(stars), err)
		}
		ways = append(ways, stars[0].Toward)
	}
	if off := ways[0].Sub(ways[1]).Len(); off < 1e-4 {
		t.Errorf("seconds of 58 and 8 are only %v apart", off)
	}
}

// TestACellOfTheSouthPoleIsNotTheNorthPoles
//
//	tests: cell
//	behaviour: the south pole and the north pole are in different bands
//	anti-test of: TestACellIsTheBandAndTheSectorAWayLiesIn
//	added: 2026-12-10
func TestACellOfTheSouthPoleIsNotTheNorthPoles(t *testing.T) {
	south, _ := cell(way(0, -90))
	north, _ := cell(way(0, 90))
	if south == north {
		t.Errorf("both poles are in band %d", south)
	}
}

// TestAStarNearAPoleIsNotSeenFarOutsideItsDisc
//
//	tests: Catalogue.Light
//	behaviour: a star a degree wide at 69.5 degrees up is not seen from ten degrees round
//	anti-test of: TestAWideStarNearAPoleIsFoundTwoSectorsOver
//	added: 2026-12-10
//
// Ten degrees round at that height is over three degrees of arc away.
func TestAStarNearAPoleIsNotSeenFarOutsideItsDisc(t *testing.T) {
	made, err := NewCatalogue([]Star{{way(0, 69.5), starlight}}, aDegree, faint)
	if err != nil {
		t.Fatal(err)
	}
	if got := made.Light(way(10, 69.5)); !sameLight(got, faint) {
		t.Errorf("far outside the disc the sky is %+v, want the dark", got)
	}
}

// TestAWayJustOutsideADiscIsTheDark
//
//	tests: Catalogue.Light
//	behaviour: a way a hundredth of the disc's size outside it, on the equator, sees the dark
//	anti-test of: TestAWayOnADiscsEdgeIsInTheDisc
//	added: 2026-12-10
func TestAWayJustOutsideADiscIsTheDark(t *testing.T) {
	made, err := NewCatalogue([]Star{{way(0, 0), starlight}}, aDegree, faint)
	if err != nil {
		t.Fatal(err)
	}
	if got := made.Light(way(1.01, 0)); !sameLight(got, faint) {
		t.Errorf("just outside the disc the sky is %+v, want the dark", got)
	}
}

// TestALineCutShortBeforeItsPlaceIsNoStar
//
//	tests: BrightStars
//	behaviour: a line cut off long before its magnitude holds no star, so a file of them is refused
//	anti-test of: TestABrightStarsLineMayEndAtItsMagnitudeAndItsSecondsBeTens
//	added: 2026-12-10
func TestALineCutShortBeforeItsPlaceIsNoStar(t *testing.T) {
	line := brightLine(6, 45, 8.9, "-", 16, 42, 58, "-1.46")[:70]
	if stars, err := BrightStars(strings.NewReader(line), maths.Grey(1)); err == nil {
		t.Errorf("a line cut at 70 columns gave %d stars", len(stars))
	}
}

// TestAnEmptyFileIsRefusedAndAFileOfStarsIsRead
//
//	tests: BrightStars
//	behaviour: a file of one sound line gives its star, a file of none is refused
//	anti-test of: TestABrightStarFileThatCannotBeReadIsRefused
//	added: 2026-12-10
func TestAnEmptyFileIsRefusedAndAFileOfStarsIsRead(t *testing.T) {
	line := brightLine(7, 30, 15.5, "+", 12, 20, 40, " 1.00")
	stars, err := BrightStars(strings.NewReader(line), maths.Grey(1))
	if err != nil || len(stars) != 1 {
		t.Errorf("a sound line gave %d stars, %v", len(stars), err)
	}
	if _, err := BrightStars(strings.NewReader(""), maths.Grey(1)); err == nil {
		t.Error("an empty file was read")
	}
}

// TestACloudlessTableOfNoSkyIsDarkInEveryCell
//
//	tests: Table.Cells
//	behaviour: a table of no sky has every cell dark, where a flat sky fills each with its light
//	anti-test of: TestCellsAreRowByRowFromNadirAndEveryCellOfAFlatSky
//	added: 2026-12-10
func TestACloudlessTableOfNoSkyIsDarkInEveryCell(t *testing.T) {
	count := 0
	for each := range NewTable(nil).Cells() {
		if each != (maths.Light{}) {
			t.Fatalf("cell %d is %v, want dark", count, each)
		}
		count++
	}
	if count == 0 {
		t.Error("the table had no cells")
	}
}
