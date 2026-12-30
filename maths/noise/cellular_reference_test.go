package noise_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths/noise"
)

// The cell noise as it was first written, which works out the point of every
// one of the twenty seven cells about a place. Cellular leaves out those that
// can't matter, and is held to this to the bit.

// The streams of the reference, as the package has them, and its cells.
const (
	streamY        = 101 // defined by the package: the y of a cell's point
	streamZ        = 202 // defined by the package: the z of a cell's point
	streamIdentity = 303 // defined by the package: the number a cell's point has
	perSide        = 3   // defined: the cells looked at to a side
)

// referenceStep is a vector in space.
type referenceStep [axes]float64

// long is how long a step is.
func (by referenceStep) long() float64 {
	return math.Sqrt(by[0]*by[0] + by[1]*by[1] + by[2]*by[2])
}

// midway is how far off the plane midway between two steps' ends is.
func (by referenceStep) midway(other referenceStep) float64 {
	var along, apart float64
	for axis := range by {
		difference := other[axis] - by[axis]
		along += half * (by[axis] + other[axis]) * difference
		apart += difference * difference
	}
	return along / math.Sqrt(apart)
}

// referencePoint is the step from a place to the point of a lattice cell.
func referencePoint(seed uint64, cell [axes]int64, at place) referenceStep {
	var toward referenceStep
	for axis, along := range [axes]float64{at.x, at.y, at.z} {
		stream := [axes]uint64{nought, streamY, streamZ}[axis]
		toward[axis] = float64(cell[axis]) +
			noise.Hash3(seed+stream, cell[0], cell[1], cell[2]) - along
	}
	return toward
}

// referenceCellular is Cellular, with every cell looked at.
func referenceCellular(seed uint64, x, y, z float64) noise.Nearest {
	home := [axes]int64{int64(math.Floor(x)), int64(math.Floor(y)), int64(math.Floor(z))}
	var toward [perSide * perSide * perSide]referenceStep
	var cells [perSide * perSide * perSide][axes]int64
	nearest := nought
	for index := range toward {
		cells[index] = [axes]int64{home[0] + int64(index%perSide) - unity,
			home[1] + int64(index/perSide%perSide) - unity,
			home[2] + int64(index/(perSide*perSide)) - unity}
		toward[index] = referencePoint(seed, cells[index], place{x, y, z})
		if toward[index].long() < toward[nearest].long() {
			nearest = index
		}
	}
	cell := cells[nearest]
	found := noise.Nearest{First: toward[nearest].long(), Second: plusInf(), Border: plusInf(),
		Identity: noise.Hash3(seed+streamIdentity, cell[0], cell[1], cell[2])}
	for index := range toward {
		if index != nearest {
			found.Second = math.Min(found.Second, toward[index].long())
			found.Border = math.Min(found.Border, toward[nearest].midway(toward[index]))
		}
	}
	return found
}

// cells is a cell noise: Cellular, the reference, or one of them spoilt.
type cells func(seed uint64, x, y, z float64) noise.Nearest

// cellsApart is how many of the sweep's points a cell noise differs from the
// reference at, to the bit, in any of its four numbers.
func (sweep sweeping) cellsApart(asked cells) int {
	found := nought
	for index := range sweep.points {
		seed, at := sweep.point(index)
		got, want := asked(seed, at.x, at.y, at.z), referenceCellular(seed, at.x, at.y, at.z)
		if !sameBits(got.First, want.First) || !sameBits(got.Second, want.Second) ||
			!sameBits(got.Border, want.Border) || !sameBits(got.Identity, want.Identity) {
			found++
		}
	}
	return found
}

// TestCellularIsTheReferenceToTheBit
//
//	tests: Cellular
//	behaviour: at random points near and far, on the lattice and on halves, leaving cells out changes no bit of any of the four numbers
//	added: 2026-12-27
func TestCellularIsTheReferenceToTheBit(test *testing.T) {
	sweep := sweepOf(test, "cellular")
	if found := sweep.cellsApart(noise.Cellular); found != nought {
		test.Fatalf("%d of %d points differ from the reference", found, sweep.points)
	}
}

// TestTheSweepCatchesACellLeftOut
//
//	tests: Cellular
//	behaviour: with a border moved by one unit in the last place, or a second point that is really the third, the sweep finds points that differ
//	anti-test of: TestCellularIsTheReferenceToTheBit
//	added: 2026-12-27
func TestTheSweepCatchesACellLeftOut(test *testing.T) {
	sweep := sweepOf(test, "cellular-spoilt")
	if found := sweep.cellsApart(borderNudged); found != sweep.points {
		test.Errorf("a border one unit in the last place wide was seen at %d of %d points", found, sweep.points)
	}
	if found := sweepOf(test, "cellular-spoilt").cellsApart(ownCellOnly); found == nought {
		test.Error("a noise that only looks at the point's own cell went unseen")
	}
}

// borderNudged is Cellular with its border one unit in the last place up.
func borderNudged(seed uint64, x, y, z float64) noise.Nearest {
	found := noise.Cellular(seed, x, y, z)
	found.Border = math.Nextafter(found.Border, plusInf())
	return found
}

// ownCellOnly is a cell noise that takes the point of the place's own cell for
// the nearest, whatever is beside it.
func ownCellOnly(seed uint64, x, y, z float64) noise.Nearest {
	found := referenceCellular(seed, x, y, z)
	home := [axes]int64{int64(math.Floor(x)), int64(math.Floor(y)), int64(math.Floor(z))}
	found.First = referencePoint(seed, home, place{x, y, z}).long()
	return found
}
