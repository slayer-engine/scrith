// This file is water that something holds up over the sea's level, as what
// wells up from below does where a lot of air comes up. To the pool's waves
// (pool.go) it is a hole of less than no room: the water about it stands down a
// little as it rises, it is there for as long as it is held, and when it is let
// go it sinks, swings past the level and runs out in rings.

package wake

import "math"

// Heap is such water: its middle, ahead and to starboard as the pool has them,
// how far out from there it is half as high, and how high it would stand in the
// middle if it were held for good, in metres.
type Heap struct{ Ahead, Across, Wide, High float64 }

// sides is how many pieces a heap is held by: one at its own breadth under the
// water that looks up, and one at twice that which looks down. Between them
// they have the shape of a heap with no edge to it.
const sides = 2

// Heaped is the water that is held up in some heaps at a moment, in seconds,
// round a middle place ahead and to starboard.
func (pool *Pool) Heaped(when, ahead, across float64, heaps []Heap) Taken {
	pressed := make([]Press, 0, sides*len(heaps))
	for _, one := range heaps {
		looks := 4 * math.Pi * one.Wide * one.High
		pressed = append(pressed,
			Press{Ahead: one.Ahead, Across: one.Across,
				Deep: sides * one.Wide, Below: -looks},
			Press{Ahead: one.Ahead, Across: one.Across, Deep: one.Wide,
				Below: looks})
	}
	held := pool.room(pressed)
	return Taken{when: when, ahead: ahead, across: across, parts: held,
		open: held}
}
