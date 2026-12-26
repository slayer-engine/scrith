package film_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
)

// The rays the places are held to.
const (
	// placedSide is defined as four rays along a pixel's side, and
	// placedCount as the sixteen rays a pixel that makes.
	placedSide  = 4
	placedCount = placedSide * placedSide
	// manyRays is defined as the most a film may say: 64 a side.
	manyRays = 4096
	// shapeRoom is how far the mean and the variance of 4096 places may
	// lie from their shape's. Picked: the places are the shape's own
	// quantiles, a 4096th apart, and this is forty times that.
	shapeRoom = 0.01
)

// The widths of the slope at each side of the three shapes, in pixels:
// none for the box, half for the trapezoid, all for the tent.
const (
	boxRamp       = 0
	trapezoidRamp = 0.5
	tentRamp      = 1
)

// centred is a sensor that has only its pixels' middles: a pinhole with
// no place to look through.
type centred struct{ film.Sensor }

// ramps is the three shapes' slopes.
func ramps() []float64 {
	return []float64{boxRamp, trapezoidRamp, tentRamp}
}

// TestAPlaceIsTheSameAndInsideItsShape
//
//	tests: Place
//	behaviour: a place is the same each time it is asked and never further than its shape reaches
//	added: 2026-11-20
func TestAPlaceIsTheSameAndInsideItsShape(t *testing.T) {
	for _, ramp := range ramps() {
		reach := (1 + ramp) / 2
		for index := range manyRays {
			across, down := film.Place(index, manyRays, ramp)
			furthest := math.Max(math.Abs(across), math.Abs(down))
			if !(furthest < reach) {
				t.Fatalf("place %d is %g across and %g down, "+
					"outside a shape that reaches %g", index,
					across, down, reach)
			}
		}
	}
	across, down := film.Place(7, placedCount, tentRamp)
	again, under := film.Place(7, placedCount, tentRamp)
	if across != again || down != under {
		t.Errorf("one place asked twice is %g, %g and %g, %g", across,
			down, again, under)
	}
}

// TestPlacesLieAsTheirShapeDoes
//
//	tests: Place
//	behaviour: a pixel's places have the pixel's middle and the variance of their shape along each side
//	added: 2026-11-20
//
// The variance along a side is a sixth for the tent.
func TestPlacesLieAsTheirShapeDoes(t *testing.T) {
	for _, ramp := range ramps() {
		var sum, square float64
		for index := range manyRays {
			across, down := film.Place(index, manyRays, ramp)
			sum += across + down
			square += across*across + down*down
		}
		want := (1 + ramp*ramp) / 12
		mean, variance := sum/(2*manyRays), square/(2*manyRays)
		if !(math.Abs(mean) <= shapeRoom) ||
			!(math.Abs(variance-want) <= shapeRoom) {
			t.Errorf("a slope of %g: mean %g and variance %g, "+
				"want nought and %g within %g", ramp, mean,
				variance, want, shapeRoom)
		}
	}
}

// TestTheTentReachesPastThePixelsOwnSquare
//
//	tests: Place
//	behaviour: the tent's rays reach past the pixel's own square, where the box's lie inside it
//	anti-test of: TestPlacesLieAsTheirShapeDoes
//	added: 2026-11-20
func TestTheTentReachesPastThePixelsOwnSquare(t *testing.T) {
	outside := 0
	for index := range placedCount {
		across, down := film.Place(index, placedCount, tentRamp)
		if math.Abs(across) > 0.5 || math.Abs(down) > 0.5 {
			outside++
		}
	}
	if outside == 0 {
		t.Error("none of the tent's sixteen rays starts outside the " +
			"pixel's own square")
	}
}

// TestAPixelsRaysShareNoRowAndNoColumn
//
//	tests: Place
//	behaviour: a pixel's sixteen rays start at sixteen heights and sixteen distances across; one at the middle
//	added: 2026-11-20
//
// A pixel of one ray starts at the middle.
func TestAPixelsRaysShareNoRowAndNoColumn(t *testing.T) {
	rows, columns := map[float64]bool{}, map[float64]bool{}
	left, above := 0, 0
	for index := range placedCount {
		across, down := film.Place(index, placedCount, tentRamp)
		rows[down], columns[across] = true, true
		if across < 0 {
			left++
		}
		if down < 0 {
			above++
		}
	}
	if len(rows) != placedCount || len(columns) != placedCount {
		t.Errorf("sixteen rays start in %d rows and %d columns, want "+
			"sixteen of each", len(rows), len(columns))
	}
	if half := placedCount / 2; left != half || above != half {
		t.Errorf("%d rays start left of the middle and %d above it, "+
			"want %d of each", left, above, half)
	}
	across, down := film.Place(0, 1, tentRamp)
	if across != 0 || down != 0 {
		t.Errorf("one ray of one starts %g, %g from the middle", across,
			down)
	}
}

