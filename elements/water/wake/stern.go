// This file is the after end of a body, and the water that something there
// turns white by itself, as a propeller does.

package wake

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Stern is the after end of what of a body is under still water.
type Stern struct {
	// Aft is how far ahead of its frame's middle the end is, which is less than
	// nought for most; Deep how far under the water the body reaches there; and
	// Broad how many metres of it there are across, one hull's and another's
	// together.
	Aft, Deep, Broad float64
	// Across are places on it, to starboard, that have as much of it on their
	// one side as is their due.
	Across []float64
}

// lastly is the share of a body's length on the water that is its stern, and
// strips how many strips across the stern is looked at in.
const lastly, strips = 0.06, 96

// Stern is the body's after end, with so many places spread evenly over it.
// Two of them on a body of two hulls are the middles of both. A body that
// touches no water has none, and no places on it.
func (body *Body) Stern(count int) Stern {
	if !body.Wet() {
		return Stern{}
	}
	wet := body.wet
	step := (wet.Max.Z - wet.Min.Z) / strips
	held, deep := body.astern(wet.Min.X+lastly*(wet.Max.X-wet.Min.X), step)
	made := Stern{Aft: wet.Min.X, Deep: deep, Across: make([]float64, count)}
	for _, is := range held {
		if is {
			made.Broad += step
		}
	}
	for index := range made.Across {
		left := (float64(index) + 1.0/2) / float64(count) * made.Broad
		strip := 0
		for ; strip < strips-1 && (!held[strip] || left > step); strip++ {
			if held[strip] {
				left -= step
			}
		}
		made.Across[index] = wet.Min.Z + float64(strip)*step + left
	}
	return made
}

// astern is which strips across the body, each step wide, have any of it that
// is under water and no further ahead than a place, and how deep that goes.
func (body *Body) astern(ahead, step float64) (held [strips]bool,
	deep float64) {
	for _, face := range body.faces {
		low, high := math.Inf(1), math.Inf(-1)
		face.under(0, func(place maths.Vec) {
			if place.X <= ahead {
				low, high = math.Min(low, place.Z), math.Max(high, place.Z)
				deep = math.Max(deep, -place.Y)
			}
		})
		if low > high {
			continue
		}
		first := int((low - body.wet.Min.Z) / step)
		last := int((high - body.wet.Min.Z) / step)
		for strip := first; strip <= min(last, strips-1); strip++ {
			held[strip] = true
		}
	}
	return held, deep
}

// Churn is a stretch of water behind a body or beside it that something there
// turns white by itself: its middle in the body's frame, how long and how broad
// it is in metres, and how many square metres of it whiten by a layer a second.
type Churn struct {
	At                maths.Vec
	Long, Wide, Gives float64
}

// Churner is something on a body that churns the water as the body goes.
type Churner interface {
	// Churned is the water it churns where the body goes so fast, in metres a
	// second.
	Churned(speed float64) []Churn
}

// Churning is the body with some stretches of water churned by what is on it.
func (body *Body) Churning(churns ...Churn) *Body {
	made := *body
	made.churns = churns
	return &made
}

// churned adds to how many layers a second each of a window's samples makes
// what a churned stretch does, all over it alike.
func (window *Window) churned(makes []float64, one Churn) {
	long := math.Ceil(one.Long/window.Step) + 1
	wide := math.Ceil(one.Wide/window.Step) + 1
	each := one.Gives / (long * wide * window.Step * window.Step)
	for row := 1.0 / 2; row < wide; row++ {
		across := one.At.Z + one.Wide*(row/wide-1.0/2)
		for column := 1.0 / 2; column < long; column++ {
			window.drops(makes, one.At.X+one.Long*(column/long-1.0/2),
				across, each)
		}
	}
}
