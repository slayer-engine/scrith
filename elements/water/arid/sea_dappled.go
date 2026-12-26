// This file is the light of the suns over a sea as it falls on what is in the
// water and beside it: bent, dimmed and gathered by the waves, and thrown up.

package arid

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/elements/water/dapple"
	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// Dappling is what a sea gathers light by.
type Dappling struct {
	// Suns are the suns over the sea.
	Suns []dapple.Sun
	// Index is how many times slower light goes in the water than in air.
	Index float64
	// Amount is how much of the net of light shows, as a multiple of what the
	// waves make. At nought it is as even as under flat water, and none is
	// thrown up.
	Amount float64
	// Squares is in about how many squares the water round a body is cut.
	Squares int
	// Rooms are the boxes in the sea's space of whatever else is in the water,
	// or close over it, and shuts none of it out: a fish, a swimmer, a stone.
	// Light is gathered round those as round the bodies on the sea.
	Rooms []maths.Box
}

// finestDapple is the least side of a square that is cut, in metres. Picked:
// the width of the sun alone blurs its light as much a metre under water.
const finestDapple = 0.01

// upcast is how high over the mean level what the sea throws up is found for,
// and trailing how far off along the level a low sun's light may come from,
// both in metres. Picked: any higher it is even, whatever the wind.
const upcast, trailing = 4.0, 30.0

// spares is how much broader than a body, and than what its light comes by, the
// water is cut, in metres, and sparesDown and sparesUp how much more it is for
// each metre the body goes down and up. Picked, for the net to be whole at the
// ends of a body.
const spares, sparesDown, sparesUp = 0.5, 0.25, 0.5

// Dappled is the sea with the light it gathers on what is in it: round each
// body that takes up room in the water, and round each room that Dappling asks
// it for besides. The sea it is made from is left as it was.
func (sea *Sea) Dappled(asks Dappling) *Sea {
	asks.Rooms = slices.Clone(asks.Rooms)
	asks.Suns = slices.DeleteFunc(slices.Clone(asks.Suns),
		func(sun dapple.Sun) bool { return sun.Toward.Y <= 0 })
	made := sea.meeting(sea.coast)
	made.open, made.surf, made.dapples = sea.open, sea.surf, &asks
	made.passages = slices.DeleteFunc(slices.Clone(sea.passages), func(each Passage) bool { return each.lightingOnly })
	for index, each := range made.passages {
		made.passages[index].Dapples = nil
		if each.Berth != nil {
			made.passages[index].Dapples = made.round(each, each.room(), asks)
		}
	}
	for _, room := range asks.Rooms {
		one, own := alone(room)
		if one.Dapples = made.round(one, own, asks); one.Dapples != nil {
			made.passages = append(made.passages, one)
		}
	}
	return made
}

// alone is a passage for what has a room in the sea's space and does nothing to
// the water, and that room in its frame, whose ahead is north and starboard
// east.
func alone(room maths.Box) (Passage, maths.Box) {
	middle := room.Min.Add(room.Max).Scale(1.0 / 2)
	half := room.Max.Sub(room.Min).Scale(1.0 / 2)
	up, aside := maths.V(0, middle.Y, 0), maths.V(half.Z, half.Y, half.X)
	return Passage{lightingOnly: true, East: middle.X, South: middle.Z, Raised: &wake.Raised{}},
		maths.Box{Min: up.Sub(aside), Max: up.Add(aside)}
}

// round is the water that light comes by to what has a room in a frame on the
// sea, or nil for one that is so deep, or so high over the water, that no net
// of it is seen there.
func (sea *Sea) round(frame Passage, room maths.Box,
	asks Dappling) *dapple.Sheet {
	deepest, level := dapple.Known().Deepest, frame.Level()
	if asks.Amount == 0 || len(asks.Suns) == 0 ||
		!(room.Min.Y < upcast && room.Max.Y > -deepest) {
		return nil
	}
	low, high := asks.about(room, level.Orientation,
		math.Max(0, math.Min(-room.Min.Y, deepest)),
		math.Max(0, math.Min(room.Max.Y, upcast)))
	step := math.Max(finestDapple, math.Sqrt((high[0]-low[0])*
		(high[1]-low[1])/float64(asks.Squares)))
	// a sheet goes on past its second corner by less than one of its longest
	further := step * float64(int(1)<<(dapple.Levels-1))
	return dapple.NewSheet(low, high, step, lying{level: level,
		sea: sea.near(level, maths.Box{Min: maths.V(low[0], -sea.reach, low[1]),
			Max: maths.V(high[0]+further, sea.reach, high[1]+further)})})
}

