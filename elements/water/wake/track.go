// This file is the line a body came by. Its wake lies along that line, and
// not along the way it points now.

package wake

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// trackStep is how far apart a track's marks are, in lengths of the body:
// a sixtieth, so half a metre for a yacht.
const trackStep = 1.0 / 60

// further is how much more track is kept than the windows are long, for one
// that turns and so runs longer to the same place.
const further = 1.5

// longest is how far back in time a track is followed, in seconds. Beyond it
// the body is taken to have come straight. Ten minutes: at the slowest speed
// that raises anything it is three hundred metres.
const longest = 600

// easing is over how much of the body's length behind it the track comes away
// from the line the body points along. A body that turns swings its after end
// out, so the way it left there is not quite the way it points.
const easing = 0.25

// track is the way a body's after end came, laid in the body's frame as it is
// now: marks a step apart along it, the first at the after end itself.
type track struct {
	// aft is how far ahead of the frame's origin the after end is.
	aft, step float64
	// ahead and across are where each mark is, and when the time the after
	// end was there.
	ahead, across, when []float64
	// back and out are the way on along the track, away from the body, and
	// bends how much that turns to port for each metre on.
	back, out, bends []float64
	// bent is whether it leaves the straight line astern by anything.
	bent bool
}

// cameBy is the track of a body whose after end is aft of its frame's origin,
// at a time and so far back.
func (voyage *Voyage) cameBy(now, aft, far float64) *track {
	step := trackStep * voyage.long
	made := &track{aft: aft, step: step, ahead: []float64{aft},
		across: []float64{0}, when: []float64{now}}
	frame := voyage.way.At(now)
	last := made.last()
	for gone := 0.0; gone < far && now-last.when < longest; {
		pace := voyage.way.At(last.when).pace()
		before := passing{when: last.when - step/pace}
		before.ahead, before.across = frame.sees(
			voyage.way.At(before.when), aft)
		leg := math.Hypot(before.ahead-last.ahead,
			before.across-last.across)
		for next := float64(len(made.when)) * step; next <= gone+leg &&
			next <= far; next += step {
			made.add(last.toward(before, (next-gone)/leg))
		}
		gone, last = gone+leg, before
	}
	made.eased(easing * voyage.long)
	made.turned()
	return made
}

// pace is how fast a body that stands so is reckoned to go along its track:
// its speed, or slow for one slower or whose speed is no number.
func (now Stand) pace() float64 {
	if now.Speed > slow {
		return now.Speed
	}
	return slow
}

// passing is where the after end of a body was at a time.
type passing struct{ ahead, across, when float64 }

// toward is a passing part of the way from one to another.
func (one passing) toward(other passing, part float64) passing {
	return passing{ahead: one.ahead + part*(other.ahead-one.ahead),
		across: one.across + part*(other.across-one.across),
		when:   one.when + part*(other.when-one.when)}
}

// last is the furthest mark of the track.
func (made *track) last() passing {
	index := len(made.when) - 1
	return passing{made.ahead[index], made.across[index], made.when[index]}
}

// add puts one more mark at the track's end.
func (made *track) add(one passing) {
	made.ahead = append(made.ahead, one.ahead)
	made.across = append(made.across, one.across)
	made.when = append(made.when, one.when)
}

// sees is where the after end of a body that stood another way lies in the
// frame of one that stands this way, ahead and to starboard.
func (now Stand) sees(then Stand, aft float64) (ahead, across float64) {
	sin, cos := math.Sincos(then.Heading)
	east := then.East + aft*sin - now.East
	south := then.South - aft*cos - now.South
	sin, cos = math.Sincos(now.Heading)
	return east*sin - south*cos, east*cos + south*sin
}

// eased has the track leave the body along the line it points, and come onto
// the way its after end came by over so many metres.
func (made *track) eased(over float64) {
	for index := range made.when {
		back := float64(index) * made.step
		share := maths.Smooth(0, over, back)
		straight := made.aft - back
		made.ahead[index] = straight + share*(made.ahead[index]-straight)
		made.across[index] *= share
	}
}

