// This file is which of a body's skin throws water up as it moves, how hard,
// and which way. Every patch is asked the same: is the edge of the water on
// it, and how fast does it come on over it.

package spray

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Moment is a body on the sea at one time, and the water round it.
type Moment struct {
	// When is the time, in seconds.
	When float64
	// Body is the frame its skin is in, as it stands on the sea.
	Body maths.Subspace
	// Goes is how fast it goes over the water and which way, in metres a second,
	// whatever the waves do to it.
	Goes maths.Vec
	// Stands is how high the water stands at a place east and south, with the
	// waves the body raises itself, and Comes how high it does without them:
	// the water the body meets, which it has not moved yet.
	Stands, Comes func(east, south float64) float64
}

// Thrower is anything on a body that throws water up: its skin, a screw or a
// spout.
type Thrower interface {
	// Throws is what it throws up between two moments, one after the other.
	Throws(before, after Moment) []Jet
}

// Jet is the water one patch of a skin throws up over a short while, or one
// part of what a screw or a spout does.
type Jet struct {
	// from is where the patch is as the while begins, and along how far on the
	// skin's next one is, along the water's edge.
	from, along maths.Vec
	// pushes is how far the skin pushes the water at it over the while,
	// straight out, and passes how far it slides on past it.
	pushes, passes maths.Vec
	// way is how fast the water goes and which way, in metres a second, and
	// carries how much of that is only that the body goes along: all of the
	// water shares it, and none of it tears the water.
	way, carries maths.Vec
	// own, ownAlong and ownPasses are the patch's place, along and passes in
	// the body's frame, and slides how fast the water slides along the skin.
	own, ownAlong, ownPasses, slides maths.Vec
	// faces is how much area its drops have between them, seen from one side,
	// in square metres.
	faces float64
	// air is how they are in the air.
	air airs
}

// edge is how far over the edge of the water, and under it, a patch still
// throws, in metres, and edgeGrains the same in grains of a coarse skin. The
// water runs up and down a hull by about so much in ripples nobody reckoned.
const edge, edgeGrains = 0.12, 1.2

// begins and whole are how fast skin must come on over the water, in metres a
// second, to throw any drops, and to throw all it can. Under the one the sheet
// falls back as it rose. Picked by eye, from hulls: one that parts the water
// at a walk has a smooth wave at her bow, and at a run a white one.
const begins, whole = 1.2, 3.5

// gives is how much area of drops a second each metre of edge throws up that
// comes on at one metre a second, in square metres, seen from one side.
// Picked by eye. The water thrown goes as how fast the skin comes on, and how
// finely it is broken goes so too, up to whole.
const gives = 3.0

// jets is how fast the sheet a wall throws up runs along it, as a multiple of
// how fast the wall comes on, and no faster than the water comes at the body:
// a sharp bow's sheet climbs higher than its sides come on, and a blunt one's
// no higher than it goes. Skin that leans out over the water squeezes it, and
// is run along faster, by squeezes for each metre it leans out in a metre up.
//
// fastest is the most of all that, as the same multiple. Picked: a wedge that
// falls flat shoots its water out faster still, and so thin that the air stops
// it at once.
const jets, squeezes, fastest = 2.4, 1.2, 5.0

// carried is the share of its own speed a body gives the water it throws, by
// rubbing on it. Picked.
const carried = 0.12

// leansBack are how far skin may face up, as the upward part of its way out,
// and throw all it would as a wall, and from how far it throws none: water
// runs up over a round back and stays on it.
const leansBack, liesBack = 0.15, 0.75

// meshed is how far apart in metres the water's height is asked for under a
// body, to be read between. Its own waves climb by a hand's breadth in that.
const meshed = 0.25

// sheet is how high some water stands, asked once at each corner of a lattice
// and read between them. Half a yacht's skin is near enough the water's edge
// to have to ask, and to ask the sea itself each time takes a hundred times as
// long.
type sheet struct {
	stands func(east, south float64) float64
	known  map[[2]int]float64
}

// sheetOf is a sheet of some water, with nothing asked of it yet.
func sheetOf(stands func(east, south float64) float64) sheet {
	return sheet{stands: stands, known: map[[2]int]float64{}}
}