// near is the sea for whoever asks only in a box of a level frame on it. It is as
// it is there, and has none of the passages that do nothing to it there: a sheet
// asks a million times over, and each passage is asked every time.
func (sea *Sea) near(level maths.Subspace, box maths.Box) *Sea {
	made := sea.meeting(sea.coast)
	made.open, made.surf, made.passages = sea.open, sea.surf, nil
	for _, each := range sea.passages {
		if each.Berth != nil && !touches(each.Berth.Bounds(), box,
			func(place maths.Vec) maths.Vec {
				return each.Pose.In(each.In(level.Out(place)))
			}) {
			each.Berth = nil
		}
		if !touches(each.Raised.Bounds(), box,
			func(place maths.Vec) maths.Vec {
				return each.In(level.Out(place))
			}) {
			each.Raised = &wake.Raised{}
		}
		if each.Berth != nil || !each.Raised.Flat() {
			made.passages = append(made.passages, each)
		}
	}
	return made
}

// touches is whether a box may have some of another over it or under it, that is
// of a frame whose places are taken into the first one's: whether the box round
// the other there does.
func touches(one, other maths.Box, in func(maths.Vec) maths.Vec) bool {
	round := maths.EmptyBounds()
	for _, ahead := range [...]float64{other.Min.X, other.Max.X} {
		for _, up := range [...]float64{other.Min.Y, other.Max.Y} {
			for _, across := range [...]float64{other.Min.Z, other.Max.Z} {
				at := in(maths.V(ahead, up, across))
				round.Min = maths.V(math.Min(round.Min.X, at.X), 0,
					math.Min(round.Min.Z, at.Z))
				round.Max = maths.V(math.Max(round.Max.X, at.X), 0,
					math.Max(round.Max.Z, at.Z))
			}
		}
	}
	return meet(round.Min.X, round.Max.X, one.Min.X, one.Max.X) &&
		meet(round.Min.Z, round.Max.Z, one.Min.Z, one.Max.Z)
}

// about is the water that light comes by to a room that goes so far down under
// the sea and so far up over it: a corner of it, aft and to port, and the one
// opposite, in the frame that the room is in.
func (asks Dappling) about(room maths.Box, frame maths.Orientation,
	down, up float64) (low, high [2]float64) {
	low = [2]float64{room.Min.X, room.Min.Z}
	high = [2]float64{room.Max.X, room.Max.Z}
	for _, sun := range asks.Suns {
		sun.Toward = frame.In(sun.Toward)
		under := dapple.Flat(sun, asks.Index).From
		for _, shift := range [...][2]float64{
			goingOn(under.X, under.Z, down/under.Y),
			goingOn(sun.Toward.X, sun.Toward.Z, up/sun.Toward.Y)} {
			for side := range low {
				low[side] = math.Min(low[side], low[side]+shift[side])
				high[side] = math.Max(high[side], high[side]+shift[side])
			}
		}
	}
	margin := spares + sparesDown*down + sparesUp*up
	for side := range low {
		low[side], high[side] = low[side]-margin, high[side]+margin
	}
	return low, high
}

// goingOn is how far along the level so much of a way goes, and no farther than
// trailing.
func goingOn(ahead, across, much float64) [2]float64 {
	if far := math.Hypot(ahead, across) * much; far > trailing {
		much *= trailing / far
	}
	return [2]float64{ahead * much, across * much}
}

// room is the box round the room the body shuts water out of as it stands now,
// in its level frame on the sea. One that shuts none out has no box, whose
// sides are no numbers.
func (passage Passage) room() maths.Box {
	own := passage.Berth.Room()
	middle := passage.Pose.Out(own.Min.Add(own.Max).Scale(1.0 / 2))
	half, origin := own.Max.Sub(own.Min).Scale(1.0/2),
		passage.Pose.Out(maths.Vec{})
	var aside maths.Vec
	for _, side := range [...]maths.Vec{maths.V(half.X, 0, 0),
		maths.V(0, half.Y, 0), maths.V(0, 0, half.Z)} {
		way := passage.Pose.Out(side).Sub(origin)
		aside = aside.Add(maths.V(math.Abs(way.X), math.Abs(way.Y),
			math.Abs(way.Z)))
	}
	return maths.Box{Min: middle.Sub(aside), Max: middle.Add(aside)}
}