// straightTo is how far to one side a track may lie, in metres, and still be
// taken as straight.
const straightTo = 1e-3

// turned finds which way the track runs at each mark, and how it bends.
func (made *track) turned() {
	last := len(made.when) - 1
	made.back = make([]float64, last+1)
	made.out = make([]float64, last+1)
	made.bends = make([]float64, last+1)
	// it leaves the body straight astern
	made.back[0] = -1
	for index := 1; index <= last; index++ {
		to := min(index+1, last)
		back := made.ahead[to] - made.ahead[index-1]
		out := made.across[to] - made.across[index-1]
		long := math.Hypot(back, out)
		made.back[index], made.out[index] = back/long, out/long
		made.bent = made.bent || math.Abs(made.across[index]) > straightTo
	}
	for index := 1; index < last; index++ {
		made.bends[index] = (made.back[index-1]*made.out[index+1] -
			made.out[index-1]*made.back[index+1]) / (2 * made.step)
	}
}

// closings is how many times a place beside a track is closed on: each time
// squares what is left, and it starts within some metres.
const closings = 4

// strided is how many marks on a track each one that is looked at stands for,
// when the parts of it that a place lies beside are looked for.
const strided = 16

// tightest is the least room between a place and the middle of the track's
// bend, as a share of how far out that middle is, that is reckoned with.
const tightest = 0.1

// beside is a place as a part of a track has it: how far back along the track
// it is, how far to starboard of it, and how much room is left there between
// it and the middle of the track's bend, one on the track itself.
type beside struct{ back, off, room float64 }

// each gives take every part of the track that a place in the body's frame
// lies beside. Most lie beside one. A body that has come round has a track
// that passes by a place more than once, and leaves its waves there each
// time.
//
// Beside the body and before it the track is the line it points along. Past
// the track's end that line runs straight on.
func (made *track) each(ahead, across float64, take func(beside)) {
	if back := made.aft - ahead; back <= 0 || !made.bent {
		take(beside{back, across, 1})
	}
	if !made.bent {
		return
	}
	before, here := math.Inf(1), made.from(0, ahead, across)
	for index := 0; index < len(made.when); index += strided {
		next := made.from(index+strided, ahead, across)
		if here < before && here <= next {
			one, settled := made.closed(float64(index)*made.step, ahead,
				across)
			if settled {
				take(one)
			}
		}
		before, here = here, next
	}
}

// from is the square of how far a place is from a mark, and endless past the
// last mark.
func (made *track) from(index int, ahead, across float64) float64 {
	if index >= len(made.when) {
		return math.Inf(1)
	}
	ahead, across = ahead-made.ahead[index], across-made.across[index]
	return ahead*ahead + across*across
}

// closed closes on the part of the track a place lies beside, from a guess of
// how far back it is, and says whether it came to one behind the body.
func (made *track) closed(back, ahead, across float64) (one beside,
	settled bool) {
	last := float64(len(made.when)-1) * made.step
	one.back = back
	var along float64
	for range closings {
		mark, part := made.mark(one.back)
		way, out := between(made.back, mark, part), between(made.out, mark,
			part)
		over := math.Max(one.back-last, 0)
		x := ahead - between(made.ahead, mark, part) - over*way
		z := across - between(made.across, mark, part) - over*out
		one.off, along = x*out-z*way, x*way+z*out
		one.room = 1 + one.off*between(made.bends, mark, part)
		one.back = math.Max(one.back+along/math.Max(one.room, tightest), 0)
	}
	return one, one.back > 0 && math.Abs(along) < made.step
}

// mark is the mark at or before a distance back along the track, and how far
// on to the next it is: the first two for what is beside the body or before
// it, and the last for what is past the end.
func (made *track) mark(back float64) (index int, part float64) {
	at := math.Max(back/made.step, 0)
	last := len(made.when) - 1
	if at >= float64(last) {
		return last, 0
	}
	return int(at), at - math.Floor(at)
}

// between is a number part of the way from one of a list to the next.
func between(values []float64, index int, part float64) float64 {
	if part == 0 {
		return values[index]
	}
	return values[index] + part*(values[index+1]-values[index])
}
