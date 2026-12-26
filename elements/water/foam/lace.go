// This file is the lace foam opens into: holes of some sizes at once, each
// size a net of cells. A place is ranked among all places by how near it is
// to an edge of the net, and a hole opens from its middle until only the
// nearest are left, as many as the foam covers. So the lace is as white as
// was asked, and a hole that has opened only grows.

package foam

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// holes is how many sizes of hole there are, ranked how many steps a place's
// distance from an edge is ranked at, and pair how many of a thing there are
// that come in twos.
const holes, ranked, pair = 4, 33, 2

// Numbers are all the lace is worked out from, for a renderer that works it
// out on a device as Laced does here. Pairs are of fresh foam and of old, or
// of a coarse thing and a fine, as each says.
type Numbers struct {
	// Cells are how far apart the holes of each size are, in metres.
	Cells [holes]float64
	// Fresh and Aged are the powers of the cover that each size of hole
	// leaves, in fresh foam and in old. Each four add to one.
	Fresh, Aged [holes]float64
	// Strewn is how far a cell's middle may be off the middle of its square,
	// all told, in squares.
	Strewn float64
	// BendCells and Bends bend the net, coarse and fine: how many bends
	// there are along a cell, and how far each goes, in cells.
	BendCells, Bends [pair]float64
	// Nearer is the share of all places that are nearer an edge than each
	// NearerStep of a cell.
	Nearer     [ranked]float64
	NearerStep float64
	// Patches are how wide the patches are that foam gathers in, coarse and
	// fine, in metres. Uneven is how much more or less lies there, in fresh
	// foam and in old, and Swaying the mean square of the noise that says so.
	Patches, Uneven [pair]float64
	Swaying         float64
	// Seen are how much of a cell a pixel may be and show it whole, and from
	// how much it shows none of it.
	Seen [pair]float64
	// Edge is how soft a hole's edge is at the most, as a share of all
	// places, Thin the same in metres of water, and Blur what a pixel adds,
	// in its own widths.
	Edge, Thin, Blur float64
	// Lumps are how steep foam's own lumps are, fresh and old, in metres a
	// metre.
	Lumps [pair]float64
	// Under is how many layers of bubbles are in the water under a layer of
	// brief foam and of lasting, each layer turning back as much of the light
	// there as a layer of foam covers of the water.
	Under [pair]float64
	// Lasting is the share of fresh foam that stays, which Old counts from,
	// and Least so little foam that none is seen, in layers.
	Lasting, Least float64
}

// lace is this package's own. All of it is picked by eye but Nearer, which
// was measured over two million places, and Swaying, which is a third of the
// mean of a blend's squared weights.
var lace = Numbers{
	Cells:     [holes]float64{2.1, 0.62, 0.17, 0.045},
	Fresh:     [holes]float64{0.05, 0.15, 0.35, 0.45},
	Aged:      [holes]float64{0.42, 0.33, 0.18, 0.07},
	Strewn:    0.95,
	BendCells: [pair]float64{1.3, 3.1},
	Bends:     [pair]float64{0.32, 0.11},
	Nearer: [ranked]float64{0, 0.0736, 0.1445, 0.2121, 0.2771, 0.3393,
		0.3991, 0.4562, 0.5103, 0.5613, 0.6096, 0.6551, 0.6971, 0.7360,
		0.7719, 0.8043, 0.8338, 0.8603, 0.8838, 0.9044, 0.9224, 0.9378,
		0.9510, 0.9618, 0.9708, 0.9780, 0.9837, 0.9883, 0.9917, 0.9944,
		0.9963, 0.9976, 1},
	NearerStep: 0.03,
	Patches:    [pair]float64{19, 7.3},
	Uneven:     [pair]float64{0.35, 0.8},
	Swaying:    0.184,
	Seen:       [pair]float64{0.2, 0.7},
	Edge:       0.09,
	Thin:       0.02,
	Blur:       0.8,
	Lumps:      [pair]float64{0.5, 0.15},
	Under:      [pair]float64{0.5, 4},
	Lasting:    lasting,
	Least:      least,
}

// Lace is the numbers the lace is worked out from.
func Lace() Numbers { return lace }

// Shown is what a pixel shows of the foam at a place: the share of it that is
// foam, and how the foam's top leans there on the water it lies on, in
// metres up for each metre east and for each metre south.
//
// Milky is the share of the light gone into the water there, between the foam
// and under it, that fine bubbles turn back before it has gone deep.
type Shown struct{ Share, East, South, Milky float64 }

// Laced is what a pixel width metres wide shows of the foam at a place, in
// metres east and south. The place is one that goes with the water, or the
// lace would stand still while the water moves under it.
//
// The water under foam has no holes in it: its bubbles are strewn through a
// metre and more of its depth. The finest are minutes in rising out of it, so
// it is pale long after the foam that lay on it has gone.
func (lies Foam) Laced(east, south, width float64) Shown {
	old := lies.Old()
	gathers := patched(east, south, old)
	under := lace.Under[0]*lies.Brief + lace.Under[1]*lies.Lasting
	shown := Shown{Milky: Cover(under * gathers)}
	cover := Cover(lies.Layers() * gathers)
	if cover < least {
		return Shown{}
	}
	shown.Share = 1
	for size := range holes {
		shown.pierced(size, east, south, width, cover, old)
	}
	return shown
}

