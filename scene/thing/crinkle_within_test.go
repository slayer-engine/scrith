package thing

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The csv table of pixel widths the fading test tries, narrowest first.
const crinkleWithinPixelsFile = "testdata/crinkle-within-pixels.csv"

// crinkleWithinNearest is the largest tilt, in radians, that wrinkles
// show to a pixel a millimetre across anywhere on the first grid.
func crinkleWithinNearest(t *testing.T) float64 {
	t.Helper()
	up, look := crinkleUp(), crinkleLook(t)
	wrinkles := crinkleWrinkles(t)
	columns := pickedCount(t, "crinkle-columns")
	nearPixel := picked(t, "crinkle-within-near-pixel")
	var near float64
	for i := range pickedCount(t, "crinkle-places") {
		point := crinklePoint(t, i, columns)
		seen := wrinkles.CrinkledWithin(point, up, look, nearPixel)
		near = math.Max(near, crinkleTilt(seen, up))
	}
	return near
}

// TestANearWallIsStillWrinkled
//
//	tests: Crinkle.CrinkledWithin
//	behaviour: a pixel a millimetre across still sees wrinkles tilt a face
//	added: 2026-11-19
func TestANearWallIsStillWrinkled(t *testing.T) {
	near := crinkleWithinNearest(t)
	if !(near > picked(t, "crinkle-within-near-tilt")) {
		t.Errorf("near, the wrinkles tilt a face by only %v radians", near)
	}
}

// TestAFarWallIsFlat
//
//	tests: Crinkle.CrinkledWithin
//	behaviour: a pixel a metre across sees a flat face for centimetre wrinkles
//	anti-test of: TestANearWallIsStillWrinkled
//	added: 2026-11-19
func TestAFarWallIsFlat(t *testing.T) {
	up, look := crinkleUp(), crinkleLook(t)
	wrinkles := crinkleWrinkles(t)
	columns := pickedCount(t, "crinkle-columns")
	farPixel := picked(t, "crinkle-within-far-pixel")
	for i := range pickedCount(t, "crinkle-places") {
		point := crinklePoint(t, i, columns)
		if far := wrinkles.CrinkledWithin(point, up, look, farPixel); far != up {
			t.Fatalf("a pixel of a metre sees wrinkles of 5 cm: %v", far)
		}
	}
}

// crinkleWithinTilts is the tilt at the fading point, in radians, for each
// pixel of the table, narrowest first.
func crinkleWithinTilts(t *testing.T) []float64 {
	t.Helper()
	up, look := crinkleUp(), crinkleLook(t)
	wrinkles := crinkleWrinkles(t)
	point := maths.V(picked(t, "crinkle-within-point-x"), nought,
		picked(t, "crinkle-within-point-z"))
	tilts := []float64{}
	for _, pixel := range crinkleColumn(t, crinkleWithinPixelsFile, "pixel") {
		faded := wrinkles.CrinkledWithin(point, up, look, pixel)
		tilts = append(tilts, crinkleTilt(faded, up))
	}
	return tilts
}

// TestAPixelBetweenFadesTheTiltAndNeverReversesIt
//
//	tests: Crinkle.CrinkledWithin
//	behaviour: a wider pixel never tilts a face more than a narrower one
//	added: 2026-11-19
//
// As a pixel widens the wrinkles fade, so a wider pixel never tilts a
// face more than a narrower one, and the fade never turns it the other
// way.
func TestAPixelBetweenFadesTheTiltAndNeverReversesIt(t *testing.T) {
	tilts := crinkleWithinTilts(t)
	tolerance := picked(t, "crinkle-within-fade-tolerance")
	for index := unity; index < len(tilts); index++ {
		if tilts[index] > tilts[index-unity]+tolerance {
			t.Errorf("a wider pixel tilts more: %v", tilts)
		}
	}
}

// TestALoneRayIsTiltedAndAPixelAsWideAsAWrinkleIsNot
//
//	tests: Crinkle.CrinkledWithin
//	behaviour: a lone ray is tilted where a pixel as wide as a wrinkle is flat
//	anti-test of: TestAPixelBetweenFadesTheTiltAndNeverReversesIt
//	added: 2026-12-10
func TestALoneRayIsTiltedAndAPixelAsWideAsAWrinkleIsNot(t *testing.T) {
	tilts := crinkleWithinTilts(t)
	lone, widest := tilts[nought], tilts[len(tilts)-unity]
	if !(lone > widest) || widest > picked(t, "crinkle-within-fade-tolerance") {
		t.Errorf("lone ray tilts %v, the widest pixel %v", lone, widest)
	}
}
