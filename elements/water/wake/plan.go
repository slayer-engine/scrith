// This file is the body seen from above, on small squares: where a level
// cuts its skin, and which squares that skin shuts off from the water.

package wake

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// seam is the widest gap in a skin, in squares each way, that is taken for
// a join of the model and not for a way in: two, so that a gap of four
// squares closes, which is one step of the finest window. A slot in the
// body as narrow as that is closed too, and no wave there shows it.
const seam = 2

// skirt is how many squares of open water stand round the body on a plan:
// room for the seam to grow both ways and one square more to pour from.
const skirt = 2*seam + 1

// plan is a level grid of squares over the body, columns ahead and rows to
// starboard. aft and port are the middle of its first square.
type plan struct {
	aft, port     float64
	step          float64
	ahead, across int
}

// planOver is the plan of squares of a step that covers a box, with the
// skirt round it.
func planOver(box maths.Box, step float64) plan {
	return plan{
		aft:    box.Min.X - skirt*step,
		port:   box.Min.Z - skirt*step,
		step:   step,
		ahead:  int((box.Max.X-box.Min.X)/step) + 2*skirt + 1,
		across: int((box.Max.Z-box.Min.Z)/step) + 2*skirt + 1,
	}
}

// squares is how many squares the plan has.
func (grid plan) squares() int { return grid.ahead * grid.across }

// near is the column and row of the square a place is in.
func (grid plan) near(ahead, across float64) (column, row int) {
	return int(math.Floor((ahead-grid.aft)/grid.step + 1.0/2)),
		int(math.Floor((across-grid.port)/grid.step + 1.0/2))
}

// middle is the place of the middle of a square.
func (grid plan) middle(column, row int) (ahead, across float64) {
	return grid.aft + float64(column)*grid.step,
		grid.port + float64(row)*grid.step
}

// shut is which squares the body shuts off from the water round it at a
// level: those its skin crosses, and those no water could reach from the
// plan's edge without crossing it. The skin's seams are closed first.
func (body *Body) shut(grid plan, level float64) []bool {
	skin := make([]bool, grid.squares())
	for _, face := range body.faces {
		if line, crossed := face.cut(level); crossed {
			grid.draw(skin, line)
		}
	}
	open := grid.grown(grid.poured(grid.grown(skin)))
	for index := range open {
		open[index] = !open[index]
	}
	return open
}

// draw marks the squares a level line passes through, at steps of half a
// square, so that the marked squares touch and no water passes between.
func (grid plan) draw(marked []bool, line [ends]maths.Vec) {
	run := line[1].Sub(line[0])
	steps := math.Ceil(2 * math.Hypot(run.X, run.Z) / grid.step)
	for index := 0.0; index <= steps; index++ {
		place := line[0].Add(run.Scale(index / math.Max(steps, 1)))
		column, row := grid.near(place.X, place.Z)
		if grid.holds(column, row) {
			marked[row*grid.ahead+column] = true
		}
	}
}

// holds is whether a column and a row are on the plan.
func (grid plan) holds(column, row int) bool {
	return column >= 0 && row >= 0 && column < grid.ahead &&
		row < grid.across
}

// grown is the marked squares and every square within a seam of one, by
// columns and then by rows.
func (grid plan) grown(marked []bool) []bool {
	along, both := make([]bool, len(marked)), make([]bool, len(marked))
	for index, is := range marked {
		if !is {
			continue
		}
		column := index % grid.ahead
		last := min(column+seam, grid.ahead-1)
		for other := max(column-seam, 0); other <= last; other++ {
			along[index-column+other] = true
		}
	}
	for index, is := range along {
		if !is {
			continue
		}
		row := index / grid.ahead
		last := min(row+seam, grid.across-1)
		for other := max(row-seam, 0); other <= last; other++ {
			both[index+(other-row)*grid.ahead] = true
		}
	}
	return both
}

// poured is the squares water reaches from the plan's edge, going from a
// square to the four beside it and into none that is marked.
func (grid plan) poured(marked []bool) []bool {
	reached := make([]bool, len(marked))
	var waiting []int32
	pour := func(column, row int) {
		at := row*grid.ahead + column
		if !grid.holds(column, row) || marked[at] || reached[at] {
			return
		}
		reached[at] = true
		waiting = append(waiting, int32(at))
	}
	for column := range grid.ahead {
		pour(column, 0)
		pour(column, grid.across-1)
	}
	for row := range grid.across {
		pour(0, row)
		pour(grid.ahead-1, row)
	}
	for len(waiting) > 0 {
		at := int(waiting[len(waiting)-1])
		waiting = waiting[:len(waiting)-1]
		column, row := at%grid.ahead, at/grid.ahead
		pour(column-1, row)
		pour(column+1, row)
		pour(column, row-1)
		pour(column, row+1)
	}
	return reached
}
