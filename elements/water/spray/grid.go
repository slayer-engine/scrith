// This file is the grid a cloud is laid on: how thick the air is with drops,
// cell by cell, in the level frame of the body that threw them. Most of the
// room round a body has no spray in it, so the cells come in small bricks, and
// a brick with nothing in it is not there.

package spray

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// brickSide is how many cells long a brick is each way.
const brickSide = 16

// brick is a cube of cells, x fastest, then y, then z: how much area of drops
// there is in each, in square metres a cubic metre, which is how much of a
// look's light a metre of it takes.
type brick [brickSide * brickSide * brickSide]float32

// Cloud is the spray over a body at one moment, on a level grid.
type Cloud struct {
	// low is the grid's lowest corner, and step how long a cell is, in metres.
	low  maths.Vec
	step float64
	// bricks are its cells, x fastest, then y, then z, and size how many
	// bricks it is long each way.
	bricks []*brick
	size   [3]int
	// level is the cloud's frame on the sea, and stands how high the water
	// stands at a place east and south there.
	level  maths.Subspace
	stands func(east, south float64) float64
}

// fleck is drops of one size that left one place in the water over one while,
// as they are now: a thread of them between two places in the cloud's frame,
// how wide it has spread, and how much area they have between them.
type fleck struct {
	one, other  maths.Vec
	wide, faces float64
}

// over is a cloud of empty cells that has room for some flecks. Its cells stay
// where they are in the frame from one moment to the next.
func over(flecks []fleck, step float64) *Cloud {
	if len(flecks) == 0 {
		return &Cloud{step: step}
	}
	box := maths.EmptyBounds()
	for _, one := range flecks {
		each := one.bounds()
		box.Min, box.Max = lower(box.Min, each.Min),
			higher(box.Max, each.Max)
	}
	long := brickSide * step
	low := maths.V(math.Floor(box.Min.X/long), math.Floor(box.Min.Y/long),
		math.Floor(box.Min.Z/long))
	made := &Cloud{low: low.Scale(long), step: step, size: [3]int{
		int(math.Floor(box.Max.X/long)-low.X) + 1,
		int(math.Floor(box.Max.Y/long)-low.Y) + 1,
		int(math.Floor(box.Max.Z/long)-low.Z) + 1}}
	made.bricks = make([]*brick, made.size[0]*made.size[1]*made.size[2])
	return made
}

// bounds is the box round a fleck, out to its rim.
func (one fleck) bounds() maths.Box {
	rim := maths.V(one.wide, one.wide, one.wide)
	return maths.Box{Min: lower(one.one, one.other).Sub(rim),
		Max: higher(one.one, one.other).Add(rim)}
}

// lower is the lowest corner of the box round two places.
func lower(one, other maths.Vec) maths.Vec {
	return maths.V(math.Min(one.X, other.X), math.Min(one.Y, other.Y),
		math.Min(one.Z, other.Z))
}

// higher is the highest corner of the box round two places.
func higher(one, other maths.Vec) maths.Vec {
	return maths.V(math.Max(one.X, other.X), math.Max(one.Y, other.Y),
		math.Max(one.Z, other.Z))
}

// block is some of a cloud's cells: from low up to and not including high,
// along each axis.
type block struct{ low, high [3]int }

// covered is the cells whose middles are in a box.
func (cloud *Cloud) covered(box maths.Box) block {
	low := box.Min.Sub(cloud.low).Scale(1 / cloud.step)
	high := box.Max.Sub(cloud.low).Scale(1 / cloud.step)
	first := func(value float64) int {
		return max(0, int(math.Ceil(value-half)))
	}
	last := func(value float64, size int) int {
		return min(size*brickSide, int(math.Floor(value-half))+1)
	}
	return block{low: [3]int{first(low.X), first(low.Y), first(low.Z)},
		high: [3]int{last(high.X, cloud.size[0]), last(high.Y,
			cloud.size[1]), last(high.Z, cloud.size[2])}}
}

// middle is the middle of a cell in the cloud's frame.
func (cloud *Cloud) middle(x, y, z int) maths.Vec {
	return cloud.low.Add(maths.V(float64(x)+half, float64(y)+half,
		float64(z)+half).Scale(cloud.step))
}

