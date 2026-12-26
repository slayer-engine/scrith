package wake

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// quad is the two faces of a flat four-cornered piece of skin.
func quad(one, two, three, four maths.Vec) []Face {
	return []Face{{one, two, three}, {one, three, four}}
}

// prism is a body whose level outline is the same at every height: its
// sides, its bottom, and no lid. The outline runs round once.
func prism(outline []maths.Vec, bottom, top float64) []Face {
	var faces []Face
	at := func(index int, height float64) maths.Vec {
		corner := outline[index%len(outline)]
		return maths.V(corner.X, height, corner.Z)
	}
	for index := range outline {
		faces = append(faces, quad(at(index, bottom), at(index+1, bottom),
			at(index+1, top), at(index, top))...)
		faces = append(faces, Face{at(0, bottom), at(index, bottom),
			at(index+1, bottom)})
	}
	return faces
}

// box is a prism with a level outline of four square corners.
func box(aft, fore, port, starboard, bottom, top float64) []Face {
	return prism([]maths.Vec{{X: aft, Z: port}, {X: fore, Z: port},
		{X: fore, Z: starboard}, {X: aft, Z: starboard}}, bottom, top)
}

// wedge is an upright bow: its stem at nought, its sides opening aft at an
// angle from the middle line over so many metres, then running straight to
// its after end.
func wedge(angle, entrance, long, draught float64) []Face {
	half := entrance * math.Tan(angle)
	return prism([]maths.Vec{{}, {X: -entrance, Z: half},
		{X: -long, Z: half}, {X: -long, Z: -half},
		{X: -entrance, Z: -half}}, -draught, 1)
}

// tilted is a body's faces leaned over to starboard by an angle, about the
// line ahead through its frame's origin.
func tilted(faces []Face, angle float64) []Face {
	sin, cos := math.Sincos(angle)
	made := make([]Face, len(faces))
	for index, face := range faces {
		for corner, place := range face {
			made[index][corner] = maths.V(place.X,
				place.Y*cos-place.Z*sin, place.Y*sin+place.Z*cos)
		}
	}
	return made
}

// bodyOf is the body of some faces, for a test that needs one made.
func bodyOf(t *testing.T, faces []Face) *Body {
	t.Helper()
	body, err := NewBody(faces)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// raisedBy is the pattern a body raises at a speed in water nothing stirs,
// for a test that needs one made.
func raisedBy(t *testing.T, faces []Face, speed float64) *Raised {
	t.Helper()
	raised, err := bodyOf(t, faces).Raise(speed, Water{})
	if err != nil {
		t.Fatal(err)
	}
	return raised
}
