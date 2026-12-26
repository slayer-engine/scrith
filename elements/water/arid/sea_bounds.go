// This file is a body that goes too fast to lie on every wave. The water can
// only push it up and only its weight brings it down, so it is thrown off a
// steep crest, flies, lands and digs in.
//
// How it flies hangs on how it was thrown, and yet a picture of one moment has
// it where a film has it then. No flight is higher than all the launches
// before it would have been. So where the water stands over all of those the
// body is on it, whatever went before, and from there on it goes one way. Over
// a sea that is so every second or two, and a body is followed from some
// seconds back.

package arid

import (
	"math"
	"slices"
)

// Swing is how a body stands on the sea, or how one way it stands differs from
// another: how high the middle of what floats of it is, in metres, and how much
// it is trimmed up ahead and heeled up to starboard, in metres a metre.
type Swing struct{ High, Trim, Heel float64 }

// less is a swing less another.
func (one Swing) less(other Swing) Swing { return one.plus(other.times(-1)) }

// plus is two swings together.
func (one Swing) plus(other Swing) Swing {
	return Swing{one.High + other.High, one.Trim + other.Trim,
		one.Heel + other.Heel}
}

// times is a swing so many times over.
func (one Swing) times(much float64) Swing {
	return Swing{one.High * much, one.Trim * much, one.Heel * much}
}

// lookRate is how many times a second the water under a bounding body is looked
// at. Picked: at forty metres a second that is each metre and two thirds, and
// waves as short as twice that hardly lift a hull as long as goes so fast.
const lookRate = 24

// hair is how near a look a moment is, in seconds, and is taken as on it. A
// film's clock counts whole nanoseconds, so few of its frames fall quite on
// one.
const hair = 1e-6

// follows is for how many seconds a body is followed until it must have lain on
// the water once, whatever it did before. Tried on a twelve-metre racer at
// forty metres a second: against the seas of a near gale it was two and a half
// at the most, and as a rule a tenth of that.
const follows = 4

// forgets is after how much of a body's swinging in the water how it began is
// forgotten, as a power of e: what is left of a metre is two millimetres.
const forgets = 6.5

// Bounding is how a body bounds over the waves up to one moment.
type Bounding struct {
	// Moments are when the water under it is to be looked at, in seconds, one
	// after another. The last is the moment itself.
	Moments []float64
	// swings is how fast the body swings, in radians a second, and pace how
	// fast it goes, in metres a second.
	swings, pace float64
}

// BoundingTo is how a body bounds up to a moment in seconds, which may be
// before nought. It swings so fast when it is pushed, in radians a second
// (wake.Berth.Swings), and goes at so many metres a second. Moments near one
// another share nearly all their looks.
func BoundingTo(seconds, swings, pace float64) Bounding {
	made := Bounding{swings: swings, pace: pace}
	last := int(math.Floor((seconds + hair) * lookRate))
	// the water gives under it twice, before it flies and where it lands
	back := int(math.Ceil((follows + 2*forgets/(damps*swings)) * lookRate))
	for look := last - back; look <= last; look++ {
		made.Moments = append(made.Moments, float64(look)/lookRate)
	}
	if seconds-made.Moments[back] > hair {
		made.Moments = append(made.Moments, seconds)
	}
	return made
}

// deepest is how far a body may be driven into the water that meets it, as a
// multiple of how far its own weight presses it in. By then much more of it is
// wet, and it is pushed up four times as hard as it weighs. Picked: a racer
// that meets a steep face ships water over her bow and is not drowned by it.
const deepest = 3

// Off is how far the body stands off the water at the moment, and leans off how
// that lies, given how it lies under the body at each of Moments (Past.Lies).
func (bounding Bounding) Off(lies []Swing) Swing {
	last := len(lies) - 1
	stands := bounding.given(bounding.flown(bounding.given(lies)))
	off := stands[last].less(lies[last])
	off.High = math.Max(off.High, -deepest*bounding.pressed())
	return off
}

