package thing

// A frosted mirror.
//
// A dull surface mirrors through the same small faces that spread a lamp's
// highlight. A renderer follows one of them for each sample of a pixel,
// picked among the faces the eye can see (Heitz 2018, Sampling the GGX
// Distribution of Visible Normals, JCGT 7), so that a window in it is as
// blurred as a lamp is broad. The face mirrors its Fresnel's share, and of
// that Smith's shadowing lets so much leave.

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// frostGrazing is the least a way to the eye, or a picked face, is let lie
// above a surface, so that neither is ever a way of no length. Picked: a
// ten thousandth, which no picture shows.
const frostGrazing = 1e-4

// frostWidth is the GGX width of a surface's frost: its square, as a
// satin's is, and no wider than a satin of one.
func (material *Material) frostWidth() float64 {
	rough := max(thingNought, min(material.Frost, thingUnity))
	return rough * rough
}

// FrostFace is the small face of a frosted surface that one look mirrors
// by, as the unit way it faces. Normal is the surface's own unit normal
// and toward the unit way to the eye. Along and round, each nought up to
// one, pick the face: evenly over them, the faces the eye sees are picked
// as often as it sees them.
//
// The visible faces of a GGX surface stretched by its width are the ways
// half between the eye and a cap of the sphere (Dupuy and Benyoub 2023,
// Sampling Visible GGX Normals with Spherical Caps): Heitz's faces, with no
// frame to choose about the eye.
func (material *Material) FrostFace(normal, toward maths.Vec,
	along, round float64) maths.Vec {
	east := maths.V(1, 0, 0)
	if math.Abs(normal.X) > math.Abs(normal.Z) {
		east = maths.V(0, 0, 1)
	}
	first := normal.Cross(east).Unit()
	second := normal.Cross(first).Unit()
	width := material.frostWidth()
	eye := maths.V(width*toward.Dot(first), width*toward.Dot(second),
		max(toward.Dot(normal), frostGrazing)).Unit()
	up := (thingUnity-along)*(thingUnity+eye.Z) - eye.Z
	out := math.Sqrt(max(thingNought, thingUnity-up*up))
	turn := thingPair * math.Pi * round
	half := maths.V(out*math.Cos(turn), out*math.Sin(turn), up).Add(eye)
	face := maths.V(width*half.X, width*half.Y,
		max(half.Z, frostGrazing)).Unit()
	return first.Scale(face.X).Add(second.Scale(face.Y)).
		Add(normal.Scale(face.Z)).Unit()
}

// FrostShadow is the share of the light mirrored by a face of a frosted
// surface that leaves it unshadowed by the other faces, for a way out whose
// cosine to the surface's normal is cosine: Smith's, as Microfacet has it,
// and none for a way into the surface.
func (material *Material) FrostShadow(cosine float64) float64 {
	if !(cosine > thingNought) {
		return thingNought
	}
	width := material.frostWidth()
	// a cosine a rounding over one would give a hair more than all
	return min(smith(cosine, width*width), thingUnity)
}