// TestThePlacesAreNotTheGrid
//
//	tests: Place
//	behaviour: the places are not the regular grid's middles, where four rays would share each row
//	anti-test of: TestAPixelsRaysShareNoRowAndNoColumn
//	added: 2026-11-20
func TestThePlacesAreNotTheGrid(t *testing.T) {
	moved := 0
	for y := range placedSide {
		for x := range placedSide {
			across, down := film.Within(x, y, placedSide, boxRamp)
			if across != 0 || down != 0 {
				moved++
			}
		}
	}
	if moved != placedCount {
		t.Errorf("%d of sixteen rays left their own squares' middles, "+
			"want all sixteen", moved)
	}
}

// TestWithinIsPlaceInFinePixels
//
//	tests: Within
//	behaviour: a fine pixel's middle and its ray's start add up to the place in the pixel it belongs to
//	added: 2026-11-20
//
// The same pattern repeats in every pixel.
func TestWithinIsPlaceInFinePixels(t *testing.T) {
	for y := range placedSide * 3 {
		for x := range placedSide * 3 {
			across, down := film.Within(x, y, placedSide, tentRamp)
			over, under := x%placedSide, y%placedSide
			index := under*placedSide + over
			wantAcross, wantDown := film.Place(index, placedCount,
				tentRamp)
			gotAcross := (float64(over)+0.5+across)/placedSide - 0.5
			gotDown := (float64(under)+0.5+down)/placedSide - 0.5
			if math.Abs(gotAcross-wantAcross) > 1e-12 ||
				math.Abs(gotDown-wantDown) > 1e-12 {
				t.Fatalf("fine pixel %d, %d starts %g, %g "+
					"from its pixel's middle, want %g, %g", x,
					y, gotAcross, gotDown, wantAcross, wantDown)
			}
		}
	}
}

// strataOf is how many rows, columns and squares of a side the rays of a
// pixel start in under the box, and how far their mean is from the middle.
func strataOf(side int) (rows, columns, squares int, off float64) {
	row, column, square := map[int]bool{}, map[int]bool{}, map[int]bool{}
	count := side * side
	for y := range side {
		for x := range side {
			across, down := film.Within(x, y, side, boxRamp)
			right := (float64(x) + .5 + across) / float64(side)
			below := (float64(y) + .5 + down) / float64(side)
			row[int(below*float64(count))] = true
			column[int(right*float64(count))] = true
			square[int(below*float64(side))*side+
				int(right*float64(side))] = true
			off += right + below - 1
		}
	}
	return len(row), len(column), len(square), math.Abs(off)
}

// TestAnyGridOfRaysIsEven
//
//	tests: Within
//	behaviour: at any number of rays a side, each ray has a row, a column and a square of the pixel to itself
//	added: 2026-12-24
//
// Where the side is not a power of two their mean is the pixel's middle.
func TestAnyGridOfRaysIsEven(t *testing.T) {
	for side := 2; side <= 12; side++ {
		count := side * side
		rows, columns, squares, off := strataOf(side)
		if rows != count || columns != count || squares != count {
			t.Errorf("%d a side start in %d rows, %d columns and %d "+
				"squares, want %d of each", side, rows, columns,
				squares, count)
		}
		if side&(side-1) != 0 && off > 1e-9 {
			t.Errorf("%d a side have their mean %g off the middle",
				side, off)
		}
	}
}

// TestTheSequencesFirstNineAreNotEven
//
//	tests: Place
//	behaviour: the first nine sequence points leave some pixel rows empty
//	anti-test of: TestAnyGridOfRaysIsEven
//	added: 2026-12-24
func TestTheSequencesFirstNineAreNotEven(t *testing.T) {
	const nine = 9
	rows := map[int]bool{}
	for index := range nine {
		_, down := film.Place(index, nine, boxRamp)
		rows[int((down+.5)*nine)] = true
	}
	if len(rows) == nine {
		t.Error("nine points of the sequence start in nine rows")
	}
}

