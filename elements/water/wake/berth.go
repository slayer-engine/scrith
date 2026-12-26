// This file is the room a body takes up in the water: over each small square
// of its plan, from what level up to what level it keeps the water out. The
// sea has no surface in there, whatever height its waves would stand at.

package wake

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// berthLengths is how many squares long a berth is: some seventeen
// millimetres to a square under a yacht, and nearly five centimetres under a
// submarine. It is never finer than half the finest window's step.
const berthLengths = 1640

// firstRise is how far over the mean level, and under it, the first level is
// at which a berth is looked for, in metres, and growing how many times as
// far apart each two levels are as the two before: the deck of a boat a
// metre up is found to a hand's breadth, and by then it is under the deck.
const firstRise, growing = 0.04, 1.1

// endless is a level no water comes to: how high a berth goes that is still
// shut at the highest level looked at, and how deep one at the lowest.
const endless = 1000

// Berth is a body as what keeps water out: a level grid of squares, columns
// ahead and rows to starboard, that goes along with it.
type Berth struct {
	// Aft and Port are the middle of the first square, in the body's frame,
	// and Step the metres between them.
	Aft, Port, Step float64
	// Ahead and Across are how many squares there are each way.
	Ahead, Across int
	// Low and High are between what heights over the mean level the body
	// shuts each square off, row by row. Low is over High where it shuts
	// none. At the wave limits these extend beyond the skin.
	Low, High []float32
	// bottom and top are finite samples of the same run, for measurements.
	bottom, top []float32
}

// Berth is where the body keeps out water that stands within reach metres of
// its mean level, above it or below. A body with nothing within that has a
// berth of no squares.
func (body *Body) Berth(reach float64) *Berth {
	box := body.between(-reach, reach)
	if !(box.Min.X <= box.Max.X) {
		return &Berth{Step: leastStep}
	}
	long := math.Max(box.Max.X-box.Min.X, box.Max.Z-box.Min.Z)
	grid := planOver(box, math.Max(long/berthLengths, leastStep/2))
	extent := reach
	for _, face := range body.faces {
		low, high := face.span()
		extent = max(extent, -low, high)
	}
	levels, mean, limit := rises(reach, extent)
	shut := make([][]bool, len(levels))
	inParallel(len(levels), func(index int) {
		shut[index] = grid.shrunk(body.shut(grid, levels[index]))
	})
	made := &Berth{Aft: grid.aft, Port: grid.port, Step: grid.step,
		Ahead: grid.ahead, Across: grid.across,
		Low:    make([]float32, grid.squares()),
		High:   make([]float32, grid.squares()),
		bottom: make([]float32, grid.squares()),
		top:    make([]float32, grid.squares())}
	inParallel(grid.across, func(row int) {
		for at := row * grid.ahead; at < (row+1)*grid.ahead; at++ {
			first, last := room(shut, mean, limit, at)
			made.bottom[at], made.top[at] = float32(levels[first]), float32(levels[last])
			made.Low[at] = ending(levels, first, mean, limit)
			made.High[at] = ending(levels, last, mean, limit)
		}
	})
	return made
}

// between is the box of what the body has between two levels, empty where it
// has nothing there.
func (body *Body) between(low, high float64) maths.Box {
	part := &Body{wet: maths.EmptyBounds()}
	for _, face := range body.faces {
		if _, top := face.span(); top >= low {
			face.under(high, part.wetted)
		}
	}
	return part.wet
}

// rises samples the wave envelope through limit steps on either side
// of mean, then continues to the hull extent for physical measurements.
func rises(reach, extent float64) (levels []float64, mean, limit int) {
	var up []float64
	level, rise := firstRise, firstRise*growing
	for level < reach {
		up = append(up, level)
		level, rise = level+rise, rise*growing
	}
	up = append(up, reach)
	limit = len(up)
	for level < extent {
		if level > reach {
			up = append(up, level)
		}
		level, rise = level+rise, rise*growing
	}
	if extent > reach {
		up = append(up, extent)
	}
	for index := len(up) - 1; index >= 0; index-- {
		levels = append(levels, -up[index])
	}
	return append(append(levels, 0), up...), len(up), limit
}

// room is between what levels a square is shut: the run of shut levels that
// holds the mean level or, where that is open, begins nearest to it, the
// upper of two as near.
func room(shut [][]bool, mean, limit, at int) (int, int) {
	for off := range limit + 1 {
		for _, from := range [...]int{mean + off, mean - off} {
			if !shut[from][at] {
				continue
			}
			first, last := from, from
			for first > 0 && shut[first-1][at] {
				first--
			}
			for last < len(shut)-1 && shut[last+1][at] {
				last++
			}
			return first, last
		}
	}
	return len(shut) - 1, 0
}

// ending is where a run of shut levels ends at one of them: there, or for
// a run reaching the edge of the wave envelope, as far as may be.
func ending(levels []float64, at, mean, limit int) float32 {
	switch {
	case at <= mean-limit:
		return -endless
	case at >= mean+limit:
		return endless
	}
	return float32(levels[at])
}

// shrunk is the marked squares that every square round them is marked with.
func (grid plan) shrunk(marked []bool) []bool {
	made := make([]bool, len(marked))
	for row := 1; row < grid.across-1; row++ {
		for column := 1; column < grid.ahead-1; column++ {
			all := true
			for down := row - 1; down <= row+1 && all; down++ {
				at := down*grid.ahead + column
				all = marked[at-1] && marked[at] && marked[at+1]
			}
			made[row*grid.ahead+column] = all
		}
	}
	return made
}

