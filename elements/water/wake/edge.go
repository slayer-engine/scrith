// This file is the line the still water meets a body's skin along, in short
// pieces, and the foam each piece makes beside it. Every piece is asked the
// same three things: how it faces the way the body goes, how squarely it
// stands, and how far aft it is. It has no bow, no side and no stern.

package wake

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// edge is a short piece of that line: its middle, the level way out from the
// body there, its length in metres, and how squarely the skin stands on the
// water, one for a wall and next to nought for a skin that lies on it.
type edge struct {
	at, out       maths.Vec
	long, upright float64
}

// probed is how far to either side of a piece a plan is asked where the body
// is, in squares.
const probed = 2

// edges is the body's line on still water, by a plan of what its skin shuts
// off there, in pieces no longer than a square. A face with the body on both
// sides of it is inside, and one with water on both is a loose sheet that
// parts nothing. Neither is any of the line.
func (body *Body) edges(grid plan, shut []bool) []edge {
	var line []edge
	for _, face := range body.faces {
		ends, crossed := face.cut(0)
		run := ends[1].Sub(ends[0])
		one := edge{long: run.Len(), upright: face.upright()}
		if !crossed || !(one.long*one.upright > 0) {
			continue
		}
		one.out = maths.V(run.Z, 0, -run.X).Scale(1 / one.long)
		off := one.out.Scale(probed * grid.step)
		one.at = ends[0].Add(run.Scale(1.0 / 2))
		here, there := grid.marks(shut, one.at.Add(off)),
			grid.marks(shut, one.at.Sub(off))
		if here == there {
			continue
		}
		if here {
			one.out = one.out.Neg()
		}
		line = append(line, one.cut(ends[0], run, grid.step)...)
	}
	return grid.single(line)
}

// upright is how squarely the face stands: one for a wall, nought for a face
// that lies level, and no number for one of no size.
func (face Face) upright() float64 {
	across := face[1].Sub(face[0]).Cross(face[2].Sub(face[0]))
	return math.Hypot(across.X, across.Z) / across.Len()
}

// marks is whether the square of the plan a place is in is marked.
func (grid plan) marks(marked []bool, place maths.Vec) bool {
	column, row := grid.near(place.X, place.Z)
	return marked[row*grid.ahead+column]
}

// cut is a piece that runs so from a place, in pieces of a step or less.
func (one edge) cut(from, run maths.Vec, step float64) []edge {
	count := math.Ceil(one.long / step)
	pieces := make([]edge, int(count))
	one.long /= count
	for index := range pieces {
		pieces[index] = one
		pieces[index].at = from.Add(run.Scale(
			(float64(index) + 1.0/2) / count))
	}
	return pieces
}

// single is the line with no part of it twice. A stripe of paint a hair off
// the hull is a second skin, and the two are one side to the water. So no
// more of the line is in a step of the finest window than one line across it.
func (grid plan) single(line []edge) []edge {
	wide := grid.ahead/finer + 1
	held := make([]float64, wide*(grid.across/finer+1))
	in := func(one edge) *float64 {
		column, row := grid.near(one.at.X, one.at.Z)
		return &held[row/finer*wide+column/finer]
	}
	for _, one := range line {
		*in(one) += one.long
	}
	for index, one := range line {
		line[index].long *= math.Min(1,
			math.Sqrt2*finer*grid.step/(*in(one)))
	}
	return line
}

// belt is foam that comes down beside a piece of the line: how far out and
// how far aft the furthest of it goes, in metres, and how many square metres
// a second each metre of the piece whitens by a layer.
type belt struct{ out, aft, gives float64 }

// jets is how fast the sheet of water a skin throws up runs along the skin,
// as a multiple of how fast its edge comes on over the water. Picked: a skin
// that lies nearly flat turns the water back as a mirror would, at twice the
// edge's speed, and friction takes some of that.
const jets = 1.6

// stirsAir and throws are how fast the edge must come on, in metres a second,
// to take any air into the water, and to have all that it throws come down
// white. Water that falls into water takes air with it from about a metre a
// second (Cummings and Chanson 1999), which is near the middle of the two.
const stirsAir, throws = 0.5, 2.0

// thrownWhite is how many square metres a second each metre of an edge that
// comes on at one metre a second whitens by a layer. Picked by eye. An edge
// twice as fast throws twice as much, and it comes down twice as hard.
const thrownWhite = 0.45