// TestAStratumHalvesWithTheCount
//
//	tests: Stratum
//	behaviour: half a stratum is half of one over the least power of two that holds the count
//	added: 2026-11-20
//
// The share is held in thirty-two bits.
func TestAStratumHalvesWithTheCount(t *testing.T) {
	for _, each := range []struct {
		count int
		want  uint32
	}{{1, 1 << 31}, {4, 1 << 29}, {9, 1 << 27}, {16, 1 << 27},
		{4096, 1 << 19}} {
		if got := film.Stratum(each.count); got != each.want {
			t.Errorf("half a stratum of %d rays is %d, want %d",
				each.count, got, each.want)
		}
	}
}

// TestAPinholeLooksThroughAPlace
//
//	tests: Pinhole.RayThrough
//	behaviour: a pinhole through a pixel's middle is its Ray to the bit, one pixel across is the next pixel's Ray
//	added: 2026-11-20
//
// Through a place one pixel across it gives the next pixel's Ray.
func TestAPinholeLooksThroughAPlace(t *testing.T) {
	lens := film.Pinhole{Wide: 50 * maths.Degree}
	middle := lens.RayThrough(5, 7, 0, 0, 32, 18, maths.Band{})
	if want := lens.Ray(5, 7, 32, 18, maths.Band{}); middle != want {
		t.Errorf("through the middle the ray is %v, not %v", middle,
			want)
	}
	moved := lens.RayThrough(5, 7, 1, 1, 32, 18, maths.Band{})
	want := lens.Ray(6, 8, 32, 18, maths.Band{})
	if moved.Dir.Sub(want.Dir).Len() > 1e-12 {
		t.Errorf("a pixel across and down the ray is %v, not %v", moved,
			want)
	}
}

// TestAPlaceOffTheMiddleIsAnotherRay
//
//	tests: Pinhole.RayThrough
//	behaviour: a place off the middle is another ray, where dropping the place would make every ray its middle's
//	anti-test of: TestAPinholeLooksThroughAPlace
//	added: 2026-11-20
func TestAPlaceOffTheMiddleIsAnotherRay(t *testing.T) {
	lens := film.Lens{Focal: 35}
	middle := lens.Ray(5, 7, 32, 18, maths.Band{})
	moved := lens.RayThrough(5, 7, 0.25, -0.25, 32, 18, maths.Band{})
	if moved == middle {
		t.Error("a quarter of a pixel off the middle the lens's ray " +
			"is the middle's")
	}
}

// TestLookThroughTakesThePlaceWhereTheSensorHasOne
//
//	tests: LookThrough
//	behaviour: LookThrough is the placed ray taken out of the eye's space; a middles-only sensor uses the middle
//	added: 2026-11-20
//
// A sensor with only its pixels' middles looks through the middle.
func TestLookThroughTakesThePlaceWhereTheSensorHasOne(t *testing.T) {
	eye := maths.Subspace{Origin: maths.V(1, 2, 3),
		Orientation: maths.LookAt(maths.V(1, 2, 3), maths.Vec{})}
	lens := film.Pinhole{}
	placed := film.LookThrough(eye, lens, 5, 7, 0.25, 0.5, 32, 18,
		maths.Band{})
	middle := film.Look(eye, lens, 5, 7, 32, 18, maths.Band{})
	if placed == middle || placed.At != middle.At {
		t.Errorf("the placed look is %v beside the middle's %v", placed,
			middle)
	}
	plain := film.LookThrough(eye, centred{lens}, 5, 7, 0.25, 0.5, 32,
		18, maths.Band{})
	if plain != middle {
		t.Errorf("a sensor with no places looks along %v, not its "+
			"middle's %v", plain, middle)
	}
	nothing := film.LookThrough(eye, nil, 5, 7, 0.25, 0.5, 32, 18,
		maths.Band{})
	if nothing != placed {
		t.Errorf("no sensor looks along %v, not a pinhole's %v",
			nothing, placed)
	}
}

// TestLookThroughAPlaceDiffersFromTheMiddle
//
//	tests: LookThrough
//	behaviour: two places in one pixel give two rays
//	anti-test of: TestLookThroughTakesThePlaceWhereTheSensorHasOne
//	added: 2026-12-10
func TestLookThroughAPlaceDiffersFromTheMiddle(t *testing.T) {
	eye := maths.Subspace{Orientation: maths.LookAt(maths.Vec{},
		maths.V(0, 0, -1))}
	near := film.LookThrough(eye, nil, 5, 7, 0, 0, 32, 18, maths.Band{})
	far := film.LookThrough(eye, nil, 5, 7, 0.4, 0.4, 32, 18,
		maths.Band{})
	if near == far {
		t.Error("two different places in a pixel gave one ray")
	}
}