// brickOf is which brick a cell is in, and which of its cells it is.
func (cloud *Cloud) brickOf(x, y, z int) (which, cell int) {
	return (z/brickSide*cloud.size[1]+y/brickSide)*cloud.size[0] +
			x/brickSide,
		(z%brickSide*brickSide+y%brickSide)*brickSide + x%brickSide
}

// at is how thick a cell is, or nought for one off the grid.
func (cloud *Cloud) at(x, y, z int) float64 {
	if x < 0 || y < 0 || z < 0 || x >= cloud.size[0]*brickSide ||
		y >= cloud.size[1]*brickSide || z >= cloud.size[2]*brickSide {
		return 0
	}
	which, cell := cloud.brickOf(x, y, z)
	if cloud.bricks[which] == nil {
		return 0
	}
	return float64(cloud.bricks[which][cell])
}

// put adds to a cell, and makes its brick where it is the first.
func (cloud *Cloud) put(x, y, z int, more float64) {
	which, cell := cloud.brickOf(x, y, z)
	if cloud.bricks[which] == nil {
		cloud.bricks[which] = &brick{}
	}
	cloud.bricks[which][cell] += float32(more)
}

// between is how thick the cloud is at a place, read between the middles of
// the cells round it.
func (cloud *Cloud) between(place maths.Vec) float64 {
	at := place.Sub(cloud.low).Scale(1 / cloud.step).
		Sub(maths.V(half, half, half))
	x, y, z := math.Floor(at.X), math.Floor(at.Y), math.Floor(at.Z)
	var sum float64
	for corner := range 8 {
		east, up, south := corner&1, corner>>1&1, corner>>2
		sum += shared(at.X-x, east) * shared(at.Y-y, up) *
			shared(at.Z-z, south) *
			cloud.at(int(x)+east, int(y)+up, int(z)+south)
	}
	return sum
}

// shared is the share the nearer or the further of two cells has in what is
// between them, part of the way from the one to the other.
func shared(part float64, further int) float64 {
	if further == 0 {
		return 1 - part
	}
	return part
}

// broad is how many cells wide a fleck may be, from its middle to its rim, and
// be laid cell by cell. A wider one is laid on cells twice as long, and read
// from between them: a mist a metre wide would touch thirty thousand cells of
// a skiff's cloud, and is too smooth to show one of them.
const broad = 6

// lay adds some flecks to the cloud, a slab one brick thick at a time, each by
// one worker and the flecks in their order, so that the sums are the same
// however many work.
func (cloud *Cloud) lay(flecks []fleck) {
	slabs := make([][]int32, cloud.size[2])
	var broader []fleck
	for index, one := range flecks {
		if one.wide > broad*cloud.step {
			broader = append(broader, one)
			continue
		}
		cells := cloud.covered(one.bounds())
		for z := cells.low[2] / brickSide; z*brickSide < cells.high[2]; z++ {
			slabs[z] = append(slabs[z], int32(index))
		}
	}
	inParallel(len(slabs), func(slab int) {
		for _, index := range slabs[slab] {
			cloud.stroke(flecks[index], slab)
		}
	})
	if len(broader) > 0 {
		coarse := over(broader, 2*cloud.step)
		coarse.lay(broader)
		cloud.add(coarse)
	}
}

// ball and rod are how much a fleck one metre wide holds that is one thick in
// its middle and thins as (1-r²)³ to its rim: its two round ends together,
// and each metre between them.
const ball, rod = 64 * math.Pi / 315, math.Pi / 4

// stroke adds the part of one fleck that is in a slab one brick thick.
func (cloud *Cloud) stroke(one fleck, slab int) {
	along := one.other.Sub(one.one)
	squared := math.Max(along.Dot(along), least)
	thick := one.faces / (one.wide * one.wide *
		(ball*one.wide + rod*math.Sqrt(squared)))
	cells := cloud.covered(one.bounds())
	for z := max(cells.low[2], slab*brickSide); z < min(cells.high[2],
		(slab+1)*brickSide); z++ {
		for y := cells.low[1]; y < cells.high[1]; y++ {
			for x := cells.low[0]; x < cells.high[0]; x++ {
				from := cloud.middle(x, y, z).Sub(one.one)
				part := math.Min(1, math.Max(0, from.Dot(along)/squared))
				off := from.Sub(along.Scale(part)).Scale(1 / one.wide)
				if left := 1 - off.Dot(off); left > 0 {
					cloud.put(x, y, z, thick*left*left*left)
				}
			}
		}
	}
}

