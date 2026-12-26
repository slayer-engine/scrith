// This file is the sky as it is seen from under flat water: all of it through a
// round window straight overhead, and past the window's edge the water itself,
// mirrored.

package dapple

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Window is what a look finds where it goes through the surface of the water.
type Window struct {
	// Way is the way it goes on beyond, one long.
	Way maths.Vec
	// Share is how much of the light from there comes in. The rest of one is
	// how much of the water's own light is thrown back down instead.
	//
	// The window holds the whole sky, so the sky is brighter in it than over
	// the water. That is not counted, for what the light then falls on looks as
	// much darker from the air (Dims).
	Share float64
}

// Opens is what a look along a way, one long, finds from in water of an index.
// Where it goes no way up, or so aslant that the surface mirrors all of the
// water, it finds nothing of the sky.
func Opens(way maths.Vec, index float64) Window {
	out := maths.V(way.X*index, 0, way.Z*index)
	up := 1 - out.Dot(out)
	if way.Y <= 0 || up <= 0 {
		return Window{}
	}
	out.Y = math.Sqrt(up)
	return Window{Way: out, Share: 1 - maths.Fresnel(out.Y, index)}
}

// Enters is Opens the other way about, for light that comes from along a way up
// in the air, one long: the way to it from in the water, and how much of it
// gets in.
//
// It is for light that is to land on what is under the water. Looks out from an
// upright side there seldom meet the window, and a mean of the few that do is
// grainy. Looks that begin in the air all come in by it.
func Enters(way maths.Vec, index float64) Window {
	in := maths.V(way.X/index, 0, way.Z/index)
	in.Y = math.Sqrt(1 - in.Dot(in))
	return Window{Way: in, Share: 1 - maths.Fresnel(way.Y, index)}
}

// Dims is how bright a thing in water of an index looks from the air over it,
// as a share of how bright it is in the water: its light spreads as it comes
// out. So a white stone just under a pond looks half as white as one beside it.
//
// What the surface mirrors and what the water takes come off that besides.
func Dims(index float64) float64 { return 1 / (index * index) }