// lying is a sea as the water of a sheet, in a body's level frame.
type lying struct {
	sea   *Sea
	level maths.Subspace
}

// Height is how high the sea stands at a place, and whether no body is there.
func (water lying) Height(ahead, across float64) (float64, bool) {
	at := water.level.Out(maths.V(ahead, 0, across))
	at.Y = water.sea.height(at.X, at.Z)
	return at.Y, water.sea.coast.wet(at.X, at.Z) && !water.sea.berthed(at)
}

// Climbs is how far the sea climbs there in a metre, ahead and to starboard.
func (water lying) Climbs(ahead, across float64) (onAhead, onAcross float64) {
	out := water.level.Orientation.In(water.sea.Normal(
		water.level.Out(maths.V(ahead, 0, across))))
	return -out.X / out.Y, -out.Z / out.Y
}

// Ripples is how much its climbs vary by the waves shorter than it holds.
func (water lying) Ripples() float64 { return water.sea.unseen }

// Dapples is whether the sea says how a sun's light falls in it (Dappled).
func (sea *Sea) Dapples() bool { return sea.dapples != nil }

// Slows is how many times slower light goes in the water of a sea that Dapples
// than in air.
func (sea *Sea) Slows() float64 { return sea.dapples.Index }

// Deep is how far under the sea a place is, straight down from where it stands
// there. For one over it that is less than nought.
func (sea *Sea) Deep(place maths.Vec) float64 {
	return sea.height(place.X, place.Z) - place.Y
}

// Sheltered is whether a surface at a place that faces out there faces into a
// body on the sea, where no water comes, nor any light off it.
func (sea *Sea) Sheltered(place, out maths.Vec) bool {
	return slices.ContainsFunc(sea.passages, func(each Passage) bool {
		return each.Holds(place.Add(out.Scale(each.Clear())))
	})
}

// Sunk is whether a surface at a place that faces out there is in the water of
// a sea that Dapples: under its surface, and not Sheltered.
func (sea *Sea) Sunk(place, out maths.Vec) bool {
	return place.Y < sea.reach && sea.coast.wet(place.X, place.Z) &&
		place.Y <= sea.height(place.X, place.Z)-dapple.Known().Sinks &&
		!sea.Sheltered(place, out)
}

// Under is a sun's light at a place in the water. Far from any body, and deep
// down, it is as even as under flat water.
func (sea *Sea) Under(place maths.Vec, sun dapple.Sun) dapple.Falls {
	flat := dapple.Flat(sun, sea.dapples.Index)
	if flat.Share == 0 {
		return flat
	}
	deep := sea.Deep(place)
	flat.Far = deep / flat.From.Y
	shows := sea.dapples.Amount * dapple.Shows(deep)
	if shows == 0 {
		return flat
	}
	finest, made := math.Inf(1), flat
	for _, each := range sea.passages {
		at := each.In(place)
		if each.Dapples == nil || each.Dapples.Step >= finest ||
			!each.Dapples.Holds(at.X, at.Z) {
			continue
		}
		finest = each.Dapples.Step
		made = each.gathers(at, sun, sea.dapples.Index, each.Dapples.Under)
	}
	made.Share = math.Max(0, flat.Share+shows*(made.Share-flat.Share))
	return made
}

// Over is a sun's light that the sea throws up at a place over it, near a body.
func (sea *Sea) Over(place maths.Vec, sun dapple.Sun) dapple.Falls {
	var most dapple.Falls
	for _, each := range sea.passages {
		at := each.In(place)
		if each.Dapples == nil || !each.Dapples.Holds(at.X, at.Z) {
			continue
		}
		if one := each.gathers(at, sun, sea.dapples.Index,
			each.Dapples.Over); one.Share > most.Share {
			most = one
		}
	}
	most.Share *= sea.dapples.Amount
	return most
}

// gathers is a sun's light by the sheet round the body, at a place in its level
// frame, one way or the other. The way it comes from is in the sea's space.
func (passage Passage) gathers(at maths.Vec, sun dapple.Sun, index float64,
	falls func(maths.Vec, dapple.Sun, float64) dapple.Falls) dapple.Falls {
	level := passage.Level().Orientation
	sun.Toward = level.In(sun.Toward)
	made := falls(at, sun, index)
	made.From = level.Out(made.From)
	return made
}

// relit rebuilds sheets after a change to the surface they sample.
func (sea *Sea) relit() *Sea {
	if sea.dapples != nil {
		return sea.Dappled(*sea.dapples)
	}
	return sea
}
