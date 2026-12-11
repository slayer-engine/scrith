package frame_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/render/frame"
	"pgregory.net/rapid"
)

// TestANewPixelIsNotAZeroValuePixel
//
//	tests: New
//	behaviour: a new frame's pixel has met nothing where a zero-value pixel has depth zero, a hit at the camera
//	anti-test of: TestANewFrameHasMetNothing
//	added: 2026-11-20
func TestANewPixelIsNotAZeroValuePixel(t *testing.T) {
	var zero frame.Pixel
	grid := frame.New(wide, tall)
	for _, each := range grid.Pix {
		if each == zero {
			t.Errorf("a new pixel is the zero value %+v", each)
		}
	}
	literal := frame.Frame{W: wide, H: tall, Pix: make([]frame.Pixel,
		wide*tall)}
	if got := literal.At(none, none).Depth; math.IsInf(float64(got), endless) {
		t.Errorf("a literal frame's pixel has depth %v, not zero", got)
	}
}

// TestAPixelSetHereIsNotFoundElsewhere
//
//	tests: Frame.Set, Frame.At
//	behaviour: a pixel set in one place is not found in any other, each of which still has met nothing
//	anti-test of: TestAPixelIsWhereItIsSet
//	added: 2026-11-20
func TestAPixelSetHereIsNotFoundElsewhere(t *testing.T) {
	grid := frame.New(wide, tall)
	here := place{x: one, y: one}
	grid.Set(here.x, here.y, marked(lampRed))
	for y := none; y < tall; y++ {
		for x := none; x < wide; x++ {
			got := grid.At(x, y)
			missed := math.IsInf(float64(got.Depth), endless)
			if (place{x: x, y: y}) != here && !missed {
				t.Errorf("the pixel at column %d row %d is %+v", x, y, got)
			}
		}
	}
}

// TestAPixelsLightIsNotItsCoverOrDepth
//
//	tests: Pixel.Light
//	behaviour: a pixel with only a cover and a depth has no light
//	anti-test of: TestAPixelsLightIsItsRGB
//	added: 2026-11-20
func TestAPixelsLightIsNotItsCoverOrDepth(t *testing.T) {
	covered := frame.Pixel{Cover: float32(lampRed), Depth: float32(lampGreen)}
	if got := covered.Light(); got.R != none || got.G != none ||
		got.B != none {
		t.Errorf("the light of %+v is %+v", covered, got)
	}
}

// TestAPixelOnTheEdgeIsNotRefused
//
//	tests: Frame.At, Frame.Set
//	behaviour: a place on the edge of the frame is inside it, read and written on each side
//	anti-test of: TestAPixelPastTheEdgeIsRefused
//	added: 2026-11-20
func TestAPixelOnTheEdgeIsNotRefused(t *testing.T) {
	grid := frame.New(wide, tall)
	for _, edge := range sides {
		for along := none; along < wide+tall; along++ {
			at := edge.past(grid, along, none)
			allows(t, reading{grid: grid, at: at})
			allows(t, writing{grid: grid, at: at, put: marked(lampRed)})
		}
	}
}

// TestAFrameOfNothingIsNotRefused
//
//	tests: New
//	behaviour: a size of zero is not a size below zero, and a frame of no width or no height is made as asked
//	anti-test of: TestANegativeFrameIsRefused
//	added: 2026-11-20
func TestAFrameOfNothingIsNotRefused(t *testing.T) {
	for _, request := range nothing() {
		allows(t, request)
		grid := frame.New(request.width, request.height)
		if grid.W != request.width || grid.H != request.height {
			t.Errorf("a %v frame is %d by %d", request, grid.W, grid.H)
		}
	}
}

// TestAFrameThatCountsIsNotRefusedAsTooBig
//
//	tests: New
//	behaviour: a frame whose pixels can be counted is not refused as too big, even the widest beside no height
//	anti-test of: TestAFrameTooBigIsRefused
//	added: 2026-11-20
func TestAFrameThatCountsIsNotRefusedAsTooBig(t *testing.T) {
	allows(t, sizing{width: wide, height: tall})
	allows(t, sizing{width: math.MaxInt, height: none})
	allows(t, sizing{width: none, height: math.MaxInt})
	if got := said(panicked(sizing{width: -one, height: one})); got == bigText {
		t.Errorf("a negative size was refused as %q", got)
	}
	for _, request := range tooBig() {
		if got := said(panicked(request)); got == sizeText {
			t.Errorf("%v was refused as %q", request, got)
		}
	}
}

// TestAFrameOfOnePixelIsNotAFrameOfNothing
//
//	tests: New, Frame.At
//	behaviour: a frame of one pixel reads its one place, and the places beside it are past the edge
//	anti-test of: TestAFrameOfNothingHoldsNothing
//	added: 2026-11-20
func TestAFrameOfOnePixelIsNotAFrameOfNothing(t *testing.T) {
	grid := frame.New(one, one)
	allows(t, reading{grid: grid, at: place{x: none, y: none}})
	refuses(t, reading{grid: grid, at: place{x: one, y: none}}, outsideText)
	refuses(t, reading{grid: grid, at: place{x: none, y: one}}, outsideText)
}

