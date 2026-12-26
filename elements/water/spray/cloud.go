// This file is where all the drops are at one moment: every thread of water
// that has left the skin and not yet come down, laid on one grid.

package spray

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// While is what a body threw up over a short while: the jets its skin threw
// between two moments, and when those were, in seconds.
type While struct {
	Jets         []Jet
	Began, Ended float64
}

// Round is what there is round a body's spray at the moment it is seen.
type Round struct {
	// Now is that moment, on the clock the whiles were told by.
	Now float64
	// Level is the body's frame on the sea, level whatever the waves do. The
	// cloud is in it.
	Level maths.Subspace
	// Stands is how high the water stands at a place east and south, as it is
	// drawn, and Holds whether the body is at a place on the sea. Neither has
	// drops in it.
	Stands func(east, south float64) float64
	Holds  func(place maths.Vec) bool
	// Wind is how fast the air goes ten metres up, and which way, in metres a
	// second.
	Wind maths.Vec
	// Amount is how much there is of all the drops, as a multiple.
	Amount float64
}

// finer is how much of a skin's grain a cloud's cell is long: five centimetres
// on a yacht of thirty metres.
const finer = 0.5

// smooth is how many cells wide a fleck is at the least, from its middle to its
// rim, so that the grid shows none of its own cells.
const smooth = 1.3

// longways is how many cells long a cloud may be: from a body that goes at
// forty metres a second back to where its oldest water left it is a hundred
// metres, and a finger's breadth to each cell would fill a computer's memory.
const longways = 1200

// Grained is how fine a grain a cloud is to be laid with for this skin, on a
// body that goes so many metres while its water is in the air: the skin's own,
// or a coarser one where that way is long.
func (skin *Skin) Grained(goes float64) float64 {
	return math.Max(skin.grain, goes/(longways*finer))
}

// NewCloud is the drops of some whiles as they are now, for a skin of a grain.
// One of no drops has no cells.
func NewCloud(whiles []While, round Round, grain float64) *Cloud {
	step := finer * grain
	thrown := make([][]fleck, len(whiles))
	inParallel(len(whiles), func(index int) {
		thrown[index] = whiles[index].flecks(round, smooth*step)
	})
	flecks := slices.Concat(thrown...)
	cloud := over(flecks, step)
	cloud.lay(flecks)
	cloud.cut(round)
	return cloud
}

// strands is how many threads of water stand for all a patch throws in one
// while. Each is of water in a place of its own, by the patch or in its way:
// aside and ahead are how far each is from the one before it, as shares of the
// patch and of how far it goes on. They are Roberts's two numbers, by which no
// few of the threads ever fall close together.
const strands, aside, ahead = 4, 0.7548776662466927, 0.5698402909980532

// spare is how many bits of a word are left out of a thread's number, so that
// the shares worked out of it are good to a millionth.
const spare = 44

// flecks are where the drops of a while are now, each thread of them at the
// least so wide. What is not thrown yet, has fallen, or has flown into the body
// is left out.
func (while While) flecks(round Round, least float64) []fleck {
	flies := flight{Round: round, water: sheetOf(round.Stands),
		wind: round.Wind.Scale(lowly), least: least,
		oldest: round.Now - while.Began,
		newest: math.Max(0, round.Now-while.Ended)}
	if !(flies.oldest > flies.newest) {
		return nil
	}
	flies.share = (flies.oldest - flies.newest) / (while.Ended - while.Began)
	// each while begins its count of threads at a number of its own
	number := noise.Mix(math.Float64bits(while.Began)) >> spare
	var made []fleck
	for _, jet := range while.Jets {
		if flies.oldest >= jet.air.lives {
			number += strands
			continue
		}
		for range strands {
			number++
			one := jet.thread(number, while.Began, flies.oldest)
			for which, drops := range jet.air.breaks() {
				for piece := range drops.pieces {
					if where, aloft := flies.fleck(one, which, piece, drops,
						noise.Mix(number<<8|uint64(which<<4|piece))); aloft {
						made = append(made, where)
					}
				}
			}
		}
	}
	return made
}

// thread is water that leaves one place in the skin's edge over a while: from
// where, as the while begins, how far the skin pushes it by its end, how fast
// it goes and which way, how much of that it shares with all the rest, how much
// area its drops have between them, and how they are in the air.
type thread struct {
	from, pushes, way, carries maths.Vec
	faces                      float64
	air                        airs
}

