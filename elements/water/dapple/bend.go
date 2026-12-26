// This file is what a small piece of water does to the sun's light: bends what
// it lets in, and throws the rest back.

package dapple

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Sun is a light so far off that all of it comes one way.
type Sun struct {
	// Toward is the way to it, one long, and Size how wide it looks, in
	// radians: nought for a point.
	Toward maths.Vec
	Size   float64
}

// bend is the sun over some water, and which of its light is asked for.
type bend struct {
	toward maths.Vec
	// index is how many times slower light goes in the water than in air.
	index float64
	// thrown is whether the light is what the water throws back up, and not what
	// it lets in.
	thrown bool
	// blurs is how much the ways from the sun's disc vary along either way
	// across it, once they are bent.
	blurs float64
}

// turned is what water of an index does with a sun's light: what it throws back
// up of it, or what it lets in.
func turned(sun Sun, index float64, thrown bool) bend {
	made := bend{toward: sun.Toward, index: index, thrown: thrown,
		blurs: sun.Size * sun.Size * numbers.Disc}
	if !thrown {
		// by how much smaller the disc looks from under flat water
		made.blurs /= index * index
	}
	return made
}

// beam is the light that leaves a small piece of water.
type beam struct {
	// way is the way it goes, one long, and byAhead and byAcross how that
	// changes as the water climbs a metre more in a metre ahead, or to
	// starboard.
	way, byAhead, byAcross maths.Vec
	// light is how much there is of it for each square metre of the sea's
	// level, as a share of what the sun lands on a square metre facing it.
	light float64
}

// off is the light that leaves water that climbs so far in a metre ahead, and
// to starboard. Water that faces away from the sun sends none.
func (bend bend) off(onAhead, onAcross float64) beam {
	long := math.Sqrt(onAhead*onAhead + 1 + onAcross*onAcross)
	out := maths.V(-onAhead/long, 1/long, -onAcross/long)
	faces := bend.toward.Dot(out)
	if faces <= 0 {
		return beam{}
	}
	share := maths.Fresnel(faces, bend.index)
	// the way is so much of the way out, less so much of the way to the sun
	outward, back, grows := 2*faces, 1.0, 2.0
	if !bend.thrown {
		share = 1 - share
		back = 1 / bend.index
		inside := math.Sqrt(1 - back*back*(1-faces*faces))
		outward = back*faces - inside
		grows = back - back*back*faces/inside
	}
	made := beam{way: out.Scale(outward).Sub(bend.toward.Scale(back)),
		light: faces * long * share}
	changes := func(leans maths.Vec) maths.Vec {
		tips := leans.Sub(out.Scale(leans.Dot(out))).Scale(1 / long)
		return out.Scale(grows * bend.toward.Dot(tips)).
			Add(tips.Scale(outward))
	}
	made.byAhead = changes(maths.V(-1, 0, 0))
	made.byAcross = changes(maths.V(0, 0, -1))
	return made
}

// spread is how the light of one square lies on the plane across its way: that
// plane's two ways, and how much it varies along each and between them.
type spread struct {
	one, other                   maths.Vec
	oneOne, oneOther, otherOther float64
}

// aslant is how far along an axis a way may go, as a share of it, for that axis
// to find a way across it by.
const aslant = 0.7

// across is no light on the plane across a way.
func across(way maths.Vec) spread {
	axis := maths.XAxis
	if math.Abs(way.X) > aslant {
		axis = maths.ZAxis
	}
	one := way.Cross(axis).Unit()
	return spread{one: one, other: way.Cross(one)}
}

// takes spreads the light out along a way in space, as far to each side.
func (lies *spread) takes(way maths.Vec) {
	one, other := way.Dot(lies.one), way.Dot(lies.other)
	lies.oneOne += one * one
	lies.oneOther += one * other
	lies.otherOther += other * other
}

// at is what share of the light there is in a square metre of the plane at a
// place off its middle, when it varies so much more every way.
func (lies spread) at(off maths.Vec, more float64) float64 {
	one, other := off.Dot(lies.one), off.Dot(lies.other)
	oneOne, otherOther := lies.oneOne+more, lies.otherOther+more
	area := oneOne*otherOther - lies.oneOther*lies.oneOther
	away := (one*one*otherOther - 2*one*other*lies.oneOther +
		other*other*oneOne) / area
	return math.Exp(-away/2) / (2 * math.Pi * math.Sqrt(area))
}
