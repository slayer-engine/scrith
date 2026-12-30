package warp

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// How thick the piece two parts share is, at the place where it is deepest.

// facings is how far a place is outside each of two parts, and the way straight out of each.
// Where a distance is only a bound, its own slope there puts it right.
type facings struct {
	dA, dB float64
	nA, nB maths.Vec
}

// facings returns the two facings at p, which is so far outside each part.
func (c clash) facings(p maths.Vec, dA, dB float64) facings {
	gA, gB := gradient(c.outA, p, dA), gradient(c.outB, p, dB)
	return facings{dA: dA / gA.Len(), dB: dB / gB.Len(), nA: gA.Unit(), nB: gB.Unit()}
}

// deeper returns the step, no longer than side, that takes a place furthest into both parts if
// their walls are flat. It makes the two walls as far off as each other, and what is left of
// the step goes away from both. A place midway between opposite walls stays where it is.
func (f facings) deeper(side float64) maths.Vec {
	across, along := f.nA.Sub(f.nB), f.nA.Add(f.nB)
	level := across.Scale((f.dB - f.dA) / across.Dot(across))
	if !(level.Len() < side) {
		// One wall is so much the nearer that all of the step goes away from it.
		if f.dA > f.dB {
			return f.nA.Scale(-side)
		}
		return f.nB.Scale(-side)
	}
	if along.Len() < seamOpposite {
		return level
	}
	return level.Sub(along.Unit().Scale(math.Sqrt(side*side - level.Dot(level))))
}

// settle moves a place inside both parts to where it is deepest in them, as a bubble comes to
// rest where the gap is widest. No step is longer than side, and one that leads nowhere deeper
// is tried again half as long.
func (c clash) settle(from inside, side float64) inside {
	facing := c.facings(from.at, c.outA(from.at), c.outB(from.at))
	for range seamSettles {
		step := facing.deeper(side)
		if step.Len() < seamEnd {
			break
		}
		next := from.at.Add(step)
		dA, dB := c.outA(next), c.outB(next)
		if worst := max(dA, dB); worst < from.worst {
			from, facing = inside{at: next, worst: worst}, c.facings(next, dA, dB)
		} else {
			side /= 2
		}
	}
	return from
}

// deepest settles the first few of the places found, and returns the deepest it came to.
func (c clash) deepest(found []inside, side float64) inside {
	var best inside
	for _, from := range found[:min(seamSettled, len(found))] {
		if got := c.settle(from, side); got.worst < best.worst {
			best = got
		}
	}
	return best
}

// end is where a line comes out of the piece two parts share: how far along the line that is, and
// how far outside each part the line is there.
type end struct{ far, dA, dB float64 }

// ofA says whether that is at a face of the first part. It's of both parts where their faces lie
// in each other, and of neither where the march gave up on the way.
func (e end) ofA() bool { return e.dA > -seamTouching }

// ofB says the same of the second part.
func (e end) ofB() bool { return e.dB > -seamTouching }

// leaves returns where the line from p along dir comes out of either part. It gives up at upTo.
func (c clash) leaves(p, dir maths.Vec, upTo float64) end {
	var out end
	for range seamMarch {
		at := p.Add(dir.Scale(out.far))
		out.dA, out.dB = c.outA(at), c.outB(at)
		deep := -max(out.dA, out.dB)
		if deep < seamEnd {
			break
		}
		if out.far += deep; out.far >= upTo {
			break
		}
	}
	return out
}

// line is a straight line through a place inside both parts, as far as it stays inside them.
type line struct {
	way           maths.Vec
	ahead, behind end // where it comes out each way from the place
}

// long is the whole length of the line.
func (l line) long() float64 { return l.ahead.far + l.behind.far }

// sunk returns the part that the line goes right through, from a face to another face of it.
// Where that's so of both, as where one part lies in the place of the other, it is the second.
func (l line) sunk() sunk {
	ahead, behind := l.ahead, l.behind
	switch {
	case !ahead.ofA() && !ahead.ofB(), !behind.ofA() && !behind.ofB():
		return sunkUnknown
	case ahead.ofB() && behind.ofB():
		return sunkSecond
	case ahead.ofA() && behind.ofA():
		return sunkFirst
	}
	return sunkNeither
}

// shorter returns the line through p along dir where that is shorter than best, or best.
func (c clash) shorter(best line, p, dir maths.Vec) line {
	if dir == (maths.Vec{}) {
		return best
	}
	got := line{way: dir, ahead: c.leaves(p, dir, best.long())}
	got.behind = c.leaves(p, dir.Neg(), best.long()-got.ahead.far)
	if got.long() < best.long() {
		return got
	}
	return best
}

// facing returns the way the second part would go to come straight off the wall at a line's end:
// out of the first part where the wall is the first's, and into the second where it is its own.
func (c clash) facing(at maths.Vec, wall end) maths.Vec {
	if wall.dA > wall.dB {
		return gradient(c.outA, at, c.outA(at)).Unit()
	}
	return gradient(c.outB, at, c.outB(at)).Unit().Neg()
}

// thinnest returns the shortest line through p that stays inside both parts, of those along
// the ways given. Midway between two faces of one part no way out of it can be told from p. So
// the line is then turned to face the wall it comes out of ahead, and the one behind.
func (c clash) thinnest(p maths.Vec, ways []maths.Vec) line {
	best := line{ahead: end{far: math.Inf(1)}}
	for i, dir := range ways {
		if i == 0 || dir != ways[i-1].Neg() { // the other way round is the same line
			best = c.shorter(best, p, dir)
		}
	}
	best = c.shorter(best, p, c.facing(p.Add(best.way.Scale(best.ahead.far)), best.ahead))
	return c.shorter(best, p, c.facing(p.Sub(best.way.Scale(best.behind.far)), best.behind))
}
