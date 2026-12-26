// This file is the foam that lies on the sea, and the lace it lies in.

package arid

import (
	"github.com/slayer-engine/scrith/elements/water/foam"
	"github.com/slayer-engine/scrith/elements/water/whitecap"
	"github.com/slayer-engine/scrith/maths"
)

// Capped is the sea with the foam on it that its own waves have left where they
// broke. The caps have to be of the same waves at the same time. Any others lie
// where no crest is.
func (sea *Sea) Capped(caps *whitecap.Caps) *Sea {
	made := sea.meeting(sea.coast)
	made.open, made.surf, made.caps = sea.open, sea.surf, caps
	return made
}

// White is what a pixel width metres wide shows of the foam at a place on the
// sea: what the bodies going across it have left there, and what its own waves
// left where they broke (Capped). Its lace goes with the water, to and fro as
// the waves pass under it.
//
// The place is taken down through the bands to where the water there would lie
// if no wave had moved it. A band's own whitecaps lie where that band and the
// longer ones have not moved it.
func (sea *Sea) White(point maths.Vec, width float64) foam.Shown {
	var lies foam.Foam
	for _, passage := range sea.passages {
		at := passage.In(point)
		lies = lies.Plus(passage.Raised.White(at.X, at.Z))
	}
	if sea.caps == nil && lies == (foam.Foam{}) {
		return foam.Shown{}
	}
	east, south := point.X, point.Z
	for band := range sea.bands {
		east, south = sea.under(band, east, south)
		lies = lies.Plus(sea.caps.Lying(band, east, south, width))
	}
	if lies == (foam.Foam{}) {
		return foam.Shown{}
	}
	return lies.Laced(east, south, width)
}

// under is where the water at a place on the open sea would lie had one band
// not moved it, given where it lies when the longer ones have not (Sea.waves).
func (sea *Sea) under(band int, east, south float64) (restEast,
	restSouth float64) {
	field := sea.bands[band]
	_, pushEast, pushNorth := carriedSample(field, field.Extent/2+east,
		field.Extent/2-south)
	return east - pushEast, south + pushNorth
}