// lately is for how many of the last seconds a body is asked how much it flew.
// How it began is as a rule forgotten by then, and it has met some waves.
const lately = 3

// Clear is how much of the last few seconds a body was clear of the water in,
// from none to all of it: how much of them it stood higher off that than so
// many metres, which is how deep it lies in it (wake.Berth.Draught). It is
// given how the water lay under the body at each of Moments (Past.Lies).
func (bounding Bounding) Clear(lies []Swing, draught float64) float64 {
	stands := bounding.given(bounding.flown(bounding.given(lies)))
	now := bounding.Moments[len(lies)-1]
	var flew, looks float64
	for look, moment := range bounding.Moments {
		if now-moment >= lately {
			continue
		}
		looks++
		if stands[look].High-lies[look].High > draught {
			flew++
		}
	}
	return flew / looks
}

// pressed is how far the body's own weight presses it into the water, in
// metres. Risen by that it is clear of it.
func (bounding Bounding) pressed() float64 {
	return gravity / (bounding.swings * bounding.swings)
}

// thrown is the share of the water's own speed upward that a body leaves it
// with. Picked by eye: a hull cuts into the crest that throws it, and one that
// took up all of its speed would fly four metres over seas of two.
const thrown = 0.6

// flares is how much of its own way down a flying body points along, where on
// the way up it points along all of it: whoever drives holds the bow up, to
// land on the stern. Picked.
const flares = 1.0 / 3

// slowly is how fast a body goes at the least when it is asked how steep its
// own way is, in metres a second. One that lies still has none.
const slowly = 1.0

// flown is the body over some water, look by look. It is on that till the water
// drops away from under it faster than a stone falls, and flies as a stone does
// till it meets it again. In the water it leans as that lies, and along its own
// way once it is up by as much as its weight had pressed it in.
func (bounding Bounding) flown(water []Swing) []Swing {
	made := slices.Clone(water)
	var goes float64
	for next := 1; next < len(water); next++ {
		seconds := bounding.Moments[next] - bounding.Moments[next-1]
		goes -= gravity * seconds
		high := made[next-1].High + goes*seconds
		if high <= water[next].High {
			rises := (water[next].High - water[next-1].High) / seconds
			goes = math.Min(rises, thrown*rises)
			continue
		}
		aloft := math.Min(1, (high-water[next].High)/bounding.pressed())
		climbs := goes / math.Max(bounding.pace, slowly)
		made[next] = water[next].times(1 - aloft)
		made[next].High = high
		made[next].Trim += aloft * math.Max(climbs, flares*climbs)
	}
	return made
}

// damps is how much of a body's swinging up and down the water takes out of it,
// as a share of what would bring it to rest with no swing at all. Picked by
// eye: one that lands digs in and comes up once, a little over where it would
// lie.
const damps = 0.6

// strides is how many steps are taken from one look at the water to the next,
// each some ten milliseconds long. The quickest body swings back in some fifty
// of them.
const strides = 4

// given is how a body stands on some water that gives under it, look by look: a
// spring that is drawn after how the water lies, and damped by how much faster
// the one goes than the other. It leans after it with no swing at all.
func (bounding Bounding) given(water []Swing) []Swing {
	made := make([]Swing, len(water))
	made[0] = water[0]
	var goes Swing
	stiff := bounding.swings * bounding.swings
	for next := 1; next < len(water); next++ {
		stands, changes := made[next-1], water[next].less(water[next-1])
		stride := (bounding.Moments[next] - bounding.Moments[next-1]) / strides
		for step := range strides {
			off := water[next-1].plus(changes.times(
				float64(step+1) / strides)).less(stands)
			slower := changes.times(1 / (strides * stride)).less(goes)
			slower.High *= damps
			goes = goes.plus(off.times(stiff).plus(slower.times(
				2 * bounding.swings)).times(stride))
			stands = stands.plus(goes.times(stride))
		}
		made[next] = stands
	}
	return made
}