// least is the square of how short a thread is, in metres, that is as good as
// a place.
const least = 1e-12

// add adds a cloud of longer cells to this one, read from between them.
func (cloud *Cloud) add(coarse *Cloud) {
	long := brickSide * cloud.step
	edge := maths.V(coarse.step, coarse.step, coarse.step)
	inParallel(len(cloud.bricks), func(which int) {
		x, y := which%cloud.size[0], which/cloud.size[0]%cloud.size[1]
		z := which / cloud.size[0] / cloud.size[1]
		low := cloud.low.Add(maths.V(float64(x), float64(y),
			float64(z)).Scale(long))
		if !coarse.any(maths.Box{Min: low.Sub(edge),
			Max: low.Add(maths.V(long, long, long)).Add(edge)}) {
			return
		}
		for cell := range brickSide * brickSide * brickSide {
			x, y, z := x*brickSide+cell%brickSide,
				y*brickSide+cell/brickSide%brickSide,
				z*brickSide+cell/brickSide/brickSide
			if more := coarse.between(cloud.middle(x, y, z)); more > 0 {
				cloud.put(x, y, z, more)
			}
		}
	})
}

// any is whether one of the bricks a box reaches into is there.
func (cloud *Cloud) any(box maths.Box) bool {
	cells := cloud.covered(box)
	for z := cells.low[2] / brickSide; z*brickSide < cells.high[2]; z++ {
		for y := cells.low[1] / brickSide; y*brickSide < cells.high[1]; y++ {
			for x := cells.low[0] / brickSide; x*brickSide <
				cells.high[0]; x++ {
				if cloud.bricks[(z*cloud.size[1]+y)*cloud.size[0]+x] != nil {
					return true
				}
			}
		}
	}
	return false
}

// cut takes out of the cloud what is under the water: all of a cell that is
// wholly under it, and part of one that is partly. What is read between the
// cells is cut once more, place by place (see wet).
func (cloud *Cloud) cut(round Round) {
	cloud.level, cloud.stands = round.Level, round.Stands
	inParallel(cloud.size[0]*cloud.size[2]*brickSide, func(row int) {
		z, column := row/cloud.size[0], row%cloud.size[0]
		for x := column * brickSide; x < (column+1)*brickSide; x++ {
			stands, known := 0.0, false
			for y := 0; y < cloud.size[1]*brickSide; y++ {
				which, cell := cloud.brickOf(x, y, z)
				if cloud.bricks[which] == nil {
					y += brickSide - 1
					continue
				}
				if !known {
					on := round.Level.Out(cloud.middle(x, 0, z))
					stands = (round.Stands(on.X, on.Z) - cloud.low.Y) /
						cloud.step
					known = true
				}
				if float64(y) >= stands {
					break
				}
				cloud.bricks[which][cell] *= float32(math.Max(0,
					float64(y)+1-stands))
			}
		}
	})
}

// awash is how far over the water a place still counts as in it, in metres: a
// thousandth of a millimetre, since one place worked out in two ways is not
// quite one place.
const awash = 1e-6

// wet is whether a place in the cloud's frame is in the water. A cell that the
// surface goes through keeps some of its drops, and reading between the cells
// has those reach a cell's length under it.
func (cloud *Cloud) wet(place maths.Vec) bool {
	on := cloud.level.Out(place)
	return on.Y < cloud.stands(on.X, on.Z)+awash
}

// Faces is how much area all the drops in the air have between them, seen from
// one side, in square metres: what the cloud would shade with none behind
// another.
func (cloud *Cloud) Faces() float64 {
	var sum float64
	for _, each := range cloud.bricks {
		if each == nil {
			continue
		}
		for _, thick := range each {
			sum += float64(thick)
		}
	}
	return sum * cloud.step * cloud.step * cloud.step
}
