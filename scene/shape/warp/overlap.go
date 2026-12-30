package warp

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// How two parts overlap is found where their surfaces are near each other. Places on a coarse
// grid are asked first, and where none is inside both parts the nearest cells are cut finer. The
// nearest places are then walked onto whichever surface they are further outside. The deepest
// few are moved to where they are deepest in both parts, and the deepest of those is kept.
//
// Two numbers come of it. How thick the shared piece is there is the shortest straight line
// through that place that stays inside both parts. How far one part must move to be clear is
// measured along straight lines through the places found, and through where a sunk part goes
// deepest into the other. It is never less than the thickness: whichever way a part goes, the
// line through the deepest place has to come off itself.
//
// Which of the two is held against a limit goes by what that first line goes through. From a
// face of one part to a face of the other, only their faces have passed each other, as where a
// hole is a little too small. A ring like that isn't far wrong, though it may be a long way from
// clear, so its thickness counts. From a face to another face of the same part, that part is
// sunk in the other. It gets no thicker however deep it goes, so there it's the move that counts.
//
// It goes by the one place where two parts are deepest in each other. Where a part has a thick
// end that's a little tight, and a thinner wall sunk somewhere else, it speaks of the end only.
//
// It can still miss an overlap much thinner than a cell of the finest cut, or a second one far
// from the first. It tries only the six axes, the line between the parts and the surfaces' own
// facings, and measures only lines through places near the ones it found. So an oddly shaped
// piece can be a little thinner than it says. A curved or interlocking pair can need a little
// more room than it says, or have a shorter way out, and a thin wall that only clips a corner
// can be told as much less than it is.

// The numbers of the search, all picked. seamGrid, seamKept and seamWalks bound its cost.
const (
	seamGrid       = 4    // seeds along each side of the two boxes' overlap
	seamFiner      = 2    // times the nearest cells are cut in eight where nothing is found
	seamKept       = 24   // cells that are cut each time
	seamFew        = 3    // places found on the grid that are enough without walking
	seamWalks      = 6    // seeds walked when fewer than that start inside both
	seamSteps      = 8    // steps of a walk
	seamClimbs     = 8    // steps to where a sunk part goes deepest, which cross the whole overlap
	seamSettled    = 3    // places that are moved to where they are deepest
	seamSettles    = 16   // steps such a move takes
	seamOpposite   = 1e-3 // under this, the sum of two unit facings says they are opposite
	seamBisections = 4    // halvings to find where the overlap ends along an axis
	seamMarch      = 80   // steps along a line toward a surface, enough for a slope of a tenth
	seamHalvings   = 3    // times the sideways look halves its step
	seamDip        = 1e-5 // metres a walk aims inside a surface
	seamTouching   = 2e-6 // metres under which two faces only touch
	seamEnd        = 1e-7 // metres from a surface that count as on it, for a line inside
	seamFit        = 0.25 // a tight fit's thickness is under this share of the move
)

// sunk says which of two parts has all of its thickness inside the other, at the place where they
// are deepest in each other.
type sunk int

const (
	sunkUnknown sunk = iota // the line through that place couldn't be measured
	sunkNeither             // only a face of each is inside the other
	sunkFirst               // the first part, in the second
	sunkSecond              // the second part, in the first
)

// overlap is the piece two parts share: how thick it is, and how to be rid of it.
type overlap struct {
	at    maths.Vec // where it is deepest in both parts
	thick float64   // its thickness there, nought where the parts share nothing
	sunk  sunk      // which part's whole thickness that is
	move  float64   // how far the second part must go to be clear of the first
	way   maths.Vec // the way it would go
}

// held returns the number of an overlap that a limit is for, and says which that is and why. For
// a part that is sunk it's how far one must move to be clear. For a tight fit it's how thick the
// piece is that they share.
func (over overlap) held(first, second string) (assess.Amount, string) {
	const all = "%q has all %.2f mm of its thickness inside %q"
	why := "how thick the piece they share is couldn't be measured"
	switch over.sunk {
	case sunkNeither:
		return assess.Amount{Quantity: "overlap-depth", Unit: "m", Value: over.thick},
			"which is how thick the piece they share is: only a face of each is inside the other"
	case sunkFirst:
		why = fmt.Sprintf(all, first, over.thick*1000, second)
	case sunkSecond:
		why = fmt.Sprintf(all, second, over.thick*1000, first)
	}
	return assess.Amount{Quantity: "move-to-clear", Unit: "m", Value: over.move},
		"which is how far one must move to be clear: " + why
}