// square is which of a berth's squares a place in the body's frame is in, and
// whether it is in any.
func (berth *Berth) square(place maths.Vec) (at int, is bool) {
	column := math.Floor((place.X-berth.Aft)/berth.Step + 1.0/2)
	row := math.Floor((place.Z-berth.Port)/berth.Step + 1.0/2)
	if !(column >= 0 && row >= 0 && column < float64(berth.Ahead) &&
		row < float64(berth.Across)) {
		return 0, false
	}
	return int(row)*berth.Ahead + int(column), true
}

// Holds is whether a place in the body's frame is inside the body, where no
// water stands.
func (berth *Berth) Holds(place maths.Vec) bool {
	at, is := berth.square(place)
	return is && place.Y > float64(berth.Low[at]) &&
		place.Y < float64(berth.High[at])
}

// span also accepts directly constructed berths with finite limits.
func (berth *Berth) span(at int) (float64, float64) {
	if berth.bottom == nil {
		return float64(berth.Low[at]), float64(berth.High[at])
	}
	return float64(berth.bottom[at]), float64(berth.top[at])
}

// Deep is how far down the body goes with no gap in it where a place in its
// frame is, in metres, from the top of the room it takes up there to the
// bottom, as near as the levels a berth is looked for at. It is nought where
// the body takes up none.
func (berth *Berth) Deep(place maths.Vec) float64 {
	at, is := berth.square(place)
	if !is {
		return 0
	}
	low, high := berth.span(at)
	return math.Max(0, high-low)
}

// Bounds is the level box a berth's squares lie in, in the body's frame,
// from the lowest any goes to the highest. It is empty for one of none.
func (berth *Berth) Bounds() maths.Box {
	if berth.Ahead == 0 {
		return maths.EmptyBounds()
	}
	half := berth.Step / 2
	return maths.Box{
		Min: maths.V(berth.Aft-half, -endless, berth.Port-half),
		Max: maths.V(berth.Aft-half+berth.Step*float64(berth.Ahead), endless,
			berth.Port-half+berth.Step*float64(berth.Across)),
	}
}

// Room is the box of the room a body shuts water out of, in its frame: Bounds
// from its lowest place to its highest, of what a berth is looked for in. It is
// empty for a berth that shuts nothing off.
func (berth *Berth) Room() maths.Box {
	low, high := math.Inf(1), math.Inf(-1)
	for at := range berth.Low {
		bottom, top := berth.span(at)
		if bottom < top {
			low = math.Min(low, bottom)
			high = math.Max(high, top)
		}
	}
	if low > high {
		return maths.EmptyBounds()
	}
	made := berth.Bounds()
	made.Min.Y, made.Max.Y = low, high
	return made
}

// Waterplane is places spread evenly over what the body shuts off at the
// mean level as it stands in a pose, ahead and to starboard in the frame it
// is posed in: some count of them, or as many as it has squares there. It is
// what the water carries the body by. A body wholly under the water has none,
// nor has one posed on its side or over it.
func (berth *Berth) Waterplane(pose maths.Subspace,
	count int) []maths.Vec {
	var held []maths.Vec
	berth.over(pose, func(at int, place maths.Vec) {
		if low, high := berth.span(at); low < place.Y && place.Y < high {
			held = append(held, pose.Out(place))
		}
	})
	if len(held) <= count {
		return held
	}
	spread := make([]maths.Vec, count)
	for index := range spread {
		spread[index] = held[(2*index+1)*len(held)/(2*count)]
	}
	return spread
}

// onItsSide is how much of what points up on a body still does where it is
// taken to lie on its side, as the sine of what is left. It is a hair: the
// cosine of a right angle is not quite nought in a computer.
const onItsSide = 1e-6

// over gives take each of the berth's squares and where the mean level is over
// the middle of it, in the body's own frame, for a body that stands in a pose.
// One posed on its side or over it has no such place.
func (berth *Berth) over(pose maths.Subspace,
	take func(at int, place maths.Vec)) {
	middle, up := pose.In(maths.Vec{}), pose.Orientation.In(maths.Up)
	if !(up.Y > onItsSide) {
		return
	}
	for at := range berth.Low {
		place := maths.V(berth.Aft+float64(at%berth.Ahead)*berth.Step, 0,
			berth.Port+float64(at/berth.Ahead)*berth.Step)
		place.Y = middle.Sub(place).Dot(up) / up.Y
		take(at, place)
	}
}

// Draught is how deep under the mean level the lowest of the body is as it
// stands in a pose, in metres: lifted by that it is clear of the water. It is
// nought for one that has nothing under it, or that lies on its side.
func (berth *Berth) Draught(pose maths.Subspace) float64 {
	var deep float64
	berth.over(pose, func(at int, place maths.Vec) {
		if low, high := berth.span(at); low < high {
			place.Y = low
			deep = math.Max(deep, -pose.Out(place).Y)
		}
	})
	return deep
}

// slowest and quickest are the least and the most a body may swing, in radians
// a second: once up and down in four seconds, and in half a one. Picked: a
// sheet of card has next to no draught to swing by, and a drowned hull nothing
// on the water.
const slowest, quickest = 1.5, 12.0

// Swings is how fast the body goes up and down on still water when it has been
// pushed, in radians a second, as it stands in a pose. That goes as the root of
// what it has on the water over the water it takes the place of. A flat hull
// that skims is quick, a deep one slower, and one up on its foils, with only
// their struts on the water, slower yet.
func (berth *Berth) Swings(pose maths.Subspace) float64 {
	var plane, under float64
	berth.over(pose, func(at int, place maths.Vec) {
		low, high := berth.span(at)
		under += math.Max(0, math.Min(high, place.Y)-low)
		if low < place.Y && place.Y < high {
			plane++
		}
	})
	if plane == 0 {
		return slowest
	}
	return math.Max(slowest, math.Min(quickest,
		math.Sqrt(gravity*plane/under)))
}