// pierced opens the holes of one size in what is shown, as far as the pixel
// can show them, and leans it by the lumps of that size.
func (shown *Shown) pierced(size int, east, south, width, cover,
	old float64) {
	cell := lace.Cells[size]
	left := math.Pow(cover, toward(lace.Fresh[size], lace.Aged[size], old))
	seen := shownOf(cell, width)
	if seen == 0 {
		shown.Share *= left
		return
	}
	x, z, which := east/cell, south/cell, pair+size*(pair+1)
	one, two := sway(x*lace.BendCells[0], z*lace.BendCells[0], which)
	three, four := sway(x*lace.BendCells[1], z*lace.BendCells[1], which+1)
	leanEast := lace.Bends[0]*one + lace.Bends[1]*three
	leanSouth := lace.Bends[0]*two + lace.Bends[1]*four
	rank := nearer(web(x+leanEast, z+leanSouth, which+pair))
	soft := math.Min(lace.Edge, lace.Thin/cell) + lace.Blur*width/cell
	shown.Share *= left + seen*(whole(rank, left, soft)-left)
	steep := seen * toward(lace.Lumps[0], lace.Lumps[1], old) / lace.Bends[0]
	shown.East += steep * leanEast
	shown.South += steep * leanSouth
}

// toward is a number so much of the way from one to another.
func toward(one, other, share float64) float64 {
	return one + (other-one)*share
}

// whole is how much of a place is foam where a share of all places is left
// so: all of it for a place whose rank is under that, and none for one over
// it, on a soft edge between them.
func whole(rank, left, soft float64) float64 {
	soft = math.Min(soft, math.Min(left, 1-left))
	if !(soft > 0) {
		return left
	}
	return 1 - maths.Smooth(left-soft, left+soft, rank)
}

// nearer is the share of all places that are nearer an edge than so far.
func nearer(far float64) float64 {
	at := far / lace.NearerStep
	index := min(int(at), ranked-2)
	return toward(lace.Nearer[index], lace.Nearer[index+1],
		math.Min(at-float64(index), 1))
}

// patched is how many times what lies there on the mean the foam at a place
// is. Stirred water gathers foam in one place and parts it in another, the
// more the longer the foam has lain. The mean over a wide water is one.
func patched(east, south, old float64) float64 {
	uneven := 0.0
	for which, wide := range lace.Patches {
		one, _ := sway(east/wide, south/wide, which)
		uneven += one
	}
	return unevenly(toward(lace.Uneven[0], lace.Uneven[1], old), uneven)
}

// shownOf is how much of a thing so many metres wide a pixel shows: all of it
// for a pixel a small part as wide, and none for one of near its width.
func shownOf(wide, width float64) float64 {
	return 1 - maths.Smooth(lace.Seen[0], lace.Seen[1], width/wide)
}

// unevenly is how many times what lies there on the mean the foam at a place
// is, given how uneven it lies and the sum there of the noises that say so,
// two of them. The mean over a wide water is one.
func unevenly(much, noises float64) float64 {
	return math.Pow(1+much*noises, 2) / (1 + pair*lace.Swaying*much*much)
}

// web is how far from the edge between two cells a place is, in cells: the
// distances to the nearest two middles, the one less the other.
func web(x, z float64, which int) float64 {
	column, row := math.Floor(x), math.Floor(z)
	one, two := math.Inf(1), math.Inf(1)
	for down := -1.0; down <= 1; down++ {
		for over := -1.0; over <= 1; over++ {
			across, along := drawn(column+over, row+down, which)
			off := column + over + (1+lace.Strewn*across)/2 - x
			away := row + down + (1+lace.Strewn*along)/2 - z
			far := math.Hypot(off, away)
			one, two = math.Min(one, far),
				math.Max(one, math.Min(two, far))
		}
	}
	return two - one
}

// sway is two smooth noises at a place, from -1 to 1, whose cells are one
// across: numbers drawn at the corners, eased between them.
func sway(x, z float64, which int) (one, other float64) {
	column, row := math.Floor(x), math.Floor(z)
	over, down := maths.Smooth(0, 1, x-column), maths.Smooth(0, 1, z-row)
	for corner, share := range [...]float64{(1 - over) * (1 - down),
		over * (1 - down), (1 - over) * down, over * down} {
		first, second := drawn(column+float64(corner%pair),
			row+float64(corner/pair), which)
		one, other = one+share*first, other+share*second
	}
	return one, other
}

// The multiplier, the step and the shift of pcg2d, which mixes two whole
// numbers into two that look like chance (Jarzynski and Olano 2020, Hash
// Functions for GPU Rendering), and apart, the golden ratio's share of a
// word, which tells the noises from each other.
const stir, stirStep, stirShift, apart = 1664525, 1013904223, 16, 0x9e3779b9

// drawn is two numbers from -1 to 1 for a corner of one of the noises, the
// same every time.
func drawn(column, row float64, which int) (one, other float64) {
	x := (uint32(int32(column))+uint32(which)*apart)*stir + stirStep
	z := (uint32(int32(row))^uint32(which)*apart)*stir + stirStep
	x += z * stir
	z += x * stir
	x ^= x >> stirShift
	z ^= z >> stirShift
	x += z * stir
	z += x * stir
	x ^= x >> stirShift
	z ^= z >> stirShift
	const half = 1 << 31
	return float64(x)/half - 1, float64(z)/half - 1
}