// hint says how to be rid of the overlap. Where two walls have only just passed each other and
// the part named would have to go far to be clear, making room comes first.
func (over overlap) hint(part string) string {
	// Rounded first, and nought added, so that nothing is written as -0.00.
	hundredths := func(v float64) float64 { return math.Round(v*100)/100 + 0 }
	move := fmt.Sprintf("move %q %.2f mm towards (%.2f, %.2f, %.2f)", part, over.move*1000,
		hundredths(over.way.X), hundredths(over.way.Y), hundredths(over.way.Z))
	if over.sunk == sunkNeither && over.thick < seamFit*over.move {
		return fmt.Sprintf("make what goes inside thinner, or the hole wider, by %.2f mm all "+
			"round; or %s, which takes it off", over.thick*1000, move)
	}
	return move + ", trim with Difference or SmoothDifference, or fuse with SmoothUnion"
}

// clash is two placed parts and a way of asking how far a place is outside each.
type clash struct {
	a, b           PlacedPart
	boundA, boundB maths.Box
}

// outA is the signed distance of a place in the group's space from the first part.
func (c clash) outA(p maths.Vec) float64 { return c.a.Solid.Distance(c.a.Space.In(p)) }

// outB is the signed distance of a place in the group's space from the second part.
func (c clash) outB(p maths.Vec) float64 { return c.b.Solid.Distance(c.b.Space.In(p)) }

// inside is a place and how deep it is in both parts: the larger of its two distances.
type inside struct {
	at    maths.Vec
	worst float64
}

// look asks both parts about p. It asks the second only where the first leaves room, which
// is within reach of being inside.
func (c clash) look(p maths.Vec, reach float64) (dA, dB float64) {
	if dA = c.outA(p); dA >= reach {
		return dA, math.Inf(1)
	}
	return dA, c.outB(p)
}

// walk steps from p toward the surface it is further outside, until it is inside both.
func (c clash) walk(p maths.Vec, dA, dB float64) (inside, bool) {
	for range seamSteps {
		if max(dA, dB) < -seamTouching {
			return inside{at: p, worst: max(dA, dB)}, true
		}
		out, far := c.outA, dA
		if dB > dA {
			out, far = c.outB, dB
		}
		facing := gradient(out, p, far)
		steep := facing.Dot(facing)
		if !(steep > 0) || !finiteNumber(far) {
			break
		}
		p = p.Sub(facing.Scale((far + seamDip) / steep))
		dA, dB = c.outA(p), c.outB(p)
	}
	return inside{}, false
}

// gradient is how a distance grows about p, where it is here, by three more asks.
func gradient(out func(maths.Vec) float64, p maths.Vec, here float64) maths.Vec {
	const step = 1e-6
	return maths.V(out(p.Add(maths.V(step, 0, 0)))-here, out(p.Add(maths.V(0, step, 0)))-here,
		out(p.Add(maths.V(0, 0, step)))-here).Scale(1 / step)
}

// seed is a place that was asked about, and how far it is outside each part.
type seed struct {
	at     maths.Vec
	dA, dB float64
}

// further is how far a seed is outside the part it is further from.
func (s seed) further() float64 { return max(s.dA, s.dB) }

// sound asks both parts about the middles of cells that reach so far. It returns the middles
// that are inside both, and those whose cells may still hold such a place, the nearest first.
func (c clash) sound(middles []maths.Vec, reach float64) (found []inside, near []seed) {
	for _, at := range middles {
		// A part further off than its cell reaches is nowhere in the cell.
		from := seed{at: at}
		from.dA, from.dB = c.look(at, reach)
		switch {
		case from.further() < -seamTouching:
			found = append(found, inside{at: at, worst: from.further()})
		case from.further() < reach:
			near = append(near, from)
		}
	}
	slices.SortStableFunc(near, func(x, y seed) int { return cmp.Compare(x.further(), y.further()) })
	return found, near
}

