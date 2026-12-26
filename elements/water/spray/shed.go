// This file is what each patch of a body does that goes in and out of the water
// by a way of its own: throws it up as it goes in, holds it open behind itself,
// drags it up as it comes out, and drips.

package spray

import (
	"math"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// yachtly is the grain of a yacht's skin, in metres, whose sheets are torn as
// thin says. A body of a finer grain is a smaller one, and tears a sheet in as
// much smaller fingers. Those of a larger one are no wider than a yacht's.
const yachtly = 0.1

// broken is what share of a string off the body is gaps once it has come apart.
// Picked by eye: strings that hold together stand side by side like a fence.
const broken = 0.65

// tears is how a sheet of water off the body is in the air. Its mist is no
// matter of how fast it goes: such water is broken as it leaves the sea.
func (splash *Splash) tears() airs {
	air := thin
	air.fine, air.gaps = math.Min(1, splash.fine.grain/yachtly), broken
	air.drops = sizes[:]
	return air
}

// throws is what the body throws up as it goes into the water, in the last
// while of its fine patches: what a hull's skin would (Skin.Throws), but in a
// crown.
func (splash *Splash) throws(fine seen) []Jet {
	last := fine.last()
	seconds := fine.when[last] - fine.when[last-1]
	wide := math.Max(edge, edgeGrains*splash.fine.grain)
	var thrown []Jet
	for index, each := range fine.patches[last] {
		off := math.Abs(each.over) / wide
		upright := math.Hypot(each.out.X, each.out.Z)
		if !(off < 1 && upright > 0) {
			continue
		}
		was, goes := fine.patches[last-1][index], fine.goes(last, index)
		// how fast the water itself comes up there: how its height under the
		// patch has changed, less what is only that it goes on over a slope
		rises := ((each.at.Y-each.over)-(was.at.Y-was.over))/seconds -
			goes.X*each.east - goes.Z*each.south
		one := Jet{from: was.at, own: each.at, air: splash.tears()}
		if !one.thrown(goes, each.out, rises, upright) {
			continue
		}
		one.spans(each.area*upright*(1-off)/wide, goes, each.out,
			splash.fine.grain, seconds)
		one.ownAlong, one.ownPasses = one.along, one.passes
		splash.crowned(&one)
		thrown = append(thrown, one)
	}
	return thrown
}

// crowns is how high a body throws the water it goes into, at the most, as a
// multiple of half its thickness: a ball half a metre across three quarters of
// a metre. Picked by eye, for a thin sheet off a small body is soon stopped by
// the air. widens is how fast the crown opens, as a share of that upward speed.
//
// rooted is how much slower the foot goes of any water that stands up out of
// the sea than its top does, as a share, for the last of it hardly leaves the
// sea at all. fills is how much more of it there is in a crown than in the sheet
// off a hull that comes on as fast: it is drawn out all the way from the sea.
const crowns, widens, rooted, fills = 3.0, 0.6, 0.9, 2.0

// crowned makes a crown of the water that the body throws up as it goes in, of
// what would go up a hull's side. That leaves the sea and goes on up the side,
// and this opens round the place and stands on the water.
func (splash *Splash) crowned(jet *Jet) {
	aside := math.Hypot(jet.way.X, jet.way.Z)
	up := math.Min(jet.way.Y*half,
		math.Sqrt(2*gravity*crowns*splash.fine.thick))
	opens := math.Min(1, widens*up/math.Max(aside, least))
	jet.way = maths.V(jet.way.X*opens, up, jet.way.Z*opens)
	jet.air.draws, jet.air.drops = rooted, strung
	jet.faces *= fills
}

// closing is from what share of the time a hole stays open it begins to shut.
const closing = 0.6

// presses is the pieces of the body that are under the water, as the water
// feels them, at the last of its stances, and those of a hole that stands open
// behind it. No water lies on what looks up out of the hole, or only what has
// shut over it, so the body takes up the room of the hole as well as its own.
func (splash *Splash) presses(coarse seen) (body, holes []wake.Press) {
	for index, each := range coarse.patches[coarse.last()] {
		if each.over >= 0 {
			continue
		}
		ahead, across := laid(each.at)
		one := wake.Press{Ahead: ahead, Across: across, Deep: -each.over,
			Below: -each.looks.Y}
		if each.looks.Y > 0 {
			opened, gone := splash.hole(coarse, index)
			if open := opened * (1 - maths.Smooth(closing, 1, gone)); open > 0 {
				floor := one
				floor.Below, one.Deep = -one.Below, one.Deep*(1-open)
				holes = append(holes, floor, one)
			}
		}
		body = append(body, one)
	}
	return body, holes
}

// hole is how far the water was held open by a patch as it went in, and what
// share has gone of the time till that shuts. It is open whole, one, where the
// patch left the water behind it as fast as water falls that is as deep as the
// body is thick, and not at all at half that speed.
func (splash *Splash) hole(coarse seen, patch int) (opened, gone float64) {
	seconds, first, known := coarse.since(patch)
	if !known {
		return 0, 1
	}
	leaves := -coarse.goes(first, patch).Dot(coarse.patches[first][patch].out)
	return maths.Smooth(half, 1, leaves/
		math.Sqrt(2*gravity*2*splash.coarse.thick)), seconds / splash.shuts()
}

// spurting is how much area of drops each square metre of skin sends up that a
// hole shuts behind, in square metres seen from one side, climbs how fast they
// go up, as a share of how fast water falls that is as deep as the skin had got
// by then, and narrows how far in from the hole's rim they stand up, as a share
// of its breadth. Picked by eye.
//
// It is a heap of broken water and no row of jets: heaps is how many jets go up
// for each patch of the skin, unruly how much slower than that some of them go,
// as a share, and leans how far off upright, as a share of how fast.
const spurting, climbs, narrows, heaps, unruly, leans = 1.6, 0.68, 0.7, 3, 0.65,
	0.3

// spurts is the water that stands up in a jet where a hole behind the body has
// shut in the last while of its coarse patches.
func (splash *Splash) spurts(coarse seen) []Jet {
	last, air := coarse.last(), splash.tears()
	seconds := coarse.when[last] - coarse.when[last-1]
	air.draws, air.drops = rooted, gouts
	var made []Jet
	for index, each := range coarse.patches[last] {
		if each.over >= 0 || each.looks.Y <= 0 {
			continue
		}
		opened, gone := splash.hole(coarse, index)
		late := (gone - 1) * splash.shuts()
		if opened == 0 || late < 0 || late >= seconds {
			continue
		}
		_, first, _ := coarse.since(index)
		went := coarse.patches[first][index]
		in := went.out.Scale(-narrows * splash.coarse.thick)
		from := maths.V(went.at.X+in.X, went.at.Y-went.over, went.at.Z+in.Z)
		up := climbs * math.Sqrt(-2*gravity*each.over)
		for heap := range heaps {
			way, along := heaped(index*heaps + heap)
			along = along.Scale(splash.coarse.grain)
			made = append(made, Jet{from: from.Add(along), along: along,
				own: from, ownAlong: along, air: air, way: way.Scale(up),
				faces: opened * spurting * each.area / heaps})
		}
	}
	return made
}

// heaped is which way the water goes, and what share of the speed it might
// have, of one of the jets that a hole throws up where it shuts, by the jet's
// number; and how far aside of its patch's middle it is, on the level, in
// patches.
func heaped(number int) (way, along maths.Vec) {
	drawn := func(which uint64) float64 {
		return 2*noise.Stirred(noise.Mix(uint64(number))<<3+which) - 1
	}
	return maths.V(leans*drawn(1), 1, leans*drawn(2)).
			Scale(1 - unruly*half*(1+drawn(0))),
		maths.V(drawn(3), 0, drawn(4))
}

// level is a level way along skin that faces out so, so many metres long. Skin
// that lies level itself has every such way, and is given one of them.
func level(out maths.Vec, long float64) maths.Vec {
	way := maths.V(out.Z, 0, -out.X)
	if way.Len() < half {
		way = maths.V(1, 0, 0)
	}
	return way.Unit().Scale(long)
}

// dragging is how much area of drops a square metre of skin drags out of the
// sea as it comes through the surface, in square metres seen from one side, and
// trailing what share of the skin's speed that water has. flinging is how fast
// it is flung off the skin, as another such share.
//
// Picked by eye. The water next to a skin goes along with it, all the way at
// the skin and hardly at all a finger off, so what is drawn up is a ragged
// skirt round the place, that leans the way the body went and falls back.
const dragging, trailing, flinging = 0.7, 0.45, 0.14

// drags is the water the body drags up with it where it came out of the sea in
// the last while of its fine patches.
func (splash *Splash) drags(fine seen) []Jet {
	last := fine.last()
	during := fine.when[last] - fine.when[last-1]
	var dragged []Jet
	for index, each := range fine.patches[last] {
		out, _, known := fine.since(index)
		if each.over <= 0 || !known || out > during {
			continue
		}
		goes := fine.goes(last, index)
		along := level(each.out, splash.fine.grain)
		dragged = append(dragged, Jet{from: each.at.Sub(goes.Scale(out)),
			along: along, own: each.at, ownAlong: along, air: splash.tears(),
			way: goes.Scale(trailing).
				Add(each.out.Scale(flinging * goes.Len())),
			faces: dragging * each.area})
	}
	return dragged
}

// clings is how much area the drops have that a square metre of skin lets go of
// once it is out of the water, in square metres seen from one side, and drains
// how many seconds it is till all but 1/e of them have gone. After drips
// seconds there are none. Picked by eye: a skin comes out with a film of water
// on it, and by the time an animal is at the top of its leap most of that has
// run off.
const clings, drains, drips = 0.6, 0.28, 1.2

// seeps is how fast water runs down over skin, in metres a second, and hangs
// how much of what it holds skin that looks up lets go of, as a share of what
// skin that looks down does: it runs round and down first. Picked.
const seeps, hangs = 0.8, 0.35

// gathers is how many patches of skin let their water go at one of them, and
// stringy how broad the string is it drops off in, as a share of a patch.
// Picked by eye: water runs together on a skin before it drops off, and let go
// of by every patch it is a fog.
const gathers, stringy = 36, 0.3

// running is how water that runs off a skin is in the air: in strings of large
// drops, that the air holds less. Those soon come apart into beads, or each
// would be a line drawn after the patch it ran off.
var running = airs{lives: 1.5, parts: 0.5, grips: 0.45, ragged: 0.7, gaps: 0.75,
	fine: 0.2, drops: largest}

// strings is the water that runs off the body where it is out of the sea, in
// the last while of its fine patches.
func (splash *Splash) strings(fine seen) []Jet {
	last := fine.last()
	during := fine.when[last] - fine.when[last-1]
	var shed []Jet
	for index, each := range fine.patches[last] {
		if each.over <= 0 || !gathering(index) {
			continue
		}
		out, _, known := fine.since(index)
		if !known || out > drips {
			continue
		}
		// what is let go of in the while, of all that is
		wet := math.Min(out, during)
		share := math.Exp(-(out-wet)/drains) - math.Exp(-out/drains)
		goes := fine.goes(last, index)
		down := maths.Up.Sub(each.out.Scale(each.out.Y)).Scale(-seeps)
		along := level(each.out, stringy*splash.fine.grain)
		shed = append(shed, Jet{from: each.at.Sub(goes.Scale(wet)),
			along: along, passes: goes.Scale(wet), own: each.at,
			ownAlong: along, air: running, carries: goes, way: goes.Add(down),
			faces: gathers * clings * each.area * share *
				(hangs + (1-hangs)*math.Max(0, -each.out.Y))})
	}
	return shed
}

// gathering is whether a patch of a body is one where water runs together.
func gathering(patch int) bool {
	return noise.Stirred(noise.Mix(uint64(patch)))*gathers < 1
}

// froths is how many layers of foam a square metre of drops leaves on a square
// metre of the water it was thrown out of, and spatters how wide a spot of it
// is about each patch that threw, in its grains. Picked by eye.
const froths, spatters = 2.2, 3.0

// lands is how fast the water goes whose fall stands for that of a whole jet,
// as a share of the jet's top, and beats how much foam it makes there, as a
// share of what the jet left where it was thrown. scattered is how much wider
// the spot is. Picked by eye.
const lands, beats, scattered = 0.75, 0.8, 1.8

// froth is the foam some water leaves that was thrown up by a time in seconds,
// in spots so wide. It was torn out of the sea there, and beats the sea white
// again where it falls; and it takes air down with it, that goes on the way the
// skin went and comes up after a while.
func froth(jets []Jet, wide, when float64) []wake.Spot {
	var made []wake.Spot
	for _, one := range jets {
		layers := froths * one.faces / (wide * wide)
		made = append(made, one.falls(wide, when))
		for _, comes := range risings {
			ahead, across := laid(one.from.Add(one.passes.Add(one.pushes).
				Scale(comes.goes)))
			made = append(made, wake.Spot{Ahead: ahead, Across: across,
				When: when + comes.after, Wide: wide * comes.wide,
				Layers: layers * comes.share / (comes.wide * comes.wide)})
		}
	}
	return made
}

// falls is the foam a jet beats up where it comes down again, that was thrown
// up by a time in seconds out of water so wide.
func (jet Jet) falls(wide, when float64) wake.Spot {
	aloft := 2 * lands * math.Max(0, jet.way.Y) / gravity
	ahead, across := laid(jet.from.Add(jet.way.Scale(lands * aloft)))
	wide *= scattered
	return wake.Spot{Ahead: ahead, Across: across, When: when + aloft,
		Wide: wide, Layers: beats * froths * jet.faces / (wide * wide)}
}

// rising is one part of the foam some thrown water makes: what share of it that
// is, how many seconds after the water was thrown it is there, how much wider
// than at once, and how much further on its way than the skin went in a while.
type rising struct{ share, after, wide, goes float64 }

// risings are the foam that is there at once, and what comes up later. Picked.
var risings = [...]rising{{0.45, 0, 1, 0}, {0.33, 0.45, 1.7, 3},
	{0.22, 1.3, 2.6, 5}}