// thread is one of the strands a jet's water leaves in, by its number, in a
// while that began at a time, as it is some seconds old.
func (jet Jet) thread(number uint64, began, old float64) thread {
	by := math.Mod(float64(number)*aside, 1) - half
	on := math.Mod(float64(number)*ahead, 1)
	fine, sooner := jet.air.fine, jet.air.sooner()
	thick, faster, off := torn(jet.own.Add(jet.ownAlong.Scale(by)).
		Add(jet.ownPasses.Scale(on)).Scale(1/fine),
		jet.slides.Scale(sooner), began*sooner)
	ragged, itself := jet.air.ragged, jet.way.Sub(jet.carries)
	return thread{pushes: jet.pushes, air: jet.air, carries: jet.carries,
		from: jet.from.Add(jet.along.Scale(by)).Add(jet.passes.Scale(on)),
		way: jet.carries.Add(itself.Scale(1 + ragged*faster)).
			Add(off.Scale(ragged * itself.Len())),
		faces: drawn(thick, old*sooner) * jet.faces / strands}
}

// strays is how far the water is by itself, some seconds after it left the
// skin, if it is at a place now: from where it left, or for water that shares a
// body's way from where that way alone would have it.
func (one thread) strays(place maths.Vec, seconds float64) float64 {
	gone := place.Sub(one.from)
	if one.carries != (maths.Vec{}) {
		gone = gone.Sub(one.carries.Scale(seconds)).
			Add(maths.V(0, half*gravity*seconds*seconds, 0))
	}
	return gone.Len()
}

// flight is a while's water in the air: what there is round it, how old the
// oldest and the newest of it are in seconds, what share of the while's water
// has left the skin, and how wide a thread of it is at the least.
type flight struct {
	Round
	water                        sheet
	wind                         maths.Vec
	oldest, newest, share, least float64
}

// veiled is how much there is of a size of drop in a thread, as a share of all
// there can be: the whole, but of the mist off a sheet that a hull throws up
// only what the air has torn off it.
func (flies flight) veiled(one thread, which int) float64 {
	if one.air.drops != nil || which != veil {
		return 1
	}
	return maths.Smooth(calm, gusty, one.way.Sub(flies.wind).Len())
}

// fleck is one piece of a thread, of a size of drop, as it is now, by a word
// of its own; or none, where it has come down or run into the body, or where
// there are no drops of that size. The first piece of a string that is drawn
// out is the one that goes fastest.
func (flies flight) fleck(one thread, which, piece int, drops size,
	seed uint64) (fleck, bool) {
	drops.share *= flies.veiled(one, which)
	if drops.share == 0 {
		return fleck{}, false
	}
	stirred := func(more uint64) float64 { return noise.Stirred(seed + more) }
	itself := one.way.Sub(one.carries)
	itself = itself.Add(maths.V(2*stirred(0)-1, 2*stirred(1)-1,
		2*stirred(2)-1).Scale(drops.scatters * itself.Len()))
	loose, slower := one.air.parts*stirred(4),
		one.air.draws/float64(drops.pieces)
	// end is where the water is now that left so far on in the while, at so far
	// on in the piece's own stretch of the string
	end := func(part float64) maths.Vec {
		return flown(which, one.from.Add(one.pushes.Scale(flies.share*part)),
			one.carries.Add(itself.Scale(1-slower*(float64(piece)+part))),
			flies.wind, one.air.grips, loose,
			flies.oldest+(flies.newest-flies.oldest)*part)
	}
	holds := one.air.holds((flies.oldest + flies.newest) * half)
	begins := (1 - holds) * stirred(5)
	first, last := end(begins), end(begins+holds)
	middle := first.Add(last).Scale(half)
	if middle.Y+flies.least < flies.water.at(middle) || flies.Holds(middle) {
		return fleck{}, false
	}
	// some pieces have much of the water and most have little
	heavy := -math.Log(1 - stirred(3))
	return fleck{one: flies.Level.In(first), other: flies.Level.In(last),
		wide: flies.least + drops.spreads*one.strays(middle,
			(flies.oldest+flies.newest)*half),
		faces: one.faces * heavy * drops.share / float64(drops.pieces) *
			flies.Amount * flies.share *
			(1 - maths.Smooth(fades, 1, flies.oldest/one.air.lives))}, true
}
