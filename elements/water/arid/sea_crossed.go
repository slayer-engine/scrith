// This file is the sea with bodies going across it: each body's pattern of
// waves (package wake) laid on the sea where the body is, turned the way it
// goes, and added to the sea's own height and slope.

package arid

import (
	"errors"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/elements/water/dapple"
	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/elements/water/wet"
	"github.com/slayer-engine/scrith/maths"
)

// Passage is one body going across a sea at one moment: the pattern it
// raises, where its frame's origin is on the sea, in metres east and south,
// and the way it goes, in radians clockwise from north.
type Passage struct {
	Raised      *wake.Raised
	East, South float64
	Heading     float64
	// Berth is the room the body takes up as it sits on flat water, where
	// the sea has no surface, or nil for one that keeps no water out.
	Berth *wake.Berth
	// Pose is how the body stands now, in its own frame, off how it stood
	// when its pattern and its berth were found: how it has been leaned
	// since, and what the waves do to it (Sea.Ridden). An empty one is as it
	// was. The berth goes with it, and the pattern does not.
	Pose maths.Subspace
	// Wets is how high up the body the water has come of late, or nil for one
	// that is dry (Sea.Clings). It goes with the body as the berth does.
	Wets *wet.Reach
	// Dapples is the water round the body that light comes to it by, in the
	// body's level frame, or nil where none is found (Sea.Dappled).
	Dapples      *dapple.Sheet
	lightingOnly bool // synthetic room from Dappled
}

// course is the way a passage goes and the way to its starboard, as unit
// vectors on the sea.
func (passage Passage) course() (ahead, starboard maths.Vec) {
	sin, cos := math.Sincos(passage.Heading)
	return maths.V(sin, 0, -cos), maths.V(cos, 0, sin)
}

// Level is the body's own frame on the sea: ahead of its origin, up and to
// starboard, level whatever the waves do.
func (passage Passage) Level() maths.Subspace {
	ahead, starboard := passage.course()
	return maths.Subspace{Origin: maths.V(passage.East, 0, passage.South),
		Orientation: maths.Orientation{X: ahead, Y: maths.Up, Z: starboard}}
}

// Body is the frame the body's faces were given in, on the sea as the body
// stands now: its level frame, and in that its pose.
func (passage Passage) Body() maths.Subspace {
	return passage.Pose.Within(passage.Level())
}

// In is a place on the sea, east, up and south, in the body's own frame:
// ahead of its origin, up and to starboard, as package wake takes a body's
// faces.
func (passage Passage) In(place maths.Vec) maths.Vec {
	return passage.Level().In(place)
}

// Out is In taken back: where on the sea, east, up and south, a place in the
// body's own frame is.
func (passage Passage) Out(place maths.Vec) maths.Vec {
	return passage.Level().Out(place)
}

// rise is the pattern's height at a place on the sea, and how much it
// climbs for each metre east and each metre north, as a pixel width metres
// wide shows it.
func (passage *Passage) rise(east, south, width float64) (height, eastward,
	northward float64) {
	level := passage.Level()
	ahead, starboard := level.Orientation.X, level.Orientation.Z
	at := level.In(maths.V(east, 0, south))
	rise := passage.Raised.Seen(at.X, at.Z, width)
	return rise.Height, rise.Ahead*ahead.X + rise.Across*starboard.X,
		-rise.Ahead*ahead.Z - rise.Across*starboard.Z
}

// sound is whether a passage can be laid on a sea: it has a pattern, a
// place and a way to go.
func (passage Passage) sound() bool {
	return passage.Raised != nil && finite(passage.East) &&
		finite(passage.South) && finite(passage.Heading)
}

// Crossed is the sea with bodies going across it. Their patterns are added
// to its waves and to each other, as small waves add, and to any it already
// carried. Over a coast they stand as the sea's own waves do, by the share
// the depth there carries.
//
// It refuses a passage with no pattern or no finite place, and a sea whose
// surf is worked out: the surf does not yet bend and break a body's waves.
func (sea *Sea) Crossed(passages ...Passage) (*Sea, error) {
	if sea.surf != nil {
		return nil, errors.New("arid: a sea with its surf worked out " +
			"cannot carry a body's waves yet")
	}
	made := sea.meeting(sea.coast)
	made.passages = slices.Clip(sea.passages)
	var reach, rise float64
	for _, passage := range passages {
		if !passage.sound() {
			return nil, errors.New("arid: a passage needs a pattern and a " +
				"finite place and heading")
		}
		made.passages = append(made.passages, passage)
		reach += passage.Raised.Reach()
		rise += passage.Raised.Steepest()
	}
	made.reach, made.crossing = sea.reach+reach, sea.crossing+reach
	made.open, made.steepest = sea.open+rise, sea.steepest+rise
	if sea.coast != nil {
		made.steepest += sea.coast.lifted(reach, sea.coast.steepest())
	}
	return made.relit(), nil
}

// Passages are the bodies going across the sea. They are the sea's own and
// must not be written.
func (sea *Sea) Passages() []Passage { return sea.passages }

// raised is the height of the passages' waves at a place, all together,
// and how much they climb for each metre east and north, as a pixel width
// metres wide shows them.
func (sea *Sea) raised(east, south, width float64) (height, eastward,
	northward float64) {
	return raisedBy(sea.passages, east, south, width)
}

// raisedBy is Sea.raised for some passages on any sea.
func raisedBy(passages []Passage, east, south, width float64) (height,
	eastward, northward float64) {
	for index := range passages {
		if passages[index].Raised.Flat() {
			continue
		}
		one, east, north := passages[index].rise(east, south, width)
		height += one
		eastward += east
		northward += north
	}
	return height, eastward, northward
}

// whole is the height of the water at a place before the coast takes its
// share: the open sea's waves and the passages' together.
func (sea *Sea) whole(east, south float64) float64 {
	raised, _, _ := sea.raised(east, south, 0)
	return sea.waves(east, south) + raised
}

// lifted is the most that waves reaching reach over the mean add to a sea's
// steepness over a coast, where the ground rises ground a metre: the share
// of them that stands changes by ground over full in a metre, and they are
// lifted by that.
func (shore *coast) lifted(reach, ground float64) float64 {
	return reach * ground / shore.full
}
