// This file is a body cut into level layers: over each square of a plan,
// what share of each layer is body. It is all the waves are told of it.

package wake

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// thinnest is the depth of the topmost layer, in steps of the finest
// window. A wave feels what is within its own length over six of the
// surface, and the shortest wave kept is four steps long.
const thinnest = 0.4

// thickening is how many times as deep each layer is as the one over it.
// Longer waves feel deeper and mind less where in a layer the body is, so
// some fifteen layers reach a keel.
const thickening = 1.35

// halfway is the share of a layer taken as body where the skin shuts the
// square at one of its levels and not the other, and no face of the skin
// is found between them to say how far down it goes.
const halfway = 0.5

// layer is what of a body is between two levels: over each square of the
// plan, the share of the layer that is body.
type layer struct {
	top, bottom float64
	share       []float32
}

// levels are the heights that part the body's layers, the mean level first
// and the last under all of the body.
func (body *Body) levels(step float64) []float64 {
	parting, thick := []float64{0}, thinnest*step
	for deep := 0.0; deep > body.wet.Min.Y; thick *= thickening {
		deep -= thick
		parting = append(parting, deep)
	}
	return parting
}

// layers cuts the body into its layers over a plan, topmost first. step is
// the finest window's, which sets how thin the topmost is.
func (body *Body) layers(grid plan, step float64) []layer {
	parting := body.levels(step)
	shut := make([][]bool, len(parting))
	inParallel(len(parting), func(index int) {
		shut[index] = body.shut(grid, parting[index])
	})
	made := make([]layer, len(parting)-1)
	inParallel(len(made), func(index int) {
		made[index] = body.layer(grid, parting[index], parting[index+1],
			shut[index], shut[index+1])
	})
	return made
}

// layer is the body between two levels, from the squares it shuts at each
// and the heights its skin has between them.
func (body *Body) layer(grid plan, top, bottom float64, above,
	below []bool) layer {
	low, high := body.skin(grid, top, bottom)
	made := layer{top: top, bottom: bottom,
		share: make([]float32, grid.squares())}
	for index := range made.share {
		made.share[index] = float32(filled(above[index], below[index],
			top, bottom, low[index], high[index]))
	}
	return made
}

// filled is the share of a layer that is body over one square, from
// whether the body shuts the square at the layer's top and bottom, and the
// lowest and highest its skin is there between them. Low is over high where
// no face of the skin is there.
func filled(above, below bool, top, bottom, low, high float64) float64 {
	thick := top - bottom
	switch {
	case above && below:
		return 1
	case above != below && low > high:
		return halfway
	case above:
		return (top - low) / thick
	case below:
		return (high - bottom) / thick
	}
	return math.Max(high-low, 0) / thick
}

// skin is the lowest and highest the body's skin is over the middle of each
// square between two levels, plus and minus infinity where it is not.
func (body *Body) skin(grid plan, top, bottom float64) (low,
	high []float64) {
	low, high = make([]float64, grid.squares()),
		make([]float64, grid.squares())
	for index := range low {
		low[index], high[index] = math.Inf(1), math.Inf(-1)
	}
	for _, face := range body.faces {
		if least, most := face.span(); most < bottom || least > top {
			continue
		}
		grid.over(face, func(at int, height float64) {
			if height >= bottom && height <= top {
				low[at] = math.Min(low[at], height)
				high[at] = math.Max(high[at], height)
			}
		})
	}
	return low, high
}

// over gives take each square whose middle is over a face, and the face's
// height there. A face that stands on edge is over none.
func (grid plan) over(face Face, take func(at int, height float64)) {
	one, two := face[1].Sub(face[0]), face[2].Sub(face[0])
	twice := one.X*two.Z - one.Z*two.X
	if twice == 0 {
		return
	}
	first, last, from, to := grid.span(face)
	for row := from; row <= to; row++ {
		for column := first; column <= last; column++ {
			ahead, across := grid.middle(column, row)
			ahead, across = ahead-face[0].X, across-face[0].Z
			toOne := (ahead*two.Z - across*two.X) / twice
			toTwo := (across*one.X - ahead*one.Z) / twice
			if toOne < 0 || toTwo < 0 || toOne+toTwo > 1 {
				continue
			}
			take(row*grid.ahead+column,
				face[0].Y+toOne*one.Y+toTwo*two.Y)
		}
	}
}

// span is the first and last columns and rows whose middles a face may be
// over, held to the plan.
func (grid plan) span(face Face) (first, last, from, to int) {
	box := maths.EmptyBounds()
	for _, corner := range face {
		box.Min.X = math.Min(box.Min.X, corner.X)
		box.Max.X = math.Max(box.Max.X, corner.X)
		box.Min.Z = math.Min(box.Min.Z, corner.Z)
		box.Max.Z = math.Max(box.Max.Z, corner.Z)
	}
	inside := func(value float64, count int) int {
		return int(math.Max(0, math.Min(value, float64(count-1))))
	}
	return inside(math.Ceil((box.Min.X-grid.aft)/grid.step), grid.ahead),
		inside(math.Floor((box.Max.X-grid.aft)/grid.step), grid.ahead),
		inside(math.Ceil((box.Min.Z-grid.port)/grid.step), grid.across),
		inside(math.Floor((box.Max.Z-grid.port)/grid.step), grid.across)
}
