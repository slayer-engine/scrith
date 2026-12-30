package oceantex

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"math"
	"testing"
)

// plainRead is one grid at a place as cubic convolution is told: each of the
// sixteen samples found by itself, a line at a time.
func plainRead(f *Field, grid []float64, x, y float64) float64 {
	gx := x / f.Extent * float64(f.N)
	gy := y / f.Extent * float64(f.N)
	xFloor, yFloor := math.Floor(gx), math.Floor(gy)
	across, down := CubicWeights(gx-xFloor), CubicWeights(gy-yFloor)
	var total float64
	for row := range CubicTaps {
		at := wrapped(int(yFloor)+row-1, f.N) * f.N
		var line float64
		for column := range CubicTaps {
			line += across[column] * grid[at+wrapped(int(xFloor)+column-1, f.N)]
		}
		total += down[row] * line
	}
	return total
}

// plainCrested is a crested field read one grid at a time, as Crested says it.
func plainCrested(f *Field) [fieldGrids][]float64 {
	cells := f.N * f.N
	var out [fieldGrids][]float64
	for index := range out {
		out[index] = make([]float64, cells)
	}
	made := &Field{N: f.N, Height: out[0]}
	texel := f.Extent / float64(f.N)
	for at := range cells {
		x, y := float64(at%f.N)*texel, float64(at/f.N)*texel
		px, py := x, y
		for range crestRounds {
			px, py = x-chop*plainRead(f, f.PushX, px, py),
				y-chop*plainRead(f, f.PushY, px, py)
		}
		read := func(grid []float64) float64 { return plainRead(f, grid, px, py) }
		a := 1 + chop*read(f.StretchXX)
		b := chop * read(f.StretchXY)
		d := 1 + chop*read(f.StretchYY)
		det := math.Max(a*d-b*b, foldFloor)
		xx, xy, yy := d/det, -b/det, a/det
		slopeX, slopeY := read(f.SlopeX), read(f.SlopeY)
		out[0][at] = read(f.Height)
		out[1][at] = xx*slopeX + xy*slopeY
		out[2][at] = xy*slopeX + yy*slopeY
		out[3][at] = chop * read(f.PushX)
		out[4][at] = chop * read(f.PushY)
		out[5][at], out[6][at], out[7][at] = 1-xx, -xy, 1-yy
	}
	made.level()
	return out
}

// TestACrestedSeaIsItsPlainReadingToTheBit
//
//	tests: Field.Crested, Field.TapsAt, Taps.Of, Taps.both
//	behaviour: reading two grids at once changes no bit of a sea read where its water is
//	added: 2026-12-28
//
//	ft:id=oceantex.crested.is_its_plain_reading
//	ft:role=regression
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestACrestedSeaIsItsPlainReadingToTheBit(t *testing.T) {
	t.Parallel()
	field := comparisonBand(t, plainSeed).At(3)
	want := plainCrested(field)
	if got := apartAt(gridsOf(field.Crested()), want); got != 0 {
		t.Errorf("%d numbers differ", got)
	}
}
