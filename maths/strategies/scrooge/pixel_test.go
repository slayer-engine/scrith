package scrooge

import (
	"math"
	"testing"
)

// TestAPixelIsAConeFromTheCameraWidenedByAPixelsAngle
//
//	tests: Pixel
//	behaviour: a pixel's cone starts at the camera with no width and widens by the lens's angle per pixel
//	added: 2026-12-10
func TestAPixelIsAConeFromTheCameraWidenedByAPixelsAngle(t *testing.T) {
	cone := Pixel([3]float64{1, 2, 3}, 0.9, 900)
	if cone.From.X != 1 || cone.From.Y != 2 || cone.From.Z != 3 ||
		cone.Width != 0 || math.Abs(cone.Spread-0.001) > 1e-15 {
		t.Errorf("the pixel is %+v; want a cone from (1, 2, 3) widening 0.001 a metre", cone)
	}
}

// TestAPictureOfNoPixelsHasPixelsThatDoNotWiden
//
//	tests: Pixel
//	behaviour: a picture of no pixels across, or of a negative number, gives a cone that does not widen
//	anti-test of: TestAPixelIsAConeFromTheCameraWidenedByAPixelsAngle
//	added: 2026-12-10
func TestAPictureOfNoPixelsHasPixelsThatDoNotWiden(t *testing.T) {
	for _, across := range []int{0, -5} {
		if cone := Pixel([3]float64{1, 2, 3}, 0.9, across); cone.Spread != 0 {
			t.Errorf("%d pixels across spread %g; want none", across, cone.Spread)
		}
	}
}