// thrown is where the sheet comes down that a piece of the skin throws up as
// it comes on. The sheet runs up along the skin and falls, and the body goes
// on while it is in the air. A skin that lies nearly flat throws a thin one,
// low and fast.
func (one edge) thrown(speed float64) belt {
	comes := speed * math.Max(one.out.X, 0)
	flared := math.Sqrt(math.Max(0, 1-one.upright*one.upright))
	up, out := jets*comes*one.upright, comes*(one.upright+jets*flared)
	flies := 2 * up / gravity
	return belt{out: out * flies, aft: speed * flies,
		gives: thrownWhite * comes * comes * math.Sqrt(one.upright) *
			maths.Smooth(stirsAir, throws, comes)}
}

// drags is the speed, in metres a second, from which a body's side turns the
// water over enough to take in air, and dragging from which it does so
// wholly. Picked by eye, between a yacht's gentle side at eight knots and a
// ship's white one at sixteen.
const drags, dragging = 3.5, 8.0

// gentle and boiling are how many layers lie on the water that comes out from
// under a body's after end: one that draws in along the way it goes, and one
// cut off square. boils is for how many seconds it goes on whitening there.
// Picked by eye.
const gentle, boiling, boils = 0.2, 2.0, 0.35

// boiled is the water that comes up behind a piece of the body's after end.
func (one edge) boiled(speed float64) belt {
	square := math.Max(-one.out.X, 0)
	layers := gentle + (boiling-gentle)*square*square
	return belt{aft: speed * boils, gives: speed * square * layers *
		maths.Smooth(drags, dragging, speed)}
}

// dragged is how many layers a second the water whitens by that a dragging
// side turns over. thickens is how much further out from the side that water
// reaches for each metre aft of the body's fore end: by a flat plate it is
// some hundredth as thick as the plate is long (Prandtl), and twice that is
// stirred.
const dragged, thickens = 0.5, 0.02

// stirred is the water along a piece of the body's side that is dragged with
// it and turned over, so far back from the body's fore end.
func (one edge) stirred(speed, back float64) belt {
	wide := thickens * back
	return belt{out: wide, gives: dragged * wide *
		maths.Smooth(drags, dragging, speed)}
}

// whitens adds to how many layers a second each of a window's samples makes
// all that the line beside the body makes.
func (window *Window) whitens(makes []float64, line []edge, speed,
	fore float64) {
	for _, one := range line {
		for _, down := range [...]belt{one.thrown(speed), one.boiled(speed),
			one.stirred(speed, fore-one.at.X)} {
			window.lays(makes, one, down)
		}
	}
}

// lays adds what one piece makes in one belt: the most by the body, and none
// at the belt's far side. What is thrown furthest was the longest in the air,
// by the root of how far it went. None comes down ahead of the piece: what is
// thrown straight ahead the body runs over.
func (window *Window) lays(makes []float64, one edge, down belt) {
	if down.gives == 0 {
		return
	}
	rings := math.Ceil(math.Max(down.out, down.aft)/window.Step) + 1
	each := 2 * down.gives * one.long / (rings * window.Step * window.Step)
	for ring := 1.0 / 2; ring < rings; ring++ {
		share := ring / rings
		ahead := one.out.X*down.out*share - down.aft*math.Sqrt(share)
		window.drops(makes, one.at.X+math.Min(ahead, 0),
			one.at.Z+one.out.Z*down.out*share, each*(1-share))
	}
}

// drops adds an amount at a place to the four samples round it, by how near
// each is. A place off the window is some other window's.
func (window *Window) drops(makes []float64, ahead, across, amount float64) {
	column, row := (ahead-window.Aft)/window.Step,
		(across-window.Port)/window.Step
	if !(column >= 0 && row >= 0 && column < float64(window.Ahead-1) &&
		row < float64(window.Across-1)) {
		return
	}
	over, down := column-math.Floor(column), row-math.Floor(row)
	at := int(row)*window.Ahead + int(column)
	makes[at] += amount * (1 - over) * (1 - down)
	makes[at+1] += amount * over * (1 - down)
	makes[at+window.Ahead] += amount * (1 - over) * down
	makes[at+window.Ahead+1] += amount * over * down
}
