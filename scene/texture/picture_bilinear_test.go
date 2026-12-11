package texture

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// grid is a picture of four columns by four rows, made by hand so that
// bilinear sampling can be worked on paper. a pixel at column x and row
// y is 3x red, 3y green and 1+x+y blue, as values out of 255.
//
// every value is 9 or less, under the 10 where the srgb curve is still
// the straight stretch c/12.92 (10/255 is 0.0392, the bend is at
// 0.04045). so a pixel's light is v/255/12.92, and light between pixels
// is light between values.
//
// a place between pixels reads off the three formulas, x and y being
// pixels from the centre of the first.
func grid() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{uint8(3 * x), uint8(3 * y), uint8(1 + x + y), 255})
		}
	}
	return img
}

// linear is the light of a pixel value v, in the straight stretch of the
// srgb curve: v of 255, then divided by 12.92.
func linear(value float64) float64 { return value / 255 / 12.92 }

// toward is the direction at a longitude and a latitude, as the package
// reads them: the longitude is the angle from +X toward +Z.
func toward(lon, lat float64) maths.Vec {
	return maths.V(math.Cos(lat)*math.Cos(lon), math.Sin(lat), math.Cos(lat)*math.Sin(lon))
}

// atPlace is the light of the grid at a place x pixels across and y down,
// read off the three formulas of grid.
func atPlace(x, y float64) maths.Light {
	return maths.RGB(linear(3*x), linear(3*y), linear(1+x+y))
}

// TestPictureIsReadAtTheWorkedPlace
//
//	tests: Picture.At
//	behaviour: a direction is read where it falls on the picture: worked places, poles, the wrap, turn and gain
//	anti-test of: TestPictureIsNotReadMirroredFlatOrToTheNearestPixel
//	added: 2026-11-01
//
// A picture is read at the place a direction falls on it: u is the longitude
// over a turn, plus a half, v is a half less the latitude over pi, and the
// place in pixels is u*4 - 0.5 across and v*4 - 0.5 down. The map is
// mirrored: +Z reads to the right of the middle and -Z to the left.
//
// The poles are the first and last rows, held past the edge. A direction
// 1e-160 long has squares in the denormals, where Len is off, so its Unit
// has a Y past 1, which is checked first; the latitude is held to the pole,
// where the arcsine would be no number.
//
// The picture wraps at the back, toward -X: red is (9 + 0) / 2, green the
// middle of rows 1 and 2, and blue half of column 3's 5.5 and column 0's 2.5.
//
// Held in full: a direction is read where it falls on the picture: worked
// places, the pole rows held, a latitude past the pole, the wrap at the back,
// turn added to the longitude, gain scaling and a gain of zero as one.
func TestPictureIsReadAtTheWorkedPlace(t *testing.T) {
	if y := maths.V(0, 1e-160, 0).Unit().Y; !(y > 1) {
		t.Fatalf("the hair of north was meant to measure past 1, and is %v", y)
	}
	pi := math.Pi
	north := maths.RGB(linear(4.5), linear(0), linear(1+1.5+0))
	south := maths.RGB(linear(4.5), linear(9), linear(1+1.5+3))
	back := maths.RGB(linear(4.5), linear(4.5), linear(4))
	slanted := toward(-pi/8, -pi/16)
	plain := maths.RGB(linear(3.75), linear(5.25), linear(4))
	for _, c := range []struct {
		why        string
		turn, gain float64
		d          maths.Vec
		want       maths.Light
	}{
		{"u 0.4375, v 0.5625", 0, 0, toward(-pi/8, -pi/16), atPlace(1.25, 1.75)},
		{"u 0.8125, v 0.4375", 0, 0, toward(5*pi/8, pi/16), atPlace(2.75, 1.25)},
		{"u 0.6875, v 0.6875", 0, 0, toward(3*pi/8, -3*pi/16), atPlace(2.25, 2.25)},
		{"+Z, u 0.75", 0, 0, toward(pi/2, 0), atPlace(2.5, 1.5)},
		{"-Z, u 0.25", 0, 0, toward(-pi/2, 0), atPlace(0.5, 1.5)},
		{"+X, u 0.5", 0, 0, maths.XAxis, atPlace(1.5, 1.5)},
		{"a long way out", 0, 0, toward(-pi/8, -pi/16).Scale(40), atPlace(1.25, 1.75)},
		{"the north pole", 0, 0, maths.V(0, 1, 0), north},
		{"the north pole, far", 0, 0, maths.V(0, 7, 0), north},
		{"the south pole", 0, 0, maths.V(0, -1, 0), south},
		{"the south pole, far", 0, 0, maths.V(0, -7, 0), south},
		{"a hair of north", 0, 0, maths.V(0, 1e-160, 0), north},
		{"a hair of south", 0, 0, maths.V(0, -1e-160, 0), south},
		{"the back", 0, 0, maths.V(-1, 0, 0), back},
		{"the back, a hair to +Z", 0, 0, maths.V(-1, 0, 1e-9), back},
		{"the back, a hair to -Z", 0, 0, maths.V(-1, 0, -1e-9), back},
		{"a turn of a quarter", pi / 2, 0, maths.XAxis, atPlace(2.5, 1.5)},
		{"a turn of minus a quarter", -pi / 2, 0, maths.XAxis, atPlace(0.5, 1.5)},
		{"a turn of three quarters", 3 * pi / 2, 0, maths.XAxis, atPlace(0.5, 1.5)},
		{"a turn of nothing", 0, 0, maths.XAxis, atPlace(1.5, 1.5)},
		{"a gain of zero is one", 0, 0, slanted, plain},
		{"a gain of one", 0, 1, slanted, plain},
		{"a gain of two", 0, 2, slanted, plain.Scale(2)},
		{"a gain of a half", 0, 0.5, slanted, plain.Scale(0.5)},
	} {
		if got := (Picture{Image: grid(), Turn: c.turn, Gain: c.gain}).At(c.d); !near(got, c.want) {
			t.Errorf("%s: %v, want %v", c.why, got, c.want)
		}
	}
}