// find returns places inside both parts within box, the deepest first.
func (c clash) find(box maths.Box) []inside {
	cell := box.Max.Sub(box.Min).Scale(1.0 / seamGrid)
	middles := make([]maths.Vec, 0, 8*seamKept)
	for i := range seamGrid * seamGrid * seamGrid {
		middles = append(middles, box.Min.Add(maths.V(cell.X*(float64(i%seamGrid)+0.5),
			cell.Y*(float64(i/seamGrid%seamGrid)+0.5),
			cell.Z*(float64(i/seamGrid/seamGrid)+0.5))))
	}
	found, near := c.sound(middles, cell.Len()/2)
	for range seamFiner {
		if len(found) > 0 {
			break
		}
		cell, middles = cell.Scale(0.5), middles[:0]
		for _, from := range near[:min(seamKept, len(near))] {
			for i := range 8 {
				middles = append(middles, from.at.Add(maths.V(cell.X*(float64(i&1)-0.5),
					cell.Y*(float64(i>>1&1)-0.5), cell.Z*(float64(i>>2)-0.5))))
			}
		}
		found, near = c.sound(middles, cell.Len()/2)
	}
	if len(found) < seamFew {
		for _, from := range near[:min(seamWalks, len(near))] {
			if place, ok := c.walk(from.at, from.dA, from.dB); ok {
				found = append(found, place)
			}
		}
	}
	slices.SortStableFunc(found, func(x, y inside) int { return cmp.Compare(x.worst, y.worst) })
	return found
}

// reachAlong returns how far along the line from p, going the way of dir, the part is last
// met: below nought if that is behind p, and -Inf if the line misses the part. It comes back
// from beyond the part's box until it is inside.
func reachAlong(out func(maths.Vec) float64, box maths.Box, p, dir maths.Vec) float64 {
	// The box is leant out a millimetre, so that the march starts clear of the part.
	enter, leave, hit := padBox(box, 1e-3).Hit(maths.Ray{At: p, Dir: dir},
		math.Inf(-1), math.Inf(1))
	if !hit {
		return math.Inf(-1)
	}
	// A march that runs out of steps has only grazed past: counting where it stopped
	// would call for far more room than the part takes.
	s := leave
	for range seamMarch {
		d := out(p.Add(dir.Scale(s)))
		if d < seamDip {
			return s
		}
		if s -= d; s < enter {
			break
		}
	}
	return math.Inf(-1)
}

// through returns how far the second part must move along dir for the line through p to be
// clear: from the last of the first part that way to the first of the second.
func (c clash) through(p, dir maths.Vec) float64 {
	return reachAlong(c.outA, c.boundA, p, dir) + reachAlong(c.outB, c.boundB, p, dir.Neg())
}

// spread returns the places to measure lines through: the deepest, and from it the furthest
// that is still inside both parts each way along each axis, so that a long overlap is measured
// at its ends as well as where it is deepest.
func (c clash) spread(found []inside, box maths.Box) []maths.Vec {
	deepest := found[0].at
	places := []maths.Vec{deepest}
	if len(found) > 1 {
		places = append(places, found[len(found)-1].at)
	}
	extent := box.Max.Sub(box.Min)
	for _, axis := range [...]maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis} {
		for _, toward := range [...]maths.Vec{axis, axis.Neg()} {
			lo, hi := maths.Bisect(0, math.Abs(extent.Dot(axis)), seamBisections,
				func(s float64) bool {
					dA, dB := c.look(deepest.Add(toward.Scale(s)), -seamTouching)
					return max(dA, dB) < -seamTouching
				})
			if lo > (hi-lo)/2 {
				places = append(places, deepest.Add(toward.Scale(lo)))
			}
		}
	}
	return places
}

// tip returns where the part that is sunk goes deepest into the other, climbing from a place in
// both. A step goes straight into the other part and then back on to the sunk one, and is tried
// again half as long where that leads nowhere deeper. Nothing is clear until its tip is out.
func (c clash) tip(p maths.Vec, which sunk, side float64) maths.Vec {
	into := c.outA
	if which == sunkFirst {
		into = c.outB
	}
	here := into(p)
	for range seamClimbs {
		next := p.Sub(gradient(into, p, here).Unit().Scale(side))
		back, ok := c.walk(next, c.outA(next), c.outB(next))
		if there := into(back.at); ok && there < here {
			p, here = back.at, there
		} else {
			side /= 2
		}
	}
	return p
}

