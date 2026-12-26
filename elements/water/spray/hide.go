// This file is the outside of a body that is posed anew at each moment: an
// animal that swims, or anything that goes in and out of the water by a way of
// its own. Its faces keep their order and their number, so a patch of its skin
// is the same pieces of the same faces wherever they have gone.

package spray

import (
	"math"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// hide is which pieces of a closed skin's faces each of its patches is.
type hide struct {
	// grain is how far apart the patches are, in metres, and count how many
	// there are.
	grain  float64
	count  int
	pieces []piece
	// turned is one where the faces go round so that they face out, and less
	// one where they face in.
	turned float64
	// thick is half how thick the body is, in metres: as thick as a ball is
	// that holds as much for as much skin.
	thick float64
}

// piece is a piece of one of a hide's faces: which face, where on it, what part
// of its area, and the patch it is in.
type piece struct {
	face, patch int
	at          lying
	part        float64
}

// hideOf sorts the faces of a closed skin into patches of a grain, in metres,
// by where they are and the way they face at one moment. The skin may be of
// many closed pieces, whose faces all go round the same way.
func hideOf(faces []wake.Face, grain float64) *hide {
	made := &hide{grain: grain, turned: 1}
	rooms := map[room]int{}
	var holds, covers float64
	for index, face := range faces {
		out, area := facing(face)
		if area == 0 {
			continue
		}
		holds += face[0].Dot(out) * area / corners
		covers += area
		cut(face, grain, func(at lying, part float64) {
			in := roomOf(at.on(face), out, grain)
			which, known := rooms[in]
			if !known {
				which = len(rooms)
				rooms[in] = which
			}
			made.pieces = append(made.pieces, piece{face: index,
				patch: which, at: at, part: part})
		})
	}
	made.count = len(rooms)
	if holds < 0 {
		made.turned = -1
	}
	// an open sheet has no thickness, and is taken as the thinnest there is
	made.thick = math.Max(corners*math.Abs(holds)/math.Max(covers, least),
		least)
	return made
}

// standing is a patch of a hide at a moment, on the sea. looks is the way out
// of each part of it as long as that part's area, all together. over is how far
// it is over the water, in metres and less than nought for one that is under,
// and east and south how steeply the water climbs there each way.
type standing struct {
	patch
	looks             maths.Vec
	over, east, south float64
}

// posed is the hide's patches as its faces are at some moment on some water.
// They must be the faces the hide was made of, in their order.
func (hide *hide) posed(faces []wake.Face, water sheet) []standing {
	made := make([]standing, hide.count)
	last, out, area := -1, maths.Vec{}, 0.0
	for _, one := range hide.pieces {
		if one.face != last {
			last = one.face
			out, area = facing(faces[last])
		}
		// a face may shut up to nothing as the body bends, and is still there
		held, part := &made[one.patch], math.Max(area*one.part, least)
		held.at = held.at.Add(one.at.on(faces[last]).Scale(part))
		held.looks = held.looks.Add(out.Scale(part * hide.turned))
		held.area += part
	}
	for index := range made {
		each := &made[index]
		each.at = each.at.Scale(1 / each.area)
		each.out = each.looks.Unit()
		each.over = each.at.Y - water.at(each.at)
		each.east, each.south = water.climbs(each.at)
	}
	return made
}

// climbs is how steeply the water climbs at a place to the east and the south,
// from how it stands to each side there.
func (water sheet) climbs(place maths.Vec) (east, south float64) {
	aside, along := maths.V(meshed, 0, 0), maths.V(0, 0, meshed)
	return (water.at(place.Add(aside)) - water.at(place.Sub(aside))) /
			(2 * meshed),
		(water.at(place.Add(along)) - water.at(place.Sub(along))) /
			(2 * meshed)
}

// Stance is how a body stands on the sea at one moment, and the water round it.
type Stance struct {
	// When is the moment, in seconds.
	When float64
	// fine and coarse are its two kinds of patches (Splash).
	fine, coarse []standing
}

// middle is the middle of the body's skin.
func (stance Stance) middle() maths.Vec {
	var sum maths.Vec
	var area float64
	for _, each := range stance.coarse {
		sum, area = sum.Add(each.at.Scale(each.area)), area+each.area
	}
	return sum.Scale(1 / math.Max(area, least))
}

// seen is one kind of a body's patches at some moments one after another.
type seen struct {
	when    []float64
	patches [][]standing
}

// last is the number of the last of the moments.
func (seen seen) last() int { return len(seen.when) - 1 }

// goes is how fast a patch goes up to one of the moments from the one before,
// and which way, in metres a second.
func (seen seen) goes(moment, patch int) maths.Vec {
	return seen.patches[moment][patch].at.
		Sub(seen.patches[moment-1][patch].at).
		Scale(1 / (seen.when[moment] - seen.when[moment-1]))
}

// since is for how many seconds a patch has been where it is at the last of the
// moments, out of the water or in it, and at which of them it was first there.
// One that was there at all of them has been so for no time it could be told.
func (seen seen) since(patch int) (seconds float64, first int, known bool) {
	last := seen.last()
	is := seen.patches[last][patch].over > 0
	for first = last; first > 0; first-- {
		was, comes := seen.patches[first-1][patch].over,
			seen.patches[first][patch].over
		if (was > 0) != is {
			return seen.when[last] - seen.when[first] +
				(seen.when[first]-seen.when[first-1])*
					comes/(comes-was), first, true
		}
	}
	return 0, 0, false
}
