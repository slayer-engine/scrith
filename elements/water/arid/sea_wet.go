// This file is the water that clings to the bodies on a sea.

package arid

import (
	"slices"

	"github.com/slayer-engine/scrith/elements/water/wet"
	"github.com/slayer-engine/scrith/maths"
)

// clearOf and clearLeast are how far out from a body's surface a place is asked
// whether it is inside the body, in squares of the body's berth and in metres
// besides. A berth lies a square or two within the skin it is of, and is closed
// over a cabin: what faces into one is dry whatever the sea does outside.
const clearOf, clearLeast = 3.0, 0.05

// Clear is how far out from a surface of the body, in metres, there is water or
// air where the surface faces out of it, and the body where it faces in.
func (passage Passage) Clear() float64 {
	if passage.Berth == nil {
		return clearLeast
	}
	return clearLeast + clearOf*passage.Berth.Step
}

// Soaked is the sea with the bodies going across it wet as far up as said, in
// the order they were put on it (Crossed), and nil for one that is dry. There
// may be more bodies than that, and they stay as they are. The sea it is made
// from is left as it was.
func (sea *Sea) Soaked(reaches []*wet.Reach) *Sea {
	made := sea.meeting(sea.coast)
	made.open, made.surf = sea.open, sea.surf
	made.passages = slices.Clone(sea.passages)
	for index, each := range reaches {
		made.passages[index].Wets = each
	}
	return made
}

// Wets is whether any of the bodies on the sea has water on it.
func (sea *Sea) Wets() bool {
	for _, passage := range sea.passages {
		if passage.Wets != nil {
			return true
		}
	}
	return false
}

// Clings is what the water on the bodies on the sea makes of a surface at a
// place, that faces out there toward who looks, for a pixel so many metres
// wide. Whatever is at a place on a body is as wet as the body is there. The
// way the water leans is in the sea's own space, as the place is.
func (sea *Sea) Clings(place, out maths.Vec, width float64) wet.Look {
	for _, passage := range sea.passages {
		if passage.Wets == nil {
			continue
		}
		body := passage.Body()
		look := passage.Wets.On(body.In(place), body.Orientation.In(out),
			width)
		if look.Damp > 0 &&
			!passage.Holds(place.Add(out.Scale(passage.Clear()))) {
			look.Tilts = body.Orientation.Out(look.Tilts)
			return look
		}
	}
	return wet.Look{}
}
