// This file is the pattern of a body that did not always go as it goes now:
// the steady patterns of the ways it went, each laid along the part of its
// track it went that way on.
//
// A wave keeps the length its speed gave it. Between two speeds a steady
// pattern is drawn out or in along the track, by the square of the one speed
// over the other, so that where two patterns blend their crests lie together.
//
// Foam does not go along with the body as its waves do. It stays where it was
// made and is as old as it is long since the body passed there.

package wake

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/elements/water/foam"
)

// lane is one state's pattern along a track: at each mark, how far back in
// that pattern its waves are, how far back its foam is, and how much of the
// pattern shows.
type lane struct {
	state             *state
	back, gone, share []float64
}

// trail is a track and what lies along it.
type trail struct {
	*track
	// long is the body's length on the water.
	long float64
	all  []*lane
	// shown are the lanes that show anything at a mark or the one after it.
	shown [][]*lane
}

// lanes lays each state the body was in along the track.
func (laid *trail) lanes(voyage *Voyage) error {
	held := map[int]*lane{}
	take := func(which, mark int, share float64) {
		one, known := held[which]
		if !known {
			one = &lane{state: voyage.solved(which),
				share: make([]float64, len(laid.when))}
			held[which] = one
			laid.all = append(laid.all, one)
		}
		one.share[mark] += share
	}
	paces := make([]float64, len(laid.when))
	for mark, when := range laid.when {
		paces[mark] = voyage.way.At(when).pace()
		goes := voyage.between(when)
		if goes.share < 1 {
			take(goes.from, mark, 1-goes.share)
		}
		if goes.share > 0 {
			take(goes.to, mark, goes.share)
		}
	}
	for _, one := range laid.all {
		if one.state.err != nil {
			return one.state.err
		}
		one.drawn(paces, laid.track)
	}
	laid.showing()
	return nil
}

// drawn finds how far back in the lane's own pattern each mark of a track is,
// for a body that went past them at some paces. Waves are as far back as they
// are long, and foam as far as the body would have gone since it was made.
func (one *lane) drawn(paces []float64, along *track) {
	one.back = make([]float64, len(paces))
	one.gone = make([]float64, len(paces))
	own := one.state.stand.pace()
	for mark := 1; mark < len(paces); mark++ {
		pace := (paces[mark-1] + paces[mark]) / 2
		one.back[mark] = one.back[mark-1] + along.step*own*own/(pace*pace)
		one.gone[mark] = own * (along.when[0] - along.when[mark])
	}
}

// showing finds which lanes show at each mark or the one after it.
func (laid *trail) showing() {
	laid.shown = make([][]*lane, len(laid.when))
	for mark := range laid.shown {
		next := min(mark+1, len(laid.when)-1)
		for _, one := range laid.all {
			if one.share[mark] > 0 || one.share[next] > 0 {
				laid.shown[mark] = append(laid.shown[mark], one)
			}
		}
	}
}

// steady is the one state of a body that has come straight and always gone
// the same, or none for any other.
func (laid *trail) steady() *state {
	if laid.bent || len(laid.all) != 1 {
		return nil
	}
	return laid.all[0].state
}

// crowded and roomy are how much room there must be between a place and the
// middle of the track's bend for the pattern to show there at all, and to
// show whole. Within a bend the lanes of one part of the track run into those
// of another, and no wave is right there.
const crowded, roomy = 0.1, 0.5

// height is how high the water stands at a place in the body's frame, as the
// windows up to one show it.
func (laid *trail) height(window int, ahead, across float64) float64 {
	var sum float64
	laid.each(ahead, across, func(here beside) {
		if here.room > crowded {
			sum += smoothly(here.room) * laid.lying(window, here)
		}
	})
	return sum
}

// lying is how high the patterns stand that lie beside one part of the track.
func (laid *trail) lying(window int, here beside) float64 {
	mark, part := laid.mark(here.back)
	var sum float64
	for _, one := range laid.shown[mark] {
		own := laid.at(one.back, here.back)
		wide := (math.Max(own, 0) + laid.long) /
			(math.Max(here.back, 0) + laid.long)
		sum += between(one.share, mark, part) * one.state.raised.standing(
			window, laid.aft-own, here.off*wide)
	}
	return sum
}

// at is how far back a place on the track is by a lane's own reckoning, given
// at each mark. Before the first mark and past the last it goes on as the
// track does.
func (laid *trail) at(reckoned []float64, back float64) float64 {
	mark, part := laid.mark(back)
	past := back - laid.step*(float64(mark)+part)
	return between(reckoned, mark, part) + past
}

// white is the foam at a place in the body's frame: what the body left there
// each time it passed, as old as that is by now.
func (laid *trail) white(ahead, across float64) foam.Foam {
	var all foam.Foam
	laid.each(ahead, across, func(here beside) {
		mark, part := laid.mark(here.back)
		for _, one := range laid.shown[mark] {
			share := between(one.share, mark, part)
			all = all.Plus(one.state.raised.White(
				laid.aft-laid.at(one.gone, here.back), here.off).
				Times(foam.Foam{Brief: share, Lasting: share}))
		}
	})
	return all
}

// smoothly is how much of a pattern shows for the room there is.
func smoothly(room float64) float64 {
	share := math.Min(1, (room-crowded)/(roomy-crowded))
	return share * share * (3 - 2*share)
}

// standing is how high a pattern stands at a place, as its windows up to one
// show it. It is nought for still water.
func (raised *Raised) standing(last int, ahead, across float64) float64 {
	var all Rise
	for _, window := range raised.windows[:min(last+1,
		len(raised.windows))] {
		all = window.laid(all, ahead, across, 0)
	}
	return all.Height
}

// pattern is the whole of the trail in some windows, the outermost first, and
// its foam on water that takes any.
func (laid *trail) pattern(planned []*Window, water Water) *Raised {
	made := &Raised{worn: laid.shown[0][0].state.raised.worn}
	for which, window := range planned {
		heights := make([]float64, window.Ahead*window.Across)
		if water.Foams > 0 {
			window.foams()
		}
		inParallel(window.Across, func(row int) {
			for column := range window.Ahead {
				at := row*window.Ahead + column
				ahead, across := window.place(at)
				heights[at] = laid.height(which, ahead, across)
				if water.Foams > 0 {
					window.keep(at, laid.white(ahead, across))
				}
			}
		})
		coming := made.comes(window, heights)
		window.weigh(heights)
		made.lay(window, coming, window.unseen(make([]bool, len(heights)),
			planned[which+1:]))
	}
	return made
}

// comes is how high the waves a window adds to a pattern stand where it comes
// in, from its whole heights.
func (raised *Raised) comes(window *Window, heights []float64) float64 {
	own := slices.Clone(heights)
	inParallel(window.Across, func(row int) {
		for at := row * window.Ahead; at < (row+1)*window.Ahead; at++ {
			ahead, across := window.place(at)
			if window.shown(ahead, across).Height < 1 {
				own[at] -= raised.At(ahead, across).Height
			}
		}
	})
	return window.atBorder(own)
}
