package voxel

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Kind is the solid a filled voxel is: the whole cube, or the cube cut by
// one plane. A cut keeps the part of the cube on the plane's inner side.
// Cube is the zero kind, so a grid that names no kinds is all cubes.
//
//   - A wedge is the cube cut on a diagonal through its middle, along one of
//     its twelve edges: half a cube, for a slope.
//   - A pyramid is the cube cut on the plane through the three corners next
//     to one corner, kept on that corner's side: a sixth of a cube, the
//     tetrahedron at the corner, for an outer corner.
//   - A notch is the cube with the tetrahedron at one corner cut away: five
//     sixths of a cube, for an inner corner.
type Kind uint8

// Cube is the whole voxel.
const Cube Kind = 0

// kindCount is how many kinds there are: the cube, twelve wedges, eight
// pyramids and eight notches.
const kindCount = 1 + 12 + 8 + 8

// cut is a kind's plane in a voxel's own units, the voxel from nought to
// one on each axis: it keeps the points p with Normal·(p - middle) at or
// below Offset. The cube keeps everything.
type cut struct {
	Normal maths.Vec
	Offset float64
}

// cuts is each kind's plane, in kind order: the cube, then the wedges by
// axis pair (x and y, x and z, y and z) and the signs of the cut edge, then
// the pyramids and notches by the signs of their corner, x's in the first
// bit.
var cuts = func() [kindCount]cut {
	var out [kindCount]cut
	out[Cube] = cut{Offset: math.Inf(1)}
	k := 1
	for _, pair := range [][2]int{{0, 1}, {0, 2}, {1, 2}} {
		for _, signs := range [][2]float64{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			var n [3]float64
			n[pair[0]], n[pair[1]] = signs[0], signs[1]
			out[k] = cut{Normal: maths.V(n[0], n[1], n[2]).Unit()}
			k++
		}
	}
	corner := func(bits int) maths.Vec {
		sign := func(bit int) float64 {
			if bits&bit != 0 {
				return 1
			}
			return -1
		}
		return maths.V(sign(1), sign(2), sign(4)).Scale(1 / math.Sqrt(3))
	}
	// the plane through the three corners next to a corner lies a sixth of
	// the long diagonal from the middle toward that corner
	toward := .5 / math.Sqrt(3)
	for bits := range 8 {
		// a pyramid keeps the tetrahedron at its corner, which the
		// normal faces away from
		out[k] = cut{Normal: corner(bits).Neg(), Offset: -toward}
		k++
	}
	for bits := range 8 {
		// a notch cuts the tetrahedron at the corner the normal faces
		out[k] = cut{Normal: corner(bits), Offset: toward}
		k++
	}
	return out
}()

// Wedge is the wedge kind along an edge: the edge lies along the axis not
// named by a and b, on the side of each given by the signs, which are
// kept away from. a and b are 0, 1 or 2 for x, y and z, a below b.
func Wedge(a, b int, signA, signB float64) Kind {
	pair := map[[2]int]int{{0, 1}: 0, {0, 2}: 1, {1, 2}: 2}[[2]int{a, b}]
	index := 0
	if signA < 0 {
		index += 2
	}
	if signB < 0 {
		index++
	}
	return Kind(1 + 4*pair + index)
}

// cornerBits is a corner's bits from the signs of its offset from the
// middle: x's in the first bit, set for positive.
func cornerBits(sx, sy, sz float64) int {
	bits := 0
	for i, s := range []float64{sx, sy, sz} {
		if s > 0 {
			bits |= 1 << i
		}
	}
	return bits
}

// Pyramid is the pyramid kind kept at the corner sx, sy, sz: the
// tetrahedron there.
func Pyramid(sx, sy, sz float64) Kind { return Kind(13 + cornerBits(sx, sy, sz)) }

// Notch is the notch kind with the corner at sx, sy, sz cut away.
func Notch(sx, sy, sz float64) Kind { return Kind(21 + cornerBits(sx, sy, sz)) }

// Kinds is every kind, the cube first.
func Kinds() []Kind {
	out := make([]Kind, kindCount)
	for i := range out {
		out[i] = Kind(i)
	}
	return out
}

// Keeps is whether a kind holds a point in a voxel's own units, the voxel
// from nought to one on each axis.
func (k Kind) Keeps(p maths.Vec) bool {
	c := cuts[k%kindCount]
	return c.Normal.Dot(p.Sub(maths.V(.5, .5, .5))) <= c.Offset
}

// SetKind makes the voxel at x, y, z the given kind. A place outside the
// grid is ignored, as Set ignores one.
func (g *Grid) SetKind(x, y, z int, k Kind) {
	i, ok := g.index(x, y, z)
	if !ok {
		return
	}
	if g.kinds == nil {
		if k == Cube {
			return
		}
		g.kinds = make([]Kind, len(g.cells))
	}
	g.kinds[i] = k % kindCount
}

// KindAt is the kind of the voxel at x, y, z: a cube where none was set
// and outside the grid.
func (g *Grid) KindAt(x, y, z int) Kind {
	i, ok := g.index(x, y, z)
	if !ok || g.kinds == nil {
		return Cube
	}
	return g.kinds[i]
}

// cutOn is how near, in a voxel's own units, a point must lie to a cut to
// be on its face.
const cutOn = 1e-4

// cutNormal is the normal of the cut face a point lies on, given in grid
// units, inside filled voxel x, y, z: the cut's own normal, so a slope
// faces up its slope. A point not on a cut face has none.
func (g *Grid) cutNormal(c maths.Vec, x, y, z int) (maths.Vec, bool) {
	if g.At(x, y, z) == Empty {
		return maths.Vec{}, false
	}
	cut := cuts[g.KindAt(x, y, z)]
	if math.IsInf(cut.Offset, 1) {
		return maths.Vec{}, false
	}
	local := c.Sub(maths.V(float64(x)+.5, float64(y)+.5, float64(z)+.5))
	if math.Abs(cut.Normal.Dot(local)-cut.Offset) > cutOn {
		return maths.Vec{}, false
	}
	return cut.Normal, true
}

// enter is where, between in and out, a ray in voxel units first meets
// the kind's solid: from in when in is already inside the cut, at the cut
// when the ray crosses into it, and not at all when it stays outside.
// origin is the ray's start in the voxel's own units, and way its
// direction in voxel units per unit of distance along it.
func (k Kind) enter(origin, way maths.Vec, in, out float64) (float64, bool) {
	c := cuts[k%kindCount]
	if math.IsInf(c.Offset, 1) {
		return in, true
	}
	middle := maths.V(.5, .5, .5)
	at := func(t float64) float64 { return c.Normal.Dot(origin.Add(way.Scale(t)).Sub(middle)) - c.Offset }
	first, last := at(in), at(out)
	switch {
	case first <= 0:
		return in, true
	case last <= 0:
		return in + (out-in)*first/(first-last), true
	}
	return 0, false
}
