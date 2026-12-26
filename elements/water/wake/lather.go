// This file is foam that lies where it was made, whatever made it goes on to:
// what a splash leaves behind, or a sea that runs over a deck. It is laid in
// windows of its own, about where there is any and nowhere else, on water it
// does not raise.

package wake

import (
	"maps"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/elements/water/foam"
	"github.com/slayer-engine/scrith/maths"
)

// Spot is foam made at a place at a time: ahead and to starboard in a frame
// that stands still on the sea, when in seconds, how many layers of it, and how
// far out it reaches in metres.
type Spot struct{ Ahead, Across, When, Layers, Wide float64 }

// spreads is after how many seconds a spot of foam covers twice the water it
// did when it was made, and shows how many seconds it takes to be all there.
// Picked by eye.
const spreads, shows = 3.0, 0.15

// lathers is for how many seconds a spot is followed where foam stays as long
// as it does at sea, and longestLathers the most however long it stays. Over
// the last third it is let go. Picked by eye: by then it is a few threads.
const lathers, longestLathers = 12.0, 30.0

// Lathers is for how many seconds a spot of foam on the water is followed.
func (water Water) Lathers() float64 {
	return math.Min(lathers*water.Lasts, longestLathers)
}

// lying is a spot of foam as it lies at a time: where, how far out it reaches,
// and how much of it there is in its middle.
type lying struct {
	ahead, across, wide float64
	lies                foam.Foam
}

// lying is the spot as it lies at a time in seconds, reaching no less far than
// a step in metres, and whether any of it is there. It thins as it spreads, and
// goes. One that is not made yet is not there.
func (one Spot) lying(step, now float64, water Water) (lying, bool) {
	old, follows := now-one.When, water.Lathers()
	if !(old > 0 && old < follows) {
		return lying{}, false
	}
	thins := 1 + old/spreads
	layers := water.Foams * one.Layers / thins * maths.Smooth(0, shows, old) *
		(1 - maths.Smooth(follows*2/3, follows, old))
	return lying{ahead: one.Ahead, across: one.Across,
		wide: math.Max(one.Wide*math.Sqrt(thins), step),
		lies: foam.Foam{}.Made(layers).Times(foam.Left(old, water.Lasts)),
	}, layers > 0
}

// plot is how many samples long and broad the squares of sea are that spots are
// sorted into. Each has a window of its own, as large as what lies in it asks.
const plot = 256

// Lather is how some spots of foam lie at a time in seconds: patterns that
// raise nothing, in the spots' own frame, on samples a step apart in metres.
//
// Every sample is a whole number of steps from the frame's origin, and all of a
// spot is in one pattern. So together they are the same foam however the spots
// fall into them, and none of it swims as they come and go.
func Lather(spots []Spot, step, now float64, water Water) []*Raised {
	plots := map[[2]int][]lying{}
	for _, one := range spots {
		if each, there := one.lying(step, now, water); there {
			at := [2]int{int(math.Floor(one.Ahead / (plot * step))),
				int(math.Floor(one.Across / (plot * step)))}
			plots[at] = append(plots[at], each)
		}
	}
	order := slices.SortedFunc(maps.Keys(plots), func(one, other [2]int) int {
		return slices.Compare(one[:], other[:])
	})
	made := make([]*Raised, len(order))
	inParallel(len(order), func(index int) {
		made[index] = &Raised{windows: []*Window{
			windowRound(plots[order[index]], step)}}
	})
	return made
}

// windowRound is a window with some foam on it, that shows all of it whole.
func windowRound(all []lying, step float64) *Window {
	aft, port := math.Inf(1), math.Inf(1)
	fore, starboard := math.Inf(-1), math.Inf(-1)
	for _, one := range all {
		aft = math.Min(aft, one.ahead-one.wide)
		fore = math.Max(fore, one.ahead+one.wide)
		port = math.Min(port, one.across-one.wide)
		starboard = math.Max(starboard, one.across+one.wide)
	}
	column, ahead := sideRound(aft/step, fore/step)
	row, across := sideRound(port/step, starboard/step)
	window := windowAt(column*step, row*step, step, ahead, across)
	window.foams()
	for _, one := range all {
		window.takes(one)
	}
	return window
}

// sideRound is where the samples along one side of a window begin, and how many
// there are, for it to show whole from low to high, all in steps.
func sideRound(low, high float64) (first float64, count int) {
	low, high = math.Floor(low), math.Ceil(high)
	round := math.Ceil((rim + border*(high-low)) / (1 - 2*border))
	return low - round, int(high-low+2*round) + 1
}

// takes lays a spot of foam on a window that has room for all of it.
func (window *Window) takes(one lying) {
	column := (one.ahead - window.Aft) / window.Step
	row, reach := (one.across-window.Port)/window.Step, one.wide/window.Step
	for down := math.Ceil(row - reach); down <= row+reach; down++ {
		for over := math.Ceil(column - reach); over <= column+reach; over++ {
			aside, along := down-row, over-column
			share := 1 - (aside*aside+along*along)/(reach*reach)
			if !(share > 0) {
				continue
			}
			share *= share
			at := int(down)*window.Ahead + int(over)
			lies := foam.Foam{Brief: float64(window.Brief[at]),
				Lasting: float64(window.Lasting[at])}
			window.keep(at, lies.Plus(one.lies.Times(foam.Foam{Brief: share,
				Lasting: share})))
		}
	}
}