// TestAFrameLiteralIsNotReadByItsLength
//
//	tests: Frame.At
//	behaviour: a frame literal is read by its width, not its pixels' length; a column wider moves a pixel
//	anti-test of: TestAFrameLiteralIsReadByItsSize
//	added: 2026-11-20
//
// The same pixels a column wider give another pixel.
func TestAFrameLiteralIsNotReadByItsLength(t *testing.T) {
	made := make([]frame.Pixel, (wide+one)*tall)
	for index := range made {
		made[index].R = float32(index + one)
	}
	narrow := frame.Frame{W: wide, H: tall, Pix: made}
	broad := frame.Frame{W: wide + one, H: tall, Pix: made}
	if narrow.At(none, one) == broad.At(none, one) {
		t.Errorf("frames of widths %d and %d read the same pixel at row one",
			wide, wide+one)
	}
}

// TestAShortFrameLiteralIsStillRefusedPastItsEdge
//
//	tests: Frame.At
//	behaviour: a short frame literal refuses a place past its size by name, and reads the first place it holds
//	anti-test of: TestAShortFrameLiteralPanicsFromTheRuntime
//	added: 2026-11-20
//
// The refusal is by name, not from the runtime.
func TestAShortFrameLiteralIsStillRefusedPastItsEdge(t *testing.T) {
	short := make([]frame.Pixel, wide*tall-one)
	literal := &frame.Frame{W: wide, H: tall, Pix: short}
	refuses(t, reading{grid: literal, at: place{x: wide, y: none}}, outsideText)
	allows(t, reading{grid: literal, at: place{x: none, y: none}})
}

// TestAFrameWithAPixelSetHasMetSomething
//
//	tests: Frame.Set, Frame.At
//	behaviour: once a pixel is set its place is no longer one that met nothing
//	anti-test of: TestAPixelSetIsReadBack
//	added: 2026-11-20
func TestAFrameWithAPixelSetHasMetSomething(t *testing.T) {
	rapid.Check(t, setPixelHasMetSomething)
}

// setPixelHasMetSomething is one draw of the property.
func setPixelHasMetSomething(t *rapid.T) {
	grid := drawnFrame(t)
	at := drawnPlace(t, grid)
	grid.Set(at.x, at.y, marked(lampRed))
	if got := grid.At(at.x, at.y); math.IsInf(float64(got.Depth), endless) {
		t.Fatalf("the pixel at %v is still a miss after it was set: %+v", at,
			got)
	}
}

// TestAPixelSetHereIsNotReadBesideIt
//
//	tests: Frame.Set, Frame.At
//	behaviour: a pixel set at a place is not read beside it, where the next places are as they were
//	anti-test of: TestASetChangesNoNeighbour
//	added: 2026-11-20
func TestAPixelSetHereIsNotReadBesideIt(t *testing.T) {
	rapid.Check(t, setPixelIsNotReadBeside)
}

// setPixelIsNotReadBeside is one draw of the property.
func setPixelIsNotReadBeside(t *rapid.T) {
	grid := drawnFrame(t)
	at := drawnPlace(t, grid)
	put := marked(lampRed)
	grid.Set(at.x, at.y, put)
	for _, beside := range at.neighbours() {
		if beside.within(grid) && same(grid.At(beside.x, beside.y), put) {
			t.Fatalf("a pixel set at %v was read at %v", at, beside)
		}
	}
}

// neighbours is the four places a step from this one, whether or not a frame
// has them.
func (at place) neighbours() []place {
	return []place{
		{x: at.x - one, y: at.y},
		{x: at.x + one, y: at.y},
		{x: at.x, y: at.y - one},
		{x: at.x, y: at.y + one},
	}
}

// within is whether the grid has this place.
func (at place) within(grid *frame.Frame) bool {
	return at.x >= none && at.x < grid.W && at.y >= none && at.y < grid.H
}

// TestAPlaceOnAnEdgeIsNotRefused
//
//	tests: Frame.At, Frame.Set
//	behaviour: a place on the edge of any frame is not refused, on any side
//	anti-test of: TestAPlacePastAnEdgeIsRefused
//	added: 2026-11-20
func TestAPlaceOnAnEdgeIsNotRefused(t *testing.T) {
	rapid.Check(t, edgeIsNotRefused)
}

// edgeIsNotRefused is one draw of the property.
func edgeIsNotRefused(t *rapid.T) {
	grid := drawnFrame(t)
	edge := drawnEdge(t)
	along := drawnAlong(t)
	at := edge.past(grid, along, none)
	allows(t, reading{grid: grid, at: at})
	allows(t, writing{grid: grid, at: at, put: drawnPixel(t)})
}

// TestAfterTheWritersNoPixelIsLeftAsNewMadeIt
//
//	tests: Frame.Set
//	behaviour: after goroutines write different pixels no pixel is as a new frame made it, and no two are the same
//	anti-test of: TestWritersOnDifferentPixelsDoNotCollide
//	added: 2026-11-20
func TestAfterTheWritersNoPixelIsLeftAsNewMadeIt(t *testing.T) {
	grid := shared()
	seen := map[float32]place{}
	for y := none; y < grid.H; y++ {
		for x := none; x < grid.W; x++ {
			at := place{x: x, y: y}
			got := grid.At(x, y)
			if math.IsInf(float64(got.Depth), endless) {
				t.Errorf("the pixel at %v was never written", at)
			}
			if first, twice := seen[got.R]; twice {
				t.Errorf("the pixels at %v and %v hold one number", first, at)
			}
			seen[got.R] = at
		}
	}
}
