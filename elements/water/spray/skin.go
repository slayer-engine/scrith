// This file is a body's outside as small patches, each with one way to face:
// all there is of a body for finding where it throws water.

package spray

import (
	"math"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// corners is how many corners a face has, and half of anything one half.
const corners, half = 3, 1.0 / 2

// grains is how many squares of its berth a patch of a body is across: ten
// centimetres on a yacht of thirty metres.
const grains = 5

// facings is how many kinds of facing there are each way along each axis. The
// two sides of a strut may lie in one patch's room, and its rounded front
// with them, and only what faces much alike is taken together.
const facings = 3

// probed is how far through the skin its two sides are asked for the body, in
// squares of its berth, and probedDeep and probedDeeper how much further that
// is for skin that lies level, in metres and for each metre from the mean
// level. A berth's levels are so far apart.
const probed, probedDeep, probedDeeper = 2.5, 0.06, 0.12

// patch is a small piece of a body's outside: its middle, the way out of the
// body there, and its area in square metres.
type patch struct {
	at, out maths.Vec
	area    float64
}

// Skin is the outside of a body, in the frame its faces were given in.
type Skin struct {
	patches []patch
	// grain is how far apart the patches are, in metres, and berth the room the
	// body inside takes up.
	grain float64
	berth *wake.Berth
}

// NewSkin is the outside of some faces, whose body keeps the water out of a
// berth. A face with the body on both sides of it is inside, and one with none
// on either is a loose sheet; neither is any of the outside.
func NewSkin(faces []wake.Face, berth *wake.Berth) *Skin {
	made := &gathered{berth: berth, places: map[room]int{},
		skin: &Skin{grain: grains * berth.Step, berth: berth}}
	for _, face := range faces {
		out, area := facing(face)
		if area == 0 {
			continue
		}
		cut(face, made.skin.grain, func(shares lying, part float64) {
			made.take(patch{out: out, at: shares.on(face),
				area: area * part})
		})
	}
	return made.settled()
}

// facing is the way a face faces, one of the two, as long as one, and its area
// in square metres. A face of no size faces no way.
func facing(face wake.Face) (out maths.Vec, area float64) {
	across := face[1].Sub(face[0]).Cross(face[2].Sub(face[0]))
	doubled := across.Len()
	if doubled == 0 {
		return maths.Vec{}, 0
	}
	return across.Scale(1 / doubled), doubled * half
}

// Grain is how far apart the skin's patches are, in metres.
func (skin *Skin) Grain() float64 { return skin.grain }

// room is the cell of a grid of one grain a patch's middle is in, and the kind
// of way it faces.
type room struct{ x, y, z, east, up, south int }

// roomOf is the room of a place on skin that faces out so.
func roomOf(at, out maths.Vec, grain float64) room {
	return room{int(math.Floor(at.X / grain)), int(math.Floor(at.Y / grain)),
		int(math.Floor(at.Z / grain)), int(math.Round(out.X * facings)),
		int(math.Round(out.Y * facings)), int(math.Round(out.Z * facings))}
}

// gathered is a skin being gathered from the pieces of faces.
type gathered struct {
	berth  *wake.Berth
	places map[room]int
	skin   *Skin
}

// lying is where on a face a place is: the share of it each corner has, all of
// them together one. It is there on the face however the face lies.
type lying [corners]float64

// on is the place on a face as it lies now.
func (shares lying) on(face wake.Face) maths.Vec {
	return face[0].Scale(shares[0]).Add(face[1].Scale(shares[1])).
		Add(face[2].Scale(shares[2]))
}

// cut gives take the middles of a face's pieces and what part of the face each
// is: strips across its longest side, and each strip in pieces, none longer or
// broader than a grain. A stay is thirty metres of triangles a finger wide, and
// is cut along alone.
func cut(face wake.Face, grain float64, take func(at lying, part float64)) {
	longest := 0
	for side := range corners {
		if length(face, side) > length(face, longest) {
			longest = side
		}
	}
	from, to := face[longest], face[(longest+1)%corners]
	tip, base := face[(longest+2)%corners], to.Sub(from)
	foot := tip.Sub(from).Dot(base) / base.Dot(base)
	high := tip.Sub(from.Add(base.Scale(foot))).Len()
	strips := math.Ceil(base.Len() / grain)
	// how high each strip stands of the whole height, and all of them
	stands := func(at float64) float64 {
		return math.Min(at/foot, (1-at)/(1-foot))
	}
	var all float64
	for strip := range int(strips) {
		all += stands((float64(strip) + half) / strips)
	}
	for strip := range int(strips) {
		at := (float64(strip) + half) / strips
		pieces := math.Ceil(high * stands(at) / grain)
		for piece := range int(pieces) {
			up := stands(at) * (float64(piece) + half) / pieces
			var shares lying
			shares[longest] = 1 - at - up*(1-foot)
			shares[(longest+1)%corners] = at - up*foot
			shares[(longest+2)%corners] = up
			take(shares, stands(at)/all/pieces)
		}
	}
}

// length is how long a side of a face is, by the corner it begins at.
func length(face wake.Face, side int) float64 {
	return face[(side+1)%corners].Sub(face[side]).Len()
}

// take turns a piece's way out to where the body is not, and adds it to the
// patch it lies in. A piece with the body on both sides or on neither is left.
func (made *gathered) take(one patch) {
	through := one.out.Scale(probed * made.berth.Step).Add(maths.V(0,
		one.out.Y*(probedDeep+probedDeeper*math.Abs(one.at.Y)), 0))
	ahead := made.berth.Holds(one.at.Add(through))
	if ahead == made.berth.Holds(one.at.Sub(through)) {
		return
	}
	if ahead {
		one.out = one.out.Neg()
	}
	in := roomOf(one.at, one.out, made.skin.grain)
	place, known := made.places[in]
	if !known {
		place = len(made.skin.patches)
		made.places[in] = place
		made.skin.patches = append(made.skin.patches, patch{})
	}
	held := &made.skin.patches[place]
	held.at = held.at.Add(one.at.Scale(one.area))
	held.out = held.out.Add(one.out.Scale(one.area))
	held.area += one.area
}

// settled is the skin with each patch's sums made means. A stripe of paint a
// hair off the hull is a second skin, and the two are one side to the water:
// no patch has more area than one sheet across its room.
func (made *gathered) settled() *Skin {
	most := math.Sqrt2 * made.skin.grain * made.skin.grain
	for index := range made.skin.patches {
		each := &made.skin.patches[index]
		each.at = each.at.Scale(1 / each.area)
		each.out = each.out.Unit()
		each.area = math.Min(each.area, most)
	}
	return made.skin
}
