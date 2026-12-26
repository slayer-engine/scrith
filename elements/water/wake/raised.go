// This file is the whole pattern a body raises at a speed: the windows
// worked out one after another, each laid over the ones round it.

package wake

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// finer is how many of a plan's squares make one step of the finest
// window: a strut five centimetres thick is four squares under a yacht.
const finer = 4

// Raised is the pattern of waves that goes along with a body at a steady
// speed. It is read-only once made, and one that holds no window is still
// water.
type Raised struct {
	windows         []*Window
	reach, steepest float64
	worn            Worn
}

// Water is what a body goes through. An empty one is still and takes no foam.
type Water struct {
	// Stirred is how fast its eddies turn, in metres a second. They wear the
	// short waves down as they trail, and in still water none is worn.
	Stirred float64
	// Foams is how much foam a body makes in it, as a multiple of what it
	// makes at sea, and Lasts how long that stays, the same.
	Foams, Lasts float64
}

// Seawater is the sea, stirred at a speed in metres a second.
func Seawater(stirred float64) Water {
	return Water{Stirred: stirred, Foams: 1, Lasts: 1}
}

// Raise is the pattern the body raises at a speed through some water, in
// metres a second, and the foam it leaves.
//
// A body that touches no water, or does not move, raises nothing. It refuses
// a speed under nought or not finite, and water of which any number is.
func (body *Body) Raise(speed float64, water Water) (*Raised, error) {
	for _, each := range [...]float64{speed, water.Stirred, water.Foams,
		water.Lasts} {
		if !(each >= 0) || math.IsInf(each, 1) {
			return nil, fmt.Errorf("wake: a body cannot go at %v metres a "+
				"second through water that is %+v", speed, water)
		}
	}
	if !body.Wet() || speed == 0 {
		return &Raised{}, nil
	}
	return body.raise(going{speed, water}, windowsOver(body.wet))
}

// raise works out the windows planned, outermost first. A window's waves are
// laid over those of the windows round it as the theory has them, and only
// the sum is mended: a window's own waves alone are no water.
func (body *Body) raise(way going, planned []*Window) (*Raised, error) {
	finest := planned[len(planned)-1].Step
	grid := planOver(body.wet, finest/finer)
	cuts, shut := body.layers(grid, finest), body.shut(grid, 0)
	theory, outer := &Raised{}, 0.0
	raised := &Raised{worn: body.worn(cuts, grid, way.speed)}
	white := &whitening{Body: body, way: way, line: body.edges(grid, shut)}
	for index, window := range planned {
		own, err := window.heights(cuts, grid, way, outer)
		if err != nil {
			return nil, err
		}
		coming := window.atBorder(own)
		whole := theory.under(window, own)
		inside := window.stands(grid, shut)
		water := window.mended(whole, inside,
			raised.worn.left(window, body.wet), Head(way.speed))
		white.over(window, water, inside)
		window.weigh(water)
		raised.lay(window, coming, window.unseen(inside, planned[index+1:]))
		theory.windows = append(theory.windows, window.of(whole))
		outer = window.Step
	}
	white.follow()
	return raised, nil
}

// under adds what a pattern stands at each of a window's samples to the
// window's own heights there, in place.
func (raised *Raised) under(window *Window, own []float64) []float64 {
	inParallel(window.Across, func(row int) {
		across := window.Port + float64(row)*window.Step
		for column := range window.Ahead {
			ahead := window.Aft + float64(column)*window.Step
			own[row*window.Ahead+column] += raised.At(ahead, across).Height
		}
	})
	return own
}

// lay takes one more window into the pattern. coming is how high its own
// waves stand where it comes in, and hidden which of its samples nothing
// sees.
//
// What the window says of itself is of the part that shows, and at its
// border the window round it shows as well. The pattern's own bounds are of
// everything, seen or not, for a search that must never step too far.
func (raised *Raised) lay(window *Window, coming float64, hidden []bool) {
	window.Reach, window.Climb = window.bounds(coming, hidden)
	if count := len(raised.windows); count > 0 {
		round := raised.windows[count-1]
		window.Reach = math.Max(window.Reach, round.Reach)
		window.Climb = math.Max(window.Climb, round.Climb)
	}
	reach, steepest := window.bounds(coming, make([]bool, len(hidden)))
	raised.reach = math.Max(raised.reach, reach)
	raised.steepest = math.Max(raised.steepest, steepest)
	raised.windows = append(raised.windows, window)
}

// At is the pattern's height at a place in the body's frame, and how much
// it climbs there for each metre ahead and to starboard.
func (raised *Raised) At(ahead, across float64) Rise {
	return raised.Seen(ahead, across, 0)
}

// Seen is At as a pixel width metres wide shows it: the windows too fine
// for the pixel are left out, and the coarser ones under them show.
func (raised *Raised) Seen(ahead, across, width float64) Rise {
	var all Rise
	for _, window := range raised.windows {
		if window.Weights != nil {
			all = window.laid(all, ahead, across, width)
		}
	}
	return all
}

// Flat is whether the pattern raises nothing: there may be foam on it.
func (raised *Raised) Flat() bool { return raised.reach == 0 }

// Windows are the pattern's grids, the outermost first, for a renderer that
// keeps them on a device. They are the pattern's own and must not be
// written.
func (raised *Raised) Windows() []*Window { return raised.windows }

// Worn is how the pattern was lowered from theory's to what was towed. It is
// empty for still water.
func (raised *Raised) Worn() Worn { return raised.worn }

// Reach is the furthest the pattern goes above or below the mean, in
// metres.
func (raised *Raised) Reach() float64 { return raised.reach }

// Steepest is the most the pattern can climb in one metre, any way.
func (raised *Raised) Steepest() float64 { return raised.steepest }

// Bounds is the level box the pattern lies in, in the body's frame. It is
// empty for still water.
func (raised *Raised) Bounds() maths.Box {
	if len(raised.windows) == 0 {
		return maths.EmptyBounds()
	}
	outer := raised.windows[0]
	return maths.Box{
		Min: maths.V(outer.Aft, -raised.reach, outer.Port),
		Max: maths.V(outer.Aft+outer.Step*float64(outer.Ahead-1),
			raised.reach,
			outer.Port+outer.Step*float64(outer.Across-1)),
	}
}
