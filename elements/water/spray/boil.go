// This file is the water over a body's spouts while they are under it: a boil.
// The air they blow goes up in a plume and takes the water round it along.
// Where that comes out the sea heaves in lumps, all of it is broken to foam,
// and what comes up runs out to every side and takes the foam with it.
//
// It lies over where the air was let go, and not where the body has gone since.
// So something that goes down on its way leaves a lane of it astern, and that
// still comes up for a while when nothing of the thing is to be seen.

package spray

import (
	"math"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// welling is how fast a plume goes up in its middle, as a multiple of the cube
// root of what bears it up over how far it has come: the law of Rouse, Yih and
// Humphreys (1952), who measured it over a flame. opening is how much further
// it reaches to each side for each metre it has come: twice what they had, for
// that is where it is still seen.
const welling, opening = 4.7, 0.2

// pressing is how many metres of sea press as hard as the air does. Air let go
// so deep takes up half the room it does at the top.
const pressing = 10.1

// upwelling is where some of a spout's air comes up: the middle of it on the
// sea, how far out it reaches in metres, how fast it comes up in metres a
// second, and how hard the spout blew when it let go of it, as a share of the
// most.
type upwelling struct {
	at                  maths.Vec
	wide, quick, strong float64
}

// upwells is what comes up of a spout's air at a moment, and whether any does:
// none where the mouth is over the water, nor before the first has come up.
func (spout Spout) upwells(now Moment) (upwelling, bool) {
	mouth := now.Body.Out(spout.At)
	deep := now.Stands(mouth.X, mouth.Z) - mouth.Y
	if !(deep > 0) {
		return upwelling{}, false
	}
	quick := welling * math.Cbrt(gravity*spout.gives()/(1+deep/pressing)/deep)
	// that is its speed at the top, and it was the faster further down
	took := 3.0 / 4 * deep / quick
	strong := spout.blows(now.When - took)
	return upwelling{at: mouth.Sub(now.Goes.Scale(took)), strong: strong,
		wide:  spout.Across*half + opening*deep,
		quick: quick * math.Cbrt(strong)}, strong > 0
}

// lumps is how many lumps a boil heaves in at once, heaving for how many
// seconds each does, and unsteady how unevenly. crests is how high they stand
// at the most, as a share of how far out the boil reaches, and lumped how broad
// each is, the same. Picked by eye.
const lumps, heaving, unsteady, crests, lumped = 7, 0.7, 2.0, 0.3, 0.45

// golden is the angle that no few turns of come round to the same side again.
const golden = 2.399963229728653

// lump is one of the lumps of a boil, by its number and a word of the boil's
// own, at a time in seconds: where on the sea it is, and how much of what it
// may do it does just then. That is one on the mean.
func (one upwelling) lump(which int, word uint64, when float64) (maths.Vec,
	float64) {
	out := one.wide * math.Sqrt(float64(which)/lumps)
	sin, cos := math.Sincos(float64(which) * golden)
	return one.at.Add(maths.V(out*cos, 0, out*sin)),
		math.Max(0, 1+unsteady*noise.Gradient(word+uint64(which), when/heaving,
			half, half))
}

// Boil is all that comes up over the spouts of a body, and the water it comes
// up in. It is read-only once made.
type Boil struct {
	spouts []Spout
	pool   *wake.Pool
	water  wake.Water
	// step is how far apart the samples of its foam are, in metres.
	step float64
}

// roomy is how many metres there are at the least round the spouts of a boil in
// its pool, and trailed how many of the lengths that the pool is about lie
// between its middle and the furthest of them: it lies behind them by one and a
// half.
const roomy, trailed = 5.0, 1.8

// finest is how many samples of a boil's foam a spout's mouth is wide.
const finest = 3

// stays is how much longer foam stays on a boil than on other water, as a
// multiple: it is full of small bubbles that go on coming up. Picked by eye.
const stays = 2.0

// NewBoil is the boil of the spouts of one body on some water. There is one of
// them at the least.
func NewBoil(spouts []Spout, water wake.Water) *Boil {
	middle, furthest, widest := maths.Vec{}, 0.0, 0.0
	for _, one := range spouts {
		middle = middle.Add(one.At.Scale(1 / float64(len(spouts))))
		widest = math.Max(widest, one.Across)
	}
	for _, one := range spouts {
		furthest = math.Max(furthest, one.At.Sub(middle).Len())
	}
	water.Lasts *= stays
	// a pool of so many metres is never refused
	pool, _ := wake.NewPool((furthest+roomy)/trailed, water)
	return &Boil{spouts: spouts, pool: pool, water: water, step: widest / finest}
}

// Boiled is what came up over some spouts in one while: the foam, by itself,
// and how the water was held up at the end of it.
type Boiled struct {
	Foam []wake.Spot
	// ended is when the while did, in seconds, held the lumps the water stood in
	// then, and fastest how fast any of it came up, in metres a second, or
	// nought where none did.
	ended, fastest float64
	held           wake.Taken
}

// Boils is what came up between two moments.
func (boil *Boil) Boils(before, after Moment) Boiled {
	heaps, fastest := boil.heaps(after)
	ahead, across := boil.middle(after)
	made := Boiled{ended: after.When, fastest: fastest,
		held: boil.pool.Heaped(after.When, ahead, across, heaps)}
	for index, one := range boil.spouts {
		made.Foam = append(made.Foam, one.whitens(uint64(index), before,
			after)...)
		for _, jet := range one.Throws(before, after) {
			made.Foam = append(made.Foam, jet.falls(
				scattering*one.High, after.When))
		}
	}
	return made
}

// scattering is how broad the water is that comes down of each of a spout's
// jets, as a share of how high it blows. Picked by eye.
const scattering = 0.08

// middle is the middle of the boil's spouts at a moment, as a pool has a place.
func (boil *Boil) middle(now Moment) (ahead, across float64) {
	for _, one := range boil.spouts {
		north, east := laid(now.Body.Out(one.At))
		ahead += north / float64(len(boil.spouts))
		across += east / float64(len(boil.spouts))
	}
	return ahead, across
}

// heaps are the lumps the water stands in over the spouts at a moment, and how
// fast the fastest of it comes up, in metres a second. None stands higher than
// that would throw it.
func (boil *Boil) heaps(now Moment) (made []wake.Heap, fastest float64) {
	for index, spout := range boil.spouts {
		one, up := spout.upwells(now)
		if !up {
			continue
		}
		fastest = math.Max(fastest, one.quick)
		high := math.Min(wake.Head(one.quick), crests*one.wide)
		for which := range lumps {
			at, heaves := one.lump(which, uint64(index*lumps), now.When)
			ahead, across := laid(at)
			made = append(made, wake.Heap{Ahead: ahead, Across: across,
				Wide: lumped * one.wide, High: high * heaves * together})
		}
	}
	return made, fastest
}

// together is how high each lump of a boil would stand alone, as a share of how
// high the boil does with all of them side by side.
const together = 0.4

// whitening is how many layers of foam a second a boil makes of its middle
// where the spout blows its hardest. Picked by eye: it is white from side to
// side in half a second.
const whitening = 7.0

// outflows are the foam that a boil's water takes out with it: what share of
// what is made, how many seconds after it came up, how much wider than the boil
// it lies by then, and how many times as far from its middle as the boil
// reaches. Picked.
var outflows = [...]rising{{0.30, 0.6, 0.8, 1.3}, {0.20, 1.6, 1.1, 2.1},
	{0.12, 3.2, 1.5, 3.0}}

// whitens is the foam a spout's air makes where it comes up between two
// moments, by a word of the spout's own.
func (spout Spout) whitens(word uint64, before, after Moment) []wake.Spot {
	one, up := spout.upwells(after)
	if !up {
		return nil
	}
	seconds := after.When - before.When
	spot := func(at maths.Vec, when, wide, layers float64) wake.Spot {
		ahead, across := laid(at)
		return wake.Spot{Ahead: ahead, Across: across, When: when,
			Wide: wide * one.wide, Layers: whitening * layers * seconds *
				math.Cbrt(one.strong)}
	}
	drawn := noise.Mix(math.Float64bits(after.When) + word)
	var made []wake.Spot
	for which := range lumps {
		at, heaves := one.lump(which, word*lumps, after.When)
		drawn++
		made = append(made, spot(at, after.When-seconds*noise.Stirred(drawn),
			2*lumped, heaves*together))
	}
	for _, goes := range outflows {
		drawn++
		sin, cos := math.Sincos(2 * math.Pi * noise.Stirred(drawn))
		out := goes.goes * one.wide
		made = append(made, spot(one.at.Add(maths.V(out*cos, 0, out*sin)),
			after.When+goes.after, goes.wide, goes.share))
	}
	return made
}

// Follows is for how many seconds the waves are followed that a boil raises.
func (boil *Boil) Follows() float64 { return boil.pool.Follows() }

// Lathers is for how many seconds the foam is followed that a boil leaves.
func (boil *Boil) Lathers() float64 {
	return boil.water.Lathers() + outflows[len(outflows)-1].after
}

// Stands is how the water stands about the spouts at a moment, from what came
// up in the whiles before it, one after another and as far back as Follows. It
// is laid as a passage of which nothing more is said (arid.Passage), and is nil
// where nothing has come up in all that time.
func (boil *Boil) Stands(now Moment, did []Boiled) *wake.Raised {
	heaps, fastest := boil.heaps(now)
	var past []wake.Taken
	for _, each := range did {
		if each.ended < now.When {
			past = append(past, each.held)
			fastest = math.Max(fastest, each.fastest)
		}
	}
	if fastest == 0 {
		return nil
	}
	ahead, across := boil.middle(now)
	return boil.pool.Stands(now.When, ahead, across, fastest, append(past,
		boil.pool.Heaped(now.When, ahead, across, heaps)))
}

// Lather is how the foam lies at a time in seconds that a boil made in some
// whiles, as far back as Lathers. Each is laid as Stands is.
func (boil *Boil) Lather(when float64, did []Boiled) []*wake.Raised {
	var white []wake.Spot
	for _, each := range did {
		white = append(white, each.Foam...)
	}
	return wake.Lather(white, boil.step, when, boil.water)
}