// ways returns the ways worth trying from the deepest place: out of the first part and into the
// second, the nearer wall's first, from the middle of one to the middle of the other, and along
// the axes. A way that isn't there, as between two parts with one middle, is nought.
func (c clash) ways(deepest maths.Vec) []maths.Vec {
	facing := c.facings(deepest, c.outA(deepest), c.outB(deepest))
	near, other := facing.nA, facing.nB.Neg()
	if facing.dB > facing.dA {
		near, other = other, near
	}
	return []maths.Vec{near, other,
		boxCenter(c.boundB).Sub(boxCenter(c.boundA)).Unit(),
		maths.XAxis, maths.XAxis.Neg(), maths.YAxis, maths.YAxis.Neg(),
		maths.ZAxis, maths.ZAxis.Neg(),
	}
}

// wayOut returns the shortest move of the second part, among the ways given, that clears
// every line measured, and the way it goes. A line through a place inside both that a march
// cannot measure rules its way out.
func (c clash) wayOut(places, ways []maths.Vec) (float64, maths.Vec) {
	best, toward := math.Inf(1), maths.Vec{}
	for _, way := range ways {
		if way == (maths.Vec{}) {
			continue
		}
		var far float64
		for _, place := range places {
			// A way already longer than the best cannot become shorter.
			got := c.through(place, way)
			if math.IsInf(got, -1) {
				got = math.Inf(1)
			}
			if far = math.Max(far, got); far >= best {
				break
			}
		}
		if far < best {
			best, toward = far, way
		}
	}
	return best, toward
}

// boxesApart returns the shortest move along an axis that takes the second part's box clear of
// the first's, and the way it goes. The parts are clear of each other then too. So it's a way out
// that is sure, though there's mostly a shorter one.
func (c clash) boxesApart() (float64, maths.Vec) {
	best, toward := math.Inf(1), maths.Vec{}
	up, down := c.boundA.Max.Sub(c.boundB.Min), c.boundB.Max.Sub(c.boundA.Min)
	for _, axis := range [...]maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis} {
		if far := up.Dot(axis); far < best {
			best, toward = far, axis
		}
		if far := down.Dot(axis); far < best {
			best, toward = far, axis.Neg()
		}
	}
	return best, toward
}

// widen looks either side of the deepest places for a line along way that needs more room,
// as the line through the middle of two curved faces does.
func (c clash) widen(places []maths.Vec, way maths.Vec, far, side float64) float64 {
	u, v := tangentBasis(way)
	at := places[0]
	best := c.through(at, way)
	for _, place := range places[1:] {
		if got := c.through(place, way); got > best {
			best, at = got, place
		}
	}
	for range seamHalvings {
		for _, step := range [...]maths.Vec{u, u.Neg(), v, v.Neg()} {
			next := at.Add(step.Scale(side))
			if got := c.through(next, way); got > best {
				best, at = got, next
			}
		}
		side /= 2
	}
	return math.Max(far, best)
}

// overlapOfParts returns the piece two parts share. It is nought thick where none is found.
func overlapOfParts(a, b PlacedPart, boundA, boundB maths.Box) overlap {
	c := clash{a: a, b: b, boundA: boundA, boundB: boundB}
	box := intersectBoxes(boundA, boundB)
	found := c.find(box)
	if len(found) == 0 {
		return overlap{}
	}
	side := box.Max.Sub(box.Min).Len() / (2 * seamGrid)
	found[0] = c.deepest(found, side)
	places := c.spread(found, box)
	ways := c.ways(places[0])
	across := c.thinnest(places[0], ways)
	if goes := across.sunk(); goes == sunkFirst || goes == sunkSecond {
		// A thin wall is as deep in both parts nearly everywhere, so its tip says more. The ways
		// straight out from there are tried too, and for the thickness as well: no part is clear
		// sooner than its thinnest line is long.
		tip := c.tip(places[0], goes, side)
		places = append(places, tip)
		for _, out := range c.ways(tip)[:2] {
			ways, across = append(ways, out), c.shorter(across, places[0], out)
		}
	}
	over := overlap{at: places[0], thick: across.long(), sunk: across.sunk()}
	far, way := c.wayOut(places, ways)
	if math.IsInf(far, 1) {
		// No way out could be measured. The thickness is no guide to it for a part that is sunk.
		over.move, over.way = c.boxesApart()
		return over
	}
	over.move, over.way = c.widen(places, way, far, side), way
	return over
}