// TestPictureWaterIsBlueOverRedAndGreen
//
//	tests: Picture.Water
//	behaviour: a pixel is water when its blue is over its red by 15 per cent and over its green by 5, both together
//	anti-test of: TestPictureWaterTakesMoreThanTheEdge
//	added: 2026-11-01
//
// The pixels are one by one, with srgb values under the 10 where the curve
// is straight, so the light is in the ratio of the values.
func TestPictureWaterIsBlueOverRedAndGreen(t *testing.T) {
	one := func(r, g, b uint8) Picture {
		img := image.NewRGBA(image.Rect(0, 0, 1, 1))
		img.Set(0, 0, color.RGBA{r, g, b, 255})
		return Picture{Image: img}
	}
	for _, c := range []struct {
		why     string
		r, g, b uint8
		water   bool
	}{
		{"blue well over both", 2, 2, 10, true},
		{"blue over green but not over red (10 against 11.5)", 10, 2, 10, false},
		{"blue over red but not over green (10 against 10.5)", 2, 10, 10, false},
		{"blue over red by more than a seventh, not three times (6 against 3.45 and 9.9)", 3, 2, 6, true},
		{"blue over green by more than a twentieth, not three times (6 against 5.25 and 15.5)", 0, 5, 6, true},
		{"all one grey", 6, 6, 6, false},
	} {
		if got := one(c.r, c.g, c.b).Water(maths.XAxis); got != c.water {
			t.Errorf("%s: %v", c.why, got)
		}
	}
}

// TestPictureWaterTakesMoreThanTheEdge
//
//	tests: Picture.Water
//	behaviour: blue exactly 1.15 over red, or 1.05 over green, is not water, and a step over either edge is
//	anti-test of: TestPictureWaterIsBlueOverRedAndGreen
//	added: 2026-11-01
//
// The 16 bit pixels are picked so that the light comes out as exactly that
// in floating point, red 100 and blue 115, green 100 and blue 105, each over
// 65535; the test checks that first.
func TestPictureWaterTakesMoreThanTheEdge(t *testing.T) {
	one := func(r, g, b uint16) Picture {
		img := image.NewRGBA64(image.Rect(0, 0, 1, 1))
		img.SetRGBA64(0, 0, color.RGBA64{r, g, b, 65535})
		return Picture{Image: img}
	}
	red := one(100, 0, 115)
	if c := red.At(maths.XAxis); c.B != c.R*1.15 {
		t.Fatalf("the red pixel was meant to sit on the edge, and is %v", c)
	}
	if red.Water(maths.XAxis) {
		t.Error("blue exactly 1.15 over red is water")
	}
	green := one(0, 100, 105)
	if c := green.At(maths.XAxis); c.B != c.G*1.05 {
		t.Fatalf("the green pixel was meant to sit on the edge, and is %v", c)
	}
	if green.Water(maths.XAxis) {
		t.Error("blue exactly 1.05 over green is water")
	}
	if !one(100, 0, 116).Water(maths.XAxis) || !one(0, 100, 106).Water(maths.XAxis) {
		t.Error("a step over the edge is not water")
	}
}