// at is how high the water stands at a place.
func (water sheet) at(place maths.Vec) float64 {
	east, south := place.X/meshed, place.Z/meshed
	column, row := math.Floor(east), math.Floor(south)
	var height float64
	for corner := range 4 {
		right, down := corner&1, corner>>1
		height += shared(east-column, right) * shared(south-row, down) *
			water.corner([2]int{int(column) + right, int(row) + down})
	}
	return height
}

// corner is how high the water stands at a corner of the lattice.
func (water sheet) corner(at [2]int) float64 {
	height, known := water.known[at]
	if !known {
		height = water.stands(float64(at[0])*meshed, float64(at[1])*meshed)
		water.known[at] = height
	}
	return height
}

// Throws is what a skin throws up between two moments.
func (skin *Skin) Throws(before, after Moment) []Jet {
	seconds := after.When - before.When
	wide := math.Max(edge, edgeGrains*skin.grain)
	stands, comes, came := sheetOf(after.Stands), sheetOf(after.Comes),
		sheetOf(before.Comes)
	var thrown []Jet
	turn := after.Body.Orientation
	for _, each := range skin.patches {
		to, out := after.Body.Out(each.at), turn.Out(each.out)
		over := math.Abs(to.Y-stands.at(to)) / wide
		upright := math.Hypot(out.X, out.Z)
		if !(over < 1 && upright > 0) {
			continue
		}
		one := Jet{from: before.Body.Out(each.at), own: each.at, air: thin}
		goes := to.Sub(one.from).Scale(1 / seconds)
		rises := (comes.at(to) - came.at(to)) / seconds
		if !one.thrown(goes, out, rises, upright) {
			continue
		}
		// how long an edge the patch is, a level line across it: its area
		// over its height, by how near the water's edge is to its middle
		one.spans(each.area*upright*(1-over)/wide, goes, out, skin.grain,
			seconds)
		one.ownAlong, one.ownPasses = turn.In(one.along), turn.In(one.passes)
		one.slides = turn.In(out.Scale(goes.Dot(out)).Sub(goes))
		thrown = append(thrown, one)
	}
	return thrown
}

// spans puts in what the patch that throws the jet has of the water's edge: so
// many metres of it, along a grain, over some seconds, as the patch goes so
// fast and faces out so.
func (jet *Jet) spans(long float64, goes, out maths.Vec, grain,
	seconds float64) {
	jet.faces *= long * seconds
	jet.along = maths.V(out.Z, 0, -out.X).
		Scale(grain / math.Hypot(out.X, out.Z))
	pushes := out.Scale(goes.Dot(out))
	jet.pushes, jet.passes = pushes.Scale(seconds),
		goes.Sub(pushes).Scale(seconds)
}

// thrown is whether skin that goes so, facing out, throws any water that
// rises so fast under it; and if it does, gives the jet its speed, and for its
// faces how much of them a metre of the skin throws up a second.
//
// Only water that is new to the skin is thrown: what slips in along it, by a
// sharp bow, or is climbed as the body falls. A blunt one that goes steadily on
// has a hill of water before it that it pushes along, and throws next to none.
func (jet *Jet) thrown(goes, out maths.Vec, rises, upright float64) bool {
	comes := goes.X*out.X + goes.Z*out.Z +
		math.Min(out.Y, 0)*(goes.Y-rises)
	slips := (goes.X*out.Z - goes.Z*out.X) / upright
	climbs := (goes.Y - rises) / upright
	share := maths.Smooth(begins, whole, comes) *
		(1 - maths.Smooth(leansBack, liesBack, out.Y)) *
		math.Min(1, math.Hypot(slips, climbs)/comes)
	if !(share > 0) {
		return false
	}
	leans := math.Max(-out.Y, 0) / upright
	meets := maths.V(goes.X, goes.Y-rises, goes.Z).Len()
	runs := math.Min(fastest*comes, math.Hypot(math.Min(jets*comes, meets),
		squeezes*leans*comes))
	up := maths.Up.Sub(out.Scale(out.Y)).Scale(1 / upright)
	jet.way = up.Scale(runs).Add(maths.V(out.X, 0, out.Z).Scale(comes)).
		Add(maths.V(goes.X, 0, goes.Z).Scale(carried))
	jet.faces = gives * share * comes * math.Min(comes, whole)
	return true
}
