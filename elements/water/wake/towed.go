// This file is what tanks say of the theory. Behind a thin hull the waves
// stand as thin-ship theory has them. Behind one as heavy for its length as a
// yacht they stand about half as high, and this is by how much.

package wake

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// fullness is how full the hulls towed were: the water each takes the place
// of over its length on the water, cubed. The first is Wigley's thin hull,
// which theory is left alone for. The others are the lightest, the middling
// and the heaviest of the Delft series (towing).
var fullness = [...]float64{0.0028, 0.0075, 0.0091, 0.0122}

// towing is, for each speed the hulls were towed at, as a Froude number, how
// high the waves behind them stood as a share of theory's, for a hull of each
// fullness. A wave's drag goes with its height squared, so each is the root
// of the drag towed over the drag Michell's integral gives.
//
// Towed: the residuary drag of the first Delft Systematic Yacht Hull Series
// (Gerritsma, Onnink and Versluis 1981), as published in the table of data
// set 243 of the UCI repository. Given: worked out here for twelve hulls of
// the same proportions, and averaged over those of one fullness.
var towing = [...]struct {
	froude float64
	share  [len(fullness)]float64
}{
	{0.25, [...]float64{1, 0.573, 0.535, 0.471}},
	{0.30, [...]float64{1, 0.542, 0.503, 0.448}},
	{0.35, [...]float64{1, 0.583, 0.545, 0.511}},
	{0.40, [...]float64{1, 0.592, 0.554, 0.526}},
	{0.45, [...]float64{1, 0.741, 0.700, 0.668}},
}

// Worn is how a body's waves are lowered from theory's to what was towed.
type Worn struct {
	// Froude is its speed over the root of gravity times its length on the
	// water, and Fullness the water it takes the place of over that length
	// cubed.
	Froude, Fullness float64
	// Share is how high its waves are left behind it, of theory's one.
	Share float64
	// Towed is whether hulls so full were towed so fast, or it is so thin
	// that nothing is taken off. Where it is not, Share is held at the
	// nearest that was, and no tank stands behind it.
	Towed bool
}

// String says it in one line, for a log: whose waves they are, and where no
// tank towed such a hull so fast, that none did.
func (worn Worn) String() string {
	hull := fmt.Sprintf("Froude %.2f, fullness %.4f", worn.Froude,
		worn.Fullness)
	last := len(towing) - 1
	switch {
	case worn == Worn{}:
		return "it raises no waves"
	case worn.Share == 1:
		return hull + ": a thin hull, whose waves are thin-ship theory's own"
	case worn.Towed:
		return fmt.Sprintf("%s: behind it the waves stand %.2f of thin-ship "+
			"theory's, as towed", hull, worn.Share)
	}
	return fmt.Sprintf("%s: no tank here towed such a hull so fast (Froude "+
		"%.2f to %.2f, fullness up to %.4f), so behind it the waves are held "+
		"at the nearest that was, %.2f of thin-ship theory's", hull,
		towing[0].froude, towing[last].froude, fullness[len(fullness)-1],
		worn.Share)
}

// worn is what a body of some layers over a plan has taken off its waves at
// a speed.
func (body *Body) worn(cuts []layer, grid plan, speed float64) Worn {
	var volume float64
	for _, cut := range cuts {
		var squares float64
		for _, share := range cut.share {
			squares += float64(share)
		}
		volume += squares * (cut.top - cut.bottom) * grid.step * grid.step
	}
	long := body.wet.Max.X - body.wet.Min.X
	return wornBy(speed/math.Sqrt(gravity*long), volume/(long*long*long))
}

// wornBy is the share for a Froude number and a fullness, on straight lines
// between those that were towed and held at the ends of them.
func wornBy(froude, full float64) Worn {
	made := Worn{Froude: froude, Fullness: full}
	made.Share = shareAt(towing[0].share, full)
	last := len(towing) - 1
	for index := range last {
		slower, faster := towing[index], towing[index+1]
		made.Share += passed(froude, slower.froude, faster.froude) *
			(shareAt(faster.share, full) - shareAt(slower.share, full))
	}
	made.Towed = full <= fullness[0] || froude >= towing[0].froude &&
		froude <= towing[last].froude && full <= fullness[len(fullness)-1]
	return made
}

// shareAt is the share for a fullness among one speed's.
func shareAt(shares [len(fullness)]float64, full float64) float64 {
	share := shares[0]
	for index := range len(shares) - 1 {
		share += passed(full, fullness[index], fullness[index+1]) *
			(shares[index+1] - shares[index])
	}
	return share
}

// passed is how much of the way from one number to another a third has come:
// nought before the first and one from the second on.
func passed(value, from, to float64) float64 {
	return math.Max(0, math.Min(1, (value-from)/(to-from)))
}

// wholeTo is how far back from a body's fore end its waves are left as theory
// has them, in its lengths on the water. From there more is taken off them
// the further aft, and at its after end all that is to be.
//
// Picked: a quarter holds the bow's crest, which stands as high as theory has
// it on a full bow too (Noblesse and others' fit to measured bow waves). What
// a tank finds missing is lost on the way aft, where crests break and the
// hull drags slow water along.
const wholeTo = 0.25

// left is the share of theory's height that water keeps at each of a
// window's columns, for a body wet over a box.
func (worn Worn) left(window *Window, wet maths.Box) []float64 {
	kept := make([]float64, window.Ahead)
	for column := range kept {
		ahead := window.Aft + float64(column)*window.Step
		back := (wet.Max.X - ahead) / (wet.Max.X - wet.Min.X)
		kept[column] = 1 - (1-worn.Share)*maths.Smooth(wholeTo, 1, back)
	}
	return kept
}
